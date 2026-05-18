# Runbook — Adamaton p2p orchestrator (v1.0 / v1.1, Phase 8.1)

The **orchestrator** (`p2p/orchestrator/`) is the v1.0/v1.1 job lifecycle
state machine. It drives a `types.Job` through twelve canonical phases —
offer, accept, reputation check, stake lock, execute, audit, slash compute,
settle (or release), volume record, reputation update, fraud report,
telemetry — by calling into three pluggable engines (`LedgerEngine`,
`AuditEngine`, `FederationEngine`) and a `ComputeProvider`. The
authoritative lifecycle reference lives in
`docs/p2p-plan/01-contracts.md § Job lifecycle`; the implementation lives
in `p2p/orchestrator/orchestrator.go` (`Submit`).

In Phase 8.1 (PR #19) the orchestrator gained the ability to drive a full
v1.1 lifecycle **on chain** by binding `Ledger` to `eth.LedgerEngine`
(rather than the in-memory `ledger.Engine` used in v1.0). With
`DeferSettlement: true`, the orchestrator stops after posting the audit
outcome and lets `cmd/finalize-bot` drive settlement on chain after the
24h dispute window closes. End-to-end proof lives in
`p2p/eth/testharness/orchestrator_finalize_e2e_test.go`
(`TestE2E_Orchestrator_FullLifecycleWithFinalizeBot`).

```
publisher → orchestrator → [Audit Ledger Federation]_eth
                                                     ↓
                     audit-monitor    ledger-monitor    federation-monitor
                                                              ↑
                                                 finalize-bot ─┘
```

**There is NO `cmd/orchestrator/` binary in `core`.** The orchestrator
is a Go library. Downstream sub-repos (`deepresearch`, `platform`) wire it
into their own daemon process — typically alongside their job-submission
HTTP API. This runbook applies to whichever process embeds
`p2p/orchestrator.Orchestrator` and is configured to use
`eth.NewLedger(client, signer)` as its `LedgerEngine`.

**v1.0 vs v1.1 readiness.** In v1.0 the orchestrator is configured with
the in-memory `p2p/ledger` engine; `Ledger.lockForJob` never lands on
chain and the on-chain `Ledger` is dormant. In v1.1 it is configured
with `eth.LedgerEngine`; locks land on chain and `Audit.finalize` can
drive `Ledger.settleJob` / `Ledger.releaseFromJob` after the dispute
window. The `DeferSettlement` config flag picks the settlement path
(inline vs. finalize-bot). See the readiness gate at the bottom of this
runbook.

---

## Production wiring

The canonical 8.1 wiring; cross-reference the e2e test in
`p2p/eth/testharness/orchestrator_finalize_e2e_test.go`
(`TestE2E_Orchestrator_FullLifecycleWithFinalizeBot`) for the working
end-to-end version.

```go
client, err := eth.NewClient(ctx, rpcURL, chainID, contracts)
signer, err := eth.NewSignerFromKey(privKey)

ledEth := eth.NewLedger(client, signer)            // no error return
auditEng := audit.NewEngineWithSeed(seed,
    audit.WithVerifierKey(verifierPriv),
    audit.WithSigner(eth.NewAuditSigner(verifierPriv)),
    audit.WithSigningDomain(chainID, auditAddrBytes),
)
auditEng.SetOnchainPoster(eth.NewAuditPoster(client, signer))
fed := federation.New()                            // in-memory; v1.1+ may swap

orch := &orchestrator.Orchestrator{
    Ledger:     ledEth,
    Audit:      auditEng,
    Federation: fed,
    Provider:   prov,
    Config: orchestrator.OrchestratorConfig{
        StakeMultiplier: map[types.JobCategory]float64{
            types.JobEmbedding: 10.0,
            types.JobRerank:    10.0,
        },
        HighValueAuditThreshold: 100 * types.USDC,
        DeferSettlement:         true,   // v1.1 — let finalize-bot settle
    },
}
```

Three pitfalls:

- **Constructor signature is `eth.NewLedger(client, signer)`, not
  `NewLedgerEngine`.** The package is `eth` and the concrete type is
  `LedgerEngine`, but the constructor drops the `Engine` suffix. Earlier
  internal docs occasionally said otherwise; the canonical name is
  `NewLedger` (`p2p/eth/ledger_eth.go:54`). The signer arg is optional —
  nil yields a read-only engine returning `ErrNoSigner` on writes;
  production always passes a real signer.

- **Signer EOA holds `ORCHESTRATOR_ROLE` on Ledger.** The signer is
  `msg.sender` for `lockForJob`, which is gated by `onlyRole
  (ORCHESTRATOR_ROLE)` (`contracts/src/Ledger.sol:192`). The worker and
  publisher addresses passed positionally to `LockForJob(worker,
  publisher, jobID, stake, gross)` are escrow targets — they do NOT sign
  the tx and do not hold any role. **The signer does NOT and should not
  hold `AUDIT_ROLE`** — that role belongs to the `Audit` proxy
  exclusively (`Ledger.sol:233, 276`). `releaseFromJob` and `settleJob`
  on the Ledger are gated by `AUDIT_ROLE`, so only `Audit.finalize` can
  drive them in v1.1.

- **`DeferSettlement: true`** is the only viable v1.1 production setting
  against the on-chain ledger. With `DeferSettlement: false` the
  orchestrator's step 8 calls `Ledger.SettleJob` / `Ledger.ReleaseFromJob`
  inline, but the signer holds `ORCHESTRATOR_ROLE` (not `AUDIT_ROLE`)
  and those calls will revert with `AccessControl: account 0x… is
  missing role 0x…`. `DeferSettlement: false` is only correct against
  the in-memory `p2p/ledger.Engine` (v1.0 mode). See the readiness gate
  at the bottom of this runbook.

The `Outcome` struct (`orchestrator.go:117`) fields most relevant to
operators are `PaidToWorker`, `Slashed`, `SlashFraction`,
`SettlementPending`, `CreditConsumed`, `CreditRepaid`, and `Error`. In
`DeferSettlement=true` mode `PaidToWorker` and `Slashed` stay zero — the
actual payout is observable via ledger-monitor's `JobSettled` /
`JobSlashed` events once finalize lands.

---

## Role grants (v1.0 + v1.1)

The orchestrator's signer EOA is gated by AccessControl roles on the
deployed contracts. The deploy script (`Deploy.s.sol`, run through
`DeployAnvil` or `DeploySepolia`) wires most of these automatically;
those that aren't must be granted manually from the admin EOA (the Safe
in production).

