package auditmonitor

import (
	"encoding/json"
	"net/http"
)

// RegisterRoutes wires the Monitor's HTTP surfaces onto mux:
//
//	GET /health    — 200 with a one-line JSON status if the RPC was
//	                 reachable on the last HealthCheck; 503 otherwise.
//	GET /outcomes  — JSON array of all observed Outcome snapshots.
//	GET /metrics   — Prometheus exposition format (via promhttp).
//
// Caller may further wrap the mux for auth / TLS / etc.
func (m *Monitor) RegisterRoutes(mux *http.ServeMux) {
	m.base.RegisterMetricsAndHealth(mux, m.healthExtras)
	mux.HandleFunc("/outcomes", m.handleOutcomes)
}

func (m *Monitor) handleOutcomes(w http.ResponseWriter, r *http.Request) {
	outcomes := m.Outcomes()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(outcomes)
}

// healthExtras returns auditmonitor-specific fields merged into the
// base's /health JSON body.
func (m *Monitor) healthExtras() map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return map[string]any{"outcomes_count": len(m.outcomes)}
}
