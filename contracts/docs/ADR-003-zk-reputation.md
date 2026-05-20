# ADR-003: Phase 8.3 — ZK reputation proofs

**Status:** Proposed
**Date:** 2026-05-18
**Author:** sirus20x6
**Phase:** 8.3 (v1.2 architectural lift; landing across multiple PRs)

## Context

Phase 8.2 unlinked **payments**: a worker's earnings are no longer
traceable to their EOA on-chain. But the worker's **reputation
lineage** is still entirely public.

Today (post Phase 8.2):

- `Federation.RepUpdated` events tag each reputation delta with the
  worker's EOA. audit-monitor + federation-monitor index this.
- `Audit.OutcomePosted` events name the worker on every audit.
- Anyone can reconstruct, for any worker EOA:
  1. The exact list of jobs they performed.
  2. Whether each one passed, the similarity score, the severity.
  3. Their full earned-score trajectory.

This is the "reputation graph leak". A worker who builds reputation on
public benign work has it permanently tied to their EOA — they can
never accept a sensitive job without retroactively linking the
sensitive work to the public history. Phase 8.2's stealth payments
help on the *settlement* side, but the orchestrator's rep-check
**reads `Federation.effectiveReputationCap(worker_eoa)`** — the
public-graph EOA is still the gating identity.

The Registry contract has had a reserved storage slot for this work
since v1.0:

```solidity
// contracts/src/Registry.sol:31
mapping(uint256 tokenId => bytes32) private _commitmentRoot;
```

with a public getter/setter + `CommitmentRootUpdated` event already in
place. Phase 8.3 fills this slot with semantics.

## Decision

Replace the orchestrator's public-EOA reputation check with a
zero-knowledge proof that the worker **possesses** enough qualifying
audit outcomes, without revealing which.

The worker maintains an off-chain Merkle commitment tree of their
own audit-outcome leaves. The tree's root sits on-chain at
`Registry.commitmentRootOf(tokenId)`. To accept a job, the worker
generates a Groth16 proof: "I know a subset of N leaves committed
under root R, where each leaf is a valid Audit-signed pass, and the
sum of severities is ≤ S." The orchestrator calls
`IReputationVerifier.verify(proof, publicInputs)`; no observer
(including the orchestrator) learns which audits were used.

### Proving system: Groth16

Three candidates considered:

|                    | Proof size | Verify gas | Trusted setup     |
|--------------------|-----------:|-----------:|-------------------|
| **Groth16**        | ~200 B     | ~200 k     | per-circuit       |
| PLONK              | ~500 B     | ~300 k     | universal (KZG)   |
| Nova / SuperNova   | ~10 kB     | ~1 M       | no setup needed   |

