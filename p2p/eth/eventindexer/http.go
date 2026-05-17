package eventindexer

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// RegisterMetricsAndHealth wires /metrics (Prometheus exposition) and
// /health (JSON status) onto mux. Concrete monitors call this from
// their own RegisterRoutes and add their domain-specific endpoints.
//
// extraHealth supplies monitor-specific fields to merge into the /health
// body (for example, auditmonitor adds "outcomes_count", ledgermonitor
// adds "stakes_count" and "jobs_count"). Pass nil for none. The function
// is called once per request, so it may compute counts cheaply.
//
// /health returns HTTP 200 if the most recent HealthCheck succeeded,
// HTTP 503 otherwise. The JSON body always includes:
//
//	status         — "ok" or "degraded"
//	rpc_reachable  — boolean from the last HealthCheck
//	rpc_checked_at — optional RFC3339-Z timestamp of last HealthCheck
//	last_event_at  — optional RFC3339-Z timestamp of most recent event
func (b *Base) RegisterMetricsAndHealth(mux *http.ServeMux, extraHealth func() map[string]any) {
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		snap := b.Health()
		status := http.StatusOK
		if !snap.RPCReachable {
			status = http.StatusServiceUnavailable
		}
		body := map[string]any{
			"status":        statusWord(snap.RPCReachable),
			"rpc_reachable": snap.RPCReachable,
		}
		if !snap.RPCCheckedAt.IsZero() {
			body["rpc_checked_at"] = snap.RPCCheckedAt.UTC().Format(time.RFC3339)
		}
		if !snap.LastEventAt.IsZero() {
			body["last_event_at"] = snap.LastEventAt.UTC().Format(time.RFC3339)
		}
		if extraHealth != nil {
			for k, v := range extraHealth() {
				body[k] = v
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	})
	mux.Handle("/metrics", promhttp.HandlerFor(b.registry, promhttp.HandlerOpts{}))
}

func statusWord(ok bool) string {
	if ok {
		return "ok"
	}
	return "degraded"
}
