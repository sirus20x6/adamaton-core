// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {ERC721Upgradeable} from "@openzeppelin/contracts-upgradeable/token/ERC721/ERC721Upgradeable.sol";
import {UUPSUpgradeable} from "@openzeppelin/contracts-upgradeable/proxy/utils/UUPSUpgradeable.sol";
import {AccessControlUpgradeable} from "@openzeppelin/contracts-upgradeable/access/AccessControlUpgradeable.sol";
import {Initializable} from "@openzeppelin/contracts-upgradeable/proxy/utils/Initializable.sol";
import {IRegistry} from "./interfaces/IRegistry.sol";

/// @title Registry — soulbound identity NFTs for the P2P compute network.
/// @notice One token per node. Tokens are non-transferable. Mint/burn is
///         gated to the Federation contract via FEDERATION_ROLE; upgrade
///         authority is held by the network-leader Gnosis Safe via
///         UPGRADER_ROLE.
/// @dev    Storage slots for v1.1 (stealth meta-address) and v1.2 (ZK
///         commitment root) are reserved here so those phases can fill
///         them in without re-minting.
contract Registry is
    Initializable,
    ERC721Upgradeable,
    AccessControlUpgradeable,
    UUPSUpgradeable,
    IRegistry
{
    bytes32 public constant FEDERATION_ROLE = keccak256("FEDERATION");
    bytes32 public constant UPGRADER_ROLE = keccak256("UPGRADER");
    bytes32 public constant METADATA_ROLE = keccak256("METADATA");

    uint256 private _nextTokenId;
    mapping(address node => uint256 tokenId) private _tokenOf;
    mapping(uint256 tokenId => bytes32) private _commitmentRoot;
    mapping(uint256 tokenId => bytes) private _stealthMetaAddress;

    uint256[44] private _gap;

    event IdentityMinted(address indexed node, uint256 indexed tokenId, bytes32 donationProof);
    event IdentityBurned(address indexed node, uint256 indexed tokenId);
    event CommitmentRootUpdated(uint256 indexed tokenId, bytes32 oldRoot, bytes32 newRoot);
    event StealthMetaAddressUpdated(uint256 indexed tokenId);

    error Soulbound();
    error AlreadyMinted(address node);
    error NotMinted(address node);
    error TokenDoesNotExist(uint256 tokenId);

    /// @custom:oz-upgrades-unsafe-allow constructor
    constructor() {
        _disableInitializers();
    }

    /// @param safe      Gnosis Safe address that holds DEFAULT_ADMIN_ROLE,
    ///                  UPGRADER_ROLE, and METADATA_ROLE.
    /// @param federation The Federation contract address (granted
    ///                  FEDERATION_ROLE). Pass address(0) and grant later
    ///                  if Federation isn't deployed yet.
    function initialize(address safe, address federation) public initializer {
        require(safe != address(0), "safe=0");

        __ERC721_init("Adamaton P2P Identity", "ADAM-ID");
        __AccessControl_init();

        _grantRole(DEFAULT_ADMIN_ROLE, safe);
        _grantRole(UPGRADER_ROLE, safe);
        _grantRole(METADATA_ROLE, safe);
        if (federation != address(0)) {
            _grantRole(FEDERATION_ROLE, federation);
        }

        _nextTokenId = 1;
    }

    // ──────────────────────────────────────────────────────────────────
    // Mint / burn (Federation-gated)
    // ──────────────────────────────────────────────────────────────────

    function mintIdentity(address node, bytes32 donationProof)
        external
        onlyRole(FEDERATION_ROLE)
        returns (uint256 tokenId)
    {
        require(node != address(0), "node=0");
        if (_tokenOf[node] != 0) revert AlreadyMinted(node);

        tokenId = _nextTokenId++;
        _tokenOf[node] = tokenId;
        _safeMint(node, tokenId);
        emit IdentityMinted(node, tokenId, donationProof);
    }

    function burnIdentity(uint256 tokenId) external onlyRole(FEDERATION_ROLE) {
        address owner = _ownerOf(tokenId);
        if (owner == address(0)) revert TokenDoesNotExist(tokenId);

        delete _tokenOf[owner];
        delete _commitmentRoot[tokenId];
        delete _stealthMetaAddress[tokenId];
        _burn(tokenId);
        emit IdentityBurned(owner, tokenId);
    }

    // ──────────────────────────────────────────────────────────────────
    // Views
    // ──────────────────────────────────────────────────────────────────

    function nodeOf(uint256 tokenId) external view returns (address) {
        address owner = _ownerOf(tokenId);
        if (owner == address(0)) revert TokenDoesNotExist(tokenId);
        return owner;
    }

    function tokenOf(address node) external view returns (uint256) {
        uint256 tokenId = _tokenOf[node];
        if (tokenId == 0) revert NotMinted(node);
        return tokenId;
    }

    function isMinted(address node) external view returns (bool) {
        return _tokenOf[node] != 0;
    }

    function commitmentRootOf(uint256 tokenId) external view returns (bytes32) {
        if (_ownerOf(tokenId) == address(0)) revert TokenDoesNotExist(tokenId);
        return _commitmentRoot[tokenId];
    }

    function stealthMetaAddressOf(uint256 tokenId) external view returns (bytes memory) {
        if (_ownerOf(tokenId) == address(0)) revert TokenDoesNotExist(tokenId);
        return _stealthMetaAddress[tokenId];
    }

    // ──────────────────────────────────────────────────────────────────
    // Reserved metadata setters (no-op semantics in v1.0; storage layout
    // is fixed so v1.1/v1.2 can fill these without an upgrade-unsafe rewrite)
    // ──────────────────────────────────────────────────────────────────

    function setCommitmentRoot(uint256 tokenId, bytes32 root) external onlyRole(METADATA_ROLE) {
        if (_ownerOf(tokenId) == address(0)) revert TokenDoesNotExist(tokenId);
        bytes32 old = _commitmentRoot[tokenId];
        _commitmentRoot[tokenId] = root;
        emit CommitmentRootUpdated(tokenId, old, root);
    }

    function setStealthMetaAddress(uint256 tokenId, bytes calldata meta)
        external
        onlyRole(METADATA_ROLE)
    {
        if (_ownerOf(tokenId) == address(0)) revert TokenDoesNotExist(tokenId);
        _stealthMetaAddress[tokenId] = meta;
        emit StealthMetaAddressUpdated(tokenId);
    }

    // ──────────────────────────────────────────────────────────────────
    // Soulbound enforcement
    // ──────────────────────────────────────────────────────────────────
    //
    // OZ v5 routes every balance change through _update. Allow only the
    // mint (from == 0) and burn (to == 0) cases; reject everything else.

    function _update(address to, uint256 tokenId, address auth)
        internal
        override
        returns (address)
    {
        address from = _ownerOf(tokenId);
        if (from != address(0) && to != address(0)) revert Soulbound();
        return super._update(to, tokenId, auth);
    }

    function approve(address, uint256) public pure override {
        revert Soulbound();
    }

    function setApprovalForAll(address, bool) public pure override {
        revert Soulbound();
    }

    // ──────────────────────────────────────────────────────────────────
    // ERC165
    // ──────────────────────────────────────────────────────────────────

    function supportsInterface(bytes4 interfaceId)
        public
        view
        override(ERC721Upgradeable, AccessControlUpgradeable)
        returns (bool)
    {
        return super.supportsInterface(interfaceId);
    }

    // ──────────────────────────────────────────────────────────────────
    // UUPS authorization
    // ──────────────────────────────────────────────────────────────────

    function _authorizeUpgrade(address) internal override onlyRole(UPGRADER_ROLE) {}
}
