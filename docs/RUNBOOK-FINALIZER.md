# Runbook — Adamaton p2p finalize bot (v1.0 / Phase 8.0)

The finalize bot closes the loop on the on-chain audit subsystem. The
**on-chain `Audit` contract** (`contracts/src/Audit.sol`) records outcomes
with a 24h `DISPUTE_WINDOW`; once the window elapses, anyone may call
`Audit.finalize(jobId)`, which routes settlement through `Ledger.settleJob`
(pass path) or `Ledger.releaseFromJob` (fail path) and notifies the
Federation contract via `Federation.onAuditOutcome`. `finalize` is
**permissionless** — the bot is a watcher with no privileged role, just a
funded EOA that pays gas.

The **finalize bot** (`cmd/finalize-bot/`, package `p2p/eth/finalizer/`)
is a daemon that subscribes to `OutcomePosted` events on the Audit
contract, tracks each pending outcome until its `finalizesAt` timestamp
passes (per chain time, not local clock — see Alarm 1), and submits
`Audit.finalize(jobId)` once eligible. It also subscribes to
`OutcomeChallenged`, `OutcomeFinalized`, and `OutcomeFinalizedChallenged`
to keep its in-memory pending set in sync, and re-checks state via
`Audit.finalized(jobId)` before sending to avoid wasted gas on
`AlreadyFinalized` reverts.

The bot exposes Prometheus metrics
(`adamaton_finalizer_outcomes_observed_total`,
`adamaton_finalizer_attempts_total{result}`,
`adamaton_finalizer_pending`,
`adamaton_finalizer_seconds_since_last_tick`,
`adamaton_finalizer_rpc_reachable`,
`adamaton_finalizer_seconds_since_last_event`),
a `/pending` JSON endpoint (job_id, worker, pass, posted_at,
finalizes_at, challenged, posted_block), and a `/health` endpoint that
returns 200 iff the last `HealthCheck` reached the RPC and 503 otherwise.

The default HTTP bind is `127.0.0.1:9278`. The bot's signer is an EOA
configured at startup (`--key-file`); it holds no role on any contract,
so the only thing the key can do beyond `finalize` is move its own ETH.
Keep the signer topped up — finalize calls consume gas on every pending
outcome and the bot does not throttle for funding (see Alarm 1).

**v1.0 vs v1.1 readiness.** The bot is functional from day one, but its
`pending` queue only fills when `Audit.postOutcome` calls land on chain
and those outcomes are backed by an on-chain `Ledger.lockForJob` (so
that `Audit.finalize` can in turn call `Ledger.settleJob` /
`releaseFromJob` without reverting). In v1.0 the orchestrator settles
through an in-memory ledger and does not call `Ledger.lockForJob`; the
on-chain ledger is dormant. Phase 8.1 wires the orchestrator to
`eth.LedgerEngine` so locks land on chain. **Until 8.1, expect
`adamaton_finalizer_pending` to stay at 0 in production — that is the
v1.0 design, not a bug.**

---

## Alarm: `adamaton_finalizer_pending > 0` for longer than `DISPUTE_WINDOW + slack`

### Symptoms

Outcomes are accumulating in `/pending` past their `finalizesAt` timestamp
without being finalized on chain. `adamaton_finalizer_pending` is
non-zero and not trending down; the oldest entries in `/pending` have a
`finalizes_at` more than `DISPUTE_WINDOW + slack` in the past (slack
should account for tx propagation and block time —  ~5 minutes is a
reasonable threshold on Sepolia).

### Likely causes

- **Signer out of gas.** The bot's EOA cannot get tx through; submission
  fails and pending grows. `rate(adamaton_finalizer_attempts_total{result="rpc_error"}[5m])`
  may rise if the RPC rejects underfunded txs at submit time.
- **RPC consistently failing.** Submit-side RPC errors (not the
  observation-side WS subscription, which is covered by Alarm 3).
- **`Audit.finalize` reverting `WindowOpen` because of clock skew.** The
  bot should compute "is the window past?" from the chain's `block.timestamp`
  (read via `Audit.outcomes(jobId).finalizesAt` compared against the
  latest header), not from the local wall clock. If the bot's wall
  clock is ahead of chain time it may submit too early and the
  attempts will record as `other_revert` (the revert reason is
  `WindowOpen`).
- **Network congestion / fee market.** Submitted txs are sitting in the
  mempool unconfirmed; pending stays elevated until they land. Visible
  as `attempts_total{result="success"}` lagging the rate at which
  entries cross `finalizesAt`.

### Investigation

