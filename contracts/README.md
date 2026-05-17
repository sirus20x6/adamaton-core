# Adamaton P2P Compute Network — v1.0 Solidity contracts

Part A of the v1.0 ETH-on-Base foundation: four UUPS-upgradeable contracts
that back the orchestrator's `LedgerEngine`, `FederationEngine`,
`AuditEngine`, and identity `Registry` interfaces. All amounts are native
ETH (wei on-chain, gwei in the Go adapter). No fiat anywhere in the
protocol.

## Overview

| Contract       | Role                                                               |
|----------------|--------------------------------------------------------------------|
| `Registry`     | Soulbound ERC-721 identity NFTs; mint/burn gated to Federation     |
| `Ledger`       | Stake escrow, slashing, settlement, insurance reserve              |
| `Federation`   | Pools, reputation (signed score + donation), per-client credit     |
| `Audit`        | M-of-N verifier outcome posting + 24h dispute window + finalize    |

All four sit behind ERC1967 proxies; upgrade authority is `UPGRADER_ROLE`
on each, held by the network-leader Gnosis Safe. See
`docs/p2p-plan/v1-eth-foundation.md` in the umbrella for the full design.

## Toolchain

- **Foundry** (forge + anvil + cast) — verified on `forge Version: 1.5.1-stable`.
- **Solidity** `0.8.28` (pinned in `foundry.toml`; OZ requires >= 0.8.24).
- **OpenZeppelin Contracts (Upgradeable)** `v5.6.1` — git submodule under `lib/`.
- **forge-std** `v1.16.1` — git submodule under `lib/`.

### `forge` PATH collision (CRITICAL)

`forge` on `$PATH` may resolve to an unrelated AI-shell binary on dev
machines. Always prepend Foundry's bin dir before invoking forge / anvil
/ cast:

```bash
export PATH="$HOME/.config/.foundry/bin:$PATH"
```

The `script/export-abi.sh` helper does this automatically.

## Build & test

```bash
export PATH="$HOME/.config/.foundry/bin:$PATH"

forge build               # compile + emit ABIs to out/
forge test                # full suite — 162 tests at last commit
forge test --match-contract IntegrationTest   # e2e only
forge coverage            # line/branch coverage (uses `coverage` profile)
```

Per-contract: `forge test --match-contract Ledger` (Audit, Federation, Registry, Integration).

## Deploy

### Local Anvil (out-of-the-box)

```bash
export PATH="$HOME/.config/.foundry/bin:$PATH"
anvil --port 8545 &

# 1. Deploy all four contracts behind proxies, wire cross-contract roles.
forge script script/DeployAnvil.s.sol \
    --rpc-url http://localhost:8545 \
    --broadcast \
    --private-key 0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80
#                  ^ Anvil's well-known account #0 — deployer == safe == orchestrator

# 2. Copy the four proxy addresses from the deploy log into env vars, then:
export REGISTRY_ADDRESS=0x...     # from "registry  (proxy)" log line
export LEDGER_ADDRESS=0x...       # from "ledger    (proxy)" log line
export FEDERATION_ADDRESS=0x...   # from "federation(proxy)" log line

forge script script/BootstrapGenesis.s.sol \
    --rpc-url http://localhost:8545 \
    --broadcast \
    --private-key 0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80
```

After bootstrap the founder (= deployer EOA on Anvil) holds the genesis
identity NFT, has earnedScore = 100, donatedVerified = 1 ETH, and 5 ETH
working stake.

### Base Sepolia (chainId 84532)

Set the env vars first, then run the Sepolia wrapper:

```bash
export PATH="$HOME/.config/.foundry/bin:$PATH"
export BASE_SEPOLIA_RPC_URL='https://sepolia.base.org'
export SAFE_ADDRESS='0x...'                # required — Gnosis Safe
export ORCHESTRATOR_ADDRESS='0x...'        # defaults to SAFE_ADDRESS if unset
export VERIFIER_QUORUM=2                   # defaults to 2
export MIN_DONATION_WEI=10000000000000000  # 0.01 ETH; default if unset

forge script script/DeploySepolia.s.sol \
    --rpc-url "$BASE_SEPOLIA_RPC_URL" \
    --broadcast \
    --private-key "$DEPLOYER_PRIVATE_KEY"
```

