package ledgermonitor_test

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/ledgermonitor"
	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
)

// TestE2E_LedgerMonitor stands up a real Anvil chain, deploys the v1.0
// contracts, starts the Monitor against a WS-backed RPC, and then runs
// BootstrapGenesis — which calls Ledger.depositStake(founder) and
// emits a StakeDeposited event. The Monitor must observe that event
// and surface it through Stakes() and /stakes; /metrics must include
// the adamaton_ledger_stake_deposited_wei_total counter.
//
// Skipped on hosts without anvil/forge/cmd-p2p-bootstrap (the harness
// helpers handle the skip).
func TestE2E_LedgerMonitor(t *testing.T) {
	a := testharness.StartAnvil(t, testharness.DefaultOpts())
	if err := a.Deploy(t); err != nil {
		t.Fatalf("deploy: %v", err)
	}
	if t.Skipped() {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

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

	monitor := ledgermonitor.New(wsClient)
	if err := monitor.Start(ctx); err != nil {
		t.Fatalf("monitor Start: %v", err)
	}
	t.Cleanup(monitor.Stop)

	// Health check primes the rpcReachable cache for /health.
	if err := monitor.HealthCheck(ctx); err != nil {
		t.Fatalf("HealthCheck: %v", err)
	}

	// BootstrapGenesis calls Ledger.depositStake(founder), which emits
	// StakeDeposited. The monitor is already subscribed, so the event
	// flows in over WS.
	if err := a.BootstrapGenesis(t, testharness.DefaultGenesis()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if t.Skipped() {
		return
	}

	founderAddr := strings.ToLower(a.Accounts.Founder.Address)

	// Poll until the monitor sees the founder's StakeDeposited. WS
	// subscriptions deliver fast; 15s is comfortably generous.
	if err := pollUntil(t, 15*time.Second, func() bool {
		for _, s := range monitor.Stakes() {
			if s.Node == founderAddr && s.DepositedWei != "0" && s.DepositedWei != "" {
				return true
			}
		}
		return false
	}); err != nil {
		t.Fatalf("monitor never observed StakeDeposited for founder %s; stakes=%+v", founderAddr, monitor.Stakes())
	}

	// Spot-check the structured snapshot for the founder.
	var observed *ledgermonitor.StakeSnapshot
	for _, s := range monitor.Stakes() {
		s := s
		if s.Node == founderAddr {
			observed = &s
			break
		}
	}
	if observed == nil {
		t.Fatalf("post-poll: founder %s not in Stakes()", founderAddr)
	}
	if observed.DepositedWei == "0" || observed.DepositedWei == "" {
		t.Errorf("deposited_wei = %q, want non-zero", observed.DepositedWei)
	}
	if observed.LastEventBlock == 0 {
		t.Errorf("last_event_block = 0, want non-zero")
	}
	if observed.LastEventAt.IsZero() {
		t.Errorf("last_event_at is zero")
	}

	// Verify the HTTP surface exposes the same stake.
	mux := http.NewServeMux()
	monitor.RegisterRoutes(mux)

	hSrv := httptest.NewServer(mux)
	defer hSrv.Close()

	resp, err := http.Get(hSrv.URL + "/stakes")
	if err != nil {
		t.Fatalf("GET /stakes: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/stakes status = %d, want 200", resp.StatusCode)
	}
	var httpStakes []ledgermonitor.StakeSnapshot
	if err := json.NewDecoder(resp.Body).Decode(&httpStakes); err != nil {
		t.Fatalf("decode /stakes body: %v", err)
	}
	if len(httpStakes) == 0 {
		t.Errorf("/stakes returned empty array; want >= 1 entry")
	}
	found := false
	for _, s := range httpStakes {
		if s.Node == founderAddr && s.DepositedWei != "0" && s.DepositedWei != "" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("/stakes did not include founder %s with non-zero deposited_wei; got %d entries", founderAddr, len(httpStakes))
	}

	jobsResp, err := http.Get(hSrv.URL + "/jobs")
	if err != nil {
		t.Fatalf("GET /jobs: %v", err)
	}
	defer jobsResp.Body.Close()
	if jobsResp.StatusCode != http.StatusOK {
		t.Fatalf("/jobs status = %d, want 200", jobsResp.StatusCode)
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
	body := make([]byte, 16384)
	n, _ := metricsResp.Body.Read(body)
	metricsText := string(body[:n])
	if !strings.Contains(metricsText, "adamaton_ledger_stake_deposited_wei_total") {
		t.Errorf("/metrics missing adamaton_ledger_stake_deposited_wei_total; got first 16k:\n%s", metricsText)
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
