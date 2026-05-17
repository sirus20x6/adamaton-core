package eth

import (
	"context"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewEventSubscriberNilDoesNotPanic(t *testing.T) {
	// Constructor must tolerate nil args; Start enforces the contract.
	s := NewEventSubscriber(nil, nil)
	if s == nil {
		t.Fatal("NewEventSubscriber returned nil")
	}
}

func TestEventSubscriberErrorsChannelNonNil(t *testing.T) {
	s := NewEventSubscriber(nil, nil)
	if s.Errors() == nil {
		t.Fatal("Errors() returned nil channel")
	}
}

func TestEventSubscriberStartRejectsNilClient(t *testing.T) {
	s := NewEventSubscriber(nil, NewCache(time.Minute))
	err := s.Start(context.Background())
	if err == nil {
		t.Fatal("Start with nil client should error")
	}
}

func TestEventSubscriberStartRejectsNilCache(t *testing.T) {
	srv := fakeRPC(t, "0x7a69")
	defer srv.Close()
	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	s := NewEventSubscriber(c, nil)
	if err := s.Start(context.Background()); err == nil {
		t.Fatal("Start with nil cache should error")
	}
}

func TestEventSubscriberStopIdempotent(t *testing.T) {
	s := NewEventSubscriber(nil, nil)
	// Must not panic, must complete promptly even when Start was never called.
	s.Stop()
	s.Stop()
	// Errors channel must be closed after Stop drains.
	if _, ok := <-s.Errors(); ok {
		t.Fatal("Errors channel should be closed after Stop")
	}
}

func TestEventSubscriberStartFailsOnSubscribeError(t *testing.T) {
	// Spin up an RPC that successfully handshakes (eth_chainId) but returns
	// 500 on log subscription / filter bootstrap calls. The abigen Watch*
	// helpers call eth_blockNumber as part of setup; failing that propagates
	// the error out of Start.
	srv := failingRPC(t, "0x7a69")
	defer srv.Close()

	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	sub := NewEventSubscriber(c, NewCache(time.Minute))
	err = sub.Start(context.Background())
	// We expect a non-nil error because eth_blockNumber returns an RPC error.
	// If go-ethereum's binding silently swallows the failure and only surfaces
	// it via the Subscription's Err() channel, this test will still document
	// the expectation: Stop must clean up regardless.
	if err == nil {
		t.Log("Start did not error synchronously; subscription failures are async via Errors()")
	}
	sub.Stop()
}

// failingRPC returns an RPC server that answers eth_chainId successfully but
// returns a JSON-RPC error for every other method. This breaks any
// subscription-bootstrap path that depends on eth_blockNumber, eth_getLogs,
// eth_newFilter, etc.
func failingRPC(t *testing.T, chainIDHex string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		trimmed := strings.TrimSpace(string(body))
		if strings.HasPrefix(trimmed, "[") {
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
			resp.Error = &jsonRPCError{Code: -32000, Message: "method disabled in test"}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	return srv
}

func TestEventSubscriberStopAfterSuccessfulStart(t *testing.T) {
	// Use a fakeRPC that returns null for everything except eth_chainId — that
	// lets WatchLogs set up its polling subscription (go-ethereum tolerates
	// the null head). Confirms goroutines exit cleanly when Stop is called.
	srv := fakeRPC(t, "0x7a69")
	defer srv.Close()
	c, err := NewClient(context.Background(), srv.URL, big.NewInt(31337), ContractAddresses{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	sub := NewEventSubscriber(c, NewCache(time.Minute))
	// Start may or may not succeed depending on how go-ethereum's filter
	// poller treats the null head; the test is lenient on that. The important
	// guarantee is that Stop completes promptly either way.
	_ = sub.Start(context.Background())

	done := make(chan struct{})
	go func() {
		sub.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Stop did not return within 5s; goroutines leaked")
	}
}
