package auditmonitor

import (
	"encoding/json"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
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
	mux.HandleFunc("/health", m.handleHealth)
	mux.HandleFunc("/outcomes", m.handleOutcomes)
	mux.Handle("/metrics", promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{}))
}

func (m *Monitor) handleHealth(w http.ResponseWriter, r *http.Request) {
	m.mu.RLock()
	reachable := m.rpcReachable
	lastChecked := m.rpcCheckedAt
	lastEvent := m.lastEventAt
	m.mu.RUnlock()

	status := http.StatusOK
	if !reachable {
		status = http.StatusServiceUnavailable
	}

	body := struct {
		Status        string `json:"status"`
		RPCReachable  bool   `json:"rpc_reachable"`
		RPCCheckedAt  string `json:"rpc_checked_at,omitempty"`
		LastEventAt   string `json:"last_event_at,omitempty"`
		OutcomesCount int    `json:"outcomes_count"`
	}{
		Status:        statusWord(reachable),
		RPCReachable:  reachable,
		OutcomesCount: m.outcomeCount(),
	}
	if !lastChecked.IsZero() {
		body.RPCCheckedAt = lastChecked.UTC().Format("2006-01-02T15:04:05Z")
	}
	if !lastEvent.IsZero() {
		body.LastEventAt = lastEvent.UTC().Format("2006-01-02T15:04:05Z")
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (m *Monitor) handleOutcomes(w http.ResponseWriter, r *http.Request) {
	outcomes := m.Outcomes()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(outcomes)
}

func (m *Monitor) outcomeCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.outcomes)
}

func statusWord(ok bool) string {
	if ok {
		return "ok"
	}
	return "degraded"
}