| Role | Holder | Granted by | Notes |
|---|---|---|---|
| `DEFAULT_ADMIN_ROLE` | admin EOA (Gnosis Safe in prod) | `Deploy.s.sol` via `SAFE_ADDRESS` env | Wired at `initialize` time on every proxy. |
| `UPGRADER_ROLE` | admin EOA | `Deploy.s.sol` (same address as admin in v1.0) | UUPS gate. |
| `ORCHESTRATOR_ROLE` (Ledger) | orchestrator signer EOA | `Deploy.s.sol` via `ORCHESTRATOR_ADDRESS` env (defaults to `SAFE_ADDRESS`) | One holder gets it at deploy time. Additional orchestrator signers need a **manual `Ledger.grantRole(ORCHESTRATOR_ROLE, addr)`** from the admin. |
| `ORCHESTRATOR_ROLE` (Federation) | orchestrator signer EOA | `Deploy.s.sol` step 7 | Same address as Ledger's holder unless overridden. |
| `VERIFIER_ROLE` (Audit) | audit verifier EOAs | **Manual grant from admin** | `BootstrapGenesis.s.sol` does NOT grant this. See the dance in `p2p/eth/testharness/orchestrator_finalize_e2e_test.go` lines 81-99: get the role with `Audit.VERIFIERROLE()`, then `Audit.GrantRole(role, founderAddr)`. |
| `AUDIT_ROLE` (Ledger) | the `Audit` proxy address | `Deploy.s.sol` step 8 | Lets `Audit.finalize` call `Ledger.settleJob` / `releaseFromJob`. **Not held by the orchestrator signer** — see the v1.0 vs v1.1 readiness gate. |
| `AUDIT_ROLE` (Federation) | the `Audit` proxy address | `Deploy.s.sol` step 6 | Lets `Audit.finalize` route reputation updates and donation credit. |
| `FEDERATION_ROLE` (Registry) | the `Federation` proxy address | `Deploy.s.sol` step 5 | Mint/burn path. |
| `GENESIS_ROLE` (Federation) | one-shot — the admin EOA | Granted at `Federation.initialize`; revoked at end of `Federation.bootstrapGenesis` | n/a after Phase 1. |

`ORCHESTRATOR_ROLE` and `VERIFIER_ROLE` are `keccak256("ORCHESTRATOR")`
and `keccak256("VERIFIER")` respectively. The cast invocations in the
appendix derive these explicitly so an operator can paste them at a
shell prompt.

**Common mistake**: the deploy script grants `ORCHESTRATOR_ROLE` to the
address in `ORCHESTRATOR_ADDRESS` env, which defaults to `SAFE_ADDRESS`
on `DeploySepolia`. If you forget to override it and then run the
orchestrator process with a *different* signer EOA (the typical
production pattern — admin in cold storage, orchestrator in a hot
key file), every `lockForJob` will revert with
`AccessControl: account ... is missing role ...`. Fix: grant the role
manually from the Safe (see the cast appendix).

---

## Stake-deposit headroom

Two budgets: the on-chain escrow legs of `lockForJob` (paid from working
stake) and the gas spent on transactions (paid from the signer EOA's
own ETH).

