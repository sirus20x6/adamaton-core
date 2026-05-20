package main

import (
	"fmt"
	"io"
)

// runReputation dispatches the `reputation` subcommands of
// adamaton-wallet. Phase 8.3 currently exposes rebuild +
// publish-root; the prove subcommand lands in PR 5 alongside the
// circom artifacts + snarkjs prover.
func runReputation(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		fmt.Fprint(stderr, reputationUsage)
		return exitUsage
	}
	switch args[0] {
	case "rebuild":
		return runReputationRebuild(args[1:], stdout, stderr)
	case "publish-root":
		return runReputationPublishRoot(args[1:], stdout, stderr)
	case "register-idcomm":
		return runReputationRegisterIdComm(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		fmt.Fprint(stdout, reputationUsage)
		return exitOK
	default:
		fmt.Fprintf(stderr, "adamaton-wallet reputation: unknown subcommand %q\n\n%s", args[0], reputationUsage)
		return exitUsage
	}
}

const reputationUsage = `adamaton-wallet reputation — Phase 8.3 ZK reputation tooling

usage: adamaton-wallet reputation <subcommand> [flags]

subcommands:
  rebuild        scan audit-monitor for a worker's outcomes; build
                 the commitment tree; print the new root
  publish-root   write a freshly-rebuilt root to Registry.
                 setCommitmentRoot on-chain
  register-idcomm  register your Semaphore identity commitment on
                 your Registry token (self-service; PR 7)

deferred to PR 5 (after the circom circuit lands):
  prove          generate a Groth16 proof of "I have >=N passing
                 leaves committed under root R with sum severity
                 <= S"

flags vary by subcommand; pass --help to any subcommand for details.

See contracts/docs/ADR-003-zk-reputation.md for the design.
`
