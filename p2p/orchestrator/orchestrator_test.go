package orchestrator

import (
	"crypto/ecdsa"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/stealth"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// cryptoGenerateKey + stealthPackMetaAddress are test-only aliases for
// the upstream stealth-stack functions, kept here so the new
// stealth-mode tests stay readable without ten import lines.
func cryptoGenerateKey() (*ecdsa.PrivateKey, error) { return crypto.GenerateKey() }
func stealthPackMetaAddress(s, v *ecdsa.PublicKey) (stealth.MetaAddress, error) {
	return stealth.PackMetaAddress(s, v)
}

// ---------- Inline stubs (no testharness dependency) ----------

// settleCall records arguments passed to LedgerEngine.SettleJob so tests can
// assert exact rates without inspecting the orchestrator internals.
type settleCall struct {
	jobID       types.JobID
	poolTaxRate float64
}

// releaseCall records arguments passed to LedgerEngine.ReleaseFromJob.
type releaseCall struct {
	jobID         types.JobID
	slashFraction float64
}

// lockCall records arguments passed to LedgerEngine.LockForJob.
type lockCall struct {
	worker    types.NodeID
	publisher types.NodeID
	jobID     types.JobID
	stake     types.Gwei
	gross     types.Gwei
}

// fakeLedger is a minimal in-memory iface.LedgerEngine. Behavior is
// controlled by the public fields; method calls are recorded so tests can
// assert on call shape.
type fakeLedger struct {
	mu sync.Mutex

	netTax float64

	// Optional injected errors.
	lockErr    error
	releaseErr error
	settleErr  error

	// What ReleaseFromJob returns for `slashed` (so we can assert
	// Outcome.Slashed without computing inside the stub).
	releaseSlashedFor func(slashFraction float64) types.Gwei

	// What SettleJob returns for `paid`.
	settlePaid types.Gwei

	// locks tracks the escrowed stake (worker's leg) per job. The
	// publisher's gross leg is tracked separately on the lockCall.
	locks          map[types.JobID]types.Gwei
	stealthCommits map[types.JobID]fakeStealthCommit
	reserve        types.Gwei
	settles        []settleCall
	releases       []releaseCall
	lockCalls      []lockCall
}

func newFakeLedger() *fakeLedger {
	return &fakeLedger{
		netTax: 0.01, // 1% network tax
		locks:  map[types.JobID]types.Gwei{},
		releaseSlashedFor: func(sf float64) types.Gwei {
			// Default: pretend the lock was 10x value=10 USDC → 100 USDC,
			// and slash that fraction.
			return types.Gwei(float64(100*types.ETH) * sf)
		},
		settlePaid: 99 * types.Gwei1 * 10_000, // arbitrary positive default
	}
}

func (f *fakeLedger) DepositStake(types.Gwei) error  { return nil }
func (f *fakeLedger) WithdrawStake(types.Gwei) error { return nil }
func (f *fakeLedger) GetStake(types.NodeID) (types.Stake, error) {
	return types.Stake{}, nil
}

func (f *fakeLedger) LockForJob(worker, publisher types.NodeID, jobID types.JobID, stake, gross types.Gwei) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lockCalls = append(f.lockCalls, lockCall{
		worker:    worker,
		publisher: publisher,
		jobID:     jobID,
		stake:     stake,
		gross:     gross,
	})
	if f.lockErr != nil {
		return f.lockErr
	}
	f.locks[jobID] = stake
	return nil
}

func (f *fakeLedger) ReleaseFromJob(jobID types.JobID, slashFraction float64) (slashed, returned types.Gwei, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.releases = append(f.releases, releaseCall{jobID: jobID, slashFraction: slashFraction})
	if f.releaseErr != nil {
		return 0, 0, f.releaseErr
	}
	lock := f.locks[jobID]
	slashed = f.releaseSlashedFor(slashFraction)
	returned = lock - slashed
	if returned < 0 {
		returned = 0
	}
	delete(f.locks, jobID)
	f.reserve += slashed
	return slashed, returned, nil
}

func (f *fakeLedger) SettleJob(jobID types.JobID, poolTaxRate float64) (paid types.Gwei, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.settles = append(f.settles, settleCall{
		jobID:       jobID,
		poolTaxRate: poolTaxRate,
	})
	if f.settleErr != nil {
		return 0, f.settleErr
	}
	return f.settlePaid, nil
}

func (f *fakeLedger) NetworkTaxRate() (float64, error)                         { return f.netTax, nil }
func (f *fakeLedger) UpdateNetworkTaxRate(newRate float64) error               { f.netTax = newRate; return nil }
func (f *fakeLedger) InsuranceReserve() (types.Gwei, error)                    { return f.reserve, nil }
func (f *fakeLedger) PayoutFromReserve(types.NodeID, types.Gwei, string) error { return nil }

// CommitStealth records the call so tests can assert the orchestrator
// fired the right stealth-commitment after lockForJob.
func (f *fakeLedger) CommitStealth(jobID types.JobID, stealthAddress []byte, schemeID uint8, ephemeralPubKey, metadata []byte) error {
	if f.stealthCommits == nil {
		f.stealthCommits = make(map[types.JobID]fakeStealthCommit)
	}
	f.stealthCommits[jobID] = fakeStealthCommit{
		stealthAddress:  append([]byte(nil), stealthAddress...),
		schemeID:        schemeID,
		ephemeralPubKey: append([]byte(nil), ephemeralPubKey...),
		metadata:        append([]byte(nil), metadata...),
	}
	return nil
}

type fakeStealthCommit struct {
	stealthAddress  []byte
	schemeID        uint8
	ephemeralPubKey []byte
	metadata        []byte
}

var _ iface.LedgerEngine = (*fakeLedger)(nil)

// ---------- Audit stub ----------

type fakeAudit struct {
	mu sync.Mutex

	// Configuration:
	severity       float64 // severity returned by the audit
	pass           bool    // pass returned by the audit
	audited        bool    // whether SubmitJobForAudit reports audited=true
	submitErr      error
	forceErr       error
	forceCalled    int
	submitCalled   int
	reportFraudCnt int
}

