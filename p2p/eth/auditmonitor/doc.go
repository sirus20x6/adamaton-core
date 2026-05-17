// Package auditmonitor is the v1.0 observability daemon for the on-chain
// Audit contract. It subscribes to OutcomePosted, OutcomeChallenged, and
// OutcomeFinalizedChallenged events; maintains an in-memory snapshot of
// observed outcomes; exposes Prometheus metrics + HTTP endpoints for
// /health, /outcomes, and /metrics.
//
// v1.0 caveats:
//   - The monitor is read-only. It never sends chain transactions.
//   - **WebSocket RPC required.** The abigen-generated Watch* helpers
//     ride on go-ethereum's eth_subscribe transport, which is not
//     supported on plain-HTTP endpoints — Start returns "notifications
//     not supported" against http://. Use a ws://, wss://, or
//     unix-socket RPC URL when constructing the eth.Client passed to
//     New(). Anvil serves WebSocket on the same port as HTTP, so for
//     local dev just swap the URL scheme.
//   - State is in-memory only — if the daemon restarts, it loses the
//     replay history. Operators can re-bootstrap recent state by calling
//     Monitor.BackfillFrom(ctx, fromBlock) BEFORE Start; this replays the
//     same OutcomePosted / OutcomeChallenged / OutcomeFinalizedChallenged
//     events through the live handler path via FilterLogs. Backfill works
//     over plain HTTP — the WS requirement is Watch-only.
//   - The Audit contract's finalize() call path is dormant in v1.0
//     (Ledger never receives lockForJob on-chain, so settleJob would
//     revert). The monitor therefore tracks OutcomeChallenged and the
//     dispute window as informational signals; "finalize bot"-style
//     automation lands in v1.1.
//
// The package depends on github.com/prometheus/client_golang for metrics
// — which is already a core dep — and exposes the registry it creates
// so cmd/audit-monitor can serve it via promhttp.
package auditmonitor
