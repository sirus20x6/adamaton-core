// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

/// @title IPoseidonT3 — 2-input Poseidon over bn254.
/// @notice The circomlibjs-generated Poseidon hash contract for a
///         3-element state (2 inputs). Used by the Phase 8.3 audit
///         accumulator for Merkle pair hashing, by the identity
///         commitment Poseidon(idSecret, idTrapdoor), and by the
///         nullifier Poseidon(idSecret, contextHash).
/// @dev    The implementation is NOT hand-written Solidity — it is
///         the EVM bytecode emitted by
///         circomlibjs.poseidonContract.createCode(2), committed at
///         contracts/zk/poseidon_t3.bin and deployed via CREATE.
///         The interface below matches its generated ABI. See
///         contracts/zk/README.md for regeneration. Output matches
///         go-iden3-crypto/poseidon + the circom circuit
///         bit-for-bit (pinned by PoseidonParity.t.sol +
///         p2p/reputation/zk/poseidon_test.go against the iden3
///         vector poseidon([1,2]) =
///         7853200120776062878684798364095072458815029376092732009249414926327459813530).
interface IPoseidonT3 {
    function poseidon(uint256[2] calldata input) external pure returns (uint256);
}

/// @title IPoseidonT5 — 4-input Poseidon over bn254.
/// @notice 5-element-state Poseidon (4 inputs). Used for the Phase
///         8.3 leaf hash Poseidon(jobId, idComm, pass, severityBps).
/// @dev    Bytecode at contracts/zk/poseidon_t5.bin from
///         circomlibjs.poseidonContract.createCode(4).
interface IPoseidonT5 {
    function poseidon(uint256[4] calldata input) external pure returns (uint256);
}
