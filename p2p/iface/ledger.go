package iface

import "github.com/sirus20x6/adamaton-core/p2p/types"

type LedgerEngine interface {
	// Stake management
	DepositStake(node types.NodeID, amount types.Gwei) error
	WithdrawStake(node types.NodeID, amount types.Gwei) error
	GetStake(node types.NodeID) (types.Stake, error)

	// Per-job escrow
	LockForJob(node types.NodeID, jobID types.JobID, amount types.Gwei) error
	// ReleaseFromJob returns (slashed, returnedToWorker, error).
	// slashFraction == 0 means clean release; == 1 means full slash.
	ReleaseFromJob(jobID types.JobID, slashFraction float64) (slashed, returned types.Gwei, err error)

	// Settlement of paid work after clean release
	SettleJob(jobID types.JobID, worker types.NodeID, value types.Gwei,
		networkTaxRate, poolTaxRate float64) (paid types.Gwei, err error)

	// Network tax accounting
	NetworkTaxRate() float64
	UpdateNetworkTaxRate(newRate float64) error

	// Insurance reserve
	InsuranceReserve() types.Gwei
	PayoutFromReserve(to types.NodeID, amount types.Gwei, reason string) error
}