func (a *fakeAudit) makeOutcome(job types.Job) *types.AuditOutcome {
	return &types.AuditOutcome{
		ID:          types.AuditID("audit-" + string(job.ID)),
		JobID:       job.ID,
		Worker:      job.Worker,
		Similarity:  1.0 - a.severity,
		Pass:        a.pass,
		Severity:    a.severity,
		PerformedAt: time.Now(),
	}
}

func (a *fakeAudit) SubmitJobForAudit(job types.Job, receipt types.JobReceipt) (bool, *types.AuditOutcome, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.submitCalled++
	if a.submitErr != nil {
		return false, nil, a.submitErr
	}
	if !a.audited {
		return false, nil, nil
	}
	return true, a.makeOutcome(job), nil
}

func (a *fakeAudit) ForceAudit(job types.Job, receipt types.JobReceipt) (types.AuditOutcome, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.forceCalled++
	if a.forceErr != nil {
		return types.AuditOutcome{}, a.forceErr
	}
	return *a.makeOutcome(job), nil
}

func (a *fakeAudit) CurrentAuditRate(types.JobCategory, types.NodeID) float64 { return 0 }

func (a *fakeAudit) ReportDetectedFraud(types.AuditOutcome) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.reportFraudCnt++
}

func (a *fakeAudit) RegisterVerifier(types.NodeID, int64, types.PoolID) error { return nil }
func (a *fakeAudit) SetReferenceComputer(iface.ReferenceComputer)             {}
func (a *fakeAudit) SetOnchainPoster(iface.OnchainPoster)                     {}

var _ iface.AuditEngine = (*fakeAudit)(nil)

// ---------- Federation stub ----------

type fakeFederation struct {
	mu sync.Mutex

	repCap          int64
	poolForNode     map[types.NodeID]types.PoolID
	poolTax         map[types.PoolID]float64
	emittedKinds    []string
	emitted         []types.TelemetryEvent
	recordedSettles []struct {
		pool  types.PoolID
		value types.Gwei
	}
	onAuditCalled int

	// Credit-line accounting installed via SetPerClientCreditAs.
	creditPolicies map[types.NodeID]struct {
		PerNodeMax, TotalExposure types.Gwei
	}
	exposure map[types.NodeID]types.Gwei
	debts    map[types.NodeID]map[types.NodeID]types.Gwei

	// Call-event traces for assertions.
	creditConsumed []struct {
		Creditor, Debtor types.NodeID
		Amount           types.Gwei
		Accepted         bool
	}
	creditRepaid []struct {
		Creditor, Debtor types.NodeID
		Amount           types.Gwei
	}
	donationCredits []struct {
		node  types.NodeID
		value types.Gwei
	}
}

func newFakeFederation(repCap int64) *fakeFederation {
	return &fakeFederation{
		repCap:      repCap,
		poolForNode: map[types.NodeID]types.PoolID{},
		poolTax:     map[types.PoolID]float64{},
	}
}

func (f *fakeFederation) RegisterPool(types.NodeID, iface.PoolParams) (types.PoolID, error) {
	return "", nil
}
func (f *fakeFederation) JoinPool(types.PoolID, []byte) error      { return nil }
func (f *fakeFederation) LeavePool() error                         { return nil }
func (f *fakeFederation) GetPool(types.PoolID) (types.Pool, error) { return types.Pool{}, nil }
func (f *fakeFederation) PoolOf(node types.NodeID) (types.PoolID, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.poolForNode[node]
	return p, ok
}
func (f *fakeFederation) PoolTaxRate(pool types.PoolID) float64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.poolTax[pool]
}

func (f *fakeFederation) GetReputation(types.NodeID) (types.Reputation, error) {
	return types.Reputation{}, nil
}
func (f *fakeFederation) AddDonationCredit(node types.NodeID, value types.Gwei) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.donationCredits = append(f.donationCredits, struct {
		node  types.NodeID
		value types.Gwei
	}{node, value})
	return nil
}
func (f *fakeFederation) OnAuditOutcome(types.AuditOutcome) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.onAuditCalled++
	return nil
}

func (f *fakeFederation) EffectiveReputationCap(types.NodeID) int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.repCap
}

func (f *fakeFederation) SetPoolEndorsement(types.PoolID, types.NodeID, int64) error { return nil }
func (f *fakeFederation) RevokePoolEndorsement(types.NodeID) error                   { return nil }

func (f *fakeFederation) RecordSettlement(pool types.PoolID, value types.Gwei) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.recordedSettles = append(f.recordedSettles, struct {
		pool  types.PoolID
		value types.Gwei
	}{pool, value})
	return nil
}

func (f *fakeFederation) EmitEvent(event types.TelemetryEvent) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.emittedKinds = append(f.emittedKinds, event.Kind)
	f.emitted = append(f.emitted, event)
	return nil
}

func (f *fakeFederation) DrainEvents() []types.TelemetryEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.emitted
	f.emitted = nil
	return out
}

// creditPolicies records per-client credit policies set via SetPerClientCreditAs;
// the iface-bound SetPerClientCredit is unused in the fake (the orchestrator
// path that consults credit goes through ConsumeCredit directly).
func (f *fakeFederation) SetPerClientCredit(types.Gwei, types.Gwei) error {
	return nil
}

// SetPerClientCreditAs is the test-only helper that records a publisher's
// credit policy so ConsumeCredit can evaluate it.
func (f *fakeFederation) SetPerClientCreditAs(client types.NodeID, perNodeMax, totalExposure types.Gwei) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.creditPolicies == nil {
		f.creditPolicies = map[types.NodeID]struct {
			PerNodeMax, TotalExposure types.Gwei
		}{}
	}
	f.creditPolicies[client] = struct {
		PerNodeMax, TotalExposure types.Gwei
	}{perNodeMax, totalExposure}
	return nil
}

