#!/usr/bin/env bash
# Deploys the v1.0 contracts (Registry, Ledger, Federation, Audit; all
# UUPS proxies) to Base Sepolia by wrapping Part A's
# `script/DeploySepolia.s.sol`. On success, records the deployed
# addresses + tx hashes to `deploy/v1/sepolia/addresses.json`.
#
# Privacy posture (see deploy/v1/sepolia/PRIVACY.md):
#   - RPC traffic routes through Tor by default (ADAMATON_TOR=1). Set
#     ADAMATON_TOR=0 to bypass (e.g. you run a local node).
#   - Deployer key is read from a Foundry encrypted keystore by default
#     (DEPLOYER_ACCOUNT=<name>). For unattended/CI use, DEPLOYER_KEY=0x...
#     is accepted as a fallback.
#   - Contract verification on Basescan is OPT-IN; set BASESCAN_VERIFY=1
#     (plus BASESCAN_API_KEY) to enable.
#
# Required env: SEPOLIA_RPC, SAFE_ADDRESS (= your admin EOA), plus one of
# (DEPLOYER_ACCOUNT, DEPLOYER_KEY).
#
# See deploy/v1/sepolia/README.md for the full operator runbook and
# deploy/v1/sepolia/PRIVACY.md for the privacy contract.
set -euo pipefail

: "${SEPOLIA_RPC:?set Base Sepolia RPC URL (e.g. https://sepolia.base.org)}"
: "${SAFE_ADDRESS:?set admin EOA address (gets DEFAULT_ADMIN_ROLE + UPGRADER_ROLE; can be any address you control — no Safe required)}"

if [[ -z "${DEPLOYER_ACCOUNT:-}" && -z "${DEPLOYER_KEY:-}" ]]; then
    echo "error: set DEPLOYER_ACCOUNT=<keystore name> (preferred) or DEPLOYER_KEY=0x... (CI fallback)" >&2
    echo "        manage keystores via: cast wallet import <name> --interactive" >&2
    exit 1
fi

# Resolve key paths relative to this script so it works regardless of pwd.
SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
CORE_DIR=$(cd "${SCRIPT_DIR}/../../.." && pwd)
CONTRACTS_DIR="${CORE_DIR}/contracts"
ADDRESSES_OUT="${SCRIPT_DIR}/addresses.json"

# Pre-check: forge on PATH.
if ! command -v forge >/dev/null 2>&1; then
    echo "error: forge not found on PATH" >&2
    echo "install Foundry: curl -L https://foundry.paradigm.xyz | bash && foundryup" >&2
    exit 1
fi

# Pre-check: jq on PATH (we refuse to hand-roll JSON in bash).
if ! command -v jq >/dev/null 2>&1; then
    echo "error: jq required to record addresses" >&2
    echo "install via: apt install jq | brew install jq" >&2
    exit 1
fi

# Tor-by-default wrapper. See PRIVACY.md for the rationale.
ADAMATON_TOR="${ADAMATON_TOR:-1}"
if [[ "${ADAMATON_TOR}" == "1" ]]; then
    if ! command -v torsocks >/dev/null 2>&1; then
        echo "error: ADAMATON_TOR=1 but torsocks not found on PATH" >&2
        echo "install via: apt install tor torsocks  (Debian/Ubuntu)" >&2
        echo "         or: brew install tor torsocks  (macOS)" >&2
        echo "         or: ADAMATON_TOR=0 to bypass Tor (see PRIVACY.md)" >&2
        exit 1
    fi
    # torsocks 2.5+ does not accept `--` as an option terminator; it
    # treats `--` as a literal command name and fails with
    # "ERROR: -- cannot be found." Pass the wrapped command directly.
    TOR_WRAP=(torsocks)
    echo ">> ADAMATON_TOR=1: forge + RPC traffic will route through Tor"
else
    TOR_WRAP=()
    echo ">> ADAMATON_TOR=0: forge + RPC traffic will go direct (see PRIVACY.md)"
fi

# Pre-check: Part A's deploy script must exist.
# DEPLOY_SCRIPT_REL is overridable so smoke-anvil.sh can point at
# DeployAnvil.s.sol against chain 31337. Operator runs leave it at the
# default Sepolia target.
DEPLOY_SCRIPT_REL="${DEPLOY_SCRIPT_REL:-script/DeploySepolia.s.sol}"
CHAIN_ID="${CHAIN_ID:-84532}"
DEPLOY_SCRIPT="${CONTRACTS_DIR}/${DEPLOY_SCRIPT_REL}"
if [[ ! -f "${DEPLOY_SCRIPT}" ]]; then
    echo "error: deploy script not present at ${DEPLOY_SCRIPT}" >&2
    echo "See docs/p2p-plan/v1.0-part-A-contracts.md." >&2
    exit 1
fi

cd "${CONTRACTS_DIR}"

# Build the forge invocation.
FORGE_ARGS=(
    script "${DEPLOY_SCRIPT_REL}"
    --rpc-url "${SEPOLIA_RPC}"
    --broadcast
    -vvv
)