**Chosen: Groth16.** Workers prove reputation on **every job
submission** in v1.2's expected flow, so per-proof gas dominates. The
per-circuit trusted setup is a one-time event (we run our own
contributors-only ceremony or piggyback on a public ceremony like
zkREPL's Powers-of-Tau if the circuit fits its degree bound), and the
circuit shape is frozen as part of this ADR — future tweaks become a
new circuit + new verifier contract address, deployed in parallel.

If a setup ceremony becomes operationally infeasible we fall back to
PLONK (universal trusted setup + the per-circuit work is just the
preprocessing). That's a ~50% gas increase per proof — acceptable but
real.

Nova is ruled out for v1.2: its per-proof bytes blow past Sepolia tx
budget and on-chain verification is impractical without recursion
support that EVM doesn't expose cheaply.

### Hash function: Poseidon (REVISED 2026-05-19)

The original draft of this ADR used keccak256 for both the leaf hash
and the Merkle-tree pair hash, with a note that Poseidon was "v1.3
work". Implementation of the circuit forced the issue earlier: a
keccak gadget in circom is ~150k constraints, and the reputation
circuit needs ~336 hashes (16 leaves × 20-deep Merkle paths). That's
~50M constraints — ~200× over the Powers-of-Tau pot18 ceiling and
impractical to set up or prove.

**Decision: Poseidon over bn254.** ~150 constraints/hash → the whole
circuit lands around ~300k constraints, comfortably inside pot18. The
cost: Poseidon ≠ keccak, so the on-chain Audit leaf emission and the
Go-side leaf/tree hashing must ALSO use Poseidon. Migration is staged
as PRs 4b-1 … 4b-3 (see rollout). Go-side Poseidon comes from
`github.com/iden3/go-iden3-crypto/poseidon` (the canonical bn254
implementation, matching circomlib's `poseidon.circom` + the
generated Solidity verifier).

### Leaf authenticity: chain-side audit accumulator + nullifier (REVISED 2026-05-19)

The original draft had each worker maintain their OWN Merkle tree and
the circuit prove inclusion against the worker's
`Registry.commitmentRoot`. That is **unsound**: a malicious worker
can insert fabricated leaves into their own tree and prove against
them — the circuit only checks "this leaf is in MY tree", not "an
Audit verifier attested this leaf". There is no cryptographic barrier
to inventing reputation.

Two fixes were weighed:

- **(a) Verify verifier ECDSA signatures inside the circuit.** Sound,
  but secp256k1 ECDSA in a circom circuit is ~1M constraints per
  signature; 16 leaves × 2-of-N quorum = ~32M constraints. Back over
  the ceiling.

- **(b) Chain-side audit accumulator + Semaphore-style nullifier.**
  Chosen. The Audit contract maintains a single global incremental
  Merkle tree of every leaf it has ever emitted (the "audit
  accumulator"). The contract is the trusted attester — a leaf is in
  the accumulator IFF the Audit contract put it there after the
  verifier-quorum check that already gates `postOutcome`. Workers
  prove inclusion in the GLOBAL accumulator, not a self-maintained
  tree. Privacy is preserved with a worker-identity commitment +
  nullifier so the verifier learns neither which worker nor which
  leaves.

Under (b), `Registry.commitmentRoot` is repurposed: it no longer holds
a per-worker tree root. Instead the worker's identity token stores an
**identity commitment** `idComm = Poseidon(idSecret, idTrapdoor)`
(Semaphore convention). Audit outcomes are attributed to `idComm`
rather than the worker EOA, so the public chain shows audits against
opaque commitments, not addresses.

### Circuit shape (REVISED)

```
public inputs:
    accumulatorRoot  : field     // Audit contract's current audit-tree root
    minAuditedPasses : uint8     // predicate: "I have ≥ this many passes"
    maxSeverityBps   : uint16    // predicate: "sum of severity bps ≤ this"
    contextHash      : field     // domain separation (binds proof to one job)
    nullifierHash    : field     // Poseidon(idNullifier, contextHash) — prevents
                                 // proof reuse for the same job; published so
                                 // the verifier contract can store-and-reject
                                 // duplicates.

private inputs:
    idSecret         : field             // worker's Semaphore identity secret
    idTrapdoor       : field             // worker's Semaphore identity trapdoor
    // per included leaf i in 0..maxN-1:
    jobId_i          : field
    pass_i           : bool
    severityBps_i    : field
    leafIndex_i      : uint               // position in the accumulator
    merklePath_i     : field[depth]
    merklePathIdx_i  : bit[depth]
    includeFlag_i    : bool

constraints:
    1. idComm = Poseidon(idSecret, idTrapdoor)
    2. For each included i:
         leaf_i = Poseidon(jobId_i, idComm, pass_i, severityBps_i)
         MerkleVerify(leaf_i, merklePath_i, merklePathIdx_i, accumulatorRoot) == 1
         pass_i == 1
         0 ≤ severityBps_i ≤ 10000
    3. count(includeFlag_i) ≥ minAuditedPasses
    4. sum(includeFlag_i × severityBps_i) ≤ maxSeverityBps
    5. leafIndex_i pairwise distinct across included slots (no double-count)
    6. nullifierHash == Poseidon(idSecret, contextHash)  (replay guard)
    7. contextHash is a pass-through public output the verifier re-derives
```

The leaf binds to `idComm` (NOT the worker EOA), so an observer
correlating the accumulator can't map a leaf to a worker without the
identity secret. The nullifier makes a proof single-use per
`contextHash` (one job); the verifier contract records spent
nullifiers and rejects replays.

Tree depth fixed at 20 (1M leaves; well past v1.x scale). maxN fixed
at 16 per proof. Padding slots set `includeFlag_i = 0`; the circuit
short-circuits their Merkle check via a Mux so unused slots cost
nothing in the predicate.

### Context-binding

A naïve ZK reputation proof is replayable. A worker proves "≥3 passes,
≤500 bps severity" once, then re-uses the same proof for every job
forever, even after their actual reputation drifts.

Three counters:

1. **`contextHash` public input**: the orchestrator computes
   `contextHash = keccak256(jobId, expirationBlock, verifierAddress)`
   and the worker's proof commits to that value. The verifier
   contract recomputes it. A proof minted for one job won't verify
   for another.

2. **`commitmentRoot` checked against the live Registry**: the
   on-chain verifier reads
   `Registry.commitmentRootOf(workerTokenId)` and rejects proofs
   committed against any other root. Workers must regenerate proofs
   after each tree update.

3. **Expiration block**: `contextHash` includes a soft TTL so old
   proofs are rejected even if the root didn't change. v1.2 default
   is `block.number + 256` (~50 min on mainnet, ~13 min on Sepolia).

### On-chain integration

**1. New: `contracts/src/interfaces/IReputationVerifier.sol`** (this PR)

```solidity
interface IReputationVerifier {
    /// @notice Verify a Groth16 reputation proof. Reverts on invalid;
    ///         returns true on valid.
    function verify(
        bytes calldata proof,
        bytes32 commitmentRoot,
        uint8 minAuditedPasses,
        uint16 maxSeverityBps,
        bytes32 contextHash
    ) external view returns (bool);

    /// @notice Verification key fingerprint. Off-chain consumers (the
    ///         orchestrator's rep-check, audit-monitor's correlation
    ///         view) pin against this so an unannounced verifier swap
    ///         is detectable.
    function verificationKeyHash() external view returns (bytes32);
}
```

The interface is fixed for v1.2. The implementation is generated by
`snarkjs zkey export solidityverifier` after the trusted setup
completes, then wrapped to match this interface.

**2. Phase 8.3 PR 2: Audit.sol grows the leaf hash on OutcomePosted.**

```solidity
event OutcomePosted(
    bytes32 indexed jobId,
    address indexed worker,
    bool pass,
    uint16 similarityBps,
    bytes32 leafHash  // NEW
);
```

`leafHash` is committed inside `Audit.outcomes[jobId]` so workers can
recover it via FilterLogs after the fact. Audit-monitor's
`/outcomes` endpoint also exposes it. Storage-layout safe (event
shape change, not contract state).

**3. Phase 8.3 PR 3: Registry already supports
`setCommitmentRoot(tokenId, root)` via METADATA_ROLE. No contract
changes needed.** The worker (or operator) calls this whenever they
want to update the tree. The cost is one SSTORE per update; workers
typically update lazily, batching multiple new audits into one root
bump.

**4. Phase 8.3 PR 4: Audit.sol gains a `verifyReputation` hook —
deferred to v1.3.** v1.2's orchestrator calls IReputationVerifier
directly off-chain; the verifier-on-Audit integration is a v1.3
ergonomic cleanup that lets job-acceptance be a single tx.

### Off-chain wallet integration

`adamaton-wallet reputation` subcommands (lands in Phase 8.3 PR 5):

- `reputation rebuild --audit-monitor <url> --token-id <N>` —
  Scans audit-monitor's `/outcomes`, filters to outcomes naming this
  worker, recomputes leaf hashes, rebuilds the local Merkle tree,
  prints the new root.
- `reputation publish-root --rpc <url> --key-file <path>
  --token-id <N>` — Calls `Registry.setCommitmentRoot(tokenId,
  newRoot)`.
- `reputation prove --min-passes <N> --max-severity-bps <S>
  --context-hash <0x...>` — Generates a Groth16 proof against the
  current local tree. Prints the proof bytes + public inputs.

Proving time on commodity hardware: estimated ~500 ms for
maxN=16, depth=20 (Groth16 with bn254 + circom 2). Acceptable for
interactive job submission.

### Orchestrator integration (Phase 8.3 PR 6)

`OrchestratorConfig.ZKReputationMode bool`. When true, the
orchestrator's rep-check (Step 3 in the current Submit flow) is
replaced:

```go
if cfg.ZKReputationMode {
    // Worker supplies the proof + public inputs alongside the job
    // acceptance (off the wire — not stored on-chain unless they
    // route the verify through Audit).
    ok, err := repVerifier.Verify(job.ZKProof, job.ZKPublicInputs)
    if err != nil || !ok {
        return ErrZKReputationProofRejected
    }
    // We learned: this worker has >= minPasses passing audits with
    // <= maxSeverity bps. We learned nothing about WHICH audits.
    // The orchestrator proceeds as if Federation said "rep cap
    // covers job.Value".
} else {
    // Existing v1.0 path: Federation.EffectiveReputationCap(worker).
    ...
}
```

In ZK mode the orchestrator **never reads the worker's
EffectiveReputationCap or their public history**. The worker's EOA
appears only at `lockForJob` time (stake escrow) and `commitStealth`
time (payment routing — Phase 8.2). Even those can be replaced by
stealth identities in a future phase.

## Phased rollout

1. **PR 1 (this PR)**: ADR-003 + `IReputationVerifier.sol` interface
   skeleton. No circuit, no setup, no on-chain verifier yet. Land for
   review and pin the public-input shape so PR 2's audit changes
   commit to the right leaf-hash format.

2. **PR 2**: Audit.sol grows `leafHash` on `OutcomePosted`. UUPS
   upgrade. audit-monitor's `/outcomes` JSON grows the field.

3. **PR 3**: Off-chain tools — `core/p2p/reputation/zk` Go package
   with the leaf-hash function (callable independently for tests),
   Merkle-tree builder, and a thin CLI in `cmd/adamaton-wallet
   reputation`. NO circuit yet; the prover stays stubbed.

4. **PR 4**: Circom circuit + Groth16 setup ceremony output checked
   into `core/contracts/zk/` (vkey + .zkey + .wasm). Generated
   `Verifier.sol` adapted to match `IReputationVerifier` interface.
   Foundry tests with hardcoded fixture proofs.

5. **PR 5**: `adamaton-wallet reputation prove` plumbed to the
   prover binary (snarkjs CLI under the hood, or pure-Rust gnark
   bindings if compile-cycle for circom proves painful).

6. **PR 6**: Orchestrator `ZKReputationMode` config + the rep-check
   swap. End-to-end smoke against Sepolia.

PRs 1–3 are independent; 4–6 are sequential and depend on the
trusted-setup output.

### Rollout addendum (2026-05-19) — Poseidon + accumulator migration

The keccak→Poseidon + self-tree→accumulator revisions above re-shape
the unbuilt PRs. Completed work (PRs 1, 2, 3, 4a, 6) used keccak +
the self-tree model; those are NOT wasted — the Go tree code, the
audit-monitor leaf_hash plumbing, the orchestrator ZK rep-check path,
and the IReputationVerifier interface are all hash-agnostic. The
following PRs migrate the hash + authenticity model:

- **PR 4b-1 (this PR)**: Poseidon migration, off-chain only.
  ADR revision (this section). `p2p/reputation/zk` gains
  Poseidon leaf hashing + a Poseidon Merkle tree alongside the
  keccak versions (keccak kept for the v1.2-transitional
  audit-monitor `leaf_hash` field; Poseidon is the circuit path).
  go-iden3-crypto/poseidon dependency. Test vectors.

- **PR 4b-2**: Solidity Poseidon library (generated via
  circomlibjs `poseidonContract`) + the audit accumulator: an
  incremental Merkle tree maintained by Audit.sol with a
  `leafAppended` event + `accumulatorRoot()` getter. Audit's
  outcome attribution moves from worker EOA to `idComm`. UUPS
  upgrade.

- **PR 4b-3**: The circom circuit (Poseidon + accumulator
  inclusion + Semaphore nullifier), trusted setup, generated
  `ReputationVerifier.sol` wrapped to `IReputationVerifier`,
  Foundry tests with fixture proofs.

- **PR 5** (unchanged): `adamaton-wallet reputation prove` plumbed
  to the prover.

- **PR 7** (new): Registry identity-commitment migration —
  `Registry` stores `idComm` per token; workers register their
  Semaphore identity. Supersedes the per-worker commitmentRoot
  semantics from the original draft.

## Threat model

**Attacker capabilities:**

- Full passive observation of all chain events forever.
- Run an arbitrary number of jobs as a worker themselves.
- Compromise individual verifiers' signing keys (but ≥M-of-N
  honest verifiers keep the contract safe — same model as v1.0
  audit).

**What ZK reputation protects:**

- **Job-history linkage to a worker EOA.** With ZK rep, the worker
  never reveals which jobs they performed to qualify for the next
  one. A passive observer sees only the worker's `commitmentRoot`
  changing periodically — which is uninterpretable without the
  tree.

- **Reputation-graph correlation across publishers.** Each
  publisher sees only that the worker had ≥N qualifying audits;
  publisher A and publisher B can't compare worker histories.

**What ZK reputation does NOT protect:**

- **Worker identity itself.** The worker's `tokenId` is still a
  public artifact of `Registry`. To fully unlink, you'd need
  stealth identities — out of scope here.
- **Proof linkability over time.** If a worker generates two
  proofs against the same commitmentRoot within the same block,
  the orchestrator can correlate them by the root. Mitigated by
  the `contextHash` binding (each proof is single-use for one
  job) but the root reveals that "the same worker proved twice".
- **Audit-monitor side-channels.** audit-monitor still indexes
  every OutcomePosted by worker EOA. ZK reputation hides
  reputation USE but not the audit's existence. If the worker
  cares about hiding the audit itself, they need stealth payment
  for the worker side too (settles to a stealth address that
  isn't the worker's published EOA).

**Liveness assumptions:**

- Workers must keep their off-chain Merkle tree synced. Loss of
  the tree = loss of provability (all reputation locked in the
  root, unrecoverable). Mitigation: every audit-monitor instance
  has the full history; workers can rebuild from any indexer.
- The trusted setup must be honest. If the setup transcript leaks
  the toxic waste, an attacker can forge proofs. Mitigation: run
  our own ceremony with ≥10 independent contributors, or use a
  large existing ceremony's transcript if our circuit fits.

## Open questions

1. **Slash representation in the tree?** Currently the circuit
   only counts passes. A slashed worker keeps all their pass
   leaves; their reputation doesn't degrade on a slash. v1.3-ish
   work: add a separate "slash leaf" track that increments a
   separate counter, and the predicate becomes "passes - 5×slashes
   ≥ N". Out of scope for v1.2.

2. **Tree mutability / leaf revocation?** If a verifier is
   compromised post-hoc, their attestations should be invalidated.
   v1.2 takes the simple path: workers can include any leaf they
   want, but the verifier contract checks `Audit.outcomes[jobId]`
   on a *random* leaf the proof references to confirm the audit
   wasn't later challenged or rolled back. Out of scope for PR 1
   — details in PR 4.

3. **Cross-chain reputation?** v1.2 is Sepolia-only. A worker
   moving to mainnet needs a fresh tree. Bridging reputation
   across chains is a v2 feature (likely via a separate L2 with
   different threat model).

## Consequences

**Positive:**

- Worker reputation no longer leaks per-job history.
- Composes with Phase 8.2 stealth payments — a worker can take a
  high-paying private job without it affecting their public score
  visible to other publishers.
- Verifier contract is generic — future predicates (e.g. "≥N passes
  *in category X*") slot in with new circuits at new addresses; the
  interface stays.

**Negative:**

- Trusted setup adds ceremony complexity. A botched setup means
  one circuit needs to be redone.
- ~500ms proving time means workers can't accept jobs as fast as
  v1.1 (~10-100ms decision time). For an embedding workload at 10
  jobs/sec this would be a serious bottleneck — but Adamaton's
  realistic per-worker throughput is <1 job/sec, so this is fine.
- Workers now MUST keep state (the Merkle tree). Stateless worker
  designs (boot-and-go containers) become harder; they need to
  fetch + rebuild the tree on every cold start (~seconds via the
  indexer for typical worker history).
- Slashing's deterrent value is partially blunted: workers can use
  pre-slash reputation indefinitely. Acceptable for v1.2 because
  slashes are extreme/rare; revisit if a "reputation expiry"
  feature is needed.

**Neutral:**

- The Phase 8.2 stealth path is unchanged. PRs 2 and onward of 8.3
  layer on top.
- The orchestrator's federation-side call (`OnAuditOutcome`) is
  unchanged in 8.3. Federation still updates `earned_score`
  on-chain; the orchestrator just stops *reading* it in ZK mode.
- `Registry.setCommitmentRoot` is already accessible — workers can
  start publishing roots before any verifier is deployed. The
  on-chain root is just a 32-byte commitment until a verifier
  cares about it.

## References

- [groth16 paper, Jens Groth](https://eprint.iacr.org/2016/260.pdf)
- [Circom](https://docs.circom.io/) — circuit DSL
- [ZK-EVM-formal-spec section on universal vs per-circuit setup](https://hackmd.io/@yelhousni/bn254_summary)
- `contracts/src/Registry.sol:31` — the reserved commitmentRoot slot
- `contracts/docs/ADR-002-stealth-addresses.md` — Phase 8.2 (this
  ADR composes with it)
