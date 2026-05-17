package iface

import "github.com/sirus20x6/adamaton-core/p2p/types"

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
	AddDonationCredit(node types.NodeID, verifiedValue types.Gwei) error
	OnAuditOutcome(outcome types.AuditOutcome) error

	// Effective rep cap = solo cap if solo, else solo cap + pool endorsement,
	// bounded above by DonatedVerified-in-score-units.
	EffectiveReputationCap(node types.NodeID) int64

	// Pool endorsement (revocable)
	SetPoolEndorsement(pool types.PoolID, node types.NodeID, amount int64) error
	RevokePoolEndorsement(node types.NodeID) error

	// Volume tracking (orchestrator calls this on each settle to feed tier calc)
	RecordSettlement(pool types.PoolID, value types.Gwei) error

	// Telemetry — network leader observability
	EmitEvent(event types.TelemetryEvent) error
	DrainEvents() []types.TelemetryEvent // for testing / external collectors

	// Credit-line methods (v1.0; Federation.sol-backed).
	// SetPerClientCredit configures a publisher's credit policy: the most they
	// will extend to any single new node (perNodeMax) and the total concurrent
	// debt they will carry across all debtors (totalExposure).
	SetPerClientCredit(client types.NodeID, perNodeMax types.Gwei, totalExposure types.Gwei) error
	// ConsumeCredit attempts to draw `amount` of credit on debtor's behalf
	// from creditor. Returns ok=true on success; ok=false if the request would
	// exceed either the per-node cap or creditor's total exposure (err is nil
	// in that case — declining credit isn't an error).
	ConsumeCredit(creditor, debtor types.NodeID, amount types.Gwei) (ok bool, err error)
	// RepayCredit reduces debtor's outstanding debt to creditor by amount.
	// Repaying more than the outstanding debt is an error.
	RepayCredit(creditor, debtor types.NodeID, amount types.Gwei) error
	// OutstandingDebt returns the gwei-denominated debt debtor owes creditor.
	OutstandingDebt(creditor, debtor types.NodeID) (types.Gwei, error)
}

type PoolParams struct {
	Operator    types.NodeID
	Tax         float64
	KYCRequired bool
}
