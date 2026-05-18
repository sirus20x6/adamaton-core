# Runbook — Adamaton p2p audit subsystem (v1.0)

The audit subsystem has three moving parts. The **off-chain audit engine**
(`p2p/audit/`) is authoritative for v1.0 settlement: it replays jobs against
the registered `ReferenceComputer`, scores worker output, and emits an
`AuditOutcome` (pass/fail, similarity, severity). The engine signs each
outcome with the verifier ECDSA key and posts it on-chain via
`eth.NewAuditPoster`. The **on-chain `Audit` contract**
(`contracts/src/Audit.sol`) is a write-through cache of finalized outcomes
with a 24h `DISPUTE_WINDOW`; during the window anyone may call
`challengeOutcome(jobId, proof)`. The **audit monitor**
(`p2p/eth/auditmonitor`) is a daemon that subscribes to `OutcomePosted`,
`OutcomeChallenged`, and `OutcomeFinalizedChallenged`, exposes Prometheus
metrics (`adamaton_audit_outcomes_total{pass}`,
`adamaton_audit_challenges_total`,
`adamaton_audit_seconds_since_last_outcome`), a `/outcomes` JSON endpoint,
and a `/health` endpoint that returns 200 iff the RPC was reachable on the
last poll.

**v1.0 caveat — outcomes never finalize on-chain.** `Audit.finalize()` calls
`Ledger.settleJob`, which would revert because the on-chain `Ledger` never
gets `lockForJob` in v1.0 (the orchestrator's in-memory ledger is
authoritative). On-chain outcomes therefore sit in the posted-but-not-
finalized state forever. This is by design for v1.0 and is fixed in v1.1
when on-chain `lockForJob` lands. Operators should not treat the absence
of `OutcomeFinalized` events as an incident in v1.0.

---

## Alarm: `adamaton_audit_seconds_since_last_outcome > 1800`

### Symptoms

The monitor reports more than 30 minutes since the last `OutcomePosted`
event was observed on chain. `adamaton_audit_outcomes_total{pass=...}`
is flat for the same window. Worker jobs may still be flowing through the
orchestrator (check the platform dashboard) — the gap is specifically in
outcomes reaching the contract.

### Likely causes

- **RPC unreachable from the worker host.** The audit engine batches
  `tryPostOutcome` calls through `eth.NewAuditPoster`; if the client
  cannot dial the RPC, posts silently log-warn and outcomes accumulate
  only in the in-memory ring buffer.
- **Verifier key not loaded.** `posting.go` logs
  `"audit: on-chain poster set but verifier key not configured; skipping
  on-chain post for outcome <id>"` and drops the post. This happens when
  the engine was started without `WithVerifierKey(...)`.
- **Signer address out of gas.** Submission goes through `Signer`; an
  underfunded EOA produces tx-send failures that the engine logs but
  does not retry.
- **Audit engine itself stuck** — reference computer hung on a slow job,
  or no jobs are being submitted for audit (zero outcomes is legitimate
  if traffic is zero; cross-check the orchestrator's job rate before
  paging).

### Recovery

1. From the worker host running the engine, confirm RPC reachability —
   see the diagnostic appendix for `cast chain-id`.
2. Check the engine logs for the `verifier key not configured` warning.
   If present, restart the engine with the verifier key wired in
   (`WithVerifierKey`) and confirm the address matches an address that
   holds `VERIFIER_ROLE` on the deployed `Audit` contract.
3. Read the signer EOA's balance with `cast balance` (appendix). If it
   is below ~0.01 ETH-equivalent on the deployment chain, top it up
   from the funding wallet.
4. If RPC, key, and gas are all fine but the metric is still rising,
   confirm that jobs are actually being submitted to the engine —
   `adamaton_audit_outcomes_total` is necessarily zero when no jobs are
   flowing. Cross-check the orchestrator's job-submission rate.
