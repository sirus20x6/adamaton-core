package federationmonitor_test

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/federationmonitor"
	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
)

// TestE2E_FederationMonitor_BackfillReplaysBootstrapEvents stands up a
// real Anvil chain, runs BootstrapGenesis (no live monitor running),
// then constructs a fresh Monitor over plain HTTP and calls
// BackfillFrom(ctx, 0). The replayed CreditPolicySet + GenesisBootstrapped
// events must surface through Monitor.CreditPolicies() / Reputations()
// exactly as if the live Watch* subscriptions had observed them.
//
// This guards the daemon-restart story: an operator who restarts
// federation-monitor can recover recent state by passing --from-block.
func TestE2E_FederationMonitor_BackfillReplaysBootstrapEvents(t *testing.T) {
	a := testharness.StartAnvil(t, testharness.DefaultOpts())
	if err := a.Deploy(t); err != nil {
		t.Fatalf("deploy: %v", err)
	}
	if t.Skipped() {
		return
	}

	cfg := testharness.DefaultGenesis()
	if err := a.BootstrapGenesis(t, cfg); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if t.Skipped() {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Build a fresh Monitor over the same chain via plain HTTP.
	// Backfill works over HTTP — the WS requirement is Watch-only.
	httpClient, err := eth.NewClient(ctx, a.URL, big.NewInt(a.ChainID), a.Contracts)
	if err != nil {
		t.Fatalf("http client: %v", err)
	}
	t.Cleanup(httpClient.Close)

	monitor := federationmonitor.New(httpClient)
	// Do NOT call Start. BackfillFrom replays through the same handler
	// path; Start would race with backfill in v1.0.
	if err := monitor.BackfillFrom(ctx, 0); err != nil {
		t.Fatalf("BackfillFrom: %v", err)
	}

	founder := strings.ToLower(a.Accounts.Founder.Address)

	var observedPolicy *federationmonitor.CreditPolicy
	for _, p := range monitor.CreditPolicies() {
		p := p
		if p.Creditor == founder {
			observedPolicy = &p
			break
		}
	}
	if observedPolicy == nil {
		t.Fatalf("backfill: founder policy not in CreditPolicies(); got %d entries", len(monitor.CreditPolicies()))
	}
	if observedPolicy.PerNodeMaxWei != cfg.PerNodeMaxCreditWei.String() {
		t.Errorf("backfill: per_node_max_wei = %q, want %q",
			observedPolicy.PerNodeMaxWei, cfg.PerNodeMaxCreditWei.String())
	}
	if observedPolicy.TotalExposureWei != cfg.TotalExposureWei.String() {
		t.Errorf("backfill: total_exposure_wei = %q, want %q",
			observedPolicy.TotalExposureWei, cfg.TotalExposureWei.String())
	}
	if observedPolicy.SetBlock == 0 {
		t.Errorf("backfill: set_block = 0, want non-zero (Raw.BlockNumber must populate from FilterLogs)")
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
		t.Fatalf("backfill: founder reputation not in Reputations(); got %d entries", len(monitor.Reputations()))
	}
	wantScore := big.NewInt(cfg.PremineEarnedScore).String()
	if observedRep.EarnedScore != wantScore {
		t.Errorf("backfill: earned_score = %q, want %q", observedRep.EarnedScore, wantScore)
	}
	if observedRep.LastEventBlock == 0 {
		t.Errorf("backfill: rep last_event_block = 0, want non-zero")
	}
}
