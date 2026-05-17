// Package iface declares the engine interfaces implemented by the p2p
// packages (ledger, audit, federation). Engines touch each other only via
// these signatures.
//
// Bootstrap note: this file is a verbatim copy of the interface declaration
// in docs/p2p-plan/01-contracts.md. Part 1 owns the canonical version.
// When Part 1's branch lands, this file will be replaced during rebase.
// Do not edit independently of the plan contract.
package iface

import "github.com/sirus20x6/adamaton-core/p2p/types"

// LedgerEngine is the economic engine — stake, escrow, slashing, tax
// accounting, and the insurance reserve.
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
