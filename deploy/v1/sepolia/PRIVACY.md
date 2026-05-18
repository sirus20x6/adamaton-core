# Privacy guide for the Base Sepolia deploy pipeline

This document is the privacy contract for `deploy/v1/sepolia/`. The
scripts default to a privacy-respecting workflow; opt-outs exist for
operators who don't care or have specific reasons to bypass them.

## What is — and isn't — private about an Ethereum deploy

A public blockchain is a public chain. Once your transactions land
on Base Sepolia, every action you take with your operator EOA is
visible to anyone running an indexer:

- Contract addresses you deploy
- Bytecode you publish
- Method calls you make and their arguments
- The address that signed each tx

That part is unavoidable — it's the nature of the chain.

What we *can* control with this pipeline:

1. **The link between your real-world identity (IP, machine, login) and your
   on-chain address.** RPC providers see every request your machine
   sends; they can correlate IP → address → behavior.
2. **The link between your private key and any persistent file on disk.**
   `0x`-hex secrets in shell history, env files, or unencrypted scripts
   are the most common leak vector.
3. **The link between your contracts' source code and your deployer
   identity.** Contract verification on Basescan/Etherscan publishes
   metadata that ties your bytecode to your deploy account; even with
   Tor in front, that's one more breadcrumb.

This pipeline addresses all three. The first defaults to Tor; the second
uses encrypted keystores; the third is opt-in only.

## Threat model assumptions

We assume:

- You're a solo or small-team operator running deploys from a laptop or
  small VPS, **not** a regulated enterprise.
- You can install local packages (`apt install tor torsocks`, `cast wallet`).
- You **cannot** afford to run a full Ethereum node (50–1000 GB SSD,
  bandwidth, uptime — the privacy gold standard, but operationally heavy).
- You are willing to type a keystore password during deploys.

We do **not** assume:

- Anonymity from a state-level adversary doing global traffic analysis.
  (That's a much harder problem requiring tools and operational discipline
  far beyond this guide.)
- Hardware wallet ownership. This is a software-only pipeline by design.
- That you trust safe.global, Infura, Alchemy, or any other hosted service.
  None of them are required.

## RPC routing — Tor by default

The Ethereum JSON-RPC endpoint sees every transaction you submit, your
IP, your user-agent, and your address. To break the IP → address link,
the deploy and bootstrap scripts route all RPC traffic through Tor by
default.

### Setup (Debian / Ubuntu / similar)

```bash
sudo apt install tor torsocks
sudo systemctl enable --now tor
# Tor's SOCKS5 listener on 127.0.0.1:9050 is what torsocks targets.
```

### Setup (macOS via Homebrew)

```bash
brew install tor torsocks
brew services start tor
```

### Verify Tor is reachable

```bash
torsocks curl -s https://check.torproject.org/api/ip | jq .
# Expected: {"IsTor": true, "IP": "<some exit node IP>"}
```

If `IsTor: false` or the request times out, Tor isn't running or the
SOCKS5 port isn't 9050 — fix that before deploying.

### How the scripts use Tor

When `ADAMATON_TOR=1` (default), `deploy.sh` and `bootstrap.sh` prefix
every `forge`, `cast`, and `go run` invocation with `torsocks --`. The
process's TCP traffic is silently redirected through Tor; nothing leaks
out the clearnet interface.

To verify, watch your traffic:

```bash
ss -tnp | grep -E '(9050|cast|forge)'
# Expected: connections to 127.0.0.1:9050, not to the RPC host directly.
```

### Opting out

```bash
ADAMATON_TOR=0 ./deploy/v1/sepolia/deploy.sh
```

Reasons you might:

- You already run your own Ethereum node and route via `localhost`.
- You're on a VPN you trust more than Tor (some Tor exits are
  rate-limited or blocked by RPC providers).
- You're operating on a corporate / regulated network where Tor is
  blocked at the firewall.

### Using i2p, a custom SOCKS5, or a self-hosted node

Set `ADAMATON_TOR=0` and configure your environment's standard SOCKS5
proxy variable before invoking the script:

```bash
# i2p: SOCKS5 on 127.0.0.1:4447 (default i2pd config)
export ALL_PROXY=socks5://127.0.0.1:4447

# Custom SOCKS5
export ALL_PROXY=socks5://127.0.0.1:1080

# Or: your own Ethereum node
export SEPOLIA_RPC=http://127.0.0.1:8545

ADAMATON_TOR=0 ./deploy/v1/sepolia/deploy.sh
```

Foundry's HTTP client honors `ALL_PROXY` / `HTTPS_PROXY` env vars; setting
one is enough.

## Key storage — encrypted keystore

