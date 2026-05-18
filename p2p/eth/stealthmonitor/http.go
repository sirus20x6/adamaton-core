package stealthmonitor

import (
	"encoding/json"
	"net/http"
)

// RegisterRoutes wires the Monitor's HTTP surfaces onto mux:
//
//	GET /health         — base /health JSON with announcements_count
//	                       + announcements_total + announcer_address
//	                       extras.
//	GET /announcements  — JSON array of retained announcements (the
//	                       ring buffer, oldest first; capped at the
//	                       Monitor's ringCap).
//	GET /metrics        — Prometheus exposition.
//
// The /announcements payload is the same JSON shape that
// cmd/adamaton-wallet stealth scan consumes via --input, so a worker
// can pipe one into the other without translation.
func (m *Monitor) RegisterRoutes(mux *http.ServeMux) {
	m.base.RegisterMetricsAndHealth(mux, m.healthExtras)
	mux.HandleFunc("/announcements", m.handleAnnouncements)
}

func (m *Monitor) healthExtras() map[string]any {
	m.mu.RLock()
	ring := len(m.ring)
	total := m.totalObserved
	m.mu.RUnlock()
	return map[string]any{
		"announcements_count": ring,
		"announcements_total": total,
		"announcer_address":   m.announcerAddr.Hex(),
	}
}

func (m *Monitor) handleAnnouncements(w http.ResponseWriter, r *http.Request) {
	out := m.Announcements()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}
