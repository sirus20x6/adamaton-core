// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Test, Vm} from "forge-std/Test.sol";
import {ERC1967Proxy} from "@openzeppelin/contracts/proxy/ERC1967/ERC1967Proxy.sol";
import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {MessageHashUtils} from "@openzeppelin/contracts/utils/cryptography/MessageHashUtils.sol";
import {Audit} from "../src/Audit.sol";

// ──────────────────────────────────────────────────────────────────────
// Mocks — record incoming calls. To assert call ordering between Ledger
// and Federation, both mocks share a CallSequencer instance: each call
// increments a global counter and stamps the per-call sequence number.
// ──────────────────────────────────────────────────────────────────────

contract CallSequencer {
    uint256 public counter;

    function next() external returns (uint256) {
        counter++;
        return counter;
    }
}

contract MockLedger {
    bytes32 public lastReleaseJob;
    uint16 public lastReleaseSlashBps;
    bytes32 public lastSettleJob;
    uint16 public lastSettlePoolBps;
    uint256 public releaseCalls;
    uint256 public settleCalls;
    uint256 public releaseSeq;
    uint256 public settleSeq;
    CallSequencer public seq;

    constructor(CallSequencer seq_) {
        seq = seq_;
    }

    function releaseFromJob(bytes32 jobId, uint16 slashBps) external returns (uint256, uint256) {
        lastReleaseJob = jobId;
        lastReleaseSlashBps = slashBps;
        releaseCalls++;
        releaseSeq = seq.next();
        return (0, 0);
    }

    function settleJob(bytes32 jobId, uint16 poolTaxBps) external returns (uint256) {
        lastSettleJob = jobId;
        lastSettlePoolBps = poolTaxBps;
        settleCalls++;
        settleSeq = seq.next();
        return 0;
    }
}

contract MockFederation {
    bytes32 public lastJobId;
    address public lastWorker;
    bool public lastPass;
    int16 public lastSeverity;
    uint256 public calls;
    uint256 public outcomeSeq;
    CallSequencer public seq;

    constructor(CallSequencer seq_) {
        seq = seq_;
    }

    function onAuditOutcome(bytes32 j, address w, bool p, int16 s) external {
        lastJobId = j;
        lastWorker = w;
        lastPass = p;
        lastSeverity = s;
        calls++;
        outcomeSeq = seq.next();
    }
}

// A dummy implementation used to validate _authorizeUpgrade — the proxy
// only needs the contract to expose proxiableUUID; reusing Audit itself
// keeps the storage layout stable.
contract AuditV2 is Audit {}

