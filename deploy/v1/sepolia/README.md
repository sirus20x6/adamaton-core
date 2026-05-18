# Base Sepolia deploy runbook

Operator runbook for deploying the v1.0 Ethereum-on-Base contracts to the
Base Sepolia testnet and driving founder-genesis Phase 1.

> **Privacy first.** This pipeline is self-contained: no safe.global, no
> hosted multisig, no required cloud RPC. RPC routes through Tor by
> default; keys live in encrypted local keystores; contract verification
> is opt-in. See [`PRIVACY.md`](PRIVACY.md) for the full contract.

> **Pre-flight:** before opening a PR that touches anything in this
> directory, run `deploy/v1/sepolia/smoke-anvil.sh` — it stands up a
> local Anvil, runs `deploy.sh` + `bootstrap.sh` end-to-end, and verifies
> Registry / Federation / Ledger state via `cast`. The smoke test forces
> `ADAMATON_TOR=0` because Anvil is local; operator-facing deploys
> default to Tor on.

## Prerequisites

1. **Foundry** installed and on `PATH`. `forge --version`, `anvil
   --version`, and `cast --version` should each print a version. Install
   via `curl -L https://foundry.paradigm.xyz | bash` then `foundryup`.
2. **`jq`** installed. Both `deploy.sh` and `bootstrap.sh` use it to
   slice JSON; they refuse to proceed without it.
3. **`go` 1.25+** on `PATH`. `bootstrap.sh` shells out to
   `go run ./cmd/p2p-bootstrap genesis`.
4. **Tor + torsocks** (Debian/Ubuntu: `apt install tor torsocks`; macOS:
   `brew install tor torsocks`). The scripts route through Tor by
   default; set `ADAMATON_TOR=0` to opt out (see [`PRIVACY.md`](PRIVACY.md)
   for opt-out scenarios).
5. **Admin EOA.** Pick an Ethereum address you control — your deployer,
   a separate cold key, whatever. This becomes the `DEFAULT_ADMIN_ROLE`
   + `UPGRADER_ROLE` holder on every UUPS proxy. **No Gnosis Safe or
   third-party multisig is required.** If you have actual co-signers and
   want threshold security, you can self-deploy a Safe contract
   (no safe.global involvement) and pass its address — but for a solo
   operator on a testnet, your own EOA is the right answer.
6. **Funded deployer EOA on Base Sepolia.** A throwaway key with ~0.5
   ETH of test ETH is plenty for the initial deploy + a few bootstrap
   calls. Faucets — **note: most require some form of identity
   verification, which links your real-world identity to the EOA. See
   [`PRIVACY.md`](PRIVACY.md) § "Faucet privacy" for the mitigations.**
   - https://faucet.quicknode.com/base/sepolia (captcha-only — least leak)
   - https://www.alchemy.com/faucets/base-sepolia (requires Alchemy login)
   - https://www.coinbase.com/faucets/base-ethereum-sepolia-faucet
     (requires Coinbase login)

## Key management — encrypted keystore (recommended)

The deploy and bootstrap scripts read the deployer and founder keys from
Foundry's encrypted keystore by default. **You should not put raw
`0x`-hex private keys in your shell history.**

One-time setup:

```bash
# Import an existing key (paste 0x-hex when prompted, set a strong password):
cast wallet import deployer --interactive

# Or: generate a fresh keystore key.
cast wallet new --keystore-dir ~/.foundry/keystores deployer
```

The keystore lives at `~/.foundry/keystores/deployer`, password-encrypted.

The scripts also accept raw env-var keys (`DEPLOYER_KEY=0x...`,
`FOUNDER_PRIVATE_KEY=0x...`) as a CI/automation fallback. See
[`PRIVACY.md`](PRIVACY.md) § "Key storage" for when each is appropriate.

## Environment variables

