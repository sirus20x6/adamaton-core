// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Test} from "forge-std/Test.sol";
import {IPoseidonT3, IPoseidonT5} from "../src/interfaces/IPoseidon.sol";

/// @title PoseidonParity
/// @notice Deploys the circomlibjs-generated Poseidon bytecode (from
///         contracts/zk/poseidon_t{3,5}.bin) and asserts its output
///         matches the canonical iden3 test vectors — the SAME
///         vectors pinned on the Go side in
///         p2p/reputation/zk/poseidon_test.go. This is the
///         load-bearing cross-language parity check: if the
///         on-chain Poseidon, the Go Poseidon, and the circom
///         circuit ever disagree, ZK reputation proofs silently
///         fail to verify. All three are anchored to
///         poseidon([1,2]) =
///         7853200120776062878684798364095072458815029376092732009249414926327459813530.
contract PoseidonParityTest is Test {
    IPoseidonT3 internal t3;
    IPoseidonT5 internal t5;

    // The canonical iden3 vectors. Identical to the constants in
    // p2p/reputation/zk/poseidon_test.go.
    uint256 internal constant POSEIDON_1_2 =
        7853200120776062878684798364095072458815029376092732009249414926327459813530;

    function setUp() public {
        t3 = IPoseidonT3(_deployBin("zk/poseidon_t3.bin"));
        t5 = IPoseidonT5(_deployBin("zk/poseidon_t5.bin"));
    }

    function test_poseidonT3_matchesIden3Vector() public view {
        uint256 got = t3.poseidon([uint256(1), uint256(2)]);
        assertEq(got, POSEIDON_1_2, "on-chain Poseidon(1,2) != iden3 vector (Go/circom desync!)");
    }

    function test_poseidonT3_deterministic() public view {
        uint256 a = t3.poseidon([uint256(42), uint256(99)]);
        uint256 b = t3.poseidon([uint256(42), uint256(99)]);
        assertEq(a, b, "Poseidon not deterministic");
    }

    function test_poseidonT3_orderSensitive() public view {
        uint256 ab = t3.poseidon([uint256(1), uint256(2)]);
        uint256 ba = t3.poseidon([uint256(2), uint256(1)]);
        assertTrue(ab != ba, "Poseidon(a,b) == Poseidon(b,a); must be order-sensitive for Merkle paths");
    }

    function test_poseidonT5_distinguishesInputs() public view {
        uint256 base = t5.poseidon([uint256(1), uint256(2), uint256(3), uint256(4)]);
        uint256 diff = t5.poseidon([uint256(1), uint256(2), uint256(3), uint256(5)]);
        assertTrue(base != diff, "PoseidonT5 ignored the 4th input");
        // Determinism.
        uint256 base2 = t5.poseidon([uint256(1), uint256(2), uint256(3), uint256(4)]);
        assertEq(base, base2, "PoseidonT5 not deterministic");
    }

    /// @dev Deploy a contract from raw creation bytecode stored in a
    ///      .bin file (0x-prefixed hex). The circomlibjs output is
    ///      runtime-deployable creation code, so a plain CREATE
    ///      works.
    function _deployBin(string memory path) internal returns (address deployed) {
        string memory hexStr = vm.readFile(path);
        bytes memory code = vm.parseBytes(hexStr);
        assembly {
            deployed := create(0, add(code, 0x20), mload(code))
        }
        require(deployed != address(0), "Poseidon deploy failed");
    }
}
