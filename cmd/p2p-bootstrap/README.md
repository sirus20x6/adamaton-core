# p2p-bootstrap

Founder-genesis CLI for the v1.0 ETH foundation (`docs/p2p-plan/v1.0-part-C-bootstrap.md` § 4).

Three subcommands wrap Foundry's `forge script` and one Go-native status read:

```
p2p-bootstrap deploy   --config bootstrap.yaml [--rpc <url>] [--key-file <path>] [--dry-run]
p2p-bootstrap genesis  --config bootstrap.yaml [--rpc <url>] [--key-file <path>] [--dry-run]
p2p-bootstrap status   --config bootstrap.yaml [--rpc <url>] [--dry-run]
```

## Prerequisites

- **Foundry** (`forge`, `cast`, `anvil`) on `PATH`. Install: https://book.getfoundry.sh/getting-started/installation
- **jq** for inspecting Foundry broadcast logs (`broadcast/Deploy.s.sol/<chain-id>/run-latest.json`).
- **anvil** running locally for dev (`anvil --chain-id 31337`), or a Sepolia / Base RPC URL.

## Configuration

Copy `bootstrap.example.yaml` to `bootstrap.yaml` and edit. Schema:

```yaml
chain:
  rpc: "http://localhost:8545"
  chain_id: 31337
founder:
  address: "0x..."
  key_env: "FOUNDER_PRIVATE_KEY"   # OR key_file: "/path/to/keyfile"
genesis:
  premine_earned_score: 100
  premine_donated_eth: "1"
  working_stake_eth: "5"
credit_policy:
  per_node_max_eth: "0.005"
  total_exposure_eth: "1"
network_params:
  min_identity_creation_donation_eth: "0.01"
  network_tax_bps: 100
  verifier_quorum: 2
safe:
  address: "0x..."
```

ETH amounts are decimal strings ("1", "0.5", "0.001") to preserve precision. They're converted to wei before being passed to forge.

### Env-var overrides

- `P2P_BOOTSTRAP_RPC` overrides `chain.rpc`.
- `P2P_BOOTSTRAP_FOUNDER` overrides `founder.address`.

`--rpc` / `--key-file` flags override both YAML and env.

## Sybil math invariant

The loader rejects configs where:

```
min_identity_creation_donation_eth < 2 * per_node_max_eth
```

This is the Sybil-deterrence floor from `v1-eth-foundation.md` § "Suggested initial parameters": a new node must donate at least twice its per-client credit ceiling so it can't farm credit by spinning up identities. With the example values (0.01 ETH min donation, 0.005 ETH per-node max), the invariant holds with no slack — change one without the other and the loader will reject.

Other validations: `network_tax_bps` in `[50, 500]`, `verifier_quorum >= 1`, all ETH fields non-negative, founder/safe addresses 0x-prefixed 40-hex.

## Subcommands

### `deploy`

Shells out to:

```
forge script script/Deploy.s.sol --rpc-url <rpc> --broadcast --private-key <key>
```

Deployed addresses land in Foundry's `broadcast/Deploy.s.sol/<chain-id>/run-latest.json`. The CLI exits 0 on success and points you at that file.

### `genesis`

Shells out to `forge script script/BootstrapGenesis.s.sol ...` and passes genesis params via env vars so the Solidity script can read them with `vm.envUint`:

| env var | source |
| --- | --- |
| `PREMINE_EARNED_SCORE` | `genesis.premine_earned_score` |
| `PREMINE_DONATED_WEI` | `genesis.premine_donated_eth` (converted) |
| `WORKING_STAKE_WEI` | `genesis.working_stake_eth` |
| `PER_NODE_MAX_WEI` | `credit_policy.per_node_max_eth` |
| `TOTAL_EXPOSURE_WEI` | `credit_policy.total_exposure_eth` |
| `MIN_DONATION_WEI` | `network_params.min_identity_creation_donation_eth` |
| `NETWORK_TAX_BPS` | `network_params.network_tax_bps` |
| `VERIFIER_QUORUM` | `network_params.verifier_quorum` |

### `status`

Go-native. Prints founder address + configured chain id, then probes the RPC for `eth_chainId` via raw JSON-RPC POST (no go-ethereum dep). Warns if the on-chain id doesn't match config. On-chain reads of founder rep / stake / credit policy print `TBD when Part B's eth.NewLedger lands`.

## Flags

- `--config <path>` — config file (default `bootstrap.yaml`)
- `--rpc <url>` — override `chain.rpc`
- `--key-file <path>` — override `founder.key_file`
- `--dry-run` — print the planned `forge` command + env without invoking it. `status --dry-run` skips the RPC probe.

## Exit codes

| code | meaning |
| --- | --- |
| 0 | success |
| 1 | usage error (bad subcommand / bad flag) |
| 2 | config error (file missing, schema invalid, key not resolvable) |
| 3 | forge invocation error (not on PATH, non-zero exit, timeout) |

## Limitations

- Part A's contracts must be present at `core/contracts/script/Deploy.s.sol` and `core/contracts/script/BootstrapGenesis.s.sol`. Until Part A lands, `deploy` and `genesis` will error with ENOENT from forge; use `status` to verify config parsing.
- `status` does not yet read on-chain rep / stake / credit policy. Those calls land when Part B exports `eth.NewLedger`.
- The CLI does not write contract addresses back into `bootstrap.yaml`; consume them from Foundry's `broadcast/` directory directly.
