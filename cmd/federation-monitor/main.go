// Command federation-monitor is the operator-facing daemon for the v1.0
// Federation observability surface. It subscribes to the on-chain Federation
// contract's CreditExtended / CreditRepaid / DonationCredited / RepUpdated /
// IdentityBurned / PoolRegistered / PoolJoined / PoolLeft events
// (via p2p/eth/federationmonitor) and serves /health, /credit_lines,
// /credit_policies, /reputations, /pools, and /metrics over HTTP.
//
// Usage:
//
//	federation-monitor --rpc <url> --chain-id <int> --federation-address <0x...> \
//	                   [--audit-address <0x...>] [--ledger-address <0x...>] \
//	                   [--registry-address <0x...>] [--http-addr <host:port>] \
//	                   [--health-poll-interval <duration>] [--config <path>]
//
// See README.md for the systemd unit pattern and flag table.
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
	"strings"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"gopkg.in/yaml.v3"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/eventindexer"
	"github.com/sirus20x6/adamaton-core/p2p/eth/federationmonitor"
)

const (
	exitOK      = 0
	exitUsage   = 1
	exitConfig  = 2
	exitRuntime = 3

	defaultHTTPAddr           = "127.0.0.1:9276"
	defaultHealthPollInterval = 30 * time.Second
	shutdownTimeout           = 5 * time.Second
)

// addressRegex matches a 0x-prefixed 40-hex Ethereum address.
var addressRegex = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

// fileConfig is the optional YAML schema. All fields are optional; CLI flags
// override file values when both are present.
type fileConfig struct {
	RPC                string `yaml:"rpc"`
	BackfillRPC        string `yaml:"backfill_rpc,omitempty"`
	ChainID            int64  `yaml:"chain_id"`
	FederationAddress  string `yaml:"federation_address"`
	AuditAddress       string `yaml:"audit_address,omitempty"`
	LedgerAddress      string `yaml:"ledger_address,omitempty"`
	RegistryAddress    string `yaml:"registry_address,omitempty"`
	HTTPAddr           string `yaml:"http_addr,omitempty"`
	HealthPollInterval string `yaml:"health_poll_interval,omitempty"`
	CheckpointFile     string `yaml:"checkpoint_file,omitempty"`
	MaxBackfillBlocks  uint64 `yaml:"max_backfill_blocks,omitempty"`
}

