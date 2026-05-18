# ADR-002: Phase 8.2 — Stealth-address payments

**Status:** Proposed
**Date:** 2026-05-18
**Author:** sirus20x6
**Phase:** 8.2 (v1.1 follow-on; landing across multiple PRs)

## Context

Every Adamaton payment in v1.0 lands on the worker's well-known EOA. The
worker's address appears verbatim in three contracts:

- `Audit.OutcomePosted(jobId, worker, …)` — public job ↔ worker link
- `Ledger.StakeLocked(jobId, worker, publisher, …)` — public escrow link
- `Ledger.JobSettled(jobId, paid, …)` — public payment to `availableWei[worker]`

A passive indexer (federation-monitor / audit-monitor / ledger-monitor,
or any third party) trivially reconstructs:

1. **Which jobs each worker performed** (job-history correlation).
2. **How much each worker has earned** (total settled into their EOA).
3. **Which publishers paid which workers** (publisher↔worker graph).

For a network whose entire premise is censorship resistance + provider
anonymity, this is a critical privacy gap. Workers cannot accept
sensitive jobs (medical imaging, legal discovery, private compute)
because their public ledger of past work is fully linkable.

The Registry contract has reserved storage and a `StealthMetaAddressUpdated`
event slot since v1.0 (Registry.sol:32). Phase 8.2 fills that storage
slot, adds the per-payment announcement primitive, and routes settlement
through it.

## Decision

Adopt the ERC-5564 / ERC-6538 stealth-address family with a single
in-house registry contract `StealthAnnouncer.sol`. Workers register a
stealth meta-address once (via the existing `Registry.setStealthMetaAddress`
call); publishers derive a fresh stealth address per job; settlement
pays to the stealth address and emits an `Announce` event so the worker
can scan + recover.

### Cryptographic recipe (ERC-5564 SECP256k1 scheme `0x00`)

Worker holds two `secp256k1` keypairs at all times:

- **Spending key** `(s, S = s·G)` — controls funds at every derived
  stealth address. Kept cold; never touches the indexer.
- **Viewing key** `(v, V = v·G)` — read-only scanner. Distributed to
  the worker's own indexer / mobile wallet. Compromise of `v` reveals
  incoming payment graph but does NOT let the holder spend.

Meta-address (66 bytes): `S_compressed‖V_compressed` (each 33 bytes).
Encoded with `st:eth:` prefix per ERC-6538 when displayed, stored as
raw `bytes` in `Registry._stealthMetaAddress`.

**Publisher derivation** (single job):

```
1. Sample ephemeral keypair (e, E = e·G).
2. Shared secret  s_h = h(e · V)              -- ECDH with viewing pubkey
3. Stealth pubkey  P  = S + s_h · G           -- add to spending pubkey
4. Stealth address st = keccak256(P)[12:32]
5. View tag        vt = h(e · V)[0]           -- 1-byte cheap filter
```

The publisher sends payment to `st` and emits `Announce(st, e, vt)`.

**Worker scan** (against view key `v`):

```
1. For each Announce(st, E, vt):
   a. compute s_h = h(v · E)
   b. if s_h[0] != vt: skip                   -- 1/256 false-positive rate
   c. compute P = S + s_h · G
   d. compute st' = keccak256(P)[12:32]
   e. if st' == st: this payment is mine
2. Spending key for st = s + s_h               -- only the worker can compute
```

The view-tag short-circuits 255/256 announcements without an ECMul.
Real-world scans process millions of announcements in seconds.

### Contract changes

**1. New: `contracts/src/StealthAnnouncer.sol`** (this PR)

Standalone announcer; no role gating; anyone may emit.

```solidity
event Announce(
    uint256 indexed schemeId,
    address indexed stealthAddress,
    address indexed caller,
    bytes ephemeralPubKey,
    bytes metadata
);
function announce(uint256 schemeId, address stealthAddress,
                  bytes calldata ephemeralPubKey,
                  bytes calldata metadata) external;
```

Modeled on ERC-5564 with one deviation: `caller` is indexed so workers'
indexers can pre-filter by trusted publishers. `schemeId` is reserved
(only `0x01` defined — SECP256k1) so future schemes (BLS, Curve25519
for ZK-friendly hashes) can slot in without redeploy.

**2. Follow-on: `Ledger.settleJobToStealth(...)`** (separate PR, requires UUPS upgrade)

New settlement path. Same accounting as `settleJob` but the payment
goes to a caller-specified stealth address + the function fires
`StealthAnnouncer.announce(0x01, st, ephemeralPubKey, metadata)` in
the same tx.

```solidity
function settleJobToStealth(
    bytes32 jobId,
    address stealthAddress,
    bytes calldata ephemeralPubKey,
    bytes calldata metadata,
    uint16 poolTaxBps
) external onlyRole(ORCHESTRATOR_ROLE) returns (uint256 paidWei);
```

The publisher (or orchestrator on their behalf) provides
`stealthAddress` and `ephemeralPubKey`; the Ledger transfers `paidWei`
to `availableWei[stealthAddress]`. **The stealth address is treated as
an arbitrary EOA by the Ledger**; the worker's recovery flow is
off-chain.

**3. Follow-on: `Audit.postOutcomeToStealth(...)`** (TBD; lower priority)

Audit currently emits `OutcomePosted(jobId, worker, …)` with the worker's
EOA. To prevent job↔worker linkage, replace `worker` with `stealthAddressForOutcome`
in a new event variant. The Audit contract knows the worker's EOA at
`lockForJob` time but can erase it by the postOutcome step using
publisher-supplied ephemeral data. **Decision deferred to Phase 8.3 —
the audit outcome is less load-bearing for linkability than payments,
and the engineering cost is much higher (verifier signatures already
bind to the worker EOA via the AuditDomain hash).**

