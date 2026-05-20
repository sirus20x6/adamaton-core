// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Test} from "forge-std/Test.sol";
import {IncrementalMerkleTree} from "../src/IncrementalMerkleTree.sol";
import {IPoseidonT3} from "../src/interfaces/IPoseidon.sol";

/// @title IncrementalMerkleTreeParity
/// @notice The load-bearing test for the Phase 8.3 audit accumulator:
///         the on-chain Tornado-style IMT root MUST equal the Go
///         p2p/reputation/zk.PoseidonTree root for the same leaf
///         sequence, which in turn matches what the circom Merkle
///         gadget computes. A mismatch means workers' inclusion
///         proofs silently fail to verify.
///
///         Reference roots were computed by the Go side at depth 20
///         (see the generator in the PR description) and hardcoded
///         here. If the IMT's incremental logic, the zero-ladder, or
///         the Poseidon pair-order ever drifts from Go, these
///         assertions fail loud.
contract IncrementalMerkleTreeParityTest is Test {
    IncrementalMerkleTree internal tree;

    // Go p2p/reputation/zk.PoseidonTree.Root() for an empty depth-20
    // tree.
    uint256 internal constant EMPTY_ROOT =
        15019797232609675441998260052101280400536945603062888308240081994073687793470;

    // Go PoseidonTree.Root() after inserting leaves [1, 2, 3] at
    // depth 20.
    uint256 internal constant ROOT_1_2_3 =
        16515060687372586954005116708756701165858436250976413590478766624125142800848;

    function setUp() public {
        address poseidonT3 = _deployBin("zk/poseidon_t3.bin");
        tree = new IncrementalMerkleTree(IPoseidonT3(poseidonT3));
    }

    function test_emptyRoot_matchesGo() public view {
        assertEq(tree.root(), EMPTY_ROOT, "empty IMT root != Go PoseidonTree empty root");
        assertEq(tree.nextLeafIndex(), 0, "fresh tree should have nextLeafIndex 0");
    }

    function test_insert123_rootMatchesGo() public {
        uint256 i0 = tree.insertLeaf(1);
        uint256 i1 = tree.insertLeaf(2);
        uint256 i2 = tree.insertLeaf(3);
        assertEq(i0, 0, "leaf 1 index");
        assertEq(i1, 1, "leaf 2 index");
        assertEq(i2, 2, "leaf 3 index");
        assertEq(tree.root(), ROOT_1_2_3, "IMT root after [1,2,3] != Go PoseidonTree root");
    }

    function test_insert_movesRootEachTime() public {
        uint256 r0 = tree.root();
        tree.insertLeaf(42);
        uint256 r1 = tree.root();
        assertTrue(r0 != r1, "root unchanged after first insert");
        tree.insertLeaf(43);
        uint256 r2 = tree.root();
        assertTrue(r1 != r2, "root unchanged after second insert");
    }

    function test_leafAppendedEvent() public {
        vm.expectEmit(true, false, false, false, address(tree));
        // Only the indexed `index` topic is checked (4th arg false =
        // don't match data) because the root value is what we're NOT
        // hardcoding here; the parity tests above pin the root.
        emit IncrementalMerkleTree.LeafAppended(0, 0, 0);
        tree.insertLeaf(99);
    }

    function _deployBin(string memory path) internal returns (address deployed) {
        string memory hexStr = vm.readFile(path);
        bytes memory code = vm.parseBytes(hexStr);
        assembly {
            deployed := create(0, add(code, 0x20), mload(code))
        }
        require(deployed != address(0), "Poseidon deploy failed");
    }
}
