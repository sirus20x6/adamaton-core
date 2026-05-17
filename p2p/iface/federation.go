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

	// Per-client credit-line accounting (v1.0).
	//
	// Bootstrapped here by Part C while Part B's chain-side adapter is
	// in flight; the signatures match v1.0-part-B-go-adapter.md verbatim
	// so Part B's eth.FederationEngine can drop in unchanged.
	//
	// SetPerClientCredit configures a publisher's (client's) credit policy:
	// the maximum debt extendable to any single worker, and the total
	// debt the publisher will carry across all workers. amounts in gwei.
	SetPerClientCredit(client types.NodeID, perNodeMax types.Gwei, totalExposure types.Gwei) error

	// ConsumeCredit charges `amount` against the (creditor, debtor) pair.
	// Returns (true, nil) if the consumption was accepted under the
	// creditor's policy and outstanding exposure; returns (false, nil)
	// if the creditor has no policy or the consumption would exceed a
	// limit. Errors only on impossible inputs (negative amount, etc.).
	ConsumeCredit(creditor, debtor types.NodeID, amount types.Gwei) (bool, error)

	// RepayCredit unwinds outstanding debt the debtor owes the creditor.
	// Returns nil even if the recorded debt is less than `amount` (the
	// implementation should clamp); errors only on impossible inputs.
	RepayCredit(creditor, debtor types.NodeID, amount types.Gwei) error

	// OutstandingDebt returns the current recorded debt for the pair.
	OutstandingDebt(creditor, debtor types.NodeID) (types.Gwei, error)
}

type PoolParams struct {
	Operator    types.NodeID
	Tax         float64
	KYCRequired bool
}
