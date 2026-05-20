// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {IPoseidonT3} from "./interfaces/IPoseidon.sol";

/// @title IncrementalMerkleTree
/// @notice Append-only Poseidon Merkle tree (Tornado-style) for the
///         Phase 8.3 audit accumulator. Each Audit outcome appends
///         one leaf; workers prove inclusion in this tree via the ZK
///         reputation circuit (ADR-003). Fixed depth (TREE_DEPTH);
///         O(depth) Poseidon hashes per insert.
/// @dev    Root parity with the Go side (p2p/reputation/zk.PoseidonTree)
///         is asserted by test/IncrementalMerkleTreeParity.t.sol against
///         a Go-computed reference. The zero-ladder + pair-hash order
///         match the Go tree + the circom Merkle gadget bit-for-bit.
///
///         This is a reusable base; Audit.sol (PR 4b-2c) embeds an
///         instance + appends on postOutcome. Kept standalone here so
///         the tree logic can be tested in isolation before the
///         Audit UUPS upgrade.
contract IncrementalMerkleTree {
    /// @notice Tree depth. 2^20 = 1,048,576 leaves; matches
    ///         p2p/reputation/zk.TreeDepth and the circuit's depth.
    uint256 public constant TREE_DEPTH = 20;

    /// @notice Maximum leaf count before the tree is full.
    uint256 public constant MAX_LEAVES = 1 << TREE_DEPTH;

    /// @notice The 2-input Poseidon hash used for every internal node.
    IPoseidonT3 public immutable poseidon;

    /// @notice filledSubtrees[i] caches the left-sibling hash at level
    ///         i that the next insert will pair against. Tornado's
    ///         O(depth) insert trick.
    mapping(uint256 => uint256) public filledSubtrees;

    /// @notice zeros[i] is the hash of an all-empty subtree of depth i.
    ///         zeros[0] = 0 (the empty-leaf sentinel); zeros[i] =
    ///         Poseidon(zeros[i-1], zeros[i-1]).
    mapping(uint256 => uint256) public zeros;

    /// @notice Index the next inserted leaf will occupy.
    uint256 public nextLeafIndex;

    /// @notice The current Merkle root.
    uint256 public root;

    error TreeFull();

    event LeafAppended(uint256 indexed index, uint256 leaf, uint256 newRoot);

    /// @param poseidonT3 Deployed PoseidonT3 (2-input) contract — the
    ///        circomlibjs bytecode from contracts/zk/poseidon_t3.bin.
    constructor(IPoseidonT3 poseidonT3) {
        poseidon = poseidonT3;

        // Build the zero ladder + seed filledSubtrees with it so the
        // first inserts pair against the correct empty subtrees.
        uint256 current = 0; // zeros[0] = empty-leaf sentinel
        zeros[0] = current;
        filledSubtrees[0] = current;
        for (uint256 i = 1; i < TREE_DEPTH; i++) {
            current = poseidon.poseidon([current, current]);
            zeros[i] = current;
            filledSubtrees[i] = current;
        }
        // Root of a fully-empty tree = Poseidon(zeros[D-1], zeros[D-1]).
        root = poseidon.poseidon([current, current]);
    }

    /// @notice Append `leaf` to the tree and update the root. Returns
    ///         the leaf's index. Reverts TreeFull at capacity.
    /// @dev    Standard Tornado incremental insert: walk up the tree,
    ///         pairing the running hash with either the cached
    ///         filledSubtree (when we're a right child) or the zero
    ///         subtree (when we're a left child, caching ourselves for
    ///         the next insert).
    function _insert(uint256 leaf) internal returns (uint256 index) {
        index = nextLeafIndex;
        if (index >= MAX_LEAVES) revert TreeFull();

        uint256 currentIndex = index;
        uint256 currentHash = leaf;
        uint256 left;
        uint256 right;
        for (uint256 i = 0; i < TREE_DEPTH; i++) {
            if (currentIndex % 2 == 0) {
                // Left child: pair against the empty subtree on the
                // right, and cache ourselves for our future right
                // sibling.
                left = currentHash;
                right = zeros[i];
                filledSubtrees[i] = currentHash;
            } else {
                // Right child: pair against the cached left sibling.
                left = filledSubtrees[i];
                right = currentHash;
            }
            currentHash = poseidon.poseidon([left, right]);
            currentIndex /= 2;
        }

        root = currentHash;
        nextLeafIndex = index + 1;
        emit LeafAppended(index, leaf, currentHash);
        return index;
    }

    /// @notice Public test/integration entrypoint. The Audit
    ///         integration (PR 4b-2c) calls _insert from within
    ///         postOutcome with access control; this exposed wrapper
    ///         lets the standalone tree be exercised + parity-tested
    ///         without that gating. Audit.sol overrides access by
    ///         NOT inheriting this — it calls _insert directly.
    function insertLeaf(uint256 leaf) external returns (uint256) {
        return _insert(leaf);
    }
}
