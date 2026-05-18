package testharness_test

import (
	"context"
	"encoding/hex"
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
	"github.com/sirus20x6/adamaton-core/p2p/eth/finalizer"
	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
	"github.com/sirus20x6/adamaton-core/p2p/federation"
	"github.com/sirus20x6/adamaton-core/p2p/orchestrator"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// TestE2E_Orchestrator_FullLifecycleWithFinalizeBot is the headline Phase 8.1
// proof: the entire v1.1 loop closes with NO hand-wired settlement.
//
//	step A: orchestrator submits a job with DeferSettlement=true.
//	step B: on-chain Audit.OutcomePosted fires; Ledger.locks[jobID] is escrowed.
//	step C: the Finalizer is constructed against the same Anvil chain.
//	step D: the OutcomePosted event lands in Finalizer.Pending().
//	step E: evm_increaseTime + evm_mine skip past the dispute window.
//	step F: Finalizer.Tick() submits Audit.finalize(jobID); the contract
//	        internally calls Ledger.settleJob which consumes the lock,
//	        credits the worker, and emits JobSettled.
//	step G: assertions: Audit.Finalized(jobID) == true, Ledger.GetStake
//	        reflects the payout, lock record is gone (or JobSettled fired).
//
// This proves the v1.1 contract: orchestrators can defer settlement to
// the finalize-bot and the dispute-window-then-settle path drives the
// chain end-to-end. Nothing in this test calls SettleJob directly; the
// only "test-only" artifact is the evm_increaseTime call.
func TestE2E_Orchestrator_FullLifecycleWithFinalizeBot(t *testing.T) {
	// ---- Step 1: Anvil + deploy + genesis bootstrap. ----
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
	httpClient, err := a.Client(ctx)
	if err != nil {
		t.Fatalf("anvil http client: %v", err)
	}
	t.Cleanup(httpClient.Close)
	signer, err := a.FounderSigner()
	if err != nil {
		t.Fatalf("founder signer: %v", err)
	}

	// Founder key doubles as verifier and worker identity for this
	// single-node deploy.
	founderKey, err := crypto.HexToECDSA(strings.TrimPrefix(a.Accounts.Founder.PrivateKeyHex, "0x"))
	if err != nil {
		t.Fatalf("decode founder key: %v", err)
	}
	founderAddr := crypto.PubkeyToAddress(founderKey.PublicKey)
	chainID := big.NewInt(a.ChainID)

	// Grant VERIFIER_ROLE so postOutcome's hasRole check passes.
	auditContract, err := httpClient.Audit()
	if err != nil {
		t.Fatalf("bind Audit: %v", err)
	}
	verifierRole, err := auditContract.VERIFIERROLE(&bind.CallOpts{Context: ctx})
	if err != nil {
		t.Fatalf("Audit.VERIFIER_ROLE: %v", err)
	}
	grantOpts, err := signer.TransactOpts(ctx, httpClient.RPC())
	if err != nil {
		t.Fatalf("transact opts: %v", err)
	}
	grantTx, err := auditContract.GrantRole(grantOpts, verifierRole, founderAddr)
	if err != nil {
		t.Fatalf("grantRole: %v", err)
	}
	if _, err := signer.WaitMined(ctx, httpClient.RPC(), grantTx); err != nil {
		t.Fatalf("wait grantRole: %v", err)
	}

	// Top up working stake. BootstrapGenesis seeds 1 ETH; 2 ETH more buys
	// us plenty of headroom for the lockForJob legs below.
	ledger, err := httpClient.Ledger()
	if err != nil {
		t.Fatalf("bind Ledger: %v", err)
	}
	depOpts, err := signer.TransactOpts(ctx, httpClient.RPC())
	if err != nil {
		t.Fatalf("deposit transact opts: %v", err)
	}
	depOpts.Value = ethWei2(2)
	depTx, err := ledger.DepositStake(depOpts)
	if err != nil {
		t.Fatalf("depositStake: %v", err)
	}
	if _, err := signer.WaitMined(ctx, httpClient.RPC(), depTx); err != nil {
		t.Fatalf("wait depositStake: %v", err)
	}

	// ---- Step 2: WebSocket client for the Finalizer's live subscription. ----
	wsURL := strings.Replace(a.URL, "http://", "ws://", 1)
	wsClient, err := eth.NewClient(ctx, wsURL, chainID, a.Contracts)
	if err != nil {
		t.Fatalf("ws client: %v", err)
	}
	t.Cleanup(wsClient.Close)

	// ---- Step 3: Audit engine wired with eth signer + poster (HTTP). ----
	auditAddrBytes := [20]byte(a.Contracts.Audit)
	auditEngine := audit.NewEngineWithSeed(7,
		audit.WithVerifierKey(founderKey),
		audit.WithSigner(eth.NewAuditSigner(founderKey)),
		audit.WithSigningDomain(chainID, auditAddrBytes),
	)
	auditEngine.SetOnchainPoster(eth.NewAuditPoster(httpClient, signer))

	verifierNodeID := types.NodeID(strings.ToLower(founderAddr.Hex()))
	if err := auditEngine.RegisterVerifier(verifierNodeID, 1, ""); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}

	vec := make([]float32, 8)
	for i := range vec {
		vec[i] = float32(i+1) / 10.0
	}
	auditEngine.SetReferenceComputer(&audit.MockRefComputer{EmbeddingValue: vec})

	// ---- Step 4: Eth-backed Ledger + in-memory Federation. ----
	ledEth := eth.NewLedger(httpClient, signer)
	fed := federation.New()
	workerNodeID := verifierNodeID
	publisherNodeID := verifierNodeID

	// Warm up the worker's reputation cap so the orchestrator doesn't
	// reject with ErrReputationCapInsufficient.
	for i := 0; i < 100; i++ {
		err := fed.OnAuditOutcome(types.AuditOutcome{
			ID:          types.AuditID("warmup-fin-" + strconv.Itoa(i)),
			JobID:       types.JobID("warmup-fin-job-" + strconv.Itoa(i)),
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

	// ---- Step 5: Finalizer construction + Start BEFORE the orchestrator
	// submits, so the WebSocket subscription is live when OutcomePosted
	// fires. Use DisputeWindowOverride=1ns to make Tick consider the
	// outcome due immediately AFTER the chain timestamp advances past it
	// via evm_increaseTime. ----
	//
	// We use the real DISPUTE_WINDOW to exercise the full path. The chain
	// clock will be advanced via evm_increaseTime; the bot's local view
	// (also driven by HeaderByNumber inside Tick) will agree.
	finCfg := finalizer.DefaultConfig()
	finCfg.Client = wsClient
	finCfg.AuditAddress = a.Contracts.Audit
	finCfg.SignerKey = founderKey
	finCfg.ChainID = chainID
	fin, err := finalizer.New(finCfg)
	if err != nil {
		t.Fatalf("finalizer.New: %v", err)
	}
	if err := fin.Start(ctx); err != nil {
		t.Fatalf("finalizer.Start: %v", err)
	}
	t.Cleanup(fin.Stop)

	// Drain the async error channel so the bot doesn't deadlock on a
	// full buffer.
	doneErrs := make(chan struct{})
	go func() {
		defer close(doneErrs)
		for err := range fin.Errors() {
			t.Logf("finalizer async err: %v", err)
		}
	}()

	// ---- Step 6: Capture pre-settle stake so we can verify the payout. ----
	stakeBefore, err := ledger.GetStake(&bind.CallOpts{Context: ctx}, founderAddr)
	if err != nil {
		t.Fatalf("GetStake(before): %v", err)
	}

	// ---- Step 7: Orchestrator with DeferSettlement=true. ----
	prov := &stubProvider{vec: vec}
	cfg := orchestrator.OrchestratorConfig{
		StakeMultiplier: map[types.JobCategory]float64{
			types.JobEmbedding: 10.0,
			types.JobRerank:    10.0,
		},
		HighValueAuditThreshold: 0,
		DeferSettlement:         true,
	}
	orch := &orchestrator.Orchestrator{
		Ledger:     ledEth,
		Audit:      auditEngine,
		Federation: fed,
		Provider:   prov,
		Config:     cfg,
	}

	// ---- Step 8: Submit the job. orchestrator.Submit calls:
	//        LockForJob (on-chain) → Run (stub) → ForceAudit (on-chain post)
	//        and then STOPS (DeferSettlement=true). ----
	jobID := types.JobID("job-e2e-orch-fin-1")
	job := types.Job{
		ID:        jobID,
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP32,
		Payload:   []byte("finalize the loop"),
		Value:     1 * types.USDC,
		OfferedAt: time.Now(),
		Publisher: publisherNodeID,
		Worker:    workerNodeID,
	}
	outcome, err := orch.Submit(job)
	if err != nil {
		t.Fatalf("orch.Submit: %v (outcome=%+v)", err, outcome)
	}
	if outcome.Error != nil {
		t.Fatalf("outcome.Error = %v, want nil", outcome.Error)
	}
	if !outcome.SettlementPending {
		t.Fatalf("outcome.SettlementPending = false, want true (DeferSettlement=true)")
	}
	if outcome.PaidToWorker != 0 {
		t.Errorf("outcome.PaidToWorker = %d, want 0 (DeferSettlement=true)", outcome.PaidToWorker)
	}
	if outcome.Audit == nil || !outcome.Audit.Pass {
		t.Fatalf("outcome.Audit not a clean pass: %+v", outcome.Audit)
	}

	jobID32 := jobIDToBytes32(jobID)
	jobIDHex := hex.EncodeToString(jobID32[:])

	// ---- Step 9: On-chain confirmation that OutcomePosted fired and the
	// lock record is in place (defer guarantees no inline settle). ----
	stored, err := auditContract.Outcomes(&bind.CallOpts{Context: ctx}, jobID32)
	if err != nil {
		t.Fatalf("Audit.Outcomes: %v", err)
	}
	if stored.PostedAt == 0 || !stored.Pass {
		t.Fatalf("Audit.Outcomes after Submit: %+v; expected pass=true posted!=0", stored)
	}
	lock, err := ledger.Locks(&bind.CallOpts{Context: ctx}, jobID32)
	if err != nil {
		t.Fatalf("Ledger.Locks: %v", err)
	}
	if lock.Worker == zeroAddr || lock.StakeWei.Sign() <= 0 || lock.GrossWei.Sign() <= 0 {
		t.Fatalf("Ledger.Locks pre-finalize empty/zero: %+v", lock)
	}

	// ---- Step 10: Wait for the OutcomePosted event to land in the
	// Finalizer's pending map. The subscription was Start'd before the
	// audit was posted, so the live watcher should pick it up. ----
	if err := pollUntilFin(t, 5*time.Second, func() bool {
		for _, p := range fin.Pending() {
			if p.JobID == jobIDHex {
				return p.FinalizesAt.After(p.PostedAt)
			}
		}
		return false
	}); err != nil {
		t.Fatalf("finalizer never observed OutcomePosted for jobId %s within 5s; pending=%+v", jobIDHex, fin.Pending())
	}

	// ---- Step 11: Skip past the dispute window. ----
	disputeSecs := int64(fin.DisputeWindow() / time.Second)
	if disputeSecs <= 0 {
		t.Fatalf("DisputeWindow() = %s, want > 0", fin.DisputeWindow())
	}
	if err := skipTimeFin(ctx, httpClient, disputeSecs+10); err != nil {
		t.Fatalf("skipTime: %v", err)
	}

	// ---- Step 12: Tick the finalizer. Expect exactly one finalization. ----
	finalized, err := fin.Tick(ctx)
	if err != nil {
		t.Fatalf("Tick: %v", err)
	}
	if finalized != 1 {
		t.Fatalf("Tick finalized = %d, want 1; pending=%+v", finalized, fin.Pending())
	}

	// ---- Step 13: On-chain assertions for end-state. ----

	// Audit.finalized(jobID) must be true.
	finalizedNow, err := auditContract.Finalized(&bind.CallOpts{Context: ctx}, jobID32)
	if err != nil {
		t.Fatalf("Audit.Finalized: %v", err)
	}
	if !finalizedNow {
		t.Errorf("Audit.Finalized(%s) = false, want true after Tick()", jobIDHex)
	}

	// Ledger.locks[jobID] must be cleared (settleJob deletes the record
	// when it consumes the lock).
	lockAfter, err := ledger.Locks(&bind.CallOpts{Context: ctx}, jobID32)
	if err != nil {
		t.Fatalf("Ledger.Locks (after): %v", err)
	}
	if lockAfter.Worker != zeroAddr || lockAfter.StakeWei.Sign() != 0 || lockAfter.GrossWei.Sign() != 0 {
		t.Errorf("Ledger.Locks(%s) still populated after finalize: %+v", jobIDHex, lockAfter)
	}

	// Ledger.getStake(worker) must reflect the payout. Because the founder
	// is BOTH worker and publisher in this single-node deploy, the lock
	// pulled (stake + gross) out of `available` at LockForJob time and
	// settleJob credited (stake + paid) back, where paid = gross * (1 -
	// networkTax). Net delta is therefore (paid - gross) = -tax. With the
	// default genesis NetworkTaxBps=100 (1%) and defaultPoolTaxBps=0 in
	// Audit.sol, the delta is -0.01 * gross.
	//
	// (If worker and publisher were distinct identities, you'd expect the
	// worker's available to rise by `stake + paid` and the publisher's to
	// stay flat post-lock. Single-node collapses both into one balance.)
	stakeAfter, err := ledger.GetStake(&bind.CallOpts{Context: ctx}, founderAddr)
	if err != nil {
		t.Fatalf("GetStake(after): %v", err)
	}
	delta := new(big.Int).Sub(stakeAfter.Available, stakeBefore.Available)
	// expectedDelta = paid - gross = -tax = -gross * 100bps / 10000bps
	expectedTax := new(big.Int).Mul(lock.GrossWei, big.NewInt(100))
	expectedTax.Quo(expectedTax, big.NewInt(10000))
	expectedDelta := new(big.Int).Neg(expectedTax)
	if delta.Cmp(expectedDelta) != 0 {
		t.Errorf("worker available delta = %s, want %s (single-node collapse: paid - gross = -tax)",
			delta.String(), expectedDelta.String())
	}
	// Sanity: lockedTotal must be 0 after the lock is consumed.
	if stakeAfter.LockedTotal.Sign() != 0 {
		t.Errorf("Ledger.getStake.lockedTotal = %s, want 0 after finalize", stakeAfter.LockedTotal.String())
	}

	// Wait until the cleanup goroutines flush. The error drain channel
	// closes when fin.Errors() does (i.e. when fin.Stop runs in t.Cleanup);
	// we don't synchronize on it here but the close path is wired.
	_ = doneErrs
}

// pollUntilFin retries fn every 200ms until it returns true or deadline
// elapses. The "Fin" suffix is to avoid name collisions with helpers
// defined in audit_post_*_e2e_test.go (these tests share the same
// testharness_test package).
func pollUntilFin(t *testing.T, deadline time.Duration, fn func() bool) error {
	t.Helper()
	end := time.Now().Add(deadline)
	for time.Now().Before(end) {
		if fn() {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return errPollDeadlineFin
}

var errPollDeadlineFin = pollErrFin("poll deadline exceeded")

type pollErrFin string

func (e pollErrFin) Error() string { return string(e) }

// skipTimeFin fast-forwards Anvil's clock by deltaSecs then mines one
// block to bake the new timestamp into chain state. Same incantation as
// finalizer_e2e_test.go's skipTime helper, lifted here so the testharness
// package doesn't have to export it.
func skipTimeFin(ctx context.Context, client *eth.Client, deltaSecs int64) error {
	raw := client.RPC().Client()
	if raw == nil {
		return errPollDeadlineFin
	}
	var ignored any
	if err := raw.CallContext(ctx, &ignored, "evm_increaseTime", deltaSecs); err != nil {
		return err
	}
	return raw.CallContext(ctx, &ignored, "evm_mine")
}

// ethWei2 returns n * 1e18 as a *big.Int. Local helper to avoid colliding
// with package-private helpers used by other tests in this directory.
func ethWei2(n int64) *big.Int {
	return new(big.Int).Mul(big.NewInt(n), new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
}

// zeroAddr is the conventional all-zero common.Address; used to detect a
// deleted lock record on Ledger.locks(jobID).
var zeroAddr = common.Address{}
