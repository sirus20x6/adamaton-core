package audit

import (
	"math"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

const (
	testCat  = types.JobEmbedding
	testNode = types.NodeID("worker-A")
)

// absDiff is the absolute difference between two floats. Tiny helper so
// the assertions read cleanly.
func absDiff(a, b float64) float64 {
	return math.Abs(a - b)
}

// TestRateFloorMaintained — fresh controller, 1000 honest audits; the
// rate stays >= FloorAuditRate and very close to BaselineAuditRate
// (perNode is 0 on an all-pass window, perCategory is 0 on an all-clean
// EMA).
func TestRateFloorMaintained(t *testing.T) {
	rc := newRateController()
	for i := 0; i < 1000; i++ {
		rc.recordOutcome(testNode, testCat, true, 0)
	}
	got := rc.currentAuditRate(testCat, testNode)
	if got < FloorAuditRate {
		t.Fatalf("rate %.4f below floor %.4f", got, FloorAuditRate)
	}
	// All-honest -> total = baseline + 0 + 0 = BaselineAuditRate. Tiny
	// slack so we're robust to any future EMA seeding tweaks.
	if got > BaselineAuditRate+0.01 {
		t.Fatalf("rate %.4f exceeds baseline + slack; perNode/perCategory should be 0 on honest history", got)
	}
}

// TestRateBaselineWhenHealthy — 100 honest audits; the rate is ~baseline.
func TestRateBaselineWhenHealthy(t *testing.T) {
	rc := newRateController()
	for i := 0; i < 100; i++ {
		rc.recordOutcome(testNode, testCat, true, 0)
	}
	got := rc.currentAuditRate(testCat, testNode)
	if absDiff(got, BaselineAuditRate) > 0.01 {
		t.Fatalf("rate %.4f not within 0.01 of baseline %.4f", got, BaselineAuditRate)
	}
}

// TestPerNodeBumpFraudSpike — 10 failed audits with severity 0.8 trip
// the egregious short-circuit and the total rate clamps to 1.0.
func TestPerNodeBumpFraudSpike(t *testing.T) {
	rc := newRateController()
	for i := 0; i < 10; i++ {
		rc.recordOutcome(testNode, testCat, false, 0.8)
	}
	got := rc.currentAuditRate(testCat, testNode)
	if absDiff(got, 1.0) > 1e-9 {
		t.Fatalf("rate %.4f != 1.0 after fraud spike", got)
	}
}

// TestPerNodeBumpMildFailures — 50/100 audits failed for one node, every
// severity 0.2 (below egregious). We isolate the per-node bump by
// driving the perNodeBump method directly (it depends only on the
// node window, not on the category EMA, so any test of "per-node bump
// in isolation" should not need a category mock).
//
// Expected: linear curve at failRate=0.5 puts perNode at 0.475 — well
// above 0 (baseline alone is 0.05, so a 0.475 bump nearly 10x's it),
// and well below the 1.0 saturation point that egregious failures would
// trigger.
func TestPerNodeBumpMildFailures(t *testing.T) {
	rc := newRateController()
	for i := 0; i < 100; i++ {
		pass := i%2 == 0
		rc.recordOutcome(testNode, testCat, pass, 0.2)
	}
	got := rc.perNodeBump(testNode)
	// failRate = 0.5; perNodeMaxLinear * 0.5 = 0.475.
	want := perNodeMaxLinear * 0.5
	if absDiff(got, want) > 0.01 {
		t.Fatalf("perNodeBump %.4f not within 0.01 of expected %.4f", got, want)
	}
	// Sanity: the bump is meaningfully above baseline and well below 1.0.
	if got <= BaselineAuditRate {
		t.Fatalf("perNodeBump %.4f not meaningfully above baseline %.4f", got, BaselineAuditRate)
	}
	if got >= 0.95 {
		t.Fatalf("perNodeBump %.4f too close to 1.0 for non-egregious mild failures", got)
	}
}

// TestPerCategoryBump — drive ONLY the category EMA (use distinct
// per-call NodeIDs so no single node accumulates a window). With 10%
// fraud over many samples the EMA converges near 0.1 and the bump curve
// returns ~0.5.
func TestPerCategoryBump(t *testing.T) {
	rc := newRateController()
	// 10% fraud: 1 failure per 10 passes, 50,000 samples for EMA
	// convergence (alpha ~ 0.002, half-life ~1000 samples).
	for i := 0; i < 50000; i++ {
		// Spread across many nodes so no single perNode window holds
		// anything — we want to isolate the category signal.
		n := types.NodeID("n" + string(rune('A'+(i%26))))
		fail := (i%10 == 0)
		rc.recordOutcome(n, testCat, !fail, 0)
	}
	got := rc.perCategoryBump(testCat)
	if absDiff(got, 0.5) > 0.1 {
		t.Fatalf("perCategoryBump %.4f not within 0.1 of expected 0.5", got)
	}
}

// TestRateClampUpperBound — drive both the per-node and per-category
// signals to extreme values and confirm the rate clamps to <= 1.0.
func TestRateClampUpperBound(t *testing.T) {
	rc := newRateController()
	// Egregious failures push perNode bump alone past 1.0; if the curve
	// didn't clamp we'd see > 1.0 here.
	for i := 0; i < 100; i++ {
		rc.recordOutcome(testNode, testCat, false, 0.99)
	}
	// Pump category EMA too.
	for i := 0; i < 5000; i++ {
		rc.recordOutcome(types.NodeID("ghost"), testCat, false, 0)
	}
	got := rc.currentAuditRate(testCat, testNode)
	if got > 1.0+1e-9 {
		t.Fatalf("rate %.4f exceeds upper bound 1.0", got)
	}
	if got < 1.0-1e-9 {
		t.Fatalf("rate %.4f did not saturate to 1.0 under extreme load", got)
	}
}

// TestEgregiousLockTo1 — even with zero failure rate over the window, a
// single recent severity-> egregious threshold flip pins the rate to 1.0.
func TestEgregiousLockTo1(t *testing.T) {
	rc := newRateController()
	// 99 clean passes followed by one pass(!) with severity 0.6. The
	// severity rule fires off the last 10 severities regardless of
	// pass/fail, so an "egregious near miss" still triggers it.
	for i := 0; i < 99; i++ {
		rc.recordOutcome(testNode, testCat, true, 0)
	}
	rc.recordOutcome(testNode, testCat, true, 0.6)
	got := rc.currentAuditRate(testCat, testNode)
	if absDiff(got, 1.0) > 1e-9 {
		t.Fatalf("rate %.4f != 1.0 after recent egregious severity", got)
	}
}

// TestEMAWarmup — newEMA.rate() is 0 before any record. After the first
// 1.0 sample with alpha=0.1 it sits at ~alpha (0.1).
func TestEMAWarmup(t *testing.T) {
	e := newEMA(0.1)
	if got := e.rate(); got != 0 {
		t.Fatalf("ema warm-up rate %.4f != 0", got)
	}
	e.record(true)
	if got := e.rate(); absDiff(got, 0.1) > 0.05 {
		t.Fatalf("ema rate after first hit %.4f not within 0.05 of alpha (0.1)", got)
	}
}
