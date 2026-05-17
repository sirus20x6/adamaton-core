package federation

import (
	"fmt"
	"sync"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// TestKYCAutoOnAtTier3 covers spec §4.8: "KYC auto-on at tier 3 — pool
// starts KYCRequired=false; grow to tier 3; GetPool returns KYCRequired=true
// regardless of original setting."
func TestKYCAutoOnAtTier3(t *testing.T) {
	e := New()
	operator := types.NodeID("op-1")
	pool, err := e.RegisterPool(operator, iface.PoolParams{
		Operator:    operator,
		Tax:         0.02,
		KYCRequired: false,
	})
	if err != nil {
		t.Fatalf("RegisterPool: %v", err)
	}

	// Push the pool to Tier 3 by volume alone (cheapest axis to drive in a
	// test). Tier 3 volume band is (1k, 10k] USDC; one settlement at $5k
	// crosses it.
	if err := e.RecordSettlement(pool, 5_000*types.USDC); err != nil {
		t.Fatalf("RecordSettlement: %v", err)
	}

	got, err := e.GetPool(pool)
	if err != nil {
		t.Fatalf("GetPool: %v", err)
	}
	if got.Tier != 3 {
		t.Fatalf("expected tier 3, got %d", got.Tier)
	}
	if !got.KYCRequired {
		t.Fatal("KYCRequired must be forced true once pool reaches tier 3")
	}

	// Cross-check the underlying operator declaration is still false — the
	// effective view is what flips, not the configured value.
	e.mu.RLock()
	rec := e.pools[pool]
	configured := rec.kycRequired
	e.mu.RUnlock()
	if configured {
		t.Fatal("operator-configured kycRequired should remain false; only the materialized view forces it on")
	}
}

// TestKYCConfigStaysOnBelowTier3 covers the dual case: a pool that opted in
// to KYC at tier 1 still reports KYCRequired=true.
func TestKYCConfigStaysOnBelowTier3(t *testing.T) {
	e := New()
	operator := types.NodeID("op-strict")
	pool, err := e.RegisterPool(operator, iface.PoolParams{
		Operator:    operator,
		Tax:         0,
		KYCRequired: true,
	})
	if err != nil {
		t.Fatalf("RegisterPool: %v", err)
	}
	got, err := e.GetPool(pool)
	if err != nil {
		t.Fatalf("GetPool: %v", err)
	}
	if got.Tier != 1 {
		t.Fatalf("expected fresh pool to be tier 1, got %d", got.Tier)
	}
	if !got.KYCRequired {
		t.Fatal("operator-declared KYC should be honored at tier 1")
	}
}

// TestEndToEndLifecycle drives a small slice of the orchestrator-engine
// contract end to end: register a pool, join members, donate compute,
// settle a paid job, apply an audit pass, and verify the cap calculation
// reflects all inputs.
func TestEndToEndLifecycle(t *testing.T) {
	e := New()
	op := types.NodeID("op-e2e")
	worker := types.NodeID("worker-e2e")

	pool, err := e.RegisterPool(op, iface.PoolParams{Operator: op, Tax: 0.01})
	if err != nil {
		t.Fatalf("RegisterPool: %v", err)
	}
	if err := e.JoinPoolAs(worker, pool, []byte("att")); err != nil {
		t.Fatalf("JoinPool: %v", err)
	}

	// Worker donates 250 USDC worth of compute (verified).
	if err := e.AddDonationCredit(worker, 250*types.USDC); err != nil {
		t.Fatalf("AddDonationCredit: %v", err)
	}

	// Endorsement +50 from the pool operator.
	if err := e.SetPoolEndorsement(pool, worker, 50); err != nil {
		t.Fatalf("SetPoolEndorsement: %v", err)
	}

	// 30 passing audits → EarnedScore += 30.
	for i := 0; i < 30; i++ {
		err := e.OnAuditOutcome(types.AuditOutcome{
			ID:        types.AuditID(fmt.Sprintf("a-%d", i)),
			JobID:     types.JobID(fmt.Sprintf("j-%d", i)),
			Worker:    worker,
			Verifiers: []types.NodeID{worker},
			Pass:      true,
		})
		if err != nil {
			t.Fatalf("OnAuditOutcome %d: %v", i, err)
		}
	}

	// Settle a $200 job. Crosses tier 2 by volume (> $1k? no, $200 doesn't).
	// Use a $3k settle so we definitely change tier.
	if err := e.RecordSettlement(pool, 3_000*types.USDC); err != nil {
		t.Fatalf("RecordSettlement: %v", err)
	}

	// Cap should be min(EarnedScore + endorsement, donatedCap) =
	// min(30 + 50, 250) = 80.
	cap := e.EffectiveReputationCap(worker)
	if cap != 80 {
		t.Fatalf("expected cap 80, got %d", cap)
	}

	// Pool should now be at least tier 3 (3k volume).
	p, err := e.GetPool(pool)
	if err != nil {
		t.Fatalf("GetPool: %v", err)
	}
	if p.Tier < 3 {
		t.Fatalf("expected pool tier >= 3 after $3k settle, got %d", p.Tier)
	}

	// Drain events: expect to see at least pool_create, pool_join,
	// donation_credit_added, endorsement_set, audit_outcome_processed,
	// tier_change.
	got := e.DrainEvents()
	seen := make(map[string]int)
	for _, ev := range got {
		seen[ev.Kind]++
	}
	for _, kind := range []string{
		"pool_create", "pool_join", "donation_credit_added",
		"endorsement_set", "audit_outcome_processed", "tier_change",
	} {
		if seen[kind] == 0 {
			t.Errorf("expected at least one %q event; got none (full set: %v)", kind, seen)
		}
	}
}

// TestTelemetryDrainAcrossSubsystems verifies that Federation is the single
// telemetry sink — events from pool operations, reputation operations, and
// externally-emitted events all surface through DrainEvents.
func TestTelemetryDrainAcrossSubsystems(t *testing.T) {
	e := New()
	op := types.NodeID("op-tel")

	pool, err := e.RegisterPool(op, iface.PoolParams{Operator: op})
	if err != nil {
		t.Fatalf("RegisterPool: %v", err)
	}
	if err := e.AddDonationCredit(op, 1*types.USDC); err != nil {
		t.Fatalf("AddDonationCredit: %v", err)
	}
	if err := e.EmitEvent(types.TelemetryEvent{Kind: "slash"}); err != nil {
		t.Fatalf("EmitEvent: %v", err)
	}
	// Force a tier change via volume.
	if err := e.RecordSettlement(pool, 5_000*types.USDC); err != nil {
		t.Fatalf("RecordSettlement: %v", err)
	}

	got := e.DrainEvents()
	kinds := make(map[string]int)
	for _, ev := range got {
		kinds[ev.Kind]++
	}
	want := []string{"pool_create", "donation_credit_added", "slash", "tier_change"}
	for _, k := range want {
		if kinds[k] == 0 {
			t.Errorf("missing %q in drained events: %v", k, kinds)
		}
	}
}

// TestConcurrentOps stresses the engine with 100 goroutines hammering
// RegisterPool / JoinPool / OnAuditOutcome / GetReputation in parallel.
// Must be run with -race to catch missing locks. The assertion is "no
// panic, no race detector hit" rather than a specific final state, since
// scheduling determines which Registers/Joins win the conflict-prone slots.
func TestConcurrentOps(t *testing.T) {
	e := New()

	const goroutines = 100
	const opsPerGoroutine = 20

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for g := 0; g < goroutines; g++ {
		go func(g int) {
			defer wg.Done()
			operator := types.NodeID(fmt.Sprintf("op-%d", g))
			worker := types.NodeID(fmt.Sprintf("w-%d-%d", g, g))

			// Each goroutine registers its own pool — independent IDs, no
			// collision on RegisterPool itself.
			pool, err := e.RegisterPool(operator, iface.PoolParams{Operator: operator})
			if err != nil {
				t.Errorf("RegisterPool: %v", err)
				return
			}

			// Join a worker to this pool.
			if err := e.JoinPoolAs(worker, pool, []byte("att")); err != nil {
				t.Errorf("JoinPool: %v", err)
				return
			}

			for i := 0; i < opsPerGoroutine; i++ {
				err := e.OnAuditOutcome(types.AuditOutcome{
					ID:        types.AuditID(fmt.Sprintf("a-%d-%d", g, i)),
					JobID:     types.JobID(fmt.Sprintf("j-%d-%d", g, i)),
					Worker:    worker,
					Verifiers: []types.NodeID{worker},
					Pass:      true,
				})
				if err != nil {
					t.Errorf("OnAuditOutcome: %v", err)
					return
				}
				if _, err := e.GetReputation(worker); err != nil {
					t.Errorf("GetReputation: %v", err)
					return
				}
			}
		}(g)
	}
	wg.Wait()

	// Sanity: each worker should have EarnedScore == opsPerGoroutine.
	for g := 0; g < goroutines; g++ {
		worker := types.NodeID(fmt.Sprintf("w-%d-%d", g, g))
		r, err := e.GetReputation(worker)
		if err != nil {
			t.Errorf("post-stress GetReputation %q: %v", worker, err)
			continue
		}
		if r.EarnedScore != int64(opsPerGoroutine) {
			t.Errorf("worker %q: expected EarnedScore=%d, got %d", worker, opsPerGoroutine, r.EarnedScore)
		}
	}
}

// TestEngineSatisfiesInterface is a runtime witness mirroring the
// compile-time assertion in state.go. Cheap belt-and-suspenders that the
// engine fulfils the frozen contract.
func TestEngineSatisfiesInterface(t *testing.T) {
	var _ iface.FederationEngine = New()
}
