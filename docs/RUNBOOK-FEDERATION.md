# Runbook — Adamaton p2p federation subsystem (v1.0)

The federation subsystem is the on-chain accounting and reputation backbone
of v1.0. The **on-chain `Federation` contract** (`contracts/src/Federation.sol`)
tracks per-node reputation (an int256 score plus monotonic success/default
counters), credit-line policies and outstanding credit between creditors and
debtors, donations credited toward reputation, identity burns, and operator
pools (with their tax_bps and member sets). Every state-changing entry point
emits a typed event: `CreditExtended`, `CreditRepaid`, `DonationCredited`,
`RepUpdated`, `IdentityBurned`, `PoolRegistered`, `PoolJoined`, `PoolLeft`.

The **federation monitor** (`p2p/eth/federationmonitor`) is a daemon that
subscribes to all of the above events, accumulates an in-memory snapshot of
the federation state, exposes Prometheus metrics
(`adamaton_federation_credit_extended_wei_total`,
`adamaton_federation_credit_repaid_wei_total`,
`adamaton_federation_donations_credited_wei_total`,
`adamaton_federation_reputation_updates_total`,
`adamaton_federation_identity_burns_total`,
`adamaton_federation_pool_registrations_total`,
`adamaton_federation_pool_joins_total`,
`adamaton_federation_pool_leaves_total`,
`adamaton_federation_seconds_since_last_event`), JSON endpoints
(`/credit_lines`, `/credit_policies`, `/reputations`, `/pools`), and a
`/health` endpoint that returns 200 iff the RPC was reachable on the
last poll.

The intended write path for v1.0 is: the off-chain audit engine emits an
`AuditOutcome`, the `BountyOrchestrator` translates each outcome into a
`federation.recordSuccess(node)` or `federation.recordDefault(node)` call,
and credit lines are extended/repaid as a side effect of job settlement
through `federation.extendCredit` / `federation.repayCredit`. The monitor
is the read side of this loop and surfaces the signals operators need to
detect breakage in the loop itself.

---

## Alarm: `adamaton_federation_seconds_since_last_event > 1800`

### Symptoms

The monitor reports more than 30 minutes since the last Federation event
(any of `CreditExtended`, `CreditRepaid`, `DonationCredited`, `RepUpdated`,
`IdentityBurned`, `PoolRegistered`, `PoolJoined`, `PoolLeft`) was observed
on chain. Federation should see steady traffic during normal operation —
reps update on each completed job, donations credit as users tip workers,
and credit extends/repays through the lifecycle of every paid job. A
1800s gap is unusual.

### Likely causes

- **Publisher (orchestrator) is wedged.** No new jobs are being submitted
  to the platform, so the worker pipeline is idle and the
  rep/credit signals never get a chance to fire. Cross-check the platform
  dashboard's job-submission rate.
- **Audit→federation bridge is broken.** If `audit-monitor` is still
  showing `OutcomePosted` events but `federation-monitor` sees no
  `RepUpdated` events, the `BountyOrchestrator`'s audit-outcome handler is
  not calling into the Federation contract. This is the silent failure
  mode that motivates Alarm 4 below — escalate there if the cross-check
  matches.
- **All workers are idle / under maintenance.** A coordinated drain of the
  worker fleet (deploy, planned outage) legitimately produces zero
  federation events. Verify against the deploy log before paging.
- **RPC subscription dropped.** The `federationmonitor` daemon may have a
  stale WS subscription that no longer delivers events. Check
  `/health` — if it is 200 but the gauge is still climbing, the WS layer
  is degraded silently. Restart the daemon.

### Investigation

1. Cross-check `audit-monitor` (default `:9275`):
   ```bash
   curl -fsS "http://$AUDIT_MON/metrics" \
     | grep '^adamaton_audit_outcomes_total'
   ```
   If audits are firing but federation is flat → bridge is broken, jump
   to Alarm 4.
