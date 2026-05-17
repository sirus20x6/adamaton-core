// Package eventindexer factors out the lifecycle, error channel, RPC
// health check, and subscription goroutine plumbing shared by the v1.0
// observability monitors (auditmonitor, ledgermonitor, federationmonitor).
//
// Concrete monitors embed *Base, add their own state + Prometheus
// metrics, and delegate Start / Stop / HealthCheck / Errors / Registry
// to the base. SubscribeLoop is a generic helper that wires each
// abigen-generated Watch* subscription into the base's wg and error
// channel.
//
// The package is intentionally narrow:
//   - It does NOT know which contract events to subscribe to — that
//     is per-monitor.
//   - It does NOT define a domain metric registry — each monitor
//     registers its own counters/gauges on the registry the base owns.
//   - It does NOT speak HTTP beyond the shared /health and /metrics
//     handlers, which can be augmented with monitor-specific endpoints.
//
// v1.0 monitors only watch live events. Backfill via FilterLogs is
// implemented per-monitor because each contract has a different event
// set; the base does not abstract it.
package eventindexer
