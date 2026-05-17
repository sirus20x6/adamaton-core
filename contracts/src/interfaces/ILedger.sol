// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

/// @title ILedger
/// @notice Stake escrow, slashing, settlement, network tax, and insurance
///         reserve for the P2P compute network. All amounts are wei.
/// @dev    See Ledger.sol for the canonical implementation. The Orchestrator
///         contract holds ORCHESTRATOR_ROLE and is the sole authority for
///         locking stake + publisher gross; the Audit contract holds
///         AUDIT_ROLE and is the sole authority for releasing or settling
///         a locked job. Governance (Safe) holds GOVERNANCE_ROLE for the
///         network-tax knob and insurance-reserve disbursements.
///
///         DIVERGENCE FROM v1.0 plan: the plan's `lockForJob(node, jobId,
///         weiAmount)` was extended to escrow the publisher's gross payment
///         at lock time, so `settleJob` has a closed, reentrancy-safe
///         math without needing a separate publisher-funded transfer.
///         The new shape is `lockForJob(worker, publisher, jobId,
///         stakeWei, grossWei)` and `settleJob(jobId, poolTaxBps)`. The
///         Go adapter in Part B must match this surface.
interface ILedger {
    // ──────────────────────────────────────────────────────────────────
    // Staker-facing
    // ──────────────────────────────────────────────────────────────────

    function depositStake() external payable;
    function withdrawStake(uint256 weiAmount) external;
    function getStake(address node)
        external
        view
        returns (uint256 available, uint256 lockedTotal);

    // ──────────────────────────────────────────────────────────────────
    // Orchestrator-facing
    // ──────────────────────────────────────────────────────────────────

    function lockForJob(
        address worker,
        address publisher,
        bytes32 jobId,
        uint256 stakeWei,
        uint256 grossWei
    ) external;

    // ──────────────────────────────────────────────────────────────────
    // Audit-facing
    // ──────────────────────────────────────────────────────────────────

    function releaseFromJob(bytes32 jobId, uint16 slashFractionBps)
        external
        returns (uint256 slashedStake, uint256 returnedStake);

    function settleJob(bytes32 jobId, uint16 poolTaxBps)
        external
        returns (uint256 paidWei);

    // ──────────────────────────────────────────────────────────────────
    // Governance-facing
    // ──────────────────────────────────────────────────────────────────

    function payoutFromReserve(address to, uint256 weiAmount, bytes32 reasonHash) external;
    function updateNetworkTaxBps(uint16 newBps) external;
}
