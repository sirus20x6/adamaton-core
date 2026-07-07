// Package tracectx implements minimal W3C Trace Context propagation
// (https://www.w3.org/TR/trace-context/) with zero dependencies beyond
// the standard library. It is deliberately NOT an OpenTelemetry SDK:
// there is no exporter, no sampler, no span lifecycle — just the
// traceparent/tracestate headers carried across HTTP service
// boundaries so cross-service log lines and latency can be correlated
// by trace id.
//
// Usage, server side:
//
//	router.Use(tracectx.Middleware)          // gorilla/mux or any http.Handler chain
//
// Usage, client side (either form):
//
//	client := tracectx.Client(10 * time.Second)          // pre-wired http.Client
//	client := &http.Client{Transport: tracectx.NewTransport(nil)}
//
// The middleware extracts an inbound traceparent (or starts a new
// trace), stores the span context on the request context, and echoes
// the trace id in an X-Trace-Id response header for easy correlation
// from curl. The transport injects a fresh child span id on every
// outbound request whose context carries a span context; requests
// without one get a brand-new root trace so downstream services are
// never left uncorrelated.
package tracectx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Header names, lowercase per the W3C spec (http.Header canonicalises
// on write, comparisons via Header.Get are case-insensitive anyway).
const (
	TraceParentHeader = "traceparent"
	TraceStateHeader  = "tracestate"
	// ResponseHeader is the non-standard response header the middleware
	// sets so callers (curl, browser devtools) can grab the trace id of
	// the request they just made without parsing traceparent.
	ResponseHeader = "X-Trace-Id"
)

// FlagSampled is the only trace-flag bit defined by level 1 of the spec.
const FlagSampled byte = 0x01

// SpanContext is the propagated state of one hop of a trace.
type SpanContext struct {
	TraceID    string // 32 lowercase hex chars, not all-zero
	SpanID     string // 16 lowercase hex chars, not all-zero
	Flags      byte   // bit 0 = sampled
	TraceState string // opaque tracestate header value, forwarded verbatim
}

// Valid reports whether the context carries a well-formed, non-zero
// trace id and span id.
func (sc SpanContext) Valid() bool {
	return isLowerHex(sc.TraceID, 32) && !allZero(sc.TraceID) &&
		isLowerHex(sc.SpanID, 16) && !allZero(sc.SpanID)
}

// TraceParent renders the context as a version-00 traceparent header value.
func (sc SpanContext) TraceParent() string {
	return fmt.Sprintf("00-%s-%s-%02x", sc.TraceID, sc.SpanID, sc.Flags)
}

// Child returns a copy of sc with a freshly generated span id. Trace id,
// flags and tracestate are preserved — this is the "new parent id per
// outgoing request" step the spec requires of participating systems.
func (sc SpanContext) Child() SpanContext {
	sc.SpanID = randHex(8)
	return sc
}

// New starts a brand-new sampled root trace.
func New() SpanContext {
	return SpanContext{TraceID: randHex(16), SpanID: randHex(8), Flags: FlagSampled}
}

// Parse parses a traceparent header value. Per the spec, versions other
// than 00 are accepted as long as the first four fields are well-formed
// (forward compatibility); version ff and malformed values are rejected.
func Parse(traceparent string) (SpanContext, error) {
	s := strings.TrimSpace(traceparent)
	parts := strings.Split(s, "-")
	if len(parts) < 4 {
		return SpanContext{}, fmt.Errorf("tracectx: traceparent needs 4 fields, got %d", len(parts))
	}
	version, traceID, spanID, flags := parts[0], parts[1], parts[2], parts[3]
	if !isLowerHex(version, 2) || version == "ff" {
		return SpanContext{}, fmt.Errorf("tracectx: bad traceparent version %q", version)
	}
	// Version 00 must have exactly 4 fields; future versions may append more.
	if version == "00" && len(parts) != 4 {
		return SpanContext{}, fmt.Errorf("tracectx: version 00 traceparent must have exactly 4 fields")
	}
	if !isLowerHex(traceID, 32) || allZero(traceID) {
		return SpanContext{}, fmt.Errorf("tracectx: bad trace-id %q", traceID)
	}
	if !isLowerHex(spanID, 16) || allZero(spanID) {
		return SpanContext{}, fmt.Errorf("tracectx: bad parent-id %q", spanID)
	}
	if !isLowerHex(flags, 2) {
		return SpanContext{}, fmt.Errorf("tracectx: bad trace-flags %q", flags)
	}
	fb, err := hex.DecodeString(flags)
	if err != nil || len(fb) != 1 {
		return SpanContext{}, fmt.Errorf("tracectx: bad trace-flags %q", flags)
	}
	return SpanContext{TraceID: traceID, SpanID: spanID, Flags: fb[0]}, nil
}

type ctxKey struct{}

// WithSpan returns a context carrying sc.
func WithSpan(ctx context.Context, sc SpanContext) context.Context {
	return context.WithValue(ctx, ctxKey{}, sc)
}

// FromContext returns the span context stored by WithSpan/Middleware.
func FromContext(ctx context.Context) (SpanContext, bool) {
	sc, ok := ctx.Value(ctxKey{}).(SpanContext)
	return sc, ok && sc.Valid()
}

// TraceID returns the trace id on ctx, or "" when there is none. Handy
// for structured-log fields: logger.WithField("trace_id", tracectx.TraceID(ctx)).
func TraceID(ctx context.Context) string {
	if sc, ok := FromContext(ctx); ok {
		return sc.TraceID
	}
	return ""
}

// Extract pulls the span context out of inbound request headers. When
// the traceparent header is absent or malformed a new root trace is
// started (the spec's "restart the trace" behaviour), so the returned
// context is always valid.
func Extract(h http.Header) SpanContext {
	sc, err := Parse(h.Get(TraceParentHeader))
	if err != nil {
		return New()
	}
	// This service is a new participant: keep the trace, mint our own
	// span id so the inbound parent-id isn't reused for our outbound calls.
	sc = sc.Child()
	sc.TraceState = h.Get(TraceStateHeader)
	return sc
}

// Inject writes sc (as-is — call Child() first if this is a new hop)
// into outbound request headers.
func Inject(sc SpanContext, h http.Header) {
	if !sc.Valid() {
		return
	}
	h.Set(TraceParentHeader, sc.TraceParent())
	if sc.TraceState != "" {
		h.Set(TraceStateHeader, sc.TraceState)
	}
}

// Middleware extracts/starts a trace for every inbound request, stores
// it on the request context, and echoes the trace id in X-Trace-Id.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sc := Extract(r.Header)
		w.Header().Set(ResponseHeader, sc.TraceID)
		next.ServeHTTP(w, r.WithContext(WithSpan(r.Context(), sc)))
	})
}