2. Check the publisher / orchestrator job-posting rate from the platform
   dashboard. Zero jobs in the last 30 minutes is a legitimate idle
   condition and the alarm should be silenced rather than acted on.
3. Spot-check the on-chain reputation record for a node we know was
   recently active:
   ```bash
   cast call "$FEDERATION" \
     "reputations(address)(int256,uint256,int256,uint32)" \
     "$NODE" --rpc-url "$RPC"
   ```
   Returns `(earnedScore, donatedVerified, poolEndorsement, defaultCount)`.
   If `earnedScore` matches a snapshot from hours ago despite the node
   landing recent jobs, the audit→federation bridge is broken.
4. If steps 1-3 all look clean (audit firing, jobs flowing, on-chain rep
   stale), restart the federation-monitor daemon — the WS subscription is
   the prime suspect.

### Recovery

1. **If the bridge is the cause:** verify the `BountyOrchestrator`'s
   "report audit outcome to federation" path is wired up. In v1.0 the
   orchestrator should bump rep on each pass-audit and record a default
   on each fail-audit. If the wiring was dropped during a refactor, this
   needs a code fix (see Alarm 4).
2. **If the publisher is wedged:** restart the publisher / job-submission
   pipeline and confirm federation events resume within one job cycle.
3. **If the daemon's WS subscription is stale:** restart
   `federation-monitor`. The in-memory snapshot is lost; re-hydrate with
   `--from-block <last-known-head>` (see the daemon README).

---

## Alarm: `rate(adamaton_federation_identity_burns_total[1h]) > 0`

### Symptoms

The monitor observed one or more `IdentityBurned` events. Identity burns
are rare and serious — an `IdentityBurned` event means a node's
`burned` flag has been flipped to true, locking it out of further
participation. This may have been triggered automatically by federation
slashing logic (too many defaults / repeated dispute losses) or manually
by an admin (`federation.burnIdentity`).

### Likely causes

- **Legitimate federation slash.** A node accumulated enough defaults to
  cross the auto-burn threshold; the contract burned it without operator
  intervention. This is working-as-intended but should be reviewed.
- **Admin action.** A founder/admin called `burnIdentity` directly
  in response to a manual review. There should be an incident ticket
  associated with the action.
- **Attack / exploit.** Either an attacker has gained access to the
  admin role and is burning legitimate nodes, or an attacker is
  exploiting the auto-burn path (e.g. inducing artificial defaults
  against a victim) to lock honest nodes out.

### Investigation

1. Identify the burned node(s) from the monitor:
   ```bash
   curl -fsS "http://$MON/reputations" \
     | jq '.[] | select(.burned == true)'
   ```
2. Pull the `IdentityBurned` tx hash from the same record and inspect
   the calldata + caller:
   ```bash
   cast tx "$BURN_TX" --rpc-url "$RPC"
   cast receipt "$BURN_TX" --rpc-url "$RPC"
   ```
   The `from` field tells you whether the call originated from the
   admin EOA / Safe (admin action) or from the contract itself /
   another federation entrypoint (federation logic-triggered).
3. If federation-logic-triggered, walk back through the node's recent
   `RepUpdated` events and the underlying audit outcomes — is the
   default count legitimate, or were defaults being recorded against a
   node that did not actually fail?

### Recovery

- **Legitimate slash:** confirm with the on-call engineer, document the
  burn in the incident log, and notify the affected operator. There is
  no automated unburn path in v1.0 — restoration requires governance
  (a Safe-signed un-burn tx, if the contract exposes one) or a
  contract upgrade.
- **Admin action without a ticket:** treat as a Safe-signer compromise
  (see the audit runbook's Safe-signer-compromise section — the
  mitigations are identical: fast upgrade to freeze, rotate the Safe).
- **Auto-burn exploitation:** investigate the default-injection vector.
  Most likely the `BountyOrchestrator`'s default-recording path is
  being driven by a corrupted or attacker-controlled signal; pause
  default recording at the orchestrator layer until the source is
  identified.

