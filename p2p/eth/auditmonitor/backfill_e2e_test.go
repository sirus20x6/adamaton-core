package auditmonitor_test

import (
	"context"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/audit"
	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/auditmonitor"
	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// TestE2E_AuditMonitor_BackfillReplaysPostedOutcome stands up a real Anvil
// chain, posts one outcome via the audit engine (no live monitor running),
// then constructs a fresh Monitor over plain HTTP and calls BackfillFrom(0).
// The replayed event must surface through Monitor.Outcomes() exactly as if
// the live Watch* subscriptions had observed it.
//
// This guards the daemon-restart story: an operator who restarts
// audit-monitor can recover recent state by passing --from-block.
func TestE2E_AuditMonitor_BackfillReplaysPostedOutcome(t *testing.T) {
	a := testharness.StartAnvil(t, testharness.DefaultOpts())
	if err := a.Deploy(t); err != nil {
		t.Fatalf("deploy: %v", err)
	}
	if t.Skipped() {
		return
	}
	if err := a.BootstrapGenesis(t, testharness.DefaultGenesis()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if t.Skipped() {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, err := a.Client(ctx)
	if err != nil {
		t.Fatalf("anvil client: %v", err)
	}
	signer, err := a.FounderSigner()
	if err != nil {
		t.Fatalf("founder signer: %v", err)
	}

	verifierKey, err := crypto.HexToECDSA(strings.TrimPrefix(a.Accounts.Founder.PrivateKeyHex, "0x"))
	if err != nil {
		t.Fatalf("decode founder key: %v", err)
	}
	verifierAddr := crypto.PubkeyToAddress(verifierKey.PublicKey)

	// Grant VERIFIER_ROLE so postOutcome's hasRole check passes — same as
	// monitor_e2e_test.go. initialize() doesn't grant it.
	auditContract, err := client.Audit()
	if err != nil {
		t.Fatalf("bind Audit: %v", err)
	}
	verifierRole, err := auditContract.VERIFIERROLE(&bind.CallOpts{Context: ctx})
	if err != nil {
		t.Fatalf("VERIFIER_ROLE: %v", err)
	}
	txOpts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		t.Fatalf("transact opts: %v", err)
	}
	tx, err := auditContract.GrantRole(txOpts, verifierRole, verifierAddr)
	if err != nil {
		t.Fatalf("grantRole: %v", err)
	}
	if _, err := signer.WaitMined(ctx, client.RPC(), tx); err != nil {
		t.Fatalf("wait grantRole: %v", err)
	}

	// Post one outcome via the engine — NO live monitor running. The
	// OutcomePosted event lands on-chain and waits there for a later
	// FilterLogs sweep.
	chainID := big.NewInt(a.ChainID)
	auditAddrBytes := [20]byte(a.Contracts.Audit)
	engine := audit.NewEngineWithSeed(7,
		audit.WithVerifierKey(verifierKey),
		audit.WithSigner(eth.NewAuditSigner(verifierKey)),
		audit.WithSigningDomain(chainID, auditAddrBytes),
	)
	engine.SetOnchainPoster(eth.NewAuditPoster(client, signer))

	verifierNodeID := types.NodeID(strings.ToLower(verifierAddr.Hex()))
	if err := engine.RegisterVerifier(verifierNodeID, 1, ""); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}

	vec := make([]float32, 8)
	for i := range vec {
		vec[i] = float32(i+1) / 10.0
	}
	engine.SetReferenceComputer(&audit.MockRefComputer{EmbeddingValue: vec})

	workerAddr := common.HexToAddress(a.Accounts.Workers[0].Address)
	workerNodeID := types.NodeID(strings.ToLower(workerAddr.Hex()))

	jobID := types.JobID("job-monitor-backfill-1")
	job := types.Job{
		ID:        jobID,
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP32,
		Payload:   []byte("backfill sanity"),
		Worker:    workerNodeID,
	}
	receipt := types.JobReceipt{
		JobID:  jobID,
		Worker: workerNodeID,
		Output: audit.SerializeEmbedding(vec),
	}
	outcome, err := engine.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if !outcome.Pass {
		t.Fatalf("expected outcome.Pass=true, got %+v", outcome)
	}

	// Build a fresh Monitor over the same chain. Backfill works over plain
	// HTTP — the WS requirement is Watch-only — so reuse the harness's
	// HTTP client transport for the backfill path.
	httpClient, err := eth.NewClient(ctx, a.URL, chainID, a.Contracts)
	if err != nil {
		t.Fatalf("http client: %v", err)
	}
	t.Cleanup(httpClient.Close)

	monitor := auditmonitor.New(httpClient)
	// Do NOT call Start. BackfillFrom replays through the same handler
	// path; Start would race with backfill in v1.0.
	if err := monitor.BackfillFrom(ctx, 0); err != nil {
		t.Fatalf("BackfillFrom: %v", err)
	}

	jobIDHex := hex.EncodeToString(jobIDToBytes32(jobID))
	var observed *auditmonitor.Outcome
	for _, o := range monitor.Outcomes() {
		o := o
		if o.JobID == jobIDHex {
			observed = &o
			break
		}
	}
	if observed == nil {
		t.Fatalf("backfill: outcome %s not in Outcomes() after replay; got %d outcomes", jobIDHex, len(monitor.Outcomes()))
	}
	if !observed.Pass {
		t.Errorf("backfill: outcome %s pass=false, want true; %+v", jobIDHex, *observed)
	}
	if observed.Worker != strings.ToLower(workerAddr.Hex()) {
		t.Errorf("backfill: outcome worker = %q, want %q", observed.Worker, strings.ToLower(workerAddr.Hex()))
	}
	if observed.SimilarityBps < 9990 {
		t.Errorf("backfill: similarity_bps = %d, want >= 9990 (clean match)", observed.SimilarityBps)
	}
	if observed.PostedBlock == 0 {
		t.Errorf("backfill: posted_block = 0, want non-zero (Raw.BlockNumber must populate from FilterLogs)")
	}
}
