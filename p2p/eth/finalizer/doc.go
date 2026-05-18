// Package finalizer is the v1.1 finalize-bot — the permissionless daemon
// that calls Audit.finalize(bytes32) once a posted outcome's 24h dispute
// window has elapsed. Anyone can call finalize, but in practice nothing
// calls it in v1.0, so outcomes accumulate forever. This package fixes
// that.
//
// # What it does
//
// On Start the daemon:
//
//  1. Reads Audit.DISPUTE_WINDOW once and caches it (or honours
//     Config.DisputeWindowOverride for tests).
//  2. Optionally backfills OutcomePosted / OutcomeChallenged events from
//     Config.BackfillFromBlock via FilterLogs (HTTP is fine for backfill).
//  3. Subscribes to OutcomePosted and OutcomeChallenged via the abigen
//     Watch* helpers — these require a WebSocket RPC endpoint (eth_subscribe).
//
// On each OutcomePosted, the finalizer reads Audit.outcomes(jobID) to
// pin down the exact on-chain finalizesAt timestamp (the event payload
// itself doesn't carry it). The pending-deadlines map keeps one entry
// per observed outcome.
//
// Run() loops Tick() at Config.TickInterval. Each Tick scans the pending
// map and, for every entry whose finalizesAt is in the past:
//
//   - First checks Audit.finalized(jobID) on-chain; if true (someone
//     else got there first, or a previous Tick succeeded), drops the
//     entry and counts a result="already_finalized" attempt.
//   - Otherwise submits a finalize(jobID) transaction. On success the
//     entry is dropped. On a WindowOpen revert (clock skew) the entry
//     stays put and is retried next tick. On AlreadyFinalized or
//     UnknownJob the entry is dropped.
//
// # WebSocket requirement
//
// Same caveat as the auditmonitor: the abigen Watch* helpers use
// eth_subscribe under the hood, which is not supported on plain-HTTP
// endpoints. Configure cfg.Client with a ws:// or wss:// URL for live
// subscription. BackfillFrom works over plain HTTP via FilterLogs.
//
// # Stateless restarts
//
// The bot keeps no on-disk state. After a restart, replay the recent
// history with Config.BackfillFromBlock = (currentHead - 24h-of-blocks)
// so any pending outcomes are re-armed. Already-finalized outcomes are
// detected on the next Tick via the Audit.finalized() pre-flight check
// and skipped without sending a transaction.
//
// # v1.0 → v1.1 prerequisite
//
// This bot is only useful when on-chain Ledger.lockForJob calls are
// actually happening — i.e. when the orchestrator has been wired through
// eth.LedgerEngine. In Phase 8.0 we ship the bot ahead of that wiring;
// Phase 8.1 turns on orchestrator → eth.LedgerEngine and the bot starts
// pulling real settlements through to completion. Running the bot
// against a v1.0 chain is safe but a no-op: there will be no
// OutcomePosted events because postOutcome requires the verifier
// quorum which v1.0 orchestrators never trigger on-chain.
//
// # Metrics
//
// All counters and gauges live under the adamaton_finalizer_* namespace;
// see finalizer.go for the registration list. /health includes
// pending_count and outcomes_observed so operators can sanity-check
// progress without scraping Prometheus.
package finalizer
