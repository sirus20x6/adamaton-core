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
# Privacy posture (see deploy/v1/sepolia/PRIVACY.md):
#   - RPC traffic routes through Tor by default (ADAMATON_TOR=1).
#   - Founder key is read from a Foundry encrypted keystore by default
#     (FOUNDER_ACCOUNT=<name>). For unattended/CI use, FOUNDER_PRIVATE_KEY=0x...
#     is accepted as a fallback.
#
# Required env: SEPOLIA_RPC, plus one of (FOUNDER_ACCOUNT, FOUNDER_PRIVATE_KEY).
#
# See deploy/v1/sepolia/README.md for the full operator runbook and
# deploy/v1/sepolia/PRIVACY.md for the privacy contract.
set -euo pipefail

: "${SEPOLIA_RPC:?set Base Sepolia RPC URL (e.g. https://sepolia.base.org)}"

if [[ -z "${FOUNDER_ACCOUNT:-}" && -z "${FOUNDER_PRIVATE_KEY:-}" ]]; then
    echo "error: set FOUNDER_ACCOUNT=<keystore name> (preferred) or FOUNDER_PRIVATE_KEY=0x... (CI fallback)" >&2
    echo "        manage keystores via: cast wallet import <name> --interactive" >&2
    exit 1
fi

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

# Pre-check: cast on PATH (needed to derive FOUNDER_ADDRESS).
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

# Tor-by-default wrapper. See PRIVACY.md.
ADAMATON_TOR="${ADAMATON_TOR:-1}"
if [[ "${ADAMATON_TOR}" == "1" ]]; then
    if ! command -v torsocks >/dev/null 2>&1; then
        echo "error: ADAMATON_TOR=1 but torsocks not found on PATH" >&2
        echo "install via: apt install tor torsocks (or set ADAMATON_TOR=0 to bypass)" >&2
        exit 1
    fi
    # torsocks 2.5+ does not accept `--` as an option terminator; it
    # treats `--` as a literal command name. Pass the wrapped command
    # directly.
    TOR_WRAP=(torsocks)
    echo ">> ADAMATON_TOR=1: bootstrap CLI + RPC traffic will route through Tor"
else
    TOR_WRAP=()
    echo ">> ADAMATON_TOR=0: bootstrap CLI + RPC traffic will go direct (see PRIVACY.md)"
fi

# Derive FOUNDER_ADDRESS from whichever key source the operator provided.
# Keystore wins if both are set.
if [[ -n "${FOUNDER_ACCOUNT:-}" ]]; then
    FOUNDER_ADDRESS=$(cast wallet address --account "${FOUNDER_ACCOUNT}")
    if [[ -n "${FOUNDER_PRIVATE_KEY:-}" ]]; then
        echo "note: both FOUNDER_ACCOUNT and FOUNDER_PRIVATE_KEY set; keystore wins" >&2
    fi
else
    FOUNDER_ADDRESS=$(cast wallet address --private-key "${FOUNDER_PRIVATE_KEY}")
fi
if [[ -z "${FOUNDER_ADDRESS}" ]]; then
    echo "error: failed to derive founder address from configured key source" >&2
    exit 1
fi

# The bootstrap CLI currently reads the founder key from an env var.
# When the operator provided a keystore, decrypt it once into a transient
# env var that lives only for the duration of this script (and never lands
# on disk, in shell history, or in the process env of anything but the
# go subcommand below).
if [[ -n "${FOUNDER_ACCOUNT:-}" ]]; then
    FOUNDER_PRIVATE_KEY=$(cast wallet private-key --account "${FOUNDER_ACCOUNT}")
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
    "${TOR_WRAP[@]}" go run ./cmd/p2p-bootstrap genesis \
        --config "${BOOTSTRAP_YAML}" \
        --rpc "${SEPOLIA_RPC}"

echo ""
echo ">> Founder-genesis complete. Verify with the cast snippets in deploy/v1/sepolia/README.md."
