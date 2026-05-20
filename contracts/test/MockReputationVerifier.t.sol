// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Test} from "forge-std/Test.sol";
import {MockReputationVerifier} from "../src/MockReputationVerifier.sol";

/// @dev Pin the mock's shape so PR 6 (orchestrator integration)
///      builds against a stable surface. The cryptographic
///      correctness of the real Groth16 verifier is out of scope
///      here — these tests only verify the IReputationVerifier
///      interface contract.
contract MockReputationVerifierTest is Test {
    MockReputationVerifier internal verifier;

    function setUp() public {
        verifier = new MockReputationVerifier();
    }

    function test_verify_acceptsWellFormedInputs() public view {
        bool ok = verifier.verify(
            hex"deadbeef",                          // proof: any non-empty
            bytes32(uint256(0x42)),                 // accumulatorRoot: non-zero
            3,                                      // minAuditedPasses: >= 1
            500,                                    // maxSeverityBps: <= 10000
            bytes32(uint256(0x99)),                 // contextHash: anything
            bytes32(uint256(0x55))                  // nullifierHash: non-zero
        );
        assertTrue(ok);
    }

    function test_verify_revertsOnEmptyProof() public {
        vm.expectRevert(MockReputationVerifier.MockProofMalformed.selector);
        verifier.verify(hex"", bytes32(uint256(0x42)), 1, 1, bytes32(0), bytes32(uint256(1)));
    }

    function test_verify_revertsOnZeroRoot() public {
        vm.expectRevert(MockReputationVerifier.MockProofMalformed.selector);
        verifier.verify(hex"01", bytes32(0), 1, 1, bytes32(0), bytes32(uint256(1)));
    }

    function test_verify_revertsOnZeroMinPasses() public {
        vm.expectRevert(MockReputationVerifier.MockProofMalformed.selector);
        verifier.verify(hex"01", bytes32(uint256(1)), 0, 1, bytes32(0), bytes32(uint256(1)));
    }

    function test_verify_revertsOnSeverityOverflow() public {
        vm.expectRevert(MockReputationVerifier.MockProofMalformed.selector);
        verifier.verify(hex"01", bytes32(uint256(1)), 1, 10_001, bytes32(0), bytes32(uint256(1)));
    }

    function test_verify_revertsOnZeroNullifier() public {
        vm.expectRevert(MockReputationVerifier.MockProofMalformed.selector);
        verifier.verify(hex"01", bytes32(uint256(1)), 1, 100, bytes32(0), bytes32(0));
    }

    function test_verificationKeyHash_isZero() public view {
        // The mock advertises bytes32(0) so consumers can detect
        // they're talking to the placeholder rather than the real
        // verifier (which will have a non-zero VK hash).
        assertEq(verifier.verificationKeyHash(), bytes32(0));
    }
}