func (f *fakeFederation) ConsumeCredit(creditor, debtor types.NodeID, amount types.Gwei) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.exposure == nil {
		f.exposure = map[types.NodeID]types.Gwei{}
		f.debts = map[types.NodeID]map[types.NodeID]types.Gwei{}
	}
	policy, ok := f.creditPolicies[creditor]
	accepted := ok
	if accepted && f.exposure[creditor]+amount > policy.TotalExposure {
		accepted = false
	}
	if accepted {
		dm := f.debts[creditor]
		if dm == nil {
			dm = map[types.NodeID]types.Gwei{}
			f.debts[creditor] = dm
		}
		if dm[debtor]+amount > policy.PerNodeMax {
			accepted = false
		} else {
			dm[debtor] += amount
			f.exposure[creditor] += amount
		}
	}
	f.creditConsumed = append(f.creditConsumed, struct {
		Creditor, Debtor types.NodeID
		Amount           types.Gwei
		Accepted         bool
	}{creditor, debtor, amount, accepted})
	return accepted, nil
}

func (f *fakeFederation) RepayCredit(creditor, debtor types.NodeID, amount types.Gwei) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	dm := f.debts[creditor]
	if dm != nil {
		if dm[debtor] < amount {
			amount = dm[debtor]
		}
		dm[debtor] -= amount
		f.exposure[creditor] -= amount
	}
	f.creditRepaid = append(f.creditRepaid, struct {
		Creditor, Debtor types.NodeID
		Amount           types.Gwei
	}{creditor, debtor, amount})
	return nil
}

func (f *fakeFederation) OutstandingDebt(creditor, debtor types.NodeID) (types.Gwei, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if dm, ok := f.debts[creditor]; ok {
		return dm[debtor], nil
	}
	return 0, nil
}

var _ iface.FederationEngine = (*fakeFederation)(nil)

// ---------- Provider stub ----------

type fakeProvider struct {
	runErr   error
	output   []byte
	runCalls int
}

func (p *fakeProvider) Quote(job types.Job) (types.Gwei, bool) {
	return job.Value, true
}

func (p *fakeProvider) Run(job types.Job) (types.JobReceipt, error) {
	p.runCalls++
	if p.runErr != nil {
		return types.JobReceipt{}, p.runErr
	}
	return types.JobReceipt{
		JobID:  job.ID,
		Worker: job.Worker,
		Output: p.output,
		DoneAt: time.Now(),
	}, nil
}

var _ iface.ComputeProvider = (*fakeProvider)(nil)

// ---------- Helpers ----------

func newTestOrchestrator(t *testing.T) (*Orchestrator, *fakeLedger, *fakeAudit, *fakeFederation, *fakeProvider) {
	t.Helper()
	l := newFakeLedger()
	a := &fakeAudit{audited: true, pass: true, severity: 0}
	f := newFakeFederation(1_000_000) // generous rep cap
	p := &fakeProvider{output: []byte("vector-bytes")}
	o := &Orchestrator{
		Ledger:     l,
		Audit:      a,
		Federation: f,
		Provider:   p,
		Config:     DefaultConfig(),
	}
	return o, l, a, f, p
}

func makeJob(id types.JobID, value types.Gwei) types.Job {
	return types.Job{
		ID:        id,
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP16,
		Payload:   []byte("input"),
		Value:     value,
		OfferedAt: time.Now(),
		Publisher: "publisher-1",
		Worker:    "worker-1",
	}
}

func containsKind(kinds []string, want string) bool {
	for _, k := range kinds {
		if k == want {
			return true
		}
	}
	return false
}

// ---------- Tests ----------

// 1. Happy path.
func TestSubmit_HappyPath(t *testing.T) {
	o, l, a, f, p := newTestOrchestrator(t)
	a.audited = true
	a.pass = true
	a.severity = 0

	job := makeJob("job-happy", 10*types.ETH)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	if out.Audit == nil || !out.Audit.Pass {
		t.Errorf("expected audit pass; got Audit=%+v", out.Audit)
	}
	if out.SlashFraction != 0 {
		t.Errorf("expected SlashFraction=0, got %v", out.SlashFraction)
	}
	if out.PaidToWorker <= 0 {
		t.Errorf("expected PaidToWorker>0, got %v", out.PaidToWorker)
	}
	if out.Slashed != 0 {
		t.Errorf("expected Slashed=0, got %v", out.Slashed)
	}
	if p.runCalls != 1 {
		t.Errorf("expected provider.Run called once, got %d", p.runCalls)
	}
	if len(l.settles) != 1 {
		t.Fatalf("expected exactly 1 SettleJob call, got %d", len(l.settles))
	}
	sc := l.settles[0]
	if sc.jobID != job.ID {
		t.Errorf("SettleJob jobID: want %q got %q", job.ID, sc.jobID)
	}
	if sc.poolTaxRate != 0.0 {
		t.Errorf("SettleJob poolTaxRate: want 0 (solo worker) got %v", sc.poolTaxRate)
	}
	// LockForJob escrows both legs: worker's stake = value * mult, publisher's gross = value.
	if len(l.lockCalls) != 1 {
		t.Fatalf("expected 1 LockForJob call, got %d", len(l.lockCalls))
	}
	lc := l.lockCalls[0]
	if lc.worker != job.Worker {
		t.Errorf("LockForJob worker: want %q got %q", job.Worker, lc.worker)
	}
	if lc.publisher != job.Publisher {
		t.Errorf("LockForJob publisher: want %q got %q", job.Publisher, lc.publisher)
	}
	if want := types.Gwei(10 * 10 * types.ETH); lc.stake != want {
		t.Errorf("LockForJob stake: want %d got %d", want, lc.stake)
	}
	if lc.gross != job.Value {
		t.Errorf("LockForJob gross: want %d got %d", job.Value, lc.gross)
	}
	if f.onAuditCalled != 1 {
		t.Errorf("expected OnAuditOutcome called once, got %d", f.onAuditCalled)
	}
	if !containsKind(f.emittedKinds, "audit_pass") {
		t.Errorf("expected audit_pass telemetry; emitted=%v", f.emittedKinds)
	}
	if !containsKind(f.emittedKinds, "job_settled") {
		t.Errorf("expected job_settled telemetry; emitted=%v", f.emittedKinds)
	}
}

