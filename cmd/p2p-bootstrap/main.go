// Command p2p-bootstrap is the founder-genesis CLI for the v1.0 ETH
// foundation. It wraps Foundry's forge scripts (deploy + bootstrap genesis)
// and provides a status read that goes straight at the RPC.
//
// Subcommands:
//
//	deploy   shells out to forge for script/Deploy.s.sol
//	genesis  shells out to forge for script/BootstrapGenesis.s.sol
//	status   reads chain id from the RPC and prints config summary
//
// See README.md and docs/p2p-plan/v1.0-part-C-bootstrap.md § 4.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Exit codes per spec.
const (
	exitOK            = 0
	exitUsage         = 1
	exitConfig        = 2
	exitForge         = 3
	forgeTimeout      = 5 * time.Minute
	jsonRPCTimeout    = 15 * time.Second
	foundryInstallURL = "https://book.getfoundry.sh/getting-started/installation"
)

// commonFlags is the shared flag set across subcommands. We parse it once
// per invocation so each subcommand owns its own defaults.
type commonFlags struct {
	config  string
	rpc     string
	keyFile string
	dryRun  bool
}

func registerCommonFlags(fs *flag.FlagSet, cf *commonFlags) {
	fs.StringVar(&cf.config, "config", "bootstrap.yaml", "path to bootstrap config YAML")
	fs.StringVar(&cf.rpc, "rpc", "", "RPC URL (overrides config chain.rpc)")
	fs.StringVar(&cf.keyFile, "key-file", "", "path to a Foundry keystore JSON or raw hex key file (overrides config founder.key_file)")
	fs.BoolVar(&cf.dryRun, "dry-run", false, "print the planned command + env without executing")
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return exitUsage
	}
	switch args[0] {
	case "deploy":
		return runDeploy(args[1:], stdout, stderr)
	case "genesis":
		return runGenesis(args[1:], stdout, stderr)
	case "status":
		return runStatus(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		printUsage(stdout)
		return exitOK
	default:
		fmt.Fprintf(stderr, "unknown subcommand %q\n", args[0])
		printUsage(stderr)
		return exitUsage
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `p2p-bootstrap <subcommand> [flags]

subcommands:
  deploy    deploy Part A contracts via forge script
  genesis   bootstrap founder genesis via forge script
  status    read chain id + print resolved config summary

common flags:
  --config <path>   bootstrap config YAML (default: bootstrap.yaml)
  --rpc <url>       RPC URL override
  --key-file <path> private-key file override
  --dry-run         print command + env, don't invoke forge
`)
}

// loadConfigForCmd loads + applies CLI overrides. Returns nil, exitConfig
// (with the message already on stderr) on failure.
func loadConfigForCmd(cf *commonFlags, stderr io.Writer) (*Config, int) {
	cfg, err := LoadConfig(cf.config)
	if err != nil {
		fmt.Fprintf(stderr, "config error: %v\n", err)
		return nil, exitConfig
	}
	if cf.rpc != "" {
		cfg.Chain.RPC = cf.rpc
	}
	if cf.keyFile != "" {
		cfg.Founder.KeyFile = cf.keyFile
	}
	return cfg, exitOK
}

// resolvePrivateKey returns the founder private key from either an env
// var (founder.key_env) or a file (founder.key_file). The file form
// expects a single line of hex (with or without 0x prefix). For deploy /
// genesis we need this; status doesn't.
func resolvePrivateKey(cfg *Config) (string, error) {
	switch {
	case cfg.Founder.KeyEnv != "":
		v := os.Getenv(cfg.Founder.KeyEnv)
		if v == "" {
			return "", fmt.Errorf("env var %s (founder.key_env) is empty", cfg.Founder.KeyEnv)
		}
		return v, nil
	case cfg.Founder.KeyFile != "":
		raw, err := os.ReadFile(cfg.Founder.KeyFile)
		if err != nil {
			return "", fmt.Errorf("read founder.key_file %s: %w", cfg.Founder.KeyFile, err)
		}
		return strings.TrimSpace(string(raw)), nil
	default:
		return "", errors.New("no private key source: set founder.key_env or founder.key_file (or pass --key-file)")
	}
}

