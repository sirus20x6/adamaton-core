package ledgermonitor_test

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/ledgermonitor"
	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
)

// TestE2E_LedgerMonitor_BackfillReplaysStakeDeposited stands up a real Anvil
// chain, deploys the v1.0 contracts, runs BootstrapGenesis (which calls
// Ledger.depositStake(founder) and emits StakeDeposited) — all without a
// live monitor running — then constructs a fresh Monitor over plain HTTP
// and calls BackfillFrom(0). The replayed event must surface through
// Monitor.Stakes() exactly as if the live Watch* subscriptions had observed
// it.
//
// This guards the daemon-restart story: an operator who restarts
// ledger-monitor can recover recent state by passing --from-block.
func TestE2E_LedgerMonitor_BackfillReplaysStakeDeposited(t *testing.T) {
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

	// Build a fresh Monitor over the same chain. Backfill works over plain
	// HTTP — the WS requirement is Watch-only — so reuse the harness's
	// HTTP endpoint for the backfill path.
	httpClient, err := eth.NewClient(ctx, a.URL, big.NewInt(a.ChainID), a.Contracts)
	if err != nil {
		t.Fatalf("http client: %v", err)
	}
	t.Cleanup(httpClient.Close)

	monitor := ledgermonitor.New(httpClient)
	// Do NOT call Start. BackfillFrom replays through the same handler
	// path; Start would race with backfill in v1.0.
	if err := monitor.BackfillFrom(ctx, 0); err != nil {
		t.Fatalf("BackfillFrom: %v", err)
	}

	founderAddr := strings.ToLower(a.Accounts.Founder.Address)
	var observed *ledgermonitor.StakeSnapshot
	for _, s := range monitor.Stakes() {
		s := s
		if s.Node == founderAddr {
			observed = &s
			break
		}
	}
	if observed == nil {
		t.Fatalf("backfill: founder %s not in Stakes() after replay; got %d stakes", founderAddr, len(monitor.Stakes()))
	}
	if observed.DepositedWei == "0" || observed.DepositedWei == "" {
		t.Errorf("backfill: deposited_wei = %q, want non-zero", observed.DepositedWei)
	}
	if observed.LastEventBlock == 0 {
		t.Errorf("backfill: last_event_block = 0, want non-zero (Raw.BlockNumber must populate from FilterLogs)")
	}
	if observed.LastEventAt.IsZero() {
		t.Errorf("backfill: last_event_at is zero, want non-zero (handler must stamp wall-clock time on replay)")
	}
}