// 2. Audit fails with full slash (severity=1.0).
func TestSubmit_AuditFailFullSlash(t *testing.T) {
	o, l, a, f, _ := newTestOrchestrator(t)
	a.audited = true
	a.pass = false
	a.severity = 1.0

	job := makeJob("job-full-slash", 10*types.ETH)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	if out.SlashFraction != 1.0 {
		t.Errorf("expected SlashFraction=1.0, got %v", out.SlashFraction)
	}
	if out.PaidToWorker != 0 {
		t.Errorf("expected PaidToWorker=0, got %v", out.PaidToWorker)
	}
	if out.Slashed <= 0 {
		t.Errorf("expected Slashed>0, got %v", out.Slashed)
	}
	if len(l.settles) != 0 {
		t.Errorf("expected SettleJob NOT called on full slash, got %d calls", len(l.settles))
	}
	// ReleaseFromJob must have been called with slashFraction=1
	if len(l.releases) != 1 {
		t.Fatalf("expected 1 ReleaseFromJob, got %d", len(l.releases))
	}
	if l.releases[0].slashFraction != 1.0 {
		t.Errorf("ReleaseFromJob slashFraction: want 1.0 got %v", l.releases[0].slashFraction)
	}
	if !containsKind(f.emittedKinds, "audit_fail") {
		t.Errorf("expected audit_fail telemetry; emitted=%v", f.emittedKinds)
	}
	if !containsKind(f.emittedKinds, "job_slashed") {
		t.Errorf("expected job_slashed telemetry; emitted=%v", f.emittedKinds)
	}
	if a.reportFraudCnt != 1 {
		t.Errorf("expected ReportDetectedFraud called once, got %d", a.reportFraudCnt)
	}
}

// 3. Audit fails with partial slash (severity=0.5 -> slashFraction=0.5,
// matching the on-chain linear identity).
func TestSubmit_AuditFailPartialSlash(t *testing.T) {
	o, _, a, _, _ := newTestOrchestrator(t)
	a.audited = true
	a.pass = false
	a.severity = 0.5

	job := makeJob("job-partial", 10*types.ETH)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if out.SlashFraction != 0.5 {
		t.Errorf("expected SlashFraction=0.5 (linear identity to severity), got %v", out.SlashFraction)
	}
}

// 4. High-value job (>= threshold) forces audit.
func TestSubmit_HighValueForcesAudit(t *testing.T) {
	o, _, a, _, _ := newTestOrchestrator(t)
	a.audited = false // would normally skip; ForceAudit bypasses
	a.pass = true
	a.severity = 0

	job := makeJob("job-high-val", 200*types.ETH) // > 100 USDC threshold
	_, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if a.forceCalled != 1 {
		t.Errorf("expected ForceAudit called once, got %d", a.forceCalled)
	}
	if a.submitCalled != 0 {
		t.Errorf("expected SubmitJobForAudit NOT called, got %d", a.submitCalled)
	}
}

// 5. Reputation cap rejection.
func TestSubmit_ReputationCapInsufficient(t *testing.T) {
	o, l, _, _, p := newTestOrchestrator(t)
	// Federation reports rep cap of 5 score-units. Job worth 50 USDC needs cap >= 50.
	o.Federation.(*fakeFederation).repCap = 5

	job := makeJob("job-low-rep", 50*types.ETH)
	_, err := o.Submit(job)
	if err == nil {
		t.Fatalf("expected reputation cap error, got nil")
	}
	if !errors.Is(err, ErrReputationCapInsufficient) {
		t.Errorf("expected error to wrap ErrReputationCapInsufficient, got: %v", err)
	}
	if len(l.lockCalls) != 0 {
		t.Errorf("expected LockForJob NOT called on rep rejection, got %d", len(l.lockCalls))
	}
	if p.runCalls != 0 {
		t.Errorf("expected provider.Run NOT called, got %d", p.runCalls)
	}
}

// 6. LockForJob error propagates.
func TestSubmit_LockForJobErrorPropagates(t *testing.T) {
	o, l, _, _, p := newTestOrchestrator(t)
	lockErr := errors.New("insufficient stake")
	l.lockErr = lockErr

	job := makeJob("job-no-stake", 10*types.ETH)
	_, err := o.Submit(job)
	if err == nil {
		t.Fatalf("expected lock error, got nil")
	}
	if !errors.Is(err, lockErr) {
		t.Errorf("expected wrapped lock error, got: %v", err)
	}
	if p.runCalls != 0 {
		t.Errorf("expected provider.Run NOT called when lock fails, got %d", p.runCalls)
	}
	if len(l.settles) != 0 {
		t.Errorf("expected no settlement on lock failure, got %d", len(l.settles))
	}
}

// 7. Provider.Run error releases lock with slashFraction=0; no settle.
func TestSubmit_ProviderRunErrorReleasesLock(t *testing.T) {
	o, l, _, _, p := newTestOrchestrator(t)
	runErr := errors.New("worker disconnected")
	p.runErr = runErr

	job := makeJob("job-disconnect", 10*types.ETH)
	_, err := o.Submit(job)
	if err == nil {
		t.Fatalf("expected run error, got nil")
	}
	if !errors.Is(err, runErr) {
		t.Errorf("expected wrapped run error, got: %v", err)
	}
	if len(l.releases) != 1 {
		t.Fatalf("expected ReleaseFromJob to be called once after provider failure, got %d", len(l.releases))
	}
	if l.releases[0].slashFraction != 0 {
		t.Errorf("expected release with slashFraction=0, got %v", l.releases[0].slashFraction)
	}
	if len(l.settles) != 0 {
		t.Errorf("expected no settlement on provider error, got %d", len(l.settles))
	}
}

