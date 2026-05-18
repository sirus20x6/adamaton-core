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

	// LockForJob escrows both legs of the trade for `jobID`:
	//   - worker's stake (stake), drawn from worker.AvailableWei
	//   - publisher's gross payment (gross), drawn from publisher.AvailableWei
	// The contract holds both balances until settlement or slashing
	// consumes the lock record. SettleJob and ReleaseFromJob are mutually
	// exclusive — each consumes the lock; never both for the same job.
	LockForJob(worker, publisher types.NodeID, jobID types.JobID, stake, gross types.Gwei) error

	// ReleaseFromJob is the slash-path consumer of the lock record. It
	// splits the worker's stake by slashFraction (0..1): the slashed
	// portion routes to the insurance reserve, the rest returns to the
	// worker. The publisher's gross is refunded in full — no work was
	// paid for. Returns (slashed, returnedToWorker, error).
	ReleaseFromJob(jobID types.JobID, slashFraction float64) (slashed, returned types.Gwei, err error)

	// SettleJob is the clean-path consumer of the lock record. The
	// contract reads (worker, publisher, stake, gross) from the lock
	// itself; the iface only needs the poolTaxRate to know how the
	// gross splits between network tax (already on-chain), pool tax,
	// and the worker's net payout. Returns the worker's net wei paid.
	SettleJob(jobID types.JobID, poolTaxRate float64) (paid types.Gwei, err error)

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

	// CommitStealth (Phase 8.2 PR 5) — between LockForJob and the dispute
	// window closing, the orchestrator may commit a one-time stealth
	// recipient for the job. When the eventual SettleJob fires, the
	// on-chain ledger transparently routes payment to `stealthAddress`
	// and emits a StealthAnnouncer.Announce event so the worker's wallet
	// can detect + recover. ephemeralPubKey is the publisher's 33-byte
	// compressed secp256k1 ephemeral pubkey; metadata's first byte is
	// the view tag for ERC-5564 scheme 0x01.
	//
	// In-memory ledger implementations may treat this as a no-op or use
	// it to flag-track committed jobs for test assertions; only the
	// eth-backed engine performs the on-chain commit.
	CommitStealth(jobID types.JobID, stealthAddress []byte, schemeID uint8, ephemeralPubKey, metadata []byte) error
}