// genesisEnv returns the env-var pairs the Solidity script reads via
// vm.envUint. Values are passed as decimal wei / decimal gwei (whatever
// the script expects). We use wei for ETH amounts so the script doesn't
// have to track scaling; vm.envUint accepts arbitrary decimal.
func genesisEnv(cfg *Config) ([]string, error) {
	premineDonatedWei, err := EthToWei(cfg.Genesis.PremineDonatedETH)
	if err != nil {
		return nil, err
	}
	workingStakeWei, err := EthToWei(cfg.Genesis.WorkingStakeETH)
	if err != nil {
		return nil, err
	}
	perNodeMaxWei, err := EthToWei(cfg.CreditPolicy.PerNodeMaxETH)
	if err != nil {
		return nil, err
	}
	totalExposureWei, err := EthToWei(cfg.CreditPolicy.TotalExposureETH)
	if err != nil {
		return nil, err
	}
	minDonationWei, err := EthToWei(cfg.NetworkParams.MinIdentityCreationDonationETH)
	if err != nil {
		return nil, err
	}
	return []string{
		fmt.Sprintf("PREMINE_EARNED_SCORE=%d", cfg.Genesis.PremineEarnedScore),
		fmt.Sprintf("PREMINE_DONATED_WEI=%s", premineDonatedWei.String()),
		fmt.Sprintf("WORKING_STAKE_WEI=%s", workingStakeWei.String()),
		fmt.Sprintf("PER_NODE_MAX_WEI=%s", perNodeMaxWei.String()),
		fmt.Sprintf("TOTAL_EXPOSURE_WEI=%s", totalExposureWei.String()),
		fmt.Sprintf("MIN_DONATION_WEI=%s", minDonationWei.String()),
		fmt.Sprintf("NETWORK_TAX_BPS=%d", cfg.NetworkParams.NetworkTaxBps),
		fmt.Sprintf("VERIFIER_QUORUM=%d", cfg.NetworkParams.VerifierQuorum),
	}, nil
}

// runForge invokes `forge script <scriptPath>` with the standard flags from
// the contracts/ directory. It captures + streams stdout/stderr. extraEnv is
// appended to os.Environ().
//
// scriptPath is interpreted relative to <core-root>/contracts (e.g.
// "script/Deploy.s.sol"). The wrapper resolves the contracts directory by
// looking for foundry.toml: first in the caller's cwd, then under cwd/contracts.
// Without that step forge tries to interpret "script/..." as a contract name
// and reports "contract source info format must be `<path>:<contractname>`".
func runForge(ctx context.Context, scriptPath, rpc, privateKey string, extraEnv []string, stdout, stderr io.Writer, dryRun bool) int {
	if _, err := exec.LookPath("forge"); err != nil {
		if errors.Is(err, exec.ErrNotFound) || strings.Contains(err.Error(), "not found") {
			fmt.Fprintf(stderr, "forge not found on PATH; install Foundry: %s\n", foundryInstallURL)
			return exitForge
		}
		fmt.Fprintf(stderr, "forge lookup failed: %v\n", err)
		return exitForge
	}

	contractsDir, err := resolveContractsDir()
	if err != nil {
		fmt.Fprintf(stderr, "could not locate contracts directory (foundry.toml): %v\n", err)
		return exitForge
	}

	args := []string{
		"script", scriptPath,
		"--rpc-url", rpc,
		"--broadcast",
		"--private-key", privateKey,
	}

	if dryRun {
		// Redact the private key so the printout is safe to share / log.
		redacted := append([]string(nil), args...)
		for i, a := range redacted {
			if a == "--private-key" && i+1 < len(redacted) {
				redacted[i+1] = "<redacted>"
			}
		}
		fmt.Fprintf(stdout, "dry-run: forge %s\n", strings.Join(redacted, " "))
		fmt.Fprintf(stdout, "cwd:     %s\n", contractsDir)
		if len(extraEnv) > 0 {
			fmt.Fprintln(stdout, "env:")
			for _, e := range extraEnv {
				fmt.Fprintf(stdout, "  %s\n", e)
			}
		}
		return exitOK
	}

	cmd := exec.CommandContext(ctx, "forge", args...)
	cmd.Dir = contractsDir
	cmd.Env = append(os.Environ(), extraEnv...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			fmt.Fprintf(stderr, "forge timed out after %s\n", forgeTimeout)
			return exitForge
		}
		fmt.Fprintf(stderr, "forge failed: %v\n", err)
		return exitForge
	}
	return exitOK
}

// resolveContractsDir locates a Foundry project root by checking for
// foundry.toml. Two patterns are supported:
//
//  1. Caller is already inside contracts/ (cwd contains foundry.toml).
//  2. Caller is at the module root and contracts/foundry.toml exists below.
//
// This matches the way deploy/v1/sepolia/bootstrap.sh (cd CORE_DIR; go run)
// and the p2p/eth/testharness fixtures both invoke the CLI.
func resolveContractsDir() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(cwd, "foundry.toml")); err == nil {
		return cwd, nil
	}
	candidate := filepath.Join(cwd, "contracts")
	if _, err := os.Stat(filepath.Join(candidate, "foundry.toml")); err == nil {
		return candidate, nil
	}
	return "", fmt.Errorf("no foundry.toml in %s or %s/contracts", cwd, cwd)
}

