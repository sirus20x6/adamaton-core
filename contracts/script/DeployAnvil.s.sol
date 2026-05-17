// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Script, console2} from "forge-std/Script.sol";
import {Deploy} from "./Deploy.s.sol";

/// @title DeployAnvil — wrapper that runs Deploy.s.sol with Anvil-suitable
///         defaults.
/// @dev    Uses the broadcasting EOA as both `safe` and `orchestrator`,
///         verifier quorum 1, and a 0.01 ETH min donation. Suitable only
///         for local dev — production deploys must use a real Safe.
contract DeployAnvil is Script {
    function run() external returns (Deploy.Deployed memory d) {
        // Anvil's default account #0 broadcasts; reuse it for both Safe and
        // orchestrator so the script can `grantRole` without a separate sig.
        address deployer = msg.sender;

        Deploy.Addrs memory cfg = Deploy.Addrs({
            safe: deployer,
            orchestrator: deployer,
            verifierQuorum: 1,
            minDonationWei: 0.01 ether
        });

        // Deploy is itself a Script; we deploy a fresh instance and call
        // runWith — vm.startBroadcast / stopBroadcast inside Deploy handle
        // the broadcast scope. Foundry's script harness is happy with this.
        Deploy deployer_ = new Deploy();
        d = deployer_.runWith(cfg);

        console2.log("DeployAnvil: complete; defaults safe=orchestrator=", deployer);
    }
}
