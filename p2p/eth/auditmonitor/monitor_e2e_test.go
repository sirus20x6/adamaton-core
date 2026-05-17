package auditmonitor_test

import (
	"context"
	"encoding/hex"
	"encoding/json"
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
	"github.com/sirus20x6/adamaton-core/p2p/eth/auditmonitor"
	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// TestE2E_AuditMonitor_ObservesPostedOutcome stands up a real Anvil chain,
// deploys + bootstraps, drives one audit through the engine so an
// OutcomePosted event fires on-chain, and asserts the Monitor surfaces it
// through Outcomes() and the /outcomes HTTP endpoint.
//
// Skipped on hosts without anvil/forge/cmd-p2p-bootstrap (the harness
// helpers handle the skip).
func TestE2E_AuditMonitor_ObservesPostedOutcome(t *testing.T) {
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

	// Grant VERIFIER_ROLE to the verifier address so postOutcome's hasRole
	// check passes (the Audit contract requires recovered signers to hold
	// VERIFIER_ROLE — initialize() doesn't grant it).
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

	// The Monitor needs a WebSocket-backed RPC because go-ethereum's
	// abigen Watch* helpers don't fall back to HTTP filter polling —
	// they return "notifications not supported" on plain HTTP. Anvil
	// serves WS on the same port as HTTP, so just swap the scheme.
	wsURL := strings.Replace(a.URL, "http://", "ws://", 1)
	wsClient, err := eth.NewClient(ctx, wsURL, big.NewInt(a.ChainID), a.Contracts)
	if err != nil {
		t.Fatalf("ws client: %v", err)
	}
	t.Cleanup(wsClient.Close)

	monitor := auditmonitor.New(wsClient)
	if err := monitor.Start(ctx); err != nil {
		t.Fatalf("monitor Start: %v", err)
	}
	t.Cleanup(monitor.Stop)

	// Health check primes the rpcReachable cache for /health.
	if err := monitor.HealthCheck(ctx); err != nil {
		t.Fatalf("HealthCheck: %v", err)
	}

	// Build the audit engine with the verifier key + eth signer + signing
	// domain bound to this Audit contract, then post one passing outcome.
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

	jobID := types.JobID("job-monitor-e2e-1")
	job := types.Job{
		ID:        jobID,
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP32,
		Payload:   []byte("monitor sanity"),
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

	// Now poll the Monitor until it observes the event. Filter polling
	// ticks ~once per second on HTTP; 15s is comfortably above that.
	jobIDHex := hex.EncodeToString(jobIDToBytes32(jobID))
	if err := pollUntil(t, 15*time.Second, func() bool {
		for _, o := range monitor.Outcomes() {
			if o.JobID == jobIDHex {
				return o.Worker == strings.ToLower(workerAddr.Hex()) && o.Pass
			}
		}
		return false
	}); err != nil {
		t.Fatalf("monitor never observed OutcomePosted for jobId %s: %v", jobIDHex, err)
	}

	// Spot-check the structured snapshot.
	var observed *auditmonitor.Outcome
	for _, o := range monitor.Outcomes() {
		o := o
		if o.JobID == jobIDHex {
			observed = &o
			break
		}
	}
	if observed == nil {
		t.Fatalf("post-poll: outcome %s not in Outcomes()", jobIDHex)
	}
	if observed.SimilarityBps < 9990 {
		t.Errorf("similarity_bps = %d, want >= 9990 (clean match)", observed.SimilarityBps)
	}
	if observed.PostedBlock == 0 {
		t.Errorf("posted_block = 0, want non-zero")
	}
	if observed.PostedAt.IsZero() {
		t.Errorf("posted_at is zero")
	}

	// Verify the HTTP surface exposes the same outcome.
	mux := http.NewServeMux()
	monitor.RegisterRoutes(mux)

	hSrv := httptest.NewServer(mux)
	defer hSrv.Close()

	resp, err := http.Get(hSrv.URL + "/outcomes")
	if err != nil {
		t.Fatalf("GET /outcomes: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/outcomes status = %d, want 200", resp.StatusCode)
	}
	var httpOutcomes []auditmonitor.Outcome
	if err := json.NewDecoder(resp.Body).Decode(&httpOutcomes); err != nil {
		t.Fatalf("decode /outcomes body: %v", err)
	}
	found := false
	for _, o := range httpOutcomes {
		if o.JobID == jobIDHex && o.Pass {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("/outcomes did not include %s as pass=true; got %d outcomes", jobIDHex, len(httpOutcomes))
	}

	healthResp, err := http.Get(hSrv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer healthResp.Body.Close()
	if healthResp.StatusCode != http.StatusOK {
		t.Fatalf("/health status = %d, want 200", healthResp.StatusCode)
	}

	metricsResp, err := http.Get(hSrv.URL + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	defer metricsResp.Body.Close()
	body := make([]byte, 8192)
	n, _ := metricsResp.Body.Read(body)
	metricsText := string(body[:n])
	if !strings.Contains(metricsText, "adamaton_audit_outcomes_total") {
		t.Errorf("/metrics missing outcomes_total; got first 8k:\n%s", metricsText)
	}
	if !strings.Contains(metricsText, `pass="true"`) {
		t.Errorf("/metrics missing pass=true label; expected the just-posted outcome")
	}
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

// jobIDToBytes32 mirrors p2p/eth.jobIDToBytes32 (unexported there).
// Both must agree byte-for-byte or Outcomes lookup misses.
func jobIDToBytes32(id types.JobID) []byte {
	h := crypto.Keccak256Hash([]byte(string(id)))
	out := make([]byte, 32)
	copy(out, h[:32])
	return out
}
