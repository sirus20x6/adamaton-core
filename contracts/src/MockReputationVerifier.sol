// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {IReputationVerifier} from "./interfaces/IReputationVerifier.sol";

/// @title MockReputationVerifier
/// @notice Test-only IReputationVerifier that returns true whenever
///         the public-input shape is well-formed (proof bytes
///         non-empty, commitmentRoot non-zero, minPasses ≥ 1,
///         maxSeverityBps ≤ 10000). NO ACTUAL CRYPTOGRAPHIC CHECK.
/// @dev    Lets Phase 8.3 PR 6 (orchestrator ZKReputationMode
///         integration) be developed + tested while the real
///         circom-derived verifier is still in the setup-ceremony
///         pipeline (PR 4b). DO NOT DEPLOY TO MAINNET. The mock
///         accepts any non-empty proof bytes; a real verifier
///         performs the bn254 pairing check.
///
///         The interface match is strict — when PR 4b lands the
///         generated Verifier.sol gets wrapped to match the SAME
///         signature, and consumers swap the deployed address
///         without recompilation.
contract MockReputationVerifier is IReputationVerifier {
    /// @notice keccak256 of the verification-key bytes for the
    ///         REAL Groth16 verifier this mock impersonates. Until
    ///         PR 4b runs the setup ceremony, this is the all-zero
    ///         hash — distinguishable from any real key.
    bytes32 public constant override verificationKeyHash = bytes32(0);

    /// @notice Bound on the worst-case "valid" predicate shape.
    ///         Mirrors the circuit's constraints — proofs requiring
    ///         severity > 10000 bps are nonsense and rejected
    ///         even by the mock so test data stays sane.
    uint16 internal constant MAX_SEVERITY_BPS = 10_000;

    error MockProofMalformed();

    function verify(
        bytes calldata proof,
        bytes32 accumulatorRoot,
        uint8 minAuditedPasses,
        uint16 maxSeverityBps,
        bytes32 /* contextHash */,
        bytes32 nullifierHash
    ) external pure returns (bool ok) {
        // Shape-only checks. A real verifier would invoke a
        // bn254 pairing precompile here and reject on a bad proof.
        if (proof.length == 0) revert MockProofMalformed();
        if (accumulatorRoot == bytes32(0)) revert MockProofMalformed();
        if (minAuditedPasses == 0) revert MockProofMalformed();
        if (maxSeverityBps > MAX_SEVERITY_BPS) revert MockProofMalformed();
        if (nullifierHash == bytes32(0)) revert MockProofMalformed();
        return true;
    }
}
