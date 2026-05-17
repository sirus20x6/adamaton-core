package eth

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// Compile-time assertion mirroring the one in audit_eth.go. If either side
// drifts from iface.OnchainPoster, this file won't build.
var _ iface.OnchainPoster = (*AuditPoster)(nil)

// TestNewAuditPosterNilArgs proves NewAuditPoster tolerates nil client and
// nil signer without panicking. PostOutcome will reject the nil-signer case
// at call time, but construction itself must be cheap and infallible.
func TestNewAuditPosterNilArgs(t *testing.T) {
	p := NewAuditPoster(nil, nil)
	if p == nil {
		t.Fatal("NewAuditPoster(nil, nil) returned nil; expected a non-nil poster")
	}
}

// TestPostOutcomeNoSigner verifies that a poster constructed without a
// signer rejects writes with the sentinel ErrNoSigner. This is the
// read-only-client guard described in errors.go.
func TestPostOutcomeNoSigner(t *testing.T) {
	srv := fakeRPC(t, "0x7a69")
	defer srv.Close()

	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close()

	p := NewAuditPoster(c, nil)
	outcome := types.AuditOutcome{
		JobID:  "job-1",
		Worker: "0x0000000000000000000000000000000000000001",
	}
	_, err = p.PostOutcome(context.Background(), outcome, nil, nil)
	if !errors.Is(err, ErrNoSigner) {
		t.Fatalf("PostOutcome(nil signer): got err=%v; want ErrNoSigner", err)
	}
}

// TestPostOutcomeLengthMismatch verifies the verifier/signature count guard.
// The contract pairs them positionally, so a length mismatch is a caller
// bug we surface before touching the chain.
func TestPostOutcomeLengthMismatch(t *testing.T) {
	srv := fakeRPC(t, "0x7a69")
	defer srv.Close()

	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close()

	// Real signer so we get past the nil-signer guard and exercise the
	// length check. Key is the Anvil account 0 default — never used in
	// production.
	s, err := NewSigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80", big.NewInt(31337))
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}
	p := NewAuditPoster(c, s)

	outcome := types.AuditOutcome{
		JobID:  "job-mismatch",
		Worker: "0x0000000000000000000000000000000000000001",
	}
	verifiers := []types.NodeID{
		"0x0000000000000000000000000000000000000002",
		"0x0000000000000000000000000000000000000003",
	}
	signatures := [][]byte{{0xaa}}

	_, err = p.PostOutcome(context.Background(), outcome, verifiers, signatures)
	if err == nil {
		t.Fatal("PostOutcome(mismatched lengths): got nil err; expected length-mismatch error")
	}
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "length") && !strings.Contains(msg, "mismatch") {
		t.Fatalf("PostOutcome err = %q; want it to mention length or mismatch", err.Error())
	}
}

// TestJobIDToBytes32Deterministic pins the hash strategy down: identical
// inputs must produce identical outputs, and the output must equal a raw
// keccak256 of the JobID's UTF-8 bytes. Ledger's matching helper must agree
// byte-for-byte (the two contracts use the same identifier for the same
// job).
func TestJobIDToBytes32Deterministic(t *testing.T) {
	id := types.JobID("job-deterministic-42")
	a := jobIDToBytes32(id)
	b := jobIDToBytes32(id)
	if a != b {
		t.Fatalf("jobIDToBytes32 not deterministic: %x vs %x", a[:], b[:])
	}

	// Verify the algorithm: plain keccak256 of the raw UTF-8 bytes.
	want := crypto.Keccak256Hash([]byte(string(id)))
	if a != [32]byte(want) {
		t.Fatalf("jobIDToBytes32(%q) = %x; want %x (keccak256 of bytes)", id, a[:], want[:])
	}

	// Different inputs produce different outputs.
	c := jobIDToBytes32("job-different")
	if a == c {
		t.Fatalf("jobIDToBytes32 collided on distinct inputs: %x", a[:])
	}
}

// TestFloatConversionSanity nails down the bps conversions PostOutcome
// applies. The Audit contract expects similarityBps as uint16 in [0,10000]
// and severityBps as int16 in [-10000,10000]; we route through FloatToBps
// and FloatToSignedBps from units.go. If those helpers ever change rounding
// rules, this test catches it before the change hits an audit transaction.
func TestFloatConversionSanity(t *testing.T) {
	if got := FloatToBps(1.0); got != 10_000 {
		t.Errorf("FloatToBps(1.0) = %d; want 10000", got)
	}
	if got := FloatToBps(0.0); got != 0 {
		t.Errorf("FloatToBps(0.0) = %d; want 0", got)
	}
	if got := FloatToBps(0.5); got != 5_000 {
		t.Errorf("FloatToBps(0.5) = %d; want 5000", got)
	}

	if got := FloatToSignedBps(0.5); got != 5_000 {
		t.Errorf("FloatToSignedBps(0.5) = %d; want 5000", got)
	}
	if got := FloatToSignedBps(-0.5); got != -5_000 {
		t.Errorf("FloatToSignedBps(-0.5) = %d; want -5000", got)
	}
	if got := FloatToSignedBps(0.0); got != 0 {
		t.Errorf("FloatToSignedBps(0.0) = %d; want 0", got)
	}
	if got := FloatToSignedBps(1.5); got != 10_000 {
		t.Errorf("FloatToSignedBps(1.5) [clamp] = %d; want 10000", got)
	}
	if got := FloatToSignedBps(-1.5); got != -10_000 {
		t.Errorf("FloatToSignedBps(-1.5) [clamp] = %d; want -10000", got)
	}
}
