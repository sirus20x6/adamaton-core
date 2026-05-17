package eth

import (
	"crypto/ecdsa"
	"errors"

	"github.com/ethereum/go-ethereum/crypto"
)

// NewAuditSigner returns a function suitable for wiring as an
// audit.SignerFunc via audit.WithSigner. It produces a 65-byte
// (r || s || v) secp256k1 signature using go-ethereum's crypto.Sign.
//
// Audit.sol's ECDSA.recover (via OpenZeppelin's ECDSA library) requires
// v ∈ {27, 28} — the EIP-2's legacy non-EIP-155 recovery space.
// go-ethereum's crypto.Sign returns v ∈ {0, 1} (the raw secp256k1
// recovery id), so this wrapper adds 27 to land the byte in the range
// the contract expects.
//
// crypto.Sign also enforces canonical low-s form (the field already
// normalises s = min(s, N - s) before returning), so signatures produced
// here pass the contract's malleability guard automatically.
//
// The returned closure is safe for concurrent use; crypto.Sign is
// pure-function over (hash, key) and does not touch shared state.
//
// Usage in test / production wiring:
//
//	import "github.com/sirus20x6/adamaton-core/p2p/audit"
//	import "github.com/sirus20x6/adamaton-core/p2p/eth"
//
//	engine := audit.NewEngine(
//	    audit.WithVerifierKey(key),                // derives the verifier address
//	    audit.WithSigner(eth.NewAuditSigner(key)), // produces chain-compatible sigs
//	    audit.WithSigningDomain(chainID, auditAddr),
//	)
//	engine.SetOnchainPoster(eth.NewAuditPoster(client, ethSigner))
func NewAuditSigner(key *ecdsa.PrivateKey) func(hash []byte) ([]byte, error) {
	return func(hash []byte) ([]byte, error) {
		if key == nil {
			return nil, errors.New("eth: nil verifier key for audit signer")
		}
		if len(hash) != 32 {
			return nil, errors.New("eth: audit signer requires a 32-byte digest")
		}
		sig, err := crypto.Sign(hash, key)
		if err != nil {
			return nil, err
		}
		// crypto.Sign returns the recovery id as the 65th byte in {0, 1}.
		// Audit.sol's ECDSA.recover expects {27, 28}. Shift into range.
		sig[64] += 27
		return sig, nil
	}
}
