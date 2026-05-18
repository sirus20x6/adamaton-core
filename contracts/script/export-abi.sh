#!/usr/bin/env bash
# export-abi.sh — extract pure-ABI JSON for the four v1.0 contracts and
# their interfaces into ./abi/ for Part B's abigen consumption. Idempotent.
#
# Run from anywhere; the script chdirs into the contracts/ root first.
#
# Toolchain note: `forge` on $PATH may resolve to an unrelated AI-shell
# binary. Prepend the canonical Foundry install dir so we always pick
# the real forge.

set -euo pipefail

cd "$(dirname "$0")/.."

if [[ -d "$HOME/.config/.foundry/bin" ]]; then
    export PATH="$HOME/.config/.foundry/bin:$PATH"
fi

command -v forge >/dev/null || { echo "forge not found on PATH"; exit 1; }
command -v jq    >/dev/null || { echo "jq not found on PATH"; exit 1; }

echo "[export-abi] running forge build..."
forge build >/dev/null

mkdir -p abi

contracts=(Registry Ledger Federation Audit StealthAnnouncer IRegistry ILedger IFederation IAudit IStealthAnnouncer IReputationVerifier)
exported=0
for c in "${contracts[@]}"; do
    src="out/$c.sol/$c.json"
    if [[ ! -f "$src" ]]; then
        echo "[export-abi] WARNING: $src missing; skipping $c"
        continue
    fi
    jq '.abi' "$src" > "abi/$c.json"
    echo "[export-abi] wrote abi/$c.json"
    exported=$((exported + 1))
done

echo "[export-abi] done — $exported/${#contracts[@]} ABIs exported to abi/"
