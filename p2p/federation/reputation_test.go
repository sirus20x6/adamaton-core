package federation

import (
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// setEarnedScore is a same-package test helper that mutates the engine's
// internal rep record directly. Tests are single-goroutine, so no lock is
// taken — matching the Go convention of poking unexported fields from
// _test.go files in the same package.
func setEarnedScore(t *testing.T, e *Engine, node types.NodeID, score int64) {
	t.Helper()
	rec := e.getOrInitRepLocked(node)
	rec.earnedScore = score
}

// drainKinds returns the Kind of every event currently in the engine's
// buffer, in order. It uses DrainEvents (owned by Subagent C) when
// available; for v0-internal use we read e.events directly since this is
// a same-package test. This avoids depending on DrainEvents being wired.
func drainKinds(e *Engine) []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]string, len(e.events))
	for i, ev := range e.events {
		out[i] = ev.Kind
	}
	// Clear after read so tests can reason incrementally.
	e.events = e.events[:0]
	return out
}

func containsKind(kinds []string, want string) bool {
	for _, k := range kinds {
		if k == want {
			return true
		}
	}
	return false
}

// Scenario 1: solo cap binds even when EarnedScore is far above it.
func TestEffectiveReputationCap_SoloCapBinds(t *testing.T) {
	e := New()
	const n types.NodeID = "node-solo"

	setEarnedScore(t, e, n, 200)
	if err := e.AddDonationCredit(n, 1000*types.USDC); err != nil {
		t.Fatalf("AddDonationCredit: %v", err)
	}

	got := e.EffectiveReputationCap(n)
	if got != SoloCap {
		t.Fatalf("EffectiveReputationCap(solo) = %d; want %d", got, SoloCap)
	}
}

// Scenario 2: pool endorsement extends the cap beyond SoloCap.
func TestEffectiveReputationCap_PoolExtendsCap(t *testing.T) {
	e := New()
	const op types.NodeID = "op"
	const n types.NodeID = "node-pooled"

	pool, err := e.RegisterPool(op, iface.PoolParams{Operator: op, Tax: 0.0})
	if err != nil {
		t.Fatalf("RegisterPool: %v", err)
	}
	if err := e.JoinPoolAs(n, pool, []byte("attestation")); err != nil {
		t.Fatalf("JoinPool: %v", err)
	}

	setEarnedScore(t, e, n, 100)
	if err := e.AddDonationCredit(n, 1000*types.USDC); err != nil {
		t.Fatalf("AddDonationCredit: %v", err)
	}
	if err := e.SetPoolEndorsement(pool, n, 200); err != nil {
		t.Fatalf("SetPoolEndorsement: %v", err)
	}

	got := e.EffectiveReputationCap(n)
	if got != 300 {
		t.Fatalf("EffectiveReputationCap(pooled+endorsed) = %d; want 300", got)
	}
}

// Scenario 3: donation ceiling binds even when earned + endorsement is far above.
func TestEffectiveReputationCap_DonationBinds(t *testing.T) {
	e := New()
	const op types.NodeID = "op"
	const n types.NodeID = "node-donor"

	pool, err := e.RegisterPool(op, iface.PoolParams{Operator: op})
	if err != nil {
		t.Fatalf("RegisterPool: %v", err)
	}
	if err := e.JoinPoolAs(n, pool, []byte("a")); err != nil {
		t.Fatalf("JoinPool: %v", err)
	}

	setEarnedScore(t, e, n, 500)
	if err := e.SetPoolEndorsement(pool, n, 200); err != nil {
		t.Fatalf("SetPoolEndorsement: %v", err)
	}
	if err := e.AddDonationCredit(n, 100*types.USDC); err != nil {
		t.Fatalf("AddDonationCredit: %v", err)
	}

	got := e.EffectiveReputationCap(n)
	if got != 100 {
		t.Fatalf("EffectiveReputationCap(donation-bound) = %d; want 100", got)
	}
}

