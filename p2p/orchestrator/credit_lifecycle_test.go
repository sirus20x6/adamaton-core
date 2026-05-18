package orchestrator

import (
	"errors"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// ---------------------------------------------------------------------------
// Credit-lifecycle tests (v1.0)
// ---------------------------------------------------------------------------
//
// These tests exercise the new Step 2.5 (credit consume on rep-cap
// shortfall) and Step 8.5/8.6 (proportional repay on settle, no-repay on
// full slash) paths added by Part C. Existing tests in orchestrator_test.go
// continue to cover the paid-job happy paths and slash bands; here we
// focus exclusively on the credit-line behavior.

// pubWorkerJob returns a paid-job fixture with publisher and worker set
// to the given IDs and the given value (in micro-USDC).
func pubWorkerJob(id types.JobID, publisher, worker types.NodeID, value types.Money) types.Job {
	j := makeJob(id, value)
	j.Publisher = publisher
	j.Worker = worker
	return j
}

// TestSubmit_CreditCoversShortfall_CleanSettle: a job whose value exceeds
// the worker's rep cap is accepted via publisher credit, and on clean
// settle the full debt is repaid to the publisher.
func TestSubmit_CreditCoversShortfall_CleanSettle(t *testing.T) {
	o, l, _, f, _ := newTestOrchestrator(t)
	f.repCap = 10 // worker rep cap = 10 USDC
	publisher := types.NodeID("pub-1")
	worker := types.NodeID("worker-cr-1")
	if err := f.SetPerClientCreditAs(publisher, 200, 1_000); err != nil {
		t.Fatalf("SetPerClientCredit: %v", err)
	}
	// jobValueUSDC = 50; shortfall = 40
	job := pubWorkerJob("job-credit-clean", publisher, worker, 50*types.USDC)
	// Make the ledger return zero slash so the path is "clean settle".
	l.releaseSlashedFor = func(float64) types.Money { return 0 }

	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if out.CreditConsumed != 40 {
		t.Errorf("CreditConsumed: want 40, got %d", out.CreditConsumed)
	}
	if out.CreditRepaid != 40 {
		t.Errorf("CreditRepaid: want 40 (clean settle), got %d", out.CreditRepaid)
	}
	debt, _ := f.OutstandingDebt(publisher, worker)
	if debt != 0 {
		t.Errorf("debt after clean settle: want 0, got %d", debt)
	}
	if len(f.creditConsumed) != 1 {
		t.Errorf("creditConsumed events: want 1, got %d", len(f.creditConsumed))
	}
	if len(f.creditRepaid) != 1 {
		t.Errorf("creditRepaid events: want 1, got %d", len(f.creditRepaid))
	}
	if !containsKind(f.emittedKinds, "credit_consumed") {
		t.Errorf("missing credit_consumed telemetry: %v", f.emittedKinds)
	}
	if !containsKind(f.emittedKinds, "credit_repaid") {
		t.Errorf("missing credit_repaid telemetry: %v", f.emittedKinds)
	}
}

// TestSubmit_CreditNoPolicy_RejectsJob: a worker with insufficient rep and
// no publisher credit policy gets rejected with ErrReputationCapInsufficient.
func TestSubmit_CreditNoPolicy_RejectsJob(t *testing.T) {
	o, _, _, f, _ := newTestOrchestrator(t)
	f.repCap = 10
	job := pubWorkerJob("job-no-policy", "publisher-no-policy", "worker-y", 50*types.USDC)

	_, err := o.Submit(job)
	if err == nil {
		t.Fatalf("expected ErrReputationCapInsufficient, got nil")
	}
	if !errors.Is(err, ErrReputationCapInsufficient) {
		t.Errorf("unwrap: want ErrReputationCapInsufficient, got %v", err)
	}
	if !containsKind(f.emittedKinds, "job_rejected") {
		t.Errorf("missing job_rejected telemetry: %v", f.emittedKinds)
	}
}

// TestSubmit_CreditNoPublisher_RejectsJob: a job with empty publisher and
// insufficient rep cap cannot consume credit and must be rejected.
func TestSubmit_CreditNoPublisher_RejectsJob(t *testing.T) {
	o, _, _, f, _ := newTestOrchestrator(t)
	f.repCap = 10
	job := makeJob("job-empty-pub", 50*types.USDC)
	job.Publisher = ""

	_, err := o.Submit(job)
	if err == nil {
		t.Fatalf("expected ErrReputationCapInsufficient, got nil")
	}
	if !errors.Is(err, ErrReputationCapInsufficient) {
		t.Errorf("unwrap: want ErrReputationCapInsufficient, got %v", err)
	}
	if len(f.creditConsumed) != 0 {
		t.Errorf("ConsumeCredit should not be called with empty publisher; got %d events", len(f.creditConsumed))
	}
}

// TestSubmit_CreditExceedsPolicy_RejectsJob: shortfall exceeds the
// publisher's per-node cap, ConsumeCredit returns false, job is rejected.
func TestSubmit_CreditExceedsPolicy_RejectsJob(t *testing.T) {
	o, _, _, f, _ := newTestOrchestrator(t)
	f.repCap = 10
	publisher := types.NodeID("pub-tight")
	worker := types.NodeID("worker-tight")
	// perNodeMax = 5 < shortfall = 40
	if err := f.SetPerClientCreditAs(publisher, 5, 1_000); err != nil {
		t.Fatalf("SetPerClientCredit: %v", err)
	}
	job := pubWorkerJob("job-overpolicy", publisher, worker, 50*types.USDC)

	_, err := o.Submit(job)
	if err == nil {
		t.Fatalf("expected ErrReputationCapInsufficient, got nil")
	}
	if !errors.Is(err, ErrReputationCapInsufficient) {
		t.Errorf("unwrap: want ErrReputationCapInsufficient, got %v", err)
	}
	if !containsKind(f.emittedKinds, "job_rejected") {
		t.Errorf("expected job_rejected telemetry: %v", f.emittedKinds)
	}
	debt, _ := f.OutstandingDebt(publisher, worker)
	if debt != 0 {
		t.Errorf("no debt should remain after rejection; got %d", debt)
	}
}

// TestSubmit_CreditPartialSlash_PartialRepay: a partial-slash audit
// produces a proportional repayment (debt × (1-slashFraction)). The
// severityToSlashFraction mapping is a linear identity (matching the
// on-chain Audit.finalize clamp), so severity=0.5 → slashFraction=0.5
// and repay = debt × 0.5.
func TestSubmit_CreditPartialSlash_PartialRepay(t *testing.T) {
	o, l, a, f, _ := newTestOrchestrator(t)
	f.repCap = 10
	publisher := types.NodeID("pub-partial")
	worker := types.NodeID("worker-partial")
	if err := f.SetPerClientCreditAs(publisher, 200, 1_000); err != nil {
		t.Fatalf("SetPerClientCredit: %v", err)
	}
	a.audited = true
	a.pass = false
	a.severity = 0.5 // maps to slashFraction = 0.5
	l.releaseSlashedFor = func(sf float64) types.Money { return types.Money(float64(100*types.USDC) * sf) }

	// jobValueUSDC = 100; shortfall = 90. debt = 90. repay = 90 * 0.5 = 45.
	job := pubWorkerJob("job-partial", publisher, worker, 100*types.USDC)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if out.CreditConsumed != 90 {
		t.Errorf("CreditConsumed: want 90, got %d", out.CreditConsumed)
	}
	if out.SlashFraction != 0.5 {
		t.Fatalf("SlashFraction: want 0.5, got %v", out.SlashFraction)
	}
	// repay = 90 * (1 - 0.5) = 45.
	if out.CreditRepaid != 45 {
		t.Errorf("CreditRepaid: want 45, got %d", out.CreditRepaid)
	}
	debt, _ := f.OutstandingDebt(publisher, worker)
	if debt != 45 {
		t.Errorf("residual debt: want 45 (90 - 45), got %d", debt)
	}
}

// TestSubmit_CreditFullSlash_NoRepay_DefaultedEvent: a full-slash audit
// produces no repay; the credit_defaulted telemetry fires.
func TestSubmit_CreditFullSlash_NoRepay_DefaultedEvent(t *testing.T) {
	o, l, a, f, _ := newTestOrchestrator(t)
	f.repCap = 10
	publisher := types.NodeID("pub-default")
	worker := types.NodeID("worker-default")
	if err := f.SetPerClientCreditAs(publisher, 200, 1_000); err != nil {
		t.Fatalf("SetPerClientCredit: %v", err)
	}
	a.audited = true
	a.pass = false
	a.severity = 1.0 // saturates to full slash under the linear identity
	l.releaseSlashedFor = func(sf float64) types.Money { return types.Money(float64(100*types.USDC) * sf) }

	job := pubWorkerJob("job-default", publisher, worker, 100*types.USDC)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if out.SlashFraction != 1.0 {
		t.Fatalf("SlashFraction: want 1.0, got %v", out.SlashFraction)
	}
	if out.CreditConsumed != 90 {
		t.Errorf("CreditConsumed: want 90, got %d", out.CreditConsumed)
	}
	if out.CreditRepaid != 0 {
		t.Errorf("CreditRepaid: want 0 on full slash, got %d", out.CreditRepaid)
	}
	if !containsKind(f.emittedKinds, "credit_defaulted") {
		t.Errorf("missing credit_defaulted telemetry: %v", f.emittedKinds)
	}
	if len(f.creditRepaid) != 0 {
		t.Errorf("RepayCredit should not be called on full slash; got %d events", len(f.creditRepaid))
	}
	debt, _ := f.OutstandingDebt(publisher, worker)
	if debt != 90 {
		t.Errorf("debt should remain 90 on default; got %d", debt)
	}
}

// TestSubmit_CreditSufficient_NoConsumption: when the worker's rep cap
// already exceeds the job value, no credit is consumed and no repay
// happens (the entire credit path stays cold).
func TestSubmit_CreditSufficient_NoConsumption(t *testing.T) {
	o, _, _, f, _ := newTestOrchestrator(t)
	f.repCap = 1_000 // plenty
	publisher := types.NodeID("pub-skip")
	worker := types.NodeID("worker-skip")
	if err := f.SetPerClientCreditAs(publisher, 200, 1_000); err != nil {
		t.Fatalf("SetPerClientCredit: %v", err)
	}

	job := pubWorkerJob("job-skip", publisher, worker, 50*types.USDC)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if out.CreditConsumed != 0 {
		t.Errorf("CreditConsumed: want 0, got %d", out.CreditConsumed)
	}
	if out.CreditRepaid != 0 {
		t.Errorf("CreditRepaid: want 0, got %d", out.CreditRepaid)
	}
	if len(f.creditConsumed) != 0 {
		t.Errorf("ConsumeCredit should not be called; got %d events", len(f.creditConsumed))
	}
	if containsKind(f.emittedKinds, "credit_consumed") {
		t.Errorf("credit_consumed telemetry should not fire: %v", f.emittedKinds)
	}
}

// ---------------------------------------------------------------------------
// Identity-registration tests
// ---------------------------------------------------------------------------

// regJob builds a JobIdentityRegistration fixture for `node` with the
// given donation value (in micro-USDC).
func regJob(id types.JobID, node types.NodeID, donation types.Money) types.Job {
	j := makeJob(id, donation)
	j.Category = types.JobIdentityRegistration
	j.Publisher = node // the node pays themselves with their own compute
	j.Worker = node
	return j
}

// TestRegistration_AuditPass_MintsIdentity: a clean audit passes the
// donation and credits the node. The lock is fully released (no slash);
// SettleJob is not invoked (donation isn't a payment).
func TestRegistration_AuditPass_MintsIdentity(t *testing.T) {
	o, l, a, f, _ := newTestOrchestrator(t)
	a.audited = true
	a.pass = true
	a.severity = 0
	l.releaseSlashedFor = func(float64) types.Money { return 0 }

	donation := 10 * types.USDC
	job := regJob("reg-pass", "node-new-1", donation)

	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if !out.IdentityMinted {
		t.Errorf("IdentityMinted: want true, got false")
	}
	if out.SlashFraction != 0 {
		t.Errorf("SlashFraction: want 0, got %v", out.SlashFraction)
	}
	if out.PaidToWorker != 0 {
		t.Errorf("PaidToWorker: want 0 (donation isn't a payment), got %d", out.PaidToWorker)
	}
	if len(l.settles) != 0 {
		t.Errorf("SettleJob should not be called on identity reg; got %d", len(l.settles))
	}
	// Lock should have been 1:1 with donation (no stake multiplier).
	// Identity registration uses single-leg lock: stake=donation, gross=0.
	if len(l.lockCalls) != 1 || l.lockCalls[0].stake != donation || l.lockCalls[0].gross != 0 {
		t.Errorf("LockForJob: want exactly one call with stake=%d gross=0, got %+v", donation, l.lockCalls)
	}
	if len(f.donationCredits) != 1 || f.donationCredits[0].value != donation {
		t.Errorf("AddDonationCredit: want 1 call with value=%d, got %+v", donation, f.donationCredits)
	}
	if !containsKind(f.emittedKinds, "identity_minted") {
		t.Errorf("missing identity_minted telemetry: %v", f.emittedKinds)
	}
}

// TestRegistration_AuditFail_SlashesNoMint: a failed audit slashes the
// full donation and does not mint.
func TestRegistration_AuditFail_SlashesNoMint(t *testing.T) {
	o, l, a, f, _ := newTestOrchestrator(t)
	a.audited = true
	a.pass = false
	a.severity = 1.0
	donation := 10 * types.USDC
	l.releaseSlashedFor = func(sf float64) types.Money { return types.Money(float64(donation) * sf) }

	job := regJob("reg-fail", "node-fraud-1", donation)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if out.IdentityMinted {
		t.Errorf("IdentityMinted: want false, got true")
	}
	if out.SlashFraction != 1.0 {
		t.Errorf("SlashFraction: want 1.0, got %v", out.SlashFraction)
	}
	if out.Slashed != donation {
		t.Errorf("Slashed: want %d, got %d", donation, out.Slashed)
	}
	if len(l.settles) != 0 {
		t.Errorf("SettleJob should not be called; got %d", len(l.settles))
	}
	if len(f.donationCredits) != 0 {
		t.Errorf("AddDonationCredit should not be called on fail; got %+v", f.donationCredits)
	}
	if !containsKind(f.emittedKinds, "identity_rejected") {
		t.Errorf("missing identity_rejected telemetry: %v", f.emittedKinds)
	}
	if a.reportFraudCnt != 1 {
		t.Errorf("ReportDetectedFraud: want 1, got %d", a.reportFraudCnt)
	}
}

// TestRegistration_StrictThreshold: a marginal severity (0.6) above the
// identity-registration threshold (0.5) fails even though paid-job
// auditing would treat 0.6 as a partial slash.
func TestRegistration_StrictThreshold(t *testing.T) {
	o, l, a, f, _ := newTestOrchestrator(t)
	a.audited = true
	a.pass = true // even Pass=true is overridden by the strict severity check
	a.severity = 0.6
	donation := 5 * types.USDC
	l.releaseSlashedFor = func(sf float64) types.Money { return types.Money(float64(donation) * sf) }

	job := regJob("reg-strict", "node-marginal", donation)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if out.IdentityMinted {
		t.Errorf("severity 0.6 > 0.5 threshold should reject mint; got IdentityMinted=true")
	}
	if out.SlashFraction != 1.0 {
		t.Errorf("SlashFraction: want 1.0 on threshold breach, got %v", out.SlashFraction)
	}
	if len(f.donationCredits) != 0 {
		t.Errorf("AddDonationCredit should not be called on threshold breach")
	}
}

// TestRegistration_BorderlineThreshold_Passes: severity == threshold
// (0.5) with Pass=true does mint.
func TestRegistration_BorderlineThreshold_Passes(t *testing.T) {
	o, l, a, _, _ := newTestOrchestrator(t)
	a.audited = true
	a.pass = true
	a.severity = IdentityRegistrationSeverityFailThreshold // exactly 0.5
	l.releaseSlashedFor = func(float64) types.Money { return 0 }

	job := regJob("reg-borderline", "node-borderline", 5*types.USDC)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if !out.IdentityMinted {
		t.Errorf("severity == threshold should still pass; got IdentityMinted=false")
	}
}

// Phase 8.1.2: under DeferSettlement, the identity-registration's
// terminal Ledger.ReleaseFromJob is skipped. The audit-pass donation
// credit and identity mint still happen — those are Federation state
// changes that depend only on registrationPassed, not on settlement.
// The on-chain finalize-bot will eventually consume the lock and
// drive the actual on-chain donation routing.
func TestRegistration_DeferSettlement_PassMintsIdentityWithoutRelease(t *testing.T) {
	o, l, a, f, _ := newTestOrchestrator(t)
	o.Config.DeferSettlement = true
	a.audited = true
	a.pass = true
	a.severity = 0

	donation := 10 * types.USDC
	job := regJob("reg-defer-pass", "node-defer-1", donation)

	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if !out.IdentityMinted {
		t.Errorf("IdentityMinted: want true under DeferSettlement (Federation side-effect is not gated on release), got false")
	}
	if !out.SettlementPending {
		t.Errorf("SettlementPending: want true, got false")
	}
	if out.Slashed != 0 {
		t.Errorf("Slashed: want 0 in deferred mode, got %d", out.Slashed)
	}
	if len(l.releases) != 0 {
		t.Errorf("ReleaseFromJob must NOT be called in deferred registration, got %d", len(l.releases))
	}
	if _, stillLocked := l.locks[job.ID]; !stillLocked {
		t.Errorf("expected lock to remain parked, got map: %+v", l.locks)
	}
	if len(f.donationCredits) != 1 {
		t.Errorf("AddDonationCredit must still fire on pass even under DeferSettlement, got %+v", f.donationCredits)
	}
}

// Phase 8.1.2: under DeferSettlement on a failed identity registration,
// the lock stays parked (no release) and donation credit is NOT applied.
// The audit-fraud telemetry path still fires, because that's
// off-chain accounting unrelated to ledger settlement.
func TestRegistration_DeferSettlement_FailParksLockAndReportsFraud(t *testing.T) {
	o, l, a, f, _ := newTestOrchestrator(t)
	o.Config.DeferSettlement = true
	a.audited = true
	a.pass = false
	a.severity = 1.0

	donation := 10 * types.USDC
	job := regJob("reg-defer-fail", "node-defer-fraud", donation)

	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if out.IdentityMinted {
		t.Errorf("IdentityMinted: want false on failed registration, got true")
	}
	if !out.SettlementPending {
		t.Errorf("SettlementPending: want true, got false")
	}
	if out.SlashFraction != 1.0 {
		t.Errorf("SlashFraction: want 1.0 on failed registration, got %v", out.SlashFraction)
	}
	if out.Slashed != 0 {
		t.Errorf("Slashed: want 0 in deferred mode (actual slash decided on-chain), got %d", out.Slashed)
	}
	if len(l.releases) != 0 {
		t.Errorf("ReleaseFromJob must NOT be called, got %d", len(l.releases))
	}
	if _, stillLocked := l.locks[job.ID]; !stillLocked {
		t.Errorf("expected lock to remain parked, got map: %+v", l.locks)
	}
	if len(f.donationCredits) != 0 {
		t.Errorf("AddDonationCredit must NOT be called on failed registration, got %+v", f.donationCredits)
	}
	if a.reportFraudCnt != 1 {
		t.Errorf("ReportDetectedFraud must still fire on fail under DeferSettlement, got %d", a.reportFraudCnt)
	}
}

// TestRegistration_ZeroDonation_Rejected: a registration with zero
// donation is rejected before any side effects.
func TestRegistration_ZeroDonation_Rejected(t *testing.T) {
	o, l, _, _, _ := newTestOrchestrator(t)
	job := makeJob("reg-zero", 0)
	job.Category = types.JobIdentityRegistration
	job.Worker = "node-zero"
	job.Publisher = "node-zero"

	_, err := o.Submit(job)
	// The base validation catches job.Value <= 0 first (the "offer"
	// step), so this test asserts the rejection at that gate. If the
	// caller intentionally bypasses the offer guard, the
	// register_validate gate catches it too.
	if err == nil {
		t.Fatalf("expected error for zero donation, got nil")
	}
	if len(l.lockCalls) != 0 {
		t.Errorf("LockForJob must not be called on zero-donation registration")
	}
}

// TestRegistration_LockFailure_Surfaces: a lock failure on registration
// surfaces the error and does not run audit or mint.
func TestRegistration_LockFailure_Surfaces(t *testing.T) {
	o, l, a, f, p := newTestOrchestrator(t)
	l.lockErr = errors.New("insufficient deposit")

	job := regJob("reg-lockfail", "node-poor", 5*types.USDC)
	_, err := o.Submit(job)
	if err == nil {
		t.Fatalf("expected lock failure error, got nil")
	}
	if a.forceCalled != 0 || a.submitCalled != 0 {
		t.Errorf("audit should not be called after lock failure")
	}
	if p.runCalls != 0 {
		t.Errorf("provider should not be called after lock failure; got %d runs", p.runCalls)
	}
	if len(f.donationCredits) != 0 {
		t.Errorf("no donation credit on lock failure")
	}
}
