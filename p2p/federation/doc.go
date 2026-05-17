// Package federation implements the FederationEngine for the v0 p2p stack.
//
// The Federation is the trust/social engine: it owns the pool registry,
// reputation scoring, tier classification, pool endorsement, and the
// in-memory telemetry sink the network-leader observability layer reads
// from.
//
// All state is in-memory and reset on process restart. No persistence,
// no cross-engine reads — Federation talks only through its public
// interface (iface.FederationEngine). See docs/p2p-plan/part-4-federation.md
// and docs/p2p-plan/01-contracts.md for the full contract.
//
// Concurrency: Engine is safe for concurrent use. A single sync.RWMutex
// guards all internal state. Reads (GetPool, GetReputation, PoolOf, etc.)
// take a read lock; writes take a write lock.
package federation
