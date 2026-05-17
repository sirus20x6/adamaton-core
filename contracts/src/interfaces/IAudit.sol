// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

/// @title IAudit
/// @notice Outcome posting + dispute window + finalize for the P2P compute
///         network. See Audit.sol for the canonical implementation.
/// @dev    Verifier nodes hold VERIFIER_ROLE and must produce ECDSA
///         signatures over a chain-bound digest of the outcome tuple.
///         finalize() routes settlement through Ledger and Federation in
///         a fixed call ordering. The challenge mechanism in v1.0 is a
///         flag-only safety brake; the dispute-arbitration path is v1.x.
interface IAudit {
    function postOutcome(
        bytes32 jobId,
        address worker,
        uint16 similarityBps,
        bool pass,
        int16 severityBps,
        address[] calldata verifiers,
        bytes[] calldata sigs
    ) external;

    function challengeOutcome(bytes32 jobId, bytes calldata proof) external;
    function finalize(bytes32 jobId) external;

    function updateLedger(address newLedger) external;
    function updateFederation(address newFed) external;
    function updateVerifierQuorum(uint8 newQuorum) external;
}
