#!/usr/bin/env bash
# Drives founder-genesis Phase 1 against the Base Sepolia contracts
# deployed by deploy.sh. Wraps Part C's `cmd/p2p-bootstrap genesis`.
#
# Sequence (from docs/p2p-plan/v1-eth-foundation.md § "Bootstrap mechanics" Phase 1):
#   1. Federation.bootstrapGenesis(founder, premineEarnedScore, premineDonatedWei)
#   2. Registry.mintIdentity(founder, bytes32(0))   -- genesis bypass path
#   3. Federation.setPerClientCredit(perNodeMaxWei, totalExposureWei)
#   4. Ledger.depositStake() {value: workingStakeWei}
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

# Pre-check: Part C's bootstrap CLI must exist.
if [[ ! -d "${BOOTSTRAP_PKG}" ]]; then
    echo "error: cmd/p2p-bootstrap not present; this script awaits Part C." >&2
    echo "Missing: ${BOOTSTRAP_PKG}" >&2
    echo "See docs/p2p-plan/v1.0-part-C-bootstrap.md." >&2
    exit 1
fi

# Pre-check: bootstrap.yaml present.
if [[ ! -f "${BOOTSTRAP_YAML}" ]]; then
    echo "error: bootstrap config missing at ${BOOTSTRAP_YAML}" >&2
    exit 1
fi

# Pre-check: addresses.json present and populated.
if [[ ! -f "${ADDRESSES_JSON}" ]]; then
    echo "error: ${ADDRESSES_JSON} missing; run deploy.sh first" >&2
    exit 1
fi
if command -v jq >/dev/null 2>&1; then
    registry_addr=$(jq -r '.contracts.Registry // ""' "${ADDRESSES_JSON}")
    if [[ -z "${registry_addr}" || "${registry_addr}" == "null" ]]; then
        echo "error: Registry address empty in ${ADDRESSES_JSON}; run deploy.sh first" >&2
        exit 1
    fi
fi

cd "${CORE_DIR}"

# Hand-off to the Go CLI. Flags here match the documented Part C surface;
# if Part C lands additional flags (e.g. --gas-tip, --confirmations), wire
# them through as additional optional pass-throughs.
#
# TODO(part-c): confirm that --key-env, --rpc, --addresses, --config match
# the final cmd/p2p-bootstrap genesis flag shape once Part C merges.
echo ">> Driving founder-genesis Phase 1 against Base Sepolia..."
GOWORK=off go run ./cmd/p2p-bootstrap genesis \
    --config "${BOOTSTRAP_YAML}" \
    --rpc "${SEPOLIA_RPC}" \
    --key-env FOUNDER_PRIVATE_KEY \
    --addresses "${ADDRESSES_JSON}"

echo ""
echo ">> Founder-genesis complete. Verify with the cast snippets in deploy/v1/sepolia/README.md."
