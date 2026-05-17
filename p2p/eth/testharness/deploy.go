package testharness

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
)

// DeployConfig points the harness at a Foundry contracts directory and the
// script inside it that should be executed to deploy the v1.0 contract
// suite on Anvil.
//
// ContractsDir defaults to <moduleRoot>/contracts when empty, resolved by
// walking up from the test's cwd to find go.mod. This keeps Deploy callable
// from any test package without each one having to know its depth in the
// tree. Callers that ship a private Foundry project can pass an absolute
// path here.
type DeployConfig struct {
	ContractsDir string
	ScriptPath   string
	ExtraEnv     map[string]string
}

// DefaultDeployConfig returns the configuration that targets Part A's
// canonical layout (core/contracts/). ContractsDir is left empty so
// DeployWithConfig resolves it from the module root at call time.
func DefaultDeployConfig() DeployConfig {
	return DeployConfig{
		ContractsDir: "",
		ScriptPath:   "script/DeployAnvil.s.sol",
	}
}

// Deploy invokes forge script with the default config and populates
// a.Contracts with the deployed addresses.
func (a *Anvil) Deploy(t *testing.T) error {
	return a.DeployWithConfig(t, DefaultDeployConfig())
}

// DeployWithConfig invokes forge script against the given configuration.
// On success, a.Contracts is populated with the deployed Registry, Ledger,
// Federation, and Audit addresses.
//
// Skip behaviour. To keep the suite green on developer boxes and on this
// worktree before Part A has shipped, this method calls t.Skip (not
// t.Fatal) when EITHER:
//   - forge is not on PATH, OR
//   - cfg.ContractsDir does not exist.
//
// All other failures (forge script error, broadcast log not found,
// unparseable JSON) are surfaced as a returned error.
func (a *Anvil) DeployWithConfig(t *testing.T, cfg DeployConfig) error {
	t.Helper()

	if _, err := exec.LookPath("forge"); err != nil {
		t.Skipf("forge not found on PATH; install Foundry (foundryup) to enable: %v", err)
	}

	contractsDirRaw := cfg.ContractsDir
	if contractsDirRaw == "" {
		moduleRoot, err := findModuleRoot()
		if err != nil {
			return fmt.Errorf("locate module root for default contracts dir: %w", err)
		}
		contractsDirRaw = filepath.Join(moduleRoot, "contracts")
	}
	contractsDir, err := filepath.Abs(contractsDirRaw)
	if err != nil {
		return fmt.Errorf("resolve contracts dir %q: %w", contractsDirRaw, err)
	}
	if _, err := os.Stat(contractsDir); err != nil {
		if os.IsNotExist(err) {
			t.Skipf("contracts directory %q does not exist (Part A not deployed yet); skipping deploy", contractsDir)
		}
		return fmt.Errorf("stat contracts dir %q: %w", contractsDir, err)
	}

	scriptRel := cfg.ScriptPath
	if scriptRel == "" {
		scriptRel = "script/DeployAnvil.s.sol"
	}
	scriptAbs := filepath.Join(contractsDir, scriptRel)
	if _, err := os.Stat(scriptAbs); err != nil {
		if os.IsNotExist(err) {
			t.Skipf("deploy script %q does not exist; skipping deploy", scriptAbs)
		}
		return fmt.Errorf("stat deploy script %q: %w", scriptAbs, err)
	}

	args := []string{
		"script", scriptRel,
		"--rpc-url", a.URL,
		"--broadcast",
		"--private-key", a.Accounts.Founder.PrivateKeyHex,
		"--json",
	}
	cmd := exec.Command("forge", args...)
	cmd.Dir = contractsDir
	cmd.Env = os.Environ()
	for k, v := range cfg.ExtraEnv {
		cmd.Env = append(cmd.Env, k+"="+v)
	}

	out, runErr := cmd.CombinedOutput()
	if runErr != nil {
		return fmt.Errorf("forge script %s in %s failed: %w\noutput:\n%s",
			scriptRel, contractsDir, runErr, string(out))
	}

	addrs, parseErr := parseBroadcastAddresses(contractsDir, scriptRel, a.ChainID)
	if parseErr != nil {
		// Fall back to scanning the captured stdout JSON if available.
		if fallback, ferr := parseAddressesFromStdout(out); ferr == nil {
			a.Contracts = mergeAddresses(a.Contracts, fallback)
			return nil
		}
		return fmt.Errorf("parse deploy addresses: %w\nforge output:\n%s", parseErr, string(out))
	}
	a.Contracts = mergeAddresses(a.Contracts, addrs)
	return nil
}