---

## Alarm: high credit-extension burst (`rate(adamaton_federation_credit_extended_wei_total[5m])` spike)

### Symptoms

The credit-extension rate spikes well above its baseline (e.g. an order
of magnitude over the 24h moving average). The total extended-wei in
`/credit_lines` jumps in a short window. This may indicate a credit
storm (legitimate flash of credit usage), a buggy auto-extender on a
creditor, or an attacker exploiting a credit policy to drain reputation
collateral.

### Likely causes

- **Legitimate burst.** A high-value publisher kicks off a large batch
  of jobs and the credit lines extend to cover the worker float. This
  is normal but worth a sanity check on the largest single positions.
- **Buggy credit-line auto-extender.** A creditor's automation
  (off-chain bot) is mis-configured and re-extending credit faster
  than it should, possibly in a loop.
- **Credit policy mis-set.** A `setCreditPolicy` call with an
  unreasonably high `perNodeMaxWei` was accepted; an attacker
  matching the policy is exploiting it to drain the creditor's
  reputation-backed collateral.

### Investigation

1. Identify the largest extender positions:
   ```bash
   curl -fsS "http://$MON/credit_lines" \
     | jq 'sort_by(-(.extended_wei | tonumber)) | .[:10]'
   ```
2. For each top creditor, inspect their credit policy:
   ```bash
   cast call "$FEDERATION" \
     "creditPolicies(address)(uint256,uint256)" \
     "$CREDITOR" --rpc-url "$RPC"
   ```
   Returns `(perNodeMaxWei, totalExposureWei)`.
3. Cross-reference the debtor side — is one debtor address absorbing a
   disproportionate share of the extension?
   ```bash
   cast call "$FEDERATION" \
     "debtWei(address,address)(uint256)" \
     "$CREDITOR" "$DEBTOR" --rpc-url "$RPC"
   ```

### Recovery

1. **Cap the policy.** Temporarily reduce the creditor's policy via
   `cast send federation.setCreditPolicy(...)` from the founder/admin
   key (or from the creditor's own EOA if the action is the creditor's
   to take). Lowering `perNodeMaxWei` prevents further extensions
   against that policy but does not unwind existing positions.
2. **Pause the auto-extender.** If the cause is a runaway off-chain
   bot, stop it at the bot layer; on-chain action alone is reactive.
3. **Open an incident** if the pattern matches an attack vector
   (single debtor maxing out a too-high policy). Document the
   creditor / debtor / policy values and escalate to the on-call
   engineer.

---

## Alarm: no `RepUpdated` events but audits are firing

### Symptoms

`adamaton_audit_outcomes_total` (on the audit monitor) is rising at a
healthy rate, but `adamaton_federation_reputation_updates_total` (on
the federation monitor) is flat or near-flat. The audit→federation rep
bridge is silently broken — audits are producing verdicts, but those
verdicts are not making it into on-chain reputation.

### Likely causes

- **Orchestrator's audit-outcome handler is no-op.** A refactor
  inadvertently removed or short-circuited the call into
  `federation.recordSuccess` / `federation.recordDefault` for each
  audit outcome.
- **Federation signer not configured on the orchestrator.** The
  orchestrator needs a funded EOA with the right role on the
  Federation contract to record rep updates. If the key is missing or
  unfunded, the call path no-ops or fails silently.
- **Role check on Federation is rejecting the orchestrator.** The
  orchestrator's EOA may not hold the role required to call
  `recordSuccess` / `recordDefault`.

### Investigation

1. Confirm the cross-check numerically. Audit outcomes per hour vs.
   reputation updates per hour should be in the same order of magnitude
   (every pass-audit becomes a `recordSuccess`; every fail-audit
   becomes a `recordDefault`).