### Off-chain flow

**Worker bootstrap** (one-time):

1. Generate `(s, S)` and `(v, V)` via `adamaton-wallet stealth gen`.
2. Store `s` cold (hardware wallet, encrypted file, MPC); store `v`
   on the indexer host.
3. Publish meta-address: `Registry.setStealthMetaAddress(tokenId,
   abi.encodePacked(S, V))`. Costs ~50k gas one-time.

**Publisher per-job** (orchestrator-driven):

1. Read `Registry.stealthMetaAddressOf(workerTokenId)` → decode `(S, V)`.
2. Sample ephemeral `(e, E)`.
3. Compute stealth address + view tag.
4. Submit job via orchestrator. Orchestrator's settlement path uses
   `Ledger.settleJobToStealth(jobId, st, E, metadata, poolTaxBps)`.

**Worker recovery** (background):

1. `adamaton-wallet stealth scan --viewing-key=…` subscribes to
   `StealthAnnouncer.Announce`.
2. For each match, the wallet:
   a. Records `(st, e, s_h)` to an encrypted local index.
   b. Optionally auto-sweeps `availableWei[st]` to a hot wallet using
      the recovered spending key `s + s_h`.

### Indexer changes

Extend `core/p2p/eth/ledgermonitor` (or add a new
`core/p2p/eth/stealthmonitor`) to subscribe to `Announce` events:

- New endpoint `/announcements` — paginated raw event list (no
  decryption; serves the worker's own scanner).
- New count field `announcements_count` on `/health`.
- The frontend Network section gains a 9th card: **Stealth announcements**
  (raw count + recent N for operator-visible activity).

Workers do their own decryption client-side; the public indexer never
sees the viewing key.

### Phased rollout

1. **PR 1 (this PR)**: `StealthAnnouncer.sol` skeleton +
   `IStealthAnnouncer.sol` interface + deploy script entry + unit
   tests. No Ledger / Audit changes.
2. **PR 2**: `adamaton-wallet stealth gen|publish|scan|sweep` CLI in
   `core/cmd/adamaton-wallet/`. Compatible with the announcer above
   but doesn't yet integrate with the Ledger payment path.
3. **PR 3**: stealthmonitor daemon (modeled on the existing
   audit/ledger/federation monitors) + frontend Stealth-announcements
   subpage.
4. **PR 4**: `Ledger.settleJobToStealth` via UUPS upgrade. Requires a
   storage-layout-preserving impl bump on the canonical Sepolia
   deployment; coordinated with a migration script that re-routes
   in-flight jobs.
5. **PR 5**: Orchestrator integration — `OrchestratorConfig.StealthMode bool`
   that drives publishers to use the stealth path automatically.

PRs 1–3 are independent and can land in any order. PRs 4–5 are
sequential and require coordinated test-net redeploy.

## Consequences

**Positive:**

- Worker job history fully unlinked from EOA. Passive observation
  shows only "anonymous EOA `st` received `N wei`".
- Backward-compatible with v1.0 — `settleJob` keeps working for
  workers who haven't published a meta-address. Stealth is opt-in.
- The ERC-5564 family is well-studied and has reference
  implementations from the Ethereum Foundation; no novel cryptography.
- Phase 8.3 (ZK reputation proofs) builds on this — the worker's
  reputation update event can also be re-routed through stealth so
  reputation lineage is not directly graph-walkable.

**Negative:**

- Workers must run a scanner (or trust someone else's). Mobile-grade
  scan cost is fine (~10ms per Announce event with view-tag); a
  worker that goes offline for a month has at most a few seconds of
  catchup.
- Gas overhead per settlement: ~30k more for the Announce emit plus
  the stealth-address transfer (vs. direct transfer to `worker`).
  On Sepolia at 0.02 gwei this is ~$0.0000006; on mainnet at 30 gwei
  it's ~$0.027. Acceptable.
- The `s + s_h` recovery secret is a one-time spending key — workers
  who let it sit accumulate a graph of stealth addresses linkable
  back to their hot wallet at sweep time. Best practice: sweep to a
  fresh address per job, OR use a stealth-aware DEX route. Wallet
  tooling can automate this.
- Auditing settled payments to a worker becomes harder — by design.
  The federation-monitor's `donations_total_wei` and similar
  reputation-shaping accumulators move to the worker's
  view-key-decrypted local index instead of the public ledger.
  Federation logic that depends on public payment history needs a
  zero-knowledge replacement (the Phase 8.3 ZK reputation work).

**Neutral:**

- The orchestrator CLI from PR #30 will not gain a `--stealth` flag
  until PR 5 lands; the existing single-shot smoke flow continues to
  use the direct-settle path.
- The finalize-bot daemon needs no changes — it just calls
  `Audit.finalize(jobId)` which routes back through `Ledger`; whichever
  settle path the orchestrator chose at `lockForJob` time persists
  into the lock record and is re-used by finalize.

## References

- [ERC-5564: Stealth addresses](https://eips.ethereum.org/EIPS/eip-5564)
- [ERC-6538: Stealth meta-address registry](https://eips.ethereum.org/EIPS/eip-6538)
- `contracts/src/Registry.sol:32` — reserved storage slot
- `contracts/src/Registry.sol:143` — existing `setStealthMetaAddress`
- `core/deploy/v1/sepolia/PRIVACY.md` — current v1.0 privacy contract
  (which Phase 8.2 fills the biggest hole in)
