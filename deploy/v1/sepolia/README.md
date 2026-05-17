# Base Sepolia deploy runbook

Operator runbook for deploying the v1.0 Ethereum-on-Base contracts to the
Base Sepolia testnet and driving founder-genesis Phase 1.

> **Pre-flight:** before opening a PR that touches anything in this
> directory, run `deploy/v1/sepolia/smoke-anvil.sh` — it stands up a
> local Anvil, runs `deploy.sh` + `bootstrap.sh` end-to-end, and verifies
> Registry / Federation / Ledger state via `cast`. Catches the kind of
> impl-vs-proxy parser / CLI-flag-shape bugs that public-testnet runs
> would otherwise burn faucet ETH on.

## Prerequisites

1. **Foundry** installed and on `PATH`. `forge --version`, `anvil
   --version`, and `cast --version` should each print a version. Install
   via `curl -L https://foundry.paradigm.xyz | bash` then `foundryup`.
2. **`jq`** installed. Both `deploy.sh` and `bootstrap.sh` use it to
   slice JSON; they refuse to proceed without it.
3. **`go` 1.25+** on `PATH`. `bootstrap.sh` shells out to
   `go run ./cmd/p2p-bootstrap genesis`.
4. **Gnosis Safe** deployed on Base Sepolia. Create one via the official
   UI at https://app.safe.global (pick "Base Sepolia" from the network
   menu). Note its address — it becomes the upgrade authority on every
   UUPS proxy and the orchestrator multisig. See
   `docs/p2p-plan/v1-eth-foundation.md` § "Smart contract architecture"
   for the role this Safe plays.
5. **Funded deployer EOA on Base Sepolia.** A throwaway key with ~0.5 ETH
   of test ETH is plenty for the initial deploy + a few bootstrap calls.
   Faucets:
   - https://www.alchemy.com/faucets/base-sepolia
   - https://www.coinbase.com/faucets/base-ethereum-sepolia-faucet

## Environment variables

| Var | Required | Purpose |
|-----|----------|---------|
| `SEPOLIA_RPC` | yes | JSON-RPC endpoint for Base Sepolia (e.g. `https://sepolia.base.org` or an Alchemy URL). |
| `DEPLOYER_KEY` | yes | 0x-prefixed hex private key of the deployer EOA. Holds Sepolia ETH; signs the deploy transactions. |
| `SAFE_ADDRESS` | yes | 0x-prefixed Gnosis Safe address. Wired into proxies as the upgrade authority and into orchestrator-only methods as the caller. |
| `FOUNDER_PRIVATE_KEY` | yes (bootstrap step) | 0x-prefixed hex private key for the founder. For soft-launch you can set this equal to `DEPLOYER_KEY`. |
| `BASESCAN_API_KEY` | optional | If set, `deploy.sh` passes it to `--etherscan-api-key` so Foundry verifies the contracts on Basescan. Leave unset to skip verification. |

## Step-by-step

1. **Export env:**

   ```bash
   export SEPOLIA_RPC=https://sepolia.base.org
   export DEPLOYER_KEY=0xabc...                       # throwaway key
   export SAFE_ADDRESS=0x123...                       # your Gnosis Safe on Base Sepolia
   export FOUNDER_PRIVATE_KEY=$DEPLOYER_KEY           # soft-launch shortcut
   export BASESCAN_API_KEY=...                        # optional
   ```

2. **Deploy the contracts:**

   ```bash
   cd /thearray/git/Adamaton/core
   ./deploy/v1/sepolia/deploy.sh
   ```

   This invokes `forge script script/DeploySepolia.s.sol` inside
   `core/contracts/`, broadcasts the transactions, then parses
   `broadcast/DeploySepolia.s.sol/84532/run-latest.json` and writes the
   results to `deploy/v1/sepolia/addresses.json`.

3. **Inspect `addresses.json`.** Confirm that all four contracts
   (`Registry`, `Ledger`, `Federation`, `Audit`) got non-zero addresses
   and that the `chain_id` is `84532` (Base Sepolia). The placeholder
   committed at HEAD has empty address strings; a real deploy populates
   them.

4. **Run founder-genesis:**

   ```bash
   ./deploy/v1/sepolia/bootstrap.sh
   ```

   This calls `cmd/p2p-bootstrap genesis` with `bootstrap.yaml` and the
   addresses from step 2. It drives the Phase 1 sequence described in
   `docs/p2p-plan/v1-eth-foundation.md` § "Bootstrap mechanics":
   `Federation.bootstrapGenesis`, `Registry.mintIdentity`,
   `Federation.setPerClientCredit`, `Ledger.depositStake`.