1. Check the breakdown of attempts:
   ```promql
   rate(adamaton_finalizer_attempts_total{result="rpc_error"}[5m])
   rate(adamaton_finalizer_attempts_total{result="other_revert"}[5m])
   rate(adamaton_finalizer_attempts_total{result="window_open"}[5m])
   ```
   A spike in `rpc_error` points at submit-side RPC; a spike in
   `window_open` points at clock skew; a spike in `other_revert`
   points at Alarm 2.
2. Snapshot the oldest pending entries to confirm they should already
   be finalizable:
   ```bash
   curl -fsS "http://$MON/pending" | jq 'sort_by(.finalizes_at) | .[:10]'
   ```
   Compare `finalizes_at` against the current chain head timestamp
   (`cast block --rpc-url "$RPC" | grep timestamp`) — anything in the
   past is overdue.
3. Read the signer balance (appendix):
   ```bash
   cast balance "$BOT_SIGNER" --rpc-url "$RPC"
   ```
   Anything below ~0.01 ETH on a low-cost chain (or proportionally
   higher on mainnet) is the suspect.

### Recovery

1. **Signer underfunded:** top up the bot's EOA from the funding wallet
   and confirm `attempts_total{result="success"}` resumes within one
   tick. The bot retries pending entries each tick, so no manual prompt
   is needed.
2. **Submit-side RPC failure:** restart the bot pointing at a different
   RPC. The pending set rehydrates from on-chain events on startup (see
   `--from-block` below).
3. **Clock skew misjudgment:** restart the bot with `--from-block
   <recent>` so it re-reads `finalizesAt` from on-chain outcomes
   instead of any cached local estimate. The bot's tick should make
   eligibility decisions from `block.timestamp >= o.finalizesAt`
   against the latest header, not against local time.
4. **Congestion:** wait — once mempool clears, pending drains. If the
   delay is structural (sustained high base fee), bump the signer's
   gas-price policy at the bot config layer.

---

## Alarm: `rate(adamaton_finalizer_attempts_total{result="other_revert"}[5m]) > 0`

### Symptoms

Finalize calls are reverting with a reason that is neither `WindowOpen`
nor `AlreadyFinalized`. The bot increments the `other_revert` bucket
for any unknown revert; `WindowOpen` and `AlreadyFinalized` are expected
race conditions and have their own buckets (`window_open`,
`already_finalized`).

### Likely causes

- **`UnknownJob` from `Audit.finalize`.** The bot has a jobId in its
  pending set that the contract no longer recognizes. This should not
  happen in normal operation — outcomes never leave `outcomes` mapping —
  but a contract upgrade with a storage-layout mistake could orphan
  entries.
- **Contract upgraded mid-flight.** A `upgradeToAndCall` landed on the
  Audit proxy while the bot was running, and the new implementation
  rejects the call for a different reason (e.g. new role gate,
  signature mismatch).
- **Downstream revert from `Ledger.settleJob` / `releaseFromJob` or
  `Federation.onAuditOutcome`.** `Audit.finalize` calls into Ledger
  and Federation; if either reverts, the whole finalize tx reverts.
  Most common cause in v1.0/8.0 → 8.1 transition: the on-chain
  `Ledger` does not have a `lockForJob` record for this jobId (because
  the orchestrator is still on the in-memory ledger), and
  `Ledger.settleJob` reverts with `UnknownJob`. This is the dominant
  expected failure mode until 8.1 lands.
- **Replayed / forged event.** Extremely unlikely, but if the bot's
  subscription replayed a non-canonical `OutcomePosted` (chain reorg
  edge case), it could try to finalize a jobId that does not exist on
  the current tip.

### Investigation

1. Pull the suspect jobIds from `/pending`:
   ```bash
   curl -fsS "http://$MON/pending" | jq
   ```
2. For each, confirm the on-chain state (appendix):
   ```bash
   cast call "$AUDIT" \
     "outcomes(bytes32)(bytes32,address,uint16,bool,int16,uint64,uint64)" \
     "$JOB" --rpc-url "$RPC"
   cast call "$AUDIT" "finalized(bytes32)(bool)" "$JOB" --rpc-url "$RPC"
   ```
   If `outcomes(jobId).postedAt` is zero, the outcome does not exist on
   chain — the bot's pending set is desynced (suspect reorg or stale
   replay).
3. Pull recent `Upgraded` events on the Audit proxy around the time of
   failure:
   ```bash
   cast logs --address "$AUDIT" \
     'Upgraded(address)' \
     --from-block <recent> --rpc-url "$RPC"
   ```
