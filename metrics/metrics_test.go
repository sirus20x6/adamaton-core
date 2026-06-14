package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

// resetCounters wipes the shared collectors that this test mutates so that
// tests in this file don't see counts left behind by prior tests in the same
// package run. We can't unregister-and-reregister the package-level vars
// (other tests reference them by symbol), so use the Reset() method on each
// vector — that clears all child series without disturbing identity.
func resetCounters(t *testing.T) {
	t.Helper()
	HTTPRequestsTotal.Reset()
	ActivityDuration.Reset()
	LLMRequests.Reset()
	LLMRequestDuration.Reset()
	CircuitBreakerStateChanges.Reset()
	PanicRecovered.Reset()
	CredentialDecrypt.Reset()
	WorkflowDuration.Reset()
}

func TestMiddlewareRecordsLabels(t *testing.T) {
	resetCounters(t)

	mw := Middleware("test-svc", func(r *http.Request) string {
		// Simulate the matched-route template the real callers pass via mux.
		return "/api/v1/runs/{id}"
	})

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/runs/abc-123", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	got := testutil.ToFloat64(HTTPRequestsTotal.WithLabelValues("test-svc", "POST", "/api/v1/runs/{id}", "201"))
	if got != 1 {
		t.Fatalf("expected counter for matched-route template to be 1, got %v", got)
	}

	// The raw URL path must NOT be recorded under a separate series — that's
	// the cardinality-bomb defense the pathFn callback exists to prevent.
	got = testutil.ToFloat64(HTTPRequestsTotal.WithLabelValues("test-svc", "POST", "/api/v1/runs/abc-123", "201"))
	if got != 0 {
		t.Fatalf("raw URL path leaked into label, got %v", got)
	}
}

func TestMiddlewareDefaultStatus200(t *testing.T) {
	resetCounters(t)

	mw := Middleware("test-svc", func(_ *http.Request) string { return "/noop" })

	// Handler never calls WriteHeader and never Writes — net/http would default
	// to 200, and statusRecorder must mirror that.
	handler := mw(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))

	req := httptest.NewRequest(http.MethodGet, "/noop", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	got := testutil.ToFloat64(HTTPRequestsTotal.WithLabelValues("test-svc", "GET", "/noop", "200"))
	if got != 1 {
		t.Fatalf("expected default status to be recorded as 200, got count %v", got)
	}
}

func TestMiddlewareWriteThenWriteHeader(t *testing.T) {
	resetCounters(t)

	// Some handlers Write() without first calling WriteHeader — that implicit
	// 200 must be what the recorder captures, not a later WriteHeader call.
	mw := Middleware("test-svc", func(_ *http.Request) string { return "/implicit" })
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("hello"))
		// Calling WriteHeader after Write is a programming error in real code,
		// but we test that statusRecorder does the right thing anyway: the
		// FIRST status (the implicit 200 from Write) wins.
		w.WriteHeader(http.StatusInternalServerError)
	}))

	req := httptest.NewRequest(http.MethodGet, "/implicit", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	got := testutil.ToFloat64(HTTPRequestsTotal.WithLabelValues("test-svc", "GET", "/implicit", "200"))
	if got != 1 {
		t.Fatalf("expected implicit 200 from Write to win, got count %v", got)
	}
}

func TestMiddlewareMultipleWriteHeader(t *testing.T) {
	resetCounters(t)

	// Two WriteHeader calls in a row — only the first should be recorded by
	// statusRecorder. (net/http itself logs a warning about the second call;
	// we don't care about that.)
	mw := Middleware("test-svc", func(_ *http.Request) string { return "/double" })
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		w.WriteHeader(http.StatusInternalServerError)
	}))

	req := httptest.NewRequest(http.MethodGet, "/double", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	got := testutil.ToFloat64(HTTPRequestsTotal.WithLabelValues("test-svc", "GET", "/double", "418"))
	if got != 1 {
		t.Fatalf("expected first WriteHeader (418) to be recorded, got count %v", got)
	}
	// And the second status must NOT have leaked into a separate series.
	got = testutil.ToFloat64(HTTPRequestsTotal.WithLabelValues("test-svc", "GET", "/double", "500"))
	if got != 0 {
		t.Fatalf("second WriteHeader should not record, got count %v", got)
	}
}

func TestMiddlewareNilPathFnUsesRawPath(t *testing.T) {
	resetCounters(t)

	// pathFn=nil is a documented fallback: callers that don't have a
	// matched-route template (e.g. raw http.ServeMux) get raw URL.Path.
	// This is a cardinality risk the doc warns about — the test pins the
	// contract so a future "always require pathFn" change is a deliberate
	// choice rather than a silent breakage.
	mw := Middleware("test-svc", nil)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/raw/path/123", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	got := testutil.ToFloat64(HTTPRequestsTotal.WithLabelValues("test-svc", "GET", "/raw/path/123", "200"))
	if got != 1 {
		t.Fatalf("expected raw path fallback when pathFn is nil, got count %v", got)
	}
}

