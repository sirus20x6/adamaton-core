// Package testharness provides in-memory stub implementations of the three
// P2P engine interfaces (Ledger, Audit, Federation) together with a Harness
// that wires them up for integration tests.
//
// The stubs are intentionally minimal: just enough state mutation and book-
// keeping for the orchestrator to drive end-to-end scenarios. They will be
// replaced by the real implementations in Parts 2 (ledger), 3 (audit), and
// 4 (federation) as those land. Tests against the orchestrator's lifecycle
// shape can continue to use the stubs even after the real engines exist.
package testharness

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// ----------------------------------------------------------------------------
// StubLedger
// ----------------------------------------------------------------------------

// stubLockedAmount mirrors Ledger.sol's LockRec: both legs of the trade for
// a job (worker's stake + publisher's gross) are escrowed at LockForJob time
// and consumed together by SettleJob or ReleaseFromJob.
type stubLockedAmount struct {
	Worker    types.NodeID
	Publisher types.NodeID
	Stake     types.Gwei
	Gross     types.Gwei
}

// StubLedger is an in-memory iface.LedgerEngine implementation suitable for
// unit and integration tests. All operations are mutex-protected; multiple
// orchestrator submissions can safely run in parallel.
//
// v1.0 iface tightening: DepositStake/WithdrawStake on iface no longer take
// a node arg (they attribute to the engine's bound signer, mirroring
// msg.sender on-chain). The stub still does multi-node bookkeeping
// internally — tests that need to fund multiple nodes use the non-iface
// DepositStakeAs / WithdrawStakeAs helpers, which is what the harness uses
// from FundNode and the InitialBalances loop.
//
// Identity is the bound signer used by the iface methods; "" means
// unset and the iface methods return an error if called.
type StubLedger struct {
	mu               sync.RWMutex
	available        map[types.NodeID]types.Gwei
	locked           map[types.JobID]stubLockedAmount
	insuranceReserve types.Gwei
	networkTaxRate   float64

	// Identity is the node the iface methods (DepositStake/WithdrawStake)
	// attribute their action to. Equivalent to the signer the on-chain
	// adapter is built with. Set this via SetIdentity before exercising
	// the iface methods, or use the *As helpers and leave it unset.
	Identity types.NodeID
}

// NewStubLedger constructs a StubLedger with a default 1% network tax.
func NewStubLedger() *StubLedger {
	return &StubLedger{
		available:      make(map[types.NodeID]types.Gwei),
		locked:         make(map[types.JobID]stubLockedAmount),
		networkTaxRate: 0.01,
	}
}

// SetIdentity binds the stub to a node identity for the iface methods.
// Tests calling DepositStake/WithdrawStake via iface.LedgerEngine must
// either set this or use the *As variants.
func (s *StubLedger) SetIdentity(node types.NodeID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Identity = node
}

// DepositStake credits the engine's bound identity. Returns an error if no
// identity is bound (use DepositStakeAs for multi-node test fixtures).
func (s *StubLedger) DepositStake(amount types.Gwei) error {
	s.mu.RLock()
	id := s.Identity
	s.mu.RUnlock()
	if id == "" {
		return errors.New("stub ledger: DepositStake called without bound identity; use DepositStakeAs or SetIdentity first")
	}
	return s.DepositStakeAs(id, amount)
}