### Escrow budget

Units: `types.USDC = 10⁶ Money`, `Money` aliased to `Gwei`
(`p2p/types/types.go:9-29`). So `1 * types.USDC` of `job.Value` =
`10⁶ gwei` = `0.001 ETH`. For a single 1-USDC `JobEmbedding` job at
the default 10× stake multiplier (`orchestrator.go:257-262`):

| Leg | Source | Amount (gwei) | Amount (ETH) |
|---|---|---|---|
| stake | worker available stake | 10 M | 0.01 |
| gross | publisher available stake | 1 M | 0.001 |
| **total escrow** | | **11 M** | **~0.011** |

`BootstrapGenesis.s.sol` deposits `WORKING_STAKE_WEI` (default 5 ETH,
env-overridable) at genesis. At 0.011 ETH per concurrent job that
supports ~455 concurrent jobs — fine for soft-launch, **production
should pre-fund significantly more**, especially if a single EOA acts
as both publisher and worker (single-node collapse — see
`orchestrator_finalize_e2e_test.go` step 13).

When worker and publisher are distinct EOAs each pre-funds its own
side. Step 4 reverts `InsufficientStake(node, requested, available)`
when either side is short and the lock never lands.

### Gas budget

Estimates from the contracts in this tree (Anvil defaults; verify
against your deployed bytecode with `forge test --gas-report` before
sizing a production EOA):

- `Ledger.lockForJob` — ~110 K gas (~130 K worst-case path with two
  `_drawFromStake` calls).
- `Ledger.releaseFromJob` (error-path at step 5/7) — ~200 K gas including
  the simulate-then-send round-trip (`p2p/eth/ledger_eth.go:234-283`).
- `Ledger.settleJob` (only `DeferSettlement=false`) — ~150 K gas.
- `Audit.postOutcome` — ~180 K gas.

A 1000-job day at 20 gwei base fee runs ~7 ETH on mainnet — prohibitive,
which is why v1.0/v1.1 target L2s. On Base Sepolia the same day is
fractions of a cent.

The signer EOA holds no escrow, only its own gas. If it runs out, every
`lockForJob` fails at `eth_sendTransaction`, the orchestrator returns a
step-4 error, the job is rejected before the lock record exists. See
Alarm 4 for steady-state observability.

---

## Alarm: orchestrator submit rate non-zero but `adamaton_ledger_jobs_locked_total` is flat

### Symptoms

The orchestrator process is taking work (its own submit counter, wherever
the embedding daemon exports it, is climbing) but the ledger-monitor's
`adamaton_ledger_jobs_locked_total` is flat. Every `Outcome.Error` carries
a wrapped `lock_stake:` prefix — the orchestrator is failing at step 4.

### Likely causes

- **Signer EOA missing `ORCHESTRATOR_ROLE` on Ledger.** The deploy script
  grants this only to `ORCHESTRATOR_ADDRESS`; an orchestrator signer that
  differs from `SAFE_ADDRESS` needs a manual grant. Revert reason:
  `AccessControl: account 0x… is missing role 0x…`.
- **`InsufficientStake` on the worker or publisher leg.** Available stake
  is less than `value × multiplier` (worker) or `value` (publisher).
  Revert reason: `InsufficientStake(node, requested, available)`.
- **`JobIdReused`.** A retry layer is replaying a `jobID` that was already
  locked. Revert reason: `JobIdReused(jobId)`.
- **Signer EOA out of gas.** Cross-check with Alarm 4.

### Investigation

1. Grep the orchestrator logs for `lock_stake:` — the wrapped error
   preserves the original revert string.
2. Check the signer's role membership (cast appendix command 1). `false`
   is the smoking gun.
3. Check worker + publisher available stakes (cast appendix command 5).
4. Check the signer balance against the gas budget (appendix command 4).

### Recovery

- **Role missing:** from the admin EOA, run the `grantRole` cast in the
  appendix. The next submit lands; rejected jobs are lost to the caller's
  retry layer — no orphan state to clean up because the lock record only
  exists after a successful `lockForJob`.
- **`InsufficientStake`:** top up the underfunded side via
  `Ledger.depositStake{value: X}()` from that side's EOA (the contract
  attributes by `msg.sender`).
- **`JobIdReused`:** fix the caller's retry logic to mint a fresh
  `jobID` per submit.
- **Signer gas:** see Alarm 4.

---

## Alarm: `adamaton_ledger_jobs_locked_total` rising but `adamaton_audit_outcomes_total` is not

### Symptoms

The orchestrator is successfully locking on chain but the audit monitor's
`adamaton_audit_outcomes_total` is flat. Locks pile up with no
corresponding `OutcomePosted`. In `DeferSettlement=true` mode
`adamaton_finalizer_pending` also stays at 0 because the bot only
enqueues on `OutcomePosted`.

### Likely causes