`BootstrapGenesis.s.sol` on Sepolia / mainnet must be co-signed by the
Safe owners — the script signer needs `GENESIS_ROLE` on Federation and
`DEFAULT_ADMIN_ROLE` on Registry, which only the Safe holds. Wrap the
script's call sequence in a Safe transaction (Safe SDK / Tx Builder UI)
for production deploys.

## ABI export

`script/export-abi.sh` extracts the pure-ABI JSON for the four impl
contracts + four interfaces and writes them to `abi/`:

```bash
script/export-abi.sh
# → abi/{Registry,Ledger,Federation,Audit,IRegistry,ILedger,IFederation,IAudit}.json
```

Part B's `go generate` directives consume `abi/*.json`. Re-run this
script after every contract change and commit the result so Part B
doesn't need a Foundry install to compile.

## Architecture

```
                  ┌────────────┐
                  │ Audit.sol  │
                  │ (verifier  │
                  │  outcomes) │
                  └─┬───────┬──┘
                    │       │
            release │       │ onAuditOutcome
            +settle │       │ (rep, defaults)
                    ▼       ▼
              ┌─────────┐ ┌─────────────┐
              │ Ledger  │ │ Federation  │
              │ (stake, │ │ (rep, pools,│
              │  pay,   │ │  credit)    │
              │  tax)   │ │             │
              └─────────┘ └──┬──────────┘
                             │ mintIdentity
                             │ burnIdentity
                             ▼
                       ┌──────────┐
                       │ Registry │
                       │ (NFTs)   │
                       └──────────┘
```

Roles wired by `script/Deploy.s.sol`:

| Source             | Role                | Holder            |
|--------------------|---------------------|-------------------|
| Registry           | DEFAULT_ADMIN       | Safe              |
| Registry           | UPGRADER            | Safe              |
| Registry           | METADATA            | Safe              |
| Registry           | FEDERATION          | Federation proxy  |
| Ledger             | DEFAULT_ADMIN       | Safe              |
| Ledger             | UPGRADER            | Safe              |
| Ledger             | GOVERNANCE          | Safe              |
| Ledger             | ORCHESTRATOR        | Orchestrator EOA  |
| Ledger             | AUDIT               | Audit proxy       |
| Federation         | DEFAULT_ADMIN       | Safe              |
| Federation         | UPGRADER            | Safe              |
| Federation         | GENESIS             | Safe (revoked after bootstrap) |
| Federation         | AUDIT               | Audit proxy       |
| Federation         | ORCHESTRATOR        | Orchestrator EOA  |
| Audit              | DEFAULT_ADMIN       | Safe              |
| Audit              | UPGRADER            | Safe              |
| Audit              | VERIFIER            | (granted per-verifier post-deploy) |

## Divergences from `v1.0-part-A-contracts.md`

The four contracts as shipped diverge from the plan doc in several small
places. Each divergence is documented inline in the contract NatSpec; the
list below is a quick index.

- **`Ledger.lockForJob` takes 5 params** (`worker, publisher, jobId, stakeWei, grossWei`) — not 3 as in the design doc. The publisher escrows the gross payment at lock time, so settlement math stays closed and reentrancy-safe. The publisher must pre-fund via `depositStake`; `lockForJob` debits both the worker's stakeWei and the publisher's grossWei in one call.
- **`Ledger.settleJob` signature shrunk** to `(jobId, poolTaxBps)` — worker and grossWei come from the lock record, not from the caller.
- **`Ledger.poolTaxBps` routes to insurance reserve in v1.0** (no pool-operator routing yet). The parameter survives so v1.1 can flip the routing without re-shaping the API.
- **`Federation.soloRepCapWei`** (wei-denominated, default `0.01 ether`) is the v1.0 solo cap that `effectiveReputationCap` clamps against. The plan's `SOLO_REP_CAP = 100` is retained as a score-unit constant for visibility but does not enter the wei-comparable math.
- **`Federation.onAuditOutcome`** applies severity directly (`earnedScore -= severityBps`) and bumps `defaultCount` only when severity > 5000 bps. Pass increments earnedScore by 1.
- **`Audit.challengeOutcome`** is flag-only in v1.0 — proof bytes are accepted in calldata but not retained or verified on-chain. A challenged outcome's `finalize` skips the Ledger/Federation calls; full dispute arbitration is v1.x.
- **`Audit` does not call `Federation.repayCredit`** during finalize. Credit pairings live in the orchestrator; it observes `OutcomeFinalized` and calls `repayCredit` off-chain.
- **`BootstrapGenesis.s.sol` temp-grants `Registry.FEDERATION_ROLE`** to the Safe to perform the genesis mint, then revokes it. There is no `Federation.genesisMintIdentity` helper in v1.0; the script does the dance directly.

