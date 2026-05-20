// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Test} from "forge-std/Test.sol";
import {ERC1967Proxy} from "@openzeppelin/contracts/proxy/ERC1967/ERC1967Proxy.sol";
import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {Registry} from "../src/Registry.sol";
import {IRegistry} from "../src/interfaces/IRegistry.sol";

contract RegistryTest is Test {
    Registry internal registry;
    address internal safe = address(0x5AFE);
    address internal federation = address(0xFED);
    address internal alice = address(0xA11CE);
    address internal bob = address(0xB0B);

    function setUp() public {
        Registry impl = new Registry();
        bytes memory initData = abi.encodeCall(Registry.initialize, (safe, federation));
        ERC1967Proxy proxy = new ERC1967Proxy(address(impl), initData);
        registry = Registry(address(proxy));
    }

    // ──────────────────────────────────────────────────────────────────
    // Initialization
    // ──────────────────────────────────────────────────────────────────

    function test_initialize_setsRoles() public view {
        assertTrue(registry.hasRole(registry.DEFAULT_ADMIN_ROLE(), safe));
        assertTrue(registry.hasRole(registry.UPGRADER_ROLE(), safe));
        assertTrue(registry.hasRole(registry.METADATA_ROLE(), safe));
        assertTrue(registry.hasRole(registry.FEDERATION_ROLE(), federation));
    }

    function test_initialize_revertsOnZeroSafe() public {
        Registry impl = new Registry();
        bytes memory initData = abi.encodeCall(Registry.initialize, (address(0), federation));
        vm.expectRevert(bytes("safe=0"));
        new ERC1967Proxy(address(impl), initData);
    }

    function test_initialize_acceptsZeroFederation() public {
        Registry impl = new Registry();
        bytes memory initData = abi.encodeCall(Registry.initialize, (safe, address(0)));
        ERC1967Proxy proxy = new ERC1967Proxy(address(impl), initData);
        Registry r = Registry(address(proxy));
        assertFalse(r.hasRole(r.FEDERATION_ROLE(), address(0)));
    }

    function test_initialize_cannotReinit() public {
        vm.expectRevert();
        registry.initialize(safe, federation);
    }

    // ──────────────────────────────────────────────────────────────────
    // Mint
    // ──────────────────────────────────────────────────────────────────

    function test_mintIdentity_happyPath() public {
        bytes32 proof = keccak256("donation-proof-alice");

        vm.expectEmit(true, true, false, true, address(registry));
        emit Registry.IdentityMinted(alice, 1, proof);

        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, proof);

        assertEq(tokenId, 1);
        assertEq(registry.ownerOf(tokenId), alice);
        assertEq(registry.tokenOf(alice), tokenId);
        assertEq(registry.nodeOf(tokenId), alice);
        assertTrue(registry.isMinted(alice));
        assertFalse(registry.isMinted(bob));
    }

    function test_mintIdentity_revertsForUnauthorized() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                alice,
                registry.FEDERATION_ROLE()
            )
        );
        vm.prank(alice);
        registry.mintIdentity(alice, bytes32(0));
    }

    function test_mintIdentity_revertsOnZeroNode() public {
        vm.prank(federation);
        vm.expectRevert(bytes("node=0"));
        registry.mintIdentity(address(0), bytes32(0));
    }

    function test_mintIdentity_revertsOnDoubleMint() public {
        vm.startPrank(federation);
        registry.mintIdentity(alice, bytes32(0));
        vm.expectRevert(abi.encodeWithSelector(Registry.AlreadyMinted.selector, alice));
        registry.mintIdentity(alice, bytes32("v2"));
        vm.stopPrank();
    }

    function test_mintIdentity_incrementsTokenId() public {
        vm.startPrank(federation);
        uint256 t1 = registry.mintIdentity(alice, bytes32(0));
        uint256 t2 = registry.mintIdentity(bob, bytes32(0));
        vm.stopPrank();
        assertEq(t1, 1);
        assertEq(t2, 2);
    }

    // ──────────────────────────────────────────────────────────────────
    // Burn
    // ──────────────────────────────────────────────────────────────────

    function test_burnIdentity_happyPath() public {
        vm.startPrank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));

        vm.expectEmit(true, true, false, true, address(registry));
        emit Registry.IdentityBurned(alice, tokenId);

        registry.burnIdentity(tokenId);
        vm.stopPrank();

        assertFalse(registry.isMinted(alice));
        vm.expectRevert(abi.encodeWithSelector(Registry.NotMinted.selector, alice));
        registry.tokenOf(alice);
        vm.expectRevert(abi.encodeWithSelector(Registry.TokenDoesNotExist.selector, tokenId));
        registry.nodeOf(tokenId);
    }

    function test_burnIdentity_revertsForUnauthorized() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));

        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                alice,
                registry.FEDERATION_ROLE()
            )
        );
        vm.prank(alice);
        registry.burnIdentity(tokenId);
    }

    function test_burnIdentity_revertsOnUnknownToken() public {
        vm.prank(federation);
        vm.expectRevert(abi.encodeWithSelector(Registry.TokenDoesNotExist.selector, 42));
        registry.burnIdentity(42);
    }

    function test_burnIdentity_allowsRemint() public {
        vm.startPrank(federation);
        uint256 t1 = registry.mintIdentity(alice, bytes32(0));
        registry.burnIdentity(t1);
        uint256 t2 = registry.mintIdentity(alice, bytes32(0));
        vm.stopPrank();
        assertGt(t2, t1);
        assertTrue(registry.isMinted(alice));
    }

    // ──────────────────────────────────────────────────────────────────
    // Soulbound enforcement
    // ──────────────────────────────────────────────────────────────────

    function test_transferFrom_reverts() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));

        vm.prank(alice);
        vm.expectRevert(Registry.Soulbound.selector);
        registry.transferFrom(alice, bob, tokenId);
    }

    function test_safeTransferFrom_reverts() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));

        vm.prank(alice);
        vm.expectRevert(Registry.Soulbound.selector);
        registry.safeTransferFrom(alice, bob, tokenId);
    }

    function test_approve_reverts() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));

        vm.prank(alice);
        vm.expectRevert(Registry.Soulbound.selector);
        registry.approve(bob, tokenId);
    }

    function test_setApprovalForAll_reverts() public {
        vm.prank(alice);
        vm.expectRevert(Registry.Soulbound.selector);
        registry.setApprovalForAll(bob, true);
    }

    // ──────────────────────────────────────────────────────────────────
    // Reserved metadata fields (v1.1 / v1.2)
    // ──────────────────────────────────────────────────────────────────

    function test_commitmentRoot_defaultZero() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));
        assertEq(registry.commitmentRootOf(tokenId), bytes32(0));
    }

    function test_setCommitmentRoot_happyPath() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));

        bytes32 root = keccak256("merkle-root");
        vm.expectEmit(true, false, false, true, address(registry));
        emit Registry.CommitmentRootUpdated(tokenId, bytes32(0), root);

        vm.prank(safe);
        registry.setCommitmentRoot(tokenId, root);
        assertEq(registry.commitmentRootOf(tokenId), root);
    }

    function test_setCommitmentRoot_revertsForUnauthorized() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));
        vm.expectRevert();
        vm.prank(alice);
        registry.setCommitmentRoot(tokenId, bytes32("x"));
    }

    function test_setCommitmentRoot_revertsOnUnknownToken() public {
        vm.prank(safe);
        vm.expectRevert(abi.encodeWithSelector(Registry.TokenDoesNotExist.selector, 99));
        registry.setCommitmentRoot(99, bytes32("x"));
    }

    function test_stealthMetaAddress_defaultEmpty() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));
        bytes memory m = registry.stealthMetaAddressOf(tokenId);
        assertEq(m.length, 0);
    }

    function test_setStealthMetaAddress_happyPath() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));

        bytes memory meta = hex"010203040506";
        vm.expectEmit(true, false, false, true, address(registry));
        emit Registry.StealthMetaAddressUpdated(tokenId);

        vm.prank(safe);
        registry.setStealthMetaAddress(tokenId, meta);
        assertEq(registry.stealthMetaAddressOf(tokenId), meta);
    }

    function test_setStealthMetaAddress_revertsForUnauthorized() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));
        vm.expectRevert();
        vm.prank(alice);
        registry.setStealthMetaAddress(tokenId, hex"00");
    }

    // ──────────────────────────────────────────────────────────────────
    // idComm (Phase 8.3 PR 7) — self-service Semaphore identity commitment
    // ──────────────────────────────────────────────────────────────────

    function test_idComm_defaultZero() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));
        assertEq(registry.idCommOf(tokenId), bytes32(0));
        assertEq(registry.idCommOfNode(alice), bytes32(0));
    }

    function test_registerIdComm_happyPath() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));

        bytes32 idComm = keccak256("alice-idComm");
        vm.expectEmit(true, false, false, true, address(registry));
        emit Registry.IdCommRegistered(tokenId, bytes32(0), idComm);

        vm.prank(alice);
        registry.registerIdComm(idComm);

        assertEq(registry.idCommOf(tokenId), idComm);
        assertEq(registry.idCommOfNode(alice), idComm);
    }

    function test_registerIdComm_rotationAllowed() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));

        bytes32 first = keccak256("first");
        bytes32 second = keccak256("second");

        vm.prank(alice);
        registry.registerIdComm(first);

        vm.expectEmit(true, false, false, true, address(registry));
        emit Registry.IdCommRegistered(tokenId, first, second);
        vm.prank(alice);
        registry.registerIdComm(second);

        assertEq(registry.idCommOf(tokenId), second);
    }

    function test_registerIdComm_revertsOnZero() public {
        vm.prank(federation);
        registry.mintIdentity(alice, bytes32(0));
        vm.prank(alice);
        vm.expectRevert(Registry.ZeroIdComm.selector);
        registry.registerIdComm(bytes32(0));
    }

    function test_registerIdComm_revertsForNonHolder() public {
        // bob has no minted identity.
        vm.prank(bob);
        vm.expectRevert(abi.encodeWithSelector(Registry.NotMinted.selector, bob));
        registry.registerIdComm(keccak256("bob"));
    }

    function test_idCommOf_revertsOnUnknownToken() public {
        vm.expectRevert(abi.encodeWithSelector(Registry.TokenDoesNotExist.selector, 7));
        registry.idCommOf(7);
    }

    function test_idCommOfNode_revertsForUnminted() public {
        vm.expectRevert(abi.encodeWithSelector(Registry.NotMinted.selector, bob));
        registry.idCommOfNode(bob);
    }

    function test_burnIdentity_clearsIdComm() public {
        vm.prank(federation);
        uint256 tokenId = registry.mintIdentity(alice, bytes32(0));
        vm.prank(alice);
        registry.registerIdComm(keccak256("alice"));

        vm.prank(federation);
        registry.burnIdentity(tokenId);

        // Re-mint reuses a fresh tokenId; the old idComm must not leak.
        vm.prank(federation);
        uint256 t2 = registry.mintIdentity(alice, bytes32(0));
        assertEq(registry.idCommOf(t2), bytes32(0));
    }

    // ──────────────────────────────────────────────────────────────────
    // UUPS upgrade gating
    // ──────────────────────────────────────────────────────────────────

    function test_upgrade_revertsForUnauthorized() public {
        Registry newImpl = new Registry();
        vm.prank(alice);
        vm.expectRevert();
        registry.upgradeToAndCall(address(newImpl), "");
    }

    function test_upgrade_succeedsForSafe() public {
        Registry newImpl = new Registry();
        vm.prank(safe);
        registry.upgradeToAndCall(address(newImpl), "");
    }

    // ──────────────────────────────────────────────────────────────────
    // ERC165
    // ──────────────────────────────────────────────────────────────────

    function test_supportsInterface() public view {
        // ERC721
        assertTrue(registry.supportsInterface(0x80ac58cd));
        // AccessControl
        assertTrue(registry.supportsInterface(type(IAccessControl).interfaceId));
        // ERC165 itself
        assertTrue(registry.supportsInterface(0x01ffc9a7));
    }
}
