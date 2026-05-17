#!/usr/bin/env bash
# Deploys the v1.0 contracts (Registry, Ledger, Federation, Audit; all
# UUPS proxies) to Base Sepolia by wrapping Part A's
# `script/DeploySepolia.s.sol`. On success, records the deployed
# addresses + tx hashes to `deploy/v1/sepolia/addresses.json`.
#
# Required env: SEPOLIA_RPC, DEPLOYER_KEY, SAFE_ADDRESS
# Optional env: BASESCAN_API_KEY (enables Basescan contract verification)
#
# See deploy/v1/sepolia/README.md for the full operator runbook.
set -euo pipefail

: "${SEPOLIA_RPC:?set Base Sepolia RPC URL (e.g. https://sepolia.base.org)}"
: "${DEPLOYER_KEY:?set deployer private key (0x-prefixed hex)}"
: "${SAFE_ADDRESS:?set Gnosis Safe address (upgrade authority + orchestrator multisig)}"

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

# Pre-check: Part A's deploy script must exist.
DEPLOY_SCRIPT="${CONTRACTS_DIR}/script/DeploySepolia.s.sol"
if [[ ! -f "${DEPLOY_SCRIPT}" ]]; then
    echo "error: Part A's contracts not present; this script awaits Part A." >&2
    echo "Missing: ${DEPLOY_SCRIPT}" >&2
    echo "See docs/p2p-plan/v1.0-part-A-contracts.md." >&2
    exit 1
fi

cd "${CONTRACTS_DIR}"

# Build the forge invocation. We pass --verify only when an API key is set;
# otherwise Foundry would warn about empty creds.
FORGE_ARGS=(
    script script/DeploySepolia.s.sol
    --rpc-url "${SEPOLIA_RPC}"
    --private-key "${DEPLOYER_KEY}"
    --broadcast
    -vvv
)
if [[ -n "${BASESCAN_API_KEY:-}" ]]; then
    FORGE_ARGS+=(--verify --etherscan-api-key "${BASESCAN_API_KEY}")
fi

echo ">> Deploying v1.0 contracts to Base Sepolia (chain id 84532)..."
echo ">> SAFE_ADDRESS=${SAFE_ADDRESS}"
SAFE_ADDRESS="${SAFE_ADDRESS}" forge "${FORGE_ARGS[@]}"

# Parse the broadcast log. Base Sepolia is chain id 84532.
CHAIN_ID=84532
BROADCAST_JSON="${CONTRACTS_DIR}/broadcast/DeploySepolia.s.sol/${CHAIN_ID}/run-latest.json"
if [[ ! -f "${BROADCAST_JSON}" ]]; then
    echo "error: broadcast log missing at ${BROADCAST_JSON}" >&2
    echo "forge may have failed silently; re-run with the output above for clues." >&2
    exit 1
fi

# Each Create transaction in the broadcast log has shape:
#   { "transactionType": "CREATE", "contractName": "<name>",
#     "contractAddress": "0x...", "hash": "0x..." }
# We surface a four-key mapping for the contracts the docs name.
declare -a CONTRACTS=(Registry Ledger Federation Audit)
addresses_map="{}"
hashes_map="{}"
for name in "${CONTRACTS[@]}"; do
    addr=$(jq -r --arg n "${name}" \
        '[.transactions[] | select(.transactionType=="CREATE" and .contractName==$n)] | last | .contractAddress // ""' \
        "${BROADCAST_JSON}")
    txh=$(jq -r --arg n "${name}" \
        '[.transactions[] | select(.transactionType=="CREATE" and .contractName==$n)] | last | .hash // ""' \
        "${BROADCAST_JSON}")
    if [[ -z "${addr}" || "${addr}" == "null" ]]; then
        echo "warn: no Create entry found for ${name} in broadcast log; address will be empty" >&2
    fi
    addresses_map=$(jq --arg n "${name}" --arg a "${addr}" '. + {($n): $a}' <<<"${addresses_map}")
    hashes_map=$(jq --arg n "${name}" --arg h "${txh}" '. + {($n): $h}' <<<"${hashes_map}")
done

deployed_at=$(date -u +%Y-%m-%dT%H:%M:%SZ)
jq -n \
    --arg chain "base-sepolia" \
    --argjson chain_id "${CHAIN_ID}" \
    --arg deployed_at "${deployed_at}" \
    --argjson tx_hashes "${hashes_map}" \
    --argjson contracts "${addresses_map}" \
    '{chain: $chain, chain_id: $chain_id, deployed_at: $deployed_at, tx_hashes: $tx_hashes, contracts: $contracts}' \
    > "${ADDRESSES_OUT}"

echo ""
echo ">> Sepolia deploy complete; addresses recorded to deploy/v1/sepolia/addresses.json"
echo ">> Next: ./deploy/v1/sepolia/bootstrap.sh (drives founder-genesis Phase 1)"
echo ">> Then: copy LAST_DEPLOY.md.template -> LAST_DEPLOY.md and fill in tx hashes."
