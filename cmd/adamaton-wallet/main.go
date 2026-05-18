// Command adamaton-wallet is the worker-side tooling for Phase 8.2
// stealth-address payments. Subcommands:
//
//	stealth gen      generate a fresh (spending, viewing) keypair +
//	                 meta-address; write to a 600-perms keystore
//	                 directory.
//	stealth address  derive a one-time stealth address from a recipient
//	                 meta-address (publisher side; pure off-chain
//	                 math, no chain access).
//	stealth scan     scan a JSONL stream of Announce events against
//	                 a worker's (spending, viewing) keypair and emit
//	                 matches + recovered spending keys.
//
// Future subcommands (separate PRs as the announcer ships):
//
//	stealth publish  send Registry.setStealthMetaAddress(tokenId, meta).
//	stealth sweep    sign + broadcast an eth_sendTransaction from a
//	                 matched stealth address to a hot wallet.
//
// Output format: stderr for logs, stdout for machine-readable JSON
// (gen, address) or JSONL (scan). Exit codes: 0 ok, 1 usage, 2
// config, 3 runtime.
//
// See contracts/docs/ADR-002-stealth-addresses.md for the full
// architectural picture and the per-job recipe.
package main

import (
	"fmt"
	"io"
	"os"
)

const (
	exitOK      = 0
	exitUsage   = 1
	exitConfig  = 2
	exitRuntime = 3
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		fmt.Fprint(stderr, rootUsage)
		return exitUsage
	}
	switch args[0] {
	case "stealth":
		return runStealth(args[1:], stdout, stderr)
	case "reputation":
		return runReputation(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		fmt.Fprint(stdout, rootUsage)
		return exitOK
	default:
		fmt.Fprintf(stderr, "adamaton-wallet: unknown subcommand %q\n\n%s", args[0], rootUsage)
		return exitUsage
	}
}

func runStealth(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		fmt.Fprint(stderr, stealthUsage)
		return exitUsage
	}
	switch args[0] {
	case "gen":
		return runStealthGen(args[1:], stdout, stderr)
	case "address":
		return runStealthAddress(args[1:], stdout, stderr)
	case "scan":
		return runStealthScan(args[1:], stdout, stderr)
	case "publish":
		return runStealthPublish(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		fmt.Fprint(stdout, stealthUsage)
		return exitOK
	default:
		fmt.Fprintf(stderr, "adamaton-wallet stealth: unknown subcommand %q\n\n%s", args[0], stealthUsage)
		return exitUsage
	}
}

const rootUsage = `adamaton-wallet — worker-side Adamaton wallet tooling

usage: adamaton-wallet <command> [flags]

commands:
  stealth      stealth-address subcommands (ERC-5564, scheme 0x01)
  reputation   Phase 8.3 ZK-reputation subcommands (rebuild + publish-root)
  help         show this message

run 'adamaton-wallet <command> --help' for flag details.
`

const stealthUsage = `adamaton-wallet stealth — Phase 8.2 stealth-address tooling

usage: adamaton-wallet stealth <subcommand> [flags]

subcommands:
  gen       generate (spending, viewing) keypair + meta-address
  address   derive a one-time stealth address from a recipient meta-address
  scan      match Announce events against a worker keypair, recover spending keys
  publish   write a stealth meta-address to Registry.setStealthMetaAddress on-chain

flags vary by subcommand; pass --help to any subcommand for details.

See contracts/docs/ADR-002-stealth-addresses.md for the full design.
`
