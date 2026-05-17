package federationmonitor

import (
	"encoding/json"
	"net/http"
)

// RegisterRoutes wires the Monitor's HTTP surfaces onto mux:
//
//	GET /health           — 200 with a one-line JSON status if the RPC was
//	                        reachable on the last HealthCheck; 503 otherwise.
//	                        Body adds credit_lines_count, reputations_count,
//	                        and pools_count alongside the base fields.
//	GET /credit_lines     — JSON array of all observed CreditLine totals.
//	GET /credit_policies  — JSON array of the latest CreditPolicy per creditor.
//	GET /reputations      — JSON array of per-node ReputationSnapshot.
//	GET /pools            — JSON array of Pool state (operator, tax, members).
//	GET /metrics          — Prometheus exposition format (via promhttp).
//
// Caller may further wrap the mux for auth / TLS / etc.
func (m *Monitor) RegisterRoutes(mux *http.ServeMux) {
	m.base.RegisterMetricsAndHealth(mux, m.healthExtras)
	mux.HandleFunc("/credit_lines", m.handleCreditLines)
	mux.HandleFunc("/credit_policies", m.handleCreditPolicies)
	mux.HandleFunc("/reputations", m.handleReputations)
	mux.HandleFunc("/pools", m.handlePools)
}

// healthExtras is passed to the base /health handler so its JSON body
// includes monitor-specific counts.
func (m *Monitor) healthExtras() map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return map[string]any{
		"credit_lines_count":    len(m.creditLines),
		"credit_policies_count": len(m.policies),
		"reputations_count":     len(m.reps),
		"pools_count":           len(m.pools),
	}
}

func (m *Monitor) handleCreditLines(w http.ResponseWriter, r *http.Request) {
	out := m.CreditLines()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (m *Monitor) handleCreditPolicies(w http.ResponseWriter, r *http.Request) {
	out := m.CreditPolicies()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (m *Monitor) handleReputations(w http.ResponseWriter, r *http.Request) {
	out := m.Reputations()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (m *Monitor) handlePools(w http.ResponseWriter, r *http.Request) {
	out := m.Pools()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}
