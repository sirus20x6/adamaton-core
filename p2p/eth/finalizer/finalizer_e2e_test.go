package finalizer_test

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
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
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// TestE2E_Finalizer_FinalizesAfterWindow stands up a real Anvil chain,
// drives one audit through the engine so an OutcomePosted event fires,
// constructs a Finalizer, fast-forwards the chain past the dispute
// window via evm_increaseTime + evm_mine, calls Tick(), and asserts:
//
//   - Finalizer.Pending() snapshots the entry between post-and-finalize
//   - Tick() returns count=1
//   - Audit.finalized(jobID) == true on-chain
//   - Ledger paid the worker (available stake includes the gross minus tax)
//
// This is the central proof that the bot finalizes a real outcome
// end-to-end on the happy path.
func TestE2E_Finalizer_FinalizesAfterWindow(t *testing.T) {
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

	founderKey, err := crypto.HexToECDSA(strings.TrimPrefix(a.Accounts.Founder.PrivateKeyHex, "0x"))
	if err != nil {
		t.Fatalf("decode founder key: %v", err)
	}
	founderAddr := crypto.PubkeyToAddress(founderKey.PublicKey)
	chainID := big.NewInt(a.ChainID)

	// Grant VERIFIER_ROLE so postOutcome's hasRole check passes.
	if err := grantVerifierRole(ctx, httpClient, signer, founderAddr); err != nil {
		t.Fatalf("grant VERIFIER_ROLE: %v", err)
	}

	// The bootstrap deposited 1 ETH of working stake for the founder.
	// We need extra room in `available` so lockForJob can move stake +
	// gross out of available into locked. Deposit another 2 ETH so we
	// have headroom for both the worker stake (0.1 ETH) and the
	// publisher's gross (0.5 ETH).
	if err := depositStake(ctx, httpClient, signer, ethWei(2)); err != nil {
		t.Fatalf("deposit extra stake: %v", err)
	}

	// Build a WebSocket-backed client for the Finalizer's subscription
	// path. Anvil serves WS on the same port as HTTP.
	wsURL := strings.Replace(a.URL, "http://", "ws://", 1)
	wsClient, err := eth.NewClient(ctx, wsURL, chainID, a.Contracts)
	if err != nil {
		t.Fatalf("ws client: %v", err)
	}
	t.Cleanup(wsClient.Close)

	finCfg := finalizer.DefaultConfig()
	finCfg.Client = wsClient
	finCfg.AuditAddress = a.Contracts.Audit
	finCfg.SignerKey = founderKey
	finCfg.ChainID = chainID
	// Read the real DISPUTE_WINDOW from chain to exercise the cached-read
	// path; the test still skips it via evm_increaseTime below.
	fin, err := finalizer.New(finCfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := fin.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(fin.Stop)

	// Lock for the test job. Founder doubles as worker and publisher
	// (the DeployAnvil script grants ORCHESTRATOR_ROLE to the founder).
	// We do this AFTER Start so the subscription is in place before the
	// OutcomePosted event fires — otherwise the live Watch* misses it.
	jobIDStr := types.JobID("job-finalize-e2e-1")
	jobID32 := jobIDToBytes32(jobIDStr)
	stakeWei := milliEthWei(100) // 0.1 ETH
	grossWei := milliEthWei(500) // 0.5 ETH
	if err := lockForJob(ctx, httpClient, signer, founderAddr, founderAddr, jobID32, stakeWei, grossWei); err != nil {
		t.Fatalf("lockForJob: %v", err)
	}

	// Capture the worker's available balance BEFORE the audit settles so
	// we can compare. settleJob credits stake + (gross - networkTax - poolTax)
	// back to the worker.
	availableBefore, err := getStakeAvailable(ctx, httpClient, founderAddr)
	if err != nil {
		t.Fatalf("getStake(before): %v", err)
	}

	// Drive the audit engine — same recipe as audit_post_e2e_test.go.
	auditAddrBytes := [20]byte(a.Contracts.Audit)
	engine := audit.NewEngineWithSeed(7,
		audit.WithVerifierKey(founderKey),
		audit.WithSigner(eth.NewAuditSigner(founderKey)),
		audit.WithSigningDomain(chainID, auditAddrBytes),
	)
	engine.SetOnchainPoster(eth.NewAuditPoster(httpClient, signer))

	verifierNodeID := types.NodeID(strings.ToLower(founderAddr.Hex()))
	if err := engine.RegisterVerifier(verifierNodeID, 1, ""); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}

	vec := make([]float32, 8)
	for i := range vec {
		vec[i] = float32(i+1) / 10.0
	}
	engine.SetReferenceComputer(&audit.MockRefComputer{EmbeddingValue: vec})

	job := types.Job{
		ID:        jobIDStr,
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP32,
		Payload:   []byte("finalize sanity"),
		Worker:    verifierNodeID,
	}
	receipt := types.JobReceipt{
		JobID:  jobIDStr,
		Worker: verifierNodeID,
		Output: audit.SerializeEmbedding(vec),
	}
	outcome, err := engine.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if !outcome.Pass {
		t.Fatalf("expected outcome.Pass=true; got %+v", outcome)
	}

	// Drain the async error channel so the bot doesn't deadlock on a
	// full buffer.
	doneErrs := make(chan struct{})
	go func() {
		defer close(doneErrs)
		for err := range fin.Errors() {
			t.Logf("finalizer async err: %v", err)
		}
	}()

	if err := fin.HealthCheck(ctx); err != nil {
		t.Fatalf("HealthCheck: %v", err)
	}

	// Wait for the OutcomePosted event to land in the subscription
	// pipeline. ForceAudit already submitted+mined the postOutcome tx,
	// but the WS subscription is a separate goroutine; give it a
	// moment.
	jobIDHex := hex.EncodeToString(jobID32[:])
	if err := pollUntil(t, 5*time.Second, func() bool {
		for _, p := range fin.Pending() {
			if p.JobID == jobIDHex {
				return p.FinalizesAt.After(p.PostedAt)
			}
		}
		return false
	}); err != nil {
		t.Fatalf("finalizer never observed OutcomePosted for jobId %s within 5s; pending=%+v", jobIDHex, fin.Pending())
	}

	// Sanity-check the pending snapshot before we time-skip.
	if got := fin.OutcomesObserved(); got < 1 {
		t.Errorf("OutcomesObserved() = %d, want >= 1", got)
	}

	// Time-skip the dispute window. evm_increaseTime bumps the chain
	// clock by N seconds; evm_mine forces a block so subsequent calls
	// (including the eth_estimateGas under audit.Finalize) see the new
	// block.timestamp.
	disputeSecs := int64(fin.DisputeWindow() / time.Second)
	if disputeSecs <= 0 {
		t.Fatalf("DisputeWindow() = %s, want > 0", fin.DisputeWindow())
	}
	if err := skipTime(ctx, httpClient, disputeSecs+10); err != nil {
		t.Fatalf("skipTime: %v", err)
	}

	// Tick. Expect exactly one finalization.
	finalized, err := fin.Tick(ctx)
	if err != nil {
		t.Fatalf("Tick: %v", err)
	}
	if finalized != 1 {
		t.Errorf("Tick finalized = %d, want 1; pending=%+v", finalized, fin.Pending())
	}

	// On-chain assertion: Audit.finalized(jobID) must be true.
	auditContract, err := httpClient.Audit()
	if err != nil {
		t.Fatalf("bind Audit: %v", err)
	}
	finalizedNow, err := auditContract.Finalized(&bind.CallOpts{Context: ctx}, jobID32)
	if err != nil {
		t.Fatalf("Audit.Finalized: %v", err)
	}
	if !finalizedNow {
		t.Errorf("Audit.finalized(%s) = false, want true after Tick()", jobIDHex)
	}

	// Ledger settlement assertion. settleJob releases the worker's
	// locked stake AND pays paidWei = grossWei - networkTax - poolTax.
	// We assert the available balance went UP relative to its
	// post-lockForJob value by stakeWei + (grossWei - taxes).
	availableAfter, err := getStakeAvailable(ctx, httpClient, founderAddr)
	if err != nil {
		t.Fatalf("getStake(after): %v", err)
	}
	delta := new(big.Int).Sub(availableAfter, availableBefore)
	// The default genesis sets NetworkTaxBps=100 (1%). The pool tax is
	// defaultPoolTaxBps which is 0 by default in Audit.sol. So paid =
	// gross * 0.99. Expected delta = stake + paid.
	expectedPaid := new(big.Int).Mul(grossWei, big.NewInt(9900))
	expectedPaid.Quo(expectedPaid, big.NewInt(10000))
	expectedDelta := new(big.Int).Add(stakeWei, expectedPaid)
	if delta.Cmp(expectedDelta) != 0 {
		t.Errorf("worker available delta = %s, want %s (stake %s + paid %s)",
			delta.String(), expectedDelta.String(), stakeWei.String(), expectedPaid.String())
	}

	// HTTP surface smoke test.
	mux := http.NewServeMux()
	fin.RegisterRoutes(mux)
	hSrv := httptest.NewServer(mux)
	defer hSrv.Close()

	resp, err := http.Get(hSrv.URL + "/pending")
	if err != nil {
		t.Fatalf("GET /pending: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/pending status = %d, want 200", resp.StatusCode)
	}
	var httpPending []finalizer.PendingJob
	if err := json.NewDecoder(resp.Body).Decode(&httpPending); err != nil {
		t.Fatalf("decode /pending: %v", err)
	}
	// After the successful finalize, the pending list should be empty.
	for _, p := range httpPending {
		if p.JobID == jobIDHex {
			t.Errorf("/pending still includes finalized jobId %s", jobIDHex)
		}
	}

	metricsResp, err := http.Get(hSrv.URL + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	defer metricsResp.Body.Close()
	body := make([]byte, 16384)
	n, _ := metricsResp.Body.Read(body)
	metricsText := string(body[:n])
	if !strings.Contains(metricsText, "adamaton_finalizer_outcomes_observed_total") {
		t.Errorf("/metrics missing outcomes_observed_total; got:\n%s", metricsText)
	}
	if !strings.Contains(metricsText, `result="success"`) {
		t.Errorf("/metrics missing result=success label after one finalization")
	}
}

// TestE2E_Finalizer_WindowOpen verifies that a Tick before the dispute
// window closes does NOT touch the chain (no successful finalize), and
// the entry stays pending. We exercise the on-chain-revert path by
// using DisputeWindowOverride=0 to force the bot to think the deadline
// has passed locally, while the contract still has the real 24h window
// — so finalize() reverts with WindowOpen.
//
// This double-checks two things at once:
//   - The bot doesn't crash on a WindowOpen revert.
//   - The result="window_open" label gets exercised.
func TestE2E_Finalizer_WindowOpen(t *testing.T) {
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

	founderKey, err := crypto.HexToECDSA(strings.TrimPrefix(a.Accounts.Founder.PrivateKeyHex, "0x"))
	if err != nil {
		t.Fatalf("decode founder key: %v", err)
	}
	founderAddr := crypto.PubkeyToAddress(founderKey.PublicKey)
	chainID := big.NewInt(a.ChainID)

	if err := grantVerifierRole(ctx, httpClient, signer, founderAddr); err != nil {
		t.Fatalf("grant VERIFIER_ROLE: %v", err)
	}
	if err := depositStake(ctx, httpClient, signer, ethWei(2)); err != nil {
		t.Fatalf("deposit extra stake: %v", err)
	}

	wsURL := strings.Replace(a.URL, "http://", "ws://", 1)
	wsClient, err := eth.NewClient(ctx, wsURL, chainID, a.Contracts)
	if err != nil {
		t.Fatalf("ws client: %v", err)
	}
	t.Cleanup(wsClient.Close)

	// Local deadline 1ns — every tick after t=0 thinks the window is
	// closed. But we do NOT call evm_increaseTime, so the contract
	// still rejects with WindowOpen.
	finCfg := finalizer.DefaultConfig()
	finCfg.Client = wsClient
	finCfg.AuditAddress = a.Contracts.Audit
	finCfg.SignerKey = founderKey
	finCfg.ChainID = chainID
	finCfg.DisputeWindowOverride = 1 * time.Nanosecond
	fin, err := finalizer.New(finCfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := fin.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(fin.Stop)

	// AFTER Start so the subscription catches the OutcomePosted event.
	jobIDStr := types.JobID("job-finalize-window-open-1")
	jobID32 := jobIDToBytes32(jobIDStr)
	if err := lockForJob(ctx, httpClient, signer, founderAddr, founderAddr, jobID32, milliEthWei(100), milliEthWei(500)); err != nil {
		t.Fatalf("lockForJob: %v", err)
	}

	auditAddrBytes := [20]byte(a.Contracts.Audit)
	engine := audit.NewEngineWithSeed(7,
		audit.WithVerifierKey(founderKey),
		audit.WithSigner(eth.NewAuditSigner(founderKey)),
		audit.WithSigningDomain(chainID, auditAddrBytes),
	)
	engine.SetOnchainPoster(eth.NewAuditPoster(httpClient, signer))
	verifierNodeID := types.NodeID(strings.ToLower(founderAddr.Hex()))
	if err := engine.RegisterVerifier(verifierNodeID, 1, ""); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}
	vec := make([]float32, 8)
	for i := range vec {
		vec[i] = float32(i+1) / 10.0
	}
	engine.SetReferenceComputer(&audit.MockRefComputer{EmbeddingValue: vec})

	job := types.Job{
		ID:        jobIDStr,
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP32,
		Payload:   []byte("window-open sanity"),
		Worker:    verifierNodeID,
	}
	receipt := types.JobReceipt{
		JobID:  jobIDStr,
		Worker: verifierNodeID,
		Output: audit.SerializeEmbedding(vec),
	}
	if _, err := engine.ForceAudit(job, receipt); err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}

	doneErrs := make(chan struct{})
	go func() {
		defer close(doneErrs)
		for err := range fin.Errors() {
			t.Logf("finalizer async err: %v", err)
		}
	}()

	jobIDHex := hex.EncodeToString(jobID32[:])
	if err := pollUntil(t, 5*time.Second, func() bool {
		for _, p := range fin.Pending() {
			if p.JobID == jobIDHex {
				return true
			}
		}
		return false
	}); err != nil {
		t.Fatalf("finalizer never observed OutcomePosted within 5s")
	}

	// Tick. The local deadline is past (1ns window) but the on-chain
	// deadline is 24h. Expect 0 finalized and a window_open metric tick.
	finalized, err := fin.Tick(ctx)
	if err != nil {
		t.Fatalf("Tick: %v", err)
	}
	if finalized != 0 {
		t.Errorf("Tick finalized = %d, want 0 (chain still in window)", finalized)
	}

	// The pending entry must still be there for a future retry.
	stillPending := false
	for _, p := range fin.Pending() {
		if p.JobID == jobIDHex {
			stillPending = true
			break
		}
	}
	if !stillPending {
		t.Errorf("pending lost jobId %s after WindowOpen revert; should retry next tick", jobIDHex)
	}

	// Confirm the chain is consistent — Audit.finalized must still be false.
	auditContract, err := httpClient.Audit()
	if err != nil {
		t.Fatalf("bind Audit: %v", err)
	}
	finalizedNow, err := auditContract.Finalized(&bind.CallOpts{Context: ctx}, jobID32)
	if err != nil {
		t.Fatalf("Audit.Finalized: %v", err)
	}
	if finalizedNow {
		t.Errorf("Audit.finalized(%s) = true, but tick should NOT have succeeded against the live window", jobIDHex)
	}
}

