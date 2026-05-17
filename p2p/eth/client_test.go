package eth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// jsonRPCRequest is the minimal shape we need to dispatch on `method`.
type jsonRPCRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
}

// jsonRPCResp is the response envelope.
type jsonRPCResp struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// fakeRPC spins up an httptest server that answers only enough JSON-RPC for
// NewClient: eth_chainId returns whichever value the test configured. Other
// methods return null. Designed to test NewClient's contract without a real
// chain.
func fakeRPC(t *testing.T, chainIDHex string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		// Handle batched requests trivially: take the first.
		trimmed := strings.TrimSpace(string(body))
		if strings.HasPrefix(trimmed, "[") {
			// Strip array wrapping by stepping into the first object — fine
			// for these single-call tests.
			trimmed = strings.TrimPrefix(trimmed, "[")
			trimmed = strings.TrimSuffix(trimmed, "]")
		}
		var req jsonRPCRequest
		if err := json.Unmarshal([]byte(trimmed), &req); err != nil {
			http.Error(w, "bad json", 400)
			return
		}
		resp := jsonRPCResp{JSONRPC: "2.0", ID: req.ID}
		switch req.Method {
		case "eth_chainId":
			resp.Result = chainIDHex
		default:
			resp.Result = nil
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	return srv
}

func TestNewClientChainIDMatch(t *testing.T) {
	srv := fakeRPC(t, "0x7a69") // 31337 = Anvil default
	defer srv.Close()

	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close()
	if got := c.ChainID(); got == nil || got.Cmp(big.NewInt(31337)) != 0 {
		t.Fatalf("ChainID = %v; want 31337", got)
	}
}

func TestNewClientChainIDMismatch(t *testing.T) {
	srv := fakeRPC(t, "0x1")
	defer srv.Close()

	_, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if !errors.Is(err, ErrChainIDMismatch) {
		t.Fatalf("NewClient: got err=%v; want ErrChainIDMismatch", err)
	}
}

func TestNewClientDialFailure(t *testing.T) {
	// http://127.0.0.1:1 should refuse — port 1 is privileged + unbound.
	_, err := NewClient(context.Background(), "http://127.0.0.1:1", big.NewInt(1), ContractAddresses{})
	if err == nil {
		t.Fatal("expected dial error")
	}
	if !errors.Is(err, ErrRPC) {
		t.Fatalf("got err=%v; want ErrRPC", err)
	}
}

func TestNewClientNilChainID(t *testing.T) {
	srv := fakeRPC(t, "0xa") // 10 = OP Mainnet (arbitrary)
	defer srv.Close()

	c, err := NewClient(context.Background(), srv.URL, nil, ContractAddresses{})
	if err != nil {
		t.Fatalf("NewClient(nil chainID): %v", err)
	}
	defer c.Close()
	if c.ChainID() == nil || c.ChainID().Cmp(big.NewInt(10)) != 0 {
		t.Fatalf("ChainID = %v; want 10 (cached from chain)", c.ChainID())
	}
}

func TestClientAddresses(t *testing.T) {
	srv := fakeRPC(t, "0x7a69")
	defer srv.Close()

	addrs := ContractAddresses{}
	addrs.Ledger.SetBytes([]byte{0x11, 0x22})
	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), addrs)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if c.Addresses().Ledger != addrs.Ledger {
		t.Fatalf("Addresses().Ledger = %s; want %s", c.Addresses().Ledger.Hex(), addrs.Ledger.Hex())
	}
}

// Verifies that the cached binding handles return non-nil on first access and
// the same handle on subsequent access (proves the bindMu cache works).
func TestClientBindingsCached(t *testing.T) {
	srv := fakeRPC(t, "0x7a69")
	defer srv.Close()

	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	led1, err := c.Ledger()
	if err != nil {
		t.Fatal(err)
	}
	led2, err := c.Ledger()
	if err != nil {
		t.Fatal(err)
	}
	if led1 != led2 {
		t.Fatal("Ledger binding not cached: returned different pointers on subsequent calls")
	}
	fed, err := c.Federation()
	if err != nil || fed == nil {
		t.Fatalf("Federation: %v, nil=%v", err, fed == nil)
	}
	aud, err := c.Audit()
	if err != nil || aud == nil {
		t.Fatalf("Audit: %v, nil=%v", err, aud == nil)
	}
	reg, err := c.Registry()
	if err != nil || reg == nil {
		t.Fatalf("Registry: %v, nil=%v", err, reg == nil)
	}
}