| Var | Required | Purpose |
|-----|----------|---------|
| `SEPOLIA_RPC` | yes | JSON-RPC endpoint for Base Sepolia (e.g. `https://sepolia.base.org` or any other endpoint — the scripts route through Tor by default, so even centralized RPCs see only a Tor exit IP). |
| `SAFE_ADDRESS` | yes | The admin EOA address. Becomes `DEFAULT_ADMIN_ROLE` + `UPGRADER_ROLE` holder on all proxies. **No actual Safe contract required** — historical name; can be any address you control. |
| `DEPLOYER_ACCOUNT` | one of two | Name of a Foundry keystore (preferred). Script prompts for password at runtime. |
| `DEPLOYER_KEY` | one of two | `0x`-prefixed hex private key (CI fallback). Mutually exclusive with `DEPLOYER_ACCOUNT`. |
| `FOUNDER_ACCOUNT` | one of two (bootstrap step) | Name of a Foundry keystore for the founder (preferred). For soft-launch, equals `DEPLOYER_ACCOUNT`. |
| `FOUNDER_PRIVATE_KEY` | one of two | `0x`-prefixed hex founder key (CI fallback). |
| `ADAMATON_TOR` | optional | `1` (default) routes RPC through `torsocks`; `0` bypasses. See [`PRIVACY.md`](PRIVACY.md) for the rationale and i2p / custom-SOCKS5 alternatives. |
| `BASESCAN_VERIFY` | optional | `1` enables Basescan contract verification (publishes bytecode + metadata to a centralized service). Default off. Requires `BASESCAN_API_KEY` when set. See [`PRIVACY.md`](PRIVACY.md) § "Contract verification" for the trade-off. |
| `BASESCAN_API_KEY` | optional | API key for verification; only consulted when `BASESCAN_VERIFY=1`. |

## Step-by-step

1. **Confirm Tor is working** (skip if running `ADAMATON_TOR=0`):

   ```bash
   torsocks curl -s https://check.torproject.org/api/ip | jq .
   # Expected: {"IsTor": true, ...}
   ```

2. **Export env:**

   ```bash
   export SEPOLIA_RPC=https://sepolia.base.org
   export DEPLOYER_ACCOUNT=deployer            # keystore name (preferred)
   export FOUNDER_ACCOUNT=deployer             # same key for soft-launch
   export SAFE_ADDRESS=0x123...                # your admin EOA — pick any address you control
   # export BASESCAN_VERIFY=1                  # opt-in only; PRIVACY.md explains the leak
   # export BASESCAN_API_KEY=...
   ```

3. **Deploy the contracts:**

   ```bash
   cd /thearray/git/Adamaton/core
   ./deploy/v1/sepolia/deploy.sh
   ```

   This invokes `forge script script/DeploySepolia.s.sol` (via
   `torsocks` by default), broadcasts the transactions, then parses
   `broadcast/DeploySepolia.s.sol/84532/run-latest.json` and writes the
   results to `deploy/v1/sepolia/addresses.json`.

4. **Inspect `addresses.json`.** Confirm that all four contracts
   (`Registry`, `Ledger`, `Federation`, `Audit`) got non-zero addresses
   and that the `chain_id` is `84532` (Base Sepolia).

5. **Run founder-genesis:**

   ```bash
   ./deploy/v1/sepolia/bootstrap.sh
   ```

   This calls `cmd/p2p-bootstrap genesis` (via `torsocks` by default)
   with `bootstrap.yaml` and the addresses from step 3. It drives the
   Phase 1 sequence: `Federation.bootstrapGenesis`,
   `Registry.mintIdentity`, `Federation.setPerClientCredit`,
   `Ledger.depositStake`.

6. **Verify with `cast`:**

   ```bash
   REGISTRY=$(jq -r .contracts.Registry deploy/v1/sepolia/addresses.json)
   LEDGER=$(jq -r .contracts.Ledger deploy/v1/sepolia/addresses.json)
   FEDERATION=$(jq -r .contracts.Federation deploy/v1/sepolia/addresses.json)
   FOUNDER=$(cast wallet address --account "$FOUNDER_ACCOUNT")

   # Route the cast calls through Tor too — they read public state, but
   # the read pattern itself leaks otherwise. Same opt-out applies.
   alias _cast='torsocks cast'

   # Identity minted?
   _cast call "$REGISTRY" "isMinted(address)(bool)" "$FOUNDER" --rpc-url "$SEPOLIA_RPC"
   # Expected: true

   # Earned score premined?
   _cast call "$FEDERATION" "reputations(address)(int256,uint256,int256,uint32)" \
       "$FOUNDER" --rpc-url "$SEPOLIA_RPC"
   # Expected: 100, 1000000000000000000, 0, 0  (per bootstrap.yaml defaults)

   # Working stake deposited?
   _cast call "$LEDGER" "getStake(address)(uint256,uint256)" \
       "$FOUNDER" --rpc-url "$SEPOLIA_RPC"
   # Expected available > 0; locked = 0
   ```