// ─────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────

// grantVerifierRole grants VERIFIER_ROLE to addr (Anvil's founder == admin).
func grantVerifierRole(ctx context.Context, client *eth.Client, signer *eth.Signer, addr common.Address) error {
	auditContract, err := client.Audit()
	if err != nil {
		return fmt.Errorf("bind Audit: %w", err)
	}
	verifierRole, err := auditContract.VERIFIERROLE(&bind.CallOpts{Context: ctx})
	if err != nil {
		return fmt.Errorf("read VERIFIER_ROLE: %w", err)
	}
	opts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		return fmt.Errorf("transact opts: %w", err)
	}
	tx, err := auditContract.GrantRole(opts, verifierRole, addr)
	if err != nil {
		return fmt.Errorf("grantRole: %w", err)
	}
	if _, err := signer.WaitMined(ctx, client.RPC(), tx); err != nil {
		return fmt.Errorf("wait grantRole: %w", err)
	}
	return nil
}

// depositStake calls Ledger.depositStake{value: weiAmount}() on behalf
// of the signer. The deposited wei moves into the signer's available
// balance.
func depositStake(ctx context.Context, client *eth.Client, signer *eth.Signer, weiAmount *big.Int) error {
	ledger, err := client.Ledger()
	if err != nil {
		return fmt.Errorf("bind Ledger: %w", err)
	}
	opts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		return fmt.Errorf("transact opts: %w", err)
	}
	opts.Value = weiAmount
	tx, err := ledger.DepositStake(opts)
	if err != nil {
		return fmt.Errorf("DepositStake: %w", err)
	}
	if _, err := signer.WaitMined(ctx, client.RPC(), tx); err != nil {
		return fmt.Errorf("wait DepositStake: %w", err)
	}
	return nil
}

