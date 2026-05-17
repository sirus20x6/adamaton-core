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

# Build the forge invocation. We pass --verify only when an API key is set;
# otherwise Foundry would warn about empty creds.
FORGE_ARGS=(
    script "${DEPLOY_SCRIPT_REL}"
    --rpc-url "${SEPOLIA_RPC}"
    --private-key "${DEPLOYER_KEY}"
    --broadcast
    -vvv
)
if [[ -n "${BASESCAN_API_KEY:-}" ]]; then
    FORGE_ARGS+=(--verify --etherscan-api-key "${BASESCAN_API_KEY}")
fi

echo ">> Deploying v1.0 contracts via ${DEPLOY_SCRIPT_REL} (chain id ${CHAIN_ID})..."
echo ">> SAFE_ADDRESS=${SAFE_ADDRESS}"
SAFE_ADDRESS="${SAFE_ADDRESS}" forge "${FORGE_ARGS[@]}"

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
    84532) CHAIN_LABEL="base-sepolia" ;;
    31337) CHAIN_LABEL="anvil-local" ;;
    *)     CHAIN_LABEL="chain-${CHAIN_ID}" ;;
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
