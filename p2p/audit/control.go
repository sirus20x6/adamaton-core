// Adaptive audit-rate control law.
//
// The control law fuses three signals at three different time scales:
//
//   - A constant baseline (BaselineAuditRate, 5% when the network is
//     healthy) — the steady-state target when nothing is on fire.
//   - A per-node bump driven by that node's failed-audit history over the
//     last 100 audits (medium time scale).
//   - A per-category bump driven by an exponentially-weighted moving
//     average of fraud rate across the whole network for that category
//     (fast time scale, alpha ~ 2/(1000+1) for a ~1000-sample half-life).
//
// The sum is clamped to [FloorAuditRate, 1.0]. The floor is the
// "independent thermometer" — an unconditional ~0.5% sampling rate that
// keeps the engine looking even when the adaptive signal says nothing is
// wrong (the colluder-defeating mechanism).
//
// All curves are linear-piecewise on purpose: the constants here are
// tuning knobs we expect to revisit once we have field data.
//
// Concurrency: rateController is NOT goroutine-safe. The owning Engine
// holds its own mutex around every call.

package audit

import (
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

const (
	// FloorAuditRate is the unconditional random-audit floor. Even with
	// zero detected fraud across the entire network this fraction of
	// jobs still get audited — the independent thermometer that resists
	// colluding workers + verifiers.
	FloorAuditRate = 0.005 // 0.5%

	// BaselineAuditRate is the steady-state audit rate when the network
	// is healthy (no per-node failures, no per-category fraud signal).
	BaselineAuditRate = 0.05 // 5%

	// HighValueThreshold is the per-job gross-value threshold above
	// which the orchestrator force-audits the job regardless of the
	// computed rate. Defined here as the single source of truth so the
	// orchestrator can import it.
	HighValueThreshold = 100 * types.USDC

	// nodeWindowSize is the look-back window for the per-node failure
	// bump (the "last 100 audits" of § 3.5).
	nodeWindowSize = 100

	// nodeEgregiousLookback is the look-back window for the "any of the
	// last N audits had severity > egregiousSeverity" hard-1.0 rule.
	nodeEgregiousLookback = 10

	// egregiousSeverity is the severity threshold above which a single
	// recent audit pins the per-node rate to 1.0.
	egregiousSeverity = 0.5

	// perNodeMaxLinear is the cap on the linear (non-egregious) per-node
	// bump. We leave 0.05 of headroom so a healthy baseline + a very
	// noisy node still leaves visible separation from a hard-locked
	// node (whose total rate hits 1.0).
	perNodeMaxLinear = 0.95

	// categoryEMAAlpha is the EMA smoothing factor for the per-category
	// fraud signal. alpha = 2/(N+1) for an N-sample equivalent simple
	// moving average; N=1000 gives alpha ≈ 0.001998.
	categoryEMAAlpha = 2.0 / (1000.0 + 1.0)
)

// emaCounter tracks an exponentially-weighted moving average of 0/1
// events. Use newEMA(alpha) where alpha is the smoothing factor in
// (0, 1]; higher alpha = faster reaction, lower = smoother.
//
// rate() returns 0 during warm-up (n < 1) so the controller doesn't
// react to a single early sample.
type emaCounter struct {
	alpha float64
	value float64
	n     int
}

func newEMA(alpha float64) *emaCounter {
	return &emaCounter{alpha: alpha}
}

// record folds a single observation into the EMA. hit==true counts as
// 1.0; false counts as 0.0.
func (e *emaCounter) record(hit bool) {
	x := 0.0
	if hit {
		x = 1.0
	}
	if e.n == 0 {
		// Seed the EMA so the first sample isn't damped against zero
		// for the lifetime of the counter; warm-up is signalled via n.
		e.value = e.alpha * x
	} else {
		e.value = e.alpha*x + (1.0-e.alpha)*e.value
	}
	e.n++
}

// rate returns the current EMA estimate, or 0 during warm-up.
func (e *emaCounter) rate() float64 {
	if e.n < 1 {
		return 0
	}
	return e.value
}

// nodeWindow tracks per-node audit history for the two per-node rules:
//
//   - last100 holds pass/fail booleans in arrival order for the linear
//     failure-rate bump.
//   - last10 holds severity values in arrival order for the egregious
//     short-circuit rule.
type nodeWindow struct {
	last100 []bool
	last10  []float64
}

func (w *nodeWindow) record(pass bool, severity float64) {
	w.last100 = append(w.last100, pass)
	if len(w.last100) > nodeWindowSize {
		// Trim from the front. The slice churn is fine at 100 entries.
		w.last100 = w.last100[len(w.last100)-nodeWindowSize:]
	}
	w.last10 = append(w.last10, severity)
	if len(w.last10) > nodeEgregiousLookback {
		w.last10 = w.last10[len(w.last10)-nodeEgregiousLookback:]
	}
}

// failRate is fraction of the in-window audits that failed (Pass==false).
// Returns 0 for an empty window.
func (w *nodeWindow) failRate() float64 {
	if len(w.last100) == 0 {
		return 0
	}
	fails := 0
	for _, pass := range w.last100 {
		if !pass {
			fails++
		}
	}
	return float64(fails) / float64(len(w.last100))
}

// recentEgregious is true if any of the last nodeEgregiousLookback audits
// had severity strictly greater than egregiousSeverity.
func (w *nodeWindow) recentEgregious() bool {
	for _, s := range w.last10 {
		if s > egregiousSeverity {
			return true
		}
	}
	return false
}

// rateController is the in-memory state for the adaptive control law.
// It is NOT goroutine-safe; the embedding Engine serialises access via
// its own mutex.
type rateController struct {
	nodes         map[types.NodeID]*nodeWindow
	categoryFraud map[types.JobCategory]*emaCounter
}

func newRateController() *rateController {
	return &rateController{
		nodes:         make(map[types.NodeID]*nodeWindow),
		categoryFraud: make(map[types.JobCategory]*emaCounter),
	}
}

// currentAuditRate returns the current audit rate for (category, node),
// clamped to [FloorAuditRate, 1.0]. See package doc.
func (rc *rateController) currentAuditRate(category types.JobCategory, node types.NodeID) float64 {
	baseline := BaselineAuditRate
	perNode := rc.perNodeBump(node)
	perCategory := rc.perCategoryBump(category)

	rate := baseline + perNode + perCategory
	if rate < FloorAuditRate {
		rate = FloorAuditRate
	}
	if rate > 1.0 {
		rate = 1.0
	}
	return rate
}

// perNodeBump returns the per-node addend on top of the baseline.
//
//   - Unknown / empty-window node: 0.
//   - Any of the last 10 audits had severity > egregiousSeverity: 1.0
//     (the outer clamp pins the total rate to 1.0).
//   - Otherwise: linear in the last-100 failure rate, scaled to
//     [0, perNodeMaxLinear].
func (rc *rateController) perNodeBump(node types.NodeID) float64 {
	w, ok := rc.nodes[node]
	if !ok || len(w.last100) == 0 {
		return 0
	}
	if w.recentEgregious() {
		// Return something large enough that the outer clamp pins the
		// total rate to 1.0 even if baseline + perCategory > 0. The
		// clamp does the right thing regardless of perCategory because
		// we know baseline + perCategory <= 1.05 by construction.
		return 1.0
	}
	return perNodeMaxLinear * w.failRate()
}

// perCategoryBump returns the per-category addend on top of the
// baseline. The curve is linear-piecewise:
//
//   - r <= 0:        0
//   - 0 < r <= 0.1:  5.0 * r           (so 0 -> 0,   0.1 -> 0.5)
//   - 0.1 < r < 0.5: 0.5 + (r-0.1)*1.25 (so 0.1 -> 0.5, 0.5 -> 1.0)
//   - r >= 0.5:      1.0
//
// Unknown / warming-up categories get 0.
func (rc *rateController) perCategoryBump(category types.JobCategory) float64 {
	ema, ok := rc.categoryFraud[category]
	if !ok {
		return 0
	}
	r := ema.rate()
	switch {
	case r <= 0:
		return 0
	case r >= 0.5:
		return 1.0
	case r <= 0.1:
		return 5.0 * r
	default:
		// 0.1 -> 0.5, 0.5 -> 1.0; slope 0.5/0.4 = 1.25.
		return 0.5 + (r-0.1)*(0.5/0.4)
	}
}

// recordOutcome is the only mutator on the controller. The Engine layer
// pulls the worker NodeID from its own per-job index before calling
// this — types.AuditOutcome carries the verifiers but not the audited
// worker, so we can't derive it from outcome alone.
//
// Concurrency: caller (Engine) holds its mutex.
func (rc *rateController) recordOutcome(
	worker types.NodeID,
	category types.JobCategory,
	pass bool,
	severity float64,
) {
	// Per-node window.
	w, ok := rc.nodes[worker]
	if !ok {
		w = &nodeWindow{}
		rc.nodes[worker] = w
	}
	w.record(pass, severity)

	// Per-category EMA. A failed audit counts as a fraud event for
	// the EMA; a pass counts as a clean event. We use Pass==false as
	// the "fraud" signal because Severity is heuristic and not every
	// failure is egregious — but every failure is a confirmed
	// disagreement with the reference computer, which is what the
	// category-wide signal is meant to track.
	ema, ok := rc.categoryFraud[category]
	if !ok {
		ema = newEMA(categoryEMAAlpha)
		rc.categoryFraud[category] = ema
	}
	ema.record(!pass)
}

// reportOutcome exists for interface symmetry with the AuditEngine
// contract but is intentionally a no-op: types.AuditOutcome does not
// carry the audited worker's NodeID, so the controller can't update its
// per-node state from it. The Engine layer calls recordOutcome directly
// with the worker resolved from its own job index.
func (rc *rateController) reportOutcome(outcome types.AuditOutcome) {
	_ = outcome
}
