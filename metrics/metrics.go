// Package metrics provides shared Prometheus collectors for gogents services.
//
// Each server (apiserver, gitea-webhook, budget-router, etc.) exposes the
// `/metrics` endpoint via promhttp.Handler() and increments the shared
// counters here. Collectors are registered exactly once via prometheus.MustRegister
// in init() — registering a second time would panic, which is precisely the
// behavior we want if a service is wired up wrong (a silent miss would let
// metrics drift undetected).
//
// Pass 11 deliberately kept this minimal. Pass 12 adds activity duration,
// LLM call counters, circuit-breaker state changes, panic recoveries, and
// credential decrypt outcomes — these are the signals operators need to debug
// agent fan-out, breaker flapping, and mis-rotated keys without ssh-ing into
// every box.
//
// Cross-stream contract:
//   - internal/llm wires CircuitBreakerStateChanges from its OnStateChange hook.
//   - internal/credentialstore wires CredentialDecrypt from GetDecrypted.
//   - Anywhere that recovers from a panic increments PanicRecovered with a
//     stable, low-cardinality `site` label.
package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// HTTPRequestsTotal counts HTTP requests handled by gogents servers.
//
// Labels:
//
//	service — short name of the server ("apiserver", "webhook", "budget-router", "api").
//	method  — HTTP method (GET, POST, ...).
//	path    — route path. Use the registered template (e.g. "/api/v1/workflow/trigger"),
//	          not the raw URL, to keep cardinality bounded.
//	status  — HTTP status code as a string ("200", "503"). The string form is
//	          used so PromQL queries can match status="2xx" via regex more
//	          ergonomically than with an int label.
var HTTPRequestsTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "gogents_http_requests_total",
		Help: "Total HTTP requests by service, method, path, and status.",
	},
	[]string{"service", "method", "path", "status"},
)

// WorkflowsStarted counts Temporal workflow starts initiated by gogents servers.
//
// Labels:
//
//	workflow_type — short workflow name ("PRReviewWorkflow",
//	                "GiteaPRReviewWorkflow", "DynamicWorkflow").
//	trigger       — what initiated the start ("api", "webhook", "cli").
//	                This is intentionally low-cardinality — do not put a user
//	                ID, repo, or PR number here.
var WorkflowsStarted = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "gogents_workflows_started_total",
		Help: "Total Temporal workflow starts initiated by gogents servers.",
	},
	[]string{"workflow_type", "trigger"},
)

// WorkflowDuration tracks the wall-clock time of synchronous workflow waits
// (e.g. cmd/gitea-review which blocks on we.Get). Asynchronous starters
// (webhook, apiserver/triggerWorkflow) do not record duration here because
// they don't observe completion.
//
// Buckets are tuned for the 1s..1h range that PR-review workflows typically
// span; pick representative bucket values rather than the default ones so
// percentile queries stay meaningful.
var WorkflowDuration = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:    "gogents_workflow_duration_seconds",
		Help:    "Wall-clock duration of synchronous Temporal workflow waits.",
		Buckets: []float64{1, 5, 15, 30, 60, 120, 300, 600, 1200, 1800, 3600},
	},
	[]string{"workflow_type", "status"},
)

// WebhookInflight tracks the current number of in-flight webhook deliveries
// being processed by the webhook server. This is a gauge (not a counter)
// because the value moves up and down — it's the queue depth at any moment.
var WebhookInflight = prometheus.NewGauge(
	prometheus.GaugeOpts{
		Name: "gogents_webhook_inflight",
		Help: "Number of webhook deliveries currently being processed.",
	},
)

// WebhookRejected counts webhook deliveries rejected because the inflight
// semaphore was full. Operators should alert on a non-zero rate of these:
// it indicates the worker pool needs to grow or upstream traffic needs
// rate-limiting at the edge.
var WebhookRejected = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "gogents_webhook_rejected_total",
		Help: "Total webhook deliveries rejected due to inflight limit.",
	},
)

// activityBuckets covers the 0.1s..10min range that Temporal activities
// typically span — fast LLM round trips, slow merges, the occasional
// minutes-long diff fetch. Reused for ActivityDuration and LLMRequestDuration
// so percentile queries are directly comparable across the two histograms.
var activityBuckets = []float64{0.1, 0.5, 1, 2, 5, 10, 30, 60, 120, 300, 600}

// ActivityDuration tracks the wall-clock time of Temporal activities. The
// `result` label should stay low-cardinality: "success", "error", "timeout",
// "canceled". Do NOT put error messages or stack traces in this label.
var ActivityDuration = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:    "gogents_activity_duration_seconds",
		Help:    "Wall-clock duration of Temporal activities, by name and result.",
		Buckets: activityBuckets,
	},
	[]string{"name", "result"},
)

// LLMRequests counts LLM client requests by agent and outcome. The `result`
// vocabulary is fixed:
//
//	"success"      — 2xx response, body parsed.
//	"5xx"          — server-side error.
//	"4xx"          — client-side error other than 429.
//	"429"          — rate limited (called out separately so an alert can fire
//	                 specifically on rate-limit storms).
//	"transport"    — network error before any HTTP status (DNS, connect, EOF).
//	"breaker_open" — circuit breaker rejected the request without dialing.
//
// Keep this set closed; expanding it inflates dashboards everywhere.
var LLMRequests = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "gogents_llm_requests_total",
		Help: "Total LLM client requests by agent and result.",
	},
	[]string{"agent", "result"},
)

// LLMRequestDuration tracks the wall-clock time of LLM client requests. Same
// `result` vocabulary as LLMRequests; histogram observations are typically
// only recorded for "success" and "5xx"/"4xx" (transport / breaker_open cuts
// usually have meaninglessly tiny durations and just smear the distribution).
var LLMRequestDuration = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:    "gogents_llm_request_duration_seconds",
		Help:    "Wall-clock duration of LLM client requests, by agent and result.",
		Buckets: activityBuckets,
	},
	[]string{"agent", "result"},
)

