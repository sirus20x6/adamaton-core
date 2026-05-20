// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {UUPSUpgradeable} from "@openzeppelin/contracts-upgradeable/proxy/utils/UUPSUpgradeable.sol";
import {AccessControlUpgradeable} from "@openzeppelin/contracts-upgradeable/access/AccessControlUpgradeable.sol";
import {Initializable} from "@openzeppelin/contracts-upgradeable/proxy/utils/Initializable.sol";
import {ECDSA} from "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import {MessageHashUtils} from "@openzeppelin/contracts/utils/cryptography/MessageHashUtils.sol";
import {IAudit} from "./interfaces/IAudit.sol";
import {IPoseidonT3, IPoseidonT5} from "./interfaces/IPoseidon.sol";

// ──────────────────────────────────────────────────────────────────────
// Minimal cross-contract interfaces — only the calls Audit.finalize makes.
// Ledger.sol and Federation.sol are written in parallel; if their final
// surface diverges, update the calls here to match. The Ledger.releaseFromJob
// and settleJob shapes mirror src/interfaces/ILedger.sol exactly.
// ──────────────────────────────────────────────────────────────────────

interface ILedgerMin {
    function releaseFromJob(bytes32 jobId, uint16 slashFractionBps)
        external
        returns (uint256 slashed, uint256 returned);

    function settleJob(bytes32 jobId, uint16 poolTaxBps) external returns (uint256 paidWei);
}

interface IFederationMin {
    function onAuditOutcome(bytes32 jobId, address worker, bool pass, int16 severityBps) external;

    function repayCredit(address creditor, address debtor, uint256 weiAmount) external;
}

interface IRegistryMin {
    function idCommOfNode(address node) external view returns (bytes32);
}

