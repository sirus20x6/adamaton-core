// Package stealth implements the ERC-5564 stealth-address scheme (id
// 0x01: SECP256k1 + keccak256 + 1-byte view tag) for Phase 8.2 of
// the Adamaton P2P network.
//
// See contracts/docs/ADR-002-stealth-addresses.md for the full
// architectural picture. This package is the cryptographic core that
// every off-chain consumer reuses:
//
//   - adamaton-wallet CLI (cmd/adamaton-wallet) — generation + scan
//   - (future) sweep on the worker side; address derivation on the
//     publisher side.
//   - orchestrator (future) — when OrchestratorConfig.StealthMode is
//     set, the publisher leg derives a stealth address per job and
//     passes it to Ledger.settleJobToStealth.
//   - stealthmonitor daemon (future) — public indexer that records
//     Announce events for any subscriber to scan.
//
// The package has no I/O dependencies (no net, no fs, no logging) so
// each consumer wraps it with its own keystore + transport layer.
// All randomness comes from crypto/rand via go-ethereum's
// crypto.GenerateKey.
//
// Threat model — the Adamaton soft-launch:
//   - Spending key compromise → attacker drains every past + future
//     payment to the worker. Keep cold.
//   - Viewing key compromise → attacker reconstructs the worker's
//     payment history. Stealth still hides the link from the public
//     ledger; the spending key remains safe. Keep on the scanner
//     host only.
//   - Meta-address publication → public knowledge by design. Anyone
//     can derive stealth addresses TO send to you; nobody (without
//     the viewing key) can match those addresses back to your
//     identity.
package stealth