2. Spot-check a recent audit outcome that should have produced a rep
   update:
   ```bash
   # From the audit monitor, get a recent jobId + worker.
   curl -fsS "http://$AUDIT_MON/outcomes" \
     | jq '.[] | {jobId, worker, pass}' | head
   # Then check that worker's on-chain rep — is the lastUpdateBlock
   # recent, or stale?
   cast call "$FEDERATION" \
     "reputations(address)(int256,uint256,int256,uint32)" \
     "$WORKER" --rpc-url "$RPC"
   ```
3. Read the `BountyOrchestrator`'s audit-outcome handler in the
   platform repo. Confirm the handler still calls the Federation
   client and that the client is constructed with a funded,
   role-holding signer.

### Recovery

This is a code-level bug. v1.0 currently relies on a worker call to
`federation.recordSuccess()` / `federation.recordDefault()` from the
orchestrator's audit-outcome handler. If that call path is broken:

1. Patch the handler to restore the call.
2. Verify the orchestrator's signer EOA has both funds and the
   required role on the Federation contract.
3. After deploy, replay missed outcomes — read the audit monitor's
   ring buffer and emit the corresponding `recordSuccess` /
   `recordDefault` calls in a batch. There is no automated catch-up
   mechanism in v1.0; replay is a one-off operator script.

---

## Alarm: pool registrations going to zero / pool sizes shrinking

### Symptoms

`rate(adamaton_federation_pool_leaves_total[1h]) >> rate(adamaton_federation_pool_joins_total[1h])`
over a sustained window. Pool sizes (visible in `/pools`) are
contracting. In the worst case, operator pools are emptying out and
no new pools are being registered to replace them. This is a worker
exodus — operators (and their workers) are leaving the federation
faster than new ones are joining.

### Likely causes

- **Workers being slashed.** Cross-reference
  `adamaton_ledger_jobs_slashed_total` — a slashing surge
  disincentivizes worker participation and they leave their pools.
- **Pool operators raising tax_bps.** A pool operator who hikes the
  tax rate triggers an exodus of workers. The on-chain tax_bps is
  visible in the pool getter.
- **Operator-side reputation damage.** Operators whose reputation is
  falling (defaults / burns elsewhere in the federation) become
  unattractive and lose members.
- **External cause.** Off-chain incident (e.g. a payments dispute
  with a popular publisher) drives the worker fleet to drain
  voluntarily.

### Investigation

1. Confirm the global leave/join imbalance from Prometheus (the monitor
   tracks join/leave counts as global counters, not per-pool — see
   "Per-pool drill-down" below for the on-chain follow-up):
   ```promql
   rate(adamaton_federation_pool_leaves_total[1h])
     - rate(adamaton_federation_pool_joins_total[1h])
   ```
   A persistently positive delta means workers are draining faster
   than they're joining anywhere on the network.
2. Snapshot current pool sizes and sort by smallest first to find the
   most-drained pools (compare against your operator-tracked baseline
   to identify which ones are below their usual headcount):
   ```bash
   curl -fsS "http://$MON/pools" \
     | jq 'sort_by(.member_count) | .[:10]'
   ```
3. For each suspect pool, check the on-chain record (tax rate, KYC
   flag, accumulated volume):
   ```bash
   cast call "$FEDERATION" \
     "pools(bytes32)(address,uint16,uint8,bool,uint256,uint256)" \
     "$POOL_ID" --rpc-url "$RPC"
   ```
   Returns `(operator, taxBps, tier, kycRequired, totalStake, volume)`.
   Compare `taxBps` against a baseline period — a recent increase is the
   most likely trigger. The on-chain record does not carry a member
   count; cross-reference `member_count` from `/pools` for that.
4. Cross-reference with the ledger monitor's
   `adamaton_ledger_jobs_slashed_total`. A coincident slashing surge
   strengthens the case for slashing-driven exodus.

### Recovery

There is no on-chain remediation in v1.0 — the federation does not
expose a "freeze pool" or "force tax rollback" admin path. The
operator-side actions are:

1. **Contact the pool operator** if a tax hike is the cause. A
   voluntary rollback restores worker flow.
