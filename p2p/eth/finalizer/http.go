package finalizer

import (
	"encoding/json"
	"net/http"
)

// RegisterRoutes wires the finalizer's HTTP surfaces onto mux:
//
//	GET /health   — 200 with a one-line JSON status if the RPC was reachable
//	                on the last HealthCheck; 503 otherwise. Includes
//	                pending_count and outcomes_observed extras.
//	GET /pending  — JSON array of PendingJob (jobs awaiting finalization).
//	GET /metrics  — Prometheus exposition format (via promhttp).
//
// Caller may further wrap the mux for auth / TLS / etc.
func (f *Finalizer) RegisterRoutes(mux *http.ServeMux) {
	f.base.RegisterMetricsAndHealth(mux, f.healthExtras)
	mux.HandleFunc("/pending", f.handlePending)
}

func (f *Finalizer) handlePending(w http.ResponseWriter, r *http.Request) {
	pending := f.Pending()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(pending)
}

// healthExtras returns finalizer-specific fields merged into the
// base's /health JSON body.
func (f *Finalizer) healthExtras() map[string]any {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return map[string]any{
		"pending_count":     len(f.pending),
		"outcomes_observed": len(f.pending) + len(f.finalized),
	}
}
