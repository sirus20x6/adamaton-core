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
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/stealth"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// ErrReputationCapInsufficient is returned by Submit when the worker's
// effective reputation cap (in USDC-denominated score units) is less than
// the job's gross value (in USDC) AND no credit can cover the shortfall
// (no publisher credit policy, or the policy's limits are exhausted).
// Callers can detect this via errors.Is.
var ErrReputationCapInsufficient = errors.New("worker reputation cap insufficient for job value")

// ErrIdentityRegistrationMissingDonation is returned when a
// JobIdentityRegistration job has a non-positive donation value. The
// donation value (job.Value) is the gwei-denominated stake the
// registering node puts up to mint their identity.
var ErrIdentityRegistrationMissingDonation = errors.New("identity-registration job requires positive donation value")

// IdentityRegistrationSeverityFailThreshold is the audit severity above
// which an identity-registration job is considered failed. Stricter than
// paid-job auditing (which has graduated severity bands) because identity
// creation is a one-shot trust event — anything beyond a trivial drift
// must block the mint.
const IdentityRegistrationSeverityFailThreshold = 0.5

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
	HighValueAuditThreshold types.Money

	// DeferSettlement, when true, makes Submit() stop after the audit
	// outcome is posted (step 7) without calling Ledger.SettleJob /
	// Ledger.ReleaseFromJob (step 8). Settlement is left to an external
	// process — in v1.1 this is the finalize-bot (cmd/finalize-bot), which
	// calls Audit.finalize(jobID) after the dispute window closes; the
	// contract's finalize() in turn calls Ledger.settleJob or
	// Ledger.releaseFromJob.
	//
	// When DeferSettlement is true:
	//   - outcome.PaidToWorker stays 0 (the actual payout is unknown until
	//     finalize lands; observe via the ledger-monitor or audit-monitor).
	//   - outcome.Slashed stays 0 on the slash path (same reason).
	//   - outcome.SettlementPending is true.
	//   - Credit repay (step 8.5) still runs based on the slashFraction
	//     inferred from the audit outcome — credit is an off-chain ledger
	//     concept and lives in the Federation engine.
	//   - The Lock release on provider/audit error paths (steps 5/7 error
	//     handlers) still runs, because those happen BEFORE any outcome is
	//     posted and there is no finalize path to clean them up.
	//
	// Default false (v1.0 inline-settlement behavior).
	DeferSettlement bool

	// StealthMode (Phase 8.2) — when true AND a Job carries a
	// non-empty StealthMetaAddress, the orchestrator derives a
	// one-time ERC-5564 stealth address per job and calls
	// Ledger.CommitStealth between LockForJob and audit. The
	// eventual on-chain settlement transparently routes payment
	// through the stealth path. Jobs WITHOUT a StealthMetaAddress
	// fall through to the v1.0 worker-EOA payment path even when
	// StealthMode is true — the publisher opts in per-job by
	// supplying the worker's meta-address.
	StealthMode bool

	// ZKReputationMode (Phase 8.3) — when true AND the configured
	// ReputationVerifier is non-nil, the rep-check step (Step 3 in
	// Submit) calls ReputationVerifier.Verify with the proof +
	// public inputs attached to the Job instead of reading
	// Federation.EffectiveReputationCap. The orchestrator learns
	// ONLY that the worker satisfies the predicate; the audit
	// history that qualifies them is hidden by the proof.
	//
	// Job's WITHOUT a ZKReputationProof fall through to the v1.0
	// federation-cap check even when ZKReputationMode is true —
	// the publisher opts in per-job by attaching the proof. This
	// lets publishers experiment with ZK predicates on some jobs
	// while keeping the cheap public-rep path for others.
	ZKReputationMode bool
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
		HighValueAuditThreshold: 100 * types.USDC,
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

	// ReputationVerifier (Phase 8.3) — only consulted in
	// ZKReputationMode + when the Job carries a proof. May be nil
	// when ZKReputationMode is off; non-nil enables the ZK
	// rep-check path. The eth-backed implementation wraps the
	// on-chain IReputationVerifier contract; tests use a stub.
	ReputationVerifier iface.ReputationVerifier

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
	PaidToWorker  types.Money
	Slashed       types.Money

	// CreditConsumed is the gwei amount of publisher→worker credit
	// charged at rep-check time to cover a reputation-cap shortfall.
	// Zero when the worker's rep was sufficient or no policy applied.
	CreditConsumed types.Gwei
	// CreditRepaid is the gwei amount actually returned to the publisher
	// on settle. Equals CreditConsumed on clean settlement; equals
	// CreditConsumed*(1-slashFraction) on partial slash; zero on full
	// slash (publisher eats the loss).
	CreditRepaid types.Gwei

	// IdentityMinted is true when a JobIdentityRegistration job's audit
	// passed and the donation credit was applied. The actual on-chain
	// mint happens via the AuditEngine's OnchainPoster (Part B) outside
	// this lifecycle; in-memory tests can assert against this flag.
	IdentityMinted bool

	// SettlementPending is true when DeferSettlement was set and the
	// orchestrator returned without calling SettleJob/ReleaseFromJob.
	// In this case PaidToWorker and Slashed are zero regardless of the
	// audit decision; the actual settlement is driven by an external
	// process (in v1.1, the finalize-bot calling Audit.finalize).
	SettlementPending bool `json:"settlement_pending,omitempty"`

	Error error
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

	// Identity-registration jobs follow a distinct lifecycle: no rep
	// check, lock the donation 1:1 from the worker's stake, audit, and
	// on pass credit the donation + release the stake (the donation IS
	// the work, not a payment). On fail, full-slash the donation. The
	// helper returns the populated outcome; no other steps run.
	if job.Category == types.JobIdentityRegistration {
		return o.submitIdentityRegistration(job, outcome)
	}

	// Step 3: Check reputation cap. Worker must have rep cap (in
	// USDC-denominated score units) >= job.Value-in-USDC. Per
	// 01-contracts.md, rep score is roughly USDC-denominated.
	//
	// v1.0 addition (step 2.5): if the worker's cap is insufficient, try
	// to cover the shortfall from the publisher's credit policy. If
	// consumption succeeds, the (publisher, debt) pair is remembered for
	// repayment on settle.
	//
	// Phase 8.3 (ZKReputationMode): if the publisher attached a ZK
	// proof + the orchestrator has a verifier configured, skip the
	// public Federation.EffectiveReputationCap read entirely. The
	// proof attests "I have at least N passing audits committed
	// under root R with sum-severity <= S" — the orchestrator
	// learns nothing more about the worker's history. Predicate
	// satisfaction is treated as "rep cap covers job.Value"; the
	// credit-fallback path doesn't run because the worker provided
	// their own cryptographic credit.
	jobValueUSDC := int64(job.Value / types.USDC)
	var repCap int64
	zkPath := o.Config.ZKReputationMode && len(job.ZKReputationProof) > 0
	if zkPath {
		if zkErr := o.verifyZKReputation(job); zkErr != nil {
			outcome.Error = zkErr
			o.emit("job_rejected", map[string]any{
				"job":    string(job.ID),
				"worker": string(job.Worker),
				"value":  int64(job.Value),
				"reason": "zk_reputation_proof_rejected",
				"error":  zkErr.Error(),
			})
			return outcome, zkErr
		}
		o.emit("zk_reputation_verified", map[string]any{
			"job":              string(job.ID),
			"worker":           string(job.Worker),
			"min_passes":       int(job.ZKReputationMinPasses),
			"max_severity_bps": int(job.ZKReputationMaxSeverityBps),
		})
		// Treat the rep-check as passed; downstream credit-shortfall
		// branch falls through because repCap == jobValueUSDC.
		// (Future: a richer predicate could vary cap by the proven N
		// + severity, but v1.2 keeps the model binary.)
		repCap = jobValueUSDC
	} else {
		repCap = o.Federation.EffectiveReputationCap(job.Worker)
	}
	var creditConsumed types.Gwei
	if repCap < jobValueUSDC {
		shortfall := jobValueUSDC - repCap
		if job.Publisher == "" {
			err := fmt.Errorf("orchestrator: %s: %w (cap=%d, need=%d; no publisher to extend credit)",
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
		ok, ccErr := o.Federation.ConsumeCredit(job.Publisher, job.Worker, types.Gwei(shortfall))
		if ccErr != nil {
			wrapped := fmt.Errorf("orchestrator: %s: consume_credit: %w", "rep_check", ccErr)
			outcome.Error = wrapped
			return outcome, wrapped
		}
		if !ok {
			err := fmt.Errorf("orchestrator: %s: %w (cap=%d, need=%d, shortfall=%d; publisher credit unavailable)",
				"rep_check", ErrReputationCapInsufficient, repCap, jobValueUSDC, shortfall)
			outcome.Error = err
			o.emit("job_rejected", map[string]any{
				"job":       string(job.ID),
				"worker":    string(job.Worker),
				"publisher": string(job.Publisher),
				"value":     int64(job.Value),
				"reason":    "credit_unavailable",
				"rep_cap":   repCap,
				"shortfall": shortfall,
			})
			return outcome, err
		}
		creditConsumed = types.Gwei(shortfall)
		outcome.CreditConsumed = creditConsumed
		o.emit("credit_consumed", map[string]any{
			"job":       string(job.ID),
			"publisher": string(job.Publisher),
			"worker":    string(job.Worker),
			"amount":    int64(creditConsumed),
		})
	}

	// Step 4: Lock stake + gross. R2's 5-arg lockForJob escrows both
	// legs: worker's stake (value * stakeMultiplier) and publisher's gross
	// (job.Value). SettleJob and ReleaseFromJob are mutually exclusive
	// consumers of the lock record — Step 8 below picks one.
	mult, ok := o.Config.StakeMultiplier[job.Category]
	if !ok {
		slog.Warn("no stake multiplier for category, using default 10x", "category", job.Category)
		mult = defaultStakeMultiplier
	}
	lockAmount := types.Money(float64(job.Value) * mult)
	publisher := job.Publisher
	if publisher == "" {
		// Solo workers without an explicit publisher self-fund: worker
		// acts as their own publisher for the gross leg. Preserves v0
		// test fixtures that don't set job.Publisher.
		publisher = job.Worker
	}
	if err := o.Ledger.LockForJob(job.Worker, publisher, job.ID, lockAmount, job.Value); err != nil {
		wrapped := fmt.Errorf("orchestrator: %s: %w", "lock_stake", err)
		outcome.Error = wrapped
		o.emit("job_rejected", map[string]any{
			"job":         string(job.ID),
			"worker":      string(job.Worker),
			"value":       int64(job.Value),
			"reason":      "lock_failed",
			"lock_amount": int64(lockAmount),
			"error":       err.Error(),
		})
		return outcome, wrapped
	}

	// Step 4.5 (Phase 8.2): if stealth mode is on AND the publisher
	// supplied a worker meta-address, derive a one-time stealth
	// address + commit it to the ledger. The eventual SettleJob will
	// transparently route payment through the stealth path. Errors
	// here are non-fatal — the orchestrator continues with the v1.0
	// worker-EOA payment path so a transient RPC issue can't strand
	// the lock.
	if o.Config.StealthMode && len(job.StealthMetaAddress) > 0 {
		if commitErr := o.commitStealthForJob(job); commitErr != nil {
			slog.Warn("orchestrator: stealth commit failed; falling back to worker-EOA payment",
				"job", string(job.ID), "err", commitErr)
		}
	}

	// Step 5: Execute. If the provider errors, the lock must be released
	// (slashFraction=0 — provider failure is not worker fraud) before we
	// return.
	receipt, err := o.Provider.Run(job)
	if err != nil {
		// Best-effort lock release on provider failure. In DeferSettlement
		// mode we leave the lock parked: under eth.LedgerEngine the
		// inline release would revert (AUDIT_ROLE is the Audit proxy, not
		// the orchestrator signer). The lock will require admin or
		// finalize-bot cleanup; logged so operators can track it.
		o.releaseLockOnError(job.ID, "provider_error")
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
			o.releaseLockOnError(job.ID, "audit_error")
			wrapped := fmt.Errorf("orchestrator: %s: %w", "audit", fErr)
			outcome.Error = wrapped
			return outcome, wrapped
		}
		auditOutcome = &forced
		audited = true
	} else {
		wasAudited, oc, aErr := o.Audit.SubmitJobForAudit(job, receipt)
		if aErr != nil {
			o.releaseLockOnError(job.ID, "audit_error")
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

	// Step 8: Either release (slash path) OR settle (clean path) — never
	// both. R2's lockForJob 5-arg model makes the two operations
	// mutually-exclusive consumers of the lock record.
	//
	// In DeferSettlement mode (v1.1 on-chain ledger + finalize-bot), this
	// step is SKIPPED entirely: the on-chain Audit.finalize(jobID) — called
	// by the finalize-bot after the dispute window — drives the lock
	// consumption via Ledger.settleJob/releaseFromJob on-chain. Calling
	// inline here would race with finalize() and revert with UnknownJob.
	// PaidToWorker and Slashed stay zero; SettlementPending signals to
	// callers that the actual payout/slash is observable via the
	// ledger-monitor or audit-monitor once finalize lands.
	//
	// poolTaxRate is looked up via the worker's pool, if pooled.
	var poolTaxRate float64
	workerPool, pooled := o.Federation.PoolOf(job.Worker)
	if pooled {
		poolTaxRate = o.Federation.PoolTaxRate(workerPool)
	}

	if o.Config.DeferSettlement {
		outcome.SettlementPending = true
	} else if slashFraction > 0 {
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

	// Step 8.5/8.6: Credit repay. If credit was consumed at rep-check
	// time, the repay is proportional to (1 - slashFraction):
	//   - clean settle (slashFraction == 0)  -> repay full debt
	//   - partial slash (0 < frac < 1)       -> repay debt * (1 - frac)
	//   - full slash (frac == 1)             -> no repay; emit default
	if creditConsumed > 0 {
		switch {
		case slashFraction >= 1.0:
			o.emit("credit_defaulted", map[string]any{
				"job":       string(job.ID),
				"publisher": string(job.Publisher),
				"worker":    string(job.Worker),
				"amount":    int64(creditConsumed),
			})
		default:
			repayAmount := types.Gwei(float64(creditConsumed) * (1.0 - slashFraction))
			if repayAmount < 0 {
				repayAmount = 0
			}
			if repayAmount > creditConsumed {
				repayAmount = creditConsumed
			}
			if err := o.Federation.RepayCredit(job.Publisher, job.Worker, repayAmount); err != nil {
				slog.Warn("failed to repay credit",
					"job", string(job.ID),
					"publisher", string(job.Publisher),
					"worker", string(job.Worker),
					"amount", int64(repayAmount),
					"err", err)
			} else {
				outcome.CreditRepaid = repayAmount
				o.emit("credit_repaid", map[string]any{
					"job":       string(job.ID),
					"publisher": string(job.Publisher),
					"worker":    string(job.Worker),
					"amount":    int64(repayAmount),
				})
			}
		}
	}

	// Step 9: Record settlement volume (pool tier tracking). Only when
	// settled and the worker is pooled.
	if slashFraction < 1.0 && pooled {
		if err := o.Federation.RecordSettlement(workerPool, job.Value); err != nil {
			// Non-fatal: log and proceed. Volume tracking is observability.
			slog.Warn("failed to record settlement volume",
				"job", string(job.ID), "pool", string(workerPool), "err", err)
		}
	}

	// Step 10: Update reputation from the audit outcome.
	//
	// In DeferSettlement mode the on-chain Audit.finalize call (run
	// by finalize-bot after the dispute window) cascades to
	// Federation.onAuditOutcome inside the same tx — see Audit.sol's
	// finalize() near the IFederationMin(federation).onAuditOutcome
	// line. Calling it inline here from the orchestrator's signer
	// would be (a) duplicate and (b) against an eth-backed Federation
	// it reverts unconditionally because the signer doesn't hold
	// AUDIT_ROLE (only the Audit contract does). Skip in defer mode;
	// the rep update lands at finalize. The in-memory federation
	// path used by tests still needs the inline call.
	if audited && auditOutcome != nil && !o.Config.DeferSettlement {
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

	// Step 12: Telemetry — slash / settle terminal events. Suppressed in
	// DeferSettlement mode because the actual payout/slashed amounts are
	// unknown until the on-chain finalize lands; emitting these events
	// with Slashed=0 / PaidToWorker=0 would mislead downstream observers
	// into thinking the job settled for nothing. In v1.1 the finalize-bot
	// (or ledger/audit monitors watching contract events) is the
	// authoritative source for the terminal settlement telemetry.
	if !o.Config.DeferSettlement {
		if slashFraction > 0 {
			o.emit("job_slashed", map[string]any{
				"job":            string(job.ID),
				"worker":         string(job.Worker),
				"value":          int64(job.Value),
				"slash_fraction": slashFraction,
				"slashed":        int64(outcome.Slashed),
				"paid_to_worker": int64(outcome.PaidToWorker),
			})
		}
		if slashFraction < 1.0 {
			o.emit("job_settled", map[string]any{
				"job":            string(job.ID),
				"worker":         string(job.Worker),
				"value":          int64(job.Value),
				"paid_to_worker": int64(outcome.PaidToWorker),
				"slash_fraction": slashFraction,
			})
		}
	}

	return outcome, nil
}

// submitIdentityRegistration drives the v1.0 identity-registration
// lifecycle. The registering node is both publisher and worker — they
// put up the donation as a stake commitment, do the compute work, and
// on audit pass earn donation-credit + recover their stake. On audit
// fail, the donation is fully slashed and no identity is minted.
//
// Lifecycle differs from the paid-job path:
//   - No reputation cap check (the node has no identity yet).
//   - Lock is 1:1 with job.Value (no stake multiplier). The donation
//     IS the stake commitment.
//   - On audit PASS (severity <= threshold): release with slashFraction=0
//     (return all stake), call AddDonationCredit. Do NOT SettleJob —
//     the donation isn't a payment, it's the work.
//   - On audit FAIL (severity > threshold): release with slashFraction=1
//     (full slash). Do NOT call AddDonationCredit.
//   - On-chain mint happens via Audit's OnchainPoster (Part B) — that
//     emits a chain event Audit.sol consumes to call
//     Registry.mintIdentity. The in-memory lifecycle here records
//     IdentityMinted=true on PASS as the local signal.
func (o *Orchestrator) submitIdentityRegistration(job types.Job, outcome Outcome) (Outcome, error) {
	if job.Value <= 0 {
		err := fmt.Errorf("orchestrator: %s: %w", "register_validate", ErrIdentityRegistrationMissingDonation)
		outcome.Error = err
		return outcome, err
	}

	// Lock the donation 1:1 from the registering node's deposited stake.
	// The node must have deposited via the ledger before this Submit call.
	// Identity registration is self-funded: worker = publisher, donation
	// stake only (no separate gross payment).
	donation := job.Value
	if err := o.Ledger.LockForJob(job.Worker, job.Worker, job.ID, donation, 0); err != nil {
		wrapped := fmt.Errorf("orchestrator: %s: %w", "register_lock", err)
		outcome.Error = wrapped
		o.emit("identity_rejected", map[string]any{
			"job":      string(job.ID),
			"worker":   string(job.Worker),
			"donation": int64(donation),
			"reason":   "lock_failed",
			"error":    err.Error(),
		})
		return outcome, wrapped
	}

	// Execute (the registering node runs the donation work themselves).
	receipt, err := o.Provider.Run(job)
	if err != nil {
		o.releaseLockOnError(job.ID, "register_provider_error")
		wrapped := fmt.Errorf("orchestrator: %s: %w", "register_execute", err)
		outcome.Error = wrapped
		o.emit("identity_rejected", map[string]any{
			"job":    string(job.ID),
			"worker": string(job.Worker),
			"reason": "provider_run_error",
			"error":  err.Error(),
		})
		return outcome, wrapped
	}
	outcome.Receipt = &receipt

	// Identity registration is a one-shot trust event: always ForceAudit.
	auditOutcome, aErr := o.Audit.ForceAudit(job, receipt)
	if aErr != nil {
		o.releaseLockOnError(job.ID, "register_audit_error")
		wrapped := fmt.Errorf("orchestrator: %s: %w", "register_audit", aErr)
		outcome.Error = wrapped
		return outcome, wrapped
	}
	outcome.Audit = &auditOutcome

	// Pass/fail decision: severity > threshold ⇒ fail and full slash.
	// We honor outcome.Pass too — an explicit failed outcome (Pass=false)
	// fails even if severity is low.
	registrationPassed := auditOutcome.Pass && auditOutcome.Severity <= IdentityRegistrationSeverityFailThreshold
	var slashFraction float64
	if !registrationPassed {
		slashFraction = 1.0
	}
	outcome.SlashFraction = slashFraction

	// Terminal release. In DeferSettlement mode the on-chain audit
	// outcome is what the finalize-bot will eventually consume to release
	// the lock; we skip the inline consume here. outcome.Slashed stays 0
	// because the actual on-chain slash amount won't be known until
	// finalize lands. The donation-credit and identity-mint side-effects
	// below are NOT gated on settlement — they're Federation state
	// changes that depend on registrationPassed, which is known here.
	var slashed types.Gwei
	if o.Config.DeferSettlement {
		outcome.SettlementPending = true
	} else {
		s, _, relErr := o.Ledger.ReleaseFromJob(job.ID, slashFraction)
		if relErr != nil {
			wrapped := fmt.Errorf("orchestrator: %s: %w", "register_release", relErr)
			outcome.Error = wrapped
			return outcome, wrapped
		}
		slashed = s
		outcome.Slashed = slashed
	}

	if registrationPassed {
		if err := o.Federation.AddDonationCredit(job.Worker, donation); err != nil {
			slog.Warn("failed to add donation credit on identity pass",
				"job", string(job.ID), "worker", string(job.Worker), "err", err)
		} else {
			outcome.IdentityMinted = true
		}
		// Apply audit outcome to reputation (rewards the donation work).
		if err := o.Federation.OnAuditOutcome(auditOutcome); err != nil {
			slog.Warn("failed to apply identity audit outcome to reputation",
				"job", string(job.ID), "audit_id", string(auditOutcome.ID), "err", err)
		}
		o.emit("identity_minted", map[string]any{
			"job":      string(job.ID),
			"worker":   string(job.Worker),
			"donation": int64(donation),
			"audit_id": string(auditOutcome.ID),
		})
	} else {
		// Failed registration: identity NOT minted, donation routed to
		// reserve via the slash, audit outcome reported for fraud
		// telemetry / control law.
		o.Audit.ReportDetectedFraud(auditOutcome)
		o.emit("identity_rejected", map[string]any{
			"job":        string(job.ID),
			"worker":     string(job.Worker),
			"donation":   int64(donation),
			"audit_id":   string(auditOutcome.ID),
			"similarity": auditOutcome.Similarity,
			"severity":   auditOutcome.Severity,
			"slashed":    int64(slashed),
			"reason":     "audit_failed",
		})
	}

	return outcome, nil
}

// severityToSlashFraction maps the audit severity score (0..1) to the
// fraction of locked stake to slash. The mapping is a strict linear
// identity, matching the on-chain clamp in Audit.sol's finalize():
//
//	severity <= 0  -> 0
//	0 < severity < 1  -> severity
//	severity >= 1  -> 1.0
//
// In v1.1 the on-chain Audit.finalize is the authoritative settlement
// path under DeferSettlement: true. This Go function exists only for
// the legacy inline DeferSettlement: false path; its semantics MUST
// match the contract so that the two modes produce identical slashes
// for any given audit outcome. See
// p2p/eth/testharness/severity_parity_e2e_test.go for the cross-check.
func severityToSlashFraction(severity float64) float64 {
	switch {
	case severity <= 0:
		return 0
	case severity >= 1:
		return 1.0
	default:
		return severity
	}
}

// releaseLockOnError handles the error-path lock release for the main
// Submit() flow. In v1.0 inline mode (DeferSettlement=false) it calls
// Ledger.ReleaseFromJob(jobID, 0) and logs any failure. In v1.1
// deferred mode (DeferSettlement=true) it does NOT call ReleaseFromJob
// at all — under eth.LedgerEngine that call reverts because AUDIT_ROLE
// is held by the Audit proxy contract, not by the orchestrator's
// signer. The lock is left parked on chain; operators must use an
// admin force-release path (v1.2 follow-up) or wait for a posted
// audit outcome to clean it up via the finalize-bot. The
// `orchestrator: lock parked` log line tags this so ops can monitor.
//
// reason is a short kebab-case label for the failure mode
// (e.g. "provider_error", "audit_error") so the log can be correlated
// with the structured telemetry event the caller emits next.
func (o *Orchestrator) releaseLockOnError(jobID types.JobID, reason string) {
	if o.Config.DeferSettlement {
		slog.Info("orchestrator: lock parked (DeferSettlement)",
			"job", string(jobID), "reason", reason,
			"note", "release deferred to finalize path or v1.2 admin tool")
		return
	}
	if _, _, relErr := o.Ledger.ReleaseFromJob(jobID, 0); relErr != nil {
		slog.Error("failed to release lock after orchestrator error",
			"job", string(jobID), "reason", reason, "release_err", relErr)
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

// commitStealthForJob derives a one-time ERC-5564 stealth address from
// the worker's meta-address attached to the job and commits it to the
// ledger. Called only when OrchestratorConfig.StealthMode is true and
// job.StealthMetaAddress is non-empty.
//
// The metadata blob committed on-chain is the single-byte view tag
// (scheme 0x01 requirement) plus the jobId bytes as a publisher-side
// hint so worker scanners can cheaply correlate the announcement
// with the inflight job. App-specific extras land here later if the
// orchestrator grows a richer payload format.
func (o *Orchestrator) commitStealthForJob(job types.Job) error {
	meta, err := stealth.ParseMetaAddress(string(job.StealthMetaAddress))
	if err != nil {
		// Not a string form — try as raw bytes (66-byte
		// compressed(S)||compressed(V)).
		if len(job.StealthMetaAddress) != stealth.MetaAddressLen {
			return fmt.Errorf("stealth meta-address: %w", err)
		}
		// hex-encode and re-parse so we use a single decode path.
		meta, err = stealth.ParseMetaAddress("0x" + hex.EncodeToString(job.StealthMetaAddress))
		if err != nil {
			return fmt.Errorf("stealth meta-address bytes: %w", err)
		}
	}
	ann, err := stealth.DeriveStealthAddress(meta)
	if err != nil {
		return fmt.Errorf("derive stealth address: %w", err)
	}

	// Metadata layout (scheme 0x01): view-tag byte followed by the
	// 32-byte jobId. Workers' scanners short-circuit on the tag; the
	// jobId hint costs them nothing extra and lets the dashboard's
	// stealth-announcements view correlate with audit outcomes.
	jobIDHash := crypto.Keccak256([]byte(string(job.ID)))
	metadata := make([]byte, 0, 1+len(jobIDHash))
	metadata = append(metadata, ann.ViewTag)
	metadata = append(metadata, jobIDHash...)

	if err := o.Ledger.CommitStealth(
		job.ID,
		ann.StealthAddress.Bytes(),
		stealth.SchemeSECP256K1,
		ann.EphemeralPubKey,
		metadata,
	); err != nil {
		return fmt.Errorf("ledger.CommitStealth: %w", err)
	}
	o.emit("stealth_committed", map[string]any{
		"job":             string(job.ID),
		"stealth_address": ann.StealthAddress.Hex(),
		"view_tag":        fmt.Sprintf("0x%02x", ann.ViewTag),
	})
	return nil
}

// verifyZKReputation runs the configured ReputationVerifier against
// the proof + public inputs attached to the Job. Called only when
// OrchestratorConfig.ZKReputationMode is on AND the Job carries a
// non-empty ZKReputationProof.
//
// Returns nil on a valid proof; any verification failure (or a nil
// verifier when one was required) returns an error suitable for
// returning straight from Submit's rep-check branch.
func (o *Orchestrator) verifyZKReputation(job types.Job) error {
	if o.ReputationVerifier == nil {
		return fmt.Errorf("orchestrator: ZKReputationMode is on but ReputationVerifier is nil; cannot verify proof for job %s", job.ID)
	}
	// Predicate sanity-check on the orchestrator side — the
	// verifier contract will reject these too, but catching them
	// pre-RPC lets us return a cleaner error to the publisher.
	if job.ZKReputationMinPasses == 0 {
		return fmt.Errorf("orchestrator: ZKReputation predicate requires minPasses >= 1, got 0")
	}
	if job.ZKReputationMaxSeverityBps > 10_000 {
		return fmt.Errorf("orchestrator: ZKReputation predicate maxSeverityBps must be <= 10000, got %d", job.ZKReputationMaxSeverityBps)
	}
	if job.ZKReputationAccumulatorRoot == ([32]byte{}) {
		return fmt.Errorf("orchestrator: ZKReputation accumulator root must be non-zero")
	}
	if job.ZKReputationNullifierHash == ([32]byte{}) {
		return fmt.Errorf("orchestrator: ZKReputation nullifier hash must be non-zero")
	}
	if err := o.ReputationVerifier.Verify(
		job.ZKReputationProof,
		job.ZKReputationAccumulatorRoot,
		job.ZKReputationMinPasses,
		job.ZKReputationMaxSeverityBps,
		job.ZKReputationContextHash,
		job.ZKReputationNullifierHash,
	); err != nil {
		return fmt.Errorf("orchestrator: ReputationVerifier.Verify: %w", err)
	}
	return nil
}
