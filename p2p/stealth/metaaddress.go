package stealth

import (
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"
)

// MetaAddress is the publishable identifier for a stealth recipient.
// On the wire it's compressed(S) || compressed(V) — 66 bytes total.
// Stored in Registry._stealthMetaAddress per the v1.1 reserved slot
// (Registry.sol:32). The string form is "st:eth:0x<132-hex>".
type MetaAddress [MetaAddressLen]byte

// Errors returned by parser / encoder.
var (
	ErrMetaAddressLength      = errors.New("stealth: meta-address bytes must be 66 (compressed S || compressed V)")
	ErrMetaAddressEncoding    = errors.New("stealth: meta-address string must be 'st:eth:0x<132-hex>' or 132-hex")
	ErrInvalidSpendingPubKey  = errors.New("stealth: spending pubkey failed to decompress")
	ErrInvalidViewingPubKey   = errors.New("stealth: viewing pubkey failed to decompress")
	ErrInvalidEphemeralPubKey = errors.New("stealth: ephemeral pubkey failed to decompress")
)

// PackMetaAddress concatenates a spending pubkey + viewing pubkey
// into a MetaAddress. Both must be on SECP256k1 (any ecdsa.PublicKey
// that came from go-ethereum's crypto package is fine).
func PackMetaAddress(spending, viewing *ecdsa.PublicKey) (MetaAddress, error) {
	sBytes := crypto.CompressPubkey(spending)
	vBytes := crypto.CompressPubkey(viewing)
	if len(sBytes) != compressedPubKeyLen {
		return MetaAddress{}, fmt.Errorf("%w: spending pubkey compressed to %d bytes", ErrInvalidSpendingPubKey, len(sBytes))
	}
	if len(vBytes) != compressedPubKeyLen {
		return MetaAddress{}, fmt.Errorf("%w: viewing pubkey compressed to %d bytes", ErrInvalidViewingPubKey, len(vBytes))
	}
	var out MetaAddress
	copy(out[:compressedPubKeyLen], sBytes)
	copy(out[compressedPubKeyLen:], vBytes)
	return out, nil
}

// UnpackMetaAddress recovers the (S, V) pubkeys from the raw bytes.
// Returns ErrInvalidSpending/ViewingPubKey if either point is off-curve.
func UnpackMetaAddress(m MetaAddress) (spending, viewing *ecdsa.PublicKey, err error) {
	spending, err = crypto.DecompressPubkey(m[:compressedPubKeyLen])
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrInvalidSpendingPubKey, err)
	}
	viewing, err = crypto.DecompressPubkey(m[compressedPubKeyLen:])
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrInvalidViewingPubKey, err)
	}
	return spending, viewing, nil
}

// String renders the canonical "st:eth:0x<132-hex>" form (ERC-6538).
// Use Bytes for the raw on-chain form.
func (m MetaAddress) String() string {
	return MetaAddressPrefix + "0x" + hex.EncodeToString(m[:])
}

// Bytes returns the raw 66-byte form for contract calls.
func (m MetaAddress) Bytes() []byte {
	out := make([]byte, MetaAddressLen)
	copy(out, m[:])
	return out
}

// ParseMetaAddress accepts the canonical "st:eth:0x<132-hex>" form or
// a bare "0x<132-hex>" or just "<132-hex>". Returns ErrMetaAddressEncoding
// on shape mismatch and ErrMetaAddressLength on byte-length mismatch.
func ParseMetaAddress(s string) (MetaAddress, error) {
	raw := strings.TrimPrefix(s, MetaAddressPrefix)
	raw = strings.TrimPrefix(raw, "0x")
	if len(raw) != MetaAddressLen*2 {
		return MetaAddress{}, fmt.Errorf("%w: got %d hex chars, want %d", ErrMetaAddressEncoding, len(raw), MetaAddressLen*2)
	}
	b, err := hex.DecodeString(raw)
	if err != nil {
		return MetaAddress{}, fmt.Errorf("%w: %v", ErrMetaAddressEncoding, err)
	}
	if len(b) != MetaAddressLen {
		return MetaAddress{}, ErrMetaAddressLength
	}
	var out MetaAddress
	copy(out[:], b)
	return out, nil
}