4. If the outcome exists and the contract is unchanged, simulate the
   call to see the revert reason explicitly:
   ```bash
   cast call "$AUDIT" "finalize(bytes32)" "$JOB" \
     --from "$BOT_SIGNER" --rpc-url "$RPC"
   ```
   The revert string will name the downstream contract (most likely
   `Ledger.UnknownJob`) and confirm the v1.0 / v1.1 readiness gate.

### Recovery

Decide per case.

- **Downstream `Ledger.UnknownJob` in pre-8.1 production:** expected.
  The bot will keep retrying; the entry stays in pending until 8.1
  backfills on-chain locks or until manual cleanup. Track the affected
  jobIds in the incident log and confirm 8.1 wiring backfills them
  rather than leaving them stranded.
- **Contract upgraded incompatibly:** restart the bot — it may need
  fresh ABI bindings. Coordinate with the upgrade owner.
- **Genuine `UnknownJob` from Audit (outcome missing):** the entry is
  stuck. The bot has no admin endpoint to drop pending entries in
  v1.0; restart with a fresh backfill (`--from-block <recent>`) which
  rebuilds pending from on-chain events and drops the orphan.

---

## Alarm: Bot's `/health` returns 503 (RPC unreachable)

### Symptoms

`adamaton_finalizer_rpc_reachable` is 0; `/health` returns 503. Pending
may continue to grow because the bot cannot send finalize txs, but new
`OutcomePosted` events also stop arriving so `outcomes_observed_total`
flattens. `seconds_since_last_event` will start climbing in lockstep
with `seconds_since_last_tick`.

### Likely causes

- The configured RPC URL is down or returning errors from the bot's
  host.
- The WS subscription dropped silently (the underlying client cache
  may keep a degraded connection alive until the next reconnect
  attempt). Same failure mode as `audit-monitor` (RUNBOOK-AUDIT.md
  Alarm 3).
- The bot is going out through Tor and the current exit is blocked by
  the RPC provider.
- The daemon just started and has not yet completed its first
  HealthCheck (transient; clears within one tick).

### Investigation

1. Confirm reachability from the bot's host:
   ```bash
   cast chain-id --rpc-url "$RPC"
   ```
   Anything other than a numeric chain id is RPC-side.
2. Check the metric directly:
   ```bash
   curl -fsS "http://$MON/health" | jq .rpc_reachable
   ```
3. Inspect the bot's RPC config in the deploy manifest — confirm the
   URL the bot is actually using matches the one you just probed.

### Recovery

1. If `cast chain-id` succeeds from the host but `/health` is still
   503, the cached client is the suspect (see `p2p/eth/cache.go`).
   Restart the bot — the cache is process-local and rebuilt on
   startup. The pending set rehydrates from on-chain events.
2. If the primary RPC is genuinely down, restart the bot pointing at a
   secondary RPC.
3. If the egress is Tor, retry — Tor rotates exits and a fresh circuit
   often clears the block. The bot survives short RPC outages by
   retrying within `Tick`; for sustained outages it is the operator's
   call whether to switch transports.

---

## Alarm: `rate(adamaton_finalizer_attempts_total{result="success"}[5m]) > N` (high finalize-rate spike)

### Symptoms

The bot is finalizing far more outcomes per minute than its baseline.
`adamaton_finalizer_pending` is dropping fast even though no operator
action was taken.

### Likely causes

- **Backlog drain after downtime.** The bot just restarted after a long
  outage and is catching up on the dispute-window-elapsed backlog. The
  catch-up window is bounded by `DISPUTE_WINDOW` plus the downtime
  duration; once drained, the rate returns to baseline.
- **Phase 8.1 went live.** The orchestrator started calling
  `Ledger.lockForJob` on chain, so for the first time `Audit.finalize`
  succeeds end-to-end. The transition from "0 finalizes ever" to
  "steady-state finalize rate" looks like a spike in the metric.
- **Outcome posting spam.** A misconfigured worker or attacker is
  spamming `Audit.postOutcome`. The audit monitor's
  `adamaton_audit_outcomes_total` will spike `DISPUTE_WINDOW` earlier
  — the finalize spike lags the outcome spike by 24h.

### Investigation

1. Cross-check the audit monitor's outcome rate:
   ```bash
   curl -fsS "http://$AUDIT_MON/metrics" \
     | grep '^adamaton_audit_outcomes_total'
   ```
   The finalize rate should track `adamaton_audit_outcomes_total` from
   `DISPUTE_WINDOW` (24h) ago. If today's finalize rate matches yesterday's
   outcome rate, this is steady-state working as designed.
2. Check whether the bot recently restarted — `seconds_since_last_tick`
   resetting and `outcomes_observed_total` jumping discontinuously is
   the signature of a restart with backfill (`--from-block`).
