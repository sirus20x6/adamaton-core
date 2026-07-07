package tracectx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseRoundTrip(t *testing.T) {
	in := "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	sc, err := Parse(in)
	if err != nil {
		t.Fatalf("Parse(%q): %v", in, err)
	}
	if sc.TraceID != "4bf92f3577b34da6a3ce929d0e0e4736" || sc.SpanID != "00f067aa0ba902b7" || sc.Flags != 1 {
		t.Fatalf("Parse fields wrong: %+v", sc)
	}
	if got := sc.TraceParent(); got != in {
		t.Fatalf("TraceParent() = %q, want %q", got, in)
	}
}

func TestParseRejectsMalformed(t *testing.T) {
	bad := []string{
		"",
		"garbage",
		"00-abc-def-01", // wrong lengths
		"00-00000000000000000000000000000000-00f067aa0ba902b7-01", // zero trace id
		"00-4bf92f3577b34da6a3ce929d0e0e4736-0000000000000000-01", // zero span id
		"ff-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01", // version ff forbidden
		"00-4BF92F3577B34DA6A3CE929D0E0E4736-00f067aa0ba902b7-01", // uppercase hex forbidden
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01-extra", // v00 must have 4 fields
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-zz",       // bad flags
	}
	for _, in := range bad {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) should have failed", in)
		}
	}
}

func TestParseAcceptsFutureVersionExtraFields(t *testing.T) {
	in := "01-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01-what-the-future-will-be-like"
	sc, err := Parse(in)
	if err != nil {
		t.Fatalf("Parse future version: %v", err)
	}
	if sc.TraceID != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Fatalf("trace id lost: %+v", sc)
	}
}

func TestNewIsValid(t *testing.T) {
	sc := New()
	if !sc.Valid() {
		t.Fatalf("New() produced invalid context: %+v", sc)
	}
	if sc.Flags&FlagSampled == 0 {
		t.Fatalf("New() should be sampled")
	}
	if New().TraceID == sc.TraceID {
		t.Fatalf("two New() calls produced the same trace id")
	}
}

func TestChildKeepsTraceChangesSpan(t *testing.T) {
	sc := New()
	child := sc.Child()
	if child.TraceID != sc.TraceID {
		t.Fatalf("Child changed trace id")
	}
	if child.SpanID == sc.SpanID {
		t.Fatalf("Child kept parent span id")
	}
}

func TestExtractStartsNewTraceOnGarbage(t *testing.T) {
	h := http.Header{}
	h.Set(TraceParentHeader, "not-a-traceparent")
	sc := Extract(h)
	if !sc.Valid() {
		t.Fatalf("Extract must always return a valid context")
	}
}

// TestMiddlewareTransportRoundTrip is the end-to-end contract: a request
// entering service A (Middleware) and forwarded to service B via
// Client/Transport must arrive at B with the SAME trace id and a
// DIFFERENT span id than the original caller sent.
func TestMiddlewareTransportRoundTrip(t *testing.T) {
	const callerTP = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"

	var bTP, bTS string
	serviceB := httptest.NewServer(Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bTP = r.Header.Get(TraceParentHeader)
		bTS = r.Header.Get(TraceStateHeader)
	})))
	defer serviceB.Close()

	client := Client(5 * time.Second)
	serviceA := httptest.NewServer(Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, serviceB.URL, nil)
		if err != nil {
			t.Errorf("build request: %v", err)
			return
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Errorf("A→B call: %v", err)
			return
		}
		resp.Body.Close()
	})))
	defer serviceA.Close()

	req, _ := http.NewRequest(http.MethodGet, serviceA.URL, nil)
	req.Header.Set(TraceParentHeader, callerTP)
	req.Header.Set(TraceStateHeader, "vendor=42")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("caller→A: %v", err)
	}
	resp.Body.Close()

	got, err := Parse(bTP)
	if err != nil {
		t.Fatalf("service B received bad traceparent %q: %v", bTP, err)
	}
	if got.TraceID != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Fatalf("trace id not propagated: got %q", got.TraceID)
	}
	if got.SpanID == "00f067aa0ba902b7" {
		t.Fatalf("span id must change per hop, got caller's span id")
	}
	if bTS != "vendor=42" {
		t.Fatalf("tracestate not forwarded: got %q", bTS)
	}
	if xt := resp.Header.Get(ResponseHeader); xt != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Fatalf("X-Trace-Id response header = %q", xt)
	}
}

// TestTransportStartsRootWithoutContext pins that an outbound request
// with no span context still carries a valid traceparent downstream.
func TestTransportStartsRootWithoutContext(t *testing.T) {
	var gotTP string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTP = r.Header.Get(TraceParentHeader)
	}))
	defer srv.Close()

	resp, err := Client(5 * time.Second).Get(srv.URL)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	resp.Body.Close()
	if _, err := Parse(gotTP); err != nil {
		t.Fatalf("downstream traceparent invalid (%q): %v", gotTP, err)
	}
}

// TestTransportDoesNotMutateCaller pins the RoundTripper contract: the
// original request's headers must not be modified.
func TestTransportDoesNotMutateCaller(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	resp, err := Client(5 * time.Second).Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	resp.Body.Close()
	if got := req.Header.Get(TraceParentHeader); got != "" {
		t.Fatalf("original request mutated: traceparent=%q", got)
	}
}

func TestTraceIDHelper(t *testing.T) {
	sc := New()
	ctx := WithSpan(t.Context(), sc)
	if got := TraceID(ctx); got != sc.TraceID {
		t.Fatalf("TraceID(ctx) = %q, want %q", got, sc.TraceID)
	}
	if got := TraceID(t.Context()); got != "" {
		t.Fatalf("TraceID(empty ctx) = %q, want empty", got)
	}
	if !strings.Contains(sc.TraceParent(), sc.TraceID) {
		t.Fatalf("TraceParent missing trace id")
	}
}
