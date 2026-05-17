// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Script, console2} from "forge-std/Script.sol";
import {Deploy} from "./Deploy.s.sol";

/// @title DeploySepolia — wrapper that runs Deploy.s.sol against Base
///         Sepolia (chainId 84532).
/// @dev    Requires SAFE_ADDRESS to be set in the environment. Other
///         parameters (ORCHESTRATOR_ADDRESS, VERIFIER_QUORUM,
///         MIN_DONATION_WEI) fall through to Deploy's env-var lookup.
///         Reverts before broadcasting if the chain id mismatches so a
///         mis-rpc'd run can't accidentally deploy to the wrong network.
contract DeploySepolia is Script {
    uint256 internal constant BASE_SEPOLIA_CHAIN_ID = 84_532;

    function run() external returns (Deploy.Deployed memory d) {
        require(
            block.chainid == BASE_SEPOLIA_CHAIN_ID,
            "DeploySepolia: chainId is not Base Sepolia (84532)"
        );

        address safe = vm.envAddress("SAFE_ADDRESS");
        require(safe != address(0), "DeploySepolia: SAFE_ADDRESS=0");

        // Orchestrator defaults to the same Safe if not set — production
        // ops should override with a dedicated orchestrator multisig.
        address orchestrator = vm.envOr("ORCHESTRATOR_ADDRESS", safe);

        uint256 q = vm.envOr("VERIFIER_QUORUM", uint256(2));
        require(q > 0 && q <= type(uint8).max, "DeploySepolia: VERIFIER_QUORUM out of range");

        Deploy.Addrs memory cfg = Deploy.Addrs({
            safe: safe,
            orchestrator: orchestrator,
            verifierQuorum: uint8(q),
            minDonationWei: vm.envOr("MIN_DONATION_WEI", uint256(0.01 ether))
        });

        Deploy deployer_ = new Deploy();
        d = deployer_.runWith(cfg);

        console2.log("DeploySepolia: complete on chainId", block.chainid);
    }
}
