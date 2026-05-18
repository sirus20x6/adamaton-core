package stealth

import (
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// AnnouncementEvent is the off-chain shape of a StealthAnnouncer
// .Announce log decoded by an RPC or an event indexer. Field names
// mirror the Solidity event for code-grep friendliness.
type AnnouncementEvent struct {
	SchemeID        uint8
	StealthAddress  common.Address
	Caller          common.Address // msg.sender of the announce() call (the publisher / Ledger)
	EphemeralPubKey []byte         // 33 bytes compressed
	Metadata        []byte         // metadata[0] = view tag for scheme 0x01
}

// MatchResult is what Scan returns for a hit: the stealth address
// the worker can spend from, plus the recovered private key. The
// caller is responsible for moving funds off the stealth address
// (typically via a regular eth_sendTransaction signed with
// SpendingKey).
type MatchResult struct {
	StealthAddress common.Address
	SpendingKey    *ecdsa.PrivateKey
	ViewTag        byte
}

// ErrSchemeNotSupported is returned by Scan when the event uses a
// scheme id the package can't decode. Currently only 0x01 is
// supported; future schemes (BLS, Curve25519) plug in here.
var ErrSchemeNotSupported = errors.New("stealth: scheme not supported by this build")

// Scan filters a list of Announce events against the worker's
// (spending, viewing) keypair and returns the subset whose stealth
// addresses derive to one the worker can spend from. Order is
// preserved.
//
// The expensive operation is ECMul (scalar * E) per event; the
// 1-byte view-tag check filters 255/256 events before that step on
// random traffic. Real-world scan rates: ~10ms / event with the
// tag enabled vs ~80ms without (rough order of magnitude — depends
// on the scalar mult implementation).
func Scan(spendingKey, viewingKey *ecdsa.PrivateKey, events []AnnouncementEvent) ([]MatchResult, error) {
	if spendingKey == nil {
		return nil, errors.New("stealth: spending key is nil")
	}
	if viewingKey == nil {
		return nil, errors.New("stealth: viewing key is nil")
	}
	out := make([]MatchResult, 0, len(events)) // best-case: every event matches
	for i, ev := range events {
		match, err := MatchAnnouncement(spendingKey, viewingKey, ev)
		if err != nil {
			return nil, fmt.Errorf("stealth: event[%d]: %w", i, err)
		}
		if match != nil {
			out = append(out, *match)
		}
	}
	return out, nil
}

// MatchAnnouncement applies the ERC-5564 scan recipe to one event.
// Returns *MatchResult on a match, (nil, nil) on no-match, or
// (nil, err) on unrecoverable shape errors.
//
//  1. View-tag short-circuit: if metadata[0] != s_h[0], skip.
//  2. ECDH: s_h = keccak256((v·E).X)
//  3. Reconstruct candidate stealth address: P = S + s_h·G
//  4. If derivedAddress == ev.StealthAddress: match.
//  5. Recovered spending key = (s + s_h) mod n
func MatchAnnouncement(spendingKey, viewingKey *ecdsa.PrivateKey, ev AnnouncementEvent) (*MatchResult, error) {
	if ev.SchemeID != SchemeSECP256K1 {
		return nil, fmt.Errorf("%w: id %d", ErrSchemeNotSupported, ev.SchemeID)
	}
	if len(ev.EphemeralPubKey) != compressedPubKeyLen {
		return nil, fmt.Errorf("%w: got %d bytes", ErrInvalidEphemeralPubKey, len(ev.EphemeralPubKey))
	}
	if len(ev.Metadata) < 1 {
		// No view tag — can't short-circuit, but spec requires
		// metadata[0] for scheme 0x01. Treat as malformed.
		return nil, errors.New("stealth: scheme 0x01 event missing 1-byte view tag in metadata[0]")
	}
	E, err := crypto.DecompressPubkey(ev.EphemeralPubKey)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidEphemeralPubKey, err)
	}

	// Step 1: ECDH against viewing key. We use the same shared
	// math as the publisher (stealthAddressFromShared) but with
	// (S=spendingKey.PublicKey, V=E) so scalar = v · E gives the
	// same s_h the publisher computed via e · V.
	stealthAddress, viewTag, err := stealthAddressFromShared(&spendingKey.PublicKey, E, viewingKey.D.Bytes())
	if err != nil {
		return nil, err
	}

	// Step 2: view tag short-circuit.
	if viewTag != ev.Metadata[0] {
		return nil, nil
	}

	// Step 3: full address match. We've already computed the
	// candidate stealthAddress above; compare it to the event.
	if stealthAddress != ev.StealthAddress {
		return nil, nil
	}

	// Step 4: derive the spending key for this stealth address:
	// k = (s + s_h) mod n. The recipe lets the spending pubkey be
	// recomputed by anyone with the meta-address; only the holder
	// of s can compute the private key.
	sH, err := sharedSecretHash(viewingKey.D.Bytes(), E)
	if err != nil {
		return nil, err
	}
	curve := crypto.S256()
	n := curve.Params().N
	k := new(big.Int).Add(spendingKey.D, new(big.Int).SetBytes(sH))
	k.Mod(k, n)
	if k.Sign() == 0 {
		// In the absurdly unlikely event s + s_h ≡ 0 (mod n) we
		// can't construct a usable key. Treat as no-match — the
		// publisher would have to re-derive with a different e.
		return nil, nil
	}
	priv := new(ecdsa.PrivateKey)
	priv.PublicKey.Curve = curve
	priv.D = k
	priv.PublicKey.X, priv.PublicKey.Y = curve.ScalarBaseMult(k.Bytes())

	return &MatchResult{
		StealthAddress: stealthAddress,
		SpendingKey:    priv,
		ViewTag:        viewTag,
	}, nil
}

// sharedSecretHash recomputes s_h = keccak256((scalar·E).X) so we
// can derive the spending key after a successful match without
// keeping intermediate state across stealthAddressFromShared.
func sharedSecretHash(scalar []byte, E *ecdsa.PublicKey) ([]byte, error) {
	curve := crypto.S256()
	sharedX, _ := curve.ScalarMult(E.X, E.Y, scalar)
	if sharedX == nil {
		return nil, errors.New("stealth: scalar*E produced nil point")
	}
	return crypto.Keccak256(common.LeftPadBytes(sharedX.Bytes(), 32)), nil
}
