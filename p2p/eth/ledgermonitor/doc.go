// Package ledgermonitor is the v1.0 observability daemon for the on-chain
// Ledger contract. It subscribes to StakeDeposited, StakeWithdrawn,
// StakeLocked, JobSettled, and JobSlashed events; maintains an in-memory
// snapshot of observed stake balances and job lifecycle events; exposes
// Prometheus metrics + HTTP endpoints for /health, /stakes, /jobs, and
// /metrics.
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
//     same StakeDeposited / StakeWithdrawn / StakeLocked / JobSettled /
//     JobSlashed events through the live handler path via FilterLogs.
//     Backfill works over plain HTTP — the WS requirement is Watch-only.
//   - Wei amounts surface in Prometheus counters as float64. Per-event
//     deltas and aggregate sums above 2^53 wei (~9.0 * 10^6 ETH) lose
//     precision. v1.0 stakes are <100 ETH, comfortably under the
//     boundary; operators auditing exact balances should query
//     `cast call ledger.stake(node)` on-chain.
//   - The Ledger.JobSlashed event carries the per-event slashed delta
//     but not the cumulative insurance-reserve total. The monitor
//     therefore omits an insurance_reserve gauge; the canonical source
//     for that figure is `cast call ledger.insuranceReserve()`.
//
// The package depends on github.com/prometheus/client_golang for metrics
// — which is already a core dep — and exposes the registry it creates
// so callers can serve it via promhttp.
package ledgermonitor