// DepositStakeAs is the test-only helper that credits a specific node. The
// harness and stub tests use this to fund multiple identities without
// rebinding the stub's Identity between calls.
func (s *StubLedger) DepositStakeAs(node types.NodeID, amount types.Gwei) error {
	if amount <= 0 {
		return fmt.Errorf("stub ledger: deposit must be positive, got %d", amount)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.available[node] += amount
	return nil
}

// WithdrawStake debits the engine's bound identity.
func (s *StubLedger) WithdrawStake(amount types.Gwei) error {
	s.mu.RLock()
	id := s.Identity
	s.mu.RUnlock()
	if id == "" {
		return errors.New("stub ledger: WithdrawStake called without bound identity; use WithdrawStakeAs or SetIdentity first")
	}
	return s.WithdrawStakeAs(id, amount)
}

// WithdrawStakeAs is the test-only helper that debits a specific node.
func (s *StubLedger) WithdrawStakeAs(node types.NodeID, amount types.Gwei) error {
	if amount <= 0 {
		return fmt.Errorf("stub ledger: withdraw must be positive, got %d", amount)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.available[node] < amount {
		return fmt.Errorf("stub ledger: insufficient available %d < %d for node %s",
			s.available[node], amount, node)
	}
	s.available[node] -= amount
	return nil
}

// GetStake returns a snapshot Stake for node. The Locked map contains only
// this node's locked-per-job entries — entries where node is the worker
// expose the locked stake; entries where node is the publisher expose the
// locked gross. Callers that need to distinguish must inspect job context.
func (s *StubLedger) GetStake(node types.NodeID) (types.Stake, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := types.Stake{
		NodeID:    node,
		Available: s.available[node],
		Locked:    make(map[types.JobID]types.Gwei),
	}
	for jobID, la := range s.locked {
		if la.Worker == node {
			out.Locked[jobID] = la.Stake
		} else if la.Publisher == node {
			out.Locked[jobID] = la.Gross
		}
	}
	return out, nil
}

// LockForJob escrows both legs of the trade for jobID: stake from worker's
// available balance, gross from publisher's available balance. Mirrors
// Ledger.sol's lockForJob: both transfers happen atomically; a failure on
// either side rolls back the lock entirely. Errors if the job is already
// locked or either party has insufficient available stake.
func (s *StubLedger) LockForJob(worker, publisher types.NodeID, jobID types.JobID, stake, gross types.Gwei) error {
	if stake < 0 || gross < 0 {
		return fmt.Errorf("stub ledger: lock amounts must be non-negative, got stake=%d gross=%d", stake, gross)
	}
	if stake == 0 && gross == 0 {
		return fmt.Errorf("stub ledger: lock requires at least one of stake/gross to be positive")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.locked[jobID]; exists {
		return fmt.Errorf("stub ledger: job %s already locked", jobID)
	}
	if stake > 0 && s.available[worker] < stake {
		return fmt.Errorf("stub ledger: insufficient available %d < %d for worker %s lock on %s",
			s.available[worker], stake, worker, jobID)
	}
	if gross > 0 && s.available[publisher] < gross {
		return fmt.Errorf("stub ledger: insufficient available %d < %d for publisher %s lock on %s",
			s.available[publisher], gross, publisher, jobID)
	}
	s.available[worker] -= stake
	s.available[publisher] -= gross
	s.locked[jobID] = stubLockedAmount{
		Worker:    worker,
		Publisher: publisher,
		Stake:     stake,
		Gross:     gross,
	}
	return nil
}

// ReleaseFromJob is the slash-path lock consumer: slashFraction (0..1) of the
// worker's stake is diverted to the insurance reserve, the rest is returned
// to the worker. The publisher's gross is refunded in full — no work was paid
// for. Returns (slashedStake, returnedStake). Sums are exact (no rounding dust).
func (s *StubLedger) ReleaseFromJob(jobID types.JobID, slashFraction float64) (types.Gwei, types.Gwei, error) {
	if slashFraction < 0 || slashFraction > 1 {
		return 0, 0, fmt.Errorf("stub ledger: slashFraction %f out of [0,1]", slashFraction)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	la, exists := s.locked[jobID]
	if !exists {
		return 0, 0, fmt.Errorf("stub ledger: no lock for job %s", jobID)
	}
	slashed := types.Gwei(math.Round(float64(la.Stake) * slashFraction))
	if slashed > la.Stake {
		slashed = la.Stake
	}
	returned := la.Stake - slashed
	s.insuranceReserve += slashed
	s.available[la.Worker] += returned
	// Publisher gets full refund — no work paid for.
	s.available[la.Publisher] += la.Gross
	delete(s.locked, jobID)
	return slashed, returned, nil
}

// SettleJob is the clean-path lock consumer. The lock record holds the
// worker, publisher, stake, and gross; only poolTaxRate is needed at this
// layer. Worker's stake is released back to available; gross splits between
// network tax (into reserve), pool tax (into reserve in the v0 stub), and
// the worker's net payout. networkTaxRate is read from the stub itself —
// the iface's parameter is informational and the stub mirrors the contract
// in that the chain-side value is authoritative.
func (s *StubLedger) SettleJob(jobID types.JobID, poolTaxRate float64) (types.Gwei, error) {
	if poolTaxRate < 0 || poolTaxRate > 0.5 {
		return 0, fmt.Errorf("stub ledger: poolTaxRate %f out of [0,0.5]", poolTaxRate)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	la, exists := s.locked[jobID]
	if !exists {
		return 0, fmt.Errorf("stub ledger: no lock for job %s", jobID)
	}
	if la.Gross <= 0 {
		return 0, fmt.Errorf("stub ledger: settle requires gross > 0 (job=%s)", jobID)
	}
	if s.networkTaxRate < 0 || s.networkTaxRate > 0.5 {
		return 0, fmt.Errorf("stub ledger: stored networkTaxRate %f out of [0,0.5]", s.networkTaxRate)
	}
	networkTax := types.Gwei(math.Round(float64(la.Gross) * s.networkTaxRate))
	poolTax := types.Gwei(math.Round(float64(la.Gross) * poolTaxRate))
	paid := la.Gross - networkTax - poolTax
	if paid <= 0 {
		return 0, fmt.Errorf("stub ledger: settle paid amount non-positive after tax (gross=%d, net=%d, pool=%d)",
			la.Gross, networkTax, poolTax)
	}
	// Release worker's stake back to available, no slash.
	s.available[la.Worker] += la.Stake
	// Network tax goes to insurance reserve. Pool tax goes to the same
	// reserve in the v0 stub (real ledger routes to pool operators).
	s.insuranceReserve += networkTax + poolTax
	s.available[la.Worker] += paid
	delete(s.locked, jobID)
	return paid, nil
}

// NetworkTaxRate returns the current network tax rate. The error return is
// always nil for the in-memory stub; it exists to satisfy the v1.0 iface,
// which widened the signature so the on-chain adapter can propagate RPC
// failures rather than silently degrade to 0.
func (s *StubLedger) NetworkTaxRate() (float64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.networkTaxRate, nil
}

// UpdateNetworkTaxRate sets the rate, bounded to [0.005, 0.05] per the
// shared-context floor/ceiling.
func (s *StubLedger) UpdateNetworkTaxRate(newRate float64) error {
	if newRate < 0.005 || newRate > 0.05 {
		return fmt.Errorf("stub ledger: networkTaxRate %f out of [0.005, 0.05]", newRate)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.networkTaxRate = newRate
	return nil
}

// InsuranceReserve returns the current reserve balance. The error return is
// always nil for the in-memory stub; it exists to satisfy the v1.0 iface,
// which widened the signature so the on-chain adapter can propagate RPC
// failures rather than silently degrade to 0.
func (s *StubLedger) InsuranceReserve() (types.Gwei, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.insuranceReserve, nil
}

// PayoutFromReserve debits the reserve and credits the recipient.
// reason is captured only for log/audit clarity (not stored in v0 stub).
func (s *StubLedger) PayoutFromReserve(to types.NodeID, amount types.Gwei, reason string) error {
	if amount <= 0 {
		return fmt.Errorf("stub ledger: payout amount must be positive, got %d", amount)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.insuranceReserve < amount {
		return fmt.Errorf("stub ledger: insurance reserve %d < %d for payout to %s (%s)",
			s.insuranceReserve, amount, to, reason)
	}
	s.insuranceReserve -= amount
	s.available[to] += amount
	return nil
}

// CommitStealth is a no-op for the in-memory stub — there's no on-chain
// settle path to route through, so committing a stealth recipient has no
// observable effect on the stub's balances. Returning nil keeps the
// iface.LedgerEngine contract satisfied; tests that exercise stealth-routing
// behaviour use the eth-backed engine, not this stub.
func (s *StubLedger) CommitStealth(jobID types.JobID, stealthAddress []byte, schemeID uint8, ephemeralPubKey, metadata []byte) error {
	return nil
}

// ----------------------------------------------------------------------------
// StubAudit
// ----------------------------------------------------------------------------

// StubAudit is an in-memory iface.AuditEngine. It is deterministic by design:
// per-job overrides in Overrides win; otherwise PassByDefault determines
// whether SubmitJobForAudit reports the job as audited-and-passing or
// not-audited.
type StubAudit struct {
	mu sync.Mutex

	// PassByDefault: when true, SubmitJobForAudit returns audited=true with
	// a clean outcome for any job not present in Overrides. When false,
	// SubmitJobForAudit returns audited=false (no audit) for jobs not in
	// Overrides. ForceAudit always audits regardless.
	PassByDefault bool

	// Overrides keyed by job ID. If an entry exists, both SubmitJobForAudit
	// and ForceAudit return that exact outcome, marked audited.
	Overrides map[types.JobID]types.AuditOutcome

	// AuditRate is returned from CurrentAuditRate.
	AuditRate float64

	referenceComputer iface.ReferenceComputer
	onchainPoster     iface.OnchainPoster

	// verifiers tracks RegisterVerifier calls. Not consulted by the stub
	// itself, but exposed for tests that want to assert registration.
	verifiers map[types.NodeID]stubVerifier

	// fraudCount counts ReportDetectedFraud invocations.
	fraudCount int

	// history captures every outcome reported via ReportDetectedFraud.
	history []types.AuditOutcome
}

type stubVerifier struct {
	Weight int64
	Pool   types.PoolID
}

// NewStubAudit returns a StubAudit with the given default-pass behavior and
// a 1% audit rate.
func NewStubAudit(passByDefault bool) *StubAudit {
	return &StubAudit{
		PassByDefault: passByDefault,
		Overrides:     make(map[types.JobID]types.AuditOutcome),
		AuditRate:     0.01,
		verifiers:     make(map[types.NodeID]stubVerifier),
	}
}

// SubmitJobForAudit returns the override outcome if one is configured for
// job.ID; otherwise returns (PassByDefault, clean outcome, nil) when
// PassByDefault is true, or (false, nil, nil) when false.
func (s *StubAudit) SubmitJobForAudit(job types.Job, receipt types.JobReceipt) (bool, *types.AuditOutcome, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if oc, ok := s.Overrides[job.ID]; ok {
		copyOC := oc
		return true, &copyOC, nil
	}
	if s.PassByDefault {
		oc := goodOutcomeFor(job)
		return true, &oc, nil
	}
	return false, nil, nil
}

// ForceAudit always returns an audit outcome. Uses the override if present,
// otherwise returns a clean pass outcome.
func (s *StubAudit) ForceAudit(job types.Job, receipt types.JobReceipt) (types.AuditOutcome, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if oc, ok := s.Overrides[job.ID]; ok {
		return oc, nil
	}
	return goodOutcomeFor(job), nil
}

// CurrentAuditRate returns the configured AuditRate.
func (s *StubAudit) CurrentAuditRate(category types.JobCategory, node types.NodeID) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.AuditRate
}

// ReportDetectedFraud increments the counter and appends to history.
func (s *StubAudit) ReportDetectedFraud(outcome types.AuditOutcome) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fraudCount++
	s.history = append(s.history, outcome)
}

// RegisterVerifier records the verifier; the stub's audit decision is not
// influenced by registrations.
func (s *StubAudit) RegisterVerifier(node types.NodeID, weight int64, pool types.PoolID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.verifiers[node] = stubVerifier{Weight: weight, Pool: pool}
	return nil
}

// SetReferenceComputer stores rc. The stub doesn't invoke it; the real
// AuditEngine in Part 3 will.
func (s *StubAudit) SetReferenceComputer(rc iface.ReferenceComputer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.referenceComputer = rc
}

// SetOnchainPoster stores poster for tests that inspect what the orchestrator
// would do at on-chain post time. The stub doesn't invoke it.
func (s *StubAudit) SetOnchainPoster(poster iface.OnchainPoster) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onchainPoster = poster
}

// FraudCount returns the number of ReportDetectedFraud calls observed. Test-
// only helper, not part of the iface.AuditEngine contract.
func (s *StubAudit) FraudCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fraudCount
}

// History returns a copy of the fraud-report history.
func (s *StubAudit) History() []types.AuditOutcome {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]types.AuditOutcome, len(s.history))
	copy(out, s.history)
	return out
}

// goodOutcomeFor builds a clean AuditOutcome for a passed job.
func goodOutcomeFor(job types.Job) types.AuditOutcome {
	return types.AuditOutcome{
		ID:          types.AuditID(fmt.Sprintf("audit-%s", job.ID)),
		JobID:       job.ID,
		Worker:      job.Worker,
		Similarity:  1.0,
		Pass:        true,
		Severity:    0,
		PerformedAt: time.Now(),
	}
}

// badOutcomeFor builds a malicious AuditOutcome with the given severity.
// Similarity is derived from severity (severity=1.0 -> sim=0.0, etc.) and
// Pass is false.
func badOutcomeFor(job types.Job, severity float64) types.AuditOutcome {
	if severity < 0 {
		severity = 0
	}
	if severity > 1 {
		severity = 1
	}
	sim := 1.0 - severity
	return types.AuditOutcome{
		ID:          types.AuditID(fmt.Sprintf("audit-%s", job.ID)),
		JobID:       job.ID,
		Worker:      job.Worker,
		Similarity:  sim,
		Pass:        false,
		Severity:    severity,
		PerformedAt: time.Now(),
	}
}

// ----------------------------------------------------------------------------
// StubFederation
// ----------------------------------------------------------------------------

// soloReputationCap is the baseline reputation cap for solo nodes per the
// design (00-shared-context.md § Solo participation).
const soloReputationCap int64 = 100

// StubFederation is an in-memory iface.FederationEngine. It tracks pools,
// pool memberships, reputations, pool endorsements, and a telemetry event
// buffer. Pool tier is held at the value provided at registration; the stub
// does not auto-recompute on volume growth.
//
// OnAuditOutcome reads the worker NodeID directly from outcome.Worker
// (populated by the AuditEngine from job.Worker at audit time).
//
// v1.0 iface tightening: JoinPool/LeavePool/SetPerClientCredit on iface no
// longer take a node/client arg (they attribute to the engine's bound
// signer, mirroring msg.sender on-chain). The stub still does multi-node
// bookkeeping internally — tests use the non-iface JoinPoolAs / LeavePoolAs /
// SetPerClientCreditAs helpers, which is what the harness uses for
// multi-node fixtures.
//
// Identity is the bound signer used by the iface methods; "" means
// unset and the iface methods return an error if called.
type StubFederation struct {
	mu sync.Mutex

	pools        map[types.PoolID]*types.Pool
	nodePool     map[types.NodeID]types.PoolID
	endorsements map[types.NodeID]int64
	reputations  map[types.NodeID]*types.Reputation
	events       []types.TelemetryEvent

	// Credit-line bookkeeping (v1.0).
	creditPolicy        map[types.NodeID]stubCreditPolicy // per creditor
	outstandingExposure map[types.NodeID]types.Gwei       // creditor → total outstanding
	debt                map[stubDebtKey]types.Gwei        // (creditor, debtor) → outstanding

	// poolCounter monotonically increases across RegisterPool calls so
	// PoolIDs are stable in tests even when wall clock resolution would
	// alias.
	poolCounter int64

	// Identity is the node the iface methods (JoinPool/LeavePool/
	// SetPerClientCredit) attribute their action to. Equivalent to the
	// signer the on-chain adapter is built with. Set this via SetIdentity
	// before exercising the iface methods, or use the *As helpers and
	// leave it unset.
	Identity types.NodeID
}

// SetIdentity binds the stub to a node identity for the iface methods.
// Tests calling JoinPool/LeavePool/SetPerClientCredit via the iface must
// either set this or use the *As variants.
func (s *StubFederation) SetIdentity(node types.NodeID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Identity = node
}

type stubCreditPolicy struct {
	PerNodeMax    types.Gwei
	TotalExposure types.Gwei
}

type stubDebtKey struct {
	Creditor types.NodeID
	Debtor   types.NodeID
}

// NewStubFederation returns an empty StubFederation.
func NewStubFederation() *StubFederation {
	return &StubFederation{
		pools:               make(map[types.PoolID]*types.Pool),
		nodePool:            make(map[types.NodeID]types.PoolID),
		endorsements:        make(map[types.NodeID]int64),
		reputations:         make(map[types.NodeID]*types.Reputation),
		creditPolicy:        make(map[types.NodeID]stubCreditPolicy),
		outstandingExposure: make(map[types.NodeID]types.Gwei),
		debt:                make(map[stubDebtKey]types.Gwei),
	}
}

// RegisterPool creates a new pool owned by operator with the given params.
func (s *StubFederation) RegisterPool(operator types.NodeID, params iface.PoolParams) (types.PoolID, error) {
	if params.Tax < 0 || params.Tax > 0.1 {
		return "", fmt.Errorf("stub federation: pool tax %f out of [0, 0.1]", params.Tax)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.poolCounter++
	id := types.PoolID(fmt.Sprintf("pool-%d", s.poolCounter))
	s.pools[id] = &types.Pool{
		ID:          id,
		Tier:        1,
		Tax:         params.Tax,
		Operator:    operator,
		Members:     nil,
		KYCRequired: params.KYCRequired,
	}
	return id, nil
}

// JoinPool joins the bound identity to a pool. Returns an error if no
// identity is bound (use JoinPoolAs for multi-node test fixtures).
func (s *StubFederation) JoinPool(pool types.PoolID, attestation []byte) error {
	s.mu.Lock()
	id := s.Identity
	s.mu.Unlock()
	if id == "" {
		return errors.New("stub federation: JoinPool called without bound identity; use JoinPoolAs or SetIdentity first")
	}
	return s.JoinPoolAs(id, pool, attestation)
}

// JoinPoolAs is the test-only helper that adds a specific node to a pool.
func (s *StubFederation) JoinPoolAs(node types.NodeID, pool types.PoolID, attestation []byte) error {
	_ = attestation
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pools[pool]
	if !ok {
		return fmt.Errorf("stub federation: pool %s not found", pool)
	}
	if existing, exists := s.nodePool[node]; exists {
		return fmt.Errorf("stub federation: node %s already in pool %s", node, existing)
	}
	p.Members = append(p.Members, node)
	s.nodePool[node] = pool
	return nil
}

// LeavePool removes the bound identity from its pool.
func (s *StubFederation) LeavePool() error {
	s.mu.Lock()
	id := s.Identity
	s.mu.Unlock()
	if id == "" {
		return errors.New("stub federation: LeavePool called without bound identity; use LeavePoolAs or SetIdentity first")
	}
	return s.LeavePoolAs(id)
}

// LeavePoolAs is the test-only helper that removes a specific node from its
// pool and clears any pool endorsement.
func (s *StubFederation) LeavePoolAs(node types.NodeID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	poolID, exists := s.nodePool[node]
	if !exists {
		return fmt.Errorf("stub federation: node %s not in any pool", node)
	}
	p := s.pools[poolID]
	if p != nil {
		filtered := p.Members[:0]
		for _, m := range p.Members {
			if m != node {
				filtered = append(filtered, m)
			}
		}
		p.Members = filtered
	}
	delete(s.nodePool, node)
	delete(s.endorsements, node)
	// Also clear the pool-endorsement field on the in-memory reputation
	// so cap calculations don't carry a stale endorsement.
	if rep, ok := s.reputations[node]; ok {
		rep.PoolEndorsement = 0
	}
	return nil
}

// GetPool returns a snapshot copy of the named pool.
func (s *StubFederation) GetPool(pool types.PoolID) (types.Pool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pools[pool]
	if !ok {
		return types.Pool{}, fmt.Errorf("stub federation: pool %s not found", pool)
	}
	out := *p
	out.Members = append([]types.NodeID(nil), p.Members...)
	return out, nil
}

// PoolOf returns the node's pool, or "" + false if solo.
func (s *StubFederation) PoolOf(node types.NodeID) (types.PoolID, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.nodePool[node]
	return p, ok
}

// PoolTaxRate returns the pool's additional tax rate, or 0 if pool is
// unknown.
func (s *StubFederation) PoolTaxRate(pool types.PoolID) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pools[pool]
	if !ok {
		return 0
	}
	return p.Tax
}

// GetReputation returns a copy of node's reputation record (zero-valued if
// none exists). Never errors in the stub.
func (s *StubFederation) GetReputation(node types.NodeID) (types.Reputation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.reputations[node]; ok {
		return *r, nil
	}
	return types.Reputation{NodeID: node}, nil
}

// AddDonationCredit grows node's DonatedVerified balance.
func (s *StubFederation) AddDonationCredit(node types.NodeID, verifiedValue types.Gwei) error {
	if verifiedValue < 0 {
		return fmt.Errorf("stub federation: donation credit must be non-negative, got %d", verifiedValue)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rep := s.repForLocked(node)
	rep.DonatedVerified += verifiedValue
	return nil
}

// OnAuditOutcome adjusts EarnedScore: +1 on pass, -10 on fail (floored at 0).
// The worker is read from outcome.Worker (the AuditEngine sets this from
// job.Worker at audit time). Empty worker is a no-op.
func (s *StubFederation) OnAuditOutcome(outcome types.AuditOutcome) error {
	if outcome.Worker == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rep := s.repForLocked(outcome.Worker)
	if outcome.Pass {
		rep.EarnedScore += 1
		return nil
	}
	rep.EarnedScore -= 10
	if rep.EarnedScore < 0 {
		rep.EarnedScore = 0
	}
	return nil
}

// ApplyAuditToWorker is a stub-only helper that lets callers attribute an
// outcome to a specific worker explicitly, ignoring outcome.Worker. Useful
// for unit tests that want to nudge reputation directly without constructing
// a full outcome.
func (s *StubFederation) ApplyAuditToWorker(worker types.NodeID, outcome types.AuditOutcome) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rep := s.repForLocked(worker)
	if outcome.Pass {
		rep.EarnedScore += 1
		return
	}
	rep.EarnedScore -= 10
	if rep.EarnedScore < 0 {
		rep.EarnedScore = 0
	}
}

// EffectiveReputationCap returns the worker's effective cap. Solo nodes are
// capped at soloReputationCap; pooled nodes add their pool endorsement and
// their earned score, bounded above by DonatedVerified-in-USDC.
func (s *StubFederation) EffectiveReputationCap(node types.NodeID) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	rep, hasRep := s.reputations[node]
	_, pooled := s.nodePool[node]

	var cap int64
	if !pooled {
		cap = soloReputationCap
		if hasRep {
			cap += rep.EarnedScore
		}
	} else {
		cap = soloReputationCap
		if hasRep {
			cap += rep.EarnedScore
		}
		cap += s.endorsements[node]
	}

	// Bound by DonatedVerified-in-USDC if non-zero. A zero donation balance
	// means the cap is only soloReputationCap + endorsement (the donated-
	// verified bound is "max ceiling", not a floor; v0 stub allows ceiling
	// = +inf when no donation credit exists).
	if hasRep && rep.DonatedVerified > 0 {
		donatedAsScore := int64(rep.DonatedVerified / types.ETH)
		if donatedAsScore < cap {
			cap = donatedAsScore
		}
	}

	return cap
}

