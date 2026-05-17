package federationmonitor_test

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
	"github.com/sirus20x6/adamaton-core/p2p/eth/federationmonitor"
	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
)

// TestE2E_FederationMonitor_ObservesBootstrapEvents stands up a real Anvil
// chain, deploys the contracts, attaches the Monitor over a ws:// RPC URL,
// then runs BootstrapGenesis. BootstrapGenesis fires GenesisBootstrapped
// and CreditPolicySet, both of which must surface through the Monitor's
// in-memory snapshot and HTTP endpoints.
//
// Skipped on hosts without anvil/forge/cmd-p2p-bootstrap (the harness
// helpers handle the skip).
func TestE2E_FederationMonitor_ObservesBootstrapEvents(t *testing.T) {
	a := testharness.StartAnvil(t, testharness.DefaultOpts())
	if err := a.Deploy(t); err != nil {
		t.Fatalf("deploy: %v", err)
	}
	if t.Skipped() {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Build the WS-backed client BEFORE bootstrap so the live Watch* loops
	// catch BootstrapGenesis's emitted events. Anvil serves WS on the same
	// port as HTTP — swap the URL scheme.
	wsURL := strings.Replace(a.URL, "http://", "ws://", 1)
	wsClient, err := eth.NewClient(ctx, wsURL, big.NewInt(a.ChainID), a.Contracts)
	if err != nil {
		t.Fatalf("ws client: %v", err)
	}
	t.Cleanup(wsClient.Close)

	monitor := federationmonitor.New(wsClient)
	if err := monitor.Start(ctx); err != nil {
		t.Fatalf("monitor Start: %v", err)
	}
	t.Cleanup(monitor.Stop)

	// Health check primes the rpcReachable cache for /health.
	if err := monitor.HealthCheck(ctx); err != nil {
		t.Fatalf("HealthCheck: %v", err)
	}

	cfg := testharness.DefaultGenesis()
	if err := a.BootstrapGenesis(t, cfg); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if t.Skipped() {
		return
	}

	founder := strings.ToLower(a.Accounts.Founder.Address)

	// Poll until the monitor observes the founder's CreditPolicySet and
	// GenesisBootstrapped events. Filter-polling ticks ~once per second
	// on HTTP/WS; 15s is comfortably above that.
	if err := pollUntil(t, 15*time.Second, func() bool {
		policies := monitor.CreditPolicies()
		reps := monitor.Reputations()
		havePolicy := false
		for _, p := range policies {
			if p.Creditor == founder {
				havePolicy = true
				break
			}
		}
		haveRep := false
		for _, r := range reps {
			if r.Node == founder && r.EarnedScore != "0" && r.EarnedScore != "" {
				haveRep = true
				break
			}
		}
		return havePolicy && haveRep
	}); err != nil {
		t.Fatalf("monitor never observed CreditPolicySet+GenesisBootstrapped for founder %s: %v", founder, err)
	}

	// Spot-check the structured snapshots.
	var observedPolicy *federationmonitor.CreditPolicy
	for _, p := range monitor.CreditPolicies() {
		p := p
		if p.Creditor == founder {
			observedPolicy = &p
			break
		}
	}
	if observedPolicy == nil {
		t.Fatalf("post-poll: policy for founder %s not in CreditPolicies()", founder)
	}
	if observedPolicy.PerNodeMaxWei != cfg.PerNodeMaxCreditWei.String() {
		t.Errorf("per_node_max_wei = %q, want %q", observedPolicy.PerNodeMaxWei, cfg.PerNodeMaxCreditWei.String())
	}
	if observedPolicy.TotalExposureWei != cfg.TotalExposureWei.String() {
		t.Errorf("total_exposure_wei = %q, want %q", observedPolicy.TotalExposureWei, cfg.TotalExposureWei.String())
	}
	if observedPolicy.SetBlock == 0 {
		t.Errorf("set_block = 0, want non-zero")
	}

	var observedRep *federationmonitor.ReputationSnapshot
	for _, r := range monitor.Reputations() {
		r := r
		if r.Node == founder {
			observedRep = &r
			break
		}
	}
	if observedRep == nil {
		t.Fatalf("post-poll: reputation for founder %s not in Reputations()", founder)
	}
	wantScore := big.NewInt(cfg.PremineEarnedScore).String()
	if observedRep.EarnedScore != wantScore {
		t.Errorf("earned_score = %q, want %q", observedRep.EarnedScore, wantScore)
	}
	if observedRep.LastEventBlock == 0 {
		t.Errorf("rep last_event_block = 0, want non-zero")
	}

	// Verify the HTTP surface exposes the same state.
	mux := http.NewServeMux()
	monitor.RegisterRoutes(mux)
	hSrv := httptest.NewServer(mux)
	defer hSrv.Close()

	{
		resp, err := http.Get(hSrv.URL + "/credit_policies")
		if err != nil {
			t.Fatalf("GET /credit_policies: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("/credit_policies status = %d, want 200", resp.StatusCode)
		}
		var httpPolicies []federationmonitor.CreditPolicy
		if err := json.NewDecoder(resp.Body).Decode(&httpPolicies); err != nil {
			t.Fatalf("decode /credit_policies body: %v", err)
		}
		found := false
		for _, p := range httpPolicies {
			if p.Creditor == founder {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("/credit_policies missing founder %s; got %d entries", founder, len(httpPolicies))
		}
	}

	{
		resp, err := http.Get(hSrv.URL + "/reputations")
		if err != nil {
			t.Fatalf("GET /reputations: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("/reputations status = %d, want 200", resp.StatusCode)
		}
		var httpReps []federationmonitor.ReputationSnapshot
		if err := json.NewDecoder(resp.Body).Decode(&httpReps); err != nil {
			t.Fatalf("decode /reputations body: %v", err)
		}
		found := false
		for _, r := range httpReps {
			if r.Node == founder && r.EarnedScore == wantScore {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("/reputations missing founder %s with earned_score=%s; got %d entries",
				founder, wantScore, len(httpReps))
		}
	}

	// /health should return 200 with the count extras.
	{
		resp, err := http.Get(hSrv.URL + "/health")
		if err != nil {
			t.Fatalf("GET /health: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("/health status = %d, want 200", resp.StatusCode)
		}
		var body map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode /health: %v", err)
		}
		if got, _ := body["status"].(string); got != "ok" {
			t.Errorf("/health status field = %q, want \"ok\"", got)
		}
		if _, ok := body["reputations_count"]; !ok {
			t.Errorf("/health missing reputations_count extra: %#v", body)
		}
	}

	// /metrics should expose the federation namespace counters.
	{
		resp, err := http.Get(hSrv.URL + "/metrics")
		if err != nil {
			t.Fatalf("GET /metrics: %v", err)
		}
		defer resp.Body.Close()
		buf := make([]byte, 16384)
		n, _ := resp.Body.Read(buf)
		text := string(buf[:n])
		for _, want := range []string{
			"adamaton_federation_seconds_since_last_event",
			"adamaton_federation_reputation_updates_total",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("/metrics missing %q in first %d bytes", want, n)
			}
		}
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
