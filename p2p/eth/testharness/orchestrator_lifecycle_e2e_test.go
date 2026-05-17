package testharness_test

import (
	"context"
	"math/big"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/audit"
	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
	"github.com/sirus20x6/adamaton-core/p2p/federation"
	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/ledger"
	"github.com/sirus20x6/adamaton-core/p2p/orchestrator"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// stubProvider returns a deterministic JobReceipt whose Output is the
// serialized form of a fixed embedding vector. The audit engine's
// MockRefComputer is configured with the same vector so cosine similarity
// is 1.0 — the audit passes cleanly and the orchestrator takes the settle
// path (not slash).
type stubProvider struct {
	vec []float32
}

func (s *stubProvider) Quote(job types.Job) (types.Money, bool) {
	return job.Value, true
}

func (s *stubProvider) Run(job types.Job) (types.JobReceipt, error) {
	return types.JobReceipt{
		JobID:  job.ID,
		Worker: job.Worker,
		Output: audit.SerializeEmbedding(s.vec),
		DoneAt: time.Now(),
	}, nil
}

var _ iface.ComputeProvider = (*stubProvider)(nil)

// TestE2E_OrchestratorJobLifecycle_HappyPath drives the full p2p/orchestrator
// state machine against the REAL in-memory ledger + federation + audit
// engines, with the audit's on-chain poster wired through eth.NewAuditPoster
// to a live Anvil-deployed Audit contract. The assertion surface spans
// two boundaries:
//
//   - In-memory: Outcome.Error == nil, Outcome.Slashed == 0,
//     Outcome.PaidToWorker > 0 (clean settle).
//   - On-chain: Audit.outcomes[jobID32].Pass == true (the audit engine
//     posted the same pass outcome to the contract during ForceAudit).
//
// This is the Phase 5b cross-cutting proof that the full lifecycle — every
// engine, every interface, every on-chain hop — composes end-to-end on a
// happy path.
func TestE2E_OrchestratorJobLifecycle_HappyPath(t *testing.T) {
	// ---- Step 1: Anvil + deploy + genesis bootstrap (crib audit_post_e2e). ----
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

	// Founder key doubles as the verifier identity for this single-node deploy.
	verifierKey, err := crypto.HexToECDSA(strings.TrimPrefix(a.Accounts.Founder.PrivateKeyHex, "0x"))
	if err != nil {
		t.Fatalf("decode founder key: %v", err)
	}
	verifierAddr := crypto.PubkeyToAddress(verifierKey.PublicKey)

	// Grant VERIFIER_ROLE to the founder so postOutcome doesn't revert.
	auditContract, err := client.Audit()
	if err != nil {
		t.Fatalf("bind Audit: %v", err)
	}
	verifierRole, err := auditContract.VERIFIERROLE(&bind.CallOpts{Context: ctx})
	if err != nil {
		t.Fatalf("Audit.VERIFIER_ROLE: %v", err)
	}
	opts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		t.Fatalf("transact opts: %v", err)
	}
	tx, err := auditContract.GrantRole(opts, verifierRole, verifierAddr)
	if err != nil {
		t.Fatalf("grantRole: %v", err)
	}
	if _, err := signer.WaitMined(ctx, client.RPC(), tx); err != nil {
		t.Fatalf("wait grantRole: %v", err)
	}

	// ---- Step 2: Audit engine wired with eth signer + poster. ----
	chainID := big.NewInt(a.ChainID)
	auditAddrBytes := [20]byte(a.Contracts.Audit)
	auditEngine := audit.NewEngineWithSeed(42,
		audit.WithVerifierKey(verifierKey),
		audit.WithSigner(eth.NewAuditSigner(verifierKey)),
		audit.WithSigningDomain(chainID, auditAddrBytes),
	)
	auditEngine.SetOnchainPoster(eth.NewAuditPoster(client, signer))

	// Founder is the registered verifier (single-node deploy collapses verifier
	// and admin into one identity). NodeID must be lowercase hex so the
	// outcomeDigest's parseHexAddress recovers a matching address.
	verifierNodeID := types.NodeID(strings.ToLower(verifierAddr.Hex()))
	if err := auditEngine.RegisterVerifier(verifierNodeID, 1, ""); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}

	// Deterministic reference vector: 8-dim, monotonic. The stubProvider serializes
	// the same vector so similarity == 1.0.
	vec := make([]float32, 8)
	for i := range vec {
		vec[i] = float32(i+1) / 10.0
	}
	auditEngine.SetReferenceComputer(&audit.MockRefComputer{EmbeddingValue: vec})

	// ---- Step 3: Ledger + federation, seed worker stake + publisher funds. ----
	led := ledger.New()
	fed := federation.New()

	workerAddr := common.HexToAddress(a.Accounts.Workers[0].Address)
	workerNodeID := types.NodeID(strings.ToLower(workerAddr.Hex()))
	publisherAddr := common.HexToAddress(a.Accounts.Publishers[0].Address)
	publisherNodeID := types.NodeID(strings.ToLower(publisherAddr.Hex()))

	// Worker: 1000 USDC stake covers the 10x stake multiplier on a 1 USDC job
	// with plenty of headroom.
	if err := led.DepositStakeAs(workerNodeID, 1000*types.USDC); err != nil {
		t.Fatalf("DepositStakeAs(worker): %v", err)
	}
	// Publisher: fund the gross leg (job.Value) plus headroom.
	if err := led.DepositStakeAs(publisherNodeID, 100*types.USDC); err != nil {
		t.Fatalf("DepositStakeAs(publisher): %v", err)
	}

	// Bootstrap the worker's reputation past job.Value-in-USDC (= 1). Mirrors
	// the real_integration_test.go warm-up: federation's chicken-and-egg means
	// a fresh node has EarnedScore=0 → EffectiveReputationCap=0 → orchestrator
	// rejects with ErrReputationCapInsufficient. 100 passed warm-up audits +
	// donation credit gets the cap to 100.
	for i := 0; i < 100; i++ {
		err := fed.OnAuditOutcome(types.AuditOutcome{
			ID:          types.AuditID("warmup-" + strconv.Itoa(i)),
			JobID:       types.JobID("warmup-job-" + strconv.Itoa(i)),
			Worker:      workerNodeID,
			Pass:        true,
			Similarity:  1.0,
			PerformedAt: time.Now(),
		})
		if err != nil {
			t.Fatalf("warmup OnAuditOutcome: %v", err)
		}
	}
	if err := fed.AddDonationCredit(workerNodeID, 200*types.USDC); err != nil {
		t.Fatalf("AddDonationCredit(worker): %v", err)
	}
	if cap := fed.EffectiveReputationCap(workerNodeID); cap < 1 {
		t.Fatalf("worker rep cap = %d after warmup, want >= 1", cap)
	}

	// ---- Step 4: Orchestrator with real engines + stub provider. ----
	prov := &stubProvider{vec: vec}
	cfg := orchestrator.OrchestratorConfig{
		StakeMultiplier: map[types.JobCategory]float64{
			types.JobEmbedding: 10.0,
			types.JobRerank:    10.0,
		},
		// Force every job through ForceAudit (otherwise SubmitJobForAudit
		// rolls probabilistically and the on-chain post might not happen).
		HighValueAuditThreshold: 0,
	}
	orch := &orchestrator.Orchestrator{
		Ledger:     led,
		Audit:      auditEngine,
		Federation: fed,
		Provider:   prov,
		Config:     cfg,
	}

	// ---- Step 5: Submit a happy-path embedding job. ----
	jobID := types.JobID("job-e2e-orch-lifecycle-1")
	job := types.Job{
		ID:        jobID,
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP32,
		Payload:   []byte("hello, orchestrator"),
		Value:     1 * types.USDC,
		OfferedAt: time.Now(),
		Publisher: publisherNodeID,
		Worker:    workerNodeID,
	}

	outcome, err := orch.Submit(job)
	if err != nil {
		t.Fatalf("orch.Submit: %v (outcome=%+v)", err, outcome)
	}

	// ---- Step 6: In-memory assertions. ----
	if outcome.Error != nil {
		t.Fatalf("outcome.Error = %v, want nil", outcome.Error)
	}
	if outcome.Slashed != 0 {
		t.Errorf("outcome.Slashed = %d, want 0 (happy path)", outcome.Slashed)
	}
	if outcome.PaidToWorker <= 0 {
		t.Errorf("outcome.PaidToWorker = %d, want > 0", outcome.PaidToWorker)
	}
	if outcome.SlashFraction != 0 {
		t.Errorf("outcome.SlashFraction = %v, want 0", outcome.SlashFraction)
	}
	if outcome.Audit == nil {
		t.Fatalf("outcome.Audit = nil, want populated (ForceAudit was triggered)")
	}
	if !outcome.Audit.Pass {
		t.Errorf("outcome.Audit.Pass = false, want true (similarity should be 1.0)")
	}

	// ---- Step 7: On-chain assertion. The audit engine's OnchainPoster ran
	// during ForceAudit; the Audit contract storage must now reflect the pass.
	jobID32 := jobIDToBytes32(jobID)
	stored, err := auditContract.Outcomes(&bind.CallOpts{Context: ctx}, jobID32)
	if err != nil {
		t.Fatalf("Audit.Outcomes: %v", err)
	}
	if stored.PostedAt == 0 {
		t.Fatalf("on-chain outcome not posted: %+v", stored)
	}
	if !stored.Pass {
		t.Errorf("on-chain Pass = false, want true")
	}
	if stored.Worker != workerAddr {
		t.Errorf("on-chain worker = %s, want %s", stored.Worker.Hex(), workerAddr.Hex())
	}
	if stored.SimilarityBps < 9990 {
		t.Errorf("on-chain similarityBps = %d, want >= 9990 (clean pass)", stored.SimilarityBps)
	}
	if stored.SeverityBps != 0 {
		t.Errorf("on-chain severityBps = %d, want 0 (clean pass)", stored.SeverityBps)
	}
}
