package iface

// ReputationVerifier is the Go-side abstraction over the on-chain
// IReputationVerifier interface. Phase 8.3 introduces this so the
// orchestrator's rep-check step can be tested + deployed against
// either the real Groth16 verifier or the MockReputationVerifier
// from contracts/src/MockReputationVerifier.sol without changing
// orchestrator code.
//
// See contracts/docs/ADR-003-zk-reputation.md for the full ZK
// reputation design. The on-chain interface lives at
// contracts/src/interfaces/IReputationVerifier.sol.
type ReputationVerifier interface {
	// Verify checks a Groth16 reputation proof. Returns nil on
	// successful verification, a non-nil error otherwise. The
	// orchestrator treats any error (RPC failure, malformed
	// proof, predicate failure) as a rep-check rejection.
	//
	// proof is the encoded Groth16 proof (snarkjs format for
	// the real verifier; any non-empty byte string for the
	// mock). The four other arguments are the public inputs
	// committed by the proof — these MUST match the values the
	// worker baked into the proof at proving time or the
	// underlying pairing check rejects.
	Verify(
		proof []byte,
		accumulatorRoot [32]byte,
		minAuditedPasses uint8,
		maxSeverityBps uint16,
		contextHash [32]byte,
		nullifierHash [32]byte,
	) error

	// VerificationKeyHash returns the fingerprint of the
	// verification key the underlying contract was deployed
	// with. Off-chain consumers pin against this so a
	// surreptitious verifier-contract swap (e.g. someone
	// repointing the orchestrator's verifier address to a
	// rogue impl) is detectable. The MockReputationVerifier
	// returns the all-zero hash; the real Groth16 verifier
	// returns keccak256 over the VK.
	VerificationKeyHash() ([32]byte, error)
}
