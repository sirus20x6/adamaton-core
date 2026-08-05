// Command finalize-bot is the operator-facing daemon for the v1.1
// permissionless finalize role. It subscribes to the on-chain Audit
// contract's OutcomePosted events (via p2p/eth/finalizer), waits for
// the dispute window to close, then submits finalize(jobID)
// transactions for any outcome past its window. Serves /health,
// /pending, and /metrics over HTTP.
//
// Usage:
//
//	finalize-bot --rpc <ws-url> --chain-id <int> --audit-address <0x...> \
//	             [--key-file <path> | --key-env <NAME>] \
//	             [--ledger-address <0x...>] [--federation-address <0x...>] \
//	             [--registry-address <0x...>] [--http-addr <host:port>] \
//	             [--tick-interval <duration>] [--from-block <uint>] \
//	             [--health-poll-interval <duration>]
//
// See README.md for the systemd unit pattern and the full flag table.
package main

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/eventindexer"
	"github.com/sirus20x6/adamaton-core/p2p/eth/finalizer"
)

const (
	exitOK      = 0
	exitUsage   = 1
	exitConfig  = 2
	exitRuntime = 3

	defaultHTTPAddr           = "127.0.0.1:9278"
	defaultTickInterval       = 60 * time.Second
	defaultHealthPollInterval = 30 * time.Second
	shutdownTimeout           = 5 * time.Second
)

// addressRegex matches a 0x-prefixed 40-hex Ethereum address.
var addressRegex = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

