// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Test} from "forge-std/Test.sol";
import {ReputationVerifier} from "../src/ReputationVerifier.sol";

/// @notice Fixture-proof test for the production Groth16
///         ReputationVerifier. The proof + public signals are the
///         output of the real circuit (contracts/zk/reputation.circom)
///         witnessed against a known input (one included passing audit
///         leaf, idSecret=12345, idTrapdoor=67890, jobId=11111,
///         contextHash=999, severity=100) and proven against the
///         trusted-setup zkey. snarkjs verifies it off-chain; this
///         test asserts the on-chain wrapper agrees.
contract ReputationVerifierTest is Test {
    ReputationVerifier internal verifier;

    // ---- Fixture: snarkjs `zkey export soliditycalldata` ----
    uint256 internal constant PA0 =
        0x2003ac322567af1a4af58ed67a1e4662bbc4ded165bb95af0026398228570ce7;
    uint256 internal constant PA1 =
        0x07aa71fdef36f6f3c674116322092a98acdb426612ebdc25ddc710e27b1c4483;
    uint256 internal constant PB00 =
        0x283915ae81085ea3cca8a089e00348a6c53f67b6c12f09c3da97d68de4e455a0;
    uint256 internal constant PB01 =
        0x1b35d6a6a043ad7a04255f4f44d91cedb166ddc1e5236f49de5ce2be41e0d688;
    uint256 internal constant PB10 =
        0x00a240d52d978bdd234ea7b66c0d2f4acf16cf96addf21e10b7487058ff87dff;
    uint256 internal constant PB11 =
        0x041081c5de4990275d23202792b48f9ec6e4b2864c23bc1e92835eedb413e4f3;
    uint256 internal constant PC0 =
        0x0fd330b4fcb5ce3f77f99d1a3d7b8c563190c6620163b91c506b74ac78bc4925;
    uint256 internal constant PC1 =
        0x25305d9d3cc514ed257f8f05a65cf5c455995e541e35675f96c2e3198ff143f7;

    // ---- Fixture: public signals (circom main order) ----
    bytes32 internal constant ACCUMULATOR_ROOT =
        0x1ad0768cfa749a0e9358d90828c5a438190d631f10486c96dae04c94a9bf2018;
    uint8 internal constant MIN_PASSES = 1;
    uint16 internal constant MAX_SEVERITY_BPS = 10_000;
    bytes32 internal constant CONTEXT_HASH = bytes32(uint256(999));
    bytes32 internal constant NULLIFIER_HASH =
        0x1312dfee30e0640da0fe69e87c395bee999f0902c959afb521d3a07efbdbfabe;

    function setUp() public {
        verifier = new ReputationVerifier();
    }

    function _proofBytes() internal pure returns (bytes memory) {
        uint256[2] memory a = [PA0, PA1];
        uint256[2][2] memory b = [[PB00, PB01], [PB10, PB11]];
        uint256[2] memory c = [PC0, PC1];
        return abi.encode(a, b, c);
    }

    function test_ValidFixtureProofVerifies() public view {
        bool ok = verifier.verify(
            _proofBytes(),
            ACCUMULATOR_ROOT,
            MIN_PASSES,
            MAX_SEVERITY_BPS,
            CONTEXT_HASH,
            NULLIFIER_HASH
        );
        assertTrue(ok, "valid fixture proof must verify");
    }

    function test_WrongAccumulatorRootRejected() public view {
        bool ok = verifier.verify(
            _proofBytes(),
            bytes32(uint256(ACCUMULATOR_ROOT) ^ 1), // flip a bit
            MIN_PASSES,
            MAX_SEVERITY_BPS,
            CONTEXT_HASH,
            NULLIFIER_HASH
        );
        assertFalse(ok, "proof must not verify against a different root");
    }

    function test_WrongNullifierRejected() public view {
        bool ok = verifier.verify(
            _proofBytes(),
            ACCUMULATOR_ROOT,
            MIN_PASSES,
            MAX_SEVERITY_BPS,
            CONTEXT_HASH,
            bytes32(uint256(NULLIFIER_HASH) ^ 1)
        );
        assertFalse(ok, "proof must not verify with a tampered nullifier");
    }

    function test_TamperedProofPointRejected() public view {
        uint256[2] memory a = [PA0 ^ 1, PA1];
        uint256[2][2] memory b = [[PB00, PB01], [PB10, PB11]];
        uint256[2] memory c = [PC0, PC1];
        bool ok = verifier.verify(
            abi.encode(a, b, c),
            ACCUMULATOR_ROOT,
            MIN_PASSES,
            MAX_SEVERITY_BPS,
            CONTEXT_HASH,
            NULLIFIER_HASH
        );
        assertFalse(ok, "tampered proof point must not verify");
    }

    function test_MalformedProofReverts() public {
        vm.expectRevert(ReputationVerifier.ProofMalformed.selector);
        verifier.verify(
            hex"deadbeef",
            ACCUMULATOR_ROOT,
            MIN_PASSES,
            MAX_SEVERITY_BPS,
            CONTEXT_HASH,
            NULLIFIER_HASH
        );
    }

    function test_VerificationKeyHashIsStableAndNonZero() public view {
        bytes32 h = verifier.verificationKeyHash();
        assertTrue(h != bytes32(0), "real VK hash must be non-zero (mock is zero)");
        assertEq(h, verifier.verificationKeyHash(), "VK hash must be deterministic");
    }
}