// Scenario 4: leaving the pool preserves earned rep but drops endorsement.
func TestEffectiveReputationCap_PoolExitPreservesEarnedDropsEndorsement(t *testing.T) {
	e := New()
	const op types.NodeID = "op"
	const n types.NodeID = "node-exiter"

	pool, err := e.RegisterPool(op, iface.PoolParams{Operator: op})
	if err != nil {
		t.Fatalf("RegisterPool: %v", err)
	}
	if err := e.JoinPoolAs(n, pool, []byte("a")); err != nil {
		t.Fatalf("JoinPool: %v", err)
	}

	setEarnedScore(t, e, n, 100)
	if err := e.AddDonationCredit(n, 1000*types.USDC); err != nil {
		t.Fatalf("AddDonationCredit: %v", err)
	}
	if err := e.SetPoolEndorsement(pool, n, 200); err != nil {
		t.Fatalf("SetPoolEndorsement: %v", err)
	}

	if cap := e.EffectiveReputationCap(n); cap != 300 {
		t.Fatalf("pre-leave cap = %d; want 300", cap)
	}

	if err := e.LeavePoolAs(n); err != nil {
		t.Fatalf("LeavePool: %v", err)
	}

	if cap := e.EffectiveReputationCap(n); cap != 100 {
		t.Fatalf("post-leave cap = %d; want 100", cap)
	}

	rep, err := e.GetReputation(n)
	if err != nil {
		t.Fatalf("GetReputation: %v", err)
	}
	if rep.EarnedScore != 100 {
		t.Fatalf("EarnedScore post-leave = %d; want 100", rep.EarnedScore)
	}
	// Note: spec leaves whether LeavePool itself revokes the endorsement
	// to Subagent A. For this test, we explicitly revoke and then
	// re-verify the cap stays at 100.
	if err := e.RevokePoolEndorsement(n); err != nil {
		t.Fatalf("RevokePoolEndorsement: %v", err)
	}
	rep2, _ := e.GetReputation(n)
	if rep2.PoolEndorsement != 0 {
		t.Fatalf("PoolEndorsement after revoke = %d; want 0", rep2.PoolEndorsement)
	}
}

// Scenario 5a: Pass=true increments by 1.
func TestOnAuditOutcome_PassIncrements(t *testing.T) {
	e := New()
	const n types.NodeID = "node-pass"

	for i := 0; i < 2; i++ {
		err := e.OnAuditOutcome(types.AuditOutcome{
			ID:        types.AuditID("a"),
			JobID:     types.JobID("j"),
			Worker:    n,
			Verifiers: []types.NodeID{n},
			Pass:      true,
		})
		if err != nil {
			t.Fatalf("OnAuditOutcome[%d]: %v", i, err)
		}
	}

	rep, _ := e.GetReputation(n)
	if rep.EarnedScore != 2 {
		t.Fatalf("EarnedScore after 2 passes = %d; want 2", rep.EarnedScore)
	}
}

// Scenario 5b: Pass=false decrements by 10, floored at 0.
func TestOnAuditOutcome_FailDecrementsWithFloor(t *testing.T) {
	e := New()
	const n types.NodeID = "node-fail"

	setEarnedScore(t, e, n, 25)

	for i := 0; i < 4; i++ {
		err := e.OnAuditOutcome(types.AuditOutcome{
			ID:        types.AuditID("a"),
			JobID:     types.JobID("j"),
			Worker:    n,
			Verifiers: []types.NodeID{n},
			Pass:      false,
		})
		if err != nil {
			t.Fatalf("OnAuditOutcome[%d]: %v", i, err)
		}
	}

	rep, _ := e.GetReputation(n)
	if rep.EarnedScore != 0 {
		t.Fatalf("EarnedScore after 4 fails from 25 = %d; want 0 (floor)", rep.EarnedScore)
	}
}

// Scenario 5c: OnAuditOutcome rejects empty JobID; tolerates empty Worker.
func TestOnAuditOutcome_Validation(t *testing.T) {
	e := New()

	if err := e.OnAuditOutcome(types.AuditOutcome{JobID: ""}); err == nil {
		t.Fatalf("expected error on empty JobID")
	}

	// Empty Worker is OK — emit the event, no rep changes.
	if err := e.OnAuditOutcome(types.AuditOutcome{
		ID:    types.AuditID("a"),
		JobID: types.JobID("j"),
		Pass:  true,
	}); err != nil {
		t.Fatalf("empty Worker should not error: %v", err)
	}

	kinds := drainKinds(e)
	if !containsKind(kinds, "audit_outcome_processed") {
		t.Fatalf("audit_outcome_processed not emitted; got %v", kinds)
	}
}