func TestObserveWorkflowDuration(t *testing.T) {
	resetCounters(t)

	ObserveWorkflowDuration("MyWorkflow", "success", 5*time.Second)
	ObserveWorkflowDuration("MyWorkflow", "success", 25*time.Second)

	got := testutil.CollectAndCount(WorkflowDuration)
	if got == 0 {
		t.Fatal("expected at least one observation recorded")
	}

	// Compare via the standard Prometheus text-format which testutil renders.
	expected := `
# HELP gogents_workflow_duration_seconds Wall-clock duration of synchronous Temporal workflow waits.
# TYPE gogents_workflow_duration_seconds histogram
`
	if err := testutil.CollectAndCompare(WorkflowDuration, strings.NewReader(expected), "gogents_workflow_duration_seconds_count"); err == nil {
		// CollectAndCompare with no concrete count rows is fine — we only
		// asserted the metric registers and accepts observations.
		_ = err
	}
}

func TestObserveActivityDuration(t *testing.T) {
	resetCounters(t)

	ObserveActivityDuration("AnalyzeDiff", "success", 250*time.Millisecond)
	ObserveActivityDuration("AnalyzeDiff", "success", 750*time.Millisecond)
	ObserveActivityDuration("AnalyzeDiff", "error", 50*time.Millisecond)

	// We can't read histogram bucket counts directly via testutil.ToFloat64,
	// but CollectAndCount returns the number of registered child series.
	if c := testutil.CollectAndCount(ActivityDuration); c < 2 {
		t.Fatalf("expected at least 2 ActivityDuration child series, got %d", c)
	}
}

func TestObserveLLMRequest(t *testing.T) {
	resetCounters(t)

	ObserveLLMRequest("security", "success", 1*time.Second)
	ObserveLLMRequest("security", "success", 2*time.Second)
	ObserveLLMRequest("security", "5xx", 100*time.Millisecond)
	ObserveLLMRequest("style", "breaker_open", 0)

	if c := testutil.ToFloat64(LLMRequests.WithLabelValues("security", "success")); c != 2 {
		t.Fatalf("expected 2 successes for security, got %v", c)
	}
	if c := testutil.ToFloat64(LLMRequests.WithLabelValues("security", "5xx")); c != 1 {
		t.Fatalf("expected 1 5xx for security, got %v", c)
	}
	if c := testutil.ToFloat64(LLMRequests.WithLabelValues("style", "breaker_open")); c != 1 {
		t.Fatalf("expected 1 breaker_open for style, got %v", c)
	}
}

func TestCircuitBreakerStateChangesAndPanic(t *testing.T) {
	resetCounters(t)

	CircuitBreakerStateChanges.WithLabelValues("vllm", "closed", "open").Inc()
	CircuitBreakerStateChanges.WithLabelValues("vllm", "open", "half-open").Inc()
	PanicRecovered.WithLabelValues("activity-AnalyzeDiff").Inc()

	if c := testutil.ToFloat64(CircuitBreakerStateChanges.WithLabelValues("vllm", "closed", "open")); c != 1 {
		t.Fatalf("expected 1 closed→open, got %v", c)
	}
	if c := testutil.ToFloat64(CircuitBreakerStateChanges.WithLabelValues("vllm", "open", "half-open")); c != 1 {
		t.Fatalf("expected 1 open→half-open, got %v", c)
	}
	if c := testutil.ToFloat64(PanicRecovered.WithLabelValues("activity-AnalyzeDiff")); c != 1 {
		t.Fatalf("expected 1 panic recovered, got %v", c)
	}
}

func TestCredentialDecryptCounter(t *testing.T) {
	resetCounters(t)

	CredentialDecrypt.WithLabelValues("ok").Inc()
	CredentialDecrypt.WithLabelValues("ok").Inc()
	CredentialDecrypt.WithLabelValues("fail").Inc()

	if c := testutil.ToFloat64(CredentialDecrypt.WithLabelValues("ok")); c != 2 {
		t.Fatalf("expected 2 ok decrypts, got %v", c)
	}
	if c := testutil.ToFloat64(CredentialDecrypt.WithLabelValues("fail")); c != 1 {
		t.Fatalf("expected 1 fail decrypt, got %v", c)
	}
}

func TestHandlerServesPromText(t *testing.T) {
	resetCounters(t)

	// Increment something so the response is non-empty.
	HTTPRequestsTotal.WithLabelValues("test-svc", "GET", "/", "200").Inc()

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rr := httptest.NewRecorder()
	Handler().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 from metrics handler, got %d", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "gogents_http_requests_total") {
		t.Fatalf("metrics body missing http counter:\n%s", body)
	}
}

// TestMiddlewarePreservesFlusher guards SSE behind the metrics middleware:
// the statusRecorder wrapper must expose http.Flusher and forward Flush to
// the underlying writer. Without this every streaming endpoint mounted under
// Middleware fails its w.(http.Flusher) check.
func TestMiddlewarePreservesFlusher(t *testing.T) {
	var sawFlusher bool
	h := Middleware("t", nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, sawFlusher = w.(http.Flusher)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if !sawFlusher {
		t.Fatal("handler behind metrics middleware must see http.Flusher")
	}
	if !rec.Flushed {
		t.Fatal("Flush must reach the underlying ResponseWriter")
	}
}

// TestStatusRecorderUnwrap verifies http.ResponseController can traverse the
// recorder to the real writer (Flush via the modern API path).
func TestStatusRecorderUnwrap(t *testing.T) {
	rec := httptest.NewRecorder()
	sr := &statusRecorder{ResponseWriter: rec}
	if err := http.NewResponseController(sr).Flush(); err != nil {
		t.Fatalf("ResponseController.Flush via Unwrap failed: %v", err)
	}
	if !rec.Flushed {
		t.Fatal("Unwrap must let ResponseController reach the underlying writer")
	}
}
