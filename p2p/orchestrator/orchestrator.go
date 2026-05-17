// Package orchestrator implements the P2P job lifecycle state machine.
//
// The Orchestrator drives a Job through twelve canonical phases — offer,
// accept, reputation check, stake lock, execute, audit, slash compute,
// settle, volume record, reputation update, fraud report, telemetry — by
// calling into three pluggable engines (Ledger, Audit, Federation) and a
// ComputeProvider. The canonical contract for this lifecycle lives in
// docs/p2p-plan/01-contracts.md (§ Job lifecycle).
//
// The orchestrator owns no state of its own (apart from configuration);
// every mutation is delegated to one of the engines, which are the sole
// writers of their own subsystem state.
package orchestrator

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// ErrReputationCapInsufficient is returned by Submit when the worker's
// effective reputation cap (in USDC-denominated score units) is less than
// the job's gross value (in USDC). Callers can detect this via errors.Is.
var ErrReputationCapInsufficient = errors.New("worker reputation cap insufficient for job value")

// OrchestratorConfig is the static policy the orchestrator consults during
// lifecycle execution. Values are read once per Submit call and never
// mutated; safe for sharing across goroutines.
type OrchestratorConfig struct {
	// StakeMultiplier maps a job category to the multiplier applied to
	// job.Value when locking worker stake. Categories not present in the
	// map default to defaultStakeMultiplier (10x) with a warning log.
	StakeMultiplier map[types.JobCategory]float64

	// HighValueAuditThreshold: jobs with Value >= this trigger ForceAudit
	// rather than probabilistic SubmitJobForAudit. Per the design,
	// high-value jobs should be ~100% audited.
	HighValueAuditThreshold types.Gwei
}

// defaultStakeMultiplier is used when a job category isn't present in
// OrchestratorConfig.StakeMultiplier. 10x matches the cheap-category
// guidance in 00-shared-context.md § Stake.
const defaultStakeMultiplier = 10.0

// DefaultConfig returns sensible defaults for v0: 10x stake on the two
// supported categories (embedding, rerank) and a high-value audit gate
// at 100 USDC.
func DefaultConfig() OrchestratorConfig {
	return OrchestratorConfig{
		StakeMultiplier: map[types.JobCategory]float64{
			types.JobEmbedding: 10.0,
			types.JobRerank:    10.0,
		},
		HighValueAuditThreshold: 100 * types.ETH,
	}
}

// Orchestrator drives a job through its lifecycle by calling into three
// engines (Ledger, Audit, Federation) and a ComputeProvider. The
// orchestrator owns no state of its own.
type Orchestrator struct {
	Ledger     iface.LedgerEngine
	Audit      iface.AuditEngine
	Federation iface.FederationEngine
	Provider   iface.ComputeProvider

	Config OrchestratorConfig
}

// Outcome is the structured result of a Submit call. Fields are
// optional: Receipt is nil if the worker never ran; Audit is nil if
// the job was not audited; PaidToWorker is zero on slash; Slashed is
// non-zero only when slashFraction > 0.
type Outcome struct {
	Job           types.Job
	Receipt       *types.JobReceipt
	Audit         *types.AuditOutcome
	SlashFraction float64
	PaidToWorker  types.Gwei
	Slashed       types.Gwei
	Error         error
}

