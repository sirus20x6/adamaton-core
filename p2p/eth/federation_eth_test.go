package eth

import (
	"context"
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// Verify the static assertion compiles (the assertion at the bottom of
// federation_eth.go already ensures this, but a test pin makes the intent
// loud).
func TestFederationEngineImplementsIface(t *testing.T) {
	var _ iface.FederationEngine = (*FederationEngine)(nil)
}

// NewFederation(nil, nil) must not panic. The local-only methods should also
// be callable on the zero-client engine — only the on-chain methods need a
// real client.
func TestNewFederationNilClientAndSigner(t *testing.T) {
	f := NewFederation(nil, nil)
	if f == nil {
		t.Fatal("NewFederation returned nil")
	}
	if f.ctx == nil {
		t.Fatal("expected default ctx to be context.Background()")
	}
}

func TestFederationWithContextReturnsFreshStruct(t *testing.T) {
	f := NewFederation(nil, nil)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	g := f.WithContext(ctx)
	if g == f {
		t.Fatal("WithContext returned the same pointer")
	}
	if g.ctx != ctx {
		t.Fatal("WithContext did not store the new ctx")
	}
	if f.ctx == ctx {
		t.Fatal("WithContext mutated the original")
	}

	// nil ctx falls back to background.
	h := f.WithContext(nil)
	if h.ctx == nil {
		t.Fatal("WithContext(nil) should fall back to a non-nil context")
	}
}

func TestNodeIDToAddrRoundTrip(t *testing.T) {
	// Anvil's first canonical account.
	hexAddr := "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"
	got := nodeIDToAddr(types.NodeID(hexAddr))
	want := common.HexToAddress(hexAddr)
	if got != want {
		t.Fatalf("nodeIDToAddr(%s) = %s; want %s", hexAddr, got.Hex(), want.Hex())
	}

	// Round-trip back to NodeID (case-normalized via Hex()).
	back := addrToNodeID(got)
	if !strings.EqualFold(string(back), hexAddr) {
		t.Fatalf("round-trip: %s != %s", back, hexAddr)
	}

	// Bare-hex tolerance.
	gotBare := nodeIDToAddr(types.NodeID(strings.TrimPrefix(hexAddr, "0x")))
	if gotBare != want {
		t.Fatalf("nodeIDToAddr(bare hex) = %s; want %s", gotBare.Hex(), want.Hex())
	}
}

func TestPoolIDToBytes32HexAndKeccakBranches(t *testing.T) {
	// 1) "0x"-prefixed 32-byte hex literal: decoded verbatim.
	var canonical [32]byte
	for i := range canonical {
		canonical[i] = byte(i + 1)
	}
	hexLit := "0x" + hex.EncodeToString(canonical[:])
	gotHex := poolIDToBytes32(types.PoolID(hexLit))
	if gotHex != canonical {
		t.Fatalf("hex-branch round-trip mismatch: got %x want %x", gotHex, canonical)
	}

	// 2) human-readable name: keccak.
	got := poolIDToBytes32(types.PoolID("east-coast-pool"))
	want := crypto.Keccak256Hash([]byte("east-coast-pool"))
	if got != want {
		t.Fatalf("keccak-branch mismatch: got %x want %x", got, want)
	}

	// 3) "0x..." but wrong length: should fall back to keccak (not decode).
	short := "0xdeadbeef"
	gotShort := poolIDToBytes32(types.PoolID(short))
	wantShort := crypto.Keccak256Hash([]byte(short))
	if gotShort != wantShort {
		t.Fatalf("short-0x fallback mismatch: got %x want %x", gotShort, wantShort)
	}

	// 4) reverse helper renders canonical bytes32 as 0x + 64 hex chars.
	pid := bytes32ToPoolID(canonical)
	if !strings.HasPrefix(string(pid), "0x") {
		t.Fatalf("bytes32ToPoolID missing 0x prefix: %s", pid)
	}
	if len(string(pid)) != 66 {
		t.Fatalf("bytes32ToPoolID wrong length %d: %s", len(string(pid)), pid)
	}
	// Round-trip via the hex branch.
	if poolIDToBytes32(pid) != canonical {
		t.Fatalf("bytes32 -> PoolID -> bytes32 mismatch")
	}
}

func TestEmitAndDrainEventsCycle(t *testing.T) {
	f := NewFederation(nil, nil)

	events := []types.TelemetryEvent{
		{Kind: "pool_join", At: time.Unix(1, 0), Payload: map[string]any{"i": 0}},
		{Kind: "audit_fail", At: time.Unix(2, 0), Payload: map[string]any{"i": 1}},
		{Kind: "slash", At: time.Unix(3, 0), Payload: map[string]any{"i": 2}},
	}
	for _, e := range events {
		if err := f.EmitEvent(e); err != nil {
			t.Fatalf("EmitEvent: %v", err)
		}
	}

	drained := f.DrainEvents()
	if len(drained) != len(events) {
		t.Fatalf("drained %d events; want %d", len(drained), len(events))
	}
	for i := range events {
		if drained[i].Kind != events[i].Kind {
			t.Fatalf("drained[%d].Kind = %s; want %s", i, drained[i].Kind, events[i].Kind)
		}
	}

	// Second drain must come back empty (and nil, not a stale slice).
	again := f.DrainEvents()
	if len(again) != 0 {
		t.Fatalf("second drain returned %d events; want 0", len(again))
	}
}

// Without a signer, every write method must return ErrNoSigner. We test
// JoinPool as the canonical case plus a representative selection of the
// other write methods.
func TestWriteMethodsWithoutSignerReturnErrNoSigner(t *testing.T) {
	srv := fakeRPC(t, "0x7a69")
	defer srv.Close()
	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close()

	f := NewFederation(c, nil)

	if err := f.JoinPool("node", "pool", nil); !errors.Is(err, ErrNoSigner) {
		t.Fatalf("JoinPool: got %v; want ErrNoSigner", err)
	}
	if err := f.LeavePool("node"); !errors.Is(err, ErrNoSigner) {
		t.Fatalf("LeavePool: got %v; want ErrNoSigner", err)
	}
	if _, err := f.RegisterPool("op", iface.PoolParams{}); !errors.Is(err, ErrNoSigner) {
		t.Fatalf("RegisterPool: got %v; want ErrNoSigner", err)
	}
	if err := f.AddDonationCredit("node", 1); !errors.Is(err, ErrNoSigner) {
		t.Fatalf("AddDonationCredit: got %v; want ErrNoSigner", err)
	}
	if err := f.OnAuditOutcome(types.AuditOutcome{}); !errors.Is(err, ErrNoSigner) {
		t.Fatalf("OnAuditOutcome: got %v; want ErrNoSigner", err)
	}
	if err := f.SetPerClientCredit("client", 1, 1); !errors.Is(err, ErrNoSigner) {
		t.Fatalf("SetPerClientCredit: got %v; want ErrNoSigner", err)
	}
	if _, err := f.ConsumeCredit("c", "d", 1); !errors.Is(err, ErrNoSigner) {
		t.Fatalf("ConsumeCredit: got %v; want ErrNoSigner", err)
	}
	if err := f.RepayCredit("c", "d", 1); !errors.Is(err, ErrNoSigner) {
		t.Fatalf("RepayCredit: got %v; want ErrNoSigner", err)
	}
}

// SetPerClientCredit must reject a `client` arg that doesn't match the
// signer's address with ErrClientMismatch (not ErrNoSigner — the signer is
// present, just disagrees).
func TestSetPerClientCreditRejectsMismatchedClient(t *testing.T) {
	srv := fakeRPC(t, "0x7a69")
	defer srv.Close()
	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close()

	// Use a known Anvil dev key (account #0). Public; never used in prod.
	key := "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
	s, err := NewSigner(key, big.NewInt(31337))
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}
	f := NewFederation(c, s)

	// Use a different address as the iface `client`.
	other := "0x000000000000000000000000000000000000dEaD"
	err = f.SetPerClientCredit(types.NodeID(other), 1, 1)
	if !errors.Is(err, ErrClientMismatch) {
		t.Fatalf("got %v; want ErrClientMismatch", err)
	}
	if errors.Is(err, ErrNoSigner) {
		t.Fatal("should not wrap ErrNoSigner when a signer is configured")
	}
}