// Phase 8.1.1: with DeferSettlement=true, error-path lock releases are
// gated off. The lock stays parked on the ledger; under eth.LedgerEngine
// this is the only way to avoid an AccessControl revert (AUDIT_ROLE is
// held by the Audit proxy, not the orchestrator signer). The lock will
// require either the finalize-bot to consume it (if an audit outcome
// eventually gets posted) or a v1.2 admin force-release.
func TestSubmit_DeferSettlement_ProviderError_LockParked(t *testing.T) {
	o, l, _, _, p := newTestOrchestrator(t)
	o.Config.DeferSettlement = true
	p.runErr = errors.New("worker disconnected")

	job := makeJob("job-defer-provider-err", 10*types.ETH)
	_, err := o.Submit(job)
	if err == nil {
		t.Fatalf("expected provider error to propagate")
	}
	if len(l.releases) != 0 {
		t.Errorf("expected NO ReleaseFromJob call in DeferSettlement mode after provider error, got %d", len(l.releases))
	}
	if _, stillLocked := l.locks[job.ID]; !stillLocked {
		t.Errorf("expected lock to remain parked under DeferSettlement; lock map: %+v", l.locks)
	}
	if len(l.settles) != 0 {
		t.Errorf("expected no settlement, got %d", len(l.settles))
	}
}

// Phase 8.1.1: the audit-machinery error path is gated identically.
func TestSubmit_DeferSettlement_AuditError_LockParked(t *testing.T) {
	o, l, a, _, _ := newTestOrchestrator(t)
	o.Config.DeferSettlement = true
	o.Config.HighValueAuditThreshold = 0 // force ForceAudit path
	a.forceErr = errors.New("audit pipeline wedged")

	job := makeJob("job-defer-audit-err", 200*types.ETH)
	_, err := o.Submit(job)
	if err == nil {
		t.Fatalf("expected audit error to propagate")
	}
	if len(l.releases) != 0 {
		t.Errorf("expected NO ReleaseFromJob call in DeferSettlement mode after audit error, got %d", len(l.releases))
	}
	if _, stillLocked := l.locks[job.ID]; !stillLocked {
		t.Errorf("expected lock to remain parked under DeferSettlement; lock map: %+v", l.locks)
	}
}

// ---------- DeferSettlement tests (Phase 8.1) ----------
//
// DeferSettlement=true makes Submit() stop after step 7 (audit posted)
// without consuming the ledger lock. In v1.1 the on-chain finalize-bot
// is what calls Audit.finalize(jobID) after the dispute window, which in
// turn drives the contract's settleJob/releaseFromJob path. The
// orchestrator must NOT race that flow by calling SettleJob /
// ReleaseFromJob inline.
//
// Introspection note for downstream eth-based tests: the fakeLedger
// here exposes Submit/Release/Lock call shape via the public fields
// f.settles []settleCall, f.releases []releaseCall, f.lockCalls
// []lockCall, and the current lock map via f.locks. The same "did the
// terminal lock consumer fire" assertion in the eth.LedgerEngine tests
// can read the contract's job-lock storage slot or watch for the
// LockReleased / JobSettled events.

// TestOrchestrator_DeferSettlement_PassPath: clean-audit job submitted
// with DeferSettlement=true. SettleJob must NOT be called; the lock
// record in the fake ledger must persist (the on-chain finalize would
// consume it later). Audit-pass telemetry still fires, but the final
// job_settled / job_slashed events do not (because the orchestrator
// has no idea what the eventual payout will be).
func TestOrchestrator_DeferSettlement_PassPath(t *testing.T) {
	o, l, a, f, _ := newTestOrchestrator(t)
	o.Config.DeferSettlement = true
	a.audited = true
	a.pass = true
	a.severity = 0

	job := makeJob("job-defer-pass", 10*types.ETH)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	if !out.SettlementPending {
		t.Errorf("SettlementPending: want true, got false")
	}
	if out.PaidToWorker != 0 {
		t.Errorf("PaidToWorker: want 0 in deferred mode, got %d", out.PaidToWorker)
	}
	if out.Slashed != 0 {
		t.Errorf("Slashed: want 0 in deferred mode, got %d", out.Slashed)
	}
	if out.SlashFraction != 0 {
		t.Errorf("SlashFraction: want 0 on clean audit, got %v", out.SlashFraction)
	}
	if len(l.settles) != 0 {
		t.Errorf("SettleJob must NOT be called in DeferSettlement mode; got %d calls", len(l.settles))
	}
	if len(l.releases) != 0 {
		t.Errorf("ReleaseFromJob must NOT be called in DeferSettlement mode on clean audit; got %d calls", len(l.releases))
	}
	// Lock record must persist — the on-chain finalize is what eventually
	// consumes it. fakeLedger.locks deletes the entry on settle/release.
	if _, stillLocked := l.locks[job.ID]; !stillLocked {
		t.Errorf("expected lock for job %s to persist in DeferSettlement mode; got cleared", job.ID)
	}
	// Lifecycle observability we DO still want: audit_pass telemetry.
	if !containsKind(f.emittedKinds, "audit_pass") {
		t.Errorf("expected audit_pass telemetry even in deferred mode; emitted=%v", f.emittedKinds)
	}
	// OnAuditOutcome must NOT fire in DeferSettlement mode: against
	// the eth-backed Federation it reverts (AUDIT_ROLE held only by
	// Audit), and on-chain Audit.finalize cascades the rep update
	// during the 24h finalize tick. Inline call here would either
	// burn gas on a guaranteed revert or double-apply against an
	// in-memory federation.
	if f.onAuditCalled != 0 {
		t.Errorf("OnAuditOutcome must NOT fire in DeferSettlement mode (rep updates on-chain via Audit.finalize); got %d calls", f.onAuditCalled)
	}
	// Terminal job_settled / job_slashed events MUST NOT fire — the
	// orchestrator doesn't know the eventual payout.
	if containsKind(f.emittedKinds, "job_settled") {
		t.Errorf("job_settled telemetry must not fire in deferred mode; emitted=%v", f.emittedKinds)
	}
	if containsKind(f.emittedKinds, "job_slashed") {
		t.Errorf("job_slashed telemetry must not fire in deferred mode; emitted=%v", f.emittedKinds)
	}
}

