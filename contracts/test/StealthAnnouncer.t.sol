// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Test, Vm} from "forge-std/Test.sol";
import {StealthAnnouncer} from "../src/StealthAnnouncer.sol";
import {IStealthAnnouncer} from "../src/interfaces/IStealthAnnouncer.sol";

/// @title StealthAnnouncer tests
/// @notice Pure event-log behaviour; the contract has no state so the
///         test surface is small: one happy path, two revert paths,
///         and a multi-caller distinct-announcement assertion.
contract StealthAnnouncerTest is Test {
    StealthAnnouncer internal announcer;

    // Sample 33-byte compressed secp256k1 point. The leading 0x02
    // signifies even-Y; the remainder is the X coordinate. Not a
    // real keypair; the announcer doesn't verify validity.
    bytes internal constant SAMPLE_EPHEMERAL =
        hex"020102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20";

    address internal constant STEALTH_ADDR =
        0xCAfe00000000000000000000000000000000CAfe;

    function setUp() public {
        announcer = new StealthAnnouncer();
    }

    function test_announce_emitsEvent() public {
        bytes memory metadata = hex"7adeadbeef"; // first byte = view tag

        vm.recordLogs();
        announcer.announce(
            announcer.SCHEME_SECP256K1(),
            STEALTH_ADDR,
            SAMPLE_EPHEMERAL,
            metadata
        );

        Vm.Log[] memory logs = vm.getRecordedLogs();
        assertEq(logs.length, 1, "expected one Announce log");

        // topic0 == event sig hash; topics 1..3 are schemeId,
        // stealthAddress, caller (all indexed).
        bytes32 expectedSig = keccak256(
            "Announce(uint256,address,address,bytes,bytes)"
        );
        assertEq(logs[0].topics[0], expectedSig, "wrong event signature");
        assertEq(
            uint256(logs[0].topics[1]),
            announcer.SCHEME_SECP256K1(),
            "schemeId mismatch"
        );
        assertEq(
            address(uint160(uint256(logs[0].topics[2]))),
            STEALTH_ADDR,
            "stealthAddress mismatch"
        );
        assertEq(
            address(uint160(uint256(logs[0].topics[3]))),
            address(this),
            "caller mismatch (expected this test contract)"
        );

        // Non-indexed payload = abi.encode(ephemeralPubKey, metadata).
        (bytes memory epk, bytes memory md) = abi.decode(
            logs[0].data,
            (bytes, bytes)
        );
        assertEq(epk, SAMPLE_EPHEMERAL, "ephemeralPubKey roundtrip mismatch");
        assertEq(md, metadata, "metadata roundtrip mismatch");
    }

    function test_announce_rejectsZeroScheme() public {
        vm.expectRevert(
            abi.encodeWithSelector(StealthAnnouncer.UnknownScheme.selector, uint256(0))
        );
        announcer.announce(0, STEALTH_ADDR, SAMPLE_EPHEMERAL, hex"7a");
    }

    function test_announce_rejectsMalformedEphemeralPubKey() public {
        bytes memory tooShort = hex"020102";
        // Cache the scheme id BEFORE vm.expectRevert — every external
        // call (including the getter for a public constant) consumes
        // the expectation, so reading the constant inside the
        // announce() argument list would absorb expectRevert before
        // the revert path is reached.
        uint256 scheme = announcer.SCHEME_SECP256K1();
        vm.expectRevert(
            abi.encodeWithSelector(
                StealthAnnouncer.InvalidEphemeralPubKey.selector,
                uint256(tooShort.length)
            )
        );
        announcer.announce(scheme, STEALTH_ADDR, tooShort, hex"7a");
    }

    function test_announce_acceptsFutureSchemes() public {
        // Unknown scheme id passes through (length check is gated
        // on SCHEME_SECP256K1). Forward-compatibility: future
        // suites (BLS, Curve25519) plug in without redeploy as long
        // as they pick a non-zero scheme id and define their own
        // length/format expectations off-chain.
        bytes memory anyKey = hex"deadbeef";
        announcer.announce(0x99, STEALTH_ADDR, anyKey, hex"01");
    }

    function test_announce_distinctCallersDistinctTopics() public {
        address alice = address(0xA11CE);
        address bob = address(0xB0B);
        // Cache the scheme id BEFORE the pranks. `vm.prank` only
        // affects the next external call, and reading a public
        // constant counts as a call — without this hoist the prank
        // gets consumed by SCHEME_SECP256K1() and the announce()
        // call sees the test contract as msg.sender.
        uint256 scheme = announcer.SCHEME_SECP256K1();

        vm.recordLogs();
        vm.prank(alice);
        announcer.announce(scheme, STEALTH_ADDR, SAMPLE_EPHEMERAL, hex"7a");
        vm.prank(bob);
        announcer.announce(scheme, STEALTH_ADDR, SAMPLE_EPHEMERAL, hex"7a");

        Vm.Log[] memory logs = vm.getRecordedLogs();
        assertEq(logs.length, 2, "expected two logs");

        address callerA = address(uint160(uint256(logs[0].topics[3])));
        address callerB = address(uint160(uint256(logs[1].topics[3])));
        assertEq(callerA, alice, "log[0] caller should be alice");
        assertEq(callerB, bob, "log[1] caller should be bob");
    }
}