// parseBroadcastAddresses reads Foundry's broadcast log
// (<contractsDir>/broadcast/<ScriptName>/<chainID>/run-latest.json) and
// extracts the proxy addresses for the v1.0 contracts.
//
// Deploy.s.sol emits 8 CREATE transactions in the order
//
//	Registry-impl, Registry-proxy (ERC1967Proxy),
//	Ledger-impl,   Ledger-proxy,
//	Federation-impl, Federation-proxy,
//	Audit-impl,    Audit-proxy
//
// We pair each impl with the immediately-following ERC1967Proxy and record
// the proxy address — that is the canonical contract entry point with all
// the role state from initialize(). Picking up the impl instead would route
// every later call (e.g. BootstrapGenesis) at an uninitialized contract
// where the founder has no roles, producing AccessControlUnauthorizedAccount.
func parseBroadcastAddresses(contractsDir, scriptRel string, chainID int64) (eth.ContractAddresses, error) {
	scriptBase := filepath.Base(scriptRel)
	broadcastPath := filepath.Join(
		contractsDir, "broadcast", scriptBase,
		strconv.FormatInt(chainID, 10), "run-latest.json",
	)
	data, err := os.ReadFile(broadcastPath)
	if err != nil {
		return eth.ContractAddresses{}, fmt.Errorf("read broadcast log %s: %w", broadcastPath, err)
	}

	var log struct {
		Transactions []struct {
			ContractName    string `json:"contractName"`
			ContractAddress string `json:"contractAddress"`
			TransactionType string `json:"transactionType"`
		} `json:"transactions"`
	}
	if err := json.Unmarshal(data, &log); err != nil {
		return eth.ContractAddresses{}, fmt.Errorf("decode broadcast log %s: %w", broadcastPath, err)
	}

	var addrs eth.ContractAddresses
	var pendingImpl string
	for _, tx := range log.Transactions {
		if !strings.EqualFold(tx.TransactionType, "CREATE") && !strings.EqualFold(tx.TransactionType, "CREATE2") {
			continue
		}
		switch tx.ContractName {
		case "Registry", "Ledger", "Federation", "Audit":
			pendingImpl = tx.ContractName
		case "ERC1967Proxy":
			if pendingImpl == "" {
				continue
			}
			addr := common.HexToAddress(tx.ContractAddress)
			switch pendingImpl {
			case "Registry":
				addrs.Registry = addr
			case "Ledger":
				addrs.Ledger = addr
			case "Federation":
				addrs.Federation = addr
			case "Audit":
				addrs.Audit = addr
			}
			pendingImpl = ""
		}
	}
	if isZeroAddrs(addrs) {
		return addrs, fmt.Errorf("no recognized v1.0 contract deployments in %s", broadcastPath)
	}
	return addrs, nil
}

// isZeroAddrs reports whether every address in addrs is the zero address
// (which forge defaults to when a script slot wasn't populated).
func isZeroAddrs(addrs eth.ContractAddresses) bool {
	zero := common.Address{}
	return addrs.Registry == zero && addrs.Ledger == zero &&
		addrs.Federation == zero && addrs.Audit == zero
}

// parseAddressesFromStdout is a forge --silent --json fallback parser. Some
// versions of forge emit a JSON object with a `returns` map keyed by
// label-or-index; we look for the four contract names there too.
func parseAddressesFromStdout(out []byte) (eth.ContractAddresses, error) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(out, &doc); err != nil {
		return eth.ContractAddresses{}, err
	}
	returns, ok := doc["returns"]
	if !ok {
		return eth.ContractAddresses{}, fmt.Errorf("no `returns` field in forge json")
	}
	var ret map[string]struct {
		InternalType string `json:"internal_type"`
		Value        string `json:"value"`
	}
	if err := json.Unmarshal(returns, &ret); err != nil {
		return eth.ContractAddresses{}, err
	}
	addrs := eth.ContractAddresses{}
	for name, v := range ret {
		addr := common.HexToAddress(v.Value)
		switch strings.ToLower(name) {
		case "registry":
			addrs.Registry = addr
		case "ledger":
			addrs.Ledger = addr
		case "federation":
			addrs.Federation = addr
		case "audit":
			addrs.Audit = addr
		}
	}
	if isZeroAddrs(addrs) {
		return addrs, fmt.Errorf("no recognized v1.0 contract addresses in forge json returns")
	}
	return addrs, nil
}

// mergeAddresses keeps any existing non-zero fields on dst and overlays
// non-zero fields from src on top. Useful when a deploy script only
// re-deploys a subset of the v1.0 suite.
func mergeAddresses(dst, src eth.ContractAddresses) eth.ContractAddresses {
	zero := common.Address{}
	if src.Registry != zero {
		dst.Registry = src.Registry
	}
	if src.Ledger != zero {
		dst.Ledger = src.Ledger
	}
	if src.Federation != zero {
		dst.Federation = src.Federation
	}
	if src.Audit != zero {
		dst.Audit = src.Audit
	}
	return dst
}