// resolvedConfig is the merged result of file + flags after validation.
type resolvedConfig struct {
	rpc                string
	backfillRPC        string
	chainID            int64
	federationAddress  common.Address
	auditAddress       common.Address
	ledgerAddress      common.Address
	registryAddress    common.Address
	httpAddr           string
	healthPollInterval time.Duration
	checkpointFile     string
	maxBackfillBlocks  uint64
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("federation-monitor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}

	var (
		configPath         string
		rpc                string
		backfillRPC        string
		chainID            int64
		federationAddr     string
		auditAddr          string
		ledgerAddr         string
		registryAddr       string
		httpAddr           string
		healthPollInterval time.Duration
		fromBlock          uint64
		checkpointFile     string
		maxBackfillBlocks  uint64
	)
	fs.StringVar(&configPath, "config", "", "path to YAML config file (optional; flags override file values)")
	fs.StringVar(&rpc, "rpc", "", "RPC URL (required unless set in --config)")
	fs.StringVar(&backfillRPC, "backfill-rpc", "", "RPC URL used for --from-block FilterLogs replay; defaults to --rpc")
	fs.Int64Var(&chainID, "chain-id", 0, "expected chain ID (required unless set in --config)")
	fs.StringVar(&federationAddr, "federation-address", "", "0x-prefixed Federation contract address (required unless set in --config)")
	fs.StringVar(&auditAddr, "audit-address", "", "0x-prefixed Audit contract address (informational)")
	fs.StringVar(&ledgerAddr, "ledger-address", "", "0x-prefixed Ledger contract address (informational)")
	fs.StringVar(&registryAddr, "registry-address", "", "0x-prefixed Registry contract address (informational)")
	fs.StringVar(&httpAddr, "http-addr", defaultHTTPAddr, "HTTP listen address for /health, /credit_lines, /credit_policies, /reputations, /pools, /metrics")
	fs.DurationVar(&healthPollInterval, "health-poll-interval", defaultHealthPollInterval, "interval between Monitor.HealthCheck calls")
	fs.Uint64Var(&fromBlock, "from-block", 0, "if >0, replay Federation events from this block via FilterLogs before subscribing (use after daemon restart to bootstrap recent state)")
	fs.StringVar(&checkpointFile, "checkpoint-file", "", "path to persist the next backfill block after successful chunks")
	fs.Uint64Var(&maxBackfillBlocks, "max-backfill-blocks", 0, "maximum blocks to backfill on startup; 0 means no cap")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	cfg, err := resolveConfig(configPath, fs, rpc, backfillRPC, chainID, federationAddr, auditAddr, ledgerAddr, registryAddr, httpAddr, healthPollInterval, checkpointFile, maxBackfillBlocks)
	if err != nil {
		fmt.Fprintf(stderr, "config error: %v\n", err)
		return exitConfig
	}

	logger := log.New(stderr, "federation-monitor: ", log.LstdFlags|log.Lmsgprefix)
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

	monitor := federationmonitor.New(client)
	if fromBlock > 0 || cfg.checkpointFile != "" {
		backfillClient := client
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
		startBlock, err := eventindexer.ResolveBackfillStart(ctx, backfillClient.RPC(), fromBlock, cfg.checkpointFile, cfg.maxBackfillBlocks)
		if err != nil {
			logger.Printf("resolve backfill start: %v", err)
			return exitRuntime
		}
		if startBlock > 0 {
			backfillCtx := eventindexer.WithBackfillCheckpoint(ctx, cfg.checkpointFile)
			logger.Printf("backfill: replaying Federation events from block %d", startBlock)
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

	// Drain the async error channel.
	doneErrors := make(chan struct{})
	go func() {
		defer close(doneErrors)
		for err := range monitor.Errors() {
			logger.Printf("subscription error: %v", err)
		}
	}()

	// Periodic health-check ticker. We log only on state transitions to
	// avoid spamming the journal — operators can poll /health for the
	// current value.
	doneHealth := make(chan struct{})
	go func() {
		defer close(doneHealth)
		// Do an immediate check so /health is meaningful from t=0.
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
		logger.Printf("HTTP server listening on %s (routes: /health /credit_lines /credit_policies /reputations /pools /metrics)", cfg.httpAddr)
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
			// Stop the monitor explicitly; defer will also run but we want
			// the goroutines to wind down before we return so logs are
			// flushed.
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

// runHealthCheck calls Monitor.HealthCheck and emits a log line only when
// the result transitions from previous state. previousOK is the previously
// observed health state; the new state is returned.
func runHealthCheck(ctx context.Context, m *federationmonitor.Monitor, logger *log.Logger, previousOK bool) bool {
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

// logStartupConfig prints the resolved config — RPC URL, chain id,
// addresses, listen addr, poll interval — minus any secrets (there are
// none in this binary, but the key omission pattern is preserved for
// future flags).
func logStartupConfig(logger *log.Logger, cfg *resolvedConfig) {
	logger.Printf("starting; rpc=%s backfill_rpc=%s chain_id=%d http_addr=%s health_poll=%s checkpoint_file=%s max_backfill_blocks=%d",
		cfg.rpc, backfillRPCMode(cfg), cfg.chainID, cfg.httpAddr, cfg.healthPollInterval, cfg.checkpointFile, cfg.maxBackfillBlocks)
	logger.Printf("contracts: federation=%s audit=%s ledger=%s registry=%s",
		cfg.federationAddress.Hex(),
		addrOrDash(cfg.auditAddress),
		addrOrDash(cfg.ledgerAddress),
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

// resolveConfig merges YAML file + CLI flags into a validated resolvedConfig.
// The convention matches p2p-bootstrap: flags win over file when both are set.
func resolveConfig(
	configPath string,
	fs *flag.FlagSet,
	rpc string,
	backfillRPC string,
	chainID int64,
	federationAddr, auditAddr, ledgerAddr, registryAddr string,
	httpAddr string,
	healthPollInterval time.Duration,
	checkpointFile string,
	maxBackfillBlocks uint64,
) (*resolvedConfig, error) {
	var fc fileConfig
	if configPath != "" {
		raw, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("read config %s: %w", configPath, err)
		}
		dec := yaml.NewDecoder(strings.NewReader(string(raw)))
		dec.KnownFields(true)
		if err := dec.Decode(&fc); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", configPath, err)
		}
	}

	// Determine which flags were set so we know whether to use file or CLI.
	setFlags := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { setFlags[f.Name] = true })

	final := &resolvedConfig{
		rpc:                fc.RPC,
		backfillRPC:        fc.BackfillRPC,
		chainID:            fc.ChainID,
		httpAddr:           fc.HTTPAddr,
		healthPollInterval: defaultHealthPollInterval,
		checkpointFile:     fc.CheckpointFile,
		maxBackfillBlocks:  fc.MaxBackfillBlocks,
	}
	if setFlags["rpc"] || final.rpc == "" {
		final.rpc = rpc
	}
	if setFlags["backfill-rpc"] || final.backfillRPC == "" {
		final.backfillRPC = backfillRPC
	}
	if setFlags["chain-id"] || final.chainID == 0 {
		final.chainID = chainID
	}
	if setFlags["http-addr"] || final.httpAddr == "" {
		final.httpAddr = httpAddr
	}
	if fc.HealthPollInterval != "" {
		d, err := time.ParseDuration(fc.HealthPollInterval)
		if err != nil {
			return nil, fmt.Errorf("health_poll_interval %q: %w", fc.HealthPollInterval, err)
		}
		final.healthPollInterval = d
	}
	if setFlags["health-poll-interval"] {
		final.healthPollInterval = healthPollInterval
	}
	if setFlags["checkpoint-file"] || final.checkpointFile == "" {
		final.checkpointFile = checkpointFile
	}
	if setFlags["max-backfill-blocks"] {
		final.maxBackfillBlocks = maxBackfillBlocks
	}

	// Addresses: pick from flag if set, else file.
	fedSrc := federationAddr
	if !setFlags["federation-address"] && fc.FederationAddress != "" {
		fedSrc = fc.FederationAddress
	}
	auditSrc := auditAddr
	if !setFlags["audit-address"] && fc.AuditAddress != "" {
		auditSrc = fc.AuditAddress
	}
	ledgerSrc := ledgerAddr
	if !setFlags["ledger-address"] && fc.LedgerAddress != "" {
		ledgerSrc = fc.LedgerAddress
	}
	regSrc := registryAddr
	if !setFlags["registry-address"] && fc.RegistryAddress != "" {
		regSrc = fc.RegistryAddress
	}

	// Required-field validation.
	if final.rpc == "" {
		return nil, errors.New("--rpc is required (or set rpc: in --config)")
	}
	if final.backfillRPC == "" {
		final.backfillRPC = final.rpc
	}
	if final.chainID == 0 {
		return nil, errors.New("--chain-id is required and must be non-zero")
	}
	if fedSrc == "" {
		return nil, errors.New("--federation-address is required (or set federation_address: in --config)")
	}
	if !addressRegex.MatchString(fedSrc) {
		return nil, fmt.Errorf("--federation-address %q must be a 0x-prefixed 40-hex address", fedSrc)
	}
	final.federationAddress = common.HexToAddress(fedSrc)

	if auditSrc != "" {
		if !addressRegex.MatchString(auditSrc) {
			return nil, fmt.Errorf("--audit-address %q must be a 0x-prefixed 40-hex address", auditSrc)
		}
		final.auditAddress = common.HexToAddress(auditSrc)
	}
	if ledgerSrc != "" {
		if !addressRegex.MatchString(ledgerSrc) {
			return nil, fmt.Errorf("--ledger-address %q must be a 0x-prefixed 40-hex address", ledgerSrc)
		}
		final.ledgerAddress = common.HexToAddress(ledgerSrc)
	}
	if regSrc != "" {
		if !addressRegex.MatchString(regSrc) {
			return nil, fmt.Errorf("--registry-address %q must be a 0x-prefixed 40-hex address", regSrc)
		}
		final.registryAddress = common.HexToAddress(regSrc)
	}

	if final.healthPollInterval <= 0 {
		return nil, fmt.Errorf("--health-poll-interval must be positive, got %s", final.healthPollInterval)
	}

	return final, nil
}

const usage = `federation-monitor — daemon for the on-chain Federation observability surface

usage: federation-monitor [flags]

flags:
`
