package zk

import (
	"errors"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
)

// PoseidonTree is the Poseidon-hashed counterpart of Tree (which
// uses keccak). It is the structure the audit accumulator (PR 4b-2)
// and the ZK circuit (PR 4b-3) operate over. Same fixed depth
// (TreeDepth = 20), same positional/append-only semantics, but the
// internal node hash + the empty-subtree ladder use Poseidon so the
// circuit's Merkle gadget can verify inclusion cheaply.
//
// Unlike the keccak Tree, leaves here are stored as raw field-
// element hashes (common.Hash holding a bn254 field element). The
// preimage (jobId, idComm, pass, severity) lives with the worker;
// the tree only needs the leaf hash to compute the root + proofs.
type PoseidonTree struct {
	leaves      []common.Hash
	emptyHashes [TreeDepth + 1]common.Hash
	depth       int
}

// NewPoseidonTree constructs an empty Poseidon Merkle tree of depth
// TreeDepth. The empty-subtree ladder is precomputed using
// Poseidon(0,0), Poseidon(that, that), … so empty slots have
// well-defined hashes matching the circuit's zero-leaf convention.
func NewPoseidonTree() (*PoseidonTree, error) {
	t := &PoseidonTree{
		leaves: []common.Hash{},
		depth:  TreeDepth,
	}
	// emptyHashes[0] = the zero leaf (field element 0). The circuit
	// uses 0 as the empty-leaf sentinel.
	t.emptyHashes[0] = common.Hash{}
	for i := 1; i <= TreeDepth; i++ {
		h, err := poseidonPair(t.emptyHashes[i-1], t.emptyHashes[i-1])
		if err != nil {
			return nil, fmt.Errorf("zk: precompute empty ladder: %w", err)
		}
		t.emptyHashes[i] = h
	}
	return t, nil
}

func (t *PoseidonTree) Depth() int    { return t.depth }
func (t *PoseidonTree) Size() int     { return len(t.leaves) }
func (t *PoseidonTree) Capacity() int { return 1 << t.depth }

// Insert appends a leaf hash. Unlike the keccak Tree we DON'T reject
// the zero hash here — the accumulator's empty slots ARE the zero
// field element, and a real Poseidon leaf is overwhelmingly unlikely
// to be zero (it would require a Poseidon preimage hashing to 0).
// Callers that want the zero-rejection invariant use the keccak Tree.
func (t *PoseidonTree) Insert(leaf common.Hash) error {
	if len(t.leaves) >= t.Capacity() {
		return fmt.Errorf("zk: poseidon tree full (%d leaves)", t.Capacity())
	}
	t.leaves = append(t.leaves, leaf)
	return nil
}

// Root computes the current Merkle root.
func (t *PoseidonTree) Root() (common.Hash, error) {
	if len(t.leaves) == 0 {
		return t.emptyHashes[t.depth], nil
	}
	layer := make([]common.Hash, len(t.leaves))
	copy(layer, t.leaves)
	for d := 0; d < t.depth; d++ {
		next := make([]common.Hash, (len(layer)+1)/2)
		for i := 0; i < len(next); i++ {
			l := layer[2*i]
			var r common.Hash
			if 2*i+1 < len(layer) {
				r = layer[2*i+1]
			} else {
				r = t.emptyHashes[d]
			}
			h, err := poseidonPair(l, r)
			if err != nil {
				return common.Hash{}, err
			}
			next[i] = h
		}
		layer = next
	}
	return layer[0], nil
}

// PoseidonMerkleProof is the inclusion proof for a leaf in a
// PoseidonTree. Same shape as the keccak MerkleProof but verified
// with the Poseidon pair hash.
type PoseidonMerkleProof struct {
	Leaf     common.Hash
	Index    uint32
	Path     [TreeDepth]common.Hash
	PathBits [TreeDepth]uint8
}

// MerkleProofAt builds an inclusion proof for the leaf at insertion
// index idx.
func (t *PoseidonTree) MerkleProofAt(idx uint32) (PoseidonMerkleProof, error) {
	if int(idx) >= len(t.leaves) {
		return PoseidonMerkleProof{}, ErrLeafNotFound
	}
	layer := make([]common.Hash, len(t.leaves))
	copy(layer, t.leaves)

	proof := PoseidonMerkleProof{Leaf: t.leaves[idx], Index: idx}
	pos := int(idx)
	for d := 0; d < t.depth; d++ {
		var sibling common.Hash
		if pos%2 == 0 {
			if pos+1 < len(layer) {
				sibling = layer[pos+1]
			} else {
				sibling = t.emptyHashes[d]
			}
			proof.PathBits[d] = 0
		} else {
			sibling = layer[pos-1]
			proof.PathBits[d] = 1
		}
		proof.Path[d] = sibling

		next := make([]common.Hash, (len(layer)+1)/2)
		for i := 0; i < len(next); i++ {
			l := layer[2*i]
			var r common.Hash
			if 2*i+1 < len(layer) {
				r = layer[2*i+1]
			} else {
				r = t.emptyHashes[d]
			}
			h, err := poseidonPair(l, r)
			if err != nil {
				return PoseidonMerkleProof{}, err
			}
			next[i] = h
		}
		layer = next
		pos /= 2
	}
	return proof, nil
}

// VerifyPoseidonMerkleProof confirms the proof opens against root.
// Mirrors the circuit's Merkle gadget with the Poseidon pair hash.
func VerifyPoseidonMerkleProof(proof PoseidonMerkleProof, root common.Hash) (bool, error) {
	h := proof.Leaf
	for i := 0; i < TreeDepth; i++ {
		var err error
		if proof.PathBits[i] == 0 {
			h, err = poseidonPair(h, proof.Path[i])
		} else {
			h, err = poseidonPair(proof.Path[i], h)
		}
		if err != nil {
			return false, err
		}
	}
	return h == root, nil
}

// ensure ErrLeafNotFound (defined in tree.go) is referenced so a
// future refactor that moves it doesn't silently break this file.
var _ = errors.Is
