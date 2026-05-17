package iface

import "github.com/sirus20x6/adamaton-core/p2p/types"

// LedgerEngine is the per-signer ledger surface.
//
// v1.0 tightening (see core/v1-iface-tightening): DepositStake and
// WithdrawStake no longer take a node arg. The on-chain contract attributes
// these actions to msg.sender, so a separate `node` parameter could silently
// disagree with the signer and produce confusing bugs. The engine instance
// is conceptually bound to one signing identity; that identity is the
// subject of these calls.
type LedgerEngine interface {
	// Stake management — attributed to the engine's bound signer (msg.sender
	// on-chain). No explicit node argument: the implementation knows who it
	// is.
	DepositStake(amount types.Gwei) error
	WithdrawStake(amount types.Gwei) error
	GetStake(node types.NodeID) (types.Stake, error)

	// Per-job escrow
	LockForJob(node types.NodeID, jobID types.JobID, amount types.Gwei) error
	// ReleaseFromJob returns (slashed, returnedToWorker, error).
	// slashFraction == 0 means clean release; == 1 means full slash.
	ReleaseFromJob(jobID types.JobID, slashFraction float64) (slashed, returned types.Gwei, err error)

	// Settlement of paid work after clean release
	SettleJob(jobID types.JobID, worker types.NodeID, value types.Gwei,
		networkTaxRate, poolTaxRate float64) (paid types.Gwei, err error)

	// Network tax accounting. v1.0 tightening: NetworkTaxRate now returns an
	// error so chain-RPC failures propagate to callers instead of degrading
	// silently to zero (which an orchestrator would then propagate into a
	// SettleJob as "no tax taken", silently undercharging).
	NetworkTaxRate() (float64, error)
	UpdateNetworkTaxRate(newRate float64) error

	// Insurance reserve. v1.0 tightening: InsuranceReserve now returns an
	// error for the same reason as NetworkTaxRate — chain-RPC failure should
	// surface, not look like an empty reserve.
	InsuranceReserve() (types.Gwei, error)
	PayoutFromReserve(to types.NodeID, amount types.Gwei, reason string) error
}
