#!/usr/bin/env bash
# Drives founder-genesis Phase 1 against the Base Sepolia contracts
# deployed by deploy.sh. Wraps Part C's `cmd/p2p-bootstrap genesis`.
#
# Sequence (from docs/p2p-plan/v1-eth-foundation.md § "Bootstrap mechanics" Phase 1):
#   1. Federation.bootstrapGenesis(founder, premineEarnedScore, premineDonatedWei)
#   2. Registry.grantRole(FEDERATION_ROLE, safe) — temp elevation
#   3. Registry.mintIdentity(founder, bytes32(0))
#   4. Registry.revokeRole(FEDERATION_ROLE, safe)
#   5. Federation.setPerClientCredit(perNodeMaxWei, totalExposureWei)
#   6. Ledger.depositStake() {value: workingStakeWei}
#
# Required env: SEPOLIA_RPC, FOUNDER_PRIVATE_KEY
#
# See deploy/v1/sepolia/README.md for the full operator runbook.
set -euo pipefail

: "${SEPOLIA_RPC:?set Base Sepolia RPC URL (e.g. https://sepolia.base.org)}"
: "${FOUNDER_PRIVATE_KEY:?set founder private key (0x-prefixed hex); may equal DEPLOYER_KEY for soft-launch}"

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
CORE_DIR=$(cd "${SCRIPT_DIR}/../../.." && pwd)
BOOTSTRAP_PKG="${CORE_DIR}/cmd/p2p-bootstrap"
BOOTSTRAP_YAML="${SCRIPT_DIR}/bootstrap.yaml"
ADDRESSES_JSON="${SCRIPT_DIR}/addresses.json"

# Pre-check: Go on PATH.
if ! command -v go >/dev/null 2>&1; then
    echo "error: go not found on PATH" >&2
    echo "install Go 1.25+ from https://go.dev/dl/" >&2
    exit 1
fi

# Pre-check: cast on PATH (needed to derive FOUNDER_ADDRESS from the key).
if ! command -v cast >/dev/null 2>&1; then
    echo "error: cast not found on PATH" >&2
    echo "install Foundry: curl -L https://foundry.paradigm.xyz | bash && foundryup" >&2
    exit 1
fi

# Pre-check: jq on PATH (we read addresses.json).
if ! command -v jq >/dev/null 2>&1; then
    echo "error: jq required to read addresses.json" >&2
    echo "install via: apt install jq | brew install jq" >&2
    exit 1
fi

# Pre-check: bootstrap CLI present.
if [[ ! -d "${BOOTSTRAP_PKG}" ]]; then
    echo "error: cmd/p2p-bootstrap not present at ${BOOTSTRAP_PKG}" >&2
    exit 1
fi

# Pre-check: bootstrap.yaml present.
if [[ ! -f "${BOOTSTRAP_YAML}" ]]; then
    echo "error: bootstrap config missing at ${BOOTSTRAP_YAML}" >&2
    exit 1
fi

# Pre-check: addresses.json present and populated with PROXY addresses.
if [[ ! -f "${ADDRESSES_JSON}" ]]; then
    echo "error: ${ADDRESSES_JSON} missing; run deploy.sh first" >&2
    exit 1
fi
REGISTRY_ADDRESS=$(jq -r '.contracts.Registry // ""' "${ADDRESSES_JSON}")
LEDGER_ADDRESS=$(jq -r '.contracts.Ledger // ""' "${ADDRESSES_JSON}")
FEDERATION_ADDRESS=$(jq -r '.contracts.Federation // ""' "${ADDRESSES_JSON}")
for name_addr in "Registry=${REGISTRY_ADDRESS}" "Ledger=${LEDGER_ADDRESS}" "Federation=${FEDERATION_ADDRESS}"; do
    name="${name_addr%%=*}"
    addr="${name_addr#*=}"
    if [[ -z "${addr}" || "${addr}" == "null" ]]; then
        echo "error: ${name} address empty in ${ADDRESSES_JSON}; run deploy.sh first" >&2
        exit 1
    fi
done

# Derive FOUNDER_ADDRESS from the private key. BootstrapGenesis.s.sol reads
# it from env via vm.envAddress; cast handles the secp256k1 -> address
# derivation without us hardcoding a Go helper.
FOUNDER_ADDRESS=$(cast wallet address --private-key "${FOUNDER_PRIVATE_KEY}")
if [[ -z "${FOUNDER_ADDRESS}" ]]; then
    echo "error: failed to derive founder address from FOUNDER_PRIVATE_KEY" >&2
    exit 1
fi

cd "${CORE_DIR}"

echo ">> Driving founder-genesis Phase 1 (chain id from bootstrap.yaml)..."
echo ">> founder=${FOUNDER_ADDRESS}"
echo ">> registry=${REGISTRY_ADDRESS}  ledger=${LEDGER_ADDRESS}  federation=${FEDERATION_ADDRESS}"

# The CLI surfaces --config + --rpc + --key-file. Founder.key_env in YAML
# tells it which env var to read the key from; FOUNDER_PRIVATE_KEY is the
# canonical name. Contract addresses + founder address are forwarded to
# forge via os.Environ() since the YAML schema doesn't model them.
GOWORK=off \
    REGISTRY_ADDRESS="${REGISTRY_ADDRESS}" \
    LEDGER_ADDRESS="${LEDGER_ADDRESS}" \
    FEDERATION_ADDRESS="${FEDERATION_ADDRESS}" \
    FOUNDER_ADDRESS="${FOUNDER_ADDRESS}" \
    FOUNDER_PRIVATE_KEY="${FOUNDER_PRIVATE_KEY}" \
    P2P_BOOTSTRAP_FOUNDER="${FOUNDER_ADDRESS}" \
    go run ./cmd/p2p-bootstrap genesis \
        --config "${BOOTSTRAP_YAML}" \
        --rpc "${SEPOLIA_RPC}"

echo ""
echo ">> Founder-genesis complete. Verify with the cast snippets in deploy/v1/sepolia/README.md."
