package zk

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/iden3/go-iden3-crypto/poseidon"
)

// This file implements the Poseidon-over-bn254 hashing the ZK
// reputation circuit uses (ADR-003, revised 2026-05-19). It lives
// alongside the keccak helpers in leaf.go + tree.go: keccak remains
// the v1.2-transitional hash for the audit-monitor's `leaf_hash`
// field, while Poseidon is the circuit-friendly hash the actual
// proof system opens against.
//
// All field elements are bn254 scalar-field elements (modulus ~254
// bits). bytes32 values that don't fit in one field element are
// reduced mod the field order on the way in — the circuit does the
// same, so they agree. Callers that need exact bytes32 round-trips
// must split into two ≤128-bit halves themselves (the leaf inputs
// here are already field-sized or small ints, so no split needed).

// bn254Order is the bn254 scalar field modulus. Values are reduced
// mod this before hashing so Go + circom agree.
var bn254Order, _ = new(big.Int).SetString(
	"21888242871839275222246405745257275088548364400416034343698204186575808495617", 10)

// PoseidonLeaf computes the Phase 8.3 circuit leaf:
//
//	leaf = Poseidon(jobId, idComm, pass, severityBps)
//
// where each argument is interpreted as a bn254 field element.
// jobId is the 32-byte job id reduced mod the field order; idComm
// is the worker's Semaphore identity commitment (already a field
// element); pass is 1/0; severityBps is the non-negative severity
// (the circuit clamps negatives to 0, so callers must pass the
// clamped value).
//
// This is the leaf the audit accumulator stores (PR 4b-2) and the
// circuit opens against (PR 4b-3). It is DISTINCT from the keccak
// ComputeLeafHash in leaf.go — that one stays for the transitional
// audit-monitor field; this one is the cryptographic commitment.
func PoseidonLeaf(jobID [32]byte, idComm *big.Int, pass bool, severityBps uint16) (common.Hash, error) {
	if idComm == nil {
		return common.Hash{}, errors.New("zk: PoseidonLeaf nil idComm")
	}
	passField := big.NewInt(0)
	if pass {
		passField = big.NewInt(1)
	}
	inputs := []*big.Int{
		reduceField(new(big.Int).SetBytes(jobID[:])),
		reduceField(idComm),
		passField,
		big.NewInt(int64(severityBps)),
	}
	h, err := poseidon.Hash(inputs)
	if err != nil {
		return common.Hash{}, fmt.Errorf("zk: poseidon leaf: %w", err)
	}
	return common.BytesToHash(h.Bytes()), nil
}

// PoseidonIdentityCommitment computes the Semaphore-style identity
// commitment idComm = Poseidon(idSecret, idTrapdoor). Workers
// register this on their Registry identity token (PR 7); audit
// outcomes are attributed to it rather than the worker EOA so the
// public chain shows opaque commitments.
func PoseidonIdentityCommitment(idSecret, idTrapdoor *big.Int) (*big.Int, error) {
	if idSecret == nil || idTrapdoor == nil {
		return nil, errors.New("zk: nil identity component")
	}
	return poseidon.Hash([]*big.Int{reduceField(idSecret), reduceField(idTrapdoor)})
}

// PoseidonNullifier computes the proof nullifier nullifierHash =
// Poseidon(idSecret, contextHash). The verifier contract records
// spent nullifiers so a proof minted for one job (one contextHash)
// can't be replayed for another.
func PoseidonNullifier(idSecret *big.Int, contextHash [32]byte) (common.Hash, error) {
	if idSecret == nil {
		return common.Hash{}, errors.New("zk: nil idSecret")
	}
	h, err := poseidon.Hash([]*big.Int{
		reduceField(idSecret),
		reduceField(new(big.Int).SetBytes(contextHash[:])),
	})
	if err != nil {
		return common.Hash{}, fmt.Errorf("zk: poseidon nullifier: %w", err)
	}
	return common.BytesToHash(h.Bytes()), nil
}

// poseidonPair is the Poseidon Merkle pair hash: Poseidon(left,
// right). Used by PoseidonTree as the internal node hash, matching
// circomlib's binary-Merkle gadget.
func poseidonPair(left, right common.Hash) (common.Hash, error) {
	h, err := poseidon.Hash([]*big.Int{
		reduceField(new(big.Int).SetBytes(left[:])),
		reduceField(new(big.Int).SetBytes(right[:])),
	})
	if err != nil {
		return common.Hash{}, fmt.Errorf("zk: poseidon pair: %w", err)
	}
	return common.BytesToHash(h.Bytes()), nil
}

// reduceField reduces v mod the bn254 scalar field order. The
// circuit does the same implicitly (all values are field elements),
// so Go + circom agree on the hash inputs.
func reduceField(v *big.Int) *big.Int {
	return new(big.Int).Mod(v, bn254Order)
}