Never put a raw `0x`-hex private key in your shell history, env file, or
unencrypted on disk. The pipeline supports two key paths:

### Path A — encrypted keystore (recommended for interactive deploys)

```bash
# One-time: import (or generate) a key into Foundry's keystore.
cast wallet import deployer --interactive
# (Paste the 0x-hex private key when prompted; set a strong password.)

# Or: generate a fresh keystore key.
cast wallet new --keystore-dir ~/.foundry/keystores deployer

# Use it in deploys — script will prompt for password at runtime.
DEPLOYER_ACCOUNT=deployer ./deploy/v1/sepolia/deploy.sh
```

Keystore files live in `~/.foundry/keystores/<name>` as
password-encrypted JSON. They are useless to an attacker without the
password.

### Path B — env-var private key (CI / automation only)

```bash
export DEPLOYER_KEY=0xabc...
./deploy/v1/sepolia/deploy.sh
```

Acceptable when:

- The script runs unattended (no interactive prompt available).
- The env var lives only in the runner's memory (e.g. injected by a
  secrets manager).

**Don't** do this on your daily-driver shell — `DEPLOYER_KEY=0x...` in
`~/.bash_history` is the single most common rekt vector for solo deploys.

The script accepts whichever you provide; if both are set, the keystore
wins.

## Contract verification — opt-in only

Foundry can submit your contracts' source + metadata to Basescan during
deploy (the `--verify` flag). This:

- **Pro:** users see decompiled, readable source in Basescan UI.
- **Con:** publishes the link between your bytecode and your deployer
  account; submits source code to Etherscan's centralized servers; sends
  Etherscan a clearnet request even if your `cast send` calls go via Tor
  (because Foundry's verifier targets `api.etherscan.io` directly, and
  proxy support there is flakier).

The pipeline defaults to **verification off**. Set `BASESCAN_VERIFY=1`
to enable it.

```bash
export BASESCAN_VERIFY=1
export BASESCAN_API_KEY=<your key>
./deploy/v1/sepolia/deploy.sh
```

You can also verify post-hoc once the deploy stabilizes, by running
`forge verify-contract` separately — preserving the option to make the
verification request itself from a different network context.

## Faucet privacy — the unavoidable leak

Sepolia faucets (Alchemy, Coinbase, etc.) require some form of
verification before granting testnet ETH:

- GitHub OAuth login
- Coinbase account
- Captcha + IP rate limit
- Twitter / Discord verification

This links your real-world identity (whatever the faucet is checking)
to the EOA the faucet pays out to. There is **no clean fix** for this on
public testnets — testnet ETH has no market price, so faucets gate
access on identity instead.

Mitigations, ranked:

1. **Use a privacy-conscious faucet** that asks for nothing but a captcha:
   - `https://faucet.quicknode.com/base/sepolia` — captcha only
   - Periodically check `https://faucetlink.to/sepolia` for current
     options; what's identity-gated changes.
2. **Faucet to a burner EOA first**, then transfer to your operator EOA.
   The faucet sees identity A → burner; chain shows burner → operator.
   Anyone correlating across both is a non-trivial graph problem.
3. **Use Tor when claiming.** This breaks the IP correlation even when
   the faucet asks for OAuth.
4. **Accept the leak** if you're operating openly anyway. Sepolia is
   public; if your project name is on GitHub, the faucet leak adds
   nothing.

## What's still public

Even with Tor + keystore + no verification, the chain itself reveals:

- The deployer's EOA address
- The contract addresses and their bytecode
- Every method call and its arguments (calldata is plaintext)
- Block timestamps, which a sufficiently determined adversary can
  correlate with your timezone via repeated observation

If your threat model requires hiding these, the answer is not
"better deploy scripts" — it's "don't deploy to a public chain". L2s
with privacy primitives (Aztec, Aleo, monero-style chains) exist but
are out of scope for this v1.0.

## Quick checklist before pressing the button

- [ ] `tor` running, `torsocks curl https://check.torproject.org/api/ip` returns `IsTor: true`
- [ ] `DEPLOYER_ACCOUNT` set to a keystore name (NOT `DEPLOYER_KEY` in your shell)
- [ ] `FOUNDER_ACCOUNT` set similarly (or equal to deployer)
- [ ] `BASESCAN_VERIFY` is unset OR you have a reason for it being set
- [ ] `SEPOLIA_RPC` points at a public endpoint (the script will route through Tor)
- [ ] `SAFE_ADDRESS` set to your own admin EOA address — this is just the address that gets `DEFAULT_ADMIN_ROLE` / `UPGRADER_ROLE`, no actual Safe involved (see README.md)
- [ ] No `0x`-hex secrets in your current shell's `history`

Then: `./deploy/v1/sepolia/deploy.sh`.