### `Audit.finalize` pass/fail branching

`Ledger.releaseFromJob` and `Ledger.settleJob` are mutually exclusive at
the lock-record level — each consumes the lock. `Audit.finalize` branches
on `outcome.pass`:

- **Pass** → `Ledger.settleJob(jobId, defaultPoolTaxBps)` (releases stake, pays gross net of network tax, routes tax to insurance reserve).
- **Fail** → `Ledger.releaseFromJob(jobId, severityBps)` (slashes per severity to insurance reserve, refunds publisher's gross).

In both cases `Federation.onAuditOutcome` is called afterward for the rep update. The integration test `test_e2e_cleanSettle` covers the pass path end-to-end through `finalize`; `test_e2e_fullSlash` covers the fail path.

An earlier draft of `Audit.finalize` always called `releaseFromJob` first and then conditionally `settleJob` — that double-consume reverted with `UnknownJob` on every passing audit and was fixed in this commit (the `Audit.t.sol::test_finalize_happyPath_pass` test now asserts `releaseCalls == 0` on a pass).

### Binary slash/settle semantics in v1.0

A consequence of the mutually-exclusive lock-record consumption: every
audit outcome in v1.0 lands in one of two terminal states.

- **Pass** (`outcome.pass == true`): `settleJob` consumes the lock,
  worker is paid `gross × (1 - networkTax - poolTax)`, no slash.
- **Fail** (`outcome.pass == false`): `releaseFromJob(severity)`
  consumes the lock, worker's stake is slashed by `severity / 10000`,
  publisher's gross is refunded **in full**, no payment.

The v0 audit engine's control law computes a continuous
`slashFraction ∈ [0, 1]` from severity. The v1.0 Go orchestrator
binarizes this at the call site: any `slashFraction > 0` routes through
`releaseFromJob`; only `slashFraction == 0` settles. So **a severity of
0.1 produces the same on-chain outcome as a severity of 1.0** — both go
down the slash path with no partial payment.

This is a deliberate v1.0 design choice. The Solidity surface stays
simple (one lock record, two consumers), and the audit engine's
continuous severity output still drives the on-chain slash *bps*
(0..10000) — what changes is that partial-credit settlements are not
available. Workers either get paid fully or get slashed proportionally.

**Continuous-slash + partial-payment is a v1.1 candidate.** Implementing
it requires either (a) making `releaseFromJob` and `settleJob`
composable on the same lock record, or (b) adding a third
`partialSettleJob(jobId, paymentBps, slashBps)` entry point. Both are
contract-bump changes; design + audit happens before v1.1 ships.

## Test coverage at last commit

```
Ran 5 test suites: 162 tests passed, 0 failed, 0 skipped.
  - test/Audit.t.sol         55 tests
  - test/Federation.t.sol    46 tests
  - test/Integration.t.sol    5 tests  ← this part
  - test/Ledger.t.sol        29 tests
  - test/Registry.t.sol      27 tests
```

The integration suite covers: deploy + genesis bootstrap; clean-settle
revert; direct-settle math; full-slash path; credit consume/repay.

## File layout

```
contracts/
├── abi/                  # exported ABIs (commit these)
├── lib/                  # OZ + forge-std submodules
├── script/
│   ├── Deploy.s.sol      # parametric deploy of all 4 proxies + role wiring
│   ├── DeployAnvil.s.sol # wrapper, Anvil defaults
│   ├── DeploySepolia.s.sol  # wrapper, Base Sepolia (chainId 84532)
│   ├── BootstrapGenesis.s.sol  # post-deploy founder mint
│   └── export-abi.sh     # extracts abi/*.json from out/
├── src/
│   ├── Audit.sol
│   ├── Federation.sol
│   ├── Ledger.sol
│   ├── Registry.sol
│   └── interfaces/{IAudit,IFederation,ILedger,IRegistry}.sol
├── test/
│   ├── Audit.t.sol
│   ├── Federation.t.sol
│   ├── Integration.t.sol
│   ├── Ledger.t.sol
│   └── Registry.t.sol
├── foundry.toml
├── remappings.txt
└── README.md             # this file
```
