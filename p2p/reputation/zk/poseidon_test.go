package zk

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/iden3/go-iden3-crypto/poseidon"
)

// TestPoseidon_CanonicalVectors pins the library against the
// well-known iden3 Poseidon test vectors. If go-iden3-crypto ever
// changes its constants (a hard fork of the hash) this catches it —
// the on-chain Solidity Poseidon + the circom circuit MUST agree
// with these exact values.
func TestPoseidon_CanonicalVectors(t *testing.T) {
	h2, err := poseidon.Hash([]*big.Int{big.NewInt(1), big.NewInt(2)})
	if err != nil {
		t.Fatalf("hash([1,2]): %v", err)
	}
	want2 := "7853200120776062878684798364095072458815029376092732009249414926327459813530"
	if h2.String() != want2 {
		t.Errorf("poseidon([1,2]):\n got %s\nwant %s", h2.String(), want2)
	}

	h1, err := poseidon.Hash([]*big.Int{big.NewInt(1)})
	if err != nil {
		t.Fatalf("hash([1]): %v", err)
	}
	want1 := "18586133768512220936620570745912940619677854269274689475585506675881198879027"
	if h1.String() != want1 {
		t.Errorf("poseidon([1]):\n got %s\nwant %s", h1.String(), want1)
	}
}

// TestPoseidonLeaf_Deterministic + distinguishable across inputs.
func TestPoseidonLeaf_Deterministic(t *testing.T) {
	var jobID [32]byte
	jobID[0] = 0xAB
	idComm := big.NewInt(12345)

	a, err := PoseidonLeaf(jobID, idComm, true, 250)
	if err != nil {
		t.Fatalf("PoseidonLeaf: %v", err)
	}
	b, err := PoseidonLeaf(jobID, idComm, true, 250)
	if err != nil {
		t.Fatalf("PoseidonLeaf: %v", err)
	}
	if a != b {
		t.Fatalf("PoseidonLeaf not deterministic")
	}

	// Different pass → different leaf.
	c, _ := PoseidonLeaf(jobID, idComm, false, 250)
	if a == c {
		t.Errorf("pass flag did not affect leaf hash")
	}
	// Different severity → different leaf.
	d, _ := PoseidonLeaf(jobID, idComm, true, 251)
	if a == d {
		t.Errorf("severity did not affect leaf hash")
	}
	// Different idComm → different leaf.
	e, _ := PoseidonLeaf(jobID, big.NewInt(99999), true, 250)
	if a == e {
		t.Errorf("idComm did not affect leaf hash")
	}
}

// TestPoseidonIdentityCommitment_Deterministic + binds both fields.
func TestPoseidonIdentityCommitment(t *testing.T) {
	idComm1, err := PoseidonIdentityCommitment(big.NewInt(1), big.NewInt(2))
	if err != nil {
		t.Fatalf("idComm: %v", err)
	}
	// idComm = Poseidon(idSecret, idTrapdoor) must equal the raw
	// 2-input Poseidon of those fields (Semaphore convention).
	want, _ := poseidon.Hash([]*big.Int{big.NewInt(1), big.NewInt(2)})
	if idComm1.Cmp(want) != 0 {
		t.Errorf("idComm != Poseidon(secret, trapdoor)")
	}
	// Swapping secret/trapdoor changes the commitment.
	idComm2, _ := PoseidonIdentityCommitment(big.NewInt(2), big.NewInt(1))
	if idComm1.Cmp(idComm2) == 0 {
		t.Errorf("idComm is symmetric in (secret, trapdoor) — should not be")
	}
}

// TestPoseidonNullifier binds idSecret + contextHash.
func TestPoseidonNullifier(t *testing.T) {
	var ctxA, ctxB [32]byte
	ctxA[0] = 0x01
	ctxB[0] = 0x02
	secret := big.NewInt(777)

	nA, err := PoseidonNullifier(secret, ctxA)
	if err != nil {
		t.Fatalf("nullifier: %v", err)
	}
	nB, _ := PoseidonNullifier(secret, ctxB)
	if nA == nB {
		t.Errorf("nullifier did not bind contextHash — replay guard broken")
	}
	// Different secret → different nullifier even for same context.
	nC, _ := PoseidonNullifier(big.NewInt(888), ctxA)
	if nA == nC {
		t.Errorf("nullifier did not bind idSecret")
	}
}

// TestPoseidonTree_ProofRoundtrip: insert N leaves, verify each
// inclusion proof against the root. Mirrors the keccak tree test
// but exercises the Poseidon pair hash + empty-ladder.
func TestPoseidonTree_ProofRoundtrip(t *testing.T) {
	tree, err := NewPoseidonTree()
	if err != nil {
		t.Fatalf("NewPoseidonTree: %v", err)
	}
	const N = 6
	idComm := big.NewInt(0xBEEF)
	for i := 0; i < N; i++ {
		var jobID [32]byte
		jobID[0] = byte(i + 1)
		leaf, err := PoseidonLeaf(jobID, idComm, true, uint16(10+i))
		if err != nil {
			t.Fatalf("leaf %d: %v", i, err)
		}
		if err := tree.Insert(leaf); err != nil {
			t.Fatalf("insert %d: %v", i, err)
		}
	}
	root, err := tree.Root()
	if err != nil {
		t.Fatalf("root: %v", err)
	}
	for i := 0; i < N; i++ {
		proof, err := tree.MerkleProofAt(uint32(i))
		if err != nil {
			t.Fatalf("proof %d: %v", i, err)
		}
		ok, err := VerifyPoseidonMerkleProof(proof, root)
		if err != nil {
			t.Fatalf("verify %d: %v", i, err)
		}
		if !ok {
			t.Errorf("proof %d failed to verify against root %s", i, root.Hex())
		}
	}
}

// TestPoseidonTree_TamperedProofRejects: a flipped sibling must fail.
func TestPoseidonTree_TamperedProofRejects(t *testing.T) {
	tree, _ := NewPoseidonTree()
	idComm := big.NewInt(1)
	for i := 0; i < 3; i++ {
		var jobID [32]byte
		jobID[0] = byte(i + 1)
		leaf, _ := PoseidonLeaf(jobID, idComm, true, uint16(i))
		_ = tree.Insert(leaf)
	}
	root, _ := tree.Root()
	proof, _ := tree.MerkleProofAt(0)
	proof.Path[0][0] ^= 0x01
	ok, err := VerifyPoseidonMerkleProof(proof, root)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if ok {
		t.Errorf("tampered Poseidon proof verified — sibling check broken")
	}
}

// TestPoseidonTree_EmptyRootStable: two empty trees agree on root.
func TestPoseidonTree_EmptyRootStable(t *testing.T) {
	t1, _ := NewPoseidonTree()
	t2, _ := NewPoseidonTree()
	r1, _ := t1.Root()
	r2, _ := t2.Root()
	if r1 != r2 {
		t.Fatalf("empty Poseidon trees disagree: %s vs %s", r1.Hex(), r2.Hex())
	}
	// Empty root must NOT be the zero hash (it's Poseidon ladder of
	// zero leaves, a specific non-zero value).
	if r1 == (common.Hash{}) {
		t.Errorf("empty Poseidon root is the zero hash; expected non-zero ladder value")
	}
}
