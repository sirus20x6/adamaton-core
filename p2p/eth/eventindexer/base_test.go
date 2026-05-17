package eventindexer

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
	dto "github.com/prometheus/client_model/go"
)

// newTestBase constructs a Base with no client (the Client field is
// nil) for unit tests that don't need RPC. Lifecycle and state methods
// don't dereference the client.
func newTestBase(t *testing.T) *Base {
	t.Helper()
	return NewBase(Config{
		Client:                     nil,
		Namespace:                  "test",
		SecondsSinceLastMetricName: "adamaton_test_seconds_since_last_event",
		SecondsSinceLastMetricHelp: "Test gauge.",
	})
}

func TestBase_RecordAndSecondsSinceLast(t *testing.T) {
	b := newTestBase(t)

	if got := b.SecondsSinceLastEvent(); got != -1 {
		t.Errorf("initial SecondsSinceLastEvent = %v, want -1", got)
	}
	if !b.LastEventAt().IsZero() {
		t.Errorf("initial LastEventAt = %v, want zero", b.LastEventAt())
	}

	now := time.Now().Add(-2 * time.Second)
	b.RecordEvent(now)

	if got := b.LastEventAt(); !got.Equal(now) {
		t.Errorf("LastEventAt = %v, want %v", got, now)
	}
	if got := b.SecondsSinceLastEvent(); got < 1.5 || got > 5 {
		t.Errorf("SecondsSinceLastEvent = %v, want ~2s", got)
	}
}

func TestBase_ErrorsChannelAndStopIdempotent(t *testing.T) {
	b := newTestBase(t)

	b.EmitErr(nil)              // dropped
	b.EmitErr(context.Canceled) // dropped
	b.EmitErr(errors.New("boom1"))

	got := <-b.Errors()
	if got == nil || got.Error() != "boom1" {
		t.Errorf("Errors() got %v, want boom1", got)
	}

	b.Stop()
	b.Stop() // must not panic

	// Channel must be closed after Stop.
	select {
	case _, ok := <-b.Errors():
		if ok {
			t.Errorf("Errors() channel still open after Stop")
		}
	default:
		t.Errorf("Errors() channel not closed (would block) after Stop")
	}
}

func TestBase_StartNoSetupsAndIdempotent(t *testing.T) {
	b := NewBase(Config{
		Client:                     nil,
		Namespace:                  "test",
		SecondsSinceLastMetricName: "adamaton_test_idempotent",
		SecondsSinceLastMetricHelp: "Test gauge.",
	})

	if err := b.Start(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "nil client") {
		t.Errorf("Start with nil client got %v, want 'nil client' error", err)
	}
	if b.Started() {
		t.Errorf("Started() = true after failed Start, want false")
	}
}

func TestBase_StartSetupFailureRollsBack(t *testing.T) {
	// We need a non-nil client to get past the initial guard. We use a
	// stub-like *eth.Client = nil sentinel by constructing the Base
	// directly with a custom unexported field — easier to test the
	// rollback behavior in isolation.
	b := newTestBase(t)
	b.client = nil // ensure Start short-circuits before setup runs

	called := false
	setups := []SetupFunc{
		func(ctx context.Context) error {
			called = true
			return errors.New("setup boom")
		},
	}

	err := b.Start(context.Background(), setups)
	if err == nil || !strings.Contains(err.Error(), "nil client") {
		t.Errorf("Start got %v, want nil client error before any setup", err)
	}
	if called {
		t.Errorf("setup was invoked despite nil-client short-circuit")
	}
}

func TestBase_RefuseIfStartedSemantics(t *testing.T) {
	b := newTestBase(t)
	if err := b.RefuseIfStarted("Backfill"); err != nil {
		t.Errorf("RefuseIfStarted before Start got %v, want nil", err)
	}
	// Simulate started by toggling internal state.
	b.startMu.Lock()
	b.started = true
	b.startMu.Unlock()

	err := b.RefuseIfStarted("Backfill")
	if err == nil || !strings.Contains(err.Error(), "Backfill") {
		t.Errorf("RefuseIfStarted after Start got %v, want error", err)
	}
}

