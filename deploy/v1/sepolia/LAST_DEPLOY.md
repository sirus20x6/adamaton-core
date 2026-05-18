# Last Sepolia deploy

## Metadata

- **Deploy date (UTC):** `2026-05-18T05:09:50Z`
- **Operator:** `sirus20x6`
- **Branch / PR:** `sirus20x6/sepolia-test-deploy`
- **Network:** **Sepolia mainnet-shadow** (chain id 11155111), NOT Base Sepolia. The deploy script was relaxed in PR #24 to accept either chain; this run targets Sepolia because it's the chain with a PoW-faucet path (`sepolia-faucet.pk910.de`) that doesn't require identity verification.
- **Foundry version (`forge --version`):** `forge 1.5.1-stable`
- **Go version (`go version`):** `go1.26.2`

## Addresses

- **Deployer EOA:** `0x17d8CBB8e1BaAd19fDb0Bab0Da0dC38710E02108`
- **Admin EOA (`SAFE_ADDRESS` — holds `DEFAULT_ADMIN_ROLE` + `UPGRADER_ROLE`):** `0x17d8CBB8e1BaAd19fDb0Bab0Da0dC38710E02108` (same EOA — this is a test deploy; in production these would be distinct)
- **Founder address (if separate from deployer):** same — single-node test deploy
- **Routed via Tor (`ADAMATON_TOR`):** `1`
- **Basescan verification submitted (`BASESCAN_VERIFY`):** `0`

## Contracts (UUPS proxies)

| Contract   | Proxy address                                | Etherscan link                                                                       | Deploy tx                                                                                  |
|------------|----------------------------------------------|---------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------|
| Registry   | `0xfa24dba9dbfe703133388e81af92b694b71e2d16` | https://sepolia.etherscan.io/address/0xfa24dba9dbfe703133388e81af92b694b71e2d16        | https://sepolia.etherscan.io/tx/0x8643a2957baf7ebbe0ab49fbe6599954a42c9e71c88000081b1e56c1bdbf3bed |
| Ledger     | `0x6dced8becbc68b2454ba03756078f0242578737d` | https://sepolia.etherscan.io/address/0x6dced8becbc68b2454ba03756078f0242578737d        | https://sepolia.etherscan.io/tx/0xee60836298debd54ba91ea1bbff444a138abc41f898fda258011cab61f935e81 |
| Federation | `0xe9b840d0454161742eb65b295af4d0aa3723026e` | https://sepolia.etherscan.io/address/0xe9b840d0454161742eb65b295af4d0aa3723026e        | https://sepolia.etherscan.io/tx/0x0b87887d821f4d19d95daddd4dc199c78142e70d6591175950bcbae5a2f811cf |
| Audit      | `0xf3922cf86227301ac9a6b856fe6b577a09f96670` | https://sepolia.etherscan.io/address/0xf3922cf86227301ac9a6b856fe6b577a09f96670        | https://sepolia.etherscan.io/tx/0xdd3b9aa0b2d57f9150392b924c71757769f2acc5e7d3b9841c332230d71c0789 |

Implementation addresses (not normally exercised — UUPS pattern hides them behind the proxies):

- Registry impl:   `0x15f0a5081af8ad8f3030578a7095af262c7940f8`
- Ledger impl:     `0xba9400e9fad70b7fe5542bd5bfa03f20acb0a952`
- Federation impl: `0xc2a052e0af3c72304b13d0097066613d1b5f3639`
- Audit impl:      `0x0dd32b1c216aa0dfe708f2d4cba4d20cd375d90e`

## Bootstrap parameters

Per the YAML at `deploy/v1/sepolia/bootstrap.yaml`:

- **Founder premine EarnedScore:** `100`
- **Founder premine DonatedVerified (wei):** `1000000000000000000` (1 ETH ceiling — not actual ETH transferred; this is reputation metadata)
- **Founder working stake (wei):** `10000000000000000` (0.01 ETH; real ETH deposited into `Ledger`)
- **Per-node max credit (wei):** `5000000000000000` (0.005 ETH)
- **Total exposure cap (wei):** `1000000000000000000` (1 ETH)
- **Min identity-creation donation (wei):** `10000000000000000` (0.01 ETH; 2x per-node-max — satisfies Sybil rule)
- **Network tax:** `100` bps (1.00%)
- **Verifier quorum:** `1` (single-verifier test deploy — production should run `2+`)

## Verification spot-checks (post-bootstrap, via `torsocks cast call`)

```
$ cast call $REGISTRY "isMinted(address)(bool)" $FOUNDER --rpc-url $RPC
true

$ cast call $FEDERATION "reputations(address)(int256,uint256,int256,uint32)" $FOUNDER --rpc-url $RPC
100
1000000000000000000   # earnedScore=100, donatedVerified=1 ETH
0                     # poolEndorsement=0
0                     # defaultCount=0

$ cast call $LEDGER "getStake(address)(uint256,uint256)" $FOUNDER --rpc-url $RPC
10000000000000000     # available=0.01 ETH
0                     # locked=0

$ cast call $FEDERATION "genesisDone()(bool)" --rpc-url $RPC
true
```

## Notes / anomalies

- **`torsocks --` bug discovered and fixed in this PR.** The Phase 6 privacy rewrite's deploy.sh and bootstrap.sh used `TOR_WRAP=(torsocks --)`, but `torsocks 2.5+` doesn't recognize `--` as an option terminator; it treats `--` as a literal command name and aborts with `ERROR: -- cannot be found.` Removing the `--` makes torsocks accept the wrapped command directly. Both scripts patched in this commit.
- **Gas was unbelievably cheap.** Sepolia base fee at deploy time was 0.015 gwei. The entire 8-contract deploy cost ~0.0002 ETH; bootstrap cost ~0.00001 ETH. The 0.01 ETH "working stake" is what actually accounts for nearly all the ETH spent — that ETH is now sitting on chain as the founder's stake balance, not consumed.
- **Single-EOA test deploy.** Deployer = Admin = Founder = Verifier, all the same throwaway test wallet. Real deployments should split these.
- **No Etherscan verification.** `BASESCAN_VERIFY=0` (default). Source code is not published; only the bytecode is observable. Verification can be done later via `forge verify-contract` if/when desired.
- **0.04 ETH remains on the deployer EOA** — plenty of headroom for follow-up tests (lockForJob exercises, audit posts, finalize-bot runs against this live deploy).

## Rollback / incident-response status

- **Admin EOA keystore backed up off-machine?** no — this is a test wallet whose password is published in this PR commit history (`sepolia-test-only`). If the wallet were lost, the contracts would be unrecoverable (UUPS upgrade authority is gated on `UPGRADER_ROLE` held by this single EOA). For a real deploy, rotate the admin to a Safe or hardware-wallet-held EOA before any value lands.
- **Upgrade dry-run executed via `upgradeToAndCall` on a test impl?** no — Phase 8.0/8.1's E2E tests on Anvil are the dry-run.
- **Founder key rotation rehearsed?** no — single-EOA setup makes rotation a re-deploy.
