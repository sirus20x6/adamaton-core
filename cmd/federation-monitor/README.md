# federation-monitor

`federation-monitor` is the v1.0 read-only daemon for the on-chain Federation
contract. It subscribes to `CreditExtended`, `CreditRepaid`,
`DonationCredited`, `RepUpdated`, `IdentityBurned`, `PoolRegistered`,
`PoolJoined`, and `PoolLeft` events, accumulates an in-memory snapshot of
observed credit lines, credit policies, reputations, and pools, and exposes
a small HTTP surface for operators and Prometheus scrapes. The daemon never
sends transactions; state is in-memory only and resets on restart.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config` | (none) | Path to optional YAML config; flags override file values. |
| `--rpc` | (required) | RPC URL (HTTP or WS — WS recommended for live subscriptions). |
| `--chain-id` | (required) | Expected chain ID; verified at dial time. |
| `--federation-address` | (required) | Federation contract address (`0x` + 40 hex). |
| `--audit-address` | (none) | Audit contract address; logged only, informational. |
| `--ledger-address` | (none) | Ledger contract address; logged only, informational. |
| `--registry-address` | (none) | Registry contract address; logged only. |
| `--http-addr` | `127.0.0.1:9276` | HTTP listen address for `/health`, `/credit_lines`, `/credit_policies`, `/reputations`, `/pools`, `/metrics`. |
| `--health-poll-interval` | `30s` | How often `HealthCheck` runs to refresh `/health`. |
| `--from-block` | `0` | If `>0`, replay Federation events from this block via `FilterLogs` before subscribing. Use after a daemon restart to bootstrap recent state. Backfill works over HTTP too — the WS requirement is Watch-only. |

## Example

```
federation-monitor \
  --rpc ws://anvil.local:8545 \
  --chain-id 31337 \
  --federation-address 0xC0Ffee0000000000000000000000000000000002 \
  --http-addr 127.0.0.1:9276
```

YAML alternative (flags still win when both are present):

```yaml
rpc: ws://anvil.local:8545
chain_id: 31337
federation_address: 0xC0Ffee0000000000000000000000000000000002
http_addr: 127.0.0.1:9276
health_poll_interval: 30s
```

## systemd unit

```
[Unit]
Description=Adamaton federation-monitor
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=adamaton
ExecStart=/usr/local/bin/federation-monitor --config /etc/adamaton/federation-monitor.yaml
Restart=on-failure
RestartSec=5s
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

## HTTP endpoints

- `GET /health` — `200 {"status":"ok",...}` when the last RPC poll succeeded, `503 {"status":"degraded",...}` otherwise.
- `GET /credit_lines` — JSON array of credit-line records (`creditor`, `debtor`, `extended_wei`, `repaid_wei`, `last_event_at`, `last_event_block`, `last_event_tx`). Outstanding = `extended_wei - repaid_wei`, computed client-side.
- `GET /credit_policies` — JSON array of credit policies per creditor (`creditor`, `per_node_max_wei`, `total_exposure_wei`, `set_at`, `set_block`, `set_tx`).
- `GET /reputations` — JSON array of reputation records per node (`node`, `earned_score`, `default_count`, `donations_total_wei`, `burned`, `burned_at`, `burned_tx`, `last_event_at`, `last_event_block`).
- `GET /pools` — JSON array of pool records (`pool_id`, `operator`, `tax_bps`, `members`, `member_count`, `registered_at`, `registered_tx`).
- `GET /metrics` — Prometheus exposition, including:
  - `adamaton_federation_credit_extended_wei_total`
  - `adamaton_federation_credit_repaid_wei_total`
  - `adamaton_federation_donations_credited_wei_total`
  - `adamaton_federation_reputation_updates_total`
  - `adamaton_federation_identity_burns_total`
  - `adamaton_federation_pool_registrations_total`
  - `adamaton_federation_pool_joins_total`
  - `adamaton_federation_pool_leaves_total`
  - `adamaton_federation_seconds_since_last_event`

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
   Federation contract, or the daemon's last-known head before the restart
   (record this in your deploy log).
2. Restart with `--from-block <N>`. The daemon calls `BackfillFrom(N)`
   (via `FilterLogs`), populating the in-memory snapshot, then begins
   live subscription from the chain head as normal.
3. Confirm via `curl /credit_lines | jq 'length'` etc. that the snapshot
   matches the expected event count.

Backfill is range-tolerant — calling it twice with overlapping ranges is
idempotent at the snapshot layer (event records are keyed by their
log-uniqueness fields). Prometheus counters, however, are not idempotent
across backfills; resetting the daemon clears the counters and a
subsequent backfill will replay them from zero.

## Sample curl invocations

```bash
# Replace $MON with the daemon's host:port (default 127.0.0.1:9276).

# Liveness
curl -fsS "http://$MON/health" | jq .

# Top creditors by extended-wei (wei amounts are decimal strings; tonumber
# is fine at v1.0 scale where balances stay under ~9M ETH).
curl -fsS "http://$MON/credit_lines" \
  | jq 'sort_by(-(.extended_wei | tonumber)) | .[:10]'

# Per-creditor credit policy table
curl -fsS "http://$MON/credit_policies" | jq .

# Reputation table; show burned nodes only
curl -fsS "http://$MON/reputations" \
  | jq '.[] | select(.burned == true)'

# Pool roster
curl -fsS "http://$MON/pools" | jq .

# Prometheus exposition, federation metrics only
curl -fsS "http://$MON/metrics" \
  | grep -E '^adamaton_federation_(credit_extended_wei_total|credit_repaid_wei_total|donations_credited_wei_total|reputation_updates_total|identity_burns_total|pool_registrations_total|pool_joins_total|pool_leaves_total|seconds_since_last_event)'
```
