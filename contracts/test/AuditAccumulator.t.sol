// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Test} from "forge-std/Test.sol";
import {ERC1967Proxy} from "@openzeppelin/contracts/proxy/ERC1967/ERC1967Proxy.sol";
import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {MessageHashUtils} from "@openzeppelin/contracts/utils/cryptography/MessageHashUtils.sol";
import {Audit} from "../src/Audit.sol";
import {IPoseidonT3, IPoseidonT5} from "../src/interfaces/IPoseidon.sol";

/// @notice Minimal Ledger/Federation stubs — postOutcome doesn't call
///         them (only finalize does), so empty bodies suffice. The
///         accumulator path runs entirely inside postOutcome.
contract NoopLedger {
    function releaseFromJob(bytes32, uint16) external pure returns (uint256, uint256) {
        return (0, 0);
    }

    function settleJob(bytes32, uint16) external pure returns (uint256) {
        return 0;
    }
}

contract NoopFederation {
    function onAuditOutcome(bytes32, address, bool, int16) external {}
    function repayCredit(address, address, uint256) external {}
}

/// @notice Registry stub exposing only idCommOfNode. Mirrors the real
///         Registry's revert-on-unminted behaviour so the Audit
///         try/catch path is exercised.
contract MockRegistry {
    mapping(address => bytes32) public idComm;
    mapping(address => bool) public minted;

    error NotMinted(address node);

    function set(address node, bytes32 c) external {
        minted[node] = true;
        idComm[node] = c;
    }

    function idCommOfNode(address node) external view returns (bytes32) {
        if (!minted[node]) revert NotMinted(node);
        return idComm[node];
    }
}

