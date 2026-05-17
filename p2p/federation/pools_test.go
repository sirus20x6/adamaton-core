package federation

import (
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// validAttestation is a placeholder non-empty byte slice used wherever a
// test needs to call JoinPool. v0 accepts any non-empty bytes.
var validAttestation = []byte("att")

// registerOK is a test helper that registers a pool with sensible defaults
// and fails the test on error.
func registerOK(t *testing.T, e *Engine, operator types.NodeID) types.PoolID {
	t.Helper()
	id, err := e.RegisterPool(operator, iface.PoolParams{Operator: operator, Tax: 0.05})
	if err != nil {
		t.Fatalf("RegisterPool(%q) returned error: %v", operator, err)
	}
	return id
}

// findEvent returns the first event matching kind, or nil if not found.
func findEvent(events []types.TelemetryEvent, kind string) *types.TelemetryEvent {
	for i := range events {
		if events[i].Kind == kind {
			return &events[i]
		}
	}
	return nil
}

func TestRegisterJoinLeave(t *testing.T) {
	e := New()
	op := types.NodeID("op-1")
	a := types.NodeID("alice")
	b := types.NodeID("bob")

	poolID := registerOK(t, e, op)

	if err := e.JoinPoolAs(a, poolID, validAttestation); err != nil {
		t.Fatalf("JoinPool(alice): %v", err)
	}
	if err := e.JoinPoolAs(b, poolID, validAttestation); err != nil {
		t.Fatalf("JoinPool(bob): %v", err)
	}

	if id, ok := e.PoolOf(a); !ok || id != poolID {
		t.Fatalf("PoolOf(alice) = (%q, %v), want (%q, true)", id, ok, poolID)
	}
	if id, ok := e.PoolOf(b); !ok || id != poolID {
		t.Fatalf("PoolOf(bob) = (%q, %v), want (%q, true)", id, ok, poolID)
	}

	if err := e.LeavePoolAs(a); err != nil {
		t.Fatalf("LeavePool(alice): %v", err)
	}
	if err := e.LeavePoolAs(b); err != nil {
		t.Fatalf("LeavePool(bob): %v", err)
	}

	if _, ok := e.PoolOf(a); ok {
		t.Errorf("after leave, PoolOf(alice) should be false")
	}
	if _, ok := e.PoolOf(b); ok {
		t.Errorf("after leave, PoolOf(bob) should be false")
	}

	got, err := e.GetPool(poolID)
	if err != nil {
		t.Fatalf("GetPool after leaves: %v", err)
	}
	if len(got.Members) != 1 || got.Members[0] != op {
		t.Errorf("after leaves, pool members = %v, want [%q]", got.Members, op)
	}
}

func TestRegisterInvalidParams(t *testing.T) {
	e := New()

	if _, err := e.RegisterPool("", iface.PoolParams{Tax: 0.05}); err == nil {
		t.Errorf("RegisterPool with empty operator should error")
	}
	if _, err := e.RegisterPool("op", iface.PoolParams{Tax: -0.01}); err == nil {
		t.Errorf("RegisterPool with tax=-0.01 should error")
	}
	if _, err := e.RegisterPool("op", iface.PoolParams{Tax: 0.11}); err == nil {
		t.Errorf("RegisterPool with tax=0.11 should error")
	}
	if _, err := e.RegisterPool("op", iface.PoolParams{Tax: 0.05}); err != nil {
		t.Errorf("RegisterPool with tax=0.05 should succeed: %v", err)
	}
}

func TestJoinAlreadyInPool(t *testing.T) {
	e := New()
	op1 := types.NodeID("op-1")
	op2 := types.NodeID("op-2")
	node := types.NodeID("alice")

	pool1 := registerOK(t, e, op1)
	pool2 := registerOK(t, e, op2)

	if err := e.JoinPoolAs(node, pool1, validAttestation); err != nil {
		t.Fatalf("first JoinPool: %v", err)
	}
	if err := e.JoinPoolAs(node, pool2, validAttestation); err == nil {
		t.Errorf("second JoinPool should error: node already in pool1")
	}
}

func TestJoinUnknownPool(t *testing.T) {
	e := New()
	if err := e.JoinPoolAs("alice", "pool-does-not-exist", validAttestation); err == nil {
		t.Errorf("JoinPool with unknown pool should error")
	}
}

func TestJoinNilOrEmptyAttestation(t *testing.T) {
	e := New()
	pool := registerOK(t, e, "op-1")

	if err := e.JoinPoolAs("alice", pool, nil); err == nil {
		t.Errorf("JoinPool with nil attestation should error")
	}
	if err := e.JoinPoolAs("alice", pool, []byte{}); err == nil {
		t.Errorf("JoinPool with empty attestation should error")
	}
}

func TestJoinEmptyNode(t *testing.T) {
	e := New()
	pool := registerOK(t, e, "op-1")
	if err := e.JoinPoolAs("", pool, validAttestation); err == nil {
		t.Errorf("JoinPool with empty node should error")
	}
}

func TestLeaveNotInPool(t *testing.T) {
	e := New()
	if err := e.LeavePoolAs("nobody"); err == nil {
		t.Errorf("LeavePool for unpooled node should error")
	}
}

func TestGetPoolUnknown(t *testing.T) {
	e := New()
	if _, err := e.GetPool("pool-bogus"); err == nil {
		t.Errorf("GetPool for unknown pool should error")
	}
}

func TestGetPoolMembersIsCopy(t *testing.T) {
	e := New()
	op := types.NodeID("op-1")
	pool := registerOK(t, e, op)
	if err := e.JoinPoolAs("alice", pool, validAttestation); err != nil {
		t.Fatalf("JoinPool: %v", err)
	}

	got, err := e.GetPool(pool)
	if err != nil {
		t.Fatalf("GetPool: %v", err)
	}
	if len(got.Members) != 2 {
		t.Fatalf("expected 2 members, got %d", len(got.Members))
	}

	// Mutate the returned slice; engine state should be unaffected.
	got.Members[0] = "TAMPERED"

	again, err := e.GetPool(pool)
	if err != nil {
		t.Fatalf("GetPool (second call): %v", err)
	}
	for _, m := range again.Members {
		if m == "TAMPERED" {
			t.Errorf("mutating returned Members leaked into engine state")
		}
	}
}

func TestPoolOf(t *testing.T) {
	e := New()
	op := types.NodeID("op-1")
	pool := registerOK(t, e, op)

	if id, ok := e.PoolOf(op); !ok || id != pool {
		t.Errorf("PoolOf(operator) = (%q, %v), want (%q, true)", id, ok, pool)
	}
	if id, ok := e.PoolOf("unknown"); ok || id != "" {
		t.Errorf("PoolOf(unknown) = (%q, %v), want (\"\", false)", id, ok)
	}
}

func TestPoolTaxRate(t *testing.T) {
	e := New()
	id, err := e.RegisterPool("op-1", iface.PoolParams{Operator: "op-1", Tax: 0.07})
	if err != nil {
		t.Fatalf("RegisterPool: %v", err)
	}
	if got := e.PoolTaxRate(id); got != 0.07 {
		t.Errorf("PoolTaxRate(real) = %v, want 0.07", got)
	}
	if got := e.PoolTaxRate("pool-bogus"); got != 0 {
		t.Errorf("PoolTaxRate(unknown) = %v, want 0", got)
	}
}

func TestRecordSettlementValidation(t *testing.T) {
	e := New()
	pool := registerOK(t, e, "op-1")

	if err := e.RecordSettlement(pool, 0); err == nil {
		t.Errorf("RecordSettlement with value=0 should error")
	}
	if err := e.RecordSettlement(pool, -1); err == nil {
		t.Errorf("RecordSettlement with value=-1 should error")
	}
	if err := e.RecordSettlement("pool-bogus", 100); err == nil {
		t.Errorf("RecordSettlement on unknown pool should error")
	}
}

func TestRecordSettlementBumpsTier(t *testing.T) {
	e := New()
	op := types.NodeID("op-1")
	pool := registerOK(t, e, op)

	// Drain any pool_create event noise so the search below is unambiguous.
	_ = e.DrainEvents()

	// A solo-operator pool with $0 stake and $0 volume starts at Tier 1.
	// Push volume past Tier 2's $1k upper bound to force a tier change.
	// $1k + $1 lands in Tier 3 by volume (since members=1 and stake=0,
	// the per-axis max governs).
	if err := e.RecordSettlement(pool, 1_001*types.USDC); err != nil {
		t.Fatalf("RecordSettlement: %v", err)
	}

	events := e.DrainEvents()
	ev := findEvent(events, "tier_change")
	if ev == nil {
		t.Fatalf("expected tier_change event, got events: %+v", events)
	}
	if got := ev.Payload["pool"]; got != string(pool) {
		t.Errorf("tier_change payload pool = %v, want %v", got, string(pool))
	}
	if got := ev.Payload["new_tier"]; got == nil {
		t.Errorf("tier_change payload missing new_tier")
	}
	if got := ev.Payload["old_tier"]; got == nil {
		t.Errorf("tier_change payload missing old_tier")
	}
}

func TestLeavePoolClearsEndorsement(t *testing.T) {
	e := New()
	op := types.NodeID("op-1")
	alice := types.NodeID("alice")

	pool := registerOK(t, e, op)
	if err := e.JoinPoolAs(alice, pool, validAttestation); err != nil {
		t.Fatalf("JoinPool: %v", err)
	}

	// Reach into the unexported map directly; we're in the same package.
	e.mu.Lock()
	e.endorsements[alice] = 50
	e.mu.Unlock()

	if err := e.LeavePoolAs(alice); err != nil {
		t.Fatalf("LeavePool: %v", err)
	}

	e.mu.RLock()
	got, present := e.endorsements[alice]
	e.mu.RUnlock()
	if present && got != 0 {
		t.Errorf("after LeavePool, endorsements[alice] = %d (present=%v), want 0/absent", got, present)
	}
}

func TestRegisterPoolEmitsCreateEvent(t *testing.T) {
	e := New()
	op := types.NodeID("op-1")
	id, err := e.RegisterPool(op, iface.PoolParams{Operator: op, Tax: 0.03})
	if err != nil {
		t.Fatalf("RegisterPool: %v", err)
	}
	events := e.DrainEvents()
	ev := findEvent(events, "pool_create")
	if ev == nil {
		t.Fatalf("expected pool_create event, got: %+v", events)
	}
	if got := ev.Payload["pool"]; got != string(id) {
		t.Errorf("pool_create payload pool = %v, want %v", got, string(id))
	}
	if got := ev.Payload["operator"]; got != string(op) {
		t.Errorf("pool_create payload operator = %v, want %v", got, string(op))
	}
	if got := ev.Payload["tax"]; got != 0.03 {
		t.Errorf("pool_create payload tax = %v, want 0.03", got)
	}
}

func TestOperatorAlreadyInPool(t *testing.T) {
	e := New()
	op := types.NodeID("op-1")
	if _, err := e.RegisterPool(op, iface.PoolParams{Operator: op, Tax: 0}); err != nil {
		t.Fatalf("first RegisterPool: %v", err)
	}
	if _, err := e.RegisterPool(op, iface.PoolParams{Operator: op, Tax: 0}); err == nil {
		t.Errorf("second RegisterPool with same operator should error")
	}
}
