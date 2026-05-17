// Package federationmonitor is the v1.0 observability daemon for the
// on-chain Federation contract. It subscribes to the ten primary
// Federation events — CreditExtended, CreditPolicySet, CreditRepaid,
// DonationCredited, RepUpdated, IdentityBurnTriggered, PoolRegistered,
// PoolJoined, PoolLeft, GenesisBootstrapped — maintains an in-memory
// snapshot of credit lines, credit policies, per-node reputation, and
// pool membership; exposes Prometheus metrics + HTTP endpoints for
// /health, /credit_lines, /credit_policies, /reputations, /pools, and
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
//     replay history. Operators can re-bootstrap recent state by
//     calling Monitor.BackfillFrom(ctx, fromBlock) BEFORE Start; this
//     replays the same events through the live handler path via
//     FilterLogs. Backfill works over plain HTTP — the WS requirement
//     is Watch-only.
//   - Wei amounts surface in Prometheus counters as float64. Per-event
//     deltas and aggregate sums above 2^53 wei (~9.0 * 10^6 ETH) lose
//     precision. v1.0 stake / credit values are well under that
//     boundary; operators auditing exact totals should query the chain
//     directly via `cast call federation.<...>`.
//   - CreditLine totals are observed-cumulative (sum of CreditExtended
//     and CreditRepaid amounts seen since the monitor started or since
//     the BackfillFrom origin block). They are NOT the authoritative
//     on-chain outstanding balance — re-bootstrap or query the contract
//     directly for that.
//   - Pool membership is reconstructed from PoolJoined / PoolLeft events.
//     Members lists are kept in insertion order; a Leave removes the
//     first matching member entry. Operators querying the canonical
//     member set should use `cast call federation.poolOf(node)` or
//     iterate the on-chain pool struct.
//
// The package depends on github.com/prometheus/client_golang for metrics
// — which is already a core dep — and embeds the shared base from
// p2p/eth/eventindexer so callers can serve the registry it creates via
// promhttp.
package federationmonitor
