// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Script, console2} from "forge-std/Script.sol";
import {StealthAnnouncer} from "../src/StealthAnnouncer.sol";

/// @title DeployStealthAnnouncer
/// @notice Standalone deploy script for the Phase 8.2 announcer. Unlike
///         the four v1.0 contracts in Deploy.s.sol this is NOT a UUPS
///         proxy — the announcer is stateless and the event signature
///         is fixed by ERC-5564, so we deploy the bytecode directly.
///         A future scheme that needs a new event signature would
///         deploy at a fresh address and migrate consumers; this
///         contract is never upgraded.
/// @dev    Usage on Sepolia (via torsocks):
///
///           torsocks forge script script/DeployStealthAnnouncer.s.sol \
///             --rpc-url $RPC_URL \
///             --account $DEPLOYER_ACCOUNT \
///             --broadcast \
///             -vvv
///
///         The deployed address is appended to
///         core/deploy/v1/sepolia/addresses.json by the operator
///         (see deploy/v1/sepolia/README.md for the snippet).
contract DeployStealthAnnouncer is Script {
    function run() external returns (address announcer) {
        // No constructor args, no role grants, no init — just deploy.
        // Chain-gating is the operator's responsibility (the --rpc-url
        // flag pins the target chain; reading block.chainid here would
        // refuse Anvil deploys, which we use for tests).
        vm.startBroadcast();
        StealthAnnouncer a = new StealthAnnouncer();
        vm.stopBroadcast();

        announcer = address(a);
        console2.log("StealthAnnouncer deployed at", announcer);
        console2.log("chainId", block.chainid);
        return announcer;
    }
}
