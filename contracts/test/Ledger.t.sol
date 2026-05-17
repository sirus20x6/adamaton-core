// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Test} from "forge-std/Test.sol";
import {ERC1967Proxy} from "@openzeppelin/contracts/proxy/ERC1967/ERC1967Proxy.sol";
import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {Math} from "@openzeppelin/contracts/utils/math/Math.sol";
import {ReentrancyGuardTransient} from "@openzeppelin/contracts/utils/ReentrancyGuardTransient.sol";
import {Ledger} from "../src/Ledger.sol";
import {ILedger} from "../src/interfaces/ILedger.sol";

/// @dev Reentrancy probe: when receiving ether from a `withdrawStake` call
///      it tries to call back into the contract. The transient reentrancy
///      guard must reject the nested call. The outer `withdrawStake`
///      observes the inner revert via the failed `.call{value:}` and
///      surfaces `TransferFailed`; the probe records the inner revert
///      data so the test can assert the guard fired.
contract ReentrantStaker {
    Ledger internal immutable ledger;
    bool public attempted;
    bytes public lastInnerRevert;

    constructor(Ledger _l) {
        ledger = _l;
    }

    function deposit() external payable {
        ledger.depositStake{value: msg.value}();
    }

    function withdraw(uint256 amount) external {
        ledger.withdrawStake(amount);
    }

    receive() external payable {
        if (!attempted) {
            attempted = true;
            // The nested call must revert with ReentrancyGuardReentrantCall.
            // Swallow the revert so the outer `.call{value:}` reports
            // success and our recorded state survives — the test reads
            // `lastInnerRevert` to assert the guard, not some other cause,
            // was the proximate trigger.
            try ledger.withdrawStake(1) {
                lastInnerRevert = hex"00";
            } catch (bytes memory reason) {
                lastInnerRevert = reason;
            }
        }
    }
}