// TestOrchestrator_DeferSettlement_SlashPath: failed-audit job submitted
// with DeferSettlement=true. ReleaseFromJob must NOT be called; lock
// persists. SlashFraction is still computed (so the credit-repay
// heuristic in step 8.5 knows the proportional payout), but Slashed
// stays 0 because we don't actually consume the lock here.
func TestOrchestrator_DeferSettlement_SlashPath(t *testing.T) {
	o, l, a, f, _ := newTestOrchestrator(t)
	o.Config.DeferSettlement = true
	a.audited = true
	a.pass = false
	a.severity = 1.0 // full slash

	job := makeJob("job-defer-slash", 10*types.ETH)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	if !out.SettlementPending {
		t.Errorf("SettlementPending: want true, got false")
	}
	if out.SlashFraction != 1.0 {
		t.Errorf("SlashFraction: want 1.0 (computed from severity), got %v", out.SlashFraction)
	}
	if out.Slashed != 0 {
		t.Errorf("Slashed: want 0 in deferred mode (on-chain finalize will set actual), got %d", out.Slashed)
	}
	if out.PaidToWorker != 0 {
		t.Errorf("PaidToWorker: want 0 on slash path, got %d", out.PaidToWorker)
	}
	if len(l.settles) != 0 {
		t.Errorf("SettleJob must NOT be called; got %d calls", len(l.settles))
	}
	if len(l.releases) != 0 {
		t.Errorf("ReleaseFromJob must NOT be called in DeferSettlement mode; got %d calls", len(l.releases))
	}
	if _, stillLocked := l.locks[job.ID]; !stillLocked {
		t.Errorf("expected lock for job %s to persist; got cleared", job.ID)
	}
	// Audit-side observability still happens.
	if !containsKind(f.emittedKinds, "audit_fail") {
		t.Errorf("expected audit_fail telemetry; emitted=%v", f.emittedKinds)
	}
	// ReportDetectedFraud is part of step 11 and still runs (it's
	// observability, not a settlement consumer).
	if a.reportFraudCnt != 1 {
		t.Errorf("expected ReportDetectedFraud called once, got %d", a.reportFraudCnt)
	}
	// Terminal job_slashed event must NOT fire — Slashed is 0 here.
	if containsKind(f.emittedKinds, "job_slashed") {
		t.Errorf("job_slashed telemetry must not fire in deferred mode; emitted=%v", f.emittedKinds)
	}
}

// TestOrchestrator_DeferSettlement_CreditRepayStillRuns: credit lives
// in the off-chain Federation engine, NOT in the on-chain Ledger. The
// repay decision is a function of the slashFraction (known at audit
// time), so it can — and must — run even when ledger settlement is
// deferred. Otherwise publishers would never get their credit back on
// clean settles in v1.1.
func TestOrchestrator_DeferSettlement_CreditRepayStillRuns(t *testing.T) {
	o, l, _, f, _ := newTestOrchestrator(t)
	o.Config.DeferSettlement = true
	f.repCap = 10 // worker rep cap = 10 USDC
	publisher := types.NodeID("pub-defer")
	worker := types.NodeID("worker-defer")
	if err := f.SetPerClientCreditAs(publisher, 200, 1_000); err != nil {
		t.Fatalf("SetPerClientCredit: %v", err)
	}

	// jobValueUSDC = 50; shortfall = 40
	job := pubWorkerJob("job-defer-credit", publisher, worker, 50*types.USDC)
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	if !out.SettlementPending {
		t.Errorf("SettlementPending: want true, got false")
	}
	if out.CreditConsumed != 40 {
		t.Errorf("CreditConsumed: want 40, got %d", out.CreditConsumed)
	}
	// Clean settle (slashFraction == 0) → full repay even in deferred
	// mode. The off-chain federation ledger doesn't depend on the
	// on-chain finalize.
	if out.CreditRepaid != 40 {
		t.Errorf("CreditRepaid: want 40 (clean audit, deferred settle), got %d", out.CreditRepaid)
	}
	debt, _ := f.OutstandingDebt(publisher, worker)
	if debt != 0 {
		t.Errorf("debt after deferred-mode clean settle: want 0, got %d", debt)
	}
	if !containsKind(f.emittedKinds, "credit_consumed") {
		t.Errorf("missing credit_consumed telemetry: %v", f.emittedKinds)
	}
	if !containsKind(f.emittedKinds, "credit_repaid") {
		t.Errorf("missing credit_repaid telemetry: %v", f.emittedKinds)
	}
	// Ledger settle must still be deferred — credit-repay running does
	// not imply ledger-settle running.
	if len(l.settles) != 0 {
		t.Errorf("SettleJob must NOT be called in DeferSettlement mode; got %d calls", len(l.settles))
	}
	if _, stillLocked := l.locks[job.ID]; !stillLocked {
		t.Errorf("expected lock for job %s to persist; got cleared", job.ID)
	}
}

// 8. Telemetry events emitted in expected sequence on happy path.
func TestSubmit_TelemetrySequence(t *testing.T) {
	o, _, a, f, _ := newTestOrchestrator(t)
	a.audited = true
	a.pass = true
	a.severity = 0

	job := makeJob("job-telemetry", 10*types.ETH)
	if _, err := o.Submit(job); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	kinds := f.emittedKinds
	// Expected ordering: job_offered, audit_pass, job_settled (no slash, no reject).
	want := []string{"job_offered", "audit_pass", "job_settled"}
	if len(kinds) != len(want) {
		t.Fatalf("telemetry kinds mismatch: got %v want %v", kinds, want)
	}
	for i, w := range want {
		if kinds[i] != w {
			t.Errorf("telemetry[%d]: got %q want %q (full=%v)", i, kinds[i], w, kinds)
		}
	}
}