3. Confirm whether Phase 8.1 has shipped — the orchestrator's
   `eth.LedgerEngine` wiring is the trigger.

### Recovery

Usually no action — the bot is doing its job. If the cross-check shows
the underlying `outcomes_total` rate is itself anomalous (spam, not
legitimate traffic), follow RUNBOOK-AUDIT.md's spam path on the audit
side. Stopping finalize at the bot only postpones the work; the
posted outcomes still need to clear eventually.

---

## Alarm: `adamaton_finalizer_seconds_since_last_event > 7200` (no `OutcomePosted` in 2h)

### Symptoms

The bot is healthy (`/health` 200, ticks running, RPC reachable) but has
not observed an `OutcomePosted`, `OutcomeChallenged`, `OutcomeFinalized`,
or `OutcomeFinalizedChallenged` event in over 2 hours. Pending is flat
or empty.

### Likely causes

- **Audit pipeline is wedged upstream.** The audit engine is not
  producing outcomes — cross-check `audit-monitor`'s
  `adamaton_audit_seconds_since_last_outcome` from RUNBOOK-AUDIT.md.
  If both monitors are stuck on the same gap, the problem is in the
  audit pipeline, not the bot.
- **Bot's WS subscription dropped silently.** `/health` checks RPC
  reachability via a fresh call; it does not detect a stale WS that
  was acknowledged but stopped delivering. If `audit-monitor` is
  still emitting fresh outcomes but the finalizer is silent, the
  finalizer's subscription is the culprit.
- **Legitimate idle.** No jobs are being submitted; zero outcomes is
  the correct value. Verify against the orchestrator job-submission
  rate before paging.
- **In pre-8.1 production:** `Audit.postOutcome` traffic is itself
  expected to be sparse (low cadence — see RUNBOOK-AUDIT.md). 2h gaps
  are not unusual.

### Investigation

1. Cross-check the audit monitor:
   ```bash
   curl -fsS "http://$AUDIT_MON/metrics" \
     | grep -E 'adamaton_audit_(outcomes_total|seconds_since_last_outcome)'
   ```
   - Both monitors stuck → audit pipeline; jump to RUNBOOK-AUDIT.md
     Alarm 1.
   - Only the finalizer stuck → the bot's WS is the suspect.
2. Confirm fresh chain head still arrives at the bot's tick:
   `adamaton_finalizer_seconds_since_last_tick` should be small; if it
   too is large, the tick goroutine is wedged and a restart is
   warranted.

### Recovery

- If the freshness divergence is bot-side only, restart the bot. The
  WS subscription rebuilds on startup; pending rehydrates from events
  via `--from-block`.
- If the audit pipeline itself is silent, follow RUNBOOK-AUDIT.md —
  there is nothing for the finalizer to do until outcomes resume.

---

## Incident: Bot's signer key suspected compromised

### Symptoms

The on-chain history for the bot's signer EOA shows transactions to
addresses other than `$AUDIT.finalize(bytes32)`. Or: the operator has
reason to suspect the key file (`--key-file`) on the bot's host has
been read by an unauthorized party.

### Likely causes

- Disk / host compromise where the bot runs (container escape, log
  leakage of the raw key material, backup exfiltration).
- Operator error — key file checked into a repo, shipped in a config
  bundle, or pasted into a chat.
- Signer EOA reused outside the finalizer.

### Investigation

1. Pull the signer's tx history from an explorer, or via:
   ```bash
   cast logs --from-block <last-known-good> \
     --rpc-url "$RPC" \
     --address '*' \
     'Transfer(address,address,uint256)' \
     | grep -i "$BOT_SIGNER"
   ```
   Any tx whose `to` is not `$AUDIT` is anomalous (the bot only calls
   `Audit.finalize`).
2. Inspect the bot's host for the usual indicators: shell history,
   modified timestamps on the key file, unexpected processes, recent
   logins.

### Recovery

`Audit.finalize` is permissionless — the bot's signer holds no role on
any contract, so the blast radius of a leaked key is bounded by the ETH
balance on the EOA: an attacker can drain the signer's gas and that is
the extent of the on-chain harm. No role rotation is needed.

1. Stop the bot.
2. Generate a fresh ECDSA key on a clean host. Compute its address.
3. Move any remaining ETH off the old signer to the new signer (or
   back to the funding wallet) before the attacker drains it.
4. Restart the bot with `--key-file` pointing at the new key. Confirm
   the first successful finalize records `from` as the new address.
