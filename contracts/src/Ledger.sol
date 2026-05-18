// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {UUPSUpgradeable} from "@openzeppelin/contracts-upgradeable/proxy/utils/UUPSUpgradeable.sol";
import {AccessControlUpgradeable} from "@openzeppelin/contracts-upgradeable/access/AccessControlUpgradeable.sol";
import {Initializable} from "@openzeppelin/contracts-upgradeable/proxy/utils/Initializable.sol";
import {ReentrancyGuardTransient} from "@openzeppelin/contracts/utils/ReentrancyGuardTransient.sol";
import {Math} from "@openzeppelin/contracts/utils/math/Math.sol";
import {ILedger} from "./interfaces/ILedger.sol";

/// @title Ledger — stake escrow, slashing, settlement, network tax, insurance reserve.
/// @notice All amounts in wei (uint256). The Go adapter converts to/from
///         gwei (int64) for storage.
/// @dev    DIVERGENCE FROM v1.0 plan: `lockForJob` and `settleJob` were
///         re-shaped so the publisher's gross payment is escrowed at lock
///         time (alongside the worker's stake). This makes the settlement
///         math closed and reentrancy-safe: the contract holds both legs
///         of the trade for the lifetime of the job. The Audit contract
///         calls `releaseFromJob` for the slash path or `settleJob` for
///         the clean path — never both for the same job.
///
///         v1.0 simplification: `poolTaxBps` is currently routed into
///         `insuranceReserveWei` rather than to the pool operator. The
///         parameter is preserved on the surface so that v1.1's Federation
///         integration can flip the routing without re-shaping the API.
///
///         Storage layout: 6 state slots after the inherited upgradeable
///         base (locks mapping, availableWei, lockedWei, insuranceReserveWei,
///         networkTaxBps, plus the implicit gap). Reserve 50-N = 44 slots
///         so future versions can add fields without a storage gap collision
///         (matches Registry.sol's convention).
contract Ledger is
    Initializable,
    AccessControlUpgradeable,
    UUPSUpgradeable,
    ReentrancyGuardTransient,
    ILedger
{
    bytes32 public constant ORCHESTRATOR_ROLE = keccak256("ORCHESTRATOR");
    bytes32 public constant AUDIT_ROLE = keccak256("AUDIT");
    bytes32 public constant GOVERNANCE_ROLE = keccak256("GOVERNANCE");
    bytes32 public constant UPGRADER_ROLE = keccak256("UPGRADER");

    uint16 public constant NETWORK_TAX_FLOOR_BPS = 50; // 0.50%
    uint16 public constant NETWORK_TAX_CEILING_BPS = 500; // 5.00%
    uint16 public constant MAX_COMBINED_TAX_BPS = 5000; // 50% safety ceiling
    uint16 internal constant BPS_DENOM = 10_000;

    struct LockRec {
        address worker;
        address publisher;
        uint256 stakeWei;
        uint256 grossWei;
    }

    mapping(address node => uint256) public availableWei;
    mapping(bytes32 jobId => LockRec) public locks;
    mapping(address node => uint256) public lockedWei;

    uint256 public insuranceReserveWei;
    uint16 public networkTaxBps;

    /// @notice Phase 8.2 stealth-settlement announcer. Address of the
    ///         deployed StealthAnnouncer contract; set post-upgrade by
    ///         GOVERNANCE_ROLE via setStealthAnnouncer. address(0) =
    ///         stealth path disabled (settleJobToStealth reverts).
    /// @dev    Consumed from the v1.0 reserved gap to preserve the
    ///         exact storage layout of every prior slot. _gap shrinks
    ///         by 1 to compensate. Old slot value is zero on upgrade,
    ///         which is the natural "disabled" default — no migration
    ///         needed.
    address public stealthAnnouncer;

    uint256[43] private _gap; // was 44 in v1.0

    // ──────────────────────────────────────────────────────────────────
    // Events
    // ──────────────────────────────────────────────────────────────────

    event StakeDeposited(address indexed node, uint256 weiAmount);
    event StakeWithdrawn(address indexed node, uint256 weiAmount);
    event StakeLocked(
        bytes32 indexed jobId,
        address indexed worker,
        address indexed publisher,
        uint256 stakeWei,
        uint256 grossWei
    );
    event JobSlashed(bytes32 indexed jobId, uint256 slashedStakeWei, uint16 slashFractionBps);
    event JobSettled(
        bytes32 indexed jobId,
        address indexed worker,
        uint256 paidWei,
        uint256 networkTaxWei,
        uint256 poolTaxWei
    );
    event ReservePayout(address indexed to, uint256 weiAmount, bytes32 reasonHash);
    event NetworkTaxUpdated(uint16 oldBps, uint16 newBps);
    /// @notice Emitted by `setStealthAnnouncer` whenever GOVERNANCE_ROLE
    ///         rotates the announcer pointer. New = address(0) disables
    ///         the stealth path.
    event StealthAnnouncerUpdated(address indexed oldAnnouncer, address indexed newAnnouncer);
    /// @notice Emitted by `settleJobToStealth` — the stealth-payment
    ///         variant of JobSettled. Same accounting (paid + taxes)
    ///         but the recipient is the one-time stealthAddress rather
    ///         than the worker's EOA. Workers correlate this event
    ///         with the matching StealthAnnouncer.Announce off-chain.
    event JobSettledToStealth(
        bytes32 indexed jobId,
        address indexed worker,
        address indexed stealthAddress,
        uint256 paidWei,
        uint256 networkTaxWei,
        uint256 poolTaxWei
    );
    /// @notice Emitted when DEFAULT_ADMIN_ROLE force-releases a stranded lock
    ///         via `adminReleaseFromJob`. Both parties receive their full
    ///         original deposits; no slash, no settle, no tax. v1.2.
    event LockAdminReleased(
        bytes32 indexed jobId,
        address indexed worker,
        address indexed publisher,
        uint256 stakeWei,
        uint256 grossWei,
        bytes32 reasonHash
    );

    // ──────────────────────────────────────────────────────────────────
    // Errors
    // ──────────────────────────────────────────────────────────────────

    error InsufficientStake(address node, uint256 requested, uint256 available);
    error InsufficientReserve(uint256 requested, uint256 available);
    error JobIdReused(bytes32 jobId);
    error UnknownJob(bytes32 jobId);
    error InvalidWorker();
    error InvalidPublisher();
    error InvalidRecipient();
    error InvalidSlashFraction(uint16 bps);
    error CombinedTaxTooHigh(uint16 networkBps, uint16 poolBps, uint16 maxBps);
    error NetworkTaxOutOfRange(uint16 bps);
    error TransferFailed(address to, uint256 weiAmount);
    error InvalidStealthAddress();
    error StealthAnnouncerNotSet();
    error AnnounceCallFailed(bytes returndata);

    /// @custom:oz-upgrades-unsafe-allow constructor
    constructor() {
        _disableInitializers();
    }

    /// @param safe                      Gnosis Safe that holds DEFAULT_ADMIN_ROLE,
    ///                                  UPGRADER_ROLE, and GOVERNANCE_ROLE.
    /// @param orchestratorRoleHolder    Address granted ORCHESTRATOR_ROLE (the
    ///                                  Orchestrator contract). Pass address(0)
    ///                                  and grant later if it isn't deployed yet.
    /// @param auditRoleHolder           Address granted AUDIT_ROLE (the Audit
    ///                                  contract). Pass address(0) and grant
    ///                                  later if it isn't deployed yet.
    function initialize(
        address safe,
        address orchestratorRoleHolder,
        address auditRoleHolder
    ) public initializer {
        require(safe != address(0), "safe=0");

        __AccessControl_init();

        _grantRole(DEFAULT_ADMIN_ROLE, safe);
        _grantRole(UPGRADER_ROLE, safe);
        _grantRole(GOVERNANCE_ROLE, safe);
        if (orchestratorRoleHolder != address(0)) {
            _grantRole(ORCHESTRATOR_ROLE, orchestratorRoleHolder);
        }
        if (auditRoleHolder != address(0)) {
            _grantRole(AUDIT_ROLE, auditRoleHolder);
        }

        networkTaxBps = 100; // 1.00% initial
    }

    // ──────────────────────────────────────────────────────────────────
    // Staker-facing
    // ──────────────────────────────────────────────────────────────────

    function depositStake() external payable {
        availableWei[msg.sender] += msg.value;
        emit StakeDeposited(msg.sender, msg.value);
    }

    function withdrawStake(uint256 weiAmount) external nonReentrant {
        uint256 avail = availableWei[msg.sender];
        if (avail < weiAmount) revert InsufficientStake(msg.sender, weiAmount, avail);
        unchecked {
            availableWei[msg.sender] = avail - weiAmount;
        }
        (bool ok,) = msg.sender.call{value: weiAmount}("");
        if (!ok) revert TransferFailed(msg.sender, weiAmount);
        emit StakeWithdrawn(msg.sender, weiAmount);
    }

    function getStake(address node)
        external
        view
        returns (uint256 available, uint256 lockedTotal)
    {
        return (availableWei[node], lockedWei[node]);
    }

    // ──────────────────────────────────────────────────────────────────
    // Orchestrator-facing
    // ──────────────────────────────────────────────────────────────────

    /// @notice Move the worker's stake and the publisher's gross into escrow
    ///         under `jobId`.
    /// @param worker     Node performing the work; stakeWei is debited from its
    ///                   `availableWei`.
    /// @param publisher  Node paying for the work; grossWei is debited from its
    ///                   `availableWei` (the publisher must have pre-funded via
    ///                   `depositStake` — the contract uses one balance pool
    ///                   for both workers and publishers in v1.0).
    /// @param jobId      Unique job identifier. Reverts if already used.
    /// @param stakeWei   Worker stake to lock. May be zero (uncollateralized
    ///                   jobs are valid; the worker's reputation absorbs the
    ///                   risk via Federation in v1.1).
    /// @param grossWei   Publisher's pre-tax payment. May be zero (donation /
    ///                   gratis jobs).
    function lockForJob(
        address worker,
        address publisher,
        bytes32 jobId,
        uint256 stakeWei,
        uint256 grossWei
    ) external onlyRole(ORCHESTRATOR_ROLE) {
        if (worker == address(0)) revert InvalidWorker();
        if (publisher == address(0)) revert InvalidPublisher();
        if (locks[jobId].worker != address(0)) revert JobIdReused(jobId);

        if (stakeWei > 0) {
            uint256 wAvail = availableWei[worker];
            if (wAvail < stakeWei) revert InsufficientStake(worker, stakeWei, wAvail);
            unchecked {
                availableWei[worker] = wAvail - stakeWei;
                lockedWei[worker] += stakeWei;
            }
        }
        if (grossWei > 0) {
            uint256 pAvail = availableWei[publisher];
            if (pAvail < grossWei) revert InsufficientStake(publisher, grossWei, pAvail);
            unchecked {
                availableWei[publisher] = pAvail - grossWei;
            }
        }

        locks[jobId] = LockRec({
            worker: worker,
            publisher: publisher,
            stakeWei: stakeWei,
            grossWei: grossWei
        });

        emit StakeLocked(jobId, worker, publisher, stakeWei, grossWei);
    }

    // ──────────────────────────────────────────────────────────────────
    // Audit-facing
    // ──────────────────────────────────────────────────────────────────

    /// @notice Slash path. Returns `returnedStake` to the worker's available
    ///         balance, sends `slashedStake` to the insurance reserve, and
    ///         refunds the publisher's full grossWei (no work, no charge).
    ///         MUST NOT be paired with `settleJob` for the same jobId.
    function releaseFromJob(bytes32 jobId, uint16 slashFractionBps)
        external
        onlyRole(AUDIT_ROLE)
        returns (uint256 slashedStake, uint256 returnedStake)
    {
        if (slashFractionBps > BPS_DENOM) revert InvalidSlashFraction(slashFractionBps);
        LockRec memory rec = locks[jobId];
        if (rec.worker == address(0)) revert UnknownJob(jobId);

        // Compute slashed via mulDiv, derive returned via subtraction so the
        // sum is exact (no dust).
        slashedStake = Math.mulDiv(rec.stakeWei, slashFractionBps, BPS_DENOM);
        returnedStake = rec.stakeWei - slashedStake;

        // Release worker's locked balance accounting.
        if (rec.stakeWei > 0) {
            unchecked {
                lockedWei[rec.worker] -= rec.stakeWei;
            }
        }
        if (returnedStake > 0) {
            availableWei[rec.worker] += returnedStake;
        }
        if (slashedStake > 0) {
            insuranceReserveWei += slashedStake;
        }

        // Refund the publisher in full — no work was paid for.
        if (rec.grossWei > 0) {
            availableWei[rec.publisher] += rec.grossWei;
        }

        delete locks[jobId];

        emit JobSlashed(jobId, slashedStake, slashFractionBps);
    }

    /// @notice v1.2: Admin force-release of a stranded lock. Refunds both
    ///         the worker's stake and the publisher's gross to their
    ///         available balances without slashing or settling. Intended
    ///         for locks the orchestrator created and then abandoned
    ///         before any audit outcome was posted on chain — provider or
    ///         audit-machinery failures (cf. `releaseLockOnError` in
    ///         p2p/orchestrator under DeferSettlement). Those locks have
    ///         no finalize path that would otherwise unwind them; this
    ///         is the operator's escape hatch.
    ///
    ///         `reasonHash` is recorded in the event for audit trails.
    ///         Operators conventionally pass keccak256("provider_error"),
    ///         keccak256("audit_error"), keccak256("manual_recovery"),
    ///         etc.; the contract does NOT interpret it.
    ///
    ///         Caller: DEFAULT_ADMIN_ROLE (the operator's admin EOA /
    ///         Safe). Does NOT consume the AUDIT_ROLE settle/release path;
    ///         pairs cleanly with `releaseFromJob` and `settleJob` because
    ///         all three delete the lock record atomically.
    function adminReleaseFromJob(bytes32 jobId, bytes32 reasonHash)
        external
        onlyRole(DEFAULT_ADMIN_ROLE)
    {
        LockRec memory rec = locks[jobId];
        if (rec.worker == address(0)) revert UnknownJob(jobId);

        // Worker side: release locked accounting + refund the stake.
        if (rec.stakeWei > 0) {
            unchecked {
                lockedWei[rec.worker] -= rec.stakeWei;
            }
            availableWei[rec.worker] += rec.stakeWei;
        }
        // Publisher side: refund the gross.
        if (rec.grossWei > 0) {
            availableWei[rec.publisher] += rec.grossWei;
        }

        delete locks[jobId];

        emit LockAdminReleased(
            jobId,
            rec.worker,
            rec.publisher,
            rec.stakeWei,
            rec.grossWei,
            reasonHash
        );
    }

    /// @notice Clean settlement. Pays the worker `paidWei = grossWei -
    ///         networkTax - poolTax`, routes the network tax to the insurance
    ///         reserve, routes the pool tax to the insurance reserve (v1.0
    ///         simplification — see the contract-level note), and releases
    ///         the worker's full stake. MUST NOT be paired with
    ///         `releaseFromJob` for the same jobId.
    function settleJob(bytes32 jobId, uint16 poolTaxBps)
        external
        onlyRole(AUDIT_ROLE)
        returns (uint256 paidWei)
    {
        uint16 netBps = networkTaxBps;
        uint32 combined = uint32(netBps) + uint32(poolTaxBps);
        if (combined > MAX_COMBINED_TAX_BPS) {
            revert CombinedTaxTooHigh(netBps, poolTaxBps, MAX_COMBINED_TAX_BPS);
        }

        LockRec memory rec = locks[jobId];
        if (rec.worker == address(0)) revert UnknownJob(jobId);

        // Compute network + pool tax via mulDiv; derive paidWei by subtraction
        // so the sum is exact (no dust).
        uint256 networkTaxWei = Math.mulDiv(rec.grossWei, netBps, BPS_DENOM);
        uint256 poolTaxWei = Math.mulDiv(rec.grossWei, poolTaxBps, BPS_DENOM);
        paidWei = rec.grossWei - networkTaxWei - poolTaxWei;

        // Release stake (clean path = no slash).
        if (rec.stakeWei > 0) {
            unchecked {
                lockedWei[rec.worker] -= rec.stakeWei;
            }
            availableWei[rec.worker] += rec.stakeWei;
        }

        // Pay the worker their net.
        if (paidWei > 0) {
            availableWei[rec.worker] += paidWei;
        }

        // Route tax. TODO(v1.1): direct poolTax to the pool operator's
        // available balance via Federation.poolOperatorOf(rec.worker). For
        // v1.0 both legs collapse into the insurance reserve.
        uint256 reserveDelta = networkTaxWei + poolTaxWei;
        if (reserveDelta > 0) {
            insuranceReserveWei += reserveDelta;
        }

        delete locks[jobId];

        emit JobSettled(jobId, rec.worker, paidWei, networkTaxWei, poolTaxWei);
    }

    // ──────────────────────────────────────────────────────────────────
    // Governance-facing
    // ──────────────────────────────────────────────────────────────────

    function payoutFromReserve(address to, uint256 weiAmount, bytes32 reasonHash)
        external
        onlyRole(GOVERNANCE_ROLE)
        nonReentrant
    {
        if (to == address(0)) revert InvalidRecipient();
        uint256 reserve = insuranceReserveWei;
        if (reserve < weiAmount) revert InsufficientReserve(weiAmount, reserve);
        unchecked {
            insuranceReserveWei = reserve - weiAmount;
        }
        (bool ok,) = to.call{value: weiAmount}("");
        if (!ok) revert TransferFailed(to, weiAmount);
        emit ReservePayout(to, weiAmount, reasonHash);
    }

    function updateNetworkTaxBps(uint16 newBps) external onlyRole(GOVERNANCE_ROLE) {
        if (newBps < NETWORK_TAX_FLOOR_BPS || newBps > NETWORK_TAX_CEILING_BPS) {
            revert NetworkTaxOutOfRange(newBps);
        }
        uint16 old = networkTaxBps;
        networkTaxBps = newBps;
        emit NetworkTaxUpdated(old, newBps);
    }

    /// @notice Set or replace the StealthAnnouncer the stealth-settlement
    ///         path emits Announce events through. Pass address(0) to
    ///         disable the stealth path entirely (settleJobToStealth
    ///         will revert with StealthAnnouncerNotSet).
    function setStealthAnnouncer(address newAnnouncer) external onlyRole(GOVERNANCE_ROLE) {
        address old = stealthAnnouncer;
        stealthAnnouncer = newAnnouncer;
        emit StealthAnnouncerUpdated(old, newAnnouncer);
    }

    // ──────────────────────────────────────────────────────────────────
    // Phase 8.2 stealth settlement
    // ──────────────────────────────────────────────────────────────────

    /// @notice Stealth-address variant of `settleJob`. Performs the same
    ///         accounting (worker stake → worker.availableWei; gross −
    ///         tax → recipient's availableWei) but the recipient is the
    ///         publisher-supplied one-time `stealthAddress` rather than
    ///         the worker's EOA. Fires both `JobSettledToStealth` and a
    ///         `StealthAnnouncer.Announce` event in the same tx so a
    ///         scanner sees the announcement and the payment landing
    ///         atomically.
    ///
    /// @dev    The stealth recipient is treated as an ordinary
    ///         stake-holder of the Ledger: `paidWei` lands in
    ///         `availableWei[stealthAddress]` and the recipient pulls
    ///         it down with `withdrawStake` signed by the recovered
    ///         spending key. No ETH leaves the contract here — same
    ///         transient-free behaviour as `settleJob`.
    ///
    ///         MUST NOT be paired with `settleJob` or `releaseFromJob`
    ///         for the same jobId (the existing UnknownJob revert at
    ///         the second call enforces that — the lock record is
    ///         deleted by whichever finalizer fires first).
    ///
    /// @param jobId             Lock-record key (set by lockForJob).
    /// @param stealthAddress    One-time recipient EOA, ERC-5564.
    /// @param schemeId          Stealth scheme id (1 = SECP256k1 +
    ///                          keccak + 1-byte view tag). Forwarded to
    ///                          the announcer; not interpreted here.
    /// @param ephemeralPubKey   33-byte compressed secp256k1 point,
    ///                          publisher's per-payment ephemeral
    ///                          public key. Forwarded to the announcer.
    /// @param metadata          Free-form bytes; first byte is the
    ///                          view tag for scheme 1.
    /// @param poolTaxBps        Pool tax in basis points; same combined
    ///                          cap as `settleJob`.
    /// @dev Caller-supplied arguments to `settleJobToStealth`, packed
    ///      into a struct to keep the function under solc's stack-
    ///      depth limit without enabling via_ir at the project level.
    struct StealthSettlement {
        bytes32 jobId;
        address stealthAddress;
        uint256 schemeId;
        bytes ephemeralPubKey;
        bytes metadata;
        uint16 poolTaxBps;
    }

    function settleJobToStealth(StealthSettlement calldata s)
        external
        onlyRole(AUDIT_ROLE)
        returns (uint256 paidWei)
    {
        if (s.stealthAddress == address(0)) revert InvalidStealthAddress();
        if (stealthAnnouncer == address(0)) revert StealthAnnouncerNotSet();

        uint16 netBps = networkTaxBps;
        if (uint32(netBps) + uint32(s.poolTaxBps) > MAX_COMBINED_TAX_BPS) {
            revert CombinedTaxTooHigh(netBps, s.poolTaxBps, MAX_COMBINED_TAX_BPS);
        }

        LockRec memory rec = locks[s.jobId];
        if (rec.worker == address(0)) revert UnknownJob(s.jobId);

        uint256 networkTaxWei = Math.mulDiv(rec.grossWei, netBps, BPS_DENOM);
        uint256 poolTaxWei = Math.mulDiv(rec.grossWei, s.poolTaxBps, BPS_DENOM);
        paidWei = rec.grossWei - networkTaxWei - poolTaxWei;

        // Release worker stake — clean path, same as settleJob.
        if (rec.stakeWei > 0) {
            unchecked {
                lockedWei[rec.worker] -= rec.stakeWei;
            }
            availableWei[rec.worker] += rec.stakeWei;
        }

        // Pay the STEALTH ADDRESS, not the worker's EOA — the load-
        // bearing privacy delta vs settleJob.
        if (paidWei > 0) {
            availableWei[s.stealthAddress] += paidWei;
        }

        uint256 reserveDelta = networkTaxWei + poolTaxWei;
        if (reserveDelta > 0) {
            insuranceReserveWei += reserveDelta;
        }

        delete locks[s.jobId];

        emit JobSettledToStealth(
            s.jobId, rec.worker, s.stealthAddress, paidWei, networkTaxWei, poolTaxWei
        );

        _emitAnnounce(s);
    }

    /// @dev Low-level call into the configured announcer so Ledger stays
    ///      loosely coupled with the StealthAnnouncer contract — the
    ///      announcer can be redeployed (new scheme, new event sig)
    ///      without re-upgrading Ledger. Split out of settleJobToStealth
    ///      to keep that function under solc's stack-depth limit.
    function _emitAnnounce(StealthSettlement calldata s) internal {
        (bool ok, bytes memory ret) = stealthAnnouncer.call(
            abi.encodeWithSignature(
                "announce(uint256,address,bytes,bytes)",
                s.schemeId,
                s.stealthAddress,
                s.ephemeralPubKey,
                s.metadata
            )
        );
        if (!ok) {
            revert AnnounceCallFailed(ret);
        }
    }

    // ──────────────────────────────────────────────────────────────────
    // UUPS authorization
    // ──────────────────────────────────────────────────────────────────

    function _authorizeUpgrade(address) internal override onlyRole(UPGRADER_ROLE) {}
}