/// @title Audit — verifier-quorum outcome posting + 24h dispute window.
/// @notice Verifiers sign an outcome tuple off-chain; postOutcome records
///         it after checking ≥ M-of-N unique VERIFIER_ROLE signatures.
///         After DISPUTE_WINDOW elapses, anyone may call finalize, which
///         routes settlement through Ledger and Federation. The pass and
///         fail paths are mutually exclusive at the Ledger level: pass →
///         settleJob; fail → releaseFromJob(severity). Either consumes
///         the lock record. Then onAuditOutcome is called for the rep
///         update. If a challenge was flagged during the window,
///         finalize records the challenged state and skips settlement;
///         full dispute arbitration is v1.x.
/// @dev    repayCredit is intentionally NOT called from finalize in v1.0.
///         The Audit contract has no view into creditor/debtor pairings
///         (those live in the orchestrator), so the orchestrator observes
///         OutcomeFinalized and calls Federation.repayCredit off-chain.
///         A future v1.x can fold the pairing into the outcome tuple if
///         needed.
contract Audit is Initializable, UUPSUpgradeable, AccessControlUpgradeable, IAudit {
    using MessageHashUtils for bytes32;

    bytes32 public constant VERIFIER_ROLE = keccak256("VERIFIER");
    bytes32 public constant UPGRADER_ROLE = keccak256("UPGRADER");

    struct Outcome {
        bytes32 jobId;
        address worker;
        uint16 similarityBps;
        bool pass;
        int16 severityBps;
        uint64 postedAt;
        uint64 finalizesAt;
        /// @notice Phase 8.3 — deterministic leaf hash committing to the
        ///         (jobId, pass, severityBps, signature-set) tuple.
        ///         Workers include this leaf in their off-chain Merkle
        ///         tree of reputation outcomes; the ZK circuit
        ///         (ADR-003) opens against it. APPEND-ONLY field —
        ///         pre-upgrade outcomes have leafHash=0 (uncomputed)
        ///         and are not usable as ZK leaves; only outcomes
        ///         posted AFTER this upgrade carry a valid leafHash.
        bytes32 leafHash;
    }

    mapping(bytes32 => Outcome) public outcomes;
    mapping(bytes32 => bool) public finalized;
    mapping(bytes32 => bool) public challenged;

    uint64 public constant DISPUTE_WINDOW = 24 hours;
    uint8 public verifierQuorum;
    address public ledger;
    address public federation;
    uint16 public defaultPoolTaxBps;

    // ── Phase 8.3 (PR 4b-2c) — audit accumulator ──────────────────────
    // Append-only Poseidon Merkle tree of every outcome leaf, mirroring
    // IncrementalMerkleTree.sol + p2p/reputation/zk.PoseidonTree (same
    // depth, zero-ladder, and pair-hash order, asserted by
    // test/AuditAccumulator*.t.sol). Workers prove inclusion here via the
    // ZK reputation circuit. These 7 slots are carved from the former
    // _gap[43] (now [36]); the proxy's trailing reserved slots are
    // unmoved, so the upgrade is storage-safe. All accumulator state is
    // dormant until initializeAccumulator (reinitializer v2) runs.
    uint256 public constant ACC_TREE_DEPTH = 20;
    /// @dev bn254 scalar field order — Poseidon inputs are reduced mod
    ///      this so the on-chain leaf matches the Go + circom field
    ///      arithmetic (which also reduce). Matches
    ///      p2p/reputation/zk.reduceField.
    uint256 internal constant BN254_ORDER =
        21888242871839275222246405745257275088548364400416034343698204186575808495617;

    address public registry; // idComm attribution source (PR 7)
    IPoseidonT3 public accPoseidonT3; // 2-input node hash
    IPoseidonT5 public accPoseidonT5; // 4-input leaf hash
    uint256 public accNextLeafIndex;
    uint256 public accRoot;
    mapping(uint256 level => uint256) public accFilledSubtrees;
    mapping(uint256 level => uint256) public accZeros;

    uint256[36] private _gap;

    event OutcomePosted(
        bytes32 indexed jobId,
        address indexed worker,
        bool pass,
        uint16 similarityBps,
        bytes32 leafHash
    );
    event OutcomeChallenged(bytes32 indexed jobId, address indexed challenger);
    event OutcomeFinalized(bytes32 indexed jobId);
    event OutcomeFinalizedChallenged(bytes32 indexed jobId);
    event LedgerUpdated(address indexed oldLedger, address indexed newLedger);
    event FederationUpdated(address indexed oldFed, address indexed newFed);
    event VerifierQuorumUpdated(uint8 oldQuorum, uint8 newQuorum);
    event AccumulatorInitialized(
        address registry, address poseidonT3, address poseidonT5, uint256 initialRoot
    );
    /// @notice Emitted when an outcome leaf is appended to the audit
    ///         accumulator. `leaf` is the Poseidon(jobId, idComm, pass,
    ///         severityBps) value; workers reconstruct the tree + their
    ///         Merkle paths from the (index, leaf) stream. idComm is
    ///         deliberately NOT emitted — leaves stay unlinkable to a
    ///         worker EOA, per ADR-003.
    event AccumulatorLeafAppended(
        uint256 indexed index, uint256 leaf, uint256 newRoot, bytes32 indexed jobId
    );

    error ArrayLengthMismatch();
    error BelowQuorum(uint256 supplied, uint256 required);
    error AlreadyPosted(bytes32 jobId);
    error SimilarityOutOfRange(uint16 supplied);
    error SeverityOutOfRange(int16 supplied);
    error SignerMismatch(address expected, address recovered);
    error DuplicateVerifier(address verifier);
    error VerifierMissingRole(address verifier);
    error UnknownJob(bytes32 jobId);
    error AlreadyFinalized(bytes32 jobId);
    error WindowClosed(bytes32 jobId);
    error WindowOpen(bytes32 jobId);
    error ZeroAddress();
    error ZeroQuorum();
    error AccumulatorFull();

    /// @custom:oz-upgrades-unsafe-allow constructor
    constructor() {
        _disableInitializers();
    }

    /// @param safe       Gnosis Safe address that holds DEFAULT_ADMIN_ROLE
    ///                   + UPGRADER_ROLE.
    /// @param ledger_    Ledger contract address (releaseFromJob/settleJob).
    /// @param federation_ Federation contract address (onAuditOutcome).
    /// @param quorum     Minimum number of unique verifier signatures
    ///                   required for postOutcome (M of N).
    function initialize(address safe, address ledger_, address federation_, uint8 quorum)
        public
        initializer
    {
        require(safe != address(0), "safe=0");
        require(ledger_ != address(0), "ledger=0");
        require(federation_ != address(0), "federation=0");
        require(quorum != 0, "quorum=0");

        __AccessControl_init();

        _grantRole(DEFAULT_ADMIN_ROLE, safe);
        _grantRole(UPGRADER_ROLE, safe);

        ledger = ledger_;
        federation = federation_;
        verifierQuorum = quorum;
    }

    /// @notice Phase 8.3 (PR 4b-2c) accumulator bring-up. Run once as a
    ///         reinitializer — either via upgradeToAndCall on the live
    ///         proxy, or right after initialize for a fresh deploy. Wires
    ///         the Registry (idComm attribution) + the two Poseidon hash
    ///         contracts and seeds the empty-tree zero ladder so the
    ///         first leaf inserts against the correct empty subtrees.
    /// @param registry_   Registry proxy — postOutcome looks up the
    ///                    worker's idComm via idCommOfNode.
    /// @param poseidonT3_ Deployed 2-input Poseidon (node hash).
    /// @param poseidonT5_ Deployed 4-input Poseidon (leaf hash).
    function initializeAccumulator(
        address registry_,
        IPoseidonT3 poseidonT3_,
        IPoseidonT5 poseidonT5_
    ) external onlyRole(UPGRADER_ROLE) reinitializer(2) {
        if (
            registry_ == address(0) || address(poseidonT3_) == address(0)
                || address(poseidonT5_) == address(0)
        ) revert ZeroAddress();

        registry = registry_;
        accPoseidonT3 = poseidonT3_;
        accPoseidonT5 = poseidonT5_;

        // Zero ladder: accZeros[0] = 0 (empty-leaf sentinel); each level
        // up is Poseidon(prev, prev). Identical to IncrementalMerkleTree's
        // constructor + the Go PoseidonTree empty ladder.
        uint256 cur = 0;
        accZeros[0] = 0;
        accFilledSubtrees[0] = 0;
        for (uint256 i = 1; i < ACC_TREE_DEPTH; i++) {
            cur = poseidonT3_.poseidon([cur, cur]);
            accZeros[i] = cur;
            accFilledSubtrees[i] = cur;
        }
        accRoot = poseidonT3_.poseidon([cur, cur]);

        emit AccumulatorInitialized(
            registry_, address(poseidonT3_), address(poseidonT5_), accRoot
        );
    }

    // ──────────────────────────────────────────────────────────────────
    // Outcome posting
    // ──────────────────────────────────────────────────────────────────

    function postOutcome(
        bytes32 jobId,
        address worker,
        uint16 similarityBps,
        bool pass,
        int16 severityBps,
        address[] calldata verifiers,
        bytes[] calldata sigs
    ) external {
        if (verifiers.length != sigs.length) revert ArrayLengthMismatch();
        if (verifiers.length < verifierQuorum) {
            revert BelowQuorum(verifiers.length, verifierQuorum);
        }
        if (outcomes[jobId].postedAt != 0) revert AlreadyPosted(jobId);
        if (similarityBps > 10_000) revert SimilarityOutOfRange(similarityBps);
        if (severityBps > 10_000 || severityBps < -10_000) revert SeverityOutOfRange(severityBps);

        bytes32 msgHash = keccak256(
            abi.encode(
                block.chainid, address(this), jobId, worker, similarityBps, pass, severityBps
            )
        );
        bytes32 ethSigned = msgHash.toEthSignedMessageHash();

        // Local uniqueness check; bounded by the verifiers array length.
        address[] memory seen = new address[](verifiers.length);
        for (uint256 i = 0; i < verifiers.length; ++i) {
            address expected = verifiers[i];
            address recovered = ECDSA.recover(ethSigned, sigs[i]);
            if (recovered != expected) revert SignerMismatch(expected, recovered);
            if (!hasRole(VERIFIER_ROLE, recovered)) revert VerifierMissingRole(recovered);
            for (uint256 j = 0; j < i; ++j) {
                if (seen[j] == expected) revert DuplicateVerifier(expected);
            }
            seen[i] = expected;
        }

        // Phase 8.3 leaf hash + write + emit are pushed into a helper
        // so postOutcome stays under solc's stack-depth limit without
        // turning on via_ir at the project level. The helper handles
        // both the storage write and the event emission since they
        // share all of the same locals.
        _writeOutcomeAndEmit(jobId, worker, similarityBps, pass, severityBps, sigs);
        _appendAccumulatorLeaf(jobId, worker, pass, severityBps);
    }

    // ──────────────────────────────────────────────────────────────────
    // Audit accumulator (Phase 8.3 PR 4b-2c)
    // ──────────────────────────────────────────────────────────────────

    /// @notice Current root of the audit accumulator. bytes32(0)-ish
    ///         empty-tree root before the first leaf; the worker's ZK
    ///         proof opens against this exact value.
    function accumulatorRoot() external view returns (bytes32) {
        return bytes32(accRoot);
    }

    /// @dev Compute the worker's Poseidon outcome leaf and append it to
    ///      the accumulator. No-op when the accumulator is dormant (pre
    ///      v2-upgrade) or the worker has not registered an idComm — so
    ///      posting never reverts on the accumulator path. Failing
    ///      outcomes (pass=false) are still appended; the circuit simply
    ///      can't include them (it requires pass==1), but the on-chain
    ///      tree must match the leaf stream the worker reconstructs.
    function _appendAccumulatorLeaf(bytes32 jobId, address worker, bool pass, int16 severityBps)
        internal
    {
        if (address(accPoseidonT5) == address(0) || registry == address(0)) return;
        bytes32 idComm = _idCommOrZero(worker);
        if (idComm == bytes32(0)) return;

        // Clamp severity into the circuit's [0, 10000] leaf domain
        // (matches p2p/reputation/zk.PoseidonLeaf's uint16 severity;
        // negative severities are not part of a passing-audit leaf).
        uint256 sevField;
        if (severityBps > 0) {
            sevField = severityBps >= int16(10_000) ? 10_000 : uint256(uint16(severityBps));
        }

        uint256 leaf = accPoseidonT5.poseidon(
            [uint256(jobId) % BN254_ORDER, uint256(idComm) % BN254_ORDER, pass ? 1 : 0, sevField]
        );
        _accInsert(jobId, leaf);
    }

    /// @dev Registry.idCommOfNode reverts NotMinted for a worker without
    ///      an identity token; swallow that into a zero return so an
    ///      un-registered worker's outcome still posts (just without an
    ///      accumulator leaf).
    function _idCommOrZero(address worker) internal view returns (bytes32) {
        try IRegistryMin(registry).idCommOfNode(worker) returns (bytes32 c) {
            return c;
        } catch {
            return bytes32(0);
        }
    }

    /// @dev Tornado-style incremental insert — identical algorithm to
    ///      IncrementalMerkleTree._insert, operating on the appended
    ///      accumulator storage. O(depth) Poseidon hashes.
    function _accInsert(bytes32 jobId, uint256 leaf) internal {
        uint256 index = accNextLeafIndex;
        if (index >= (uint256(1) << ACC_TREE_DEPTH)) revert AccumulatorFull();

        uint256 currentIndex = index;
        uint256 currentHash = leaf;
        uint256 left;
        uint256 right;
        for (uint256 i = 0; i < ACC_TREE_DEPTH; i++) {
            if (currentIndex % 2 == 0) {
                left = currentHash;
                right = accZeros[i];
                accFilledSubtrees[i] = currentHash;
            } else {
                left = accFilledSubtrees[i];
                right = currentHash;
            }
            currentHash = accPoseidonT3.poseidon([left, right]);
            currentIndex /= 2;
        }

        accRoot = currentHash;
        accNextLeafIndex = index + 1;
        emit AccumulatorLeafAppended(index, leaf, currentHash, jobId);
    }

    /// @dev Write a freshly-validated outcome into storage and emit
    ///      OutcomePosted with the Phase 8.3 leaf hash. Split out of
    ///      postOutcome purely to keep that function's local-stack
    ///      under solc's depth ceiling — the 8-field struct + the
    ///      signature-verification locals would otherwise overflow.
    function _writeOutcomeAndEmit(
        bytes32 jobId,
        address worker,
        uint16 similarityBps,
        bool pass,
        int16 severityBps,
        bytes[] calldata sigs
    ) internal {
        bytes32 leafHash = _computeLeafHash(jobId, pass, severityBps, sigs);
        Outcome storage o = outcomes[jobId];
        o.jobId = jobId;
        o.worker = worker;
        o.similarityBps = similarityBps;
        o.pass = pass;
        o.severityBps = severityBps;
        uint64 nowTs = uint64(block.timestamp);
        o.postedAt = nowTs;
        o.finalizesAt = nowTs + DISPUTE_WINDOW;
        o.leafHash = leafHash;
        emit OutcomePosted(jobId, worker, pass, similarityBps, leafHash);
    }

    /// @dev Deterministic leaf hash for Phase 8.3 ZK reputation. The
    ///      shape is frozen by ADR-003: keccak256(abi.encode(jobId,
    ///      pass, severityBps, keccak256(abi.encodePacked(sigs)))).
    ///      Workers compute the same value off-chain when building
    ///      their Merkle tree of outcome leaves. The signature-bag is
    ///      folded so the leaf size stays constant regardless of
    ///      quorum.
    function _computeLeafHash(
        bytes32 jobId,
        bool pass,
        int16 severityBps,
        bytes[] calldata sigs
    ) internal pure returns (bytes32) {
        bytes memory packed;
        for (uint256 i = 0; i < sigs.length; ++i) {
            packed = abi.encodePacked(packed, sigs[i]);
        }
        return keccak256(abi.encode(jobId, pass, severityBps, keccak256(packed)));
    }

    // ──────────────────────────────────────────────────────────────────
    // Challenge — v1.0 is flag-only. proof is stored only in calldata
    // (not retained) since v1.0 has no on-chain verifier for it; v1.x
    // will add the verification path. Flagging blocks finalize from
    // settling, forcing the outcome into the challenged-finalize branch.
    // ──────────────────────────────────────────────────────────────────

    function challengeOutcome(bytes32 jobId, bytes calldata /*proof*/ ) external {
        Outcome storage o = outcomes[jobId];
        if (o.postedAt == 0) revert UnknownJob(jobId);
        if (finalized[jobId]) revert AlreadyFinalized(jobId);
        if (block.timestamp >= o.finalizesAt) revert WindowClosed(jobId);

        challenged[jobId] = true;
        emit OutcomeChallenged(jobId, msg.sender);
    }

    // ──────────────────────────────────────────────────────────────────
    // Finalize
    // ──────────────────────────────────────────────────────────────────

    function finalize(bytes32 jobId) external {
        Outcome storage o = outcomes[jobId];
        if (o.postedAt == 0) revert UnknownJob(jobId);
        if (finalized[jobId]) revert AlreadyFinalized(jobId);
        if (block.timestamp < o.finalizesAt) revert WindowOpen(jobId);

        finalized[jobId] = true;

        if (challenged[jobId]) {
            // v1.0: flag-only challenges park the outcome — Ledger keeps
            // its lock until v1.x dispute-arbitration unwinds it. The
            // orchestrator should treat OutcomeFinalizedChallenged as a
            // signal to invoke the off-chain appeals path.
            emit OutcomeFinalizedChallenged(jobId);
            return;
        }

        // Pass and fail paths are mutually exclusive at the Ledger level:
        // - settleJob releases the worker's stake AND pays out gross minus
        //   network tax (the lock record is consumed inside settleJob).
        // - releaseFromJob slashes per severity AND refunds the publisher's
        //   gross to their available balance (the lock record is consumed
        //   inside releaseFromJob).
        // Calling both would double-consume the lock — settleJob would
        // revert with UnknownJob. So branch on outcome and call exactly one.
        if (o.pass) {
            ILedgerMin(ledger).settleJob(jobId, defaultPoolTaxBps);
        } else {
            int16 sev = o.severityBps;
            uint16 slashFractionBps;
            if (sev <= 0) {
                slashFractionBps = 0;
            } else if (sev >= int16(10_000)) {
                slashFractionBps = 10_000;
            } else {
                slashFractionBps = uint16(uint256(int256(sev)));
            }
            ILedgerMin(ledger).releaseFromJob(jobId, slashFractionBps);
        }

        IFederationMin(federation).onAuditOutcome(jobId, o.worker, o.pass, o.severityBps);

        emit OutcomeFinalized(jobId);
    }

    // ──────────────────────────────────────────────────────────────────
    // Governance setters
    // ──────────────────────────────────────────────────────────────────

    function updateLedger(address newLedger) external onlyRole(DEFAULT_ADMIN_ROLE) {
        if (newLedger == address(0)) revert ZeroAddress();
        address old = ledger;
        ledger = newLedger;
        emit LedgerUpdated(old, newLedger);
    }

    function updateFederation(address newFed) external onlyRole(DEFAULT_ADMIN_ROLE) {
        if (newFed == address(0)) revert ZeroAddress();
        address old = federation;
        federation = newFed;
        emit FederationUpdated(old, newFed);
    }

    function updateVerifierQuorum(uint8 newQuorum) external onlyRole(DEFAULT_ADMIN_ROLE) {
        if (newQuorum == 0) revert ZeroQuorum();
        uint8 old = verifierQuorum;
        verifierQuorum = newQuorum;
        emit VerifierQuorumUpdated(old, newQuorum);
    }

    // ──────────────────────────────────────────────────────────────────
    // UUPS authorization
    // ──────────────────────────────────────────────────────────────────

    function _authorizeUpgrade(address) internal override onlyRole(UPGRADER_ROLE) {}
}