/// @title AuditAccumulator
/// @notice Asserts the on-chain audit accumulator (Audit.sol PR 4b-2c)
///         produces the SAME root as the Go-side PoseidonTree
///         (p2p/reputation/zk) the worker reconstructs. The reference
///         roots below are Go-computed for:
///           leaf0 = PoseidonLeaf(jobId=1234, idComm=22222, pass=true,  sev=100)
///           leaf1 = PoseidonLeaf(jobId=5678, idComm=22222, pass=false, sev=4000)
///         If the on-chain Poseidon, the Go Poseidon, or the circuit
///         ever disagree on field reduction or pair-hash order, this
///         test fails — exactly the silent-proof-failure we must catch.
contract AuditAccumulatorTest is Test {
    using MessageHashUtils for bytes32;

    Audit internal audit;
    MockRegistry internal registry;
    address internal safe = address(0x5AFE);

    uint256 internal v1Pk = 0xA1;
    uint256 internal v2Pk = 0xA2;
    address internal v1;
    address internal v2;

    address internal worker = address(0x600D);
    bytes32 internal constant WORKER_IDCOMM = bytes32(uint256(22222));

    // Go reference roots (p2p/reputation/zk.PoseidonTree).
    uint256 internal constant ROOT_1LEAF =
        327537472717235348579216338818895345059953458256921507965740054242216982238;
    uint256 internal constant LEAF0 =
        21310976338326738940541103711337320089885513918622036891761826758579420970114;
    uint256 internal constant ROOT_2LEAF =
        7401942625949692079495032049871572655761113123582922766501938845723258116128;

    function setUp() public {
        v1 = vm.addr(v1Pk);
        v2 = vm.addr(v2Pk);

        Audit impl = new Audit();
        bytes memory initData = abi.encodeCall(
            Audit.initialize, (safe, address(new NoopLedger()), address(new NoopFederation()), uint8(2))
        );
        audit = Audit(address(new ERC1967Proxy(address(impl), initData)));

        registry = new MockRegistry();
        registry.set(worker, WORKER_IDCOMM);

        address t3 = _deployBin("zk/poseidon_t3.bin");
        address t5 = _deployBin("zk/poseidon_t5.bin");

        vm.startPrank(safe);
        audit.initializeAccumulator(address(registry), IPoseidonT3(t3), IPoseidonT5(t5));
        audit.grantRole(audit.VERIFIER_ROLE(), v1);
        audit.grantRole(audit.VERIFIER_ROLE(), v2);
        vm.stopPrank();
    }

    // ──────────────────────────────────────────────────────────────────
    // Parity: on-chain accumulator root == Go PoseidonTree root
    // ──────────────────────────────────────────────────────────────────

    function test_emptyRoot_isZeroLadderRoot() public view {
        // Before any leaf, the root is the all-empty-tree root, which is
        // non-zero (Poseidon zero ladder), and nextLeafIndex is 0.
        assertEq(audit.accNextLeafIndex(), 0);
        assertTrue(audit.accumulatorRoot() != bytes32(0));
    }

    function test_postOutcome_appendsLeaf_matchesGoRoot() public {
        _postValid(bytes32(uint256(1234)), worker, 9_500, true, int16(100));
        assertEq(audit.accNextLeafIndex(), 1);
        assertEq(uint256(audit.accumulatorRoot()), ROOT_1LEAF, "1-leaf root != Go reference");
    }

    function test_postOutcome_emitsLeafAppended() public {
        vm.expectEmit(true, false, false, true, address(audit));
        emit Audit.AccumulatorLeafAppended(0, LEAF0, ROOT_1LEAF, bytes32(uint256(1234)));
        _postValid(bytes32(uint256(1234)), worker, 9_500, true, int16(100));
    }

    function test_twoLeaves_matchGoRoot() public {
        _postValid(bytes32(uint256(1234)), worker, 9_500, true, int16(100));
        _postValid(bytes32(uint256(5678)), worker, 4_000, false, int16(4000));
        assertEq(audit.accNextLeafIndex(), 2);
        assertEq(uint256(audit.accumulatorRoot()), ROOT_2LEAF, "2-leaf root != Go reference");
    }

    // ──────────────────────────────────────────────────────────────────
    // Skip paths — posting never reverts on the accumulator
    // ──────────────────────────────────────────────────────────────────

    function test_unregisteredWorker_skipsAppend() public {
        // bob has no idComm registered (MockRegistry reverts NotMinted).
        address bob = address(0xB0B);
        bytes32 rootBefore = audit.accumulatorRoot();
        _postValid(bytes32(uint256(99)), bob, 9_500, true, int16(0));
        assertEq(audit.accNextLeafIndex(), 0, "no leaf for unregistered worker");
        assertEq(audit.accumulatorRoot(), rootBefore, "root unchanged");
    }

    function test_zeroIdComm_skipsAppend() public {
        address carol = address(0xCA401);
        registry.set(carol, bytes32(0)); // minted but idComm not set
        bytes32 rootBefore = audit.accumulatorRoot();
        _postValid(bytes32(uint256(7)), carol, 9_500, true, int16(0));
        assertEq(audit.accNextLeafIndex(), 0);
        assertEq(audit.accumulatorRoot(), rootBefore);
    }

    function test_dormantAccumulator_skipsAppend() public {
        // A fresh Audit WITHOUT initializeAccumulator must still post.
        Audit impl = new Audit();
        bytes memory initData = abi.encodeCall(
            Audit.initialize, (safe, address(new NoopLedger()), address(new NoopFederation()), uint8(2))
        );
        Audit fresh = Audit(address(new ERC1967Proxy(address(impl), initData)));
        vm.startPrank(safe);
        fresh.grantRole(fresh.VERIFIER_ROLE(), v1);
        fresh.grantRole(fresh.VERIFIER_ROLE(), v2);
        vm.stopPrank();

        bytes32 jobId = bytes32(uint256(1234));
        bytes32 d = _digestFor(fresh, jobId, worker, 9_500, true, int16(100));
        address[] memory verifiers = new address[](2);
        verifiers[0] = v1;
        verifiers[1] = v2;
        bytes[] memory sigs = new bytes[](2);
        sigs[0] = _sign(v1Pk, d);
        sigs[1] = _sign(v2Pk, d);
        fresh.postOutcome(jobId, worker, 9_500, true, int16(100), verifiers, sigs);

        assertEq(fresh.accNextLeafIndex(), 0);
        assertEq(fresh.accumulatorRoot(), bytes32(0), "dormant accumulator root stays 0");
    }

    // ──────────────────────────────────────────────────────────────────
    // initializeAccumulator gating
    // ──────────────────────────────────────────────────────────────────

    function test_initializeAccumulator_cannotRunTwice() public {
        vm.prank(safe);
        vm.expectRevert(); // InvalidInitialization (reinitializer v2 spent)
        audit.initializeAccumulator(address(registry), IPoseidonT3(address(1)), IPoseidonT5(address(2)));
    }

    function test_initializeAccumulator_revertsForNonUpgrader() public {
        Audit impl = new Audit();
        bytes memory initData = abi.encodeCall(
            Audit.initialize, (safe, address(new NoopLedger()), address(new NoopFederation()), uint8(2))
        );
        Audit fresh = Audit(address(new ERC1967Proxy(address(impl), initData)));
        // Cache the role first — calling fresh.UPGRADER_ROLE() inside the
        // expectRevert args would otherwise consume the prank below.
        bytes32 upgraderRole = fresh.UPGRADER_ROLE();
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                address(0xBAD),
                upgraderRole
            )
        );
        vm.prank(address(0xBAD));
        fresh.initializeAccumulator(address(registry), IPoseidonT3(address(1)), IPoseidonT5(address(2)));
    }

    // ──────────────────────────────────────────────────────────────────
    // Helpers
    // ──────────────────────────────────────────────────────────────────

    function _digestFor(
        Audit a,
        bytes32 jobId,
        address worker_,
        uint16 simBps,
        bool pass,
        int16 sevBps
    ) internal view returns (bytes32) {
        return keccak256(
            abi.encode(block.chainid, address(a), jobId, worker_, simBps, pass, sevBps)
        ).toEthSignedMessageHash();
    }

    function _sign(uint256 pk, bytes32 digest) internal pure returns (bytes memory) {
        (uint8 v, bytes32 r, bytes32 s) = vm.sign(pk, digest);
        return abi.encodePacked(r, s, v);
    }

    function _postValid(bytes32 jobId, address worker_, uint16 simBps, bool pass, int16 sevBps)
        internal
    {
        bytes32 d = _digestFor(audit, jobId, worker_, simBps, pass, sevBps);
        address[] memory verifiers = new address[](2);
        verifiers[0] = v1;
        verifiers[1] = v2;
        bytes[] memory sigs = new bytes[](2);
        sigs[0] = _sign(v1Pk, d);
        sigs[1] = _sign(v2Pk, d);
        audit.postOutcome(jobId, worker_, simBps, pass, sevBps, verifiers, sigs);
    }

    function _deployBin(string memory path) internal returns (address deployed) {
        bytes memory code = vm.parseBytes(vm.readFile(path));
        assembly {
            deployed := create(0, add(code, 0x20), mload(code))
        }
        require(deployed != address(0), "Poseidon deploy failed");
    }
}
