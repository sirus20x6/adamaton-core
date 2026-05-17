// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Test} from "forge-std/Test.sol";
import {ERC1967Proxy} from "@openzeppelin/contracts/proxy/ERC1967/ERC1967Proxy.sol";
import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {Federation} from "../src/Federation.sol";
import {Registry} from "../src/Registry.sol";
import {IFederation} from "../src/interfaces/IFederation.sol";
import {IRegistry} from "../src/interfaces/IRegistry.sol";

contract FederationTest is Test {
    Federation internal fed;
    Registry internal registry;

    address internal safe = address(0x5AFE);
    address internal auditor = address(0xA4D17);
    address internal orchestrator = address(0x07C);
    address internal alice = address(0xA11CE);
    address internal bob = address(0xB0B);
    address internal carol = address(0xCAFE);
    address internal pubP = address(0xBEEF); // a publisher / creditor

    // 0.01 ETH — the suggested default `minIdentityCreationDonation`.
    uint256 internal constant MIN_DONATION = 0.01 ether;

    function setUp() public {
        // Deploy Registry first (Federation address still unknown — will
        // grant FEDERATION_ROLE after both proxies exist).
        Registry rImpl = new Registry();
        bytes memory rInit = abi.encodeCall(Registry.initialize, (safe, address(0)));
        ERC1967Proxy rProxy = new ERC1967Proxy(address(rImpl), rInit);
        registry = Registry(address(rProxy));

        // Deploy Federation.
        Federation fImpl = new Federation();
        bytes memory fInit =
            abi.encodeCall(Federation.initialize, (safe, address(registry), MIN_DONATION));
        ERC1967Proxy fProxy = new ERC1967Proxy(address(fImpl), fInit);
        fed = Federation(address(fProxy));

        // Grant the privileged roles the tests need.
        vm.startPrank(safe);
        fed.grantRole(fed.AUDIT_ROLE(), auditor);
        fed.grantRole(fed.ORCHESTRATOR_ROLE(), orchestrator);
        registry.grantRole(registry.FEDERATION_ROLE(), address(fed));
        vm.stopPrank();
    }

    // ──────────────────────────────────────────────────────────────────
    // Initialization
    // ──────────────────────────────────────────────────────────────────

    function test_initialize_setsRolesAndState() public view {
        assertTrue(fed.hasRole(fed.DEFAULT_ADMIN_ROLE(), safe));
        assertTrue(fed.hasRole(fed.UPGRADER_ROLE(), safe));
        assertTrue(fed.hasRole(fed.GENESIS_ROLE(), safe));
        assertEq(fed.registry(), address(registry));
        assertEq(fed.minIdentityCreationDonationWei(), MIN_DONATION);
        assertEq(fed.soloRepCapWei(), 0.01 ether);
        assertFalse(fed.genesisDone());
    }

    function test_initialize_revertsOnZeroSafe() public {
        Federation impl = new Federation();
        bytes memory initData =
            abi.encodeCall(Federation.initialize, (address(0), address(registry), MIN_DONATION));
        vm.expectRevert(bytes("safe=0"));
        new ERC1967Proxy(address(impl), initData);
    }

    function test_initialize_revertsOnZeroRegistry() public {
        Federation impl = new Federation();
        bytes memory initData =
            abi.encodeCall(Federation.initialize, (safe, address(0), MIN_DONATION));
        vm.expectRevert(bytes("registry=0"));
        new ERC1967Proxy(address(impl), initData);
    }

    function test_initialize_cannotReinit() public {
        vm.expectRevert();
        fed.initialize(safe, address(registry), MIN_DONATION);
    }

    // ──────────────────────────────────────────────────────────────────
    // Genesis (one-shot)
    // ──────────────────────────────────────────────────────────────────

    function test_bootstrapGenesis_happyPath() public {
        vm.expectEmit(true, false, false, true, address(fed));
        emit Federation.GenesisBootstrapped(alice, 100, 1 ether);

        vm.prank(safe);
        fed.bootstrapGenesis(alice, 100, 1 ether);

        assertTrue(fed.genesisDone());
        assertFalse(fed.hasRole(fed.GENESIS_ROLE(), safe));

        (
            int256 earnedScore,
            uint256 donatedVerified,
            int256 poolEndorsement,
            uint32 defaults
        ) = fed.reputations(alice);
        assertEq(earnedScore, 100);
        assertEq(donatedVerified, 1 ether);
        assertEq(poolEndorsement, 0);
        assertEq(defaults, 0);
    }

    function test_bootstrapGenesis_revertsOnSecondCall() public {
        vm.startPrank(safe);
        fed.bootstrapGenesis(alice, 100, 1 ether);
        // GENESIS_ROLE was revoked on the first call. Re-grant so the next
        // revert is for `GenesisAlreadyDone`, not AccessControl.
        fed.grantRole(fed.GENESIS_ROLE(), safe);
        vm.expectRevert(Federation.GenesisAlreadyDone.selector);
        fed.bootstrapGenesis(bob, 200, 2 ether);
        vm.stopPrank();
    }

    function test_bootstrapGenesis_revertsForUnauthorized() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                alice,
                fed.GENESIS_ROLE()
            )
        );
        vm.prank(alice);
        fed.bootstrapGenesis(alice, 100, 1 ether);
    }

    function test_bootstrapGenesis_revokesGenesisRole() public {
        vm.prank(safe);
        fed.bootstrapGenesis(alice, 100, 1 ether);
        assertFalse(fed.hasRole(fed.GENESIS_ROLE(), safe));
    }

    // ──────────────────────────────────────────────────────────────────
    // Pools
    // ──────────────────────────────────────────────────────────────────

    function test_registerPool_happyPath() public {
        vm.recordLogs();
        vm.prank(alice);
        bytes32 poolId = fed.registerPool(500, true);

        (
            address operator,
            uint16 taxBps,
            uint8 tier,
            bool kyc,
            uint256 totalStake,
            uint256 volume
        ) = fed.pools(poolId);
        assertEq(operator, alice);
        assertEq(taxBps, 500);
        assertEq(tier, 1);
        assertTrue(kyc);
        assertEq(totalStake, 0);
        assertEq(volume, 0);
        assertEq(fed.poolTaxBps(poolId), 500);
    }

    function test_registerPool_revertsOnExcessiveTax() public {
        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(Federation.PoolTaxTooHigh.selector, 2_001));
        fed.registerPool(2_001, false);
    }

    function test_registerPool_acceptsBoundaryTax() public {
        vm.prank(alice);
        bytes32 poolId = fed.registerPool(2_000, false);
        assertEq(fed.poolTaxBps(poolId), 2_000);
    }

    function test_joinPool_happyPath() public {
        vm.prank(alice);
        bytes32 poolId = fed.registerPool(100, false);

        vm.expectEmit(true, true, false, true, address(fed));
        emit Federation.PoolJoined(bob, poolId);

        vm.prank(bob);
        fed.joinPool(poolId);

        assertEq(fed.poolOf(bob), poolId);
    }

    function test_joinPool_revertsOnUnknownPool() public {
        bytes32 fake = keccak256("nope");
        vm.expectRevert(abi.encodeWithSelector(Federation.UnknownPool.selector, fake));
        vm.prank(bob);
        fed.joinPool(fake);
    }

    function test_joinPool_revertsOnDoubleJoin() public {
        vm.prank(alice);
        bytes32 poolId = fed.registerPool(100, false);

        vm.startPrank(bob);
        fed.joinPool(poolId);
        vm.expectRevert(
            abi.encodeWithSelector(Federation.AlreadyInPool.selector, bob, poolId)
        );
        fed.joinPool(poolId);
        vm.stopPrank();
    }

    function test_leavePool_happyPath() public {
        vm.prank(alice);
        bytes32 poolId = fed.registerPool(100, false);

        vm.startPrank(bob);
        fed.joinPool(poolId);

        vm.expectEmit(true, true, false, true, address(fed));
        emit Federation.PoolLeft(bob, poolId);
        fed.leavePool();
        vm.stopPrank();

        assertEq(fed.poolOf(bob), bytes32(0));
    }

    function test_leavePool_revertsWhenNotInPool() public {
        vm.prank(bob);
        vm.expectRevert(abi.encodeWithSelector(Federation.NotInPool.selector, bob));
        fed.leavePool();
    }

    // ──────────────────────────────────────────────────────────────────
    // Donation credit
    // ──────────────────────────────────────────────────────────────────

    function test_addDonationCredit_happyPath() public {
        vm.expectEmit(true, false, false, true, address(fed));
        emit Federation.DonationCredited(alice, 0.05 ether);

        vm.prank(auditor);
        fed.addDonationCredit(alice, 0.05 ether);

        (, uint256 donated, , ) = fed.reputations(alice);
        assertEq(donated, 0.05 ether);

        // Cumulative.
        vm.prank(auditor);
        fed.addDonationCredit(alice, 0.01 ether);
        (, donated, , ) = fed.reputations(alice);
        assertEq(donated, 0.06 ether);
    }

    function test_addDonationCredit_revertsForUnauthorized() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                alice,
                fed.AUDIT_ROLE()
            )
        );
        vm.prank(alice);
        fed.addDonationCredit(alice, 1 ether);
    }

    // ──────────────────────────────────────────────────────────────────
    // onAuditOutcome
    // ──────────────────────────────────────────────────────────────────

    function test_onAuditOutcome_passIncrementsScore() public {
        bytes32 jobId = keccak256("job-1");
        vm.expectEmit(true, false, false, true, address(fed));
        emit Federation.RepUpdated(alice, 1, 0);

        vm.prank(auditor);
        fed.onAuditOutcome(jobId, alice, true, 0);

        (int256 earned, , , uint32 defaults) = fed.reputations(alice);
        assertEq(earned, 1);
        assertEq(defaults, 0);
    }

    function test_onAuditOutcome_failDecrementsScore_lightSeverity() public {
        bytes32 jobId = keccak256("job-2");
        vm.prank(auditor);
        fed.onAuditOutcome(jobId, alice, false, 1_000);

        (int256 earned, , , uint32 defaults) = fed.reputations(alice);
        assertEq(earned, -1_000);
        // 1000 < 5000 ⇒ no default bump
        assertEq(defaults, 0);
    }

    function test_onAuditOutcome_failBumpsDefaultOnHeavySeverity() public {
        bytes32 jobId = keccak256("job-3");
        vm.prank(auditor);
        fed.onAuditOutcome(jobId, alice, false, 9_000);

        (int256 earned, , , uint32 defaults) = fed.reputations(alice);
        assertEq(earned, -9_000);
        assertEq(defaults, 1);
    }

    function test_onAuditOutcome_revertsForUnauthorized() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                alice,
                fed.AUDIT_ROLE()
            )
        );
        vm.prank(alice);
        fed.onAuditOutcome(bytes32(0), alice, true, 0);
    }

    function test_onAuditOutcome_triggersIdentityBurnAtThreshold() public {
        // Mint an identity for alice so the burn path has something to do.
        // We need the Federation itself to mint, so first grant
        // FEDERATION_ROLE to some EOA and mint via it. The setUp granted it
        // to the Federation contract; mint via a test helper that pretends
        // to be the Federation.
        vm.prank(address(fed));
        registry.mintIdentity(alice, bytes32("genesis"));
        assertTrue(registry.isMinted(alice));

        // Drive alice's default count up to the threshold.
        bytes32 jobId = keccak256("job-burn");
        vm.startPrank(auditor);
        for (uint256 i = 0; i < 10; i++) {
            fed.onAuditOutcome(jobId, alice, false, 9_000);
        }
        vm.stopPrank();

        // The 10th heavy default should have triggered the burn.
        (, , , uint32 defaults) = fed.reputations(alice);
        assertEq(defaults, 10);
        assertFalse(registry.isMinted(alice));
    }

    function test_onAuditOutcome_burnSwallowsRegistryErrorForUnmintedWorker() public {
        // bob has never been minted. Driving his default count over the
        // threshold should NOT revert — the Registry call is wrapped in
        // try/catch. Reputation update must still apply.
        bytes32 jobId = keccak256("job-no-burn");
        vm.startPrank(auditor);
        for (uint256 i = 0; i < 10; i++) {
            fed.onAuditOutcome(jobId, bob, false, 9_000);
        }
        vm.stopPrank();

        (int256 earned, , , uint32 defaults) = fed.reputations(bob);
        assertEq(defaults, 10);
        assertEq(earned, -90_000);
        assertFalse(registry.isMinted(bob));
    }

    function test_onAuditOutcome_burnSwallowsRegistryRevokedRole() public {
        // Mint alice's identity, then revoke the Federation's FEDERATION_ROLE
        // so burnIdentity reverts. The audit outcome should still succeed
        // and only the burn-event should be skipped.
        vm.prank(address(fed));
        registry.mintIdentity(alice, bytes32("genesis"));

        // Cache the role selector first so vm.prank applies to revokeRole.
        bytes32 fedRole = registry.FEDERATION_ROLE();
        vm.prank(safe);
        registry.revokeRole(fedRole, address(fed));

        bytes32 jobId = keccak256("job-revoked");
        vm.startPrank(auditor);
        for (uint256 i = 0; i < 10; i++) {
            fed.onAuditOutcome(jobId, alice, false, 9_000);
        }
        vm.stopPrank();

        // Defaults updated, identity NOT burned (still minted).
        (, , , uint32 defaults) = fed.reputations(alice);
        assertEq(defaults, 10);
        assertTrue(registry.isMinted(alice));
    }

    // ──────────────────────────────────────────────────────────────────
    // Effective reputation cap
    // ──────────────────────────────────────────────────────────────────

    function test_effectiveReputationCap_soloClampedToWeiCap() public {
        // Premine score AND donation that both exceed the solo wei cap; the
        // solo clamp at 0.01 ether should bind for a solo (non-pool) node.
        // earnedScore is int256 — use a value above 0.01 ether (1e16).
        vm.prank(safe);
        fed.bootstrapGenesis(alice, int256(1 ether), 1 ether);
        int256 cap = fed.effectiveReputationCap(alice);
        assertEq(cap, int256(0.01 ether));
    }

    function test_effectiveReputationCap_minOfScoreAndDonated() public {
        // donatedVerified is the binding cap when it's smaller.
        vm.prank(auditor);
        fed.addDonationCredit(alice, 5);
        vm.prank(auditor);
        fed.onAuditOutcome(bytes32("x"), alice, true, 0);

        // earnedScore = 1, donatedVerified = 5, solo cap = 0.01 ether.
        // min is 1.
        assertEq(fed.effectiveReputationCap(alice), 1);
    }

    function test_effectiveReputationCap_poolMemberSkipsSoloCap() public {
        // Premine alice, then have her join a pool — solo cap shouldn't bind.
        vm.prank(safe);
        fed.bootstrapGenesis(alice, 1_000_000, 1 ether);

        vm.prank(bob);
        bytes32 poolId = fed.registerPool(100, false);
        vm.prank(alice);
        fed.joinPool(poolId);

        int256 cap = fed.effectiveReputationCap(alice);
        // min(score=1_000_000, donated=1 ether). Donation wins (1e18 ≫ 1e6).
        assertEq(cap, 1_000_000);
    }

    function test_defaultCount_roundTrip() public {
        assertEq(fed.defaultCount(alice), 0);
        vm.prank(auditor);
        fed.onAuditOutcome(bytes32("d"), alice, false, 9_000);
        assertEq(fed.defaultCount(alice), 1);
    }

    // ──────────────────────────────────────────────────────────────────
    // Credit policy / consume / repay
    // ──────────────────────────────────────────────────────────────────

    function test_setPerClientCredit_happyPath() public {
        vm.expectEmit(true, false, false, true, address(fed));
        emit Federation.CreditPolicySet(pubP, 0.005 ether, 0.05 ether);
        vm.prank(pubP);
        fed.setPerClientCredit(0.005 ether, 0.05 ether);

        (uint256 perNode, uint256 total) = fed.creditPolicies(pubP);
        assertEq(perNode, 0.005 ether);
        assertEq(total, 0.05 ether);
    }

    function test_setPerClientCredit_revertsOnSybilViolation() public {
        // MIN_DONATION = 0.01 ether. perNode = 0.006 ether → 2× = 0.012 ether > 0.01 ether → revert.
        vm.prank(pubP);
        vm.expectRevert(
            abi.encodeWithSelector(
                Federation.SybilFloorViolation.selector,
                0.006 ether,
                MIN_DONATION
            )
        );
        fed.setPerClientCredit(0.006 ether, 0.06 ether);
    }

    function test_setPerClientCredit_revertsWhenTotalLessThanPerNode() public {
        vm.prank(pubP);
        vm.expectRevert(
            abi.encodeWithSelector(
                Federation.InvalidCreditPolicy.selector,
                0.004 ether,
                0.003 ether
            )
        );
        fed.setPerClientCredit(0.004 ether, 0.003 ether);
    }

    function test_consumeCredit_happyPath() public {
        vm.prank(pubP);
        fed.setPerClientCredit(0.005 ether, 0.05 ether);

        vm.expectEmit(true, true, false, true, address(fed));
        emit Federation.CreditExtended(pubP, alice, 0.001 ether);

        vm.prank(orchestrator);
        bool ok = fed.consumeCredit(pubP, alice, 0.001 ether);
        assertTrue(ok);

        assertEq(fed.outstandingExposure(pubP), 0.001 ether);
        assertEq(fed.debtWei(pubP, alice), 0.001 ether);
    }

    function test_consumeCredit_returnsFalseOnPerNodeCap() public {
        vm.prank(pubP);
        fed.setPerClientCredit(0.005 ether, 0.05 ether);

        vm.startPrank(orchestrator);
        assertTrue(fed.consumeCredit(pubP, alice, 0.005 ether));
        // Next request to the same debtor must exceed per-node cap.
        bool ok = fed.consumeCredit(pubP, alice, 1);
        vm.stopPrank();
        assertFalse(ok);
    }

    function test_consumeCredit_returnsFalseOnTotalCap() public {
        // Total cap binds first.
        vm.prank(pubP);
        fed.setPerClientCredit(0.005 ether, 0.005 ether);

        vm.startPrank(orchestrator);
        assertTrue(fed.consumeCredit(pubP, alice, 0.005 ether));
        bool ok = fed.consumeCredit(pubP, bob, 1);
        vm.stopPrank();
        assertFalse(ok);
    }

    function test_consumeCredit_revertsForUnauthorized() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                alice,
                fed.ORCHESTRATOR_ROLE()
            )
        );
        vm.prank(alice);
        fed.consumeCredit(pubP, bob, 1);
    }

    function test_repayCredit_happyPath() public {
        vm.prank(pubP);
        fed.setPerClientCredit(0.005 ether, 0.05 ether);

        vm.startPrank(orchestrator);
        fed.consumeCredit(pubP, alice, 0.003 ether);

        vm.expectEmit(true, true, false, true, address(fed));
        emit Federation.CreditRepaid(pubP, alice, 0.002 ether);
        fed.repayCredit(pubP, alice, 0.002 ether);
        vm.stopPrank();

        assertEq(fed.debtWei(pubP, alice), 0.001 ether);
        assertEq(fed.outstandingExposure(pubP), 0.001 ether);
    }

    function test_repayCredit_revertsOnInsufficientDebt() public {
        vm.prank(pubP);
        fed.setPerClientCredit(0.005 ether, 0.05 ether);

        vm.startPrank(orchestrator);
        fed.consumeCredit(pubP, alice, 0.001 ether);
        vm.expectRevert(
            abi.encodeWithSelector(
                Federation.InsufficientDebt.selector,
                pubP,
                alice,
                0.001 ether,
                0.002 ether
            )
        );
        fed.repayCredit(pubP, alice, 0.002 ether);
        vm.stopPrank();
    }

    function test_repayCredit_revertsForUnauthorized() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                alice,
                fed.ORCHESTRATOR_ROLE()
            )
        );
        vm.prank(alice);
        fed.repayCredit(pubP, bob, 1);
    }

    // ──────────────────────────────────────────────────────────────────
    // Governance
    // ──────────────────────────────────────────────────────────────────

    function test_updateMinIdentityCreationDonation_happyPath() public {
        vm.expectEmit(false, false, false, true, address(fed));
        emit Federation.MinDonationUpdated(MIN_DONATION, 0.02 ether);

        vm.prank(safe);
        fed.updateMinIdentityCreationDonation(0.02 ether);
        assertEq(fed.minIdentityCreationDonationWei(), 0.02 ether);
    }

    function test_updateMinIdentityCreationDonation_revertsForUnauthorized() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                alice,
                fed.DEFAULT_ADMIN_ROLE()
            )
        );
        vm.prank(alice);
        fed.updateMinIdentityCreationDonation(1 ether);
    }

    function test_updateSoloRepCap_happyPath() public {
        vm.expectEmit(false, false, false, true, address(fed));
        emit Federation.SoloRepCapUpdated(0.01 ether, 0.1 ether);

        vm.prank(safe);
        fed.updateSoloRepCap(0.1 ether);
        assertEq(fed.soloRepCapWei(), 0.1 ether);
    }

    function test_updateSoloRepCap_revertsForUnauthorized() public {
        vm.expectRevert(
            abi.encodeWithSelector(
                IAccessControl.AccessControlUnauthorizedAccount.selector,
                alice,
                fed.DEFAULT_ADMIN_ROLE()
            )
        );
        vm.prank(alice);
        fed.updateSoloRepCap(0.1 ether);
    }

    // ──────────────────────────────────────────────────────────────────
    // UUPS upgrade gating
    // ──────────────────────────────────────────────────────────────────

    function test_upgrade_revertsForUnauthorized() public {
        Federation newImpl = new Federation();
        vm.prank(alice);
        vm.expectRevert();
        fed.upgradeToAndCall(address(newImpl), "");
    }

    function test_upgrade_succeedsForSafe() public {
        Federation newImpl = new Federation();
        vm.prank(safe);
        fed.upgradeToAndCall(address(newImpl), "");
    }

    // ──────────────────────────────────────────────────────────────────
    // Constants surface
    // ──────────────────────────────────────────────────────────────────

    function test_constants() public view {
        assertEq(fed.SOLO_REP_CAP(), int256(100));
        assertEq(fed.DEFAULT_BURN_THRESHOLD(), uint32(10));
        assertEq(fed.MAX_POOL_TAX_BPS(), uint16(2_000));
        assertEq(fed.HEAVY_DEFAULT_SEVERITY_BPS(), int16(5_000));
    }
}
