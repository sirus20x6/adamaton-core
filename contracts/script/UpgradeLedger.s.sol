// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Script, console2} from "forge-std/Script.sol";
import {Ledger} from "../src/Ledger.sol";
import {UUPSUpgradeable} from "@openzeppelin/contracts-upgradeable/proxy/utils/UUPSUpgradeable.sol";

/// @title UpgradeLedger
/// @notice Deploys a new Ledger implementation and points the existing
///         ERC-1967 proxy at it via UUPS upgradeToAndCall. The
///         broadcaster must hold UPGRADER_ROLE on the proxy.
/// @dev    Storage-safety: the new Ledger impl introduces one new state
///         variable (`stealthAnnouncer`) which consumes a slot from
///         the v1.0 `_gap` array (reduced from uint256[44] to
///         uint256[43]). All v1.0 slots stay in their original
///         positions. Re-running this script with the same new-impl
///         bytecode is a no-op (the proxy's implementation slot
///         points at it already; the second upgradeToAndCall just
///         re-emits the Upgraded event).
///
/// Usage:
///
///   torsocks forge script script/UpgradeLedger.s.sol \
///     --sig 'run(address)' <LEDGER_PROXY_ADDRESS> \
///     --rpc-url $RPC_URL \
///     --account $DEPLOYER_ACCOUNT \
///     --broadcast \
///     -vvv
///
/// After the upgrade lands, the operator should:
///   1. Call setStealthAnnouncer(<announcer-addr>) from the GOVERNANCE
///      holder to point at the Phase 8.2 StealthAnnouncer (deployed
///      separately via DeployStealthAnnouncer.s.sol).
///   2. Re-extract the ABI + regenerate abigen bindings so Go callers
///      can address settleJobToStealth + setStealthAnnouncer + the
///      new events.
contract UpgradeLedger is Script {
    function run(address payable proxy) external returns (address newImpl) {
        require(proxy != address(0), "UpgradeLedger: proxy=0");

        vm.startBroadcast();
        Ledger impl = new Ledger();
        // upgradeToAndCall with empty bytes = "upgrade only, no init
        // call". The new impl shares all v1.0 storage; there's nothing
        // to initialize. If a future upgrade adds a reinitializer it
        // would be invoked via the second arg.
        UUPSUpgradeable(proxy).upgradeToAndCall(address(impl), "");
        vm.stopBroadcast();

        newImpl = address(impl);
        console2.log("Ledger upgraded; new impl =", newImpl);
        console2.log("proxy", proxy);
        console2.log("chainId", block.chainid);
        return newImpl;
    }
}
