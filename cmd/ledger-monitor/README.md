# ledger-monitor

`ledger-monitor` is the v1.0 read-only daemon for the on-chain Ledger
contract. It subscribes to `StakeDeposited`, `StakeWithdrawn`,
`StakeLocked`, `JobSettled`, and `JobSlashed` events, accumulates an
in-memory snapshot of observed per-node stake aggregates and per-jobId
lifecycle entries, and exposes a small HTTP surface for operators and
Prometheus scrapes. The daemon never sends transactions; state is
in-memory only and resets on restart.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config` | (none) | Path to optional YAML config; flags override file values. |
| `--rpc` | (required) | RPC URL (HTTP or WS — WS recommended for live subscriptions). |
| `--chain-id` | (required) | Expected chain ID; verified at dial time. |
| `--ledger-address` | (required) | Ledger contract address (`0x` + 40 hex). |
| `--audit-address` | (none) | Audit contract address; logged only, informational. |
| `--federation-address` | (none) | Federation contract address; logged only, informational. |
| `--registry-address` | (none) | Registry contract address; logged only. |
| `--http-addr` | `127.0.0.1:9277` | HTTP listen address for `/health`, `/stakes`, `/jobs`, `/metrics`. |
| `--health-poll-interval` | `30s` | How often `HealthCheck` runs to refresh `/health`. |
| `--from-block` | `0` | If `>0`, replay Ledger events from this block via `FilterLogs` before subscribing. Use after a daemon restart to bootstrap recent state. Backfill works over HTTP too — the WS requirement is Watch-only. |

## Example

```
ledger-monitor \
  --rpc ws://anvil.local:8545 \
  --chain-id 31337 \
  --ledger-address 0xC0Ffee0000000000000000000000000000000001 \
  --http-addr 127.0.0.1:9277
```

YAML alternative (flags still win when both are present):

```yaml
rpc: ws://anvil.local:8545
chain_id: 31337
ledger_address: 0xC0Ffee0000000000000000000000000000000001
http_addr: 127.0.0.1:9277
health_poll_interval: 30s
```

## systemd unit

```
[Unit]
Description=Adamaton ledger-monitor
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=adamaton
ExecStart=/usr/local/bin/ledger-monitor --config /etc/adamaton/ledger-monitor.yaml
Restart=on-failure
RestartSec=5s
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

## HTTP endpoints

- `GET /health` — `200 {"status":"ok",...}` when the last RPC poll succeeded, `503 {"status":"degraded",...}` otherwise. Body includes `stakes_count` and `jobs_count` summary fields.
- `GET /stakes` — JSON array of per-node stake snapshots. Each record:
  - `node` — 0x-prefixed lowercase hex address.
  - `deposited_wei` — cumulative deposited wei, decimal string.
  - `withdrawn_wei` — cumulative withdrawn wei, decimal string.
  - `last_event_at` — wall-clock timestamp of the most recent stake event.
  - `last_event_block` — block number of the most recent stake event.
  - `last_event_tx` — transaction hash of the most recent stake event.
- `GET /jobs` — JSON array of per-jobId lifecycle records. Each record always carries `job_id` (bytes32 hex without `0x`) plus three event-section flags:
  - `locked` flag (set by `StakeLocked`): `worker`, `publisher`, `stake_wei`, `gross_wei`, `locked_at`, `locked_block`, `locked_tx`.
  - `settled` flag (set by `JobSettled`): `paid_wei`, `network_tax_wei`, `pool_tax_wei`, `settled_at`, `settled_block`, `settled_tx` (and refreshes `worker`).
  - `slashed` flag (set by `JobSlashed`): `slashed_stake_wei`, `slash_fraction_bps`, `slashed_at`, `slashed_block`, `slashed_tx`.
- `GET /metrics` — Prometheus exposition, including:
  - `adamaton_ledger_stake_deposited_wei_total`
  - `adamaton_ledger_stake_withdrawn_wei_total`
  - `adamaton_ledger_jobs_settled_total`
  - `adamaton_ledger_jobs_slashed_total`
  - `adamaton_ledger_jobs_locked_total`
  - `adamaton_ledger_seconds_since_last_event`

## WS-RPC requirement

Live event subscription requires a WebSocket-capable RPC endpoint
(`ws://` or `wss://`). HTTP-only RPCs work for `--from-block` backfill
(which uses `eth_getLogs`) but not for the `Watch*` subscriptions the
monitor opens at `Start` time. If you point `--rpc` at an HTTP URL,
`Start` returns an error and the daemon exits with code 3.

## Backfill workflow

After a daemon restart, in-memory state is empty. To re-hydrate recent
state from chain:

1. Find a sensible starting block — typically the deploy block of the
   Ledger contract, or the daemon's last-known head before the restart
   (record this in your deploy log).
2. Restart with `--from-block <N>`. The daemon calls `BackfillFrom(N)`
   (via `FilterLogs`), populating the in-memory snapshot, then begins
   live subscription from the chain head as normal.
3. Confirm via `curl /stakes | jq 'length'` etc. that the snapshot
   matches the expected event count.

Backfill is range-tolerant — calling it twice with overlapping ranges is
idempotent at the snapshot layer (event records are keyed by their
log-uniqueness fields). Prometheus counters, however, are not idempotent
across backfills; resetting the daemon clears the counters and a
subsequent backfill will replay them from zero.

## Sample curl invocations

```bash
# Replace $MON with the daemon's host:port (default 127.0.0.1:9277).

# Liveness
curl -fsS "http://$MON/health" | jq .

# Top stakers by deposited-wei (wei amounts are decimal strings; tonumber
# is fine at v1.0 scale where balances stay under ~9M ETH).
curl -fsS "http://$MON/stakes" \
  | jq 'sort_by(-(.deposited_wei | tonumber)) | .[:10]'

# All currently-known jobs
curl -fsS "http://$MON/jobs" | jq .

# Jobs that have been slashed
curl -fsS "http://$MON/jobs" \
  | jq '.[] | select(.slashed == true)'

# Jobs that are locked but not yet settled or slashed
curl -fsS "http://$MON/jobs" \
  | jq '.[] | select(.locked == true and .settled == false and .slashed == false)'

# Prometheus exposition, ledger metrics only
curl -fsS "http://$MON/metrics" \
  | grep -E '^adamaton_ledger_(stake_deposited_wei_total|stake_withdrawn_wei_total|jobs_settled_total|jobs_slashed_total|jobs_locked_total|seconds_since_last_event)'
```
