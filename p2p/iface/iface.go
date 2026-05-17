// Package iface holds the engine interface declarations for the p2p stack.
//
// These interfaces are part of the frozen v0 contract documented in
// docs/p2p-plan/01-contracts.md. The Orchestrator (Part 1) calls them and
// the Ledger/Audit/Federation engines (Parts 2/3/4) implement them.
//
// Interfaces are frozen until the project owner approves a change. If your
// implementation reveals a needed change, stop and surface it. Do not edit
// these interfaces in flight.
package iface

import "github.com/sirus20x6/adamaton-core/p2p/types"

// LedgerEngine — Part 2 owns.
type LedgerEngine interface {
	// Stake management
	DepositStake(node types.NodeID, amount types.Money) error
	WithdrawStake(node types.NodeID, amount types.Money) error
	GetStake(node types.NodeID) (types.Stake, error)

	// Per-job escrow
	LockForJob(node types.NodeID, jobID types.JobID, amount types.Money) error
	// ReleaseFromJob returns (slashed, returnedToWorker, error).
	// slashFraction == 0 means clean release; == 1 means full slash.
	ReleaseFromJob(jobID types.JobID, slashFraction float64) (slashed, returned types.Money, err error)

	// Settlement of paid work after clean release
	SettleJob(jobID types.JobID, worker types.NodeID, value types.Money,
		networkTaxRate, poolTaxRate float64) (paid types.Money, err error)

	// Network tax accounting
	NetworkTaxRate() float64
	UpdateNetworkTaxRate(newRate float64) error

	// Insurance reserve
	InsuranceReserve() types.Money
	PayoutFromReserve(to types.NodeID, amount types.Money, reason string) error
}

// AuditEngine — Part 3 owns.
type AuditEngine interface {
	// Decides probabilistically whether to audit; if audited, performs replay
	// and returns the outcome. If not audited, returns (audited=false, nil, nil).
	SubmitJobForAudit(job types.Job, receipt types.JobReceipt) (audited bool, outcome *types.AuditOutcome, err error)

	// ForceAudit triggers an audit deterministically (high-value, suspicious).
	ForceAudit(job types.Job, receipt types.JobReceipt) (types.AuditOutcome, error)

	// CurrentAuditRate returns the rate for a given (category, node).
	CurrentAuditRate(category types.JobCategory, node types.NodeID) float64

	// ReportDetectedFraud feeds back into the control law.
	ReportDetectedFraud(outcome types.AuditOutcome)

	// RegisterVerifier adds a node to the auditor pool with stake-backed weight
	// and pool affiliation (used for verifier-independence selection).
	RegisterVerifier(node types.NodeID, weight int64, pool types.PoolID) error

	// SetReferenceComputer wires the model runner used by verifiers.
	// For v0, this is BGE-M3 via the octen package or a mock.
	SetReferenceComputer(rc ReferenceComputer)
}

// ReferenceComputer runs the same model the worker claimed to run.
// v0 ships a mock; v1+ wires the real BGE-M3 path.
type ReferenceComputer interface {
	Compute(job types.Job) ([]byte, error)
}

// FederationEngine — Part 4 owns.
type FederationEngine interface {
	// Pool management
	RegisterPool(operator types.NodeID, params PoolParams) (types.PoolID, error)
	JoinPool(node types.NodeID, pool types.PoolID, attestation []byte) error
	LeavePool(node types.NodeID) error
	GetPool(pool types.PoolID) (types.Pool, error)
	PoolOf(node types.NodeID) (types.PoolID, bool)
	PoolTaxRate(pool types.PoolID) float64

	// Reputation
	GetReputation(node types.NodeID) (types.Reputation, error)
	AddDonationCredit(node types.NodeID, verifiedValue types.Money) error
	OnAuditOutcome(outcome types.AuditOutcome) error

	// Effective rep cap = solo cap if solo, else solo cap + pool endorsement,
	// bounded above by DonatedVerified-in-score-units.
	EffectiveReputationCap(node types.NodeID) int64

	// Pool endorsement (revocable)
	SetPoolEndorsement(pool types.PoolID, node types.NodeID, amount int64) error
	RevokePoolEndorsement(node types.NodeID) error

	// Volume tracking (orchestrator calls this on each settle to feed tier calc)
	RecordSettlement(pool types.PoolID, value types.Money) error

	// Telemetry — network leader observability
	EmitEvent(event types.TelemetryEvent) error
	DrainEvents() []types.TelemetryEvent // for testing / external collectors
}

// PoolParams configures a freshly-registered pool.
type PoolParams struct {
	Operator    types.NodeID
	Tax         float64
	KYCRequired bool
}

// ComputeProvider — Part 1 owns (the worker side).
type ComputeProvider interface {
	Quote(job types.Job) (price types.Money, accept bool)
	Run(job types.Job) (types.JobReceipt, error)
}