// resolvedConfig is the merged result of CLI flags after validation.
type resolvedConfig struct {
	rpc                string
	backfillRPC        string
	chainID            int64
	auditAddress       common.Address
	ledgerAddress      common.Address
	federationAddress  common.Address
	registryAddress    common.Address
	httpAddr           string
	tickInterval       time.Duration
	healthPollInterval time.Duration
	fromBlock          uint64
	checkpointFile     string
	maxBackfillBlocks  uint64
	signerKey          *ecdsa.PrivateKey
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("finalize-bot", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}

	var (
		rpc                string
		backfillRPC        string
		chainID            int64
		auditAddr          string
		ledgerAddr         string
		federationAddr     string
		registryAddr       string
		httpAddr           string
		tickInterval       time.Duration
		healthPollInterval time.Duration
		fromBlock          uint64
		checkpointFile     string
		maxBackfillBlocks  uint64
		keyFile            string
		keyEnv             string
	)
	fs.StringVar(&rpc, "rpc", "", "RPC URL (required; ws:// or wss:// for live subscription)")
	fs.StringVar(&backfillRPC, "backfill-rpc", "", "RPC URL used for --from-block FilterLogs replay; defaults to --rpc")
	fs.Int64Var(&chainID, "chain-id", 0, "expected chain ID (required)")
	fs.StringVar(&auditAddr, "audit-address", "", "0x-prefixed Audit contract address (required)")
	fs.StringVar(&ledgerAddr, "ledger-address", "", "0x-prefixed Ledger contract address (informational, logged at startup)")
	fs.StringVar(&federationAddr, "federation-address", "", "0x-prefixed Federation contract address (informational)")
	fs.StringVar(&registryAddr, "registry-address", "", "0x-prefixed Registry contract address (informational)")
	fs.StringVar(&httpAddr, "http-addr", defaultHTTPAddr, "HTTP listen address for /health, /pending, /metrics")
	fs.DurationVar(&tickInterval, "tick-interval", defaultTickInterval, "interval between pending-deadline scans")
	fs.DurationVar(&healthPollInterval, "health-poll-interval", defaultHealthPollInterval, "interval between HealthCheck calls")
	fs.Uint64Var(&fromBlock, "from-block", 0, "if >0, replay Audit events from this block via FilterLogs before subscribing (use after restart)")
	fs.StringVar(&checkpointFile, "checkpoint-file", "", "path to persist the next backfill block after successful chunks")
	fs.Uint64Var(&maxBackfillBlocks, "max-backfill-blocks", 0, "maximum blocks to backfill on startup; 0 means no cap")
	fs.StringVar(&keyFile, "key-file", "", "path to a file containing the 0x-prefixed private key for finalize() signing (exactly one of --key-file / --key-env required)")
	fs.StringVar(&keyEnv, "key-env", "", "env var name holding the 0x-prefixed private key (alternative to --key-file)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	cfg, err := resolveConfig(rpc, backfillRPC, chainID, auditAddr, ledgerAddr, federationAddr, registryAddr,
		httpAddr, tickInterval, healthPollInterval, fromBlock, checkpointFile, maxBackfillBlocks, keyFile, keyEnv)
	if err != nil {
		fmt.Fprintf(stderr, "config error: %v\n", err)
		return exitConfig
	}

	logger := log.New(stderr, "finalize-bot: ", log.LstdFlags|log.Lmsgprefix)
	logStartupConfig(logger, cfg)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	client, err := eth.NewClient(ctx, cfg.rpc, big.NewInt(cfg.chainID), eth.ContractAddresses{
		Registry:   cfg.registryAddress,
		Ledger:     cfg.ledgerAddress,
		Federation: cfg.federationAddress,
		Audit:      cfg.auditAddress,
	})
	if err != nil {
		logger.Printf("eth client: %v", err)
		return exitRuntime
	}
	defer client.Close()

	backfillClient := client
	startBlock := cfg.fromBlock
	if cfg.fromBlock > 0 || cfg.checkpointFile != "" {
		if cfg.backfillRPC != cfg.rpc {
			backfillClient, err = eth.NewClient(ctx, cfg.backfillRPC, big.NewInt(cfg.chainID), eth.ContractAddresses{
				Registry:   cfg.registryAddress,
				Ledger:     cfg.ledgerAddress,
				Federation: cfg.federationAddress,
				Audit:      cfg.auditAddress,
			})
			if err != nil {
				logger.Printf("backfill eth client: %v", err)
				return exitRuntime
			}
			defer backfillClient.Close()
		}
		startBlock, err = eventindexer.ResolveBackfillStart(ctx, backfillClient.RPC(), cfg.fromBlock, cfg.checkpointFile, cfg.maxBackfillBlocks)
		if err != nil {
			logger.Printf("resolve backfill start: %v", err)
			return exitRuntime
		}
	}

	finCfg := finalizer.DefaultConfig()
	finCfg.Client = client
	finCfg.BackfillClient = backfillClient
	finCfg.AuditAddress = cfg.auditAddress
	finCfg.SignerKey = cfg.signerKey
	finCfg.ChainID = big.NewInt(cfg.chainID)
	finCfg.TickInterval = cfg.tickInterval
	finCfg.BackfillFromBlock = startBlock

	fin, err := finalizer.New(finCfg)
	if err != nil {
		logger.Printf("finalizer new: %v", err)
		return exitRuntime
	}

	startCtx := eventindexer.WithBackfillCheckpoint(ctx, cfg.checkpointFile)
	if startBlock > 0 {
		logger.Printf("backfill: replaying Audit events from block %d", startBlock)
	}
	if err := fin.Start(startCtx); err != nil {
		logger.Printf("finalizer start: %v", err)
		return exitRuntime
	}
	defer fin.Stop()

	logger.Printf("dispute window resolved: %s", fin.DisputeWindow())

	doneErrors := make(chan struct{})
	go func() {
		defer close(doneErrors)
		for err := range fin.Errors() {
			logger.Printf("subscription error: %v", err)
		}
	}()

	// Run the Tick loop in the background.
	doneRun := make(chan struct{})
	go func() {
		defer close(doneRun)
		if err := fin.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			logger.Printf("run loop: %v", err)
		}
	}()

	// Periodic health-check ticker.
	doneHealth := make(chan struct{})
	go func() {
		defer close(doneHealth)
		lastOK := runHealthCheck(ctx, fin, logger, true)
		ticker := time.NewTicker(cfg.healthPollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				lastOK = runHealthCheck(ctx, fin, logger, lastOK)
			}
		}
	}()

	mux := http.NewServeMux()
	fin.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              cfg.httpAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	httpErr := make(chan error, 1)
	go func() {
		logger.Printf("HTTP server listening on %s (routes: /health /pending /metrics)", cfg.httpAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			httpErr <- err
			return
		}
		httpErr <- nil
	}()

	select {
	case <-ctx.Done():
		logger.Printf("signal received, shutting down")
	case err := <-httpErr:
		if err != nil {
			logger.Printf("http listener: %v", err)
			cancel()
			fin.Stop()
			<-doneErrors
			<-doneHealth
			<-doneRun
			return exitRuntime
		}
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Printf("http shutdown: %v", err)
	}
	fin.Stop()
	<-doneErrors
	<-doneHealth
	<-doneRun
	logger.Printf("shutdown complete")
	return exitOK
}

func runHealthCheck(ctx context.Context, f *finalizer.Finalizer, logger *log.Logger, previousOK bool) bool {
	err := f.HealthCheck(ctx)
	ok := err == nil
	if ok != previousOK {
		if ok {
			logger.Printf("health: ok (RPC reachable)")
		} else {
			logger.Printf("health: degraded (%v)", err)
		}
	}
	return ok
}