contract LedgerTest is Test {
    Ledger internal ledger;

    address internal safe = address(0x5AFE);
    address internal orchestrator = address(0x0CDE);
    address internal audit = address(0xADD17);
    address internal alice = address(0xA11CE); // worker
    address internal bob = address(0xB0B); // publisher
    address internal carol = address(0xCAA01); // outsider

    uint16 internal constant BPS = 10_000;

    function setUp() public {
        Ledger impl = new Ledger();
        bytes memory initData =
            abi.encodeCall(Ledger.initialize, (safe, orchestrator, audit));
        ERC1967Proxy proxy = new ERC1967Proxy(address(impl), initData);
        ledger = Ledger(address(proxy));

        vm.deal(alice, 100 ether);
        vm.deal(bob, 100 ether);
        vm.deal(carol, 100 ether);
        vm.deal(safe, 1 ether);
    }

    // ──────────────────────────────────────────────────────────────────
    // Initialization
    // ──────────────────────────────────────────────────────────────────

    function test_initialize_setsRoles() public view {
        assertTrue(ledger.hasRole(ledger.DEFAULT_ADMIN_ROLE(), safe));
        assertTrue(ledger.hasRole(ledger.UPGRADER_ROLE(), safe));
        assertTrue(ledger.hasRole(ledger.GOVERNANCE_ROLE(), safe));
        assertTrue(ledger.hasRole(ledger.ORCHESTRATOR_ROLE(), orchestrator));
        assertTrue(ledger.hasRole(ledger.AUDIT_ROLE(), audit));
        assertEq(ledger.networkTaxBps(), 100);
    }

    function test_initialize_revertsOnZeroSafe() public {
        Ledger impl = new Ledger();
        bytes memory initData =
            abi.encodeCall(Ledger.initialize, (address(0), orchestrator, audit));
        vm.expectRevert(bytes("safe=0"));
        new ERC1967Proxy(address(impl), initData);
    }

    function test_initialize_acceptsZeroOrchestratorAndAudit() public {
        Ledger impl = new Ledger();
        bytes memory initData =
            abi.encodeCall(Ledger.initialize, (safe, address(0), address(0)));
        ERC1967Proxy proxy = new ERC1967Proxy(address(impl), initData);
        Ledger l = Ledger(address(proxy));
        assertFalse(l.hasRole(l.ORCHESTRATOR_ROLE(), address(0)));
        assertFalse(l.hasRole(l.AUDIT_ROLE(), address(0)));
    }

    function test_initialize_cannotReinit() public {
        vm.expectRevert();
        ledger.initialize(safe, orchestrator, audit);
    }

    // ──────────────────────────────────────────────────────────────────
    // depositStake / withdrawStake / getStake
    // ──────────────────────────────────────────────────────────────────

    function test_depositStake_creditsBalance() public {
        vm.expectEmit(true, false, false, true, address(ledger));
        emit Ledger.StakeDeposited(alice, 1 ether);

        vm.prank(alice);
        ledger.depositStake{value: 1 ether}();

        (uint256 avail, uint256 locked) = ledger.getStake(alice);
        assertEq(avail, 1 ether);
        assertEq(locked, 0);
    }

    function test_depositStake_accumulates() public {
        vm.startPrank(alice);
        ledger.depositStake{value: 0.4 ether}();
        ledger.depositStake{value: 0.6 ether}();
        vm.stopPrank();
        (uint256 avail,) = ledger.getStake(alice);
        assertEq(avail, 1 ether);
    }

    function test_withdrawStake_happyPath() public {
        vm.startPrank(alice);
        ledger.depositStake{value: 2 ether}();
        uint256 balBefore = alice.balance;

        vm.expectEmit(true, false, false, true, address(ledger));
        emit Ledger.StakeWithdrawn(alice, 0.5 ether);

        ledger.withdrawStake(0.5 ether);
        vm.stopPrank();

        assertEq(alice.balance, balBefore + 0.5 ether);
        (uint256 avail,) = ledger.getStake(alice);
        assertEq(avail, 1.5 ether);
    }

    function test_withdrawStake_revertsOnInsufficient() public {
        vm.startPrank(alice);
        ledger.depositStake{value: 1 ether}();
        vm.expectRevert(
            abi.encodeWithSelector(
                Ledger.InsufficientStake.selector, alice, 2 ether, 1 ether
            )
        );
        ledger.withdrawStake(2 ether);
        vm.stopPrank();
    }

    function test_withdrawStake_reentrancyGuard() public {
        ReentrantStaker attacker = new ReentrantStaker(ledger);
        vm.deal(address(attacker), 2 ether);
        attacker.deposit{value: 2 ether}();

        // The outer withdraw succeeds, but the nested call inside receive()
        // must have been rejected by the reentrancy guard. The probe
        // swallows the inner revert so the outer can complete and the
        // recorded state survives.
        attacker.withdraw(1 ether);

        assertTrue(attacker.attempted(), "receive callback never fired");
        bytes memory inner = attacker.lastInnerRevert();
        assertEq(inner.length, 4, "inner revert should be a 4-byte selector");
        bytes4 sel;
        assembly {
            sel := mload(add(inner, 32))
        }
        assertEq(
            sel,
            ReentrancyGuardTransient.ReentrancyGuardReentrantCall.selector,
            "nested call should be rejected by the reentrancy guard"
        );
    }

    function test_getStake_returnsLockedTotalAcrossJobs() public {
        vm.prank(alice);
        ledger.depositStake{value: 5 ether}();
        vm.prank(bob);
        ledger.depositStake{value: 5 ether}();

        vm.startPrank(orchestrator);
        ledger.lockForJob(alice, bob, keccak256("j1"), 1 ether, 0);
        ledger.lockForJob(alice, bob, keccak256("j2"), 2 ether, 0);
        vm.stopPrank();

        (uint256 avail, uint256 locked) = ledger.getStake(alice);
        assertEq(avail, 2 ether);
        assertEq(locked, 3 ether);

        // Release one (no slash); locked total drops accordingly.
        vm.prank(audit);
        ledger.releaseFromJob(keccak256("j1"), 0);
        (avail, locked) = ledger.getStake(alice);
        assertEq(avail, 3 ether);
        assertEq(locked, 2 ether);
    }

    // ──────────────────────────────────────────────────────────────────
    // lockForJob
    // ──────────────────────────────────────────────────────────────────

    function test_lockForJob_happyPath() public {
        vm.prank(alice);
        ledger.depositStake{value: 5 ether}();
        vm.prank(bob);
        ledger.depositStake{value: 10 ether}();

        bytes32 jobId = keccak256("job");
        vm.expectEmit(true, true, true, true, address(ledger));
        emit Ledger.StakeLocked(jobId, alice, bob, 1 ether, 3 ether);

        vm.prank(orchestrator);
        ledger.lockForJob(alice, bob, jobId, 1 ether, 3 ether);

        (uint256 aAvail, uint256 aLocked) = ledger.getStake(alice);
        assertEq(aAvail, 4 ether);
        assertEq(aLocked, 1 ether);
        (uint256 pAvail,) = ledger.getStake(bob);
        assertEq(pAvail, 7 ether);

        (address w, address p, uint256 sw, uint256 gw) = ledger.locks(jobId);
        assertEq(w, alice);
        assertEq(p, bob);
        assertEq(sw, 1 ether);
        assertEq(gw, 3 ether);
    }

    function test_lockForJob_revertsForUnauthorized() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                carol,
                ledger.ORCHESTRATOR_ROLE()
            )
        );
        vm.prank(carol);
        ledger.lockForJob(alice, bob, keccak256("j"), 1, 1);
    }

    function test_lockForJob_revertsOnZeroWorker() public {
        vm.prank(orchestrator);
        vm.expectRevert(Ledger.InvalidWorker.selector);
        ledger.lockForJob(address(0), bob, keccak256("j"), 0, 0);
    }

    function test_lockForJob_revertsOnZeroPublisher() public {
        vm.prank(orchestrator);
        vm.expectRevert(Ledger.InvalidPublisher.selector);
        ledger.lockForJob(alice, address(0), keccak256("j"), 0, 0);
    }

    function test_lockForJob_revertsOnJobIdReuse() public {
        vm.prank(alice);
        ledger.depositStake{value: 2 ether}();
        vm.prank(bob);
        ledger.depositStake{value: 2 ether}();

        bytes32 jobId = keccak256("dup");
        vm.startPrank(orchestrator);
        ledger.lockForJob(alice, bob, jobId, 1 ether, 1 ether);
        vm.expectRevert(abi.encodeWithSelector(Ledger.JobIdReused.selector, jobId));
        ledger.lockForJob(alice, bob, jobId, 0, 0);
        vm.stopPrank();
    }

    function test_lockForJob_revertsOnInsufficientWorkerStake() public {
        vm.prank(alice);
        ledger.depositStake{value: 0.5 ether}();
        vm.prank(bob);
        ledger.depositStake{value: 10 ether}();

        vm.expectRevert(
            abi.encodeWithSelector(
                Ledger.InsufficientStake.selector, alice, 1 ether, 0.5 ether
            )
        );
        vm.prank(orchestrator);
        ledger.lockForJob(alice, bob, keccak256("j"), 1 ether, 1 ether);
    }

    function test_lockForJob_revertsOnInsufficientPublisherBalance() public {
        vm.prank(alice);
        ledger.depositStake{value: 10 ether}();
        vm.prank(bob);
        ledger.depositStake{value: 0.5 ether}();

        vm.expectRevert(
            abi.encodeWithSelector(
                Ledger.InsufficientStake.selector, bob, 1 ether, 0.5 ether
            )
        );
        vm.prank(orchestrator);
        ledger.lockForJob(alice, bob, keccak256("j"), 1 ether, 1 ether);
    }

    function test_lockForJob_zeroStakeAndGrossOk() public {
        // Donation / gratis job with no escrow. Still records the lock.
        bytes32 jobId = keccak256("free");
        vm.prank(orchestrator);
        ledger.lockForJob(alice, bob, jobId, 0, 0);
        (address w,,,) = ledger.locks(jobId);
        assertEq(w, alice);
    }

    // ──────────────────────────────────────────────────────────────────
    // releaseFromJob
    // ──────────────────────────────────────────────────────────────────

    function test_releaseFromJob_noSlash() public {
        _seedAndLock(2 ether, 4 ether, keccak256("a"));

        vm.expectEmit(true, false, false, true, address(ledger));
        emit Ledger.JobSlashed(keccak256("a"), 0, 0);

        vm.prank(audit);
        (uint256 slashed, uint256 returned) =
            ledger.releaseFromJob(keccak256("a"), 0);
        assertEq(slashed, 0);
        assertEq(returned, 2 ether);

        (uint256 aAvail, uint256 aLocked) = ledger.getStake(alice);
        assertEq(aAvail, 2 ether + (10 ether - 2 ether)); // initial - stake + returned
        assertEq(aLocked, 0);
        (uint256 pAvail,) = ledger.getStake(bob);
        // publisher initial 10 ether, locked 4 ether, refunded 4 ether → back to 10
        assertEq(pAvail, 10 ether);
        assertEq(ledger.insuranceReserveWei(), 0);
    }

    function test_releaseFromJob_fullSlash() public {
        _seedAndLock(2 ether, 4 ether, keccak256("b"));

        vm.prank(audit);
        (uint256 slashed, uint256 returned) =
            ledger.releaseFromJob(keccak256("b"), uint16(BPS));
        assertEq(slashed, 2 ether);
        assertEq(returned, 0);

        (, uint256 aLocked) = ledger.getStake(alice);
        assertEq(aLocked, 0);
        assertEq(ledger.insuranceReserveWei(), 2 ether);
        // Publisher still refunded — slash is on the worker's stake only.
        (uint256 pAvail,) = ledger.getStake(bob);
        assertEq(pAvail, 10 ether);
    }

    function test_releaseFromJob_halfSlash() public {
        _seedAndLock(2 ether, 0, keccak256("c"));

        vm.prank(audit);
        (uint256 slashed, uint256 returned) =
            ledger.releaseFromJob(keccak256("c"), 5_000);
        assertEq(slashed, 1 ether);
        assertEq(returned, 1 ether);
        assertEq(slashed + returned, 2 ether); // exact, no dust

        assertEq(ledger.insuranceReserveWei(), 1 ether);
    }

    function test_releaseFromJob_revertsOnSlashBpsTooHigh() public {
        _seedAndLock(1 ether, 0, keccak256("d"));
        vm.prank(audit);
        vm.expectRevert(
            abi.encodeWithSelector(Ledger.InvalidSlashFraction.selector, BPS + 1)
        );
        ledger.releaseFromJob(keccak256("d"), uint16(BPS + 1));
    }

    function test_releaseFromJob_revertsForUnauthorized() public {
        _seedAndLock(1 ether, 0, keccak256("e"));
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                carol,
                ledger.AUDIT_ROLE()
            )
        );
        vm.prank(carol);
        ledger.releaseFromJob(keccak256("e"), 0);
    }

    function test_releaseFromJob_revertsOnUnknownJob() public {
        bytes32 jobId = keccak256("nope");
        vm.prank(audit);
        vm.expectRevert(abi.encodeWithSelector(Ledger.UnknownJob.selector, jobId));
        ledger.releaseFromJob(jobId, 0);
    }

    function test_releaseFromJob_deletesLock() public {
        bytes32 jobId = keccak256("rmlock");
        _seedAndLock(1 ether, 0, jobId);
        vm.prank(audit);
        ledger.releaseFromJob(jobId, 0);
        (address w,,,) = ledger.locks(jobId);
        assertEq(w, address(0));
    }

    // ──────────────────────────────────────────────────────────────────
    // settleJob
    // ──────────────────────────────────────────────────────────────────

    function test_settleJob_happyPath() public {
        // network tax = 100 bps (1%), pool tax = 200 bps (2%) → 3% total.
        bytes32 jobId = keccak256("s1");
        uint256 stakeWei = 1 ether;
        uint256 grossWei = 8 ether; // fits within the publisher's seeded 10 ether
        _seedAndLock(stakeWei, grossWei, jobId);

        uint256 expectedNetTax = (grossWei * 100) / BPS;
        uint256 expectedPoolTax = (grossWei * 200) / BPS;
        uint256 expectedPaid = grossWei - expectedNetTax - expectedPoolTax;

        vm.expectEmit(true, true, false, true, address(ledger));
        emit Ledger.JobSettled(
            jobId, alice, expectedPaid, expectedNetTax, expectedPoolTax
        );

        vm.prank(audit);
        uint256 paid = ledger.settleJob(jobId, 200);
        assertEq(paid, expectedPaid);

        (uint256 aAvail, uint256 aLocked) = ledger.getStake(alice);
        // Alice's available = initial (10 ether) - stake + stake back + paid
        assertEq(aAvail, 10 ether - stakeWei + stakeWei + expectedPaid);
        assertEq(aLocked, 0);
        assertEq(
            ledger.insuranceReserveWei(),
            expectedNetTax + expectedPoolTax
        );
    }

    function test_settleJob_exactNoDust() public {
        // Use a gross value that doesn't divide evenly by BPS to verify
        // exactness via subtraction.
        bytes32 jobId = keccak256("s-dust");
        uint256 grossWei = 9_999; // wei; gross < BPS so tax rounds down to 0
        _seedAndLock(0, grossWei, jobId);

        vm.prank(audit);
        uint256 paid = ledger.settleJob(jobId, 50);
        uint256 netTax = Math.mulDiv(grossWei, 100, BPS);
        uint256 poolTax = Math.mulDiv(grossWei, 50, BPS);
        assertEq(paid + netTax + poolTax, grossWei, "sum must equal gross exactly");
    }

    function test_settleJob_revertsOnCombinedTaxOverflow() public {
        bytes32 jobId = keccak256("s-tax");
        _seedAndLock(0, 1 ether, jobId);

        // Pre-fetch the constant so the expectRevert arg construction
        // doesn't consume the upcoming prank.
        uint16 maxCombined = ledger.MAX_COMBINED_TAX_BPS();

        vm.prank(audit);
        vm.expectRevert(
            abi.encodeWithSelector(
                Ledger.CombinedTaxTooHigh.selector,
                uint16(100),
                uint16(4_901),
                maxCombined
            )
        );
        // network is 100 bps, pool 4901 → combined 5001 > 5000 max
        ledger.settleJob(jobId, 4_901);
    }

    function test_settleJob_revertsForUnauthorized() public {
        _seedAndLock(0, 1 ether, keccak256("u"));
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                carol,
                ledger.AUDIT_ROLE()
            )
        );
        vm.prank(carol);
        ledger.settleJob(keccak256("u"), 0);
    }

    function test_settleJob_revertsOnUnknownJob() public {
        bytes32 jobId = keccak256("nope2");
        vm.prank(audit);
        vm.expectRevert(abi.encodeWithSelector(Ledger.UnknownJob.selector, jobId));
        ledger.settleJob(jobId, 0);
    }

    function test_settleJob_deletesLock() public {
        bytes32 jobId = keccak256("rm");
        _seedAndLock(1 ether, 1 ether, jobId);
        vm.prank(audit);
        ledger.settleJob(jobId, 0);
        (address w,,,) = ledger.locks(jobId);
        assertEq(w, address(0));
    }

    function test_settleJob_zeroGrossPaysNothing() public {
        bytes32 jobId = keccak256("zero");
        _seedAndLock(1 ether, 0, jobId);
        vm.prank(audit);
        uint256 paid = ledger.settleJob(jobId, 0);
        assertEq(paid, 0);
        // Stake returned, locked drained.
        (, uint256 locked) = ledger.getStake(alice);
        assertEq(locked, 0);
    }

    // ──────────────────────────────────────────────────────────────────
    // payoutFromReserve
    // ──────────────────────────────────────────────────────────────────

    function test_payoutFromReserve_happyPath() public {
        // Build up the reserve via a full-slash.
        _seedAndLock(2 ether, 0, keccak256("fund"));
        vm.prank(audit);
        ledger.releaseFromJob(keccak256("fund"), uint16(BPS));
        assertEq(ledger.insuranceReserveWei(), 2 ether);

        uint256 balBefore = carol.balance;
        bytes32 reason = keccak256("compensation:carol");
        vm.expectEmit(true, false, false, true, address(ledger));
        emit Ledger.ReservePayout(carol, 1.5 ether, reason);

        vm.prank(safe);
        ledger.payoutFromReserve(carol, 1.5 ether, reason);

        assertEq(ledger.insuranceReserveWei(), 0.5 ether);
        assertEq(carol.balance, balBefore + 1.5 ether);
    }

    function test_payoutFromReserve_revertsForUnauthorized() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                carol,
                ledger.GOVERNANCE_ROLE()
            )
        );
        vm.prank(carol);
        ledger.payoutFromReserve(carol, 1, bytes32(0));
    }

    function test_payoutFromReserve_revertsOnInsufficientReserve() public {
        vm.prank(safe);
        vm.expectRevert(
            abi.encodeWithSelector(Ledger.InsufficientReserve.selector, 1 ether, 0)
        );
        ledger.payoutFromReserve(carol, 1 ether, bytes32(0));
    }

    function test_payoutFromReserve_revertsOnZeroRecipient() public {
        vm.prank(safe);
        vm.expectRevert(Ledger.InvalidRecipient.selector);
        ledger.payoutFromReserve(address(0), 0, bytes32(0));
    }

    // ──────────────────────────────────────────────────────────────────
    // updateNetworkTaxBps
    // ──────────────────────────────────────────────────────────────────

    function test_updateNetworkTaxBps_happyPath() public {
        vm.expectEmit(false, false, false, true, address(ledger));
        emit Ledger.NetworkTaxUpdated(100, 250);

        vm.prank(safe);
        ledger.updateNetworkTaxBps(250);
        assertEq(ledger.networkTaxBps(), 250);
    }

    function test_updateNetworkTaxBps_atFloorAndCeiling() public {
        vm.startPrank(safe);
        ledger.updateNetworkTaxBps(ledger.NETWORK_TAX_FLOOR_BPS());
        assertEq(ledger.networkTaxBps(), ledger.NETWORK_TAX_FLOOR_BPS());
        ledger.updateNetworkTaxBps(ledger.NETWORK_TAX_CEILING_BPS());
        assertEq(ledger.networkTaxBps(), ledger.NETWORK_TAX_CEILING_BPS());
        vm.stopPrank();
    }

    function test_updateNetworkTaxBps_revertsBelowFloor() public {
        vm.prank(safe);
        vm.expectRevert(
            abi.encodeWithSelector(Ledger.NetworkTaxOutOfRange.selector, uint16(49))
        );
        ledger.updateNetworkTaxBps(49);
    }

    function test_updateNetworkTaxBps_revertsAboveCeiling() public {
        vm.prank(safe);
        vm.expectRevert(
            abi.encodeWithSelector(Ledger.NetworkTaxOutOfRange.selector, uint16(501))
        );
        ledger.updateNetworkTaxBps(501);
    }

    function test_updateNetworkTaxBps_revertsForUnauthorized() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                carol,
                ledger.GOVERNANCE_ROLE()
            )
        );
        vm.prank(carol);
        ledger.updateNetworkTaxBps(200);
    }

    // ──────────────────────────────────────────────────────────────────
    // UUPS upgrade gating
    // ──────────────────────────────────────────────────────────────────

    function test_upgrade_revertsForUnauthorized() public {
        Ledger newImpl = new Ledger();
        vm.prank(alice);
        vm.expectRevert();
        ledger.upgradeToAndCall(address(newImpl), "");
    }

    function test_upgrade_succeedsForSafe() public {
        Ledger newImpl = new Ledger();
        vm.prank(safe);
        ledger.upgradeToAndCall(address(newImpl), "");
    }

    // ──────────────────────────────────────────────────────────────────
    // Concurrency: lockedWei[worker] tracks across overlapping jobs
    // ──────────────────────────────────────────────────────────────────

    function test_lockedWei_multipleConcurrentJobs() public {
        vm.prank(alice);
        ledger.depositStake{value: 10 ether}();
        vm.prank(bob);
        ledger.depositStake{value: 10 ether}();

        vm.startPrank(orchestrator);
        ledger.lockForJob(alice, bob, keccak256("c1"), 1 ether, 1 ether);
        ledger.lockForJob(alice, bob, keccak256("c2"), 2 ether, 1 ether);
        ledger.lockForJob(alice, bob, keccak256("c3"), 3 ether, 1 ether);
        vm.stopPrank();

        (, uint256 locked) = ledger.getStake(alice);
        assertEq(locked, 6 ether);

        // Settle c2 (mid). Stake released.
        vm.prank(audit);
        ledger.settleJob(keccak256("c2"), 0);
        (, locked) = ledger.getStake(alice);
        assertEq(locked, 4 ether);

        // Full-slash c3.
        vm.prank(audit);
        ledger.releaseFromJob(keccak256("c3"), uint16(BPS));
        (, locked) = ledger.getStake(alice);
        assertEq(locked, 1 ether);

        // Half-slash c1.
        vm.prank(audit);
        ledger.releaseFromJob(keccak256("c1"), 5_000);
        (, locked) = ledger.getStake(alice);
        assertEq(locked, 0);
    }

    // ──────────────────────────────────────────────────────────────────
    // Helpers
    // ──────────────────────────────────────────────────────────────────

    /// @dev Deposits 10 ether for both alice (worker) and bob (publisher),
    ///      then locks `stakeWei` and `grossWei` under `jobId`.
    function _seedAndLock(uint256 stakeWei, uint256 grossWei, bytes32 jobId) internal {
        vm.prank(alice);
        ledger.depositStake{value: 10 ether}();
        vm.prank(bob);
        ledger.depositStake{value: 10 ether}();
        vm.prank(orchestrator);
        ledger.lockForJob(alice, bob, jobId, stakeWei, grossWei);
    }
}