// lockForJob calls Ledger.lockForJob — requires ORCHESTRATOR_ROLE. The
// signer must hold that role (Anvil founder does via DeployAnvil.s.sol).
func lockForJob(
	ctx context.Context,
	client *eth.Client,
	signer *eth.Signer,
	worker, publisher common.Address,
	jobID [32]byte,
	stakeWei, grossWei *big.Int,
) error {
	ledger, err := client.Ledger()
	if err != nil {
		return fmt.Errorf("bind Ledger: %w", err)
	}
	opts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		return fmt.Errorf("transact opts: %w", err)
	}
	tx, err := ledger.LockForJob(opts, worker, publisher, jobID, stakeWei, grossWei)
	if err != nil {
		return fmt.Errorf("LockForJob: %w", err)
	}
	if _, err := signer.WaitMined(ctx, client.RPC(), tx); err != nil {
		return fmt.Errorf("wait LockForJob: %w", err)
	}
	return nil
}

// getStakeAvailable returns the available wei for node.
func getStakeAvailable(ctx context.Context, client *eth.Client, node common.Address) (*big.Int, error) {
	ledger, err := client.Ledger()
	if err != nil {
		return nil, fmt.Errorf("bind Ledger: %w", err)
	}
	st, err := ledger.GetStake(&bind.CallOpts{Context: ctx}, node)
	if err != nil {
		return nil, fmt.Errorf("GetStake: %w", err)
	}
	return st.Available, nil
}

