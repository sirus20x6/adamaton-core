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

type PoolParams struct {
	Operator    types.NodeID
	Tax         float64
	KYCRequired bool
}
