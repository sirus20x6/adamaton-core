// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {Script, console2} from "forge-std/Script.sol";
import {ERC1967Proxy} from "@openzeppelin/contracts/proxy/ERC1967/ERC1967Proxy.sol";

import {Registry} from "../src/Registry.sol";
import {Ledger} from "../src/Ledger.sol";
import {Federation} from "../src/Federation.sol";
import {Audit} from "../src/Audit.sol";
import {IPoseidonT3, IPoseidonT5} from "../src/interfaces/IPoseidon.sol";

/// @title Deploy — parametric UUPS deployment for the four v1.0 contracts.
/// @notice Deploys Registry, Ledger, Federation, Audit behind ERC1967 proxies
///         and wires the cross-contract roles. The orchestrator role on
///         Ledger/Federation defaults to the same multisig that holds upgrade
///         authority (the Gnosis Safe); production deploys should re-grant
///         ORCHESTRATOR_ROLE to a dedicated orchestrator multisig after
///         genesis. See BootstrapGenesis.s.sol for the post-deploy founder
///         mint.
///
/// @dev    Parameter sources (precedence: env > Anvil default > revert):
///           SAFE_ADDRESS         — DEFAULT_ADMIN / UPGRADER for all proxies
///           ORCHESTRATOR_ADDRESS — ORCHESTRATOR_ROLE on Ledger + Federation
///           VERIFIER_QUORUM      — Audit M-of-N quorum (uint8)
///           MIN_DONATION_WEI     — Federation min identity creation donation
///
///         On Anvil (chain id 31337) any missing env falls back to the
///         deployer EOA / sane defaults so `forge script DeployAnvil` runs
///         out of the box.
contract Deploy is Script {
    struct Addrs {
        address safe;
        address orchestrator;
        uint8 verifierQuorum;
        uint256 minDonationWei;
    }

    struct Deployed {
        address registry;
        address ledger;
        address federation;
        address audit;
    }

    function run() external returns (Deployed memory d) {
        Addrs memory cfg = _readConfig();
        return _run(cfg);
    }

    /// @notice Programmatic entry point used by test harnesses / wrapper
    ///         scripts that want to inject params without env vars.
    function runWith(Addrs memory cfg) external returns (Deployed memory d) {
        return _run(cfg);
    }

    function _run(Addrs memory cfg) internal returns (Deployed memory d) {
        require(cfg.safe != address(0), "Deploy: SAFE_ADDRESS=0");
        require(cfg.orchestrator != address(0), "Deploy: ORCHESTRATOR_ADDRESS=0");
        require(cfg.verifierQuorum > 0, "Deploy: VERIFIER_QUORUM=0");

        vm.startBroadcast();

        // 1. Registry: federation arg = 0 (granted in step 5 once Federation
        //    proxy address is known).
        Registry registryImpl = new Registry();
        ERC1967Proxy registryProxy = new ERC1967Proxy(
            address(registryImpl),
            abi.encodeCall(Registry.initialize, (cfg.safe, address(0)))
        );
        d.registry = address(registryProxy);

        // 2. Ledger: orchestratorRoleHolder pre-wired; audit arg = 0 (granted
        //    in step 8 once Audit proxy address is known).
        Ledger ledgerImpl = new Ledger();
        ERC1967Proxy ledgerProxy = new ERC1967Proxy(
            address(ledgerImpl),
            abi.encodeCall(Ledger.initialize, (cfg.safe, cfg.orchestrator, address(0)))
        );
        d.ledger = address(ledgerProxy);

        // 3. Federation: needs the Registry proxy address to wire the burn path.
        Federation fedImpl = new Federation();
        ERC1967Proxy fedProxy = new ERC1967Proxy(
            address(fedImpl),
            abi.encodeCall(Federation.initialize, (cfg.safe, d.registry, cfg.minDonationWei))
        );
        d.federation = address(fedProxy);

        // 4. Audit: needs both Ledger and Federation proxy addresses.
        Audit auditImpl = new Audit();
        ERC1967Proxy auditProxy = new ERC1967Proxy(
            address(auditImpl),
            abi.encodeCall(
                Audit.initialize,
                (cfg.safe, d.ledger, d.federation, cfg.verifierQuorum)
            )
        );
        d.audit = address(auditProxy);

        // 4b. Phase 8.3 audit accumulator: deploy the circomlibjs Poseidon
        //     hashes (2-input node + 4-input leaf) and wire them into
        //     Audit via the reinitializer. The broadcaster holds
        //     UPGRADER_ROLE (== safe on the supported deploy paths), so
        //     this runs in the same broadcast block as the role grants.
        address poseidonT3 = _deployPoseidon("zk/poseidon_t3.bin");
        address poseidonT5 = _deployPoseidon("zk/poseidon_t5.bin");
        Audit(d.audit).initializeAccumulator(
            d.registry, IPoseidonT3(poseidonT3), IPoseidonT5(poseidonT5)
        );

        // 5. Registry.FEDERATION_ROLE → federation proxy (mint/burn path).
        Registry(d.registry).grantRole(Registry(d.registry).FEDERATION_ROLE(), d.federation);

        // 6. Federation.AUDIT_ROLE → audit proxy (rep updates, donation credit).
        Federation(d.federation).grantRole(Federation(d.federation).AUDIT_ROLE(), d.audit);

        // 7. Federation.ORCHESTRATOR_ROLE → orchestrator (credit lines).
        Federation(d.federation).grantRole(
            Federation(d.federation).ORCHESTRATOR_ROLE(), cfg.orchestrator
        );

        // 8. Ledger.AUDIT_ROLE → audit proxy (release/settle paths).
        Ledger(d.ledger).grantRole(Ledger(d.ledger).AUDIT_ROLE(), d.audit);

        // 9. Ledger.ORCHESTRATOR_ROLE was already wired in step 2 via initialize.

        vm.stopBroadcast();

        // 10. Log everything.
        console2.log("=== Adamaton v1.0 contracts deployed ===");
        console2.log("chainId          ", block.chainid);
        console2.log("safe             ", cfg.safe);
        console2.log("orchestrator     ", cfg.orchestrator);
        console2.log("verifierQuorum   ", cfg.verifierQuorum);
        console2.log("minDonationWei   ", cfg.minDonationWei);
        console2.log("registry  (proxy)", d.registry);
        console2.log("ledger    (proxy)", d.ledger);
        console2.log("federation(proxy)", d.federation);
        console2.log("audit     (proxy)", d.audit);
        console2.log("registry  (impl) ", address(registryImpl));
        console2.log("ledger    (impl) ", address(ledgerImpl));
        console2.log("federation(impl) ", address(fedImpl));
        console2.log("audit     (impl) ", address(auditImpl));
        console2.log("To run BootstrapGenesis.s.sol next, export:");
        console2.log("  REGISTRY_ADDRESS=  ", d.registry);
        console2.log("  LEDGER_ADDRESS=    ", d.ledger);
        console2.log("  FEDERATION_ADDRESS=", d.federation);
        console2.log("  AUDIT_ADDRESS=     ", d.audit);
    }

    /// @dev Deploy a contract from raw creation bytecode (circomlibjs
    ///      Poseidon). The .bin is 0x-prefixed creation code, so a plain
    ///      CREATE deploys it. Reads via fs_permissions ./zk.
    function _deployPoseidon(string memory path) internal returns (address deployed) {
        bytes memory code = vm.parseBytes(vm.readFile(path));
        assembly {
            deployed := create(0, add(code, 0x20), mload(code))
        }
        require(deployed != address(0), "Deploy: Poseidon CREATE failed");
    }

    function _readConfig() internal view returns (Addrs memory cfg) {
        bool isAnvil = block.chainid == 31_337;

        // Resolve the EOA broadcasting this script: defaults work on Anvil
        // (msg.sender is the Anvil default account) and on real deploys
        // where the script is forwarded a sender via --private-key etc.
        address deployer = msg.sender;

        cfg.safe = vm.envOr("SAFE_ADDRESS", isAnvil ? deployer : address(0));
        cfg.orchestrator = vm.envOr("ORCHESTRATOR_ADDRESS", isAnvil ? deployer : address(0));

        // VERIFIER_QUORUM is a uint8 on the contract; envOr only supports
        // a few integer widths so widen-then-narrow.
        uint256 q = vm.envOr("VERIFIER_QUORUM", uint256(isAnvil ? 1 : 0));
        require(q <= type(uint8).max, "Deploy: VERIFIER_QUORUM>uint8");
        cfg.verifierQuorum = uint8(q);

        // Default min donation = 0.01 ETH (matches the bootstrap-math doc).
        cfg.minDonationWei = vm.envOr("MIN_DONATION_WEI", uint256(0.01 ether));
    }
}