# Key source: keystore (preferred) or raw env-var key (CI fallback).
if [[ -n "${DEPLOYER_ACCOUNT:-}" ]]; then
    FORGE_ARGS+=(--account "${DEPLOYER_ACCOUNT}")
    if [[ -n "${DEPLOYER_KEY:-}" ]]; then
        echo "note: both DEPLOYER_ACCOUNT and DEPLOYER_KEY set; keystore wins" >&2
    fi
else
    FORGE_ARGS+=(--private-key "${DEPLOYER_KEY}")
fi

# Verification: opt-in only. PRIVACY.md explains the leak.
if [[ "${BASESCAN_VERIFY:-0}" == "1" ]]; then
    if [[ -z "${BASESCAN_API_KEY:-}" ]]; then
        echo "error: BASESCAN_VERIFY=1 requires BASESCAN_API_KEY set" >&2
        exit 1
    fi
    FORGE_ARGS+=(--verify --etherscan-api-key "${BASESCAN_API_KEY}")
    echo "note: BASESCAN_VERIFY=1 — bytecode + metadata will be sent to Basescan (see PRIVACY.md)" >&2
fi

echo ">> Deploying v1.0 contracts via ${DEPLOY_SCRIPT_REL} (chain id ${CHAIN_ID})..."
echo ">> SAFE_ADDRESS=${SAFE_ADDRESS}  (admin EOA — gets DEFAULT_ADMIN_ROLE + UPGRADER_ROLE)"
SAFE_ADDRESS="${SAFE_ADDRESS}" "${TOR_WRAP[@]}" forge "${FORGE_ARGS[@]}"

# Parse the broadcast log. Script base name (e.g. DeploySepolia.s.sol) is
# the directory key forge uses.
SCRIPT_BASE=$(basename "${DEPLOY_SCRIPT_REL}")
BROADCAST_JSON="${CONTRACTS_DIR}/broadcast/${SCRIPT_BASE}/${CHAIN_ID}/run-latest.json"
if [[ ! -f "${BROADCAST_JSON}" ]]; then
    echo "error: broadcast log missing at ${BROADCAST_JSON}" >&2
    echo "forge may have failed silently; re-run with the output above for clues." >&2
    exit 1
fi

# Deploy.s.sol emits 8 CREATE transactions in pairs:
#   <Name>-impl, ERC1967Proxy, <Name>-impl, ERC1967Proxy, ...
# We pair each impl with the immediately-following ERC1967Proxy and
# record the PROXY address — that is the canonical entry point with
# initialize()'d role state. Picking up the impl address would point
# downstream callers (bootstrap.sh) at uninitialized contracts and
# produce AccessControlUnauthorizedAccount(GENESIS) on first call.
declare -a CONTRACTS=(Registry Ledger Federation Audit)
pair_jq='
  [.transactions[] | select(.transactionType=="CREATE" or .transactionType=="CREATE2")] as $cs
  | reduce range(0; $cs | length) as $i (
      {Registry:"",Ledger:"",Federation:"",Audit:""};
      if $i > 0
         and $cs[$i].contractName == "ERC1967Proxy"
         and ($cs[$i-1].contractName as $n
              | $n=="Registry" or $n=="Ledger" or $n=="Federation" or $n=="Audit")
      then .[$cs[$i-1].contractName] = $cs[$i][$field]
      else .
      end
    )
'
addresses_map=$(jq --arg field contractAddress "${pair_jq}" "${BROADCAST_JSON}")
hashes_map=$(jq --arg field hash "${pair_jq}" "${BROADCAST_JSON}")
for name in "${CONTRACTS[@]}"; do
    addr=$(jq -r --arg n "${name}" '.[$n] // ""' <<<"${addresses_map}")
    if [[ -z "${addr}" || "${addr}" == "null" ]]; then
        echo "warn: no ${name}-impl → ERC1967Proxy pair found in broadcast log; address will be empty" >&2
    fi
done

deployed_at=$(date -u +%Y-%m-%dT%H:%M:%SZ)
case "${CHAIN_ID}" in
    84532)    CHAIN_LABEL="base-sepolia" ;;
    11155111) CHAIN_LABEL="sepolia" ;;
    31337)    CHAIN_LABEL="anvil-local" ;;
    *)        CHAIN_LABEL="chain-${CHAIN_ID}" ;;
esac
jq -n \
    --arg chain "${CHAIN_LABEL}" \
    --argjson chain_id "${CHAIN_ID}" \
    --arg deployed_at "${deployed_at}" \
    --argjson tx_hashes "${hashes_map}" \
    --argjson contracts "${addresses_map}" \
    '{chain: $chain, chain_id: $chain_id, deployed_at: $deployed_at, tx_hashes: $tx_hashes, contracts: $contracts}' \
    > "${ADDRESSES_OUT}"

echo ""
echo ">> Deploy complete (${CHAIN_LABEL}); addresses recorded to deploy/v1/sepolia/addresses.json"
echo ">> Next: ./deploy/v1/sepolia/bootstrap.sh (drives founder-genesis Phase 1)"
echo ">> Then: copy LAST_DEPLOY.md.template -> LAST_DEPLOY.md and fill in tx hashes."
