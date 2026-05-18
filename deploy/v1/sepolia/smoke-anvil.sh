#!/usr/bin/env bash
# Smoke-tests deploy.sh + bootstrap.sh end-to-end against a local Anvil
# chain. This is the developer-facing pre-flight for the operator scripts —
# run it before opening a PR that touches deploy/v1/sepolia/.
#
# What it does:
#   1. Spawns anvil on a free port (chain id 31337).
#   2. Runs deploy.sh with DEPLOY_SCRIPT_REL=script/DeployAnvil.s.sol so the
#      DeploySepolia.s.sol chainid assert is bypassed.
#   3. Runs bootstrap.sh against the same Anvil.
#   4. Asserts on-chain state via cast: Registry.isMinted(founder) == true,
#      Federation.genesisDone == true, Ledger.getStake(founder).available > 0.
#   5. Kills anvil unconditionally on exit.
#
# Requires anvil + forge + cast + jq + go on PATH.

set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
CORE_DIR=$(cd "${SCRIPT_DIR}/../../.." && pwd)

# Anvil dev account #0 — well-known Foundry default key + address. Founders
# the smoke deploy and acts as the founder for genesis.
ANVIL_PORT="${ANVIL_PORT:-19545}"
ANVIL_KEY=0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80
ANVIL_ADDR=0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266
RPC="http://127.0.0.1:${ANVIL_PORT}"

for bin in anvil forge cast jq go; do
    if ! command -v "${bin}" >/dev/null 2>&1; then
        echo "error: ${bin} not on PATH" >&2
        exit 1
    fi
done

ANVIL_LOG=$(mktemp -t smoke-anvil-XXXXXX.log)
cleanup() {
    if [[ -n "${ANVIL_PID:-}" ]] && kill -0 "${ANVIL_PID}" 2>/dev/null; then
        kill "${ANVIL_PID}" 2>/dev/null || true
        wait "${ANVIL_PID}" 2>/dev/null || true
    fi
    rm -f "${ANVIL_LOG}"
}
trap cleanup EXIT

echo ">> smoke: starting anvil on ${RPC}"
anvil --port "${ANVIL_PORT}" --chain-id 31337 >"${ANVIL_LOG}" 2>&1 &
ANVIL_PID=$!

# Wait up to 10s for the RPC to come up.
for _ in $(seq 1 20); do
    if cast chain-id --rpc-url "${RPC}" >/dev/null 2>&1; then
        break
    fi
    sleep 0.5
done
if ! cast chain-id --rpc-url "${RPC}" >/dev/null 2>&1; then
    echo "error: anvil did not become ready within 10s" >&2
    echo "--- anvil log ---" >&2
    tail -20 "${ANVIL_LOG}" >&2
    exit 1
fi

echo ">> smoke: running deploy.sh against Anvil"
# Anvil is local — force ADAMATON_TOR=0 to avoid routing through Tor
# (the SOCKS5 path would fail against 127.0.0.1 anyway). Use the raw
# private key path; keystore prompting would block the smoke run.
SEPOLIA_RPC="${RPC}" \
DEPLOYER_KEY="${ANVIL_KEY}" \
SAFE_ADDRESS="${ANVIL_ADDR}" \
DEPLOY_SCRIPT_REL="script/DeployAnvil.s.sol" \
CHAIN_ID=31337 \
ADAMATON_TOR=0 \
    "${SCRIPT_DIR}/deploy.sh"

echo ">> smoke: running bootstrap.sh against Anvil"
SEPOLIA_RPC="${RPC}" \
FOUNDER_PRIVATE_KEY="${ANVIL_KEY}" \
ADAMATON_TOR=0 \
    "${SCRIPT_DIR}/bootstrap.sh"

echo ">> smoke: verifying on-chain state via cast"
REGISTRY=$(jq -r .contracts.Registry "${SCRIPT_DIR}/addresses.json")
LEDGER=$(jq -r .contracts.Ledger "${SCRIPT_DIR}/addresses.json")
FEDERATION=$(jq -r .contracts.Federation "${SCRIPT_DIR}/addresses.json")

is_minted=$(cast call "${REGISTRY}" "isMinted(address)(bool)" "${ANVIL_ADDR}" --rpc-url "${RPC}")
if [[ "${is_minted}" != "true" ]]; then
    echo "error: Registry.isMinted(founder) = ${is_minted}, want true" >&2
    exit 1
fi
echo "   Registry.isMinted(founder)        = true"

genesis_done=$(cast call "${FEDERATION}" "genesisDone()(bool)" --rpc-url "${RPC}")
if [[ "${genesis_done}" != "true" ]]; then
    echo "error: Federation.genesisDone = ${genesis_done}, want true" >&2
    exit 1
fi
echo "   Federation.genesisDone            = true"

# cast returns (available, lockedTotal) on two lines; take the first.
available=$(cast call "${LEDGER}" "getStake(address)(uint256,uint256)" "${ANVIL_ADDR}" --rpc-url "${RPC}" | head -n1 | awk '{print $1}')
if [[ -z "${available}" || "${available}" == "0" ]]; then
    echo "error: Ledger.getStake(founder).available = ${available}, want > 0" >&2
    exit 1
fi
echo "   Ledger.getStake(founder).available = ${available} wei"

echo ">> smoke: all assertions passed"
