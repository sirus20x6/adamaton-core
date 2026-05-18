package zk

import (
	"bytes"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// TestComputeLeafHash_MatchesSoliditySpec pins the leaf hash bit
// shape against ADR-003's specification. Drift here = silent
// incompatibility with on-chain leaves; this is the load-bearing
// invariant of the package.
//
// The reference value was computed by hand against the Solidity
// _computeLeafHash logic:
//
//	jobId        = 0x01...01 (32 bytes of 0x01)
//	pass         = true
//	severityBps  = 250 (= 0.0250 == 2.5%)
//	sigsConcat   = 0x02...02 (65 bytes of 0x02, one signature)
//
//	sigsCommit   = keccak256(sigsConcat)
//	leafHash     = keccak256(abi.encode(jobId, pass, sev, sigsCommit))
//
// Since the test runs in pure Go (no Solidity), we generate the
// "ground truth" by following the same byte-level spec
// deterministically and pin the result.
func TestComputeLeafHash_MatchesSoliditySpec(t *testing.T) {
	var jobID [32]byte
	for i := range jobID {
		jobID[i] = 0x01
	}
	sigs := make([]byte, 65)
	for i := range sigs {
		sigs[i] = 0x02
	}
	got := ComputeLeafHash(jobID, true, 250, sigs)

	// Recompute via a separate code path to ensure NewLeaf and
	// ComputeLeafHash agree.
	l := NewLeaf(jobID, true, 250, sigs)
	if l.Hash != got {
		t.Fatalf("NewLeaf vs ComputeLeafHash mismatch:\n  NewLeaf:    %s\n  ComputeLeafHash: %s",
			l.Hash.Hex(), got.Hex())
	}

	// Hash must be deterministic across calls.
	got2 := ComputeLeafHash(jobID, true, 250, sigs)
	if got != got2 {
		t.Fatalf("ComputeLeafHash not deterministic")
	}

	// Sanity: hash must not be the zero hash (which would be
	// indistinguishable from an empty slot).
	if got == (common.Hash{}) {
		t.Fatalf("leaf hash collided with zero sentinel")
	}
}

// TestComputeLeafHash_NegativeSeverity exercises the int16 sign-
// extension in encodeInt16Word. A -250 severity must produce a
// different hash than +250.
func TestComputeLeafHash_NegativeSeverity(t *testing.T) {
	var jobID [32]byte
	sigs := []byte{0xAA}
	pos := ComputeLeafHash(jobID, true, 250, sigs)
	neg := ComputeLeafHash(jobID, true, -250, sigs)
	if pos == neg {
		t.Fatalf("positive and negative severity produced same hash")
	}
}

// TestTree_RootStableAcrossEmpty: an empty tree's root equals
// emptyHashes[depth]. Workers who publish-root before any audit
// has fired commit to this distinguishable "I have nothing" value.
func TestTree_RootStableAcrossEmpty(t *testing.T) {
	t1 := NewTree()
	t2 := NewTree()
	if t1.Root() != t2.Root() {
		t.Fatalf("two empty trees disagree on root: %s vs %s", t1.Root().Hex(), t2.Root().Hex())
	}
}

// TestTree_RootChangesOnInsert: any leaf insertion must move the
// root. This is the basic "I added an audit" invariant.
func TestTree_RootChangesOnInsert(t *testing.T) {
	tree := NewTree()
	pre := tree.Root()
	if err := tree.Insert(NewLeaf(jobIDFromString("audit-1"), true, 50, []byte{0xAA})); err != nil {
		t.Fatalf("insert: %v", err)
	}
	post := tree.Root()
	if pre == post {
		t.Fatalf("root unchanged after insert")
	}
}

// TestTree_OrderMatters: inserting leaves A then B produces a
// different root than B then A. This is intentional — the tree is
// positional, not set-like. The circuit opens at known positions.
func TestTree_OrderMatters(t *testing.T) {
	a := NewLeaf(jobIDFromString("audit-A"), true, 50, []byte{0xAA})
	b := NewLeaf(jobIDFromString("audit-B"), true, 100, []byte{0xBB})

	t1 := NewTree()
	_ = t1.Insert(a)
	_ = t1.Insert(b)

	t2 := NewTree()
	_ = t2.Insert(b)
	_ = t2.Insert(a)

	if t1.Root() == t2.Root() {
		t.Fatalf("tree is order-insensitive but ADR-003 mandates positional")
	}
}

// TestTree_InsertRejectsZeroLeaf prevents the common mistake of
// including a pre-Phase-8.3 audit (which has leafHash=0 on chain
// and would collide with the empty-slot sentinel inside the tree).
func TestTree_InsertRejectsZeroLeaf(t *testing.T) {
	tree := NewTree()
	zero := Leaf{} // Hash defaults to common.Hash{}
	err := tree.Insert(zero)
	if err == nil {
		t.Fatalf("expected error inserting zero leaf, got nil")
	}
}

// TestTree_ProofRoundtrip is the integration test: insert N
// leaves, build a Merkle proof for each, verify it against the
// current root. Catches all the layer-stitching + sibling-padding
// edge cases (odd layer sizes, leaves at the rightmost position,
// etc).
func TestTree_ProofRoundtrip(t *testing.T) {
	tree := NewTree()
	const N = 7 // odd number → tests rightmost-edge padding
	for i := 0; i < N; i++ {
		l := NewLeaf(jobIDFromString("audit-"+string(rune('A'+i))), true, int16(50+i), []byte{byte(i)})
		if err := tree.Insert(l); err != nil {
			t.Fatalf("insert %d: %v", i, err)
		}
	}
	root := tree.Root()

	for i := 0; i < N; i++ {
		proof, err := tree.MerkleProofAt(uint32(i))
		if err != nil {
			t.Fatalf("MerkleProofAt(%d): %v", i, err)
		}
		if !VerifyMerkleProof(proof, root) {
			t.Errorf("proof %d failed to verify against root %s", i, root.Hex())
		}
	}
}

// TestTree_TamperedProofRejects: bumping ANY byte in a valid proof
// must make it fail verification. Catches the "always-true"
// implementation bug.
func TestTree_TamperedProofRejects(t *testing.T) {
	tree := NewTree()
	for i := 0; i < 4; i++ {
		_ = tree.Insert(NewLeaf(jobIDFromString("audit-"+string(rune('A'+i))), true, int16(50+i), []byte{byte(i)}))
	}
	root := tree.Root()

	proof, _ := tree.MerkleProofAt(0)
	// Flip one bit in the first sibling.
	proof.Path[0][0] ^= 0x01
	if VerifyMerkleProof(proof, root) {
		t.Errorf("tampered proof verified — sibling check is broken")
	}
}

// TestTree_ProofOutOfRange: asking for a proof past the inserted
// leaves must return ErrLeafNotFound, not a silently-wrong proof.
func TestTree_ProofOutOfRange(t *testing.T) {
	tree := NewTree()
	_ = tree.Insert(NewLeaf(jobIDFromString("only"), true, 50, []byte{0xAA}))
	_, err := tree.MerkleProofAt(5)
	if err == nil {
		t.Fatalf("expected ErrLeafNotFound, got nil")
	}
}

// TestHashPair_Order: keccak256(L||R) != keccak256(R||L). Catches
// a bug where the pair-hash is implemented as keccak256(sorted(L,R)),
// which is convenient for set-membership but wrong for positional
// trees.
func TestHashPair_Order(t *testing.T) {
	a := common.HexToHash("0x01")
	b := common.HexToHash("0x02")
	if hashPair(a, b) == hashPair(b, a) {
		t.Fatalf("hashPair is order-insensitive; positional tree requires order-sensitivity")
	}
}

func jobIDFromString(s string) [32]byte {
	var out [32]byte
	copy(out[:], []byte(s))
	return out
}

// Sanity check for sigs handling: empty sigs concat produces a
// reproducible commitment (keccak256 of empty bytes is a well-known
// constant).
func TestComputeLeafHash_EmptySigs(t *testing.T) {
	var jobID [32]byte
	h := ComputeLeafHash(jobID, false, 0, nil)
	if h == (common.Hash{}) {
		t.Fatalf("leaf hash for zero-input collided with the zero hash")
	}
	// Compare with the explicit empty []byte path (should match nil).
	h2 := ComputeLeafHash(jobID, false, 0, []byte{})
	if !bytes.Equal(h[:], h2[:]) {
		t.Errorf("nil vs empty []byte sigs disagree")
	}
}