- **Audit engine wedged.** Reference-compute hang or audit-goroutine
  panic. See RUNBOOK-AUDIT.md Alarm 1.
- **`VERIFIER_ROLE` not granted to the audit signer.** `Audit.postOutcome`
  reverts because the deploy script does not grant `VERIFIER_ROLE` — it
  is a manual step (see role grants table). Audit logs will surface
  `verifier key not configured` if the engine never saw the key, or a
  `hasRole` revert if the key is configured but the role is missing.
- **Audit poster RPC down.** Posts log-warn and drop; locks already on
  chain become orphans (the orchestrator's clean-release fallback can't
  call `releaseFromJob` against the on-chain ledger — see Alarm 5).
- **Compute provider failing (step 5) or audit engine errors (step 6).**
  The orchestrator attempts inline `Ledger.ReleaseFromJob(jobID, 0)` on
  error (`orchestrator.go:291-303`, `316-322`, `329-335`), but against
  the on-chain ledger this revert because the signer doesn't hold
  `AUDIT_ROLE`. The release error is logged (not propagated) and the
  lock is stranded. See Alarm 5.

### Investigation

1. Cross-check against RUNBOOK-AUDIT.md Alarm 1.
2. Confirm `VERIFIER_ROLE` is held (cast appendix command 1, swap role
   to `keccak("VERIFIER")`).
3. Audit ledger event log for orphans: `StakeLocked` events with no
   matching `OutcomePosted` within ~minutes.

### Recovery

- **Audit engine wedged:** RUNBOOK-AUDIT.md Alarm 1.
- **`VERIFIER_ROLE` missing:** appendix command 8.
- **Orphaned locks:** no automatic cleanup in v1.1 — operator calls
  `Ledger.releaseFromJob(jobID, 0)` manually for each orphan (appendix
  command 11). Identify orphans by intersecting the `StakeLocked` event
  set with the inverse of the `OutcomePosted` set over the same block
  range.

---

## Alarm: outcome posts rising but `adamaton_finalizer_attempts_total{result="other_revert"}` is rising too

### Symptoms

Outcomes are posting cleanly (`adamaton_audit_outcomes_total` climbing),
but the finalize-bot reverts on every attempt. The `other_revert` bucket
grows in step with `outcomes_total`, lagged by `DISPUTE_WINDOW = 24h`.
Settlement metrics (`adamaton_ledger_jobs_settled_total`,
`adamaton_ledger_jobs_slashed_total`) stay flat.

### Likely causes

- **Orchestrator running with `DeferSettlement: false` against the
  on-chain ledger AND the orchestrator's signer has been granted
  `AUDIT_ROLE` (worked around the default role layout).** The
  orchestrator's step 8 calls `Ledger.SettleJob` or `Ledger.ReleaseFromJob`
  inline, consuming the lock immediately; when the finalize-bot tries
  `Audit.finalize(jobID)` after the dispute window, `Audit.finalize`
  calls `Ledger.settleJob` again and reverts with `UnknownJob`. The bot
  logs `other_revert` because the reason is neither `WindowOpen` nor
  `AlreadyFinalized`. **This is the canonical 8.0→8.1 migration
  hazard** — see `orchestrator.go:374-381` for the explicit warning.
  Note: without an explicit `AUDIT_ROLE` grant to the orchestrator
  signer (the default), `DeferSettlement: false` against the on-chain
  ledger fails at step 8 with an AccessControl revert and never reaches
  this race; the orchestrator simply rejects every job. That's a
  different alarm (it surfaces as a step-`settle:` / step-`release:`
  error spike rather than as `other_revert` from the bot).
- **Mixed orchestrator fleet** — one process still v1.0
  (`DeferSettlement: false`), another v1.1 (`DeferSettlement: true`).
