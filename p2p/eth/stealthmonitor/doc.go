// Package stealthmonitor subscribes to a deployed StealthAnnouncer
// contract's Announce events and exposes them over HTTP for worker
// scanners + frontend observability.
//
// The monitor is intentionally minimal:
//
//   - It stores a bounded list of the most recent N announcements
//     in memory (default 1000). Older announcements are dropped
//     once the ring fills; persistent indexing belongs in a future
//     postgres-backed monitor that's not in v1.x scope.
//   - It serves /announcements (JSON), /health (with
//     announcements_count + announcements_total extras), /metrics
//     (Prometheus).
//   - It performs an optional one-shot backfill via FilterLogs on
//     startup, mirroring the audit / federation / ledger monitors;
//     after backfill the live WS subscription takes over.
//
// Workers consume /announcements through the Caddy
// /network-api/stealth/* proxy and run client-side scan with their
// viewing key (see core/p2p/stealth + cmd/adamaton-wallet stealth
// scan). The monitor itself never sees a viewing key — it's purely
// a public mirror of the Announce log stream.
//
// Memory accounting: each Announcement is ~250 bytes including
// hex-formatted fields. 1000 announcements is ~250 KB, plus
// goroutines + base. The ring buffer prevents unbounded growth on a
// busy network.
//
// See contracts/docs/ADR-002-stealth-addresses.md for the full
// architectural picture.
package stealthmonitor
