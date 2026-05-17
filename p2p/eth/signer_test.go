package eth

import (
	"context"
	"errors"
	"math/big"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Anvil's account #0 default private key. Public test fixture — anvil prints
// it on startup. Not a real secret.
const testPrivKeyHex = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

func TestNewSignerHex(t *testing.T) {
	s, err := NewSigner(testPrivKeyHex, big.NewInt(31337))
	if err != nil {
		t.Fatal(err)
	}
	// Anvil account #0 -> 0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266
	want := common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266")
	if s.Address() != want {
		t.Fatalf("Address = %s; want %s", s.Address().Hex(), want.Hex())
	}
}

func TestNewSignerRejectsNilChainID(t *testing.T) {
	_, err := NewSigner(testPrivKeyHex, nil)
	if err == nil {
		t.Fatal("expected error on nil chainID, got nil")
	}
}

func TestNewSignerInvalidHex(t *testing.T) {
	_, err := NewSigner("not-hex", big.NewInt(1))
	if err == nil {
		t.Fatal("expected error on bad hex")
	}
}

// stubNonceProvider returns canned nonce values to drive Signer logic without
// a real chain.
type stubNonceProvider struct {
	mu      sync.Mutex
	next    uint64
	calls   int
	failNow bool
}

func (s *stubNonceProvider) PendingNonceAt(_ context.Context, _ common.Address) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.failNow {
		return 0, errors.New("simulated RPC failure")
	}
	return s.next, nil
}

func TestReserveNonceMonotone(t *testing.T) {
	s, err := NewSigner(testPrivKeyHex, big.NewInt(31337))
	if err != nil {
		t.Fatal(err)
	}
	np := &stubNonceProvider{next: 5}
	ctx := context.Background()

	got := make([]uint64, 0, 4)
	for i := 0; i < 4; i++ {
		n, err := s.reserveNonce(ctx, np)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, n)
	}
	want := []uint64{5, 6, 7, 8}
	for i, w := range want {
		if got[i] != w {
			t.Fatalf("nonce[%d] = %d; want %d", i, got[i], w)
		}
	}
	if np.calls != 1 {
		t.Fatalf("PendingNonceAt called %d times; want 1 (cached after first)", np.calls)
	}
}

func TestReserveNonceRefetchAfterInvalidate(t *testing.T) {
	s, err := NewSigner(testPrivKeyHex, big.NewInt(31337))
	if err != nil {
		t.Fatal(err)
	}
	np := &stubNonceProvider{next: 5}
	ctx := context.Background()

	n1, _ := s.reserveNonce(ctx, np)
	if n1 != 5 {
		t.Fatalf("first reserve: got %d, want 5", n1)
	}
	s.invalidateNonce()

	np.next = 42 // pretend the chain advanced past us
	n2, _ := s.reserveNonce(ctx, np)
	if n2 != 42 {
		t.Fatalf("after invalidate: got %d, want 42", n2)
	}
}

func TestReserveNonceRaceParallel(t *testing.T) {
	s, err := NewSigner(testPrivKeyHex, big.NewInt(31337))
	if err != nil {
		t.Fatal(err)
	}
	np := &stubNonceProvider{next: 0}
	ctx := context.Background()

	const N = 200
	got := make([]uint64, N)
	var wg sync.WaitGroup
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			n, err := s.reserveNonce(ctx, np)
			if err != nil {
				t.Errorf("reserve %d: %v", idx, err)
				return
			}
			got[idx] = n
		}(i)
	}
	wg.Wait()
	// Verify all unique and they fill [0, N).
	seen := make(map[uint64]bool, N)
	for _, n := range got {
		if seen[n] {
			t.Fatalf("duplicate nonce %d", n)
		}
		seen[n] = true
	}
	if len(seen) != N {
		t.Fatalf("got %d unique nonces; want %d", len(seen), N)
	}
}

func TestReserveNonceRPCError(t *testing.T) {
	s, err := NewSigner(testPrivKeyHex, big.NewInt(31337))
	if err != nil {
		t.Fatal(err)
	}
	np := &stubNonceProvider{failNow: true}
	ctx := context.Background()

	_, err = s.reserveNonce(ctx, np)
	if !errors.Is(err, ErrRPC) {
		t.Fatalf("got err=%v; want ErrRPC", err)
	}
}

func TestTransactOpts(t *testing.T) {
	s, err := NewSigner(testPrivKeyHex, big.NewInt(31337))
	if err != nil {
		t.Fatal(err)
	}
	np := &stubNonceProvider{next: 7}

	opts, err := s.TransactOpts(context.Background(), np)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Nonce.Uint64() != 7 {
		t.Fatalf("opts.Nonce = %d; want 7", opts.Nonce.Uint64())
	}
	if opts.From != s.Address() {
		t.Fatalf("opts.From = %s; want %s", opts.From.Hex(), s.Address().Hex())
	}
	if opts.GasLimit != defaultGasLimit {
		t.Fatalf("opts.GasLimit = %d; want %d", opts.GasLimit, defaultGasLimit)
	}
	// Signer function is set.
	if opts.Signer == nil {
		t.Fatal("opts.Signer is nil")
	}
}

func TestIsRetryableRevert(t *testing.T) {
	cases := []struct {
		msg  string
		want bool
	}{
		{"nonce too low", true},
		{"replacement transaction underpriced", true},
		{"already known", true},
		{"out of gas", false},
		{"execution reverted: insufficient stake", false},
		{"", false},
	}
	for _, c := range cases {
		got := isRetryableRevert(errors.New(c.msg))
		if got != c.want {
			t.Fatalf("isRetryableRevert(%q) = %v; want %v", c.msg, got, c.want)
		}
	}
	if isRetryableRevert(nil) {
		t.Fatal("isRetryableRevert(nil) = true; want false")
	}
}

// Sanity: NewSignerFromEnv missing variable.
func TestNewSignerFromEnvMissing(t *testing.T) {
	t.Setenv("ETH_SIGNER_TEST_KEY_UNSET", "")
	_, err := NewSignerFromEnv("ETH_SIGNER_TEST_KEY_UNSET", big.NewInt(31337))
	if err == nil {
		t.Fatal("expected error for missing env var")
	}
}

// Ensure crypto package is referenced even if all other tests skip.
var _ = crypto.PubkeyToAddress
