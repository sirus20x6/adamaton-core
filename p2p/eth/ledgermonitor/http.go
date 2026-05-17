package ledgermonitor

import (
	"encoding/json"
	"net/http"
)

// RegisterRoutes wires the Monitor's HTTP surfaces onto mux:
//
//	GET /health    — 200 with a one-line JSON status if the RPC was
//	                 reachable on the last HealthCheck; 503 otherwise.
//	GET /stakes    — JSON array of all observed per-node stake snapshots.
//	GET /jobs      — JSON array of all observed job-lifecycle snapshots
//	                 (lock + settle + slash).
//	GET /metrics   — Prometheus exposition format (via promhttp).
//
// /health and /metrics are served by eventindexer.Base; this Monitor
// adds /stakes and /jobs on top. Caller may further wrap the mux for
// auth / TLS / etc.
func (m *Monitor) RegisterRoutes(mux *http.ServeMux) {
	m.base.RegisterMetricsAndHealth(mux, m.healthExtras)
	mux.HandleFunc("/stakes", m.handleStakes)
	mux.HandleFunc("/jobs", m.handleJobs)
}

// healthExtras supplies the monitor-specific counts that eventindexer.Base
// merges into the /health JSON body.
func (m *Monitor) healthExtras() map[string]any {
	m.mu.RLock()
	stakesCount := len(m.stakes)
	jobsCount := len(m.jobs)
	m.mu.RUnlock()
	return map[string]any{
		"stakes_count": stakesCount,
		"jobs_count":   jobsCount,
	}
}

func (m *Monitor) handleStakes(w http.ResponseWriter, r *http.Request) {
	stakes := m.Stakes()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(stakes)
}

func (m *Monitor) handleJobs(w http.ResponseWriter, r *http.Request) {
	jobs := m.Jobs()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(jobs)
}