func runDeploy(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("deploy", flag.ContinueOnError)
	fs.SetOutput(stderr)
	cf := &commonFlags{}
	registerCommonFlags(fs, cf)
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}

	cfg, code := loadConfigForCmd(cf, stderr)
	if code != exitOK {
		return code
	}

	pk, err := resolvePrivateKey(cfg)
	if err != nil {
		fmt.Fprintf(stderr, "key error: %v\n", err)
		return exitConfig
	}

	ctx, cancel := context.WithTimeout(context.Background(), forgeTimeout)
	defer cancel()

	code = runForge(ctx, "script/Deploy.s.sol", cfg.Chain.RPC, pk, nil, stdout, stderr, cf.dryRun)
	if code == exitOK && !cf.dryRun {
		fmt.Fprintln(stdout, "deploy complete; contract addresses are in Foundry's broadcast/ directory")
	}
	return code
}

func runGenesis(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("genesis", flag.ContinueOnError)
	fs.SetOutput(stderr)
	cf := &commonFlags{}
	registerCommonFlags(fs, cf)
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}

	cfg, code := loadConfigForCmd(cf, stderr)
	if code != exitOK {
		return code
	}

	pk, err := resolvePrivateKey(cfg)
	if err != nil {
		fmt.Fprintf(stderr, "key error: %v\n", err)
		return exitConfig
	}

	env, err := genesisEnv(cfg)
	if err != nil {
		fmt.Fprintf(stderr, "genesis env error: %v\n", err)
		return exitConfig
	}

	ctx, cancel := context.WithTimeout(context.Background(), forgeTimeout)
	defer cancel()

	code = runForge(ctx, "script/BootstrapGenesis.s.sol", cfg.Chain.RPC, pk, env, stdout, stderr, cf.dryRun)
	if code == exitOK && !cf.dryRun {
		fmt.Fprintln(stdout, "genesis complete; founder premine + credit policy + network params are on-chain")
	}
	return code
}

// jsonRPCRequest is a minimal JSON-RPC 2.0 request envelope.
type jsonRPCRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      int           `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// fetchChainID calls eth_chainId via raw JSON-RPC. We deliberately avoid
// pulling in go-ethereum just for this.
func fetchChainID(ctx context.Context, rpc string) (*big.Int, error) {
	reqBody, err := json.Marshal(jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "eth_chainId",
		Params:  []interface{}{},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, rpc, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: jsonRPCTimeout}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("post: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http %d: %s", resp.StatusCode, string(body))
	}
	var out jsonRPCResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	if out.Error != nil {
		return nil, fmt.Errorf("rpc error %d: %s", out.Error.Code, out.Error.Message)
	}
	var hex string
	if err := json.Unmarshal(out.Result, &hex); err != nil {
		return nil, fmt.Errorf("decode result: %w", err)
	}
	hex = strings.TrimPrefix(hex, "0x")
	id, ok := new(big.Int).SetString(hex, 16)
	if !ok {
		return nil, fmt.Errorf("invalid hex chain id %q", hex)
	}
	return id, nil
}

func runStatus(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(stderr)
	cf := &commonFlags{}
	registerCommonFlags(fs, cf)
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}

	cfg, code := loadConfigForCmd(cf, stderr)
	if code != exitOK {
		return code
	}

	fmt.Fprintln(stdout, "p2p-bootstrap status")
	fmt.Fprintf(stdout, "  founder address: %s\n", cfg.Founder.Address)
	fmt.Fprintf(stdout, "  rpc URL:         %s\n", cfg.Chain.RPC)
	fmt.Fprintf(stdout, "  configured chain id: %d\n", cfg.Chain.ChainID)

	if cf.dryRun {
		fmt.Fprintln(stdout, "  (dry-run: skipping eth_chainId probe)")
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), jsonRPCTimeout)
		defer cancel()
		id, err := fetchChainID(ctx, cfg.Chain.RPC)
		if err != nil {
			fmt.Fprintf(stdout, "  on-chain chain id:   unavailable (%v)\n", err)
		} else {
			fmt.Fprintf(stdout, "  on-chain chain id:   %s\n", id.String())
			if id.Int64() != cfg.Chain.ChainID {
				fmt.Fprintf(stdout, "  WARN: configured chain id (%d) != on-chain (%s)\n", cfg.Chain.ChainID, id.String())
			}
		}
	}

	fmt.Fprintln(stdout, "  founder rep / stake / credit policy: TBD when Part B's eth.NewLedger lands")
	return exitOK
}
