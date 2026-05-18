package zk

import (
	"errors"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Tree is a fixed-depth sparse Merkle tree of audit-outcome leaves.
// Internal hash: keccak256(left ++ right). Empty slots use the
// "zero" leaf — a leaf with all-zero fields, hashed up the tree
// once at startup so empty subtrees have well-defined hashes.
//
// Workers maintain one Tree per identity token. After each new
// audit they Insert() the matching Leaf, call Root() to get the
// updated commitment, and (periodically) publish that root via
// Registry.setCommitmentRoot.
//
// Append-only by design: leaves are positioned by insertion order,
// not by jobId. This simplifies the circuit (the proof opens at a
// known position) and matches the zkSync v2 / Tornado pattern. If
// a worker wants to remove a leaf (e.g. a verifier was found to
// have signed maliciously), they regenerate the tree without it
// and bump the root.
type Tree struct {
	leaves []Leaf
	// emptyHashes[i] is the hash of an all-zero subtree of depth i
	// (i.e. emptyHashes[0] is the zero leaf hash, emptyHashes[1] is
	// keccak(emptyHashes[0] ++ emptyHashes[0]), etc.).
	emptyHashes [TreeDepth + 1]common.Hash
	depth       int
}

// NewTree constructs an empty tree of depth TreeDepth. Pre-computes
// the emptyHashes ladder once so subsequent Root() calls are
// O(TreeDepth) regardless of the leaf count.
func NewTree() *Tree {
	t := &Tree{
		leaves: []Leaf{},
		depth:  TreeDepth,
	}
	// emptyHashes[0] is the "zero leaf" — the leaf hash for an
	// outcome with all-zero fields. NOT common.Hash{} (which would
	// be the hash slot's zero value) because the leaf hash itself
	// is keccak256(abi.encode(0, false, 0, keccak256(empty bytes))).
	t.emptyHashes[0] = ComputeLeafHash([32]byte{}, false, 0, nil)
	for i := 1; i <= TreeDepth; i++ {
		t.emptyHashes[i] = hashPair(t.emptyHashes[i-1], t.emptyHashes[i-1])
	}
	return t
}

// Depth returns the configured tree depth (constant).
func (t *Tree) Depth() int { return t.depth }

// Size returns the number of inserted leaves.
func (t *Tree) Size() int { return len(t.leaves) }

// Capacity returns the maximum number of leaves this tree can hold.
func (t *Tree) Capacity() int { return 1 << t.depth }

// Insert appends a leaf to the tree. Reverts the insertion if the
// leaf's hash is the zero sentinel (a worker including a pre-
// Phase-8.3 outcome would mistakenly conflate it with the empty
// slot — refuse to make that error possible).
func (t *Tree) Insert(l Leaf) error {
	if l.IsZero() {
		return errors.New("zk: refusing to insert a zero-hash leaf (pre-Phase-8.3 outcome?)")
	}
	if len(t.leaves) >= t.Capacity() {
		return fmt.Errorf("zk: tree full (%d leaves)", t.Capacity())
	}
	t.leaves = append(t.leaves, l)
	return nil
}

// InsertHash appends a leaf identified only by its hash. Used by
// the rebuild flow, which reads precomputed leafHashes from
// audit-monitor and doesn't need the preimage to compute the root.
// The preimage (jobId, pass, severityBps, sigs) is required later
// for ZK proving (PR 5); workers keep it in their local keystore
// or re-fetch from chain calldata at proving time.
func (t *Tree) InsertHash(h common.Hash) error {
	if h == (common.Hash{}) {
		return errors.New("zk: refusing to insert a zero-hash leaf")
	}
	if len(t.leaves) >= t.Capacity() {
		return fmt.Errorf("zk: tree full (%d leaves)", t.Capacity())
	}
	t.leaves = append(t.leaves, Leaf{Hash: h})
	return nil
}

// Root computes the tree's current Merkle root. O(N + depth) per
// call — workers update lazily and don't re-root on every leaf.
// A persistent incremental Merkle tree would be faster; v1.2's
// workload doesn't justify the complexity.
func (t *Tree) Root() common.Hash {
	if len(t.leaves) == 0 {
		return t.emptyHashes[t.depth]
	}
	// Build layer 0 = leaf hashes padded with the empty leaf to a
	// power of two at the bottom of the tree (so the layers line
	// up against emptyHashes).
	layer := make([]common.Hash, len(t.leaves))
	for i, l := range t.leaves {
		layer[i] = l.Hash
	}
	for d := 0; d < t.depth; d++ {
		next := make([]common.Hash, (len(layer)+1)/2)
		for i := 0; i < len(next); i++ {
			var l, r common.Hash
			l = layer[2*i]
			if 2*i+1 < len(layer) {
				r = layer[2*i+1]
			} else {
				r = t.emptyHashes[d]
			}
			next[i] = hashPair(l, r)
		}
		layer = next
	}
	return layer[0]
}

// MerkleProof returns the inclusion proof for the leaf at the
// given insertion index. Path is the sibling hash at each level
// (level 0 = leaf-pair sibling); PathBits[i] is 0 if the leaf is
// the left child at level i, 1 if right.
//
// Verification check (matches the on-chain / circuit gadget):
//
//	h = leaf.Hash
//	for i := 0; i < depth; i++ {
//	    if PathBits[i] == 0 {
//	        h = keccak(h ++ Path[i])
//	    } else {
//	        h = keccak(Path[i] ++ h)
//	    }
//	}
//	require(h == root)
type MerkleProof struct {
	Leaf     Leaf
	Index    uint32
	Path     [TreeDepth]common.Hash
	PathBits [TreeDepth]uint8
}

// MerkleProofAt builds an inclusion proof for the leaf at insertion
// index `idx`. Returns ErrLeafNotFound if `idx` is out of range.
var ErrLeafNotFound = errors.New("zk: leaf index out of range")

func (t *Tree) MerkleProofAt(idx uint32) (MerkleProof, error) {
	if int(idx) >= len(t.leaves) {
		return MerkleProof{}, ErrLeafNotFound
	}

	// Build layer 0 again — for v1.2 leaf counts this is cheap.
	// Future workers with thousands of audits can swap in a
	// persistent incremental Merkle tree.
	layer := make([]common.Hash, len(t.leaves))
	for i, l := range t.leaves {
		layer[i] = l.Hash
	}

	proof := MerkleProof{
		Leaf:  t.leaves[idx],
		Index: idx,
	}
	pos := int(idx)
	for d := 0; d < t.depth; d++ {
		var sibling common.Hash
		if pos%2 == 0 {
			// We're the left child; sibling is to the right.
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

		// Build next layer.
		next := make([]common.Hash, (len(layer)+1)/2)
		for i := 0; i < len(next); i++ {
			var l, r common.Hash
			l = layer[2*i]
			if 2*i+1 < len(layer) {
				r = layer[2*i+1]
			} else {
				r = t.emptyHashes[d]
			}
			next[i] = hashPair(l, r)
		}
		layer = next
		pos /= 2
	}
	return proof, nil
}

// VerifyMerkleProof confirms the proof opens against root. Pure
// function; mirrors the on-chain verification path (and the
// circuit's MerkleProof gadget for keccak).
func VerifyMerkleProof(proof MerkleProof, root common.Hash) bool {
	h := proof.Leaf.Hash
	for i := 0; i < TreeDepth; i++ {
		if proof.PathBits[i] == 0 {
			h = hashPair(h, proof.Path[i])
		} else {
			h = hashPair(proof.Path[i], h)
		}
	}
	return h == root
}

// hashPair is the tree's internal hash. Pure function so tests can
// assert against vectors.
func hashPair(left, right common.Hash) common.Hash {
	buf := make([]byte, 64)
	copy(buf[:32], left[:])
	copy(buf[32:], right[:])
	return common.BytesToHash(crypto.Keccak256(buf))
}