// skipTime fast-forwards Anvil's clock by deltaSecs then mines one
// block to bake the new timestamp into chain state. Subsequent
// eth_call / eth_estimateGas use the new block.timestamp, so
// finalize() sees the dispute window as closed.
//
// The RPC dance — `evm_increaseTime` then `evm_mine` — is the standard
// Hardhat/Anvil time-skip incantation. We thread it through the
// underlying *rpc.Client (obtained via ethclient's .Client() accessor).
func skipTime(ctx context.Context, client *eth.Client, deltaSecs int64) error {
	raw := client.RPC().Client()
	if raw == nil {
		return fmt.Errorf("ethclient: nil raw rpc handle")
	}
	var ignored any
	if err := raw.CallContext(ctx, &ignored, "evm_increaseTime", deltaSecs); err != nil {
		return fmt.Errorf("evm_increaseTime: %w", err)
	}
	if err := raw.CallContext(ctx, &ignored, "evm_mine"); err != nil {
		return fmt.Errorf("evm_mine: %w", err)
	}
	return nil
}

// pollUntil retries fn every 200ms until it returns true or deadline
// elapses. Returns an error iff the deadline expires.
func pollUntil(t *testing.T, deadline time.Duration, fn func() bool) error {
	t.Helper()
	end := time.Now().Add(deadline)
	for time.Now().Before(end) {
		if fn() {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return errPollDeadline
}

var errPollDeadline = pollErr("poll deadline exceeded")

type pollErr string

func (e pollErr) Error() string { return string(e) }

// jobIDToBytes32 mirrors p2p/eth.jobIDToBytes32 (unexported there). Both
// must agree byte-for-byte or the audit poster and finalizer see
// different keys.
func jobIDToBytes32(id types.JobID) [32]byte {
	var out [32]byte
	h := crypto.Keccak256Hash([]byte(string(id)))
	copy(out[:], h[:32])
	return out
}

// ethWei returns n * 1e18 as *big.Int.
func ethWei(n int64) *big.Int {
	return new(big.Int).Mul(big.NewInt(n), new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
}

// milliEthWei returns n * 1e15 as *big.Int (n milliETH).
func milliEthWei(n int64) *big.Int {
	return new(big.Int).Mul(big.NewInt(n), new(big.Int).Exp(big.NewInt(10), big.NewInt(15), nil))
}

// Compile-time guard that we depend on every imported package.
var _ = (*ecdsa.PrivateKey)(nil)