// TestOrchestrator_StealthMode_CommitsBetweenLockAndAudit: when
// StealthMode is on AND Job.StealthMetaAddress is non-empty, the
// orchestrator derives a one-time stealth address from the meta-address
// and calls Ledger.CommitStealth between LockForJob and the audit step.
// The downstream on-chain settle will route through the stealth path
// transparently. Tests fakeLedger records the commit so we can assert
// the orchestrator fired the right call with the right shape.
func TestOrchestrator_StealthMode_CommitsBetweenLockAndAudit(t *testing.T) {
	// Bootstrap a worker's stealth keypair → meta-address. Pure
	// off-chain crypto; same path adamaton-wallet stealth gen takes.
	spending, err := cryptoGenerateKey()
	if err != nil {
		t.Fatalf("gen spending key: %v", err)
	}
	viewing, err := cryptoGenerateKey()
	if err != nil {
		t.Fatalf("gen viewing key: %v", err)
	}
	meta, err := stealthPackMetaAddress(&spending.PublicKey, &viewing.PublicKey)
	if err != nil {
		t.Fatalf("pack meta: %v", err)
	}

	o, l, a, _, _ := newTestOrchestrator(t)
	o.Config.StealthMode = true
	a.audited = true
	a.pass = true

	job := makeJob("job-stealth-mode", 10*types.ETH)
	job.StealthMetaAddress = meta[:]
	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if out.Error != nil {
		t.Fatalf("Outcome.Error = %v", out.Error)
	}

	// Assert the orchestrator called CommitStealth for our jobId.
	c, ok := l.stealthCommits[job.ID]
	if !ok {
		t.Fatalf("CommitStealth was not called for job %s", job.ID)
	}
	if len(c.stealthAddress) != 20 {
		t.Errorf("stealthAddress length: got %d want 20", len(c.stealthAddress))
	}
	if c.schemeID != 1 {
		t.Errorf("schemeID: got %d want 1", c.schemeID)
	}
	if len(c.ephemeralPubKey) != 33 {
		t.Errorf("ephemeralPubKey length: got %d want 33 (compressed secp256k1)", len(c.ephemeralPubKey))
	}
	if len(c.metadata) < 1 {
		t.Fatalf("metadata length: got %d, want >= 1 (view tag)", len(c.metadata))
	}
}

// TestOrchestrator_StealthMode_OffByDefault: with StealthMode false,
// even a job that carries a meta-address gets the v1.0 worker-EOA
// payment path — no CommitStealth call fires.
func TestOrchestrator_StealthMode_OffByDefault(t *testing.T) {
	spending, _ := cryptoGenerateKey()
	viewing, _ := cryptoGenerateKey()
	meta, _ := stealthPackMetaAddress(&spending.PublicKey, &viewing.PublicKey)

	o, l, a, _, _ := newTestOrchestrator(t)
	// StealthMode defaults to false.
	a.audited = true
	a.pass = true

	job := makeJob("job-stealth-off", 10*types.ETH)
	job.StealthMetaAddress = meta[:]
	if _, err := o.Submit(job); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if len(l.stealthCommits) != 0 {
		t.Errorf("CommitStealth must not fire when StealthMode is false; got commits=%v",
			l.stealthCommits)
	}
}

// TestOrchestrator_StealthMode_NoMetaAddress_Fallback: when the publisher
// hasn't supplied a meta-address (e.g. recipient hasn't published one
// yet), the orchestrator skips the stealth commit entirely rather than
// stranding the job — the v1.0 worker-EOA path takes over.
func TestOrchestrator_StealthMode_NoMetaAddress_Fallback(t *testing.T) {
	o, l, a, _, _ := newTestOrchestrator(t)
	o.Config.StealthMode = true
	a.audited = true
	a.pass = true

	job := makeJob("job-stealth-nometa", 10*types.ETH)
	// job.StealthMetaAddress left nil — no commit should fire.
	if _, err := o.Submit(job); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if len(l.stealthCommits) != 0 {
		t.Errorf("CommitStealth must not fire when StealthMetaAddress is empty; got commits=%v",
			l.stealthCommits)
	}
}

// ---------- ReputationVerifier stub (Phase 8.3 PR 6) ----------

// fakeRepVerifier records every Verify call so tests can assert
// the orchestrator forwarded the right public inputs. Behaviour is
// driven by the public fields.
type fakeRepVerifier struct {
	mu          sync.Mutex
	verifyErr   error // injected error path
	verifyCalls []fakeRepVerifyCall
	vkHash      [32]byte
}

type fakeRepVerifyCall struct {
	proof           []byte
	accumulatorRoot [32]byte
	minPasses       uint8
	maxSeverityBps  uint16
	contextHash     [32]byte
	nullifierHash   [32]byte
}

func (f *fakeRepVerifier) Verify(
	proof []byte,
	accumulatorRoot [32]byte,
	minAuditedPasses uint8,
	maxSeverityBps uint16,
	contextHash [32]byte,
	nullifierHash [32]byte,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.verifyCalls = append(f.verifyCalls, fakeRepVerifyCall{
		proof:           append([]byte(nil), proof...),
		accumulatorRoot: accumulatorRoot,
		minPasses:       minAuditedPasses,
		maxSeverityBps:  maxSeverityBps,
		contextHash:     contextHash,
		nullifierHash:   nullifierHash,
	})
	return f.verifyErr
}

func (f *fakeRepVerifier) VerificationKeyHash() ([32]byte, error) {
	return f.vkHash, nil
}

var _ iface.ReputationVerifier = (*fakeRepVerifier)(nil)

