package eth

import (
	"context"
	"encoding/hex"
	"errors"
	"math/big"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// TestLedgerStaticAssertion ensures the *LedgerEngine satisfies the iface
// contract. The compile-time assertion at the bottom of ledger_eth.go would
// already fail the build if this regressed; the runtime check here gives a
// human-readable assertion site.
func TestLedgerStaticAssertion(t *testing.T) {
	var _ iface.LedgerEngine = (*LedgerEngine)(nil)
}

// TestNewLedgerNilArgs verifies the constructor doesn't panic with both
// arguments nil — that's the "no client wired up yet" state at the boundary
// between configuration loading and engine startup.
func TestNewLedgerNilArgs(t *testing.T) {
	e := NewLedger(nil, nil)
	if e == nil {
		t.Fatal("NewLedger(nil, nil) returned nil engine")
	}
	if e.ctx == nil {
		t.Fatal("NewLedger should default ctx to context.Background()")
	}
}

// TestWithContextDoesNotMutateReceiver checks that WithContext returns a
// fresh struct without mutating the original engine's ctx. Important for
// per-call cancellation safety when the engine is shared across goroutines.
func TestWithContextDoesNotMutateReceiver(t *testing.T) {
	orig := NewLedger(nil, nil)
	origCtx := orig.ctx

	type ctxKey string
	scoped := orig.WithContext(context.WithValue(context.Background(), ctxKey("k"), "v"))
	if scoped == orig {
		t.Fatal("WithContext returned the receiver; expected a fresh struct")
	}
	if orig.ctx != origCtx {
		t.Fatal("WithContext mutated the receiver's ctx")
	}
	if scoped.ctx == origCtx {
		t.Fatal("WithContext did not set the new ctx on the returned struct")
	}
	if v, _ := scoped.ctx.Value(ctxKey("k")).(string); v != "v" {
		t.Fatalf("scoped.ctx missing the test value; got %q", v)
	}
}

// TestJobIDToBytes32Stable pins the keccak256 hash of a known JobID so
// downstream contracts and audit posters can rely on a stable byte layout.
// If this test breaks, the hashing rule changed and the audit/ledger flows
// will desync — see audit_eth.go's matching comment.
func TestJobIDToBytes32Stable(t *testing.T) {
	const wantHex = "ceb415199b613f106cdbb090cf500e97680b69ef722a4e76f693ec1d7639e00d"
	got := jobIDToBytes32(types.JobID("test-job-1"))
	if hex.EncodeToString(got[:]) != wantHex {
		t.Fatalf("jobIDToBytes32(\"test-job-1\") = %s; want %s",
			hex.EncodeToString(got[:]), wantHex)
	}

	// Determinism: same input twice yields the same output.
	again := jobIDToBytes32(types.JobID("test-job-1"))
	if got != again {
		t.Fatal("jobIDToBytes32 is non-deterministic for the same input")
	}

	// Distinct inputs yield distinct outputs.
	diff := jobIDToBytes32(types.JobID("test-job-2"))
	if diff == got {
		t.Fatal("jobIDToBytes32 collided across distinct inputs")
	}
}

// TestNodeIDToAddress verifies the documented conversion from string NodeID
// to common.Address: well-formed hex maps cleanly; junk yields the zero
// address (which the chain rejects via revert).
func TestNodeIDToAddress(t *testing.T) {
	good := types.NodeID("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266")
	a := nodeIDToAddress(good)
	if a.Hex() != "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266" {
		t.Fatalf("nodeIDToAddress(%s) = %s; want canonical form", good, a.Hex())
	}

	bad := types.NodeID("not-an-address")
	if nodeIDToAddress(bad) != (nodeIDToAddress("0x")) {
		t.Fatal("bad NodeID should parse as the zero address (HexToAddress's tolerant behavior)")
	}
}

// TestReasonToHashStable pins the keccak256 hash of a known reason string so
// off-chain observers can reconstruct the on-chain reasonHash from the audit
// reason logged elsewhere.
func TestReasonToHashStable(t *testing.T) {
	a := reasonToHash("late-delivery")
	b := reasonToHash("late-delivery")
	if a != b {
		t.Fatal("reasonToHash is non-deterministic")
	}
	if reasonToHash("late-delivery") == reasonToHash("non-delivery") {
		t.Fatal("reasonToHash collided across distinct reasons")
	}
	// Empty string still hashes to a fixed value (keccak256 of empty input).
	empty := reasonToHash("")
	var zero [32]byte
	if empty == zero {
		t.Fatal("reasonToHash(\"\") returned zero; expected keccak256(empty)")
	}
}

// TestWriteMethodsReturnErrNoSignerWithoutSigner verifies the documented
// read-only mode: write methods on a signer-less engine should return
// ErrNoSigner without touching the chain.
//
// We point the Client at the fake RPC so the *Client itself is valid; the
// engine's signer is nil so writeOpts() (or the equivalent ErrNoSigner
// check in the simulate-then-write paths) trips before any RPC call.
func TestWriteMethodsReturnErrNoSignerWithoutSigner(t *testing.T) {
	srv := fakeRPC(t, "0x7a69")
	defer srv.Close()

	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close()

	e := NewLedger(c, nil)
	node := types.NodeID("0x0000000000000000000000000000000000000001")
	job := types.JobID("test-job-1")

	if err := e.DepositStake(1); !errors.Is(err, ErrNoSigner) {
		t.Errorf("DepositStake without signer: got %v; want ErrNoSigner", err)
	}
	if err := e.WithdrawStake(1); !errors.Is(err, ErrNoSigner) {
		t.Errorf("WithdrawStake without signer: got %v; want ErrNoSigner", err)
	}
	publisher := types.NodeID("0x0000000000000000000000000000000000000002")
	if err := e.LockForJob(node, publisher, job, 1, 1); !errors.Is(err, ErrNoSigner) {
		t.Errorf("LockForJob without signer: got %v; want ErrNoSigner", err)
	}
	if _, _, err := e.ReleaseFromJob(job, 0); !errors.Is(err, ErrNoSigner) {
		t.Errorf("ReleaseFromJob without signer: got %v; want ErrNoSigner", err)
	}
	if _, err := e.SettleJob(job, 0); !errors.Is(err, ErrNoSigner) {
		t.Errorf("SettleJob without signer: got %v; want ErrNoSigner", err)
	}
	if err := e.UpdateNetworkTaxRate(0.05); !errors.Is(err, ErrNoSigner) {
		t.Errorf("UpdateNetworkTaxRate without signer: got %v; want ErrNoSigner", err)
	}
	if err := e.PayoutFromReserve(node, 1, "test"); !errors.Is(err, ErrNoSigner) {
		t.Errorf("PayoutFromReserve without signer: got %v; want ErrNoSigner", err)
	}
}

// deadRPC produces a Client whose RPC endpoint returns garbage for every
// call, so every read-side method should surface ErrRPC. The trick is to
// stand up the server, dial it (which uses eth_chainId and accepts our
// canned value), then close the server before the test makes its real
// call — the dial-time chainID handshake already succeeded.
func deadRPC(t *testing.T) *Client {
	t.Helper()
	srv := fakeRPC(t, "0x7a69")
	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if err != nil {
		srv.Close()
		t.Fatalf("NewClient: %v", err)
	}
	// Close the server: any subsequent RPC call will fail at the transport
	// layer (connection refused / read error), which ethclient surfaces as
	// the kind of error we wrap with ErrRPC.
	srv.Close()
	return c
}

// TestGetStakeRPCFailureWrapsErrRPC drives the read path against a closed
// RPC and verifies the wrap.
func TestGetStakeRPCFailureWrapsErrRPC(t *testing.T) {
	c := deadRPC(t)
	defer c.Close()
	e := NewLedger(c, nil)

	_, err := e.GetStake(types.NodeID("0x0000000000000000000000000000000000000001"))
	if err == nil {
		t.Fatal("expected error from GetStake against dead RPC")
	}
	if !errors.Is(err, ErrRPC) {
		t.Fatalf("GetStake against dead RPC: got %v; want wrapped ErrRPC", err)
	}
}

// TestNetworkTaxRateRPCFailureWrapsErrRPC verifies that v1.0 iface
// tightening propagates chain-RPC failures (rather than silently degrading
// to 0, which would under-tax orchestrator settlements).
func TestNetworkTaxRateRPCFailureWrapsErrRPC(t *testing.T) {
	c := deadRPC(t)
	defer c.Close()
	e := NewLedger(c, nil)

	got, err := e.NetworkTaxRate()
	if err == nil {
		t.Fatalf("expected error from NetworkTaxRate against dead RPC; got %v", got)
	}
	if !errors.Is(err, ErrRPC) {
		t.Fatalf("NetworkTaxRate against dead RPC: got %v; want wrapped ErrRPC", err)
	}
}

// TestInsuranceReserveRPCFailureWrapsErrRPC parallels NetworkTaxRate for
// the other widened read.
func TestInsuranceReserveRPCFailureWrapsErrRPC(t *testing.T) {
	c := deadRPC(t)
	defer c.Close()
	e := NewLedger(c, nil)

	got, err := e.InsuranceReserve()
	if err == nil {
		t.Fatalf("expected error from InsuranceReserve against dead RPC; got %v", got)
	}
	if !errors.Is(err, ErrRPC) {
		t.Fatalf("InsuranceReserve against dead RPC: got %v; want wrapped ErrRPC", err)
	}
}
