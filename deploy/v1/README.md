# v1 deploy tooling

This directory holds the operator tooling for bringing up the v1.0
Ethereum-on-Base on-chain stack: the Registry, Ledger, Federation, and
Audit UUPS-proxied contracts plus the founder-genesis bootstrap.

The split mirrors the three target environments:

## `anvil/`

Not present in this tree. The local Anvil bring-up lives inside the Go
test harness at `core/p2p/eth/testharness/` (spawned per-test by
`StartAnvil`). There is nothing operator-runnable for Anvil here because
nothing about an Anvil deploy is persistent — each test boots a fresh
chain, deploys the contracts via Foundry, and tears it down.

## `sepolia/`

The Base Sepolia testnet runbook plus wrapper scripts. This is the
canonical integration-realism target for v1.0. See
[`sepolia/README.md`](sepolia/README.md) for the step-by-step.

Contents:

- `deploy.sh` — wraps `forge script script/DeploySepolia.s.sol` and
  records the resulting addresses to `addresses.json`.
- `bootstrap.sh` — wraps `go run ./cmd/p2p-bootstrap genesis` to drive
  founder-genesis Phase 1 against the freshly deployed contracts.
- `bootstrap.yaml` — the parameters consumed by `p2p-bootstrap genesis`
  (premine, credit policy, Sybil floor).
- `addresses.json` — placeholder; updated in-place by `deploy.sh`.
- `LAST_DEPLOY.md.template` — the operator copies this to
  `LAST_DEPLOY.md` after a successful deploy and fills in tx hashes.

## `mainnet/`

**DO NOT DEPLOY.** Mainnet is an explicit non-goal for v1.0 (see
`docs/p2p-plan/v1-eth-foundation.md` § "v1.0 goals + non-goals"). The
contracts ship unaudited to testnet; a third-party audit and a separate
release process gate any mainnet move, which will be defined when v2
lands. Treat this comment as the entirety of the mainnet "tooling" for
the v1.0 cycle.