// TestOrchestrator_ZKReputationMode_VerifiesAndProceeds: when
// ZKReputationMode is on AND the Job carries a proof, the
// orchestrator calls ReputationVerifier.Verify with the right
// inputs and proceeds to lockForJob / audit / settle without
// touching Federation.EffectiveReputationCap.
func TestOrchestrator_ZKReputationMode_VerifiesAndProceeds(t *testing.T) {
	o, _, a, f, _ := newTestOrchestrator(t)
	rv := &fakeRepVerifier{}
	o.ReputationVerifier = rv
	o.Config.ZKReputationMode = true
	a.audited = true
	a.pass = true

	// Set federation's repCap explicitly to 0 so the v1.0 path
	// would reject this job — if the ZK path doesn't fire, the
	// test fails with ErrReputationCapInsufficient and we know
	// federation was consulted.
	f.repCap = 0

	job := makeJob("job-zkrep-ok", 10*types.ETH)
	var root [32]byte
	root[0] = 0x42
	job.ZKReputationProof = []byte{0x01, 0x02, 0x03}
	job.ZKReputationAccumulatorRoot = root
	job.ZKReputationMinPasses = 5
	job.ZKReputationMaxSeverityBps = 750
	var ctxHash [32]byte
	ctxHash[31] = 0x99
	job.ZKReputationContextHash = ctxHash
	var nullHash [32]byte
	nullHash[0] = 0x77
	job.ZKReputationNullifierHash = nullHash

	out, err := o.Submit(job)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if out.Error != nil {
		t.Fatalf("Outcome.Error = %v", out.Error)
	}
	if len(rv.verifyCalls) != 1 {
		t.Fatalf("Verify call count: got %d, want 1", len(rv.verifyCalls))
	}
	call := rv.verifyCalls[0]
	if !bytesEqual(call.proof, job.ZKReputationProof) {
		t.Errorf("proof forwarded incorrectly")
	}
	if call.accumulatorRoot != root {
		t.Errorf("accumulatorRoot mismatch")
	}
	if call.minPasses != 5 {
		t.Errorf("minPasses mismatch: got %d", call.minPasses)
	}
	if call.maxSeverityBps != 750 {
		t.Errorf("maxSeverityBps mismatch: got %d", call.maxSeverityBps)
	}
	if call.contextHash != ctxHash {
		t.Errorf("contextHash mismatch")
	}
	if call.nullifierHash != nullHash {
		t.Errorf("nullifierHash mismatch")
	}
}

// TestOrchestrator_ZKReputationMode_RejectsBadProof: a verifier
// that returns an error must cause the job to be rejected with a
// clear rep-check error, no lock should fire.
func TestOrchestrator_ZKReputationMode_RejectsBadProof(t *testing.T) {
	o, l, _, _, _ := newTestOrchestrator(t)
	rv := &fakeRepVerifier{verifyErr: errors.New("pairing check failed")}
	o.ReputationVerifier = rv
	o.Config.ZKReputationMode = true

	job := makeJob("job-zkrep-bad", 10*types.ETH)
	var root [32]byte
	root[0] = 0xAA
	job.ZKReputationProof = []byte{0x99}
	job.ZKReputationAccumulatorRoot = root
	job.ZKReputationMinPasses = 1
	job.ZKReputationMaxSeverityBps = 0
	var nullHash [32]byte
	nullHash[0] = 0x88
	job.ZKReputationNullifierHash = nullHash

	if _, err := o.Submit(job); err == nil {
		t.Fatalf("Submit must reject when verifier errors")
	}
	if len(rv.verifyCalls) != 1 {
		t.Errorf("Verify must be called exactly once even on error; got %d", len(rv.verifyCalls))
	}
	if len(l.lockCalls) != 0 {
		t.Errorf("LockForJob must NOT fire when ZK proof is rejected; got %d locks", len(l.lockCalls))
	}
}

// TestOrchestrator_ZKReputationMode_OffByDefault: with the flag
// off, an attached proof is ignored and the v1.0 rep-cap path
// runs. The Job's proof is preserved on the Outcome but the
// verifier is never called.
func TestOrchestrator_ZKReputationMode_OffByDefault(t *testing.T) {
	o, _, a, _, _ := newTestOrchestrator(t)
	rv := &fakeRepVerifier{}
	o.ReputationVerifier = rv
	// ZKReputationMode left false.
	a.audited = true
	a.pass = true

	job := makeJob("job-zkrep-off", 10*types.ETH)
	job.ZKReputationProof = []byte{0xDE, 0xAD}
	job.ZKReputationMinPasses = 5

	if _, err := o.Submit(job); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if len(rv.verifyCalls) != 0 {
		t.Errorf("Verify must NOT fire when ZKReputationMode is off; got %d", len(rv.verifyCalls))
	}
}

// TestOrchestrator_ZKReputationMode_OnWithNoProof_FallsBack: when
// the flag is on but the Job has no proof, the orchestrator falls
// back to the v1.0 federation rep-cap path silently. This is the
// "publisher opts in per-job" model.
func TestOrchestrator_ZKReputationMode_OnWithNoProof_FallsBack(t *testing.T) {
	o, _, a, _, _ := newTestOrchestrator(t)
	rv := &fakeRepVerifier{}
	o.ReputationVerifier = rv
	o.Config.ZKReputationMode = true
	a.audited = true
	a.pass = true

	job := makeJob("job-zkrep-noproof", 10*types.ETH)
	// job.ZKReputationProof left nil.

	if _, err := o.Submit(job); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if len(rv.verifyCalls) != 0 {
		t.Errorf("Verify must NOT fire when no proof attached; got %d", len(rv.verifyCalls))
	}
}

// TestOrchestrator_ZKReputationMode_NilVerifierRejects: configuring
// ZKReputationMode on but leaving ReputationVerifier nil is a misconfig.
// The orchestrator must refuse the proof rather than silently
// pretend it verified.
func TestOrchestrator_ZKReputationMode_NilVerifierRejects(t *testing.T) {
	o, _, _, _, _ := newTestOrchestrator(t)
	o.Config.ZKReputationMode = true
	// o.ReputationVerifier left nil.

	job := makeJob("job-zkrep-nil-verifier", 10*types.ETH)
	var root [32]byte
	root[0] = 0xCC
	job.ZKReputationProof = []byte{0xAA}
	job.ZKReputationAccumulatorRoot = root
	job.ZKReputationMinPasses = 1

	if _, err := o.Submit(job); err == nil {
		t.Fatalf("Submit must reject when proof present but verifier is nil")
	}
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
