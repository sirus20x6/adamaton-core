// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

/// @title IRegistry
/// @notice Soulbound identity NFT registry for the P2P compute network.
/// @dev See Registry.sol for the canonical implementation. The Federation
///      contract holds FEDERATION_ROLE and is the sole mint/burn authority.
///      Storage slots `commitmentRoot` and `stealthMetaAddress` are reserved
///      for v1.2 (ZK reputation) and v1.1 (EIP-5564 stealth addresses)
///      respectively and remain unused in v1.0.
interface IRegistry {
    function mintIdentity(address node, bytes32 donationProof) external returns (uint256);
    function burnIdentity(uint256 tokenId) external;

    function nodeOf(uint256 tokenId) external view returns (address);
    function tokenOf(address node) external view returns (uint256);
    function isMinted(address node) external view returns (bool);

    function commitmentRootOf(uint256 tokenId) external view returns (bytes32);
    function setCommitmentRoot(uint256 tokenId, bytes32 root) external;

    function stealthMetaAddressOf(uint256 tokenId) external view returns (bytes memory);
    function setStealthMetaAddress(uint256 tokenId, bytes calldata meta) external;

    /// @notice Phase 8.3 (PR 7) — Semaphore identity commitment per
    ///         token. `registerIdComm` is self-service (token owner),
    ///         since only the worker knows the preimage. The audit
    ///         accumulator attributes outcome leaves to `idCommOfNode`.
    function registerIdComm(bytes32 idComm) external;
    function idCommOf(uint256 tokenId) external view returns (bytes32);
    function idCommOfNode(address node) external view returns (bytes32);
}
