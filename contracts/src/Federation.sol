// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {UUPSUpgradeable} from "@openzeppelin/contracts-upgradeable/proxy/utils/UUPSUpgradeable.sol";
import {AccessControlUpgradeable} from "@openzeppelin/contracts-upgradeable/access/AccessControlUpgradeable.sol";
import {Initializable} from "@openzeppelin/contracts-upgradeable/proxy/utils/Initializable.sol";
import {IFederation} from "./interfaces/IFederation.sol";
import {IRegistry} from "./interfaces/IRegistry.sol";

/// @title Federation — pools, reputation, and credit lines for the P2P compute network.
/// @notice Tracks per-node reputation (signed earned score + donated-verified
///         wei + pool endorsement + default count), pool membership, and
///         per-client credit policies. The Audit contract drives reputation
///         updates and donation credits; the Orchestrator multisig drives
///         credit consumption / repayment.
/// @dev    All economic amounts are wei (uint256). UUPS upgrade authority
///         is the network-leader Gnosis Safe via UPGRADER_ROLE.
///
/// Divergences from the plan document (`v1.0-part-A-contracts.md`):
///   - The plan declares `int256 SOLO_REP_CAP = 100` (a pure-score cap from
///     v0). In v1.0 the reputation cap is measured in wei, so a score-unit
///     constant no longer composes. We keep `SOLO_REP_CAP` for visibility
///     (it is the score-unit ceiling for solo earned score) AND introduce
///     `soloRepCapWei` (default 0.01 ether) as the wei-denominated cap that
///     `effectiveReputationCap` actually clamps against. Governance can
///     adjust it via `updateSoloRepCap`.
///   - `onAuditOutcome` applies severity directly as a score delta on fail
///     (`earnedScore -= severityBps`) and bumps `defaultCount` when
///     `severityBps > 5000`. Pass increments earnedScore by 1.
contract Federation is
    Initializable,
    AccessControlUpgradeable,
    UUPSUpgradeable,
    IFederation
{
    // ──────────────────────────────────────────────────────────────────
    // Roles & constants
    // ──────────────────────────────────────────────────────────────────

    bytes32 public constant AUDIT_ROLE = keccak256("AUDIT");
    bytes32 public constant ORCHESTRATOR_ROLE = keccak256("ORCHESTRATOR");
    bytes32 public constant UPGRADER_ROLE = keccak256("UPGRADER");
    bytes32 public constant GENESIS_ROLE = keccak256("GENESIS"); // one-shot

    /// @notice Legacy v0 score-unit solo cap; retained for parity with the
    ///         plan document. v1.0 clamps reputation in wei via
    ///         `soloRepCapWei` (see divergence note in the contract NatSpec).
    int256 public constant SOLO_REP_CAP = 100;

    /// @notice Default-count threshold at which a worker's identity is
    ///         eligible to be burned by the Registry. Heavy defaults
    ///         (severity > 5000 bps) increment this counter.
    uint32 public constant DEFAULT_BURN_THRESHOLD = 10;

    /// @notice Sanity ceiling on pool tax: 20% (2000 bps).
    uint16 public constant MAX_POOL_TAX_BPS = 2_000;

    /// @notice Severity threshold (bps) above which a failed audit counts as
    ///         a "heavy default" and bumps `defaultCount`.
    int16 public constant HEAVY_DEFAULT_SEVERITY_BPS = 5_000;

    // ──────────────────────────────────────────────────────────────────
    // Storage (50-slot reserved layout, like Registry)
    // ──────────────────────────────────────────────────────────────────

    mapping(bytes32 poolId => PoolRec) public pools;                         // slot N+0
    mapping(address node => bytes32 poolId) public poolOf;                   // slot N+1
    mapping(address node => RepRec) public reputations;                      // slot N+2
    mapping(address creditor => CreditPolicy) public creditPolicies;         // slot N+3
    mapping(address creditor => uint256) public outstandingExposure;         // slot N+4
    mapping(address creditor => mapping(address debtor => uint256)) public debtWei; // slot N+5

    uint256 public minIdentityCreationDonationWei;                           // slot N+6
    uint256 public soloRepCapWei;                                            // slot N+7

    address public registry;                                                 // slot N+8 (low 20 bytes)
    bool public genesisDone;                                                 // slot N+8 (byte 20) — packs with registry

    uint256[40] private _gap;

    // ──────────────────────────────────────────────────────────────────
    // Events
    // ──────────────────────────────────────────────────────────────────

    event GenesisBootstrapped(
        address indexed founder,
        int256 premineEarnedScore,
        uint256 premineDonatedWei
    );
    event PoolRegistered(bytes32 indexed poolId, address indexed operator, uint16 taxBps);
    event PoolJoined(address indexed node, bytes32 indexed poolId);
    event PoolLeft(address indexed node, bytes32 indexed poolId);
    event DonationCredited(address indexed node, uint256 weiAmount);
    event RepUpdated(address indexed node, int256 newEarnedScore, uint32 newDefaultCount);
    event IdentityBurnTriggered(address indexed node);
    event CreditPolicySet(
        address indexed creditor,
        uint256 perNodeMaxWei,
        uint256 totalExposureWei
    );
    event CreditExtended(
        address indexed creditor,
        address indexed debtor,
        uint256 weiAmount
    );
    event CreditRepaid(address indexed creditor, address indexed debtor, uint256 weiAmount);
    event MinDonationUpdated(uint256 oldMinWei, uint256 newMinWei);
    event SoloRepCapUpdated(uint256 oldCapWei, uint256 newCapWei);

    // ──────────────────────────────────────────────────────────────────
    // Errors
    // ──────────────────────────────────────────────────────────────────

    error GenesisAlreadyDone();
    error PoolTaxTooHigh(uint16 taxBps);
    error UnknownPool(bytes32 poolId);
    error AlreadyInPool(address node, bytes32 poolId);
    error NotInPool(address node);
    error SybilFloorViolation(uint256 perNodeMaxWei, uint256 minDonationWei);
    error InvalidCreditPolicy(uint256 perNodeMaxWei, uint256 totalExposureWei);
    error InsufficientDebt(address creditor, address debtor, uint256 outstanding, uint256 requested);

    // ──────────────────────────────────────────────────────────────────
    // Construction
    // ──────────────────────────────────────────────────────────────────

    /// @custom:oz-upgrades-unsafe-allow constructor
    constructor() {
        _disableInitializers();
    }

    /// @param safe          Gnosis Safe address that holds DEFAULT_ADMIN_ROLE,
    ///                      UPGRADER_ROLE, and GENESIS_ROLE.
    /// @param registry_     Registry contract address (used to burn identities
    ///                      when a worker hits the default threshold).
    /// @param minDonationWei Initial minimum donation required to mint a
    ///                      Registry identity. Enforces the Sybil floor:
    ///                      any `perNodeMaxWei` configured by a client must
    ///                      satisfy `2 × perNodeMaxWei ≤ minDonationWei`.
    function initialize(
        address safe,
        address registry_,
        uint256 minDonationWei
    ) public initializer {
        require(safe != address(0), "safe=0");
        require(registry_ != address(0), "registry=0");

        __AccessControl_init();

        _grantRole(DEFAULT_ADMIN_ROLE, safe);
        _grantRole(UPGRADER_ROLE, safe);
        _grantRole(GENESIS_ROLE, safe);

        registry = registry_;
        minIdentityCreationDonationWei = minDonationWei;
        soloRepCapWei = 0.01 ether;
    }

    // ──────────────────────────────────────────────────────────────────
    // Genesis (one-shot)
    // ──────────────────────────────────────────────────────────────────

    /// @notice Premine the founder's reputation record. Callable exactly once
    ///         by a holder of GENESIS_ROLE (the Safe). Revokes the role on
    ///         success so a second call by the same Safe is impossible.
    function bootstrapGenesis(
        address founder,
        int256 premineEarnedScore,
        uint256 premineDonatedWei
    ) external onlyRole(GENESIS_ROLE) {
        if (genesisDone) revert GenesisAlreadyDone();
        genesisDone = true;

        reputations[founder] = RepRec({
            earnedScore: premineEarnedScore,
            donatedVerified: premineDonatedWei,
            poolEndorsement: 0,
            defaultCount: 0
        });

        _revokeRole(GENESIS_ROLE, msg.sender);
        emit GenesisBootstrapped(founder, premineEarnedScore, premineDonatedWei);
    }

    // ──────────────────────────────────────────────────────────────────
    // Pools
    // ──────────────────────────────────────────────────────────────────

    function registerPool(uint16 taxBps, bool kycRequired)
        external
        returns (bytes32 poolId)
    {
        if (taxBps > MAX_POOL_TAX_BPS) revert PoolTaxTooHigh(taxBps);

        poolId = keccak256(abi.encodePacked(msg.sender, block.timestamp, taxBps));
        pools[poolId] = PoolRec({
            operator: msg.sender,
            taxBps: taxBps,
            tier: 1, // small pool by default; auto-promotion is a later concern
            kycRequired: kycRequired,
            totalStake: 0,
            volume: 0
        });

        emit PoolRegistered(poolId, msg.sender, taxBps);
    }

    function joinPool(bytes32 poolId) external {
        if (pools[poolId].operator == address(0)) revert UnknownPool(poolId);
        bytes32 current = poolOf[msg.sender];
        if (current != bytes32(0)) revert AlreadyInPool(msg.sender, current);

        poolOf[msg.sender] = poolId;
        emit PoolJoined(msg.sender, poolId);
    }

    function leavePool() external {
        bytes32 current = poolOf[msg.sender];
        if (current == bytes32(0)) revert NotInPool(msg.sender);

        delete poolOf[msg.sender];
        emit PoolLeft(msg.sender, current);
    }

    function poolTaxBps(bytes32 poolId) external view returns (uint16) {
        return pools[poolId].taxBps;
    }

    // ──────────────────────────────────────────────────────────────────
    // Reputation / audit hooks
    // ──────────────────────────────────────────────────────────────────

    function addDonationCredit(address node, uint256 weiAmount)
        external
        onlyRole(AUDIT_ROLE)
    {
        reputations[node].donatedVerified += weiAmount;
        emit DonationCredited(node, weiAmount);
    }

    /// @notice Applies an audit outcome to a worker's reputation. On pass,
    ///         earnedScore += 1. On fail, earnedScore -= severityBps and
    ///         defaultCount++ if severity exceeds the heavy threshold.
    ///         If defaultCount crosses DEFAULT_BURN_THRESHOLD and the worker
    ///         has a Registry identity, that identity is burned (wrapped in
    ///         try/catch so a non-minted worker doesn't abort the audit).
    function onAuditOutcome(
        bytes32 /*jobId*/,
        address worker,
        bool pass,
        int16 severityBps
    ) external onlyRole(AUDIT_ROLE) {
        RepRec storage rep = reputations[worker];

        if (pass) {
            // Small monotonic gain. Future versions may scale by an
            // inverse-severity factor (rewarding clean low-severity work
            // more than borderline passes).
            rep.earnedScore += 1;
        } else {
            // Severity already in bps; treat as raw score units.
            rep.earnedScore -= int256(severityBps);
            if (severityBps > HEAVY_DEFAULT_SEVERITY_BPS) {
                unchecked {
                    rep.defaultCount += 1;
                }
            }
        }

        if (
            rep.defaultCount >= DEFAULT_BURN_THRESHOLD &&
            registry != address(0)
        ) {
            // Burn the identity if one exists. We swallow reverts so a
            // worker without a minted identity (or any other Registry-side
            // failure) doesn't block the audit from updating reputation.
            try IRegistry(registry).tokenOf(worker) returns (uint256 tokenId) {
                try IRegistry(registry).burnIdentity(tokenId) {
                    emit IdentityBurnTriggered(worker);
                } catch {
                    // burn failed (e.g., Federation lacks FEDERATION_ROLE);
                    // swallow — reputation update still applies.
                }
            } catch {
                // tokenOf reverted (worker never minted); nothing to burn.
            }
        }

        emit RepUpdated(worker, rep.earnedScore, rep.defaultCount);
    }

    /// @notice Returns the effective reputation cap (in wei-comparable
    ///         units) for a node: the minimum of
    ///           - earnedScore + poolEndorsement (signed),
    ///           - donatedVerified (wei, cast to int256),
    ///           - and for solo nodes, soloRepCapWei.
    function effectiveReputationCap(address node) external view returns (int256) {
        RepRec storage rep = reputations[node];
        int256 score = rep.earnedScore + rep.poolEndorsement;
        int256 donated = int256(rep.donatedVerified);
        int256 cap = score < donated ? score : donated;

        if (poolOf[node] == bytes32(0)) {
            int256 solo = int256(soloRepCapWei);
            if (cap > solo) cap = solo;
        }
        return cap;
    }

    function defaultCount(address node) external view returns (uint32) {
        return reputations[node].defaultCount;
    }

    // ──────────────────────────────────────────────────────────────────
    // Credit lines
    // ──────────────────────────────────────────────────────────────────

    /// @notice Sets the caller's per-client credit extension policy. Reverts
    ///         if the policy violates the Sybil floor
    ///         (`2 × perNodeMaxWei ≤ minIdentityCreationDonationWei`) or if
    ///         `totalExposureWei < perNodeMaxWei`.
    function setPerClientCredit(uint256 perNodeMaxWei, uint256 totalExposureWei) external {
        if (perNodeMaxWei * 2 > minIdentityCreationDonationWei) {
            revert SybilFloorViolation(perNodeMaxWei, minIdentityCreationDonationWei);
        }
        if (totalExposureWei < perNodeMaxWei) {
            revert InvalidCreditPolicy(perNodeMaxWei, totalExposureWei);
        }

        creditPolicies[msg.sender] = CreditPolicy({
            perNodeMaxWei: perNodeMaxWei,
            totalExposureWei: totalExposureWei
        });
        emit CreditPolicySet(msg.sender, perNodeMaxWei, totalExposureWei);
    }

    /// @notice Extends credit from `creditor` to `debtor`. Returns false (no
    ///         revert) if either the per-node or total-exposure cap would be
    ///         breached, so the Orchestrator can decide what to do without
    ///         eating a gas penalty for the revert path.
    function consumeCredit(
        address creditor,
        address debtor,
        uint256 weiAmount
    ) external onlyRole(ORCHESTRATOR_ROLE) returns (bool) {
        CreditPolicy storage p = creditPolicies[creditor];

        if (outstandingExposure[creditor] + weiAmount > p.totalExposureWei) {
            return false;
        }
        if (debtWei[creditor][debtor] + weiAmount > p.perNodeMaxWei) {
            return false;
        }

        outstandingExposure[creditor] += weiAmount;
        debtWei[creditor][debtor] += weiAmount;
        emit CreditExtended(creditor, debtor, weiAmount);
        return true;
    }

    /// @notice Repays previously-extended credit. Reverts if the (creditor,
    ///         debtor) pair has insufficient outstanding debt.
    function repayCredit(
        address creditor,
        address debtor,
        uint256 weiAmount
    ) external onlyRole(ORCHESTRATOR_ROLE) {
        uint256 outstanding = debtWei[creditor][debtor];
        if (outstanding < weiAmount) {
            revert InsufficientDebt(creditor, debtor, outstanding, weiAmount);
        }

        unchecked {
            debtWei[creditor][debtor] = outstanding - weiAmount;
            outstandingExposure[creditor] -= weiAmount;
        }
        emit CreditRepaid(creditor, debtor, weiAmount);
    }

    // ──────────────────────────────────────────────────────────────────
    // Governance
    // ──────────────────────────────────────────────────────────────────

    function updateMinIdentityCreationDonation(uint256 newMinWei)
        external
        onlyRole(DEFAULT_ADMIN_ROLE)
    {
        uint256 old = minIdentityCreationDonationWei;
        minIdentityCreationDonationWei = newMinWei;
        emit MinDonationUpdated(old, newMinWei);
    }

    function updateSoloRepCap(uint256 newCapWei) external onlyRole(DEFAULT_ADMIN_ROLE) {
        uint256 old = soloRepCapWei;
        soloRepCapWei = newCapWei;
        emit SoloRepCapUpdated(old, newCapWei);
    }

    // ──────────────────────────────────────────────────────────────────
    // UUPS authorization
    // ──────────────────────────────────────────────────────────────────

    function _authorizeUpgrade(address) internal override onlyRole(UPGRADER_ROLE) {}
}
