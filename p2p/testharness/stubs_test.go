package testharness

import (
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// Compile-time assertions that the stubs implement the engine interfaces.
var (
	_ iface.LedgerEngine     = (*StubLedger)(nil)
	_ iface.AuditEngine      = (*StubAudit)(nil)
	_ iface.FederationEngine = (*StubFederation)(nil)
)

func TestStubLedger_DepositLockRelease(t *testing.T) {
	l := NewStubLedger()
	node := types.NodeID("worker-1")
	jobID := types.JobID("job-1")

	if err := l.DepositStakeAs(node, 100*types.ETH); err != nil {
		t.Fatalf("DepositStakeAs: %v", err)
	}
	st, err := l.GetStake(node)
	if err != nil {
		t.Fatalf("GetStake: %v", err)
	}
	if st.Available != 100*types.ETH {
		t.Fatalf("Available: got %d, want %d", st.Available, 100*types.ETH)
	}

	if err := l.LockForJob(node, jobID, 10*types.ETH); err != nil {
		t.Fatalf("LockForJob: %v", err)
	}
	st, _ = l.GetStake(node)
	if st.Available != 90*types.ETH {
		t.Fatalf("Available after lock: got %d, want %d", st.Available, 90*types.ETH)
	}
	if st.Locked[jobID] != 10*types.ETH {
		t.Fatalf("Locked[%s]: got %d, want %d", jobID, st.Locked[jobID], 10*types.ETH)
	}

	// Double-lock should fail.
	if err := l.LockForJob(node, jobID, 5*types.ETH); err == nil {
		t.Fatalf("double lock should error")
	}

	// Clean release: nothing slashed, all returned.
	slashed, returned, err := l.ReleaseFromJob(jobID, 0)
	if err != nil {
		t.Fatalf("ReleaseFromJob clean: %v", err)
	}
	if slashed != 0 || returned != 10*types.ETH {
		t.Fatalf("clean release: got slashed=%d returned=%d, want 0/%d", slashed, returned, 10*types.ETH)
	}
	if reserve, _ := l.InsuranceReserve(); reserve != 0 {
		t.Fatalf("reserve after clean release: got %d, want 0", reserve)
	}
}

func TestStubLedger_FullSlash(t *testing.T) {
	l := NewStubLedger()
	node := types.NodeID("bad-worker")
	jobID := types.JobID("bad-job")

	if err := l.DepositStakeAs(node, 100*types.ETH); err != nil {
		t.Fatalf("DepositStakeAs: %v", err)
	}
	if err := l.LockForJob(node, jobID, 50*types.ETH); err != nil {
		t.Fatalf("LockForJob: %v", err)
	}
	slashed, returned, err := l.ReleaseFromJob(jobID, 1.0)
	if err != nil {
		t.Fatalf("ReleaseFromJob full slash: %v", err)
	}
	if slashed != 50*types.ETH || returned != 0 {
		t.Fatalf("full slash: got slashed=%d returned=%d, want %d/0", slashed, returned, 50*types.ETH)
	}
	if reserve, _ := l.InsuranceReserve(); reserve != 50*types.ETH {
		t.Fatalf("reserve after full slash: got %d, want %d", reserve, 50*types.ETH)
	}
}

func TestStubLedger_SettleJob(t *testing.T) {
	l := NewStubLedger()
	worker := types.NodeID("worker")
	jobID := types.JobID("job-pay")
	value := types.Gwei(1000 * types.ETH)

	paid, err := l.SettleJob(jobID, worker, value, 0.01, 0.0)
	if err != nil {
		t.Fatalf("SettleJob: %v", err)
	}
	expectedTax := types.Gwei(10 * types.ETH)
	expectedPaid := value - expectedTax
	if paid != expectedPaid {
		t.Fatalf("paid: got %d, want %d", paid, expectedPaid)
	}
	if reserve, _ := l.InsuranceReserve(); reserve != expectedTax {
		t.Fatalf("reserve: got %d, want %d", reserve, expectedTax)
	}
}

func TestStubLedger_UpdateNetworkTaxRate_Bounds(t *testing.T) {
	l := NewStubLedger()
	if err := l.UpdateNetworkTaxRate(0.004); err == nil {
		t.Fatalf("0.004 should be out of bounds")
	}
	if err := l.UpdateNetworkTaxRate(0.06); err == nil {
		t.Fatalf("0.06 should be out of bounds")
	}
	if err := l.UpdateNetworkTaxRate(0.02); err != nil {
		t.Fatalf("0.02 should be valid: %v", err)
	}
	rate, err := l.NetworkTaxRate()
	if err != nil {
		t.Fatalf("NetworkTaxRate: %v", err)
	}
	if rate != 0.02 {
		t.Fatalf("NetworkTaxRate: got %f, want 0.02", rate)
	}
}

func TestStubLedger_PayoutFromReserve(t *testing.T) {
	l := NewStubLedger()
	worker := types.NodeID("victim")
	// Seed the reserve via a settled job.
	if _, err := l.SettleJob("seed", "irrelevant", 1000*types.ETH, 0.01, 0); err != nil {
		t.Fatalf("seed settle: %v", err)
	}
	startReserve, err := l.InsuranceReserve()
	if err != nil {
		t.Fatalf("InsuranceReserve: %v", err)
	}
	if startReserve == 0 {
		t.Fatalf("expected non-zero seed reserve")
	}
	if err := l.PayoutFromReserve(worker, 5*types.ETH, "restitution"); err != nil {
		t.Fatalf("PayoutFromReserve: %v", err)
	}
	if reserve, _ := l.InsuranceReserve(); reserve != startReserve-5*types.ETH {
		t.Fatalf("reserve after payout: got %d, want %d", reserve, startReserve-5*types.ETH)
	}
	st, _ := l.GetStake(worker)
	if st.Available != 5*types.ETH {
		t.Fatalf("victim available: got %d, want %d", st.Available, 5*types.ETH)
	}
}

func TestStubAudit_DefaultPass(t *testing.T) {
	a := NewStubAudit(true)
	job := types.Job{ID: "j1", Worker: "w1", Category: types.JobEmbedding, Value: types.ETH}
	receipt := types.JobReceipt{JobID: "j1", Worker: "w1"}

	audited, oc, err := a.SubmitJobForAudit(job, receipt)
	if err != nil {
		t.Fatalf("SubmitJobForAudit: %v", err)
	}
	if !audited || oc == nil {
		t.Fatalf("expected audited+outcome, got audited=%v oc=%v", audited, oc)
	}
	if !oc.Pass {
		t.Fatalf("expected pass=true")
	}
	if oc.Severity != 0 {
		t.Fatalf("expected severity 0, got %f", oc.Severity)
	}
}

func TestStubAudit_NoDefaultAudit(t *testing.T) {
	a := NewStubAudit(false)
	job := types.Job{ID: "j2", Worker: "w1"}
	audited, oc, err := a.SubmitJobForAudit(job, types.JobReceipt{})
	if err != nil {
		t.Fatalf("SubmitJobForAudit: %v", err)
	}
	if audited || oc != nil {
		t.Fatalf("expected no audit, got audited=%v oc=%v", audited, oc)
	}
}

func TestStubAudit_OverrideAndForce(t *testing.T) {
	a := NewStubAudit(true)
	job := types.Job{ID: "j3", Worker: "w-bad"}
	a.Overrides[job.ID] = badOutcomeFor(job, 0.9)

	audited, oc, err := a.SubmitJobForAudit(job, types.JobReceipt{})
	if err != nil {
		t.Fatalf("SubmitJobForAudit: %v", err)
	}
	if !audited || oc == nil || oc.Pass {
		t.Fatalf("expected audited fail, got audited=%v oc=%v", audited, oc)
	}
	if oc.Severity != 0.9 {
		t.Fatalf("expected severity 0.9, got %f", oc.Severity)
	}

	forced, err := a.ForceAudit(job, types.JobReceipt{})
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if forced.Pass {
		t.Fatalf("ForceAudit on overridden job: expected fail")
	}
}

func TestStubAudit_ReportFraudCounter(t *testing.T) {
	a := NewStubAudit(true)
	if a.FraudCount() != 0 {
		t.Fatalf("initial fraud count: got %d, want 0", a.FraudCount())
	}
	a.ReportDetectedFraud(types.AuditOutcome{JobID: "j"})
	a.ReportDetectedFraud(types.AuditOutcome{JobID: "k"})
	if a.FraudCount() != 2 {
		t.Fatalf("fraud count: got %d, want 2", a.FraudCount())
	}
	if len(a.History()) != 2 {
		t.Fatalf("history length: got %d, want 2", len(a.History()))
	}
}

func TestStubFederation_PoolJoinLeave(t *testing.T) {
	f := NewStubFederation()
	operator := types.NodeID("op")
	worker := types.NodeID("worker")
	poolID, err := f.RegisterPool(operator, iface.PoolParams{Operator: operator, Tax: 0.005})
	if err != nil {
		t.Fatalf("RegisterPool: %v", err)
	}
	if err := f.JoinPoolAs(worker, poolID, nil); err != nil {
		t.Fatalf("JoinPoolAs: %v", err)
	}
	gotPool, ok := f.PoolOf(worker)
	if !ok || gotPool != poolID {
		t.Fatalf("PoolOf: got %s/%v, want %s/true", gotPool, ok, poolID)
	}
	if f.PoolTaxRate(poolID) != 0.005 {
		t.Fatalf("PoolTaxRate: got %f, want 0.005", f.PoolTaxRate(poolID))
	}
	if err := f.LeavePoolAs(worker); err != nil {
		t.Fatalf("LeavePoolAs: %v", err)
	}
	if _, ok := f.PoolOf(worker); ok {
		t.Fatalf("worker should be solo after LeavePool")
	}
}

func TestStubFederation_RecordSettlement(t *testing.T) {
	f := NewStubFederation()
	poolID, _ := f.RegisterPool("op", iface.PoolParams{Operator: "op", Tax: 0.01})
	if err := f.RecordSettlement(poolID, 100*types.ETH); err != nil {
		t.Fatalf("RecordSettlement: %v", err)
	}
	p, _ := f.GetPool(poolID)
	if p.Volume != 100*types.ETH {
		t.Fatalf("Volume: got %d, want %d", p.Volume, 100*types.ETH)
	}
}

func TestStubFederation_ReputationAndCap(t *testing.T) {
	f := NewStubFederation()
	solo := types.NodeID("solo")
	// Solo node: cap is soloReputationCap.
	if got := f.EffectiveReputationCap(solo); got != soloReputationCap {
		t.Fatalf("solo cap: got %d, want %d", got, soloReputationCap)
	}

	// Apply an audit pass via the stub-only helper.
	f.ApplyAuditToWorker(solo, types.AuditOutcome{Pass: true})
	rep, _ := f.GetReputation(solo)
	if rep.EarnedScore != 1 {
		t.Fatalf("EarnedScore after pass: got %d, want 1", rep.EarnedScore)
	}

	// Pooled: solo cap + endorsement + earned.
	pooled := types.NodeID("pooled")
	poolID, _ := f.RegisterPool("op", iface.PoolParams{Operator: "op"})
	if err := f.JoinPoolAs(pooled, poolID, nil); err != nil {
		t.Fatalf("JoinPoolAs: %v", err)
	}
	if err := f.SetPoolEndorsement(poolID, pooled, 250); err != nil {
		t.Fatalf("SetPoolEndorsement: %v", err)
	}
	if got := f.EffectiveReputationCap(pooled); got != soloReputationCap+250 {
		t.Fatalf("pooled cap: got %d, want %d", got, soloReputationCap+250)
	}
}

func TestStubFederation_EventsDrain(t *testing.T) {
	f := NewStubFederation()
	if err := f.EmitEvent(types.TelemetryEvent{Kind: "test"}); err != nil {
		t.Fatalf("EmitEvent: %v", err)
	}
	if err := f.EmitEvent(types.TelemetryEvent{Kind: "test2"}); err != nil {
		t.Fatalf("EmitEvent: %v", err)
	}
	events := f.DrainEvents()
	if len(events) != 2 {
		t.Fatalf("DrainEvents: got %d, want 2", len(events))
	}
	// Second drain must be empty.
	if again := f.DrainEvents(); len(again) != 0 {
		t.Fatalf("second drain: got %d, want 0", len(again))
	}
}