func logStartupConfig(logger *log.Logger, cfg *resolvedConfig) {
	signerAddr := crypto.PubkeyToAddress(cfg.signerKey.PublicKey)
	logger.Printf("starting; rpc=%s backfill_rpc=%s chain_id=%d signer=%s http_addr=%s tick=%s health_poll=%s checkpoint_file=%s max_backfill_blocks=%d",
		cfg.rpc, backfillRPCMode(cfg), cfg.chainID, signerAddr.Hex(), cfg.httpAddr, cfg.tickInterval, cfg.healthPollInterval, cfg.checkpointFile, cfg.maxBackfillBlocks)
	logger.Printf("contracts: audit=%s ledger=%s federation=%s registry=%s",
		cfg.auditAddress.Hex(),
		addrOrDash(cfg.ledgerAddress),
		addrOrDash(cfg.federationAddress),
		addrOrDash(cfg.registryAddress),
	)
}

func addrOrDash(a common.Address) string {
	if a == (common.Address{}) {
		return "-"
	}
	return a.Hex()
}

func backfillRPCMode(cfg *resolvedConfig) string {
	if cfg.backfillRPC == cfg.rpc {
		return "rpc"
	}
	return "separate"
}

// resolveConfig validates and assembles the final config. Returns
// errors with operator-friendly messages on missing/invalid input.
func resolveConfig(
	rpc string,
	backfillRPC string,
	chainID int64,
	auditAddr, ledgerAddr, federationAddr, registryAddr string,
	httpAddr string,
	tickInterval, healthPollInterval time.Duration,
	fromBlock uint64,
	checkpointFile string,
	maxBackfillBlocks uint64,
	keyFile, keyEnv string,
) (*resolvedConfig, error) {
	final := &resolvedConfig{
		rpc:                rpc,
		backfillRPC:        backfillRPC,
		chainID:            chainID,
		httpAddr:           httpAddr,
		tickInterval:       tickInterval,
		healthPollInterval: healthPollInterval,
		fromBlock:          fromBlock,
		checkpointFile:     checkpointFile,
		maxBackfillBlocks:  maxBackfillBlocks,
	}
	if final.rpc == "" {
		return nil, errors.New("--rpc is required")
	}
	if final.backfillRPC == "" {
		final.backfillRPC = final.rpc
	}
	if final.chainID == 0 {
		return nil, errors.New("--chain-id is required and must be non-zero")
	}
	if auditAddr == "" {
		return nil, errors.New("--audit-address is required")
	}
	if !addressRegex.MatchString(auditAddr) {
		return nil, fmt.Errorf("--audit-address %q must be a 0x-prefixed 40-hex address", auditAddr)
	}
	final.auditAddress = common.HexToAddress(auditAddr)

	for _, p := range []struct {
		name string
		src  string
		dst  *common.Address
	}{
		{"--ledger-address", ledgerAddr, &final.ledgerAddress},
		{"--federation-address", federationAddr, &final.federationAddress},
		{"--registry-address", registryAddr, &final.registryAddress},
	} {
		if p.src == "" {
			continue
		}
		if !addressRegex.MatchString(p.src) {
			return nil, fmt.Errorf("%s %q must be a 0x-prefixed 40-hex address", p.name, p.src)
		}
		*p.dst = common.HexToAddress(p.src)
	}

	if final.tickInterval <= 0 {
		return nil, fmt.Errorf("--tick-interval must be positive, got %s", final.tickInterval)
	}
	if final.healthPollInterval <= 0 {
		return nil, fmt.Errorf("--health-poll-interval must be positive, got %s", final.healthPollInterval)
	}

	switch {
	case keyFile != "" && keyEnv != "":
		return nil, errors.New("--key-file and --key-env are mutually exclusive")
	case keyFile == "" && keyEnv == "":
		return nil, errors.New("exactly one of --key-file or --key-env is required")
	}
	var rawKey string
	if keyFile != "" {
		raw, err := os.ReadFile(keyFile)
		if err != nil {
			return nil, fmt.Errorf("read --key-file %s: %w", keyFile, err)
		}
		rawKey = strings.TrimSpace(string(raw))
	} else {
		rawKey = strings.TrimSpace(os.Getenv(keyEnv))
		if rawKey == "" {
			return nil, fmt.Errorf("--key-env %q is empty or unset", keyEnv)
		}
	}
	key, err := crypto.HexToECDSA(strings.TrimPrefix(rawKey, "0x"))
	if err != nil {
		return nil, fmt.Errorf("parse signing key: %w", err)
	}
	final.signerKey = key
	return final, nil
}

const usage = `finalize-bot — daemon that calls Audit.finalize(jobID) after the dispute window closes

usage: finalize-bot [flags]

flags:
`
