// Package zk implements the off-chain side of Phase 8.3 ZK
// reputation: deterministic leaf hashing, a fixed-depth sparse
// Merkle tree, and a scanner that builds a worker's tree from a
// public audit-monitor feed.
//
// The on-chain side lives in contracts/src/Audit.sol (leafHash
// emitted on OutcomePosted) and contracts/src/interfaces/
// IReputationVerifier.sol. The circuit lands in a follow-up PR.
//
// See contracts/docs/ADR-003-zk-reputation.md for the full
// architectural picture. This package is the cryptographic +
// data-structure core that every off-chain consumer reuses:
//
//   - adamaton-wallet reputation rebuild — scans audit-monitor,
//     filters by worker, rebuilds the worker's tree, prints the
//     new root.
//   - adamaton-wallet reputation publish-root — pushes the new
//     root to Registry.setCommitmentRoot.
//   - adamaton-wallet reputation prove (future PR 5) — generates
//     a Groth16 proof of "I have ≥N passing leaves committed
//     under root R with sum-severity ≤ S".
//
// The package has no I/O dependencies beyond an HTTP fetch helper
// for the audit-monitor scan path. Cryptographic invariants:
//
//   - LeafHash matches Audit.sol's _computeLeafHash bit-for-bit:
//     keccak256(abi.encode(jobId, pass, severityBps,
//     keccak256(packed(sigs)))).
//   - Tree nodes use keccak256(left ++ right) — same hash a
//     circom MerkleProof gadget would emit if instantiated with
//     keccak. (If we switch to Poseidon for circuit-friendliness
//     in PR 4, the tree's internal hash flips at that point.)
//   - Tree depth fixed at 20 (1M leaves; see ADR-003).
//
// Threat model: this package handles public chain data + the
// worker's own commitment tree. The worker's spending/viewing
// keys for stealth payments (Phase 8.2) are NOT mixed in here —
// they live in p2p/stealth.
package zk