2. **Investigate slashing causes** in the ledger if slashing-driven.
   The slashing may itself be a downstream symptom (audit-engine
   regression, RPC issues during settlement). Cross-reference the
   audit runbook's `seconds_since_last_outcome` alarm.
3. **Escalate to governance** if the exodus pattern matches a
   coordinated attack (e.g. all workers leaving toward a single
   competing pool with suspicious-looking incentives).

---

## Alarm: `/health` returning non-200

### Symptoms

The federation monitor's `/health` endpoint returns a non-200 response.
The daemon sets this to 200 only when the most recent RPC poll
succeeded; any other state (initial startup before the first poll, RPC
dial failure, RPC timeout) returns non-200.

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
   is offline, the `seconds_since_last_event` alarm will eventually
   trip too; both clear together once `/health` recovers.
4. If neither RPC is up, the federation subsystem is observability-
   blind but on-chain state continues to evolve. Federation events
   that occur during the blackout will be visible once the daemon
   catches up via `--from-block <last-known-head>`.

---

## Appendix: useful `cast` calls

The following `cast` invocations assume `$RPC` is set to the configured
RPC URL and `$FEDERATION` to the deployed `Federation` proxy address.

```bash
# 1. RPC liveness from the host running the daemon.
cast chain-id --rpc-url "$RPC"

# 2. Reputation record of a node — public mapping getter, returns
#    (int256 earnedScore, uint256 donatedVerified, int256 poolEndorsement, uint32 defaultCount).
cast call "$FEDERATION" \
  "reputations(address)(int256,uint256,int256,uint32)" \
  "$NODE" --rpc-url "$RPC"

# 3. Credit policy of a creditor — public mapping getter, returns
#    (uint256 perNodeMaxWei, uint256 totalExposureWei).
cast call "$FEDERATION" \
  "creditPolicies(address)(uint256,uint256)" \
  "$CREDITOR" --rpc-url "$RPC"

# 4a. Outstanding debt between a specific creditor and debtor.
cast call "$FEDERATION" \
  "debtWei(address,address)(uint256)" \
  "$CREDITOR" "$DEBTOR" --rpc-url "$RPC"

# 4b. Total outstanding exposure of a creditor (sum across debtors).
cast call "$FEDERATION" \
  "outstandingExposure(address)(uint256)" \
  "$CREDITOR" --rpc-url "$RPC"

# 5. Which pool is a node currently in? Returns bytes32(0) if none.
cast call "$FEDERATION" \
  "poolOf(address)(bytes32)" \
  "$NODE" --rpc-url "$RPC"

# 6. Pool record — public mapping getter, returns
#    (address operator, uint16 taxBps, uint8 tier, bool kycRequired,
#     uint256 totalStake, uint256 volume).
cast call "$FEDERATION" \
  "pools(bytes32)(address,uint16,uint8,bool,uint256,uint256)" \
  "$POOL_ID" --rpc-url "$RPC"

# 7. Minimum identity-creation donation enforced by the contract.
cast call "$FEDERATION" "minIdentityCreationDonationWei()(uint256)" --rpc-url "$RPC"

# 7. Monitor endpoints (replace $MON with the daemon's host:port).
curl -fsS "http://$MON/health"
curl -fsS "http://$MON/credit_lines" | jq .
curl -fsS "http://$MON/credit_policies" | jq .
curl -fsS "http://$MON/reputations" | jq .
curl -fsS "http://$MON/pools" | jq .
curl -fsS "http://$MON/metrics" \
  | grep -E '^adamaton_federation_(credit_extended_wei_total|credit_repaid_wei_total|donations_credited_wei_total|reputation_updates_total|identity_burns_total|pool_registrations_total|pool_joins_total|pool_leaves_total|seconds_since_last_event)'
```

`cast` is part of [foundry](https://book.getfoundry.sh/); install with
`foundryup` on any operator host. The daemon's HTTP port is configured
at startup — check the deploy manifest if it is not on the default.