// Scenario 6: AddDonationCredit validation + happy path.
func TestAddDonationCredit_Validation(t *testing.T) {
	e := New()
	const n types.NodeID = "n"

	if err := e.AddDonationCredit("", 10*types.USDC); err == nil {
		t.Fatalf("expected error on empty node")
	}
	if err := e.AddDonationCredit(n, 0); err == nil {
		t.Fatalf("expected error on zero value")
	}
	if err := e.AddDonationCredit(n, -1); err == nil {
		t.Fatalf("expected error on negative value")
	}

	if err := e.AddDonationCredit(n, 5*types.USDC); err != nil {
		t.Fatalf("AddDonationCredit happy: %v", err)
	}
	rep, _ := e.GetReputation(n)
	if rep.DonatedVerified != 5*types.USDC {
		t.Fatalf("DonatedVerified = %d; want %d", rep.DonatedVerified, 5*types.USDC)
	}

	kinds := drainKinds(e)
	if !containsKind(kinds, "donation_credit_added") {
		t.Fatalf("donation_credit_added not emitted; got %v", kinds)
	}
}

// Scenario 7: SetPoolEndorsement validates pool existence + membership.
func TestSetPoolEndorsement_Validation(t *testing.T) {
	e := New()
	const op types.NodeID = "op"
	const n types.NodeID = "n"
	const stranger types.NodeID = "stranger"

	// Non-existent pool.
	if err := e.SetPoolEndorsement(types.PoolID("nope"), n, 50); err == nil {
		t.Fatalf("expected error on non-existent pool")
	}

	pool, err := e.RegisterPool(op, iface.PoolParams{Operator: op})
	if err != nil {
		t.Fatalf("RegisterPool: %v", err)
	}

	// Node not in pool.
	if err := e.SetPoolEndorsement(pool, stranger, 50); err == nil {
		t.Fatalf("expected error on node not in pool")
	}

	if err := e.JoinPoolAs(n, pool, []byte("a")); err != nil {
		t.Fatalf("JoinPool: %v", err)
	}
	if err := e.SetPoolEndorsement(pool, n, 50); err != nil {
		t.Fatalf("SetPoolEndorsement happy: %v", err)
	}

	rep, _ := e.GetReputation(n)
	if rep.PoolEndorsement != 50 {
		t.Fatalf("PoolEndorsement = %d; want 50", rep.PoolEndorsement)
	}

	kinds := drainKinds(e)
	if !containsKind(kinds, "endorsement_set") {
		t.Fatalf("endorsement_set not emitted; got %v", kinds)
	}
}

// Scenario 8: RevokePoolEndorsement is idempotent and always emits.
func TestRevokePoolEndorsement_Idempotent(t *testing.T) {
	e := New()
	const n types.NodeID = "n"

	// Revoking a never-endorsed node returns nil.
	if err := e.RevokePoolEndorsement(n); err != nil {
		t.Fatalf("first revoke (no endorsement) returned err: %v", err)
	}
	if err := e.RevokePoolEndorsement(n); err != nil {
		t.Fatalf("second revoke returned err: %v", err)
	}

	kinds := drainKinds(e)
	count := 0
	for _, k := range kinds {
		if k == "endorsement_revoke" {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("endorsement_revoke emitted %d times; want 2", count)
	}
}

// Scenario 9: GetReputation lazy-initializes a never-seen node.
func TestGetReputation_LazyInit(t *testing.T) {
	e := New()
	const n types.NodeID = "fresh"

	rep, err := e.GetReputation(n)
	if err != nil {
		t.Fatalf("GetReputation on fresh node: %v", err)
	}
	if rep.NodeID != n {
		t.Fatalf("NodeID = %q; want %q", rep.NodeID, n)
	}
	if rep.EarnedScore != 0 || rep.DonatedVerified != 0 || rep.PoolEndorsement != 0 {
		t.Fatalf("non-zero fields on fresh rep: %+v", rep)
	}
}

// Scenario 10: GetReputation returns a copy — mutating the result does not
// touch engine state.
func TestGetReputation_CopySafety(t *testing.T) {
	e := New()
	const n types.NodeID = "n"

	setEarnedScore(t, e, n, 42)

	rep, _ := e.GetReputation(n)
	rep.EarnedScore = 9999
	rep.DonatedVerified = 9999 * types.USDC
	rep.PoolEndorsement = 9999

	rep2, _ := e.GetReputation(n)
	if rep2.EarnedScore != 42 {
		t.Fatalf("engine EarnedScore mutated through returned copy: got %d; want 42", rep2.EarnedScore)
	}
	if rep2.DonatedVerified != 0 {
		t.Fatalf("engine DonatedVerified mutated: got %d; want 0", rep2.DonatedVerified)
	}
	if rep2.PoolEndorsement != 0 {
		t.Fatalf("engine PoolEndorsement mutated: got %d; want 0", rep2.PoolEndorsement)
	}
}