- **Lock was manually released** post-outcome (e.g. orphan cleanup
  script run between OutcomePosted and the bot's `finalize`).

### Investigation

1. Confirm the orchestrator's config — `DeferSettlement: false` with an
   active finalize-bot is the classic misconfiguration. The embedding
   daemon typically logs the `OrchestratorConfig` at startup.
2. Simulate the failing finalize to see the exact revert:
   ```bash
   cast call "$AUDIT" "finalize(bytes32)" "$JOB" \
     --from "$BOT_SIGNER" --rpc-url "$RPC"
   ```
   Expect `Ledger.UnknownJob(jobId)` or similar.
3. Check the lock record (appendix command 2). All zeros → lock was
   consumed; inline settle is the suspect.

### Recovery

1. Flip `DeferSettlement` to `true` and restart the orchestrator. New
   jobs defer; already-inline-settled jobs are settled in the ledger
   but not marked `Audit.finalized`.
2. For the backlog stuck in `Finalizer.Pending()`: no on-chain marker
   exists for already-settled outcomes. Drop via `--from-block
   <recent>` restart of the finalize-bot (RUNBOOK-FINALIZER.md Alarm 2).
3. Track the `Audit.finalized=false` ∧ `Ledger.locks=empty` divergence
   for those jobs as a known 8.0→8.1 cutover artifact.

---

## Alarm: orchestrator signer's gas balance dropping below threshold

### Symptoms

`cast balance $ORCH_SIGNER` is trending toward zero. The orchestrator
logs `insufficient funds for gas` from the RPC and corresponding
`lockForJob` calls fail; submit rate drops. The embedding daemon should
export the signer balance as a Prometheus gauge (the orchestrator
library does not — `p2p/eth/signer.go` exposes the address; balance
polling is the embedder's job). `0.1 ETH` is a reasonable floor on a
Base Sepolia deployment.

### Likely causes

- **Steady gas drain not topped up** (back-of-envelope: ~350K gas/job).
- **Gas spike** on the L2 makes the per-tx cost higher than provisioned.
- **Stuck transactions** blocking the nonce queue — old pending tx at
  the signer's nonce pins the spendable balance.

### Investigation

1. Read the current balance (appendix command 4).
2. Compare local nonce to on-chain nonce; divergence implies a stuck tx.
3. Sample recent `StakeLocked` events from the signer's address to
   gauge the drain rate.

### Recovery

1. Top up from the funding wallet; the next `lockForJob` lands within a
   tick.
2. Stuck nonce → cancel-replace with a zero-value self-tx at higher gas
   price. The engine's `invalidateNonce` (`p2p/eth/signer.go`) drops
   the local cache on send failure, so a process restart usually
   re-syncs.
3. Raise the operational floor — 0.1 ETH is a starting point; pick a
   number that buys at least a day of headroom at current rates.

---

## Alarm: stranded locks accumulating (step 5/6/7 errors against on-chain ledger)

### Symptoms

`Outcome.Error` returns climbing with step prefixes `execute`, `audit`,
or `register_execute`. The orchestrator's logs carry repeated
`failed to release lock after provider error` / `failed to release lock
after audit error` warnings (`slog.Error` lines at
`orchestrator.go:291-294`, `316-319`, `329-332`). On chain, `Ledger.
locks[jobID]` records are accumulating with no matching `JobSettled` /
`JobSlashed` follow-up. Worker available stake drains over time as
locks pile up.

The orchestrator library does not export a dedicated metric for this —
**the embedding daemon should count `Outcome.Error` partitioned by
wrapped step name** (`lock_stake`, `execute`, `audit`, `register_*`;
the second `:`-delimited token of `Outcome.Error.Error()`; see the
`fmt.Errorf` wraps at `orchestrator.go:271, 295, 320, 333`).

### Why this happens

Step 5 (provider Run) and step 6 (audit) failures take the orchestrator
through `Ledger.ReleaseFromJob(jobID, 0)` for cleanup
(`orchestrator.go:291-303`). Against the **in-memory ledger** (v1.0)
this succeeds cleanly. Against the **on-chain `eth.LedgerEngine`**
(v1.1) it reverts because `Ledger.releaseFromJob` is gated by
`onlyRole(AUDIT_ROLE)` (`Ledger.sol:233`) and the orchestrator's
signer holds `ORCHESTRATOR_ROLE`, not `AUDIT_ROLE`. The release error
is logged but not propagated; the lock survives.

### Likely causes (of the underlying step 5/6 error)

- **Compute provider failing.** Worker crashed, OOM'd, model file
  corrupt.
- **Audit machinery failure** during step 6 (`SubmitJobForAudit` or
  `ForceAudit`).
- **Reference-computer regression** — cross-check
  `p2p/eth/testharness/audit_post_e2e_test.go`.

### Investigation

1. Sample `Outcome.Error` strings from the embedding daemon's logs.
2. Cross-check worker subsystem health.
3. Sample stranded locks by intersecting `StakeLocked` events with the
   inverse of `OutcomePosted ∪ JobSettled ∪ JobSlashed` over the same
   block range (the `OutcomePosted` set covers jobs that reached step
   7; the settled/slashed sets cover jobs that ultimately settled).

### Recovery

- **Fix the upstream subsystem** (provider, audit). The orchestrator
  cannot recover the stranded locks on its own.
- **Sweep the orphans via the v1.2 admin force-release**
  (`Ledger.adminReleaseFromJob(jobID, reasonHash)`). Callable by any
  address holding `DEFAULT_ADMIN_ROLE` — the operator's admin EOA in
  v1.0/v1.1 deployments. Refunds both worker stake and publisher gross
  to their available balances; no slash, no settle, no tax. Emits
  `LockAdminReleased(jobId, worker, publisher, stakeWei, grossWei,
  reasonHash)` for audit trail. Use `cast send` directly:
  ```bash
  REASON=$(cast keccak "provider_error")
  cast send "$LEDGER" "adminReleaseFromJob(bytes32,bytes32)" \
      "$JOB_ID" "$REASON" \
      --account admin --rpc-url "$RPC"
  ```
  Or from Go via `eth.LedgerEngine.AdminReleaseFromJob(jobID, reason)`.
- The v1.0 fallback (orchestrator-side `releaseFromJob` via an
  `AUDIT_ROLE` holder) is still available if the operator chose to
  grant that role, but the admin path above is the recommended one for
  v1.2+ since it doesn't conflate "admin recovery" with "audit-driven
  settlement".
- **Audit failures:** RUNBOOK-AUDIT.md.
- **Add the per-step metric** at the embed site.

---

## Alarm: severity → slash fraction divergence (Go vs. Solidity)

### Symptoms

For a slash-path job submitted with `DeferSettlement=true`, on-chain
`Ledger.JobSlashed.slashFractionBps` does not match
`Outcome.SlashFraction * 10000`. Most visible at boundary severities
(0.3, 0.7, 1.0).

### Likely causes

- **Mapping drift.** Orchestrator's
  `severityToSlashFraction(severity float64) float64`
  (`p2p/orchestrator/orchestrator.go:648`) does:
  ```
  severity <= 0          -> 0
  0 < severity < 0.3     -> severity
  0.3 <= severity < 0.7  -> 0.5 + severity/2
  severity >= 0.7        -> 1.0
  ```
  The Solidity counterpart inside `Audit.finalize` clamps and converts
  to basis points; any band-edge or coefficient drift propagates
  straight through.
- **Float-to-bps rounding.** Go computes a float then `FloatToBps`
  (`p2p/eth/units.go`) converts; Solidity is fixed-point throughout.
  Off-by-one bps at the rounding boundary is expected.
- **Stale ABI bindings.** Upgraded `Audit` with a changed mapping that
  has not been re-abigen'd into Go.

### Investigation

1. Pull the recorded outcome's `severityBps` (cast appendix command 3,
   field 5). Convert and run the Go mapping against it.
2. Pull on-chain `JobSlashed.slashFractionBps` from the log.
3. **Reference the parity test:**
   `p2p/eth/testharness/severity_parity_e2e_test.go` (added as a Phase
   8.1 follow-up in parallel with this runbook) exercises the boundary
   severities on Anvil. Test failing → mapping has drifted. Test
   passing but production diverging → stale bindings or stale deployed
   contract.

### Recovery

- **Drift:** ticket against `p2p/orchestrator` (cheap fix) or
  `contracts/src/Audit.sol` (canonical fix); parity test pins the fix.
- **Rounding boundary:** tolerate the ±1 bps and document it for
  downstream consumers.
- **Stale ABI:** re-run `contracts/script/export-abi.sh`, regenerate
  `p2p/eth/abigen/`, redeploy.

---

## Appendix: useful `cast` calls

These assume `$RPC` is set, `$LEDGER` is the deployed Ledger proxy,
`$AUDIT` is the deployed Audit proxy, `$SIGNER` is the orchestrator's
signer EOA, and `$JOB` is a `0x`-prefixed bytes32 jobID (the
`keccak256` of the off-chain `types.JobID` string — see
`jobIDToBytes32` in `p2p/eth/audit_eth.go`).

```bash
# 1. Confirm the orchestrator signer holds ORCHESTRATOR_ROLE on the Ledger.
cast call "$LEDGER" "hasRole(bytes32,address)(bool)" \
  "$(cast keccak "ORCHESTRATOR")" "$SIGNER" --rpc-url "$RPC"

# 2. Inspect the on-chain lock record for a jobID. Returns
#    (worker, publisher, stakeWei, grossWei). All-zero values indicate
#    the lock has been consumed (settled or released) or never existed.
cast call "$LEDGER" \
  "locks(bytes32)(address,address,uint256,uint256)" \
  "$JOB" --rpc-url "$RPC"

# 3. Inspect the on-chain outcome for a jobID. Returns
#    (jobId, worker, similarityBps, pass, severityBps, postedAt, finalizesAt).
cast call "$AUDIT" \
  "outcomes(bytes32)(bytes32,address,uint16,bool,int16,uint64,uint64)" \
  "$JOB" --rpc-url "$RPC"

# 4. Signer balance — gas reserve.
cast balance "$SIGNER" --rpc-url "$RPC"

# 5. Worker / publisher available stake (escrow budget).
cast call "$LEDGER" "getStake(address)((uint256,uint256))" \
  "$WORKER" --rpc-url "$RPC"
cast call "$LEDGER" "getStake(address)((uint256,uint256))" \
  "$PUBLISHER" --rpc-url "$RPC"

# 6. Grant ORCHESTRATOR_ROLE to an additional orchestrator signer.
#    Must be called from an address holding DEFAULT_ADMIN_ROLE (the Safe).
cast send "$LEDGER" "grantRole(bytes32,address)" \
  "$(cast keccak "ORCHESTRATOR")" "$NEW_SIGNER" \
  --account admin --rpc-url "$RPC"

# 7. Grant the matching role on Federation (orchestrator credit lines).
cast send "$FEDERATION" "grantRole(bytes32,address)" \
  "$(cast keccak "ORCHESTRATOR")" "$NEW_SIGNER" \
  --account admin --rpc-url "$RPC"

# 8. Grant VERIFIER_ROLE on Audit (audit signer; required for postOutcome).
cast send "$AUDIT" "grantRole(bytes32,address)" \
  "$(cast keccak "VERIFIER")" "$VERIFIER_SIGNER" \
  --account admin --rpc-url "$RPC"

# 9. Top up the signer's working stake (the EOA itself must broadcast).
#    msg.sender is credited; the amount is opts.Value in wei.
cast send "$LEDGER" "depositStake()" --value 1ether \
  --account orchestrator --rpc-url "$RPC"

# 10. Simulate a step-4 lockForJob to see the exact revert reason without
#     sending a tx. Useful when the orchestrator's logs only say "step
#     lock_stake errored".
cast call "$LEDGER" \
  "lockForJob(address,address,bytes32,uint256,uint256)" \
  "$WORKER" "$PUBLISHER" "$JOB" "$STAKE_WEI" "$GROSS_WEI" \
  --from "$SIGNER" --rpc-url "$RPC"

# 11. Force-release a stranded lock (v1.2). For locks created but
#     never audited (orchestrator bailed pre-audit). Caller must hold
#     DEFAULT_ADMIN_ROLE on Ledger. Both worker stake and publisher
#     gross are refunded to their available balances; no slash, no
#     settle, no tax. reasonHash is keccak256 of an arbitrary ASCII
#     tag for the LockAdminReleased event (audit-trail only — the
#     contract does not interpret it).
REASON=$(cast keccak "provider_error")
cast send "$LEDGER" "adminReleaseFromJob(bytes32,bytes32)" \
  "$JOB" "$REASON" --account admin --rpc-url "$RPC"
```

`cast` is part of [foundry](https://book.getfoundry.sh/); install with
`foundryup` on any operator host. The Ledger getters above (`locks`,
`getStake`) match the abigen bindings at `p2p/eth/abigen/ledger.go`
(`Locks` at line 662; `GetStake` nearby). If the contract is upgraded
the abi may shift — verify the binding signature before relying on the
call.

---

## Relationships to the other v1.0 / v1.1 daemons

The orchestrator is the upstream source of every event the monitoring
constellation observes. Each downstream daemon has a metric that
should track the orchestrator's submit rate within a known offset.

- **`audit-monitor`** (default `:9275`, RUNBOOK-AUDIT.md) — observes
  `OutcomePosted` events on chain. Cross-reference:
  `adamaton_audit_outcomes_total` should track the orchestrator's job
  submit rate with at most a few-second lag (the time between step 4
  lockForJob landing and step 6 audit posting). A gap indicates the
  audit pipeline is wedged (Alarm 2 of this runbook → RUNBOOK-AUDIT.md
  Alarm 1).

- **`ledger-monitor`** (default `:9277`) — observes `StakeLocked`,
  `JobSettled`, `JobSlashed`, `JobReleased` events. Cross-reference:
  `adamaton_ledger_jobs_locked_total` is the canonical "step 4 of the
  orchestrator succeeded" signal. In `DeferSettlement=true` mode,
  `jobs_settled_total` and `jobs_slashed_total` are driven not by the
  orchestrator but by the finalize-bot 24h later — so a 24h offset
  between locks and settles is expected and correct.

- **`federation-monitor`** (default `:9276`, RUNBOOK-FEDERATION.md) —
  observes on-chain `Federation.RepUpdated` events. In v1.1, these are
  emitted by `Federation.onAuditOutcome` which is called from inside
  `Audit.finalize`, so on-chain reputation updates lag locks by
  `DISPUTE_WINDOW`. Cross-reference:
  `adamaton_federation_reputation_updates_total` should track the
  orchestrator's submit rate with a 24h delay in `DeferSettlement=true`
  mode. The orchestrator's own step 10 (`Federation.OnAuditOutcome` at
  `orchestrator.go:461-467`) runs against the **in-memory** federation
  engine in both modes — it doesn't emit on-chain events and isn't
  visible to federation-monitor.

- **`finalize-bot`** (RUNBOOK-FINALIZER.md) — closes the v1.1 loop. The
  bot is the runtime that actually completes the settlement path the
  orchestrator deferred. Cross-reference: `adamaton_finalizer_pending`
  should track the orchestrator's lock rate over the dispute window
  (one outcome enters pending per lock; outcomes leave pending 24h
  later after `Tick()` finalizes them). A persistent `pending > 0`
  past the window points at one of: bot signer out of gas
  (RUNBOOK-FINALIZER.md Alarm 1), `UnknownJob` revert because the
  orchestrator was misconfigured `DeferSettlement: false` (Alarm 3 of
  this runbook), or bot RPC degraded.

A useful four-monitor sanity check: at steady state, the ratio
```
ledger.jobs_locked_total : audit.outcomes_total : finalizer.attempts_total{result="success"}
```
should converge to `1 : 1 : 1` with the audit lag being seconds and
the finalize lag being one dispute window (`24h` on Sepolia
production). Any monitor lagging out of that pattern points at a
specific subsystem; this runbook's alarms map each pattern to a
likely cause.

---

## v1.0 vs v1.1 readiness gate

The orchestrator can run in either mode independently per-process. The
choice is a single config field: `OrchestratorConfig.DeferSettlement`.

### `DeferSettlement: false` — v1.0 / inline settle

- Submit() runs all twelve steps end-to-end. Step 8 calls
  `Ledger.SettleJob` (clean path) or `Ledger.ReleaseFromJob` (slash
  path) **inline before returning**.
- This mode requires the in-memory `p2p/ledger.Engine` (v1.0). Against
  the on-chain `eth.LedgerEngine`, `settleJob` and `releaseFromJob` are
  gated by `onlyRole(AUDIT_ROLE)` (`Ledger.sol:233, 276`) which the
  orchestrator's signer does not hold — every step 8 inline call
  reverts. An operator could grant `AUDIT_ROLE` to the orchestrator
  signer as a workaround, but then they collide with a running
  finalize-bot (Alarm 3).
- `Outcome.PaidToWorker` and `Outcome.Slashed` are populated on return.
- All settlement-derived telemetry (`job_settled`, `job_slashed`) is
  emitted by the orchestrator process itself
  (`orchestrator.go:483-501`).
- Required infra: a running orchestrator process, no finalize-bot, and
  an in-memory Ledger.

### `DeferSettlement: true` — v1.1 / finalize-bot settles

- Submit() runs through step 7 (audit outcome posted on chain). Step 8
  is **skipped**. `Outcome.SettlementPending = true`;
  `Outcome.PaidToWorker = 0`; `Outcome.Slashed = 0`. The audit outcome
  is on chain and `Ledger.locks[jobID]` is populated.
- The finalize-bot (`cmd/finalize-bot/`) MUST be running and
  configured against the same Audit address. It picks up the
  `OutcomePosted` event, waits for the dispute window
  (`Audit.DISPUTE_WINDOW = 86400` seconds = 24h), and calls
  `Audit.finalize(jobID)`. The contract's `finalize` invokes
  `Ledger.settleJob` or `Ledger.releaseFromJob` on chain. See
  RUNBOOK-FINALIZER.md for the bot side.
- Worker payouts therefore **lag by ~24h**. Off-chain consumers that
  need a faster signal must observe `Outcome.Audit.Pass` directly and
  accept that final settlement amounts are only known once
  `JobSettled` / `JobSlashed` lands on chain.
- `job_settled` / `job_slashed` telemetry is **suppressed** in the
  orchestrator process (`orchestrator.go:482-502` — emitting these
  with `Slashed=0` would mislead downstream observers). The
  ledger-monitor and audit-monitor are the authoritative sources for
  the terminal settlement events.
- Credit repay (step 8.5) still runs at orchestrator time because
  credit is an off-chain federation concept; the repay amount is
  computed from the inferred `slashFraction` and applied to the
  in-memory Federation engine.
- Required infra: a running orchestrator process AND a running
  finalize-bot, both pointing at the same Audit address.

### Migration path

The two modes can be migrated **incrementally per orchestrator
process**. There is no contract change between modes — the difference
lives entirely in the orchestrator's Go config.

1. Stand up the finalize-bot (RUNBOOK-FINALIZER.md). Confirm `/health`
   200 and `pending == 0`.
2. Stop the orchestrator process. Flip `DeferSettlement: false → true`
   in its config. Restart.
3. Submit a test job; confirm `Outcome.SettlementPending == true` and
   `Ledger.locks[jobID]` is populated on chain via the cast appendix.
4. Wait `DISPUTE_WINDOW` (24h on production; `evm_increaseTime` on
   Anvil — see `skipTimeFin` in the e2e test).
5. Confirm the finalize-bot picks up the outcome and `Audit.finalized
   (jobID) == true` after one bot tick.
6. Roll out to remaining orchestrator processes one at a time. **Never
   run a v1.0-mode orchestrator and the finalize-bot against the same
   `Audit` contract simultaneously** — Alarm 3 will fire steadily.

The reverse migration (v1.1 → v1.0) requires stopping the finalize-bot
first to avoid the same race, then flipping the orchestrator config
back. In practice nobody runs the reverse migration in production; it
exists only as a rollback path.