5. If the engine appears wedged (no log lines, no metric movement),
   restart the engine process. The in-memory ring buffer is lost; this
   is acceptable in v1.0 because the ring buffer is not authoritative
   for settlement (the orchestrator's in-memory ledger is).

---

## Alarm: `rate(adamaton_audit_challenges_total[5m]) > 0`

### Symptoms

The monitor observed one or more `OutcomeChallenged` events. Each event
corresponds to an external party calling `Audit.challengeOutcome(jobId,
proof)` during the 24h dispute window. The proof bytes are ignored by the
v1.0 contract — flagging a challenge is unconditional during the window.

### Likely causes

- A real bug in the off-chain audit engine produced a wrong outcome and
  someone with the receipt is calling it out.
- A malicious or curious actor is probing the dispute path. Because the
  contract does not validate the proof in v1.0, anyone with the `jobId`
  and the gas to call `challengeOutcome` can raise a challenge for free
  (other than gas).
- An honest worker disagrees with a fail outcome and is flagging
  before the window closes.

### Investigation

1. Pull the challenged `jobId`s from the monitor's `/outcomes` endpoint
   (the daemon exposes posted outcomes plus the most recent challenge
   state per job).
2. Locate the corresponding off-chain `AuditOutcome` in the engine's
   ring buffer. The buffer lives in `p2p/audit/audit.go`
   (`Engine.history`, capped at `AuditHistorySize = 10000`). It has no
   exported read accessor in v1.0; the daemon's `/outcomes` JSON is the
   intended diagnostic surface. If the outcome has aged out of the
   monitor's view, the off-chain record is gone — note this in the
   incident and proceed from on-chain data alone.
3. Compare on-chain `(pass, similarityBps)` with the off-chain
   `(Pass, Similarity, Severity)`. Mismatches here imply a posting bug;
   matches imply the challenger disagrees with the outcome itself.
4. Cross-reference the challenger address with known worker EOAs from
   `workerregistry`. A challenge from the audited worker is the
   "honest disagreement" case; a challenge from an unrelated address
   is more likely probing.

### Recovery

There is **no automated dispute-arbitration path in v1.0**. The contract
records the challenge but `finalize` will route the outcome to
`OutcomeFinalizedChallenged` and skip settlement — and in v1.0,
`finalize` itself never succeeds anyway (see the v1.0 caveat in the
context section).

Escalate to humans:

1. Page the on-call engineer and link the `jobId`, challenger address,
   and the on-chain vs. off-chain comparison from step 3 above.
2. If the comparison reveals an engine bug (e.g. similarity scored on
   the wrong precision threshold), open a ticket against `p2p/audit`
   and consider whether the v1.0 fail-closed posture (refuse further
   posts) is warranted. The engine has no operational kill-switch in
   v1.0; stopping posts requires stopping the engine process.
3. If the challenger appears to be probing, no on-chain action is
   needed — the challenge has no effect beyond the event. Note the
   address for future reference.

---

## Alarm: `/health` returning non-200

### Symptoms

The monitor's `/health` endpoint returns a non-200 response. The daemon
sets this to 200 only when the most recent RPC poll succeeded; any other
state (initial startup before the first poll, RPC dial failure, RPC
timeout) returns non-200.

### Likely causes

- The configured RPC URL is down, unreachable from the host the daemon
  runs on, or returning errors.
- The eth-client cache inside the monitor has a stale connection
  (`p2p/eth/cache.go` keeps a per-URL `*Client`; a network blip that
  killed the websocket can leave the cached client in an unhealthy
  state until the next reconnect attempt).
- The daemon just started and has not yet completed its first poll
  cycle (transient — clears within one poll interval).

### Recovery

1. Confirm the RPC is alive from the daemon's host:
   `cast chain-id --rpc-url <url>` (appendix). Anything other than a
   numeric chain id indicates an RPC-side problem.
2. If `cast chain-id` succeeds from the host but `/health` still fails,
   the cached client is the suspect. Restart the daemon — the cache is
   process-local and rebuilt on startup.
3. If the RPC is genuinely down, fall back to the secondary RPC
   endpoint (set in the daemon's config) and restart. While the daemon
   is offline, the `seconds_since_last_outcome` alarm will eventually
   trip too; both clear together once `/health` recovers.
4. If neither RPC is up, the audit subsystem is observability-blind but
   the engine will continue to score off-chain. Outcomes posted during
   the blackout will be visible once the daemon catches up on event
   replay.

---

## Incident: verifier key compromise

### Symptoms

The verifier ECDSA private key (the founder's key during soft-launch) is
known or suspected to be in the hands of an unauthorized party. An
attacker holding the key can sign arbitrary `AuditOutcome` digests and
post them to `Audit.postOutcome`, which validates only that the recovered
signer holds `VERIFIER_ROLE`.

### Likely causes

- Key exfiltrated from the worker host (disk seizure, container escape,
  log leakage of the raw key material).
- Operator error — key checked into a repo, pasted into a chat, or
  shipped in a config bundle.

### Recovery

The `Audit` contract uses OpenZeppelin AccessControl; `VERIFIER_ROLE`
can be revoked by an address holding `DEFAULT_ADMIN_ROLE`, which is the
Gnosis Safe set at `initialize` time in `contracts/src/Audit.sol`
(see the `_grantRole(DEFAULT_ADMIN_ROLE, safe_)` call inside
`Audit.initialize`).

1. From the Safe, call `Audit.revokeRole(VERIFIER_ROLE, <compromised
   founder address>)`. See the appendix for the `cast send` shape;
   in practice this is a Safe transaction built in the Safe UI, but
   the calldata is the same.
2. Generate a fresh ECDSA key on a clean host. Compute its address.
3. From the Safe, call `Audit.grantRole(VERIFIER_ROLE, <new verifier
   address>)`.
4. Reconfigure the audit engine to load the new private key
   (`WithVerifierKey`) and restart. Confirm the next `OutcomePosted`
   event carries the new verifier address by reading the
   `verifierSigners` field on the on-chain `outcomes(jobId)` getter
   for a fresh job.
5. Audit recent outcomes posted from the compromised key: any
   outcomes posted between the compromise window and the revoke
   transaction may be attacker-controlled. There is no automated way
   to invalidate them in v1.0 — note them in the incident write-up.
   Because v1.0 outcomes do not finalize on chain anyway, the impact
   is limited to the off-chain orchestrator's trust in the engine's
   verdicts.

---

## Incident: Safe-signer compromise

### Symptoms

A signer of the Gnosis Safe that holds `DEFAULT_ADMIN_ROLE` and
`UPGRADER_ROLE` on the `Audit` contract is compromised, or there is
reasonable suspicion of compromise. Depending on the Safe's threshold,
one compromised signer may or may not be sufficient to act — but the
incident response is the same: assume the attacker may be able to
reach quorum.

### Likely causes

- Hardware-wallet seed phrase exposed.
- Signer's machine compromised (malware, supply-chain attack on a
  signing client).
- Social-engineering of a signer into approving a malicious tx.

### Recovery

**`Audit.sol` in v1.0 does not have a `pause()` function.** It inherits
`UUPSUpgradeable` and `AccessControlUpgradeable` but not `Pausable`. The
contracts therefore **cannot be paused**. The only mitigations available
in v1.0 are:

1. **Fast upgrade.** If the un-compromised signers can still reach quorum
   ahead of the attacker, deploy a new implementation that hard-codes
   `revert` in `postOutcome` / `challengeOutcome` / `finalize`, and
   call `upgradeToAndCall` via the Safe (gated by `UPGRADER_ROLE`,
   which is the Safe). This freezes the contract in place. A more
   surgical upgrade can swap the admin to a fresh Safe at the same
   time.
2. **Long-lived alert.** If quorum cannot be reached or there is any
   doubt about which signers are honest, leave the contracts running
   and rely on the audit monitor and downstream telemetry to detect
   attacker activity. Communicate the incident to integrators
   explicitly — there is no on-chain signal of degraded trust.
3. **Rotate the Safe.** Out-of-band, deploy a new Safe with fresh
   signers and (once an upgrade goes through) call
   `grantRole(DEFAULT_ADMIN_ROLE, <new safe>)` followed by
   `renounceRole(DEFAULT_ADMIN_ROLE, <old safe>)` from the old Safe
   while it is still trustworthy. Same for `UPGRADER_ROLE`.

This gap (no `pause`) is a known v1.0 limitation. Adding `Pausable` is
tracked for a future release; it is intentionally out of scope for
v1.0 because pausing `Audit` alone does not stop off-chain settlement
(the in-memory ledger remains authoritative), so the value of the hook
is limited until v1.1.

---

## Appendix: diagnostic commands

The following `cast` invocations assume `$RPC` is set to the configured
RPC URL and `$AUDIT` to the deployed `Audit` proxy address.

```bash
# 1. RPC liveness from the host running the daemon or engine.
cast chain-id --rpc-url "$RPC"

# 2. Balance of the signer EOA (replace $SIGNER with the address).
cast balance "$SIGNER" --rpc-url "$RPC"

# 3. On-chain outcome for a jobId observed in /outcomes
#    (replace $JOB with the 0x-prefixed bytes32).
cast call "$AUDIT" \
  "outcomes(bytes32)(bytes32,address,uint16,bool,int16,uint64,uint64)" \
  "$JOB" --rpc-url "$RPC"
# Returns (jobId, worker, similarityBps, pass, severityBps, postedAt, finalizesAt).

# 4. Has the outcome been finalized?
#    (In v1.0 this is expected to remain false forever — see the v1.0
#    caveat in the context section.)
cast call "$AUDIT" "finalized(bytes32)(bool)" "$JOB" --rpc-url "$RPC"

# 5. Has the outcome been challenged?
cast call "$AUDIT" "challenged(bytes32)(bool)" "$JOB" --rpc-url "$RPC"

# 6. Check whether an address still holds VERIFIER_ROLE.
#    VERIFIER_ROLE = keccak256("VERIFIER").
VERIFIER_ROLE=$(cast keccak "VERIFIER")
cast call "$AUDIT" \
  "hasRole(bytes32,address)(bool)" \
  "$VERIFIER_ROLE" "$ADDR" --rpc-url "$RPC"

# 7. Revoke VERIFIER_ROLE from a compromised address.
#    In practice this is built as a Safe transaction in the Safe UI;
#    the calldata is the same as the cast send below.
cast send "$AUDIT" \
  "revokeRole(bytes32,address)" \
  "$VERIFIER_ROLE" "$COMPROMISED" \
  --rpc-url "$RPC" --from "$SAFE_SIGNER" \
  --unlocked   # or --private-key, or use the Safe UI

# 8. Grant VERIFIER_ROLE to a freshly generated key's address.
cast send "$AUDIT" \
  "grantRole(bytes32,address)" \
  "$VERIFIER_ROLE" "$NEW_VERIFIER" \
  --rpc-url "$RPC" --from "$SAFE_SIGNER"

# 9. DEFAULT_ADMIN_ROLE membership (to confirm the Safe still controls
#    the contract).
cast call "$AUDIT" \
  "hasRole(bytes32,address)(bool)" \
  "0x0000000000000000000000000000000000000000000000000000000000000000" \
  "$SAFE" --rpc-url "$RPC"

# 10. Monitor endpoints (replace $MON with the daemon's host:port).
curl -fsS "http://$MON/health"
curl -fsS "http://$MON/outcomes" | jq .
curl -fsS "http://$MON/metrics" \
  | grep -E '^adamaton_audit_(outcomes_total|challenges_total|seconds_since_last_outcome|rpc_reachable)'

# 11. Restart the daemon with backfill — recover in-memory snapshot
#     after a restart by replaying events from a known block. The
#     daemon's --from-block flag invokes Monitor.BackfillFrom before
#     starting the live subscription. Pick fromBlock as the Audit
#     contract's deploy block (one-shot recovery) or the daemon's
#     last-known head pre-restart (incremental). FilterLogs works over
#     plain HTTP — the WS-RPC requirement is Watch-only.
audit-monitor \
  --rpc "$RPC" \
  --chain-id "$CHAIN_ID" \
  --audit-address "$AUDIT" \
  --http-addr 127.0.0.1:9275 \
  --from-block <N>
```

`cast` is part of [foundry](https://book.getfoundry.sh/); install with
`foundryup` on any operator host. The daemon's HTTP port is configured
at startup — check the deploy manifest if it is not on the default.