contract AuditTest is Test {
    using MessageHashUtils for bytes32;

    Audit internal audit;
    MockLedger internal ledger;
    MockFederation internal fed;

    address internal safe = address(0x5AFE);
    address internal stranger = address(0xBEEF);
    bytes32 internal constant JOB_ID = bytes32(uint256(0x1234));
    address internal worker = address(0xA11CE);

    // Verifier keypairs for sig generation
    uint256 internal v1Pk = 0xA1;
    uint256 internal v2Pk = 0xA2;
    uint256 internal v3Pk = 0xA3;
    uint256 internal v4Pk = 0xA4;
    address internal v1;
    address internal v2;
    address internal v3;
    address internal v4;

    function setUp() public {
        CallSequencer seq_ = new CallSequencer();
        ledger = new MockLedger(seq_);
        fed = new MockFederation(seq_);

        Audit impl = new Audit();
        bytes memory initData =
            abi.encodeCall(Audit.initialize, (safe, address(ledger), address(fed), uint8(2)));
        ERC1967Proxy proxy = new ERC1967Proxy(address(impl), initData);
        audit = Audit(address(proxy));

        v1 = vm.addr(v1Pk);
        v2 = vm.addr(v2Pk);
        v3 = vm.addr(v3Pk);
        v4 = vm.addr(v4Pk);

        vm.startPrank(safe);
        audit.grantRole(audit.VERIFIER_ROLE(), v1);
        audit.grantRole(audit.VERIFIER_ROLE(), v2);
        audit.grantRole(audit.VERIFIER_ROLE(), v3);
        vm.stopPrank();
    }

    // ──────────────────────────────────────────────────────────────────
    // Helpers
    // ──────────────────────────────────────────────────────────────────

    function _digest(
        bytes32 jobId,
        address worker_,
        uint16 simBps,
        bool pass,
        int16 sevBps
    ) internal view returns (bytes32) {
        bytes32 msgHash = keccak256(
            abi.encode(block.chainid, address(audit), jobId, worker_, simBps, pass, sevBps)
        );
        return msgHash.toEthSignedMessageHash();
    }

    function _sign(uint256 pk, bytes32 digest) internal pure returns (bytes memory) {
        (uint8 v, bytes32 r, bytes32 s) = vm.sign(pk, digest);
        return abi.encodePacked(r, s, v);
    }

    /// @dev Mirrors Audit.postOutcome's leafHash computation off-chain
    ///      so tests can assert the emitted/stored value. Keep in
    ///      sync with the contract — ADR-003 pins this shape.
    function _expectedLeafHash(
        bytes32 jobId,
        bool pass,
        int16 sev,
        bytes[] memory sigs
    ) internal pure returns (bytes32) {
        bytes memory packed;
        for (uint256 i = 0; i < sigs.length; ++i) {
            packed = abi.encodePacked(packed, sigs[i]);
        }
        return keccak256(abi.encode(jobId, pass, sev, keccak256(packed)));
    }

    function _postValid(
        bytes32 jobId,
        address worker_,
        uint16 simBps,
        bool pass,
        int16 sevBps
    ) internal {
        bytes32 d = _digest(jobId, worker_, simBps, pass, sevBps);
        address[] memory verifiers = new address[](2);
        verifiers[0] = v1;
        verifiers[1] = v2;
        bytes[] memory sigs = new bytes[](2);
        sigs[0] = _sign(v1Pk, d);
        sigs[1] = _sign(v2Pk, d);
        audit.postOutcome(jobId, worker_, simBps, pass, sevBps, verifiers, sigs);
    }

    // ──────────────────────────────────────────────────────────────────
    // initialize
    // ──────────────────────────────────────────────────────────────────

    function test_initialize_setsRolesAndAddresses() public view {
        assertTrue(audit.hasRole(audit.DEFAULT_ADMIN_ROLE(), safe));
        assertTrue(audit.hasRole(audit.UPGRADER_ROLE(), safe));
        assertEq(audit.ledger(), address(ledger));
        assertEq(audit.federation(), address(fed));
        assertEq(audit.verifierQuorum(), 2);
        assertEq(audit.DISPUTE_WINDOW(), 24 hours);
    }

    function test_initialize_revertsOnZeroSafe() public {
        Audit impl = new Audit();
        bytes memory initData =
            abi.encodeCall(Audit.initialize, (address(0), address(ledger), address(fed), uint8(2)));
        vm.expectRevert(bytes("safe=0"));
        new ERC1967Proxy(address(impl), initData);
    }

    function test_initialize_revertsOnZeroLedger() public {
        Audit impl = new Audit();
        bytes memory initData =
            abi.encodeCall(Audit.initialize, (safe, address(0), address(fed), uint8(2)));
        vm.expectRevert(bytes("ledger=0"));
        new ERC1967Proxy(address(impl), initData);
    }

    function test_initialize_revertsOnZeroFederation() public {
        Audit impl = new Audit();
        bytes memory initData =
            abi.encodeCall(Audit.initialize, (safe, address(ledger), address(0), uint8(2)));
        vm.expectRevert(bytes("federation=0"));
        new ERC1967Proxy(address(impl), initData);
    }

    function test_initialize_revertsOnZeroQuorum() public {
        Audit impl = new Audit();
        bytes memory initData =
            abi.encodeCall(Audit.initialize, (safe, address(ledger), address(fed), uint8(0)));
        vm.expectRevert(bytes("quorum=0"));
        new ERC1967Proxy(address(impl), initData);
    }

    function test_initialize_cannotReinit() public {
        vm.expectRevert();
        audit.initialize(safe, address(ledger), address(fed), 2);
    }

    // ──────────────────────────────────────────────────────────────────
    // postOutcome
    // ──────────────────────────────────────────────────────────────────

    function test_postOutcome_happyPath() public {
        bytes32 d = _digest(JOB_ID, worker, 9_500, true, int16(0));
        address[] memory verifiers = new address[](2);
        verifiers[0] = v1;
        verifiers[1] = v2;
        bytes[] memory sigs = new bytes[](2);
        sigs[0] = _sign(v1Pk, d);
        sigs[1] = _sign(v2Pk, d);

        // Compute expected leafHash off-chain to match the contract:
        // keccak256(abi.encode(jobId, pass, severityBps, keccak(sigs concat)))
        bytes32 expectedLeaf = _expectedLeafHash(JOB_ID, true, int16(0), sigs);

        vm.expectEmit(true, true, false, true, address(audit));
        emit Audit.OutcomePosted(JOB_ID, worker, true, 9_500, expectedLeaf);
        audit.postOutcome(JOB_ID, worker, 9_500, true, int16(0), verifiers, sigs);

        (
            bytes32 jobId_,
            address worker_,
            uint16 sim,
            bool pass,
            int16 sev,
            uint64 postedAt,
            uint64 finalizesAt,
            bytes32 leafHash_
        ) = audit.outcomes(JOB_ID);
        assertEq(jobId_, JOB_ID);
        assertEq(worker_, worker);
        assertEq(sim, 9_500);
        assertTrue(pass);
        assertEq(sev, int16(0));
        assertEq(postedAt, uint64(block.timestamp));
        assertEq(finalizesAt, uint64(block.timestamp + 24 hours));
        assertEq(leafHash_, expectedLeaf, "leafHash mismatch");
    }

    function test_postOutcome_acceptsAboveQuorum() public {
        // 3 verifiers when quorum is 2 — should succeed.
        bytes32 d = _digest(JOB_ID, worker, 9_500, true, int16(0));
        address[] memory verifiers = new address[](3);
        verifiers[0] = v1;
        verifiers[1] = v2;
        verifiers[2] = v3;
        bytes[] memory sigs = new bytes[](3);
        sigs[0] = _sign(v1Pk, d);
        sigs[1] = _sign(v2Pk, d);
        sigs[2] = _sign(v3Pk, d);
        audit.postOutcome(JOB_ID, worker, 9_500, true, int16(0), verifiers, sigs);
        (, , , , , uint64 postedAt, , ) = audit.outcomes(JOB_ID);
        assertGt(postedAt, 0);
    }

    function test_postOutcome_revertsOnLengthMismatch() public {
        address[] memory verifiers = new address[](2);
        verifiers[0] = v1;
        verifiers[1] = v2;
        bytes[] memory sigs = new bytes[](1);
        sigs[0] = hex"00";
        vm.expectRevert(Audit.ArrayLengthMismatch.selector);
        audit.postOutcome(JOB_ID, worker, 9_500, true, int16(0), verifiers, sigs);
    }

    function test_postOutcome_revertsBelowQuorum() public {
        bytes32 d = _digest(JOB_ID, worker, 9_500, true, int16(0));
        address[] memory verifiers = new address[](1);
        verifiers[0] = v1;
        bytes[] memory sigs = new bytes[](1);
        sigs[0] = _sign(v1Pk, d);
        vm.expectRevert(abi.encodeWithSelector(Audit.BelowQuorum.selector, 1, 2));
        audit.postOutcome(JOB_ID, worker, 9_500, true, int16(0), verifiers, sigs);
    }

    function test_postOutcome_revertsOnDuplicateVerifier() public {
        bytes32 d = _digest(JOB_ID, worker, 9_500, true, int16(0));
        address[] memory verifiers = new address[](2);
        verifiers[0] = v1;
        verifiers[1] = v1;
        bytes[] memory sigs = new bytes[](2);
        sigs[0] = _sign(v1Pk, d);
        sigs[1] = _sign(v1Pk, d);
        vm.expectRevert(abi.encodeWithSelector(Audit.DuplicateVerifier.selector, v1));
        audit.postOutcome(JOB_ID, worker, 9_500, true, int16(0), verifiers, sigs);
    }

    function test_postOutcome_revertsSignerWithoutRole() public {
        // v4 has no VERIFIER_ROLE.
        bytes32 d = _digest(JOB_ID, worker, 9_500, true, int16(0));
        address[] memory verifiers = new address[](2);
        verifiers[0] = v1;
        verifiers[1] = v4;
        bytes[] memory sigs = new bytes[](2);
        sigs[0] = _sign(v1Pk, d);
        sigs[1] = _sign(v4Pk, d);
        vm.expectRevert(abi.encodeWithSelector(Audit.VerifierMissingRole.selector, v4));
        audit.postOutcome(JOB_ID, worker, 9_500, true, int16(0), verifiers, sigs);
    }

    function test_postOutcome_revertsAlreadyPosted() public {
        _postValid(JOB_ID, worker, 9_500, true, int16(0));
        vm.expectRevert(abi.encodeWithSelector(Audit.AlreadyPosted.selector, JOB_ID));
        _postValid(JOB_ID, worker, 9_500, true, int16(0));
    }

    function test_postOutcome_revertsSimilarityOutOfRange() public {
        bytes32 d = _digest(JOB_ID, worker, 10_001, true, int16(0));
        address[] memory verifiers = new address[](2);
        verifiers[0] = v1;
        verifiers[1] = v2;
        bytes[] memory sigs = new bytes[](2);
        sigs[0] = _sign(v1Pk, d);
        sigs[1] = _sign(v2Pk, d);
        vm.expectRevert(abi.encodeWithSelector(Audit.SimilarityOutOfRange.selector, uint16(10_001)));
        audit.postOutcome(JOB_ID, worker, 10_001, true, int16(0), verifiers, sigs);
    }

    function test_postOutcome_revertsSeverityHighOutOfRange() public {
        bytes32 d = _digest(JOB_ID, worker, 1_000, false, int16(10_001));
        address[] memory verifiers = new address[](2);
        verifiers[0] = v1;
        verifiers[1] = v2;
        bytes[] memory sigs = new bytes[](2);
        sigs[0] = _sign(v1Pk, d);
        sigs[1] = _sign(v2Pk, d);
        vm.expectRevert(
            abi.encodeWithSelector(Audit.SeverityOutOfRange.selector, int16(10_001))
        );
        audit.postOutcome(JOB_ID, worker, 1_000, false, int16(10_001), verifiers, sigs);
    }

    function test_postOutcome_revertsSeverityLowOutOfRange() public {
        bytes32 d = _digest(JOB_ID, worker, 1_000, false, int16(-10_001));
        address[] memory verifiers = new address[](2);
        verifiers[0] = v1;
        verifiers[1] = v2;
        bytes[] memory sigs = new bytes[](2);
        sigs[0] = _sign(v1Pk, d);
        sigs[1] = _sign(v2Pk, d);
        vm.expectRevert(
            abi.encodeWithSelector(Audit.SeverityOutOfRange.selector, int16(-10_001))
        );
        audit.postOutcome(JOB_ID, worker, 1_000, false, int16(-10_001), verifiers, sigs);
    }

    function test_postOutcome_revertsSignatureMismatch() public {
        // v1 in slot 0 but signed by v3's key — mismatch.
        bytes32 d = _digest(JOB_ID, worker, 9_500, true, int16(0));
        address[] memory verifiers = new address[](2);
        verifiers[0] = v1;
        verifiers[1] = v2;
        bytes[] memory sigs = new bytes[](2);
        sigs[0] = _sign(v3Pk, d);
        sigs[1] = _sign(v2Pk, d);
        vm.expectRevert(abi.encodeWithSelector(Audit.SignerMismatch.selector, v1, v3));
        audit.postOutcome(JOB_ID, worker, 9_500, true, int16(0), verifiers, sigs);
    }

    // ──────────────────────────────────────────────────────────────────
    // challengeOutcome
    // ──────────────────────────────────────────────────────────────────

    function test_challengeOutcome_happyPath() public {
        _postValid(JOB_ID, worker, 9_500, true, int16(0));
        vm.expectEmit(true, true, false, true, address(audit));
        emit Audit.OutcomeChallenged(JOB_ID, stranger);
        vm.prank(stranger);
        audit.challengeOutcome(JOB_ID, hex"abcd");
        assertTrue(audit.challenged(JOB_ID));
    }

    function test_challengeOutcome_revertsAfterWindow() public {
        _postValid(JOB_ID, worker, 9_500, true, int16(0));
        vm.warp(block.timestamp + 24 hours + 1);
        vm.expectRevert(abi.encodeWithSelector(Audit.WindowClosed.selector, JOB_ID));
        audit.challengeOutcome(JOB_ID, hex"");
    }

    function test_challengeOutcome_revertsUnknownJob() public {
        bytes32 unknown = bytes32(uint256(0xDEAD));
        vm.expectRevert(abi.encodeWithSelector(Audit.UnknownJob.selector, unknown));
        audit.challengeOutcome(unknown, hex"");
    }

    function test_challengeOutcome_revertsWhenFinalized() public {
        _postValid(JOB_ID, worker, 9_500, true, int16(0));
        vm.warp(block.timestamp + 24 hours + 1);
        audit.finalize(JOB_ID);
        vm.expectRevert(abi.encodeWithSelector(Audit.AlreadyFinalized.selector, JOB_ID));
        audit.challengeOutcome(JOB_ID, hex"");
    }

    // ──────────────────────────────────────────────────────────────────
    // finalize
    // ──────────────────────────────────────────────────────────────────

    function test_finalize_happyPath_pass() public {
        _postValid(JOB_ID, worker, 9_500, true, int16(0));
        vm.warp(block.timestamp + 24 hours + 1);

        vm.expectEmit(true, false, false, true, address(audit));
        emit Audit.OutcomeFinalized(JOB_ID);
        audit.finalize(JOB_ID);

        assertTrue(audit.finalized(JOB_ID));
        // Pass path: settleJob consumes the lock; releaseFromJob is NOT called.
        assertEq(ledger.releaseCalls(), 0);
        assertEq(ledger.settleCalls(), 1);
        assertEq(ledger.lastSettleJob(), JOB_ID);
        assertEq(ledger.lastSettlePoolBps(), 0);
        assertEq(fed.calls(), 1);
        assertEq(fed.lastJobId(), JOB_ID);
        assertEq(fed.lastWorker(), worker);
        assertTrue(fed.lastPass());
        assertEq(fed.lastSeverity(), int16(0));

        // Ordering: settle (1) → onAuditOutcome (2).
        assertEq(ledger.settleSeq(), 1);
        assertEq(fed.outcomeSeq(), 2);
    }

    function test_finalize_happyPath_fail() public {
        int16 severity = int16(3_500);
        _postValid(JOB_ID, worker, 4_000, false, severity);
        vm.warp(block.timestamp + 24 hours + 1);

        audit.finalize(JOB_ID);

        assertEq(ledger.releaseCalls(), 1);
        assertEq(ledger.lastReleaseSlashBps(), 3_500);
        // Fail path skips settleJob entirely.
        assertEq(ledger.settleCalls(), 0);
        assertEq(fed.calls(), 1);
        assertFalse(fed.lastPass());
        assertEq(fed.lastSeverity(), severity);
        // Ordering: release (1) → onAuditOutcome (2); no settle.
        assertEq(ledger.releaseSeq(), 1);
        assertEq(fed.outcomeSeq(), 2);
    }

    function test_finalize_failNegativeSeverityClampsToZero() public {
        // Negative severity on a failed outcome shouldn't underflow the
        // uint16 cast; it must clamp to 0 slashBps.
        _postValid(JOB_ID, worker, 4_000, false, int16(-100));
        vm.warp(block.timestamp + 24 hours + 1);
        audit.finalize(JOB_ID);
        assertEq(ledger.lastReleaseSlashBps(), 0);
    }

    function test_finalize_failMaxSeverityClampsTo10000() public {
        _postValid(JOB_ID, worker, 0, false, int16(10_000));
        vm.warp(block.timestamp + 24 hours + 1);
        audit.finalize(JOB_ID);
        assertEq(ledger.lastReleaseSlashBps(), 10_000);
    }

    function test_finalize_revertsBeforeWindow() public {
        _postValid(JOB_ID, worker, 9_500, true, int16(0));
        vm.expectRevert(abi.encodeWithSelector(Audit.WindowOpen.selector, JOB_ID));
        audit.finalize(JOB_ID);
    }

    function test_finalize_challengedPath() public {
        _postValid(JOB_ID, worker, 9_500, true, int16(0));
        vm.prank(stranger);
        audit.challengeOutcome(JOB_ID, hex"");
        vm.warp(block.timestamp + 24 hours + 1);

        vm.expectEmit(true, false, false, true, address(audit));
        emit Audit.OutcomeFinalizedChallenged(JOB_ID);
        audit.finalize(JOB_ID);

        assertTrue(audit.finalized(JOB_ID));
        assertEq(ledger.releaseCalls(), 0);
        assertEq(ledger.settleCalls(), 0);
        assertEq(fed.calls(), 0);
    }

    function test_finalize_revertsUnknownJob() public {
        bytes32 unknown = bytes32(uint256(0xDEAD));
        vm.expectRevert(abi.encodeWithSelector(Audit.UnknownJob.selector, unknown));
        audit.finalize(unknown);
    }

    function test_finalize_revertsDoubleFinalize() public {
        _postValid(JOB_ID, worker, 9_500, true, int16(0));
        vm.warp(block.timestamp + 24 hours + 1);
        audit.finalize(JOB_ID);
        vm.expectRevert(abi.encodeWithSelector(Audit.AlreadyFinalized.selector, JOB_ID));
        audit.finalize(JOB_ID);
    }

    // ──────────────────────────────────────────────────────────────────
    // Governance setters
    // ──────────────────────────────────────────────────────────────────

    function test_updateLedger_happyPath() public {
        address newLedger = address(0xAAAA);
        vm.expectEmit(true, true, false, true, address(audit));
        emit Audit.LedgerUpdated(address(ledger), newLedger);
        vm.prank(safe);
        audit.updateLedger(newLedger);
        assertEq(audit.ledger(), newLedger);
    }

    function test_updateLedger_revertsForUnauthorized() public {
        vm.expectRevert();
        vm.prank(stranger);
        audit.updateLedger(address(0xAAAA));
    }

    function test_updateLedger_revertsOnZero() public {
        vm.prank(safe);
        vm.expectRevert(Audit.ZeroAddress.selector);
        audit.updateLedger(address(0));
    }

    function test_updateFederation_happyPath() public {
        address newFed = address(0xBBBB);
        vm.expectEmit(true, true, false, true, address(audit));
        emit Audit.FederationUpdated(address(fed), newFed);
        vm.prank(safe);
        audit.updateFederation(newFed);
        assertEq(audit.federation(), newFed);
    }

    function test_updateFederation_revertsForUnauthorized() public {
        vm.expectRevert();
        vm.prank(stranger);
        audit.updateFederation(address(0xBBBB));
    }

    function test_updateFederation_revertsOnZero() public {
        vm.prank(safe);
        vm.expectRevert(Audit.ZeroAddress.selector);
        audit.updateFederation(address(0));
    }

    function test_updateVerifierQuorum_happyPath() public {
        vm.expectEmit(false, false, false, true, address(audit));
        emit Audit.VerifierQuorumUpdated(2, 5);
        vm.prank(safe);
        audit.updateVerifierQuorum(5);
        assertEq(audit.verifierQuorum(), 5);
    }

    function test_updateVerifierQuorum_revertsForUnauthorized() public {
        vm.expectRevert();
        vm.prank(stranger);
        audit.updateVerifierQuorum(5);
    }

    function test_updateVerifierQuorum_revertsOnZero() public {
        vm.prank(safe);
        vm.expectRevert(Audit.ZeroQuorum.selector);
        audit.updateVerifierQuorum(0);
    }

    // ──────────────────────────────────────────────────────────────────
    // UUPS upgrade gating
    // ──────────────────────────────────────────────────────────────────

    function test_upgrade_revertsForUnauthorized() public {
        AuditV2 newImpl = new AuditV2();
        vm.prank(stranger);
        vm.expectRevert();
        audit.upgradeToAndCall(address(newImpl), "");
    }

    function test_upgrade_succeedsForSafe() public {
        AuditV2 newImpl = new AuditV2();
        vm.prank(safe);
        audit.upgradeToAndCall(address(newImpl), "");
    }
}
