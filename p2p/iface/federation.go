package iface

import "github.com/sirus20x6/adamaton-core/p2p/types"

// FederationEngine is the per-signer federation surface.
//
// v1.0 tightening (see core/v1-iface-tightening): JoinPool, LeavePool, and
// SetPerClientCredit no longer take a node/client arg. The on-chain contract
// attributes these actions to msg.sender; a separate explicit identity arg
// silently disagrees with the signer in the on-chain adapter and invites
// mismatch bugs. The engine instance is bound to one signing identity.
type FederationEngine interface {
	// Pool management. JoinPool / LeavePool act on the engine's bound signer
	// (the caller IS the subject). RegisterPool keeps `operator` because the
	// operator may differ from the registering signer in a future delegated-
	// registration flow; SetPerClientCredit drops `client` for the same
	// reason DepositStake drops `node`.
	RegisterPool(operator types.NodeID, params PoolParams) (types.PoolID, error)
	JoinPool(pool types.PoolID, attestation []byte) error
	LeavePool() error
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

	// SetPoolEndorsement records a pool's endorsement of a node.
	//
	// v1.0: emits telemetry only; on-chain entry deferred to v1.1.
	// Federation.sol has no setPoolEndorsement function in v1.0, so the
	// Ethereum adapter emits a "pool_endorsement_set_pending" telemetry
	// event the v1.1 migration can replay against the new contract path.
	// The stub still updates its in-memory endorsement so v0-style tests
	// keep working.
	SetPoolEndorsement(pool types.PoolID, node types.NodeID, amount int64) error

	// RevokePoolEndorsement clears a previously-set endorsement.
	//
	// v1.0: emits telemetry only; on-chain entry deferred to v1.1. Same
	// rationale as SetPoolEndorsement.
	RevokePoolEndorsement(node types.NodeID) error

	// RecordSettlement is the orchestrator's hook to feed per-pool volume
	// into the tier-calculation pipeline.
	//
	// v1.0: emits telemetry only; on-chain entry deferred to v1.1. Pool
	// volume isn't tracked on-chain in v1.0 — the Federation contract has
	// no setter for it — so the Ethereum adapter emits a
	// "settlement_recorded" telemetry event the v1.1 migration can replay.
	// The stub still increments its in-memory volume counter so v0-style
	// tests keep working.
	RecordSettlement(pool types.PoolID, value types.Gwei) error

	// Telemetry — network leader observability
	EmitEvent(event types.TelemetryEvent) error
	DrainEvents() []types.TelemetryEvent // for testing / external collectors

	// Credit-line methods (v1.0; Federation.sol-backed).
	// SetPerClientCredit configures the bound signer's credit policy: the
	// most they will extend to any single new node (perNodeMax) and the
	// total concurrent debt they will carry across all debtors
	// (totalExposure). The signer IS the client; no explicit arg.
	SetPerClientCredit(perNodeMax types.Gwei, totalExposure types.Gwei) error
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
