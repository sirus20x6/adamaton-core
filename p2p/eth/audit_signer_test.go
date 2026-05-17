package eth

import (
	"bytes"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

func TestNewAuditSigner_NilKey(t *testing.T) {
	sign := NewAuditSigner(nil)
	if _, err := sign(make([]byte, 32)); err == nil {
		t.Fatal("expected error for nil key, got nil")
	}
}

func TestNewAuditSigner_BadHashLength(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sign := NewAuditSigner(key)
	if _, err := sign([]byte{0x01}); err == nil {
		t.Fatal("expected error for short digest, got nil")
	}
	if _, err := sign(make([]byte, 33)); err == nil {
		t.Fatal("expected error for long digest, got nil")
	}
}

func TestNewAuditSigner_ProducesRecoverableSig(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	wantAddr := crypto.PubkeyToAddress(key.PublicKey)

	sign := NewAuditSigner(key)
	hash := crypto.Keccak256([]byte("test outcome digest"))
	sig, err := sign(hash)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	if len(sig) != 65 {
		t.Fatalf("sig length: got %d, want 65", len(sig))
	}

	// v should land in {27, 28} — what Audit.sol's ECDSA.recover expects.
	v := sig[64]
	if v != 27 && v != 28 {
		t.Fatalf("v byte: got %d, want 27 or 28", v)
	}

	// To recover via go-ethereum, undo the +27 shift back to {0, 1}.
	recoverable := make([]byte, 65)
	copy(recoverable, sig)
	recoverable[64] -= 27

	recoveredPub, err := crypto.SigToPub(hash, recoverable)
	if err != nil {
		t.Fatalf("SigToPub: %v", err)
	}
	gotAddr := crypto.PubkeyToAddress(*recoveredPub)
	if !bytes.Equal(gotAddr.Bytes(), wantAddr.Bytes()) {
		t.Fatalf("recovered address: got %s, want %s", gotAddr.Hex(), wantAddr.Hex())
	}
}

// TestNewAuditSigner_DeterministicForSameInput verifies that signing the
// same hash twice produces the same signature. crypto.Sign with the same
// key+hash is deterministic (uses RFC 6979 nonces) — this protects
// against accidental randomisation in the wrapper.
func TestNewAuditSigner_DeterministicForSameInput(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sign := NewAuditSigner(key)
	hash := crypto.Keccak256([]byte("deterministic test"))

	sig1, err := sign(hash)
	if err != nil {
		t.Fatal(err)
	}
	sig2, err := sign(hash)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(sig1, sig2) {
		t.Fatal("two signatures of the same hash differ; signer is non-deterministic")
	}
}