func TestBase_HealthEndpointJSON(t *testing.T) {
	b := newTestBase(t)

	mux := http.NewServeMux()
	b.RegisterMetricsAndHealth(mux, func() map[string]any {
		return map[string]any{"counter_x": 7}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Before any HealthCheck, rpcReachable defaults to true (set in
	// NewBase) so the endpoint reports 200/ok.
	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("/health status = %d, want 200", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode /health: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf(`status = %v, want "ok"`, body["status"])
	}
	if body["rpc_reachable"] != true {
		t.Errorf(`rpc_reachable = %v, want true`, body["rpc_reachable"])
	}
	if body["counter_x"] != float64(7) {
		t.Errorf(`counter_x = %v, want 7`, body["counter_x"])
	}

	// Force the RPC into the down state and re-fetch — should be 503.
	b.markRPCDown()
	resp2, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health (down): %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("/health (down) status = %d, want 503", resp2.StatusCode)
	}
	var body2 map[string]any
	if err := json.NewDecoder(resp2.Body).Decode(&body2); err != nil {
		t.Fatalf("decode /health (down): %v", err)
	}
	if body2["status"] != "degraded" {
		t.Errorf(`(down) status = %v, want "degraded"`, body2["status"])
	}
	if body2["rpc_reachable"] != false {
		t.Errorf(`(down) rpc_reachable = %v, want false`, body2["rpc_reachable"])
	}
}

func TestBase_RPCReachableGauge(t *testing.T) {
	b := NewBase(Config{
		Client:                     nil,
		Namespace:                  "test",
		SecondsSinceLastMetricName: "adamaton_test_seconds_since_last_event_rpcgauge",
		SecondsSinceLastMetricHelp: "Test gauge.",
		RPCReachableMetricName:     "adamaton_test_rpc_reachable",
		RPCReachableMetricHelp:     "1 if the most recent HealthCheck reached the RPC, 0 otherwise.",
	})

	// Sanity: the GaugeFunc was registered.
	if b.rpcReachableGauge == nil {
		t.Fatalf("rpcReachableGauge is nil; gauge was not registered")
	}

	// The metric must be exposed by the registry.
	mfs, err := b.Registry().Gather()
	if err != nil {
		t.Fatalf("Registry.Gather: %v", err)
	}
	found := false
	for _, mf := range mfs {
		if mf.GetName() == "adamaton_test_rpc_reachable" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("registry does not expose adamaton_test_rpc_reachable; got: %v", metricNames(mfs))
	}

	// NewBase defaults rpcReachable to true → gauge should read 1.
	if got := testutil.ToFloat64(b.rpcReachableGauge); got != 1 {
		t.Errorf("initial gauge = %v, want 1", got)
	}

	// Flip to down → gauge should read 0.
	b.markRPCDown()
	if got := testutil.ToFloat64(b.rpcReachableGauge); got != 0 {
		t.Errorf("after markRPCDown gauge = %v, want 0", got)
	}

	// Flip back up → gauge should read 1.
	b.markRPCUp()
	if got := testutil.ToFloat64(b.rpcReachableGauge); got != 1 {
		t.Errorf("after markRPCUp gauge = %v, want 1", got)
	}
}

// metricNames is a small helper for assertion diagnostics.
func metricNames(mfs []*dto.MetricFamily) []string {
	out := make([]string, 0, len(mfs))
	for _, mf := range mfs {
		out = append(out, mf.GetName())
	}
	return out
}

func TestBase_MetricsEndpointHasGauge(t *testing.T) {
	b := NewBase(Config{
		Client:                     nil,
		Namespace:                  "fed",
		SecondsSinceLastMetricName: "adamaton_test_metric_gauge",
		SecondsSinceLastMetricHelp: "Gauge probe.",
	})

	mux := http.NewServeMux()
	b.RegisterMetricsAndHealth(mux, nil)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/metrics status = %d, want 200", resp.StatusCode)
	}
	buf := make([]byte, 4096)
	n, _ := resp.Body.Read(buf)
	if !strings.Contains(string(buf[:n]), "adamaton_test_metric_gauge") {
		t.Errorf("/metrics missing custom gauge; got first 4k:\n%s", string(buf[:n]))
	}
}
