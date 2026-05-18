// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {IStealthAnnouncer} from "./interfaces/IStealthAnnouncer.sol";

/// @title StealthAnnouncer
/// @notice Phase 8.2 — per-payment stealth-address announcer.
/// @dev    Reference implementation of ERC-5564 for the Adamaton P2P
///         network. Workers register a meta-address once in the
///         Registry (`Registry.setStealthMetaAddress`); publishers
///         derive a fresh stealth address per job and emit Announce
///         here. Workers scan the event log with their viewing key
///         and recover the per-job spending key off-chain. See
///         contracts/docs/ADR-002-stealth-addresses.md for the full
///         recipe.
///
///         This contract is intentionally stateless — it is a pure
///         event router. The Ledger contract (Phase 8.2 PR 4) will
///         call `announce()` inside `settleJobToStealth()` so the
///         payment + the announcement land in the same tx. Anyone
///         else may call it too; front-running announcements is
///         harmless because only the holder of the spending secret
///         can claim funds at the announced stealth address.
///
///         There is no UUPS upgrade slot. The announcer's interface
///         is fixed by ERC-5564; if we ever need a different
///         signature we deploy a new announcer at a new address.
///         Existing payments routed through the old one keep working
///         since funds live in the recipient address space, not in
///         this contract.
contract StealthAnnouncer is IStealthAnnouncer {
    /// @notice Currently-recognised scheme identifiers. SCHEME_SECP256K1
    ///         matches ERC-5564's scheme `0x01`: SECP256k1 spending
    ///         + viewing keys, keccak256 derivation, 1-byte view tag.
    uint256 public constant SCHEME_SECP256K1 = 0x01;

    /// @notice Thrown when `ephemeralPubKey.length != 33`. Compressed
    ///         SECP256k1 points are exactly 33 bytes (1-byte prefix
    ///         02/03 + 32-byte X). Reject malformed encodings so a
    ///         buggy publisher can't poison worker scanners with
    ///         junk that fails to decompress.
    error InvalidEphemeralPubKey(uint256 actualLength);

    /// @notice Thrown when `schemeId == 0`. Zero is reserved.
    error UnknownScheme(uint256 schemeId);

    /// @inheritdoc IStealthAnnouncer
    function announce(
        uint256 schemeId,
        address stealthAddress,
        bytes calldata ephemeralPubKey,
        bytes calldata metadata
    ) external {
        if (schemeId == 0) revert UnknownScheme(schemeId);
        // For scheme 0x01 the pubkey is a compressed secp256k1 point;
        // enforce the length here so the event log stays clean for
        // worker scanners. Future schemes may have different sizes;
        // gate per scheme as they're added.
        if (schemeId == SCHEME_SECP256K1 && ephemeralPubKey.length != 33) {
            revert InvalidEphemeralPubKey(ephemeralPubKey.length);
        }
        emit Announce(schemeId, stealthAddress, msg.sender, ephemeralPubKey, metadata);
    }
}