5. Document the leak vector — the on-chain impact may be limited but
   the host-side incident (key file readable) is its own problem and
   needs a full post-mortem. If the same host runs other Adamaton
   components, treat their secrets as potentially exposed too.

---

## Appendix: useful `cast` calls

The following assume `$RPC` is set, `$AUDIT` is the deployed Audit
proxy, `$LEDGER` is the Ledger proxy, `$BOT_SIGNER` is the bot's
EOA address, and `$MON` is the bot's HTTP `host:port`
(default `127.0.0.1:9278`).

```bash
# 1. RPC liveness from the bot's host.
cast chain-id --rpc-url "$RPC"

# 2. On-chain outcome for a jobId observed in /pending.
cast call "$AUDIT" \
  "outcomes(bytes32)(bytes32,address,uint16,bool,int16,uint64,uint64)" \
  "$JOB" --rpc-url "$RPC"
# Returns (jobId, worker, similarityBps, pass, severityBps, postedAt, finalizesAt).
# Compare finalizesAt to `cast block --rpc-url "$RPC" | grep timestamp`
# to know whether the dispute window has elapsed.

# 3. Has the outcome been finalized?
cast call "$AUDIT" "finalized(bytes32)(bool)" "$JOB" --rpc-url "$RPC"

# 4. Has the outcome been challenged?
cast call "$AUDIT" "challenged(bytes32)(bool)" "$JOB" --rpc-url "$RPC"

# 5. Dispute window constant — returns 86400 (24h).
cast call "$AUDIT" "DISPUTE_WINDOW()(uint64)" --rpc-url "$RPC"

# 6. Manually finalize a job (emergency — same call the bot makes).
cast send "$AUDIT" "finalize(bytes32)" "$JOB" \
  --account finalizer-key --rpc-url "$RPC"

# 7. Bot's signer balance.
cast balance "$BOT_SIGNER" --rpc-url "$RPC"

# 8. Bot endpoints.
curl -fsS "http://$MON/health" | jq .
curl -fsS "http://$MON/pending" | jq 'sort_by(.finalizes_at)'
curl -fsS "http://$MON/metrics" \
  | grep -E '^adamaton_finalizer_(outcomes_observed_total|attempts_total|pending|seconds_since_last_tick|rpc_reachable|seconds_since_last_event)'

# 9. Skip the dispute window on a local Anvil for testing (NOT MAINNET).
cast rpc evm_increaseTime 86400 --rpc-url "$RPC"
cast rpc evm_mine --rpc-url "$RPC"
```

`cast` is part of [foundry](https://book.getfoundry.sh/); install with
`foundryup`. The bot's HTTP port is configured at startup — check the
deploy manifest if it is not on the default.

---

## Relationship to other v1.0 / v1.1 monitors

- **`audit-monitor`** (default `:9275`, RUNBOOK-AUDIT.md) — observes
  audit outcomes. Source of truth for "did the outcome land on chain".
  The finalizer's `adamaton_finalizer_outcomes_observed_total` should
  track the audit monitor's `adamaton_audit_outcomes_total` with at
  most a few-second skew. Divergence implies one of the two
  subscriptions is degraded.
- **`ledger-monitor`** (default `:9277`) — observes settlement events.
  After the bot's finalize tx lands on a pass outcome, ledger-monitor
  should see a `Ledger.JobSettled` within a few seconds; on a fail
  outcome, a `Ledger.JobSlashed`. A successful finalize that does
  *not* produce a corresponding ledger event indicates the on-chain
  ledger is desynced from Audit's view of the lock.
- **`federation-monitor`** (default `:9276`, RUNBOOK-FEDERATION.md) —
  observes reputation changes. v1.1 ties reputation updates to
  settle/slash through `Federation.onAuditOutcome` (invoked from
  inside `Audit.finalize`); a successful finalize on the pass path
  should bump `adamaton_federation_reputation_updates_total` within
  a tick.

---

## v1.0 vs v1.1 readiness gate

The bot is functional from the day it is deployed, but it requires
**on-chain `Ledger.lockForJob` calls to actually happen** before any
job is finalizable end-to-end. In v1.0 the orchestrator uses an
in-memory ledger; the on-chain ledger is dormant and
`Audit.finalize` → `Ledger.settleJob` reverts with
`Ledger.UnknownJob`. Phase 8.1 wires the orchestrator to
`eth.LedgerEngine` so locks land on chain.

Until 8.1, expect `adamaton_finalizer_pending` to stay at 0 in
production — that is not a bug, that is the v1.0 design. The bot
running idle is the correct steady state; once 8.1 ships, the metric
begins climbing as outcomes accrue and the bot drains them after
`DISPUTE_WINDOW`.
