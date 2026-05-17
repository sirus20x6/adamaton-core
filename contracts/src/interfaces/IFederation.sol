// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

/// @title IFederation
/// @notice Pools, reputation, and credit-line surface for the P2P compute
///         network. See Federation.sol for the canonical implementation.
/// @dev    All economic amounts are wei (uint256); the Go adapter at the
///         FFI boundary converts to/from gwei (int64). Reputation scores
///         are signed (int256) — heavy slashing can drive a worker
///         negative, which makes them ineligible until they recover.
interface IFederation {
    // ──────────────────────────────────────────────────────────────────
    // Structs (mirrored from the implementation)
    // ──────────────────────────────────────────────────────────────────

    struct PoolRec {
        address operator;
        uint16 taxBps;
        uint8 tier;
        bool kycRequired;
        uint256 totalStake;
        uint256 volume;
    }

    struct RepRec {
        int256 earnedScore;
        uint256 donatedVerified;
        int256 poolEndorsement;
        uint32 defaultCount;
    }

    struct CreditPolicy {
        uint256 perNodeMaxWei;
        uint256 totalExposureWei;
    }

    // ──────────────────────────────────────────────────────────────────
    // Genesis (one-shot)
    // ──────────────────────────────────────────────────────────────────

    function bootstrapGenesis(
        address founder,
        int256 premineEarnedScore,
        uint256 premineDonatedWei
    ) external;

    // ──────────────────────────────────────────────────────────────────
    // Pools
    // ──────────────────────────────────────────────────────────────────

    function registerPool(uint16 taxBps, bool kycRequired) external returns (bytes32 poolId);
    function joinPool(bytes32 poolId) external;
    function leavePool() external;
    function poolTaxBps(bytes32 poolId) external view returns (uint16);

    // ──────────────────────────────────────────────────────────────────
    // Reputation / audit hooks
    // ──────────────────────────────────────────────────────────────────

    function addDonationCredit(address node, uint256 weiAmount) external;
    function onAuditOutcome(bytes32 jobId, address worker, bool pass, int16 severityBps) external;
    function effectiveReputationCap(address node) external view returns (int256);
    function defaultCount(address node) external view returns (uint32);

    // ──────────────────────────────────────────────────────────────────
    // Credit lines
    // ──────────────────────────────────────────────────────────────────

    function setPerClientCredit(uint256 perNodeMaxWei, uint256 totalExposureWei) external;
    function consumeCredit(address creditor, address debtor, uint256 weiAmount)
        external
        returns (bool);
    function repayCredit(address creditor, address debtor, uint256 weiAmount) external;

    // ──────────────────────────────────────────────────────────────────
    // Governance
    // ──────────────────────────────────────────────────────────────────

    function updateMinIdentityCreationDonation(uint256 newMinWei) external;
}