5. **Verify with `cast`:**

   ```bash
   REGISTRY=$(jq -r .contracts.Registry deploy/v1/sepolia/addresses.json)
   LEDGER=$(jq -r .contracts.Ledger deploy/v1/sepolia/addresses.json)
   FEDERATION=$(jq -r .contracts.Federation deploy/v1/sepolia/addresses.json)
   FOUNDER=$(cast wallet address --private-key "$FOUNDER_PRIVATE_KEY")

   # Identity minted?
   cast call "$REGISTRY" "isMinted(address)(bool)" "$FOUNDER" --rpc-url "$SEPOLIA_RPC"
   # Expected: true

   # Earned score premined?
   cast call "$FEDERATION" "reputations(address)(int256,uint256,int256,uint32)" \
       "$FOUNDER" --rpc-url "$SEPOLIA_RPC"
   # Expected: 100, 1000000000000000000, 0, 0  (per bootstrap.yaml defaults)

   # Working stake deposited?
   cast call "$LEDGER" "getStake(address)(uint256,uint256)" \
       "$FOUNDER" --rpc-url "$SEPOLIA_RPC"
   # Expected available > 0; locked = 0
   ```

## Recording the deploy

After a successful deploy + bootstrap:

1. **Commit `addresses.json`** to the branch. The file is committed
   in-tree (not gitignored) so reviewers can see exactly what's live.
2. **Copy `LAST_DEPLOY.md.template` to `LAST_DEPLOY.md`** and fill in:
   deploy date, deployer EOA address, Gnosis Safe address, per-contract
   Basescan links, tx hashes, and any operational notes (e.g. failed
   verification, fee anomalies). Commit `LAST_DEPLOY.md` alongside
   `addresses.json`.

A normal Adamaton PR carries both files; the merger picks up the bump
and operators can find the live deployment from `main`.

## Rollback

Redeploys are **non-destructive in the proxy sense**: each contract is
behind a UUPS proxy whose storage persists across implementation
upgrades. Running `deploy.sh` a second time deploys fresh proxies, so
the old proxies (and the founder-genesis state they hold) stay live
until explicitly retired. You do not "roll back" by re-running the
script — you roll forward by upgrading or pausing.

To pause a live deploy or upgrade an implementation, the Gnosis Safe
signs the relevant proxy admin call (`upgradeToAndCall` for UUPS, or
the contract's pause hook). The Safe is the **only** authority that can
do this; the deployer EOA cannot. See
`docs/p2p-plan/v1-eth-foundation.md` § "Smart contract architecture"
("All contracts are upgradable via proxy with the upgrade authority
held by the Gnosis Safe") and § "Open questions for v1.0 design review"
item 2 ("Upgradability: UUPS proxies for all contracts. Upgrade
authority is the Gnosis Safe.").

For an incident-response playbook (compromised Safe signer, etc.) see
the same doc, "Open questions" item 2.

## Troubleshooting

- **`forge: command not found`** — Foundry is not installed or not on
  `PATH`. Run `foundryup` (after the install one-liner above) and
  re-source your shell.
- **`deploy script not present at .../DeploySepolia.s.sol`** — you are
  probably on a branch that doesn't have Part A. Switch to `main` or a
  branch rebased onto it.
- **`AccessControlUnauthorizedAccount(..., 0x019f6193...)`** during
  bootstrap — that role hash is `keccak256("GENESIS")`. The likely
  cause is `addresses.json` containing impl addresses instead of proxy
  addresses, which routes bootstrap calls at uninitialized contracts.
  Re-run `deploy.sh` (post-fix it pairs impl → ERC1967Proxy correctly)
  and confirm the addresses match the proxy CREATE entries in the
  broadcast log.
- **`config error: founder.address "" must be a 0x-prefixed 40-hex
  address`** — `bootstrap.sh` is supposed to set
  `P2P_BOOTSTRAP_FOUNDER` via `cast wallet address`. If you see this,
  either `cast` failed silently or you're invoking the CLI directly;
  set `P2P_BOOTSTRAP_FOUNDER=0x...` or edit `bootstrap.yaml`'s
  `founder.address` field.
- **`jq required to record addresses`** — install `jq` (`apt install
  jq`, `brew install jq`, etc.); the script will not synthesize JSON
  by hand.
- **`broadcast/.../run-latest.json` missing** — Forge did not broadcast
  successfully. Re-run `deploy.sh` with `-vvv` already on, read the
  output above the failure: most often this is RPC unreachable
  (network), an underfunded deployer (top up via faucet), or a chain-id
  mismatch (check that `SEPOLIA_RPC` actually points at Base Sepolia,
  chain id 84532).
- **RPC unreachable** — the public `https://sepolia.base.org` endpoint
  is rate-limited; if you see persistent timeouts, switch to an Alchemy
  or QuickNode URL.
- **Verification fails** — verification is best-effort; the deploy
  succeeds without it. Re-run verification manually via `forge verify-
  contract` if needed.
- **Bootstrap reverts on `MinIdentityCreationDonation` check** — your
  `bootstrap.yaml` violates the Sybil rule
  (`MinIdentityCreationDonationWei >= 2 * PerNodeMaxCreditWei`). Fix the
  YAML and re-run; on-chain enforcement means the contract rejects
  inconsistent parameters by design.
