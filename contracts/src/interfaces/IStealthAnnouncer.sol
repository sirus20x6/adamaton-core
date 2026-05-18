// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

/// @title IStealthAnnouncer
/// @notice Per-payment stealth-address announcement primitive.
/// @dev    Implements ERC-5564 with one deviation: `caller` is indexed
///         (in addition to `schemeId` and `stealthAddress`) so worker
///         indexers can pre-filter by trusted publisher before running
///         the view-tag short-circuit. See contracts/docs/ADR-002 for
///         the full crypto recipe + rollout plan.
interface IStealthAnnouncer {
    /// @notice Fired by `announce()`. Workers' scanners subscribe to
    ///         this event, run the ERC-5564 view-tag short-circuit
    ///         against `metadata[0]`, and on match derive the
    ///         spending key for `stealthAddress`.
    /// @param schemeId        Cryptographic suite identifier. Only
    ///                        `0x01` (SECP256k1 / keccak) is currently
    ///                        recognised; future suites slot in
    ///                        without redeploy.
    /// @param stealthAddress  The one-time recipient address. Funds
    ///                        sent to this address are spendable only
    ///                        by the holder of the matching spending
    ///                        key (off-chain ECMul).
    /// @param caller          Original `msg.sender` to `announce()`,
    ///                        forwarded explicitly so off-chain
    ///                        consumers do not need to track tx
    ///                        origin via the Raw event log.
    /// @param ephemeralPubKey 33-byte compressed `secp256k1` point —
    ///                        the publisher's per-payment ephemeral
    ///                        public key. Combined with the worker's
    ///                        viewing secret to compute `s_h`.
    /// @param metadata        Free-form bytes whose semantics are
    ///                        defined per-schemeId. For scheme `0x01`
    ///                        the first byte is the 1-byte view tag
    ///                        (`s_h[0]`); remaining bytes are
    ///                        application-specific (e.g. jobId, value
    ///                        hint for non-transfer announcements).
    event Announce(
        uint256 indexed schemeId,
        address indexed stealthAddress,
        address indexed caller,
        bytes ephemeralPubKey,
        bytes metadata
    );

    /// @notice Emit an Announce event. No funds move; the caller is
    ///         responsible for any payment / transfer in the same tx
    ///         (Ledger.settleJobToStealth bundles both).
    /// @dev    Anyone may call. The contract holds no state — it is
    ///         a pure event router. Front-running announcements is
    ///         harmless: only the holder of the spending secret can
    ///         claim funds at the stealth address.
    function announce(
        uint256 schemeId,
        address stealthAddress,
        bytes calldata ephemeralPubKey,
        bytes calldata metadata
    ) external;
}
