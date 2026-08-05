// Command stealthmonitor is the operator-facing daemon for the
// Phase 8.2 stealth-address observability surface. It subscribes to
// a deployed StealthAnnouncer contract's Announce events and serves
// /health, /announcements, /metrics over HTTP.
//
// The /announcements JSON output matches the input shape consumed by
// cmd/adamaton-wallet stealth scan; a worker can pipe one into the
// other without translation.
//
// Usage:
//
//	stealthmonitor --rpc <url> --chain-id <int> \
//	               --announcer-address <0x...> \
//	               [--http-addr <host:port>] \
//	               [--from-block <uint>] \
//	               [--ring-capacity <int>] \
//	               [--health-poll-interval <duration>]
//
// Like the audit / federation / ledger monitors this is read-only —
// no signing key, no on-chain writes.
package main

import (
	"context"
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
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/eventindexer"
	"github.com/sirus20x6/adamaton-core/p2p/eth/stealthmonitor"
)

const (
	exitOK      = 0
	exitUsage   = 1
	exitConfig  = 2
	exitRuntime = 3

	defaultHTTPAddr           = "127.0.0.1:9279"
	defaultHealthPollInterval = 30 * time.Second
	shutdownTimeout           = 5 * time.Second
)

var addressRegex = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

type resolvedConfig struct {
	rpc                string
	backfillRPC        string
	chainID            int64
	announcerAddress   common.Address
	httpAddr           string
	healthPollInterval time.Duration
	fromBlock          uint64
	checkpointFile     string
	maxBackfillBlocks  uint64
	ringCapacity       int
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("stealthmonitor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}

	var (
		rpc                string
		backfillRPC        string
		chainID            int64
		announcerAddr      string
		httpAddr           string
		healthPollInterval time.Duration
		fromBlock          uint64
		checkpointFile     string
		maxBackfillBlocks  uint64
		ringCapacity       int
	)
	fs.StringVar(&rpc, "rpc", "", "RPC URL (required; ws:// or wss:// preferred for live subscription)")
	fs.StringVar(&backfillRPC, "backfill-rpc", "", "RPC URL used for --from-block FilterLogs replay; defaults to --rpc")
	fs.Int64Var(&chainID, "chain-id", 0, "expected chain ID (required)")
	fs.StringVar(&announcerAddr, "announcer-address", "", "0x-prefixed StealthAnnouncer contract address (required)")
	fs.StringVar(&httpAddr, "http-addr", defaultHTTPAddr, "HTTP listen address for /health, /announcements, /metrics")
	fs.DurationVar(&healthPollInterval, "health-poll-interval", defaultHealthPollInterval, "interval between Monitor.HealthCheck calls")
	fs.Uint64Var(&fromBlock, "from-block", 0, "if >0, replay Announce events from this block via FilterLogs before subscribing")
	fs.StringVar(&checkpointFile, "checkpoint-file", "", "path to persist the next backfill block after successful chunks")
	fs.Uint64Var(&maxBackfillBlocks, "max-backfill-blocks", 0, "maximum blocks to backfill on startup; 0 means no cap")
	fs.IntVar(&ringCapacity, "ring-capacity", stealthmonitor.DefaultRingCapacity, "maximum number of announcements retained in memory (oldest evicted)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	cfg, err := resolveConfig(rpc, backfillRPC, chainID, announcerAddr, httpAddr, healthPollInterval, fromBlock, checkpointFile, maxBackfillBlocks, ringCapacity)
	if err != nil {
		fmt.Fprintf(stderr, "config error: %v\n", err)
		return exitConfig
	}

	logger := log.New(stderr, "stealthmonitor: ", log.LstdFlags|log.Lmsgprefix)
	logger.Printf("starting; rpc=%s backfill_rpc=%s chain_id=%d http_addr=%s health_poll=%s checkpoint_file=%s max_backfill_blocks=%d ring_capacity=%d",
		cfg.rpc, backfillRPCMode(cfg), cfg.chainID, cfg.httpAddr, cfg.healthPollInterval, cfg.checkpointFile, cfg.maxBackfillBlocks, cfg.ringCapacity)
	logger.Printf("announcer: %s", cfg.announcerAddress.Hex())

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// We bind a Client even though the StealthAnnouncer isn't in
	// ContractAddresses — eventindexer.Base needs a Client for the
	// chain-id check + RPC handle. Pass empty addresses for the four
	// v1.0 contracts; the monitor doesn't touch them.
	client, err := eth.NewClient(ctx, cfg.rpc, big.NewInt(cfg.chainID), eth.ContractAddresses{})
	if err != nil {
		logger.Printf("eth client: %v", err)
		return exitRuntime
	}
	defer client.Close()

	monitor, err := stealthmonitor.New(stealthmonitor.Config{
		Client:        client,
		AnnouncerAddr: cfg.announcerAddress,
		RingCapacity:  cfg.ringCapacity,
	})
	if err != nil {
		logger.Printf("monitor new: %v", err)
		return exitRuntime
	}

	if cfg.fromBlock > 0 || cfg.checkpointFile != "" {
		backfillClient := client
		if cfg.backfillRPC != cfg.rpc {
			backfillClient, err = eth.NewClient(ctx, cfg.backfillRPC, big.NewInt(cfg.chainID), eth.ContractAddresses{})
			if err != nil {
				logger.Printf("backfill eth client: %v", err)
				return exitRuntime
			}
			defer backfillClient.Close()
		}
		startBlock, err := eventindexer.ResolveBackfillStart(ctx, backfillClient.RPC(), cfg.fromBlock, cfg.checkpointFile, cfg.maxBackfillBlocks)
		if err != nil {
			logger.Printf("resolve backfill start: %v", err)
			return exitRuntime
		}
		if startBlock > 0 {
			backfillCtx := eventindexer.WithBackfillCheckpoint(ctx, cfg.checkpointFile)
			logger.Printf("backfill: replaying Announce events from block %d", startBlock)
			if err := monitor.BackfillFromClient(backfillCtx, backfillClient, startBlock); err != nil {
				logger.Printf("monitor backfill: %v", err)
				return exitRuntime
			}
		}
	}
	if err := monitor.Start(ctx); err != nil {
		logger.Printf("monitor start: %v", err)
		return exitRuntime
	}
	defer monitor.Stop()

	doneErrors := make(chan struct{})
	go func() {
		defer close(doneErrors)
		for err := range monitor.Errors() {
			logger.Printf("subscription error: %v", err)
		}
	}()

	doneHealth := make(chan struct{})
	go func() {
		defer close(doneHealth)
		lastOK := runHealthCheck(ctx, monitor, logger, true)
		ticker := time.NewTicker(cfg.healthPollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				lastOK = runHealthCheck(ctx, monitor, logger, lastOK)
			}
		}
	}()

	mux := http.NewServeMux()
	monitor.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              cfg.httpAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	httpErr := make(chan error, 1)
	go func() {
		logger.Printf("HTTP server listening on %s (routes: /health /announcements /metrics)", cfg.httpAddr)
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
			monitor.Stop()
			<-doneErrors
			<-doneHealth
			return exitRuntime
		}
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Printf("http shutdown: %v", err)
	}
	monitor.Stop()
	<-doneErrors
	<-doneHealth
	logger.Printf("shutdown complete")
	return exitOK
}

