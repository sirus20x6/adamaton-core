package stealth

const (
	// SchemeSECP256K1 is the ERC-5564 scheme id 0x01: SECP256k1
	// spending + viewing keys, keccak256 derivation, 1-byte view
	// tag at metadata[0]. Matches contracts/src/StealthAnnouncer.sol's
	// SCHEME_SECP256K1 constant.
	SchemeSECP256K1 uint8 = 0x01

	// compressedPubKeyLen is the on-wire length of a compressed
	// SECP256k1 point: 1-byte parity prefix (0x02 / 0x03) + 32-byte X.
	compressedPubKeyLen = 33

	// metaAddressLen is the on-chain meta-address length:
	// compressed(S) || compressed(V). Matches the bytes blob stored
	// in Registry._stealthMetaAddress (see Registry.sol:32, 143).
	MetaAddressLen = 2 * compressedPubKeyLen // 66
)

// MetaAddressPrefix is the canonical ERC-6538 stringification prefix
// applied when meta-addresses are shown to a human (CLI output, QR
// codes, etc.). On-chain the bytes are stored raw without it.
const MetaAddressPrefix = "st:eth:"
