package testharness_test

import (
	"context"
	"math/big"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/audit"
	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
	"github.com/sirus20x6/adamaton-core/p2p/federation"
	"github.com/sirus20x6/adamaton-core/p2p/iface"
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
// state machine against the REAL eth-backed Ledger + Audit engines (plus
// in-memory federation) with DeferSettlement=true. The orchestrator stops
// after the audit is posted on-chain; inline settlement is skipped so the
// v1.1 finalize-bot path can drive the eventual on-chain settle/release.
//
// The assertion surface spans three boundaries:
//
//   - In-memory: Outcome.Error == nil, Outcome.Slashed == 0,
//     Outcome.PaidToWorker == 0 (deferred), Outcome.SettlementPending == true.
//   - On-chain Audit: Audit.outcomes[jobID32].Pass == true (the audit
//     engine's OnchainPoster fired during ForceAudit).
//   - On-chain Ledger: Ledger.locks[jobID32] still records the worker +
//     publisher + stake + gross legs (lock NOT yet consumed because
//     settlement was deferred).
//
// This is the cross-cutting proof that the v1.1 partial-lifecycle —
// orchestrator submits, audit posts, lock stays escrowed — composes end-to-end
// on a happy path. The complementary
// TestE2E_Orchestrator_FullLifecycleWithFinalizeBot test continues the loop
// past the dispute window with the finalize-bot.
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

	// Top up the founder's working stake so lockForJob has room for both
	// legs (stake + gross). BootstrapGenesis seeds 1 ETH; deposit another
	// 2 ETH for headroom against the lock amounts below.
	ledger, err := client.Ledger()
	if err != nil {
		t.Fatalf("bind Ledger: %v", err)
	}
	depOpts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		t.Fatalf("deposit transact opts: %v", err)
	}
	depOpts.Value = new(big.Int).Mul(big.NewInt(2), new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)) // 2 ETH
	depTx, err := ledger.DepositStake(depOpts)
	if err != nil {
		t.Fatalf("depositStake: %v", err)
	}
	if _, err := signer.WaitMined(ctx, client.RPC(), depTx); err != nil {
		t.Fatalf("wait depositStake: %v", err)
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

	// ---- Step 3: Eth-backed Ledger + in-memory Federation. ----
	//
	// The Ledger is on-chain — every LockForJob, ReleaseFromJob, SettleJob
	// call lands on Anvil. The Federation stays in-memory because Phase 8.1
	// only swaps the ledger backend; federation's score/reputation curves
	// live in Go for now.
	//
	// Founder doubles as worker AND publisher: the on-chain Ledger requires
	// real ETH deposits in the worker's `available` balance to lock stake,
	// and in the publisher's balance to lock gross. Using one identity for
	// both lets us rely on BootstrapGenesis's 1-ETH working-stake deposit
	// plus the 2-ETH top-up above — no per-worker plumbing required.
	//
	// (The earlier in-memory test used Workers[0] and Publishers[0] because
	// ledger.DepositStakeAs is a map write. The on-chain ledger has no such
	// freebie — every dollar must be a real deposit.)
	ledEth := eth.NewLedger(client, signer)
	fed := federation.New()

	workerNodeID := verifierNodeID    // founder == worker
	publisherNodeID := verifierNodeID // founder == publisher (self-funded)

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

	// ---- Step 4: Orchestrator with eth-backed Ledger + DeferSettlement. ----
	prov := &stubProvider{vec: vec}
	cfg := orchestrator.OrchestratorConfig{
		StakeMultiplier: map[types.JobCategory]float64{
			types.JobEmbedding: 10.0,
			types.JobRerank:    10.0,
		},
		// Force every job through ForceAudit (otherwise SubmitJobForAudit
		// rolls probabilistically and the on-chain post might not happen).
		HighValueAuditThreshold: 0,
		// v1.1: defer settlement to the on-chain finalize-bot.
		DeferSettlement: true,
	}
	orch := &orchestrator.Orchestrator{
		Ledger:     ledEth,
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

	// ---- Step 6: In-memory assertions (deferred-settlement flavour). ----
	if outcome.Error != nil {
		t.Fatalf("outcome.Error = %v, want nil", outcome.Error)
	}
	if outcome.Slashed != 0 {
		t.Errorf("outcome.Slashed = %d, want 0 (happy path)", outcome.Slashed)
	}
	if outcome.PaidToWorker != 0 {
		t.Errorf("outcome.PaidToWorker = %d, want 0 (DeferSettlement=true)", outcome.PaidToWorker)
	}
	if !outcome.SettlementPending {
		t.Errorf("outcome.SettlementPending = false, want true (DeferSettlement=true)")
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

	// ---- Step 7: On-chain Audit assertion. The audit engine's OnchainPoster
	// ran during ForceAudit; the Audit contract storage must now reflect
	// the pass.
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
	if stored.Worker != verifierAddr {
		t.Errorf("on-chain worker = %s, want %s", stored.Worker.Hex(), verifierAddr.Hex())
	}
	if stored.SimilarityBps < 9990 {
		t.Errorf("on-chain similarityBps = %d, want >= 9990 (clean pass)", stored.SimilarityBps)
	}
	if stored.SeverityBps != 0 {
		t.Errorf("on-chain severityBps = %d, want 0 (clean pass)", stored.SeverityBps)
	}

	// ---- Step 8: On-chain Ledger assertion. Lock record must still be
	// present (DeferSettlement=true means the orchestrator did NOT consume
	// it via SettleJob/ReleaseFromJob; the finalize-bot will).
	lock, err := ledger.Locks(&bind.CallOpts{Context: ctx}, jobID32)
	if err != nil {
		t.Fatalf("Ledger.Locks: %v", err)
	}
	if lock.Worker != verifierAddr {
		t.Errorf("on-chain lock.Worker = %s, want %s", lock.Worker.Hex(), verifierAddr.Hex())
	}
	if lock.Publisher != verifierAddr {
		t.Errorf("on-chain lock.Publisher = %s, want %s", lock.Publisher.Hex(), verifierAddr.Hex())
	}
	if lock.StakeWei.Sign() <= 0 {
		t.Errorf("on-chain lock.StakeWei = %s, want > 0", lock.StakeWei.String())
	}
	if lock.GrossWei.Sign() <= 0 {
		t.Errorf("on-chain lock.GrossWei = %s, want > 0", lock.GrossWei.String())
	}

	// Audit.Finalized must still be false — the dispute window is open
	// and the finalize-bot hasn't run.
	finalizedNow, err := auditContract.Finalized(&bind.CallOpts{Context: ctx}, jobID32)
	if err != nil {
		t.Fatalf("Audit.Finalized: %v", err)
	}
	if finalizedNow {
		t.Errorf("Audit.Finalized = true, want false (window still open and finalize-bot has not run)")
	}
}