// Transport is an http.RoundTripper that injects traceparent (a fresh
// child span per request) from the request context. Requests whose
// context has no span context get a new root trace so downstream
// services always see a traceparent.
type Transport struct {
	Base http.RoundTripper
}

// NewTransport wraps base (nil → http.DefaultTransport).
func NewTransport(base http.RoundTripper) *Transport {
	return &Transport{Base: base}
}

// RoundTrip implements http.RoundTripper. The request is cloned before
// mutation, per the RoundTripper contract.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	sc, ok := FromContext(req.Context())
	if ok {
		sc = sc.Child()
	} else {
		sc = New()
	}
	req = req.Clone(req.Context())
	Inject(sc, req.Header)
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req)
}

// Client returns an *http.Client with the given timeout whose transport
// injects trace context. Drop-in replacement for
// &http.Client{Timeout: d} at outbound call sites.
func Client(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: NewTransport(nil)}
}

// randHex returns n random bytes as 2n lowercase hex chars. crypto/rand
// never fails on supported platforms; if it somehow does, we fall back
// to a fixed-pattern non-zero id rather than panicking in a middleware.
func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		for i := range b {
			b[i] = 0x11
		}
	}
	if allZeroBytes(b) {
		b[0] = 0x01 // all-zero ids are invalid per spec
	}
	return hex.EncodeToString(b)
}

func isLowerHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func allZero(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '0' {
			return false
		}
	}
	return true
}

func allZeroBytes(b []byte) bool {
	for _, c := range b {
		if c != 0 {
			return false
		}
	}
	return true
}