// CircuitBreakerStateChanges counts circuit-breaker state transitions. The
// `name` label is the breaker's logical name (e.g. "vllm"), and `from`/`to`
// are the gobreaker state strings ("closed", "open", "half-open"). This is
// wired from internal/llm's OnStateChange hook — see the package doc.
var CircuitBreakerStateChanges = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "gogents_circuit_breaker_state_changes_total",
		Help: "Total circuit-breaker state transitions, by breaker name and from/to state.",
	},
	[]string{"name", "from", "to"},
)

// PanicRecovered counts panics caught by recover(). The `site` label is a
// short, stable identifier for the recovery point (e.g. "webhook-handler",
// "activity-AnalyzeDiff", "workflow-step"). Do NOT put the panic message or
// stack trace in this label — log those separately.
var PanicRecovered = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "gogents_panics_recovered_total",
		Help: "Total panics caught by recover(), by site.",
	},
	[]string{"site"},
)

// CredentialDecrypt counts credential decrypt outcomes from
// internal/credentialstore.GetDecrypted. Valid `result` values are:
//
//	"ok"           — decrypt succeeded.
//	"fail"         — genuine cryptographic failure: AAD mismatch, tag
//	                 mismatch, base64 decode error, or wrong key. We
//	                 deliberately do NOT differentiate between these failure
//	                 modes because the Store error itself is intentionally
//	                 opaque to avoid giving an attacker a probing oracle.
//	"version_skew" — the row's key_version disagrees with the current
//	                 process key version. Distinct from "fail" because the
//	                 data is intact; the cause is a key rotation (in
//	                 progress, or one that left rows behind), not active
//	                 tampering. Operators alert on "fail" rate but treat
//	                 "version_skew" as a rotation-progress signal.
//
// Keep this set closed; any new value must be added here AND in the
// credentialstore call sites.
var CredentialDecrypt = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "gogents_credential_decrypt_total",
		Help: "Total credential decrypt attempts, by result (ok|fail|version_skew).",
	},
	[]string{"result"},
)

func init() {
	prometheus.MustRegister(
		HTTPRequestsTotal,
		WorkflowsStarted,
		WorkflowDuration,
		WebhookInflight,
		WebhookRejected,
		ActivityDuration,
		LLMRequests,
		LLMRequestDuration,
		CircuitBreakerStateChanges,
		PanicRecovered,
		CredentialDecrypt,
	)
}

// Handler returns the standard promhttp.Handler() configured with the default
// registerer. Servers wire this up as `mux.Handle("/metrics", metrics.Handler())`.
func Handler() http.Handler {
	return promhttp.Handler()
}

// statusRecorder wraps http.ResponseWriter to capture the response status
// code so the middleware can label the metric. WriteHeader may be called
// zero or one times by the handler; if it's never called, net/http defaults
// to 200, which we mirror here.
type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if !r.wroteHeader {
		r.status = code
		r.wroteHeader = true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if !r.wroteHeader {
		r.status = http.StatusOK
		r.wroteHeader = true
	}
	return r.ResponseWriter.Write(b)
}

// Flush forwards to the underlying ResponseWriter's Flusher so streaming
// handlers (SSE) behind this middleware can push bytes immediately.
// Without it the wrapper hides the http.Flusher the net/http server
// provides, and a `w.(http.Flusher)` assertion in the handler fails — which
// silently breaks every SSE endpoint mounted under the metrics middleware.
// No-op when the underlying writer isn't a Flusher.
func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap exposes the wrapped writer to http.ResponseController, so Flush /
// Hijack / SetWriteDeadline traverse this recorder to the real writer.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// Middleware returns a net/http middleware that increments HTTPRequestsTotal
// for every request handled by `next`. The `service` label is bound at
// middleware-construction time (one middleware per server).
//
// The `pathFn` callback returns the label value to use for the path. Callers
// SHOULD return the registered route template (e.g. "/api/v1/workflow/trigger")
// rather than r.URL.Path — using raw paths blows up cardinality on any route
// with a path parameter (e.g. `/workflows/runs/{id}` becomes one series per
// run ID). If pathFn is nil, r.URL.Path is used.
func Middleware(service string, pathFn func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			path := r.URL.Path
			if pathFn != nil {
				path = pathFn(r)
			}
			HTTPRequestsTotal.WithLabelValues(service, r.Method, path, strconv.Itoa(rec.status)).Inc()
		})
	}
}

// ObserveWorkflowDuration records a workflow duration sample. status is
// typically "success" or "error" (callers decide the vocabulary; keep it
// low-cardinality).
func ObserveWorkflowDuration(workflowType, status string, d time.Duration) {
	WorkflowDuration.WithLabelValues(workflowType, status).Observe(d.Seconds())
}

// ObserveActivityDuration records an activity duration sample with the given
// result label. Helper kept symmetric with ObserveWorkflowDuration so callers
// don't have to know about the underlying HistogramVec.
func ObserveActivityDuration(name, result string, d time.Duration) {
	ActivityDuration.WithLabelValues(name, result).Observe(d.Seconds())
}

// ObserveLLMRequest records both the request count (LLMRequests) and the
// duration (LLMRequestDuration) under the same {agent, result} labels. This
// keeps the two collectors in sync — easy to forget one if callers wire each
// site by hand.
func ObserveLLMRequest(agent, result string, d time.Duration) {
	LLMRequests.WithLabelValues(agent, result).Inc()
	LLMRequestDuration.WithLabelValues(agent, result).Observe(d.Seconds())
}
