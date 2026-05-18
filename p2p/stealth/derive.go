package stealth

import (
	"crypto/ecdsa"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Announcement is what a publisher computes per payment and what the
// StealthAnnouncer.Announce event emits. The fields are the inputs
// the Solidity event takes (minus the schemeId which the caller
// supplies separately):
//
//   - StealthAddress: the one-time EOA the payment goes to.
//   - EphemeralPubKey: the publisher's per-payment ephemeral pubkey,
//     compressed (33 bytes). Used by the worker's scan + recovery.
//   - ViewTag: first byte of the shared secret hash. Lets workers
//     short-circuit 255/256 announcements without an ECMul.
//   - SpendingKey: the per-stealth-address spending key (s + s_h
//     mod n). Set ONLY when the caller is the recipient running
//     ScanAnnouncement; the publisher path returns it as nil.
type Announcement struct {
	StealthAddress  common.Address
	EphemeralPubKey []byte // 33 bytes compressed
	ViewTag         byte
	SpendingKey     *ecdsa.PrivateKey // populated by ScanAnnouncement, not by DeriveStealthAddress
}

// DeriveStealthAddress is the publisher's side of the ERC-5564
// SECP256k1 recipe. Given the worker's MetaAddress, it samples a
// fresh ephemeral keypair, computes the one-time stealth address +
// view tag + ephemeral pubkey bytes, and returns them. The publisher
// then calls StealthAnnouncer.announce + transfers funds to
// Announcement.StealthAddress in the same tx.
//
// The recipe (per ERC-5564 scheme 0x01):
//
//  1. e ← random scalar; E = e·G
//  2. shared = ECDH(e, V) = (e·V).X, 32 bytes
//  3. s_h = keccak256(shared)
//  4. P = S + s_h·G
//  5. stealthAddress = keccak256(uncompressed(P))[12:32]
//  6. viewTag = s_h[0]
//
// rng is exposed so tests can pass a deterministic reader. Production
// callers pass nil (defaults to crypto/rand.Reader).
func DeriveStealthAddress(meta MetaAddress) (Announcement, error) {
	return deriveStealthAddressWithRand(meta, nil)
}

// deriveStealthAddressWithRand is the seam tests use to pin
// determinism. Hidden from external callers to keep the public API
// minimal.
func deriveStealthAddressWithRand(meta MetaAddress, deterministicEphemeralKey *ecdsa.PrivateKey) (Announcement, error) {
	S, V, err := UnpackMetaAddress(meta)
	if err != nil {
		return Announcement{}, err
	}

	var ephemeral *ecdsa.PrivateKey
	if deterministicEphemeralKey != nil {
		ephemeral = deterministicEphemeralKey
	} else {
		ephemeral, err = crypto.GenerateKey()
		if err != nil {
			return Announcement{}, fmt.Errorf("stealth: generate ephemeral key: %w", err)
		}
	}

	stealthAddress, viewTag, err := stealthAddressFromShared(S, V, ephemeral.D.Bytes())
	if err != nil {
		return Announcement{}, err
	}
	ephCompressed := crypto.CompressPubkey(&ephemeral.PublicKey)
	if len(ephCompressed) != compressedPubKeyLen {
		return Announcement{}, fmt.Errorf("%w: compressed to %d bytes", ErrInvalidEphemeralPubKey, len(ephCompressed))
	}

	return Announcement{
		StealthAddress:  stealthAddress,
		EphemeralPubKey: ephCompressed,
		ViewTag:         viewTag,
	}, nil
}

// stealthAddressFromShared computes the stealth EOA + view tag given
// the recipient's (S, V), a scalar to multiply against V (either e
// for the publisher path or v for the worker scan path), and returns
// (stealthAddress, viewTag, error). Shared between DeriveStealthAddress
// and ScanAnnouncement so the math is in one place.
func stealthAddressFromShared(S, V *ecdsa.PublicKey, scalar []byte) (common.Address, byte, error) {
	curve := crypto.S256()

	// ECDH: shared point = scalar * V. Use the X coordinate as the
	// shared-secret material per ERC-5564.
	sharedX, _ := curve.ScalarMult(V.X, V.Y, scalar)
	if sharedX == nil {
		return common.Address{}, 0, errors.New("stealth: scalar*V produced nil point")
	}
	sharedBytes := common.LeftPadBytes(sharedX.Bytes(), 32)
	sH := crypto.Keccak256(sharedBytes)
	if len(sH) != 32 {
		return common.Address{}, 0, fmt.Errorf("stealth: unexpected keccak length %d", len(sH))
	}

	// s_h · G
	ghX, ghY := curve.ScalarBaseMult(sH)
	// P = S + s_h·G
	pX, pY := curve.Add(S.X, S.Y, ghX, ghY)
	if pX == nil || pY == nil {
		return common.Address{}, 0, errors.New("stealth: S + s_h·G produced nil point")
	}

	stealthAddress := crypto.PubkeyToAddress(ecdsa.PublicKey{
		Curve: curve,
		X:     new(big.Int).Set(pX),
		Y:     new(big.Int).Set(pY),
	})
	return stealthAddress, sH[0], nil
}

// EnsureSecureRandom is a smoke check exposed for callers that want
// to assert crypto/rand is functional before generating keys in a
// loop. Returns nil on success.
func EnsureSecureRandom() error {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Errorf("stealth: crypto/rand: %w", err)
	}
	return nil
}