func runHealthCheck(ctx context.Context, m *stealthmonitor.Monitor, logger *log.Logger, previousOK bool) bool {
	err := m.HealthCheck(ctx)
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

func backfillRPCMode(cfg *resolvedConfig) string {
	if cfg.backfillRPC == cfg.rpc {
		return "rpc"
	}
	return "separate"
}

func resolveConfig(rpc string, backfillRPC string, chainID int64, announcerAddr, httpAddr string, healthPollInterval time.Duration, fromBlock uint64, checkpointFile string, maxBackfillBlocks uint64, ringCapacity int) (*resolvedConfig, error) {
	if rpc == "" {
		return nil, errors.New("--rpc is required")
	}
	if backfillRPC == "" {
		backfillRPC = rpc
	}
	if chainID == 0 {
		return nil, errors.New("--chain-id is required and must be non-zero")
	}
	if announcerAddr == "" {
		return nil, errors.New("--announcer-address is required")
	}
	if !addressRegex.MatchString(announcerAddr) {
		return nil, fmt.Errorf("--announcer-address %q must be 0x-prefixed 40-hex", announcerAddr)
	}
	if healthPollInterval <= 0 {
		return nil, fmt.Errorf("--health-poll-interval must be positive, got %s", healthPollInterval)
	}
	if ringCapacity <= 0 {
		return nil, fmt.Errorf("--ring-capacity must be positive, got %d", ringCapacity)
	}
	return &resolvedConfig{
		rpc:                rpc,
		backfillRPC:        backfillRPC,
		chainID:            chainID,
		announcerAddress:   common.HexToAddress(announcerAddr),
		httpAddr:           httpAddr,
		healthPollInterval: healthPollInterval,
		fromBlock:          fromBlock,
		checkpointFile:     checkpointFile,
		maxBackfillBlocks:  maxBackfillBlocks,
		ringCapacity:       ringCapacity,
	}, nil
}

const usage = `stealthmonitor — daemon for the Phase 8.2 StealthAnnouncer event log

usage: stealthmonitor [flags]

flags:
`