// SetPoolEndorsement stores the endorsement; node need not already be in
// pool (the stub permits pre-endorsement).
func (s *StubFederation) SetPoolEndorsement(pool types.PoolID, node types.NodeID, amount int64) error {
	if amount < 0 {
		return fmt.Errorf("stub federation: endorsement must be non-negative, got %d", amount)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.pools[pool]; !ok {
		return fmt.Errorf("stub federation: pool %s not found", pool)
	}
	s.endorsements[node] = amount
	rep := s.repForLocked(node)
	rep.PoolEndorsement = amount
	return nil
}

// RevokePoolEndorsement clears the endorsement.
func (s *StubFederation) RevokePoolEndorsement(node types.NodeID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.endorsements, node)
	if rep, ok := s.reputations[node]; ok {
		rep.PoolEndorsement = 0
	}
	return nil
}

// RecordSettlement bumps the pool's volume counter. The stub does not auto-
// recompute tier; Part 4 owns that logic.
func (s *StubFederation) RecordSettlement(pool types.PoolID, value types.Gwei) error {
	if value < 0 {
		return fmt.Errorf("stub federation: settlement value must be non-negative, got %d", value)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pools[pool]
	if !ok {
		return fmt.Errorf("stub federation: pool %s not found", pool)
	}
	p.Volume += value
	return nil
}

// EmitEvent appends to the in-memory event buffer.
func (s *StubFederation) EmitEvent(event types.TelemetryEvent) error {
	if event.Kind == "" {
		return errors.New("stub federation: event kind is empty")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
	return nil
}

// DrainEvents returns the buffered events and resets the buffer to empty.
func (s *StubFederation) DrainEvents() []types.TelemetryEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.events
	s.events = nil
	return out
}

// repForLocked returns (creating if necessary) the reputation record for
// node. Caller must hold s.mu.
func (s *StubFederation) repForLocked(node types.NodeID) *types.Reputation {
	if r, ok := s.reputations[node]; ok {
		return r
	}
	r := &types.Reputation{NodeID: node}
	s.reputations[node] = r
	return r
}

// SetPerClientCredit records the credit policy for the bound identity (the
// publisher). Returns an error if no identity is bound (use
// SetPerClientCreditAs for multi-publisher test fixtures).
func (s *StubFederation) SetPerClientCredit(perNodeMax types.Gwei, totalExposure types.Gwei) error {
	s.mu.Lock()
	id := s.Identity
	s.mu.Unlock()
	if id == "" {
		return errors.New("stub federation: SetPerClientCredit called without bound identity; use SetPerClientCreditAs or SetIdentity first")
	}
	return s.SetPerClientCreditAs(id, perNodeMax, totalExposure)
}

// SetPerClientCreditAs is the test-only helper that records a credit policy
// against a specific publisher (client) node.
func (s *StubFederation) SetPerClientCreditAs(client types.NodeID, perNodeMax types.Gwei, totalExposure types.Gwei) error {
	if perNodeMax < 0 || totalExposure < 0 {
		return fmt.Errorf("stub federation: credit policy must be non-negative (perNodeMax=%d, totalExposure=%d)", perNodeMax, totalExposure)
	}
	if perNodeMax > totalExposure {
		return fmt.Errorf("stub federation: perNodeMax %d exceeds totalExposure %d", perNodeMax, totalExposure)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.creditPolicy[client] = stubCreditPolicy{PerNodeMax: perNodeMax, TotalExposure: totalExposure}
	return nil
}

// ConsumeCredit attempts to draw amount from creditor on debtor's behalf.
// Returns (false, nil) if the request would exceed either cap; (true, nil)
// on success.
func (s *StubFederation) ConsumeCredit(creditor, debtor types.NodeID, amount types.Gwei) (bool, error) {
	if amount <= 0 {
		return false, fmt.Errorf("stub federation: consume amount must be positive, got %d", amount)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	pol, ok := s.creditPolicy[creditor]
	if !ok {
		// No policy means zero credit available.
		return false, nil
	}
	key := stubDebtKey{Creditor: creditor, Debtor: debtor}
	if s.debt[key]+amount > pol.PerNodeMax {
		return false, nil
	}
	if s.outstandingExposure[creditor]+amount > pol.TotalExposure {
		return false, nil
	}
	s.debt[key] += amount
	s.outstandingExposure[creditor] += amount
	return true, nil
}

// RepayCredit reduces the outstanding debt for (creditor, debtor) by amount.
// Repaying more than the outstanding balance is an error.
func (s *StubFederation) RepayCredit(creditor, debtor types.NodeID, amount types.Gwei) error {
	if amount <= 0 {
		return fmt.Errorf("stub federation: repay amount must be positive, got %d", amount)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := stubDebtKey{Creditor: creditor, Debtor: debtor}
	cur := s.debt[key]
	if amount > cur {
		return fmt.Errorf("stub federation: repay %d exceeds outstanding debt %d for (%s -> %s)", amount, cur, creditor, debtor)
	}
	s.debt[key] = cur - amount
	if s.debt[key] == 0 {
		delete(s.debt, key)
	}
	s.outstandingExposure[creditor] -= amount
	return nil
}

// OutstandingDebt returns the current debtor-owes-creditor balance, or 0.
func (s *StubFederation) OutstandingDebt(creditor, debtor types.NodeID) (types.Gwei, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.debt[stubDebtKey{Creditor: creditor, Debtor: debtor}], nil
}
