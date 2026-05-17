// Package ledger implements the in-memory v0 economic engine for the p2p
// compute network: stake accounting, per-job escrow with graduated slashing,
// network + pool tax routing, and the insurance reserve.
//
// All state lives in process memory; nothing is persisted. Persistence,
// on-chain settlement, and payment channels are v1+ concerns. Likewise the
// adaptive tax control law belongs to the orchestrator (or a separate
// controller package) — this engine exposes only a setter and getter for
// the network tax rate.
//
// Concurrency: a single sync.RWMutex guards all state. Contention is not a
// v0 concern; fine-grained locking can be revisited if profiling justifies
// it. Every public method is safe for concurrent use.
//
// The exported type LedgerEngine satisfies the frozen interface
// github.com/sirus20x6/adamaton-core/p2p/iface.LedgerEngine; see
// docs/p2p-plan/01-contracts.md for the contract and
// docs/p2p-plan/part-2-ledger.md for the spec this implementation follows.
package ledger