// Submit drives the job from offer through settle (or slash). It
// implements the 12-step lifecycle in 01-contracts.md § Job lifecycle.
//
// On error, Submit returns the (partial) Outcome populated up to the
// failing step and an error wrapped with the phase name.
func (o *Orchestrator) Submit(job types.Job) (Outcome, error) {
	outcome := Outcome{Job: job}

	// Step 1: Offer. Basic validation.
	if job.ID == "" {
		err := fmt.Errorf("orchestrator: %s: %w", "offer", errors.New("empty job ID"))
		outcome.Error = err
		return outcome, err
	}
	if job.Worker == "" {
		err := fmt.Errorf("orchestrator: %s: %w", "offer", errors.New("job missing worker (step 2 must precede Submit)"))
		outcome.Error = err
		return outcome, err
	}
	if job.Value <= 0 {
		err := fmt.Errorf("orchestrator: %s: %w", "offer", errors.New("job value must be positive"))
		outcome.Error = err
		return outcome, err
	}

	// Step 2: Quote/Accept. The caller is expected to have populated
	// job.Worker via a ComputeProvider quote before invoking Submit, so
	// we treat this as a pre-condition (validated above). Emit the
	// telemetry event marking the offer was accepted.
	o.emit("job_offered", map[string]any{
		"job":      string(job.ID),
		"worker":   string(job.Worker),
		"value":    int64(job.Value),
		"category": string(job.Category),
	})

	// Step 3: Check reputation cap. Worker must have rep cap (in
	// USDC-denominated score units) >= job.Value-in-USDC. Per
	// 01-contracts.md, rep score is roughly USDC-denominated.
	jobValueUSDC := int64(job.Value / types.ETH)
	repCap := o.Federation.EffectiveReputationCap(job.Worker)
	if repCap < jobValueUSDC {
		err := fmt.Errorf("orchestrator: %s: %w (cap=%d, need=%d)",
			"rep_check", ErrReputationCapInsufficient, repCap, jobValueUSDC)
		outcome.Error = err
		o.emit("job_rejected", map[string]any{
			"job":     string(job.ID),
			"worker":  string(job.Worker),
			"value":   int64(job.Value),
			"reason":  "reputation_cap_insufficient",
			"rep_cap": repCap,
		})
		return outcome, err
	}

	// Step 4: Lock stake + gross. The contract escrows both legs at lock
	// time: the worker's stake (job.Value * stakeMultiplier) and the
	// publisher's gross payment (job.Value). Both come from each party's
	// available stake balance.
	mult, ok := o.Config.StakeMultiplier[job.Category]
	if !ok {
		slog.Warn("no stake multiplier for category, using default 10x", "category", job.Category)
		mult = defaultStakeMultiplier
	}
	stakeAmount := types.Gwei(float64(job.Value) * mult)
	grossAmount := job.Value
	if err := o.Ledger.LockForJob(job.Worker, job.Publisher, job.ID, stakeAmount, grossAmount); err != nil {
		wrapped := fmt.Errorf("orchestrator: %s: %w", "lock_stake", err)
		outcome.Error = wrapped
		o.emit("job_rejected", map[string]any{
			"job":          string(job.ID),
			"worker":       string(job.Worker),
			"publisher":    string(job.Publisher),
			"value":        int64(job.Value),
			"reason":       "lock_failed",
			"stake_amount": int64(stakeAmount),
			"gross_amount": int64(grossAmount),
			"error":        err.Error(),
		})
		return outcome, wrapped
	}

	// Step 5: Execute. If the provider errors, the lock must be released
	// (slashFraction=0 — provider failure is not worker fraud) before we
	// return.
	receipt, err := o.Provider.Run(job)
	if err != nil {
		// Best-effort lock release on provider failure. We propagate
		// the original provider error; release errors are logged only.
		if _, _, relErr := o.Ledger.ReleaseFromJob(job.ID, 0); relErr != nil {
			slog.Error("failed to release lock after provider error",
				"job", string(job.ID), "release_err", relErr)
		}
		wrapped := fmt.Errorf("orchestrator: %s: %w", "execute", err)
		outcome.Error = wrapped
		o.emit("job_rejected", map[string]any{
			"job":    string(job.ID),
			"worker": string(job.Worker),
			"reason": "provider_run_error",
			"error":  err.Error(),
		})
		return outcome, wrapped
	}
	outcome.Receipt = &receipt

	// Step 6: Audit (probabilistic or forced).
	var (
		auditOutcome *types.AuditOutcome
		audited      bool
	)
	if job.Value >= o.Config.HighValueAuditThreshold {
		forced, fErr := o.Audit.ForceAudit(job, receipt)
		if fErr != nil {
			// Audit machinery failure: release lock clean and propagate.
			if _, _, relErr := o.Ledger.ReleaseFromJob(job.ID, 0); relErr != nil {
				slog.Error("failed to release lock after audit error",
					"job", string(job.ID), "release_err", relErr)
			}
			wrapped := fmt.Errorf("orchestrator: %s: %w", "audit", fErr)
			outcome.Error = wrapped
			return outcome, wrapped
		}
		auditOutcome = &forced
		audited = true
	} else {
		wasAudited, oc, aErr := o.Audit.SubmitJobForAudit(job, receipt)
		if aErr != nil {
			if _, _, relErr := o.Ledger.ReleaseFromJob(job.ID, 0); relErr != nil {
				slog.Error("failed to release lock after audit error",
					"job", string(job.ID), "release_err", relErr)
			}
			wrapped := fmt.Errorf("orchestrator: %s: %w", "audit", aErr)
			outcome.Error = wrapped
			return outcome, wrapped
		}
		audited = wasAudited
		auditOutcome = oc
	}
	outcome.Audit = auditOutcome

	// Step 7: Compute slashFraction from severity.
	var slashFraction float64
	if audited && auditOutcome != nil {
		slashFraction = severityToSlashFraction(auditOutcome.Severity)
	}
	outcome.SlashFraction = slashFraction

	// Telemetry: audit pass/fail.
	if audited && auditOutcome != nil {
		if auditOutcome.Pass {
			o.emit("audit_pass", map[string]any{
				"job":        string(job.ID),
				"worker":     string(job.Worker),
				"audit_id":   string(auditOutcome.ID),
				"similarity": auditOutcome.Similarity,
			})
		} else {
			o.emit("audit_fail", map[string]any{
				"job":            string(job.ID),
				"worker":         string(job.Worker),
				"audit_id":       string(auditOutcome.ID),
				"similarity":     auditOutcome.Similarity,
				"severity":       auditOutcome.Severity,
				"slash_fraction": slashFraction,
			})
		}
	}

	// Step 8: Release OR settle (mutually exclusive). The contract holds
	// both legs of the trade in the lock record, and each terminal call
	// consumes the record:
	//   - ReleaseFromJob (slash path): publisher gets full refund, worker
	//     stake is split between insurance reserve (slashed) and worker
	//     available (returned). No worker payment.
	//   - SettleJob (clean path): worker gets paid (gross net of taxes),
	//     worker stake released fully. Publisher's gross is consumed.
	// We route based on slashFraction: any positive slash → slash path.
	var workerPool types.PoolID
	pooled := false
	var poolTaxRate float64
	workerPool, pooled = o.Federation.PoolOf(job.Worker)
	if pooled {
		poolTaxRate = o.Federation.PoolTaxRate(workerPool)
	}

	if slashFraction > 0 {
		slashed, _, relErr := o.Ledger.ReleaseFromJob(job.ID, slashFraction)
		if relErr != nil {
			wrapped := fmt.Errorf("orchestrator: %s: %w", "release", relErr)
			outcome.Error = wrapped
			return outcome, wrapped
		}
		outcome.Slashed = slashed
	} else {
		paid, sErr := o.Ledger.SettleJob(job.ID, poolTaxRate)
		if sErr != nil {
			wrapped := fmt.Errorf("orchestrator: %s: %w", "settle", sErr)
			outcome.Error = wrapped
			return outcome, wrapped
		}
		outcome.PaidToWorker = paid
	}

	// Step 9: Record settlement volume (pool tier tracking). Only when
	// settled (clean path) and the worker is pooled.
	if slashFraction == 0 && pooled {
		if err := o.Federation.RecordSettlement(workerPool, job.Value); err != nil {
			// Non-fatal: log and proceed. Volume tracking is observability.
			slog.Warn("failed to record settlement volume",
				"job", string(job.ID), "pool", string(workerPool), "err", err)
		}
	}

	// Step 10: Update reputation from the audit outcome.
	if audited && auditOutcome != nil {
		if err := o.Federation.OnAuditOutcome(*auditOutcome); err != nil {
			slog.Warn("failed to apply audit outcome to reputation",
				"job", string(job.ID), "audit_id", string(auditOutcome.ID), "err", err)
		}
	}

	// Step 11: Report fraud to the audit controller's control law.
	// Only fire for audited failures.
	if audited && auditOutcome != nil && !auditOutcome.Pass {
		o.Audit.ReportDetectedFraud(*auditOutcome)
	}

	// Step 12: Telemetry — slash / settle terminal events. Mutually
	// exclusive: a job is either slashed (publisher refunded, worker
	// stake split) or settled (worker paid, stake released).
	if slashFraction > 0 {
		o.emit("job_slashed", map[string]any{
			"job":            string(job.ID),
			"worker":         string(job.Worker),
			"publisher":      string(job.Publisher),
			"value":          int64(job.Value),
			"slash_fraction": slashFraction,
			"slashed":        int64(outcome.Slashed),
		})
	} else {
		o.emit("job_settled", map[string]any{
			"job":            string(job.ID),
			"worker":         string(job.Worker),
			"value":          int64(job.Value),
			"paid_to_worker": int64(outcome.PaidToWorker),
		})
	}

	return outcome, nil
}

// severityToSlashFraction maps the audit severity score (0..1) to the
// fraction of locked stake to slash. Mapping is:
//
//	severity == 0          -> 0
//	0 < severity < 0.3     -> severity            (mild — linear)
//	0.3 <= severity < 0.7  -> 0.5 + severity/2    (escalating)
//	severity >= 0.7        -> 1.0                 (egregious — full slash)
//
// Negative severities clamp to 0; severities > 1 clamp to 1.
func severityToSlashFraction(severity float64) float64 {
	switch {
	case severity <= 0:
		return 0
	case severity < 0.3:
		return severity
	case severity < 0.7:
		return 0.5 + severity/2
	default:
		return 1.0
	}
}

// emit is a thin wrapper around Federation.EmitEvent that stamps the
// current time and logs (but doesn't propagate) emit errors. Telemetry
// is best-effort — a broken metrics pipe should never block settlement.
func (o *Orchestrator) emit(kind string, payload map[string]any) {
	ev := types.TelemetryEvent{
		Kind:    kind,
		Payload: payload,
		At:      time.Now(),
	}
	if err := o.Federation.EmitEvent(ev); err != nil {
		slog.Warn("telemetry emit failed", "kind", kind, "err", err)
	}
}
