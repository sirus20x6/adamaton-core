# audit-monitor

`audit-monitor` is the v1.0 read-only daemon for the on-chain Audit contract.
It subscribes to `OutcomePosted`, `OutcomeChallenged`, and
`OutcomeFinalizedChallenged` events, accumulates an in-memory snapshot of
observed outcomes, and exposes a small HTTP surface for operators and
Prometheus scrapes. The daemon never sends transactions; state is in-memory
only and resets on restart.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config` | (none) | Path to optional YAML config; flags override file values. |
| `--rpc` | (required) | RPC URL (HTTP or WS — WS recommended for live subscriptions). |
| `--chain-id` | (required) | Expected chain ID; verified at dial time. |
| `--audit-address` | (required) | Audit contract address (`0x` + 40 hex). |
| `--ledger-address` | (none) | Ledger contract address; logged only, informational. |
| `--federation-address` | (none) | Federation contract address; logged only. |
| `--registry-address` | (none) | Registry contract address; logged only. |
| `--http-addr` | `127.0.0.1:9275` | HTTP listen address for `/health`, `/outcomes`, `/metrics`. |
| `--health-poll-interval` | `30s` | How often `HealthCheck` runs to refresh `/health`. |
| `--from-block` | `0` | If `>0`, replay Audit events from this block via `FilterLogs` before subscribing. Use after a daemon restart to bootstrap recent state. Backfill works over HTTP too — the WS requirement is Watch-only. |

## Example

```
audit-monitor \
  --rpc ws://anvil.local:8545 \
  --chain-id 31337 \
  --audit-address 0xC0Ffee0000000000000000000000000000000001 \
  --http-addr 127.0.0.1:9275
```

YAML alternative (flags still win when both are present):

```yaml
rpc: ws://anvil.local:8545
chain_id: 31337
audit_address: 0xC0Ffee0000000000000000000000000000000001
http_addr: 127.0.0.1:9275
health_poll_interval: 30s
```

## systemd unit

```
[Unit]
Description=Adamaton audit-monitor
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=adamaton
ExecStart=/usr/local/bin/audit-monitor --config /etc/adamaton/audit-monitor.yaml
Restart=on-failure
RestartSec=5s
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

## HTTP endpoints

- `GET /health` — `200 {"status":"ok",...}` when the last RPC poll succeeded, `503 {"status":"degraded",...}` otherwise.
- `GET /outcomes` — JSON array of currently-observed `Outcome` records (job id, worker, pass, similarity, posted/challenged/finalized timestamps + tx hashes).
- `GET /metrics` — Prometheus exposition: `adamaton_audit_outcomes_total{pass=}`, `adamaton_audit_challenges_total`, `adamaton_audit_finalized_challenged_total`, `adamaton_audit_outcomes_pending`, `adamaton_audit_seconds_since_last_outcome`.
