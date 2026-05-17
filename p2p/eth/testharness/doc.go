// Package testharness provides Anvil bring-up + contract deploy helpers for
// the v1.0 Ethereum-foundation P2P stack. It exists so unit and integration
// tests across Parts A/B/C/D can spin up a deterministic local L2 chain,
// deploy the v1.0 Solidity contract suite on top, and hand callers a ready
// *eth.Client without each test re-implementing the bring-up dance.
//
// Skip-if-missing pattern. The harness shells out to Foundry's anvil and
// forge binaries. To keep CI green on hosts that have not installed Foundry
// (and on this worktree before Part A has even shipped its contracts), every
// entry point that needs an external tool or path performs an availability
// check and calls t.Skip with a clear message rather than t.Fatal:
//
//   - StartAnvil skips when anvil is not on PATH.
//   - Deploy / DeployWithConfig skips when forge is not on PATH OR when the
//     contracts directory does not exist on disk.
//   - BootstrapGenesis skips when cmd/p2p-bootstrap is not present in the
//     module (Part C has not landed yet).
//
// That means GOWORK=off go test ./p2p/eth/testharness/... passes cleanly on
// a vanilla developer box AND on a fully provisioned CI runner; the matrix
// of "what is installed" determines which tests actually exercise live
// subprocesses vs. skip with an informational message.
//
// No go-ethereum import. The harness uses only the standard library to
// probe Anvil readiness (a single eth_chainId JSON-RPC POST). Adding
// go-ethereum here would pull ~150 transitive deps into go.sum just for
// liveness probing — that is Part B's job. Accounts and addresses are
// surfaced as hex strings; Part B's adapter handles all crypto.
package testharness
