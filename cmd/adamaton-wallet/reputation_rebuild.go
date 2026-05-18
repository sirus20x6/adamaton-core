package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/sirus20x6/adamaton-core/p2p/reputation/zk"
)

// runReputationRebuild scans an audit-monitor's /outcomes feed,
// filters to outcomes naming the given worker (with non-empty
// leafHash), rebuilds the worker's Phase-8.3 Merkle tree, and prints
// the new root + included leaves.
//
// The output is the canonical input to `reputation publish-root`,
// which writes the root to Registry.setCommitmentRoot on-chain.
func runReputationRebuild(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("reputation rebuild", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		auditMonitorURL string
		workerHex       string
		timeoutSec      int
	)
	fs.StringVar(&auditMonitorURL, "audit-monitor", "", "audit-monitor base URL (e.g. https://adamaton.local/network-api/audit) — must serve /outcomes")
	fs.StringVar(&workerHex, "worker", "", "0x-prefixed worker address to filter outcomes by (required)")
	fs.IntVar(&timeoutSec, "timeout", 30, "HTTP timeout seconds for the audit-monitor scan")
	fs.Usage = func() {
		fmt.Fprint(stderr, reputationRebuildUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if auditMonitorURL == "" || workerHex == "" {
		fmt.Fprintln(stderr, "reputation rebuild: --audit-monitor and --worker are both required")
		return exitConfig
	}
	if !common.IsHexAddress(workerHex) {
		fmt.Fprintf(stderr, "reputation rebuild: --worker %q is not a valid 0x-address\n", workerHex)
		return exitConfig
	}
	worker := common.HexToAddress(workerHex)
	client := &http.Client{Timeout: time.Duration(timeoutSec) * time.Second}

	tree, leaves, err := zk.ScanFromAuditMonitor(auditMonitorURL, worker, client)
	if err != nil {
		fmt.Fprintf(stderr, "reputation rebuild: %v\n", err)
		return exitRuntime
	}

	root := tree.Root()
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{
		"worker":          strings.ToLower(worker.Hex()),
		"audit_monitor":   auditMonitorURL,
		"leaf_count":      tree.Size(),
		"tree_depth":      tree.Depth(),
		"capacity":        tree.Capacity(),
		"commitment_root": root.Hex(),
		"leaves":          zk.HashesToHex(leaves),
	}); err != nil {
		fmt.Fprintf(stderr, "reputation rebuild: encode: %v\n", err)
		return exitRuntime
	}
	fmt.Fprintf(stderr, "reputation rebuild: included %d leaves; root=%s\n", tree.Size(), root.Hex())
	return exitOK
}

const reputationRebuildUsage = `adamaton-wallet reputation rebuild — rebuild a worker's commitment tree

usage: adamaton-wallet reputation rebuild --audit-monitor <url> --worker <0x...> [--timeout <sec>]

flags:
`

// Hint to lint: unused-import safeguard for os; this file does
// NOT touch os directly, but the surrounding cmd/ package does.
var _ = os.Args