// The v1.0 stub methods (SetPoolEndorsement, RevokePoolEndorsement,
// RecordSettlement) must not require a client. They emit a telemetry event
// and return nil. Verified on an engine with no client and no signer.
func TestLocalOnlyStubsDoNotTouchChain(t *testing.T) {
	f := NewFederation(nil, nil)

	if err := f.SetPoolEndorsement("pool", "node", 42); err != nil {
		t.Fatalf("SetPoolEndorsement: %v", err)
	}
	if err := f.RevokePoolEndorsement("node"); err != nil {
		t.Fatalf("RevokePoolEndorsement: %v", err)
	}
	if err := f.RecordSettlement("pool", types.ETH); err != nil {
		t.Fatalf("RecordSettlement: %v", err)
	}

	events := f.DrainEvents()
	if len(events) != 3 {
		t.Fatalf("expected 3 events from stub calls; got %d", len(events))
	}
	wantKinds := []string{
		"pool_endorsement_set_pending",
		"pool_endorsement_revoke_pending",
		"settlement_recorded",
	}
	for i, k := range wantKinds {
		if events[i].Kind != k {
			t.Fatalf("events[%d].Kind = %s; want %s", i, events[i].Kind, k)
		}
	}
}

// truncateToInt64 must saturate cleanly for out-of-range big.Ints.
func TestTruncateToInt64(t *testing.T) {
	if got := truncateToInt64(nil); got != 0 {
		t.Fatalf("nil: got %d; want 0", got)
	}
	if got := truncateToInt64(big.NewInt(42)); got != 42 {
		t.Fatalf("42: got %d; want 42", got)
	}
	// Far above int64 max: saturate up.
	huge := new(big.Int).Lsh(big.NewInt(1), 200)
	if got := truncateToInt64(huge); got != int64(^uint64(0)>>1) {
		t.Fatalf("huge: got %d; want max int64", got)
	}
	// Far below int64 min: saturate down.
	negHuge := new(big.Int).Neg(huge)
	if got := truncateToInt64(negHuge); got != -int64(^uint64(0)>>1)-1 {
		t.Fatalf("-huge: got %d; want min int64", got)
	}
}

func TestIsZeroBytes32(t *testing.T) {
	var z [32]byte
	if !isZeroBytes32(z) {
		t.Fatal("zero array should report zero")
	}
	z[31] = 1
	if isZeroBytes32(z) {
		t.Fatal("non-zero array reported zero")
	}
}
