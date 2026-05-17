// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Script, console2} from "forge-std/Script.sol";

import {Registry} from "../src/Registry.sol";
import {Ledger} from "../src/Ledger.sol";
import {Federation} from "../src/Federation.sol";

/// @title BootstrapGenesis — one-shot founder mint, run AFTER Deploy.s.sol.
/// @notice The script signer MUST be the Safe (the holder of GENESIS_ROLE
///         on Federation and DEFAULT_ADMIN_ROLE on Registry). On Anvil this
///         is the default deployer EOA. On Sepolia / mainnet this means
///         the script must be co-signed by the Safe owners (or executed
///         via a Safe transaction crafted off-line).
///
/// @dev    Step-by-step:
///           1. Federation.bootstrapGenesis(founder, premineScore, premineWei)
///              — premines the founder's reputation. Federation revokes
///              GENESIS_ROLE from the caller automatically.
///           2. Registry.grantRole(FEDERATION_ROLE, safe) — temporarily
///              elevate the Safe so it can call Registry.mintIdentity
///              directly without going through the Federation surface
///              (Federation has no genesis-mint helper in v1.0).
///           3. Registry.mintIdentity(founder, bytes32(0)) — the genesis
///              identity NFT. donationProof is zero by convention.
///           4. Registry.revokeRole(FEDERATION_ROLE, safe) — drop the
///              elevation; from here only Federation can mint.
///           5. Federation.setPerClientCredit(perNodeMax, totalExposure)
///              — the founder's own credit policy. Broadcast from the
///              founder address (msg.sender == founder).
///           6. Ledger.depositStake{value: workingStakeWei}() — founder's
///              working capital. Also broadcast from the founder.
///
///         Parameters (env): REGISTRY_ADDRESS, LEDGER_ADDRESS,
///         FEDERATION_ADDRESS, FOUNDER_ADDRESS, PREMINE_EARNED_SCORE,
///         PREMINE_DONATED_WEI, WORKING_STAKE_WEI, PER_NODE_MAX_WEI,
///         TOTAL_EXPOSURE_WEI. All addresses required; all numeric values
///         have v1.0-suggested defaults.
contract BootstrapGenesis is Script {
    struct Params {
        address registry;
        address ledger;
        address federation;
        address founder;
        int256 premineEarnedScore;
        uint256 premineDonatedWei;
        uint256 workingStakeWei;
        uint256 perNodeMaxWei;
        uint256 totalExposureWei;
    }

    function run() external {
        Params memory p = _readParams();
        _run(p);
    }

    function runWith(Params memory p) external {
        _run(p);
    }

    function _run(Params memory p) internal {
        require(p.registry != address(0), "BootstrapGenesis: REGISTRY_ADDRESS=0");
        require(p.ledger != address(0), "BootstrapGenesis: LEDGER_ADDRESS=0");
        require(p.federation != address(0), "BootstrapGenesis: FEDERATION_ADDRESS=0");
        require(p.founder != address(0), "BootstrapGenesis: FOUNDER_ADDRESS=0");

        Registry registry = Registry(p.registry);
        Ledger ledger = Ledger(p.ledger);
        Federation federation = Federation(p.federation);

        // Steps 1-4 require the Safe / admin EOA. On Anvil the broadcaster is
        // the Safe; on a real Safe-driven deploy these calls must be batched
        // into a Safe transaction.
        vm.startBroadcast();

        // 1. Premine the founder's reputation.
        federation.bootstrapGenesis(p.founder, p.premineEarnedScore, p.premineDonatedWei);
        console2.log("genesis: bootstrapped founder rep", p.founder);

        // 2. Temp-grant FEDERATION_ROLE to the caller so we can mint without
        //    a dedicated Federation.genesisMintIdentity helper.
        bytes32 fedRole = registry.FEDERATION_ROLE();
        registry.grantRole(fedRole, msg.sender);

        // 3. Mint the founder's identity NFT (donationProof = 0 by convention).
        uint256 tokenId = registry.mintIdentity(p.founder, bytes32(0));
        console2.log("genesis: minted identity NFT tokenId", tokenId);

        // 4. Revoke the temp grant.
        registry.revokeRole(fedRole, msg.sender);

        vm.stopBroadcast();

        // Steps 5-6 are the founder's own actions. On Anvil msg.sender ==
        // founder by default; on real deploys these need to be re-broadcast
        // from the founder's key, or the founder runs them as a follow-up
        // script.
        if (msg.sender == p.founder) {
            vm.startBroadcast();
            // 5. Founder's per-client credit policy.
            federation.setPerClientCredit(p.perNodeMaxWei, p.totalExposureWei);
            console2.log("genesis: founder set perNodeMaxWei  ", p.perNodeMaxWei);
            console2.log("genesis: founder set totalExposure  ", p.totalExposureWei);

            // 6. Founder deposits initial working stake.
            ledger.depositStake{value: p.workingStakeWei}();
            console2.log("genesis: founder depositStake (wei) ", p.workingStakeWei);
            vm.stopBroadcast();
        } else {
            console2.log("genesis: broadcaster != founder; skipping founder-side steps 5-6");
            console2.log("         (run as founder to apply setPerClientCredit + depositStake)");
        }

        console2.log("=== BootstrapGenesis complete ===");
    }

    function _readParams() internal view returns (Params memory p) {
        p.registry = vm.envAddress("REGISTRY_ADDRESS");
        p.ledger = vm.envAddress("LEDGER_ADDRESS");
        p.federation = vm.envAddress("FEDERATION_ADDRESS");

        // Founder defaults to the broadcaster on Anvil; required elsewhere.
        bool isAnvil = block.chainid == 31_337;
        p.founder = vm.envOr("FOUNDER_ADDRESS", isAnvil ? msg.sender : address(0));

        // Suggested defaults per v1-eth-foundation.md "Bootstrap parameters".
        int256 defaultPremineScore = int256(100);
        // vm.envOr lacks int256; use a uint cast.
        uint256 rawScore = vm.envOr("PREMINE_EARNED_SCORE", uint256(uint256(defaultPremineScore)));
        require(rawScore <= uint256(type(int256).max), "BootstrapGenesis: PREMINE_EARNED_SCORE too large");
        p.premineEarnedScore = int256(rawScore);

        p.premineDonatedWei = vm.envOr("PREMINE_DONATED_WEI", uint256(1 ether));
        p.workingStakeWei = vm.envOr("WORKING_STAKE_WEI", uint256(5 ether));
        p.perNodeMaxWei = vm.envOr("PER_NODE_MAX_WEI", uint256(0.005 ether));
        p.totalExposureWei = vm.envOr("TOTAL_EXPOSURE_WEI", uint256(1 ether));
    }
}