## Recording the deploy

After a successful deploy + bootstrap:

1. **Commit `addresses.json`** to the branch. The file is committed
   in-tree (not gitignored) so reviewers can see exactly what's live.
2. **Copy `LAST_DEPLOY.md.template` to `LAST_DEPLOY.md`** and fill in:
   deploy date, deployer EOA address, admin EOA address, per-contract
   Basescan links (these are public regardless of whether you verified),
   tx hashes, and any operational notes. Commit `LAST_DEPLOY.md`
   alongside `addresses.json`.

## Rollback

Redeploys are **non-destructive in the proxy sense**: each contract is
behind a UUPS proxy whose storage persists across implementation
upgrades. Running `deploy.sh` a second time deploys fresh proxies, so
the old proxies (and the founder-genesis state they hold) stay live
until explicitly retired. You do not "roll back" by re-running the
script — you roll forward by upgrading or pausing.

To upgrade an implementation, the holder of `UPGRADER_ROLE` (your admin
EOA, by default) signs the `upgradeToAndCall` call on the proxy. With an
encrypted keystore this is:

```bash
torsocks cast send "$PROXY" "upgradeToAndCall(address,bytes)" \
    "$NEW_IMPL" "0x" \
    --account "$ADMIN_ACCOUNT" \
    --rpc-url "$SEPOLIA_RPC"
```

`Audit.sol` in v1.0 does **not** have a `pause()` function — see
[`docs/RUNBOOK-AUDIT.md`](../../docs/RUNBOOK-AUDIT.md) for incident
response in the absence of a pause hook.

## Troubleshooting

- **`forge: command not found`** — Foundry is not installed or not on
  `PATH`. Run `foundryup` (after the install one-liner above) and
  re-source your shell.
- **`torsocks: command not found`** — install Tor + torsocks
  (`apt install tor torsocks`), or set `ADAMATON_TOR=0` to bypass.
- **Tor connection failures / RPC times out repeatedly** — public RPC
  providers sometimes rate-limit or block Tor exit IPs. Either retry
  (Tor rotates exits), switch to a less-aggressive RPC (the public
  `https://sepolia.base.org` is usually fine), or run with
  `ADAMATON_TOR=0` if your threat model permits.
- **`set DEPLOYER_ACCOUNT=<keystore name> or DEPLOYER_KEY=0x...`** —
  the script enforces one key source; pick one. Keystore is the
  preferred path for interactive deploys.
- **`deploy script not present at .../DeploySepolia.s.sol`** — you are
  probably on a branch that doesn't have Part A. Switch to `main` or a
  branch rebased onto it.
- **`AccessControlUnauthorizedAccount(..., 0x019f6193...)`** during
  bootstrap — that role hash is `keccak256("GENESIS")`. The likely
  cause is `addresses.json` containing impl addresses instead of proxy
  addresses. Re-run `deploy.sh` and confirm the addresses match the
  proxy CREATE entries in the broadcast log.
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
  successfully. Re-run `deploy.sh` reading the output above the
  failure: most often this is RPC unreachable (network or Tor exit
  blocked), an underfunded deployer (top up via faucet), or a chain-id
  mismatch.
- **Verification fails** — verification is best-effort and opt-in. The
  deploy succeeds without it. Re-run verification later via
  `forge verify-contract` if needed.
- **Bootstrap reverts on `MinIdentityCreationDonation` check** — your
  `bootstrap.yaml` violates the Sybil rule
  (`MinIdentityCreationDonationWei >= 2 * PerNodeMaxCreditWei`). Fix the
  YAML and re-run; on-chain enforcement means the contract rejects
  inconsistent parameters by design.
