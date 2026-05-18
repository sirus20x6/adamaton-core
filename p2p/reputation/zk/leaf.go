package zk

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// TreeDepth is the fixed depth of the Merkle commitment tree. 2^20
// = 1,048,576 leaves; ADR-003 picks this as well past v1.x scale.
// Changing this is a chain-coupled migration (the circuit hard-
// codes it).
const TreeDepth = 20

// MaxLeavesPerProof is the upper bound on how many leaves a single
// ZK reputation proof can include. Larger N = longer proving time +
// bigger witness, no on-chain benefit beyond ~16 for v1.2 predicates.
// Frozen by ADR-003.
const MaxLeavesPerProof = 16

// Leaf is the off-chain representation of one audit-outcome leaf in
// a worker's commitment tree. The Hash field MUST equal what
// Audit.sol's _computeLeafHash emits for the same inputs — the
// circuit-side check opens against the on-chain emission, not this
// struct.
type Leaf struct {
	JobID       [32]byte
	Pass        bool
	SeverityBps int16
	// SigsConcat is the concatenation of all verifier signatures
	// (65 bytes each, no separators). The leaf commits to its
	// keccak hash so quorum doesn't change the leaf size.
	SigsConcat []byte
	// Hash is keccak256(abi.encode(jobId, pass, severityBps,
	// keccak256(SigsConcat))). Always recomputed on construction;
	// stored for cheap re-use during Merkle proof generation.
	Hash common.Hash
}

// NewLeaf computes the leaf hash for the given outcome. Mirrors
// Audit.sol's _computeLeafHash bit-for-bit; covered by a parity
// test in leaf_test.go.
//
// sigsConcat MUST be the concatenation of the on-chain verifier
// signatures in the SAME order they were submitted to postOutcome
// (the leaf hash is order-sensitive — a worker who orders
// differently produces a different leaf hash).
func NewLeaf(jobID [32]byte, pass bool, severityBps int16, sigsConcat []byte) Leaf {
	l := Leaf{
		JobID:       jobID,
		Pass:        pass,
		SeverityBps: severityBps,
		SigsConcat:  append([]byte(nil), sigsConcat...),
	}
	l.Hash = ComputeLeafHash(jobID, pass, severityBps, sigsConcat)
	return l
}

// ComputeLeafHash is the standalone hash function — callable
// without constructing a Leaf when you just need the bytes (e.g.
// verifying the on-chain emission matches a recomputed value).
//
// Matches Audit.sol exactly:
//
//	leafHash = keccak256(abi.encode(
//	    jobId,
//	    pass,
//	    severityBps,
//	    keccak256(abi.encodePacked(sigs concat))
//	))
//
// where abi.encode pads each field to 32 bytes and the
// abi.encodePacked sigs concat is the raw byte stream.
func ComputeLeafHash(jobID [32]byte, pass bool, severityBps int16, sigsConcat []byte) common.Hash {
	sigsCommit := crypto.Keccak256(sigsConcat)
	// abi.encode layout:
	//   slot 0: jobId (32 bytes)
	//   slot 1: pass  (right-padded uint256, 1/0)
	//   slot 2: severityBps (sign-extended to int256)
	//   slot 3: sigsCommit (bytes32)
	buf := make([]byte, 0, 4*32)
	buf = append(buf, jobID[:]...)
	buf = append(buf, encodeBoolWord(pass)...)
	buf = append(buf, encodeInt16Word(severityBps)...)
	buf = append(buf, sigsCommit...)
	return common.BytesToHash(crypto.Keccak256(buf))
}

// encodeBoolWord matches Solidity's abi.encode(bool): a 32-byte
// big-endian word with value 1 (true) or 0 (false).
func encodeBoolWord(b bool) []byte {
	out := make([]byte, 32)
	if b {
		out[31] = 1
	}
	return out
}

// encodeInt16Word matches Solidity's abi.encode(int16): a 32-byte
// big-endian word with sign-extension. Negative values get 0xFF
// padding in the high bytes; positive values get 0x00 padding.
func encodeInt16Word(v int16) []byte {
	out := make([]byte, 32)
	// Sign-extend to 256 bits. For v < 0 the high 30 bytes are 0xFF.
	if v < 0 {
		for i := 0; i < 30; i++ {
			out[i] = 0xff
		}
	}
	// Big-endian write of the low 2 bytes.
	out[30] = byte(uint16(v) >> 8)
	out[31] = byte(uint16(v))
	return out
}

// IsZero reports whether the leaf hash is the all-zero sentinel.
// Outcomes posted BEFORE the Phase 8.3 Audit upgrade carry a zero
// leafHash; workers must NOT include them in their tree (the leaf
// would collide with empty tree slots).
func (l Leaf) IsZero() bool {
	return l.Hash == (common.Hash{})
}

// String renders the leaf as a one-line summary for logs.
func (l Leaf) String() string {
	pass := "fail"
	if l.Pass {
		pass = "pass"
	}
	return fmt.Sprintf("Leaf{job=%x… %s sev=%d hash=%s}",
		l.JobID[:4], pass, l.SeverityBps, l.Hash.Hex())
}
