# finalize-bot

`finalize-bot` is the v1.1 permissionless finalize daemon for the on-chain
Audit contract. It subscribes to `OutcomePosted` and `OutcomeChallenged`
events, tracks each outcome's `finalizesAt` deadline, and submits a
`finalize(jobID)` transaction once the dispute window closes. The bot is
permissionless — anyone may call `finalize` — but operators are encouraged
to run their own instance so the network has at least one daemon driving
outcomes through to settlement.

The bot is **stateless across restarts**. Use `--from-block` after a
restart to replay the recent event history through the same handler path
via `FilterLogs`; already-finalized outcomes are detected on the next
`Tick` via an on-chain `Audit.finalized()` pre-flight check and skipped
without sending a transaction.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--rpc` | (required) | RPC URL. Must be `ws://` or `wss://` for live subscription — the abigen Watch helpers use `eth_subscribe`. |
| `--chain-id` | (required) | Expected chain ID; verified at dial time. |
| `--audit-address` | (required) | Audit contract address (`0x` + 40 hex). |
| `--ledger-address` | (none) | Ledger contract address. Logged at startup; required if you also want to scrape Ledger state from another tool. |
| `--federation-address` | (none) | Federation contract address (informational, logged only). |
| `--registry-address` | (none) | Registry contract address (informational, logged only). |
| `--key-file` | (none) | Path to a file with a 0x-prefixed hex private key. Exactly one of `--key-file` or `--key-env` is required. |
| `--key-env` | (none) | Env var name containing the 0x-prefixed hex private key. |
| `--http-addr` | `127.0.0.1:9278` | HTTP listen address for `/health`, `/pending`, `/metrics`. |
| `--tick-interval` | `60s` | How often the finalizer scans pending deadlines. |
| `--health-poll-interval` | `30s` | How often `HealthCheck` runs to refresh `/health`. |
| `--from-block` | `0` | If `>0`, replay events from this block via `FilterLogs` before subscribing. Use after a restart to bootstrap recent state. |

The signing key must have ETH for gas — every successful `finalize` costs
~120k gas. Account selection is permissionless; you can use a dedicated
hot wallet that you fund from a colder reserve.

## Example

```
finalize-bot \
  --rpc ws://anvil.local:8545 \
  --chain-id 31337 \
  --audit-address 0xC0Ffee0000000000000000000000000000000001 \
  --key-env FINALIZE_BOT_KEY \
  --http-addr 127.0.0.1:9278 \
  --tick-interval 60s
```

## systemd unit

```
[Unit]
Description=Adamaton finalize-bot
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=adamaton
Environment=FINALIZE_BOT_KEY=0x...
ExecStart=/usr/local/bin/finalize-bot \
  --rpc ws://localhost:8545 \
  --chain-id 1 \
  --audit-address 0xC0Ffee0000000000000000000000000000000001 \
  --key-env FINALIZE_BOT_KEY
Restart=on-failure
RestartSec=5s
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

For systems where you don't want the key in an env var, switch to
`--key-file /etc/adamaton/finalize-bot.key` and put it in a 0600 file
owned by the `adamaton` user.

## HTTP endpoints

- `GET /health` — `200 {"status":"ok",...}` when the last RPC poll succeeded, `503 {"status":"degraded",...}` otherwise. JSON body includes:
  - `rpc_reachable` — boolean from the last `HealthCheck`.
  - `rpc_checked_at` — RFC3339-Z timestamp of last `HealthCheck`.
  - `last_event_at` — RFC3339-Z timestamp of the most recent event observed.
  - `pending_count` — current size of the pending deadlines map.
  - `outcomes_observed` — total `OutcomePosted` events the bot has seen.

- `GET /pending` — JSON array of pending jobs. Each entry:
  ```json
  {
    "job_id": "ab12... (hex32 no 0x)",
    "worker": "0x...",
    "pass": true,
    "posted_at": "2026-05-17T12:34:56Z",
    "finalizes_at": "2026-05-18T12:34:56Z",
    "challenged": false,
    "posted_block": 12345
  }
  ```

- `GET /metrics` — Prometheus exposition:
  - `adamaton_finalizer_outcomes_observed_total` — counter of `OutcomePosted` events seen.
  - `adamaton_finalizer_attempts_total{result=}` — counter of finalize attempts, labeled `success | already_finalized | window_open | other_revert | rpc_error`.
  - `adamaton_finalizer_pending` — gauge of currently-pending deadlines.
  - `adamaton_finalizer_seconds_since_last_tick` — gauge from the eventindexer base (seconds since the last observed event; -1 until first event).
  - `adamaton_finalizer_rpc_reachable` — gauge (1 = up, 0 = down).

## Failure modes

| Revert | Bot response |
| --- | --- |
| `WindowOpen` | Not an error. Entry stays pending; retried next tick. |
| `AlreadyFinalized` | Entry dropped from pending; counted as `result="already_finalized"`. |
| `UnknownJob` | Entry dropped from pending; counted as `result="other_revert"`. Logged at warn — usually a chain reorg or wrong Audit address. |
| RPC / network errors | Entry stays pending; retried next tick. Counted as `result="rpc_error"`. |
