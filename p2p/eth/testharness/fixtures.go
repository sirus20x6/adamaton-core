package testharness

import (
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// DefaultOpts returns the AnvilOpts used by the standard test fixtures:
// pick a free port, instant blocks, no log spam.
func DefaultOpts() AnvilOpts {
	return AnvilOpts{
		Port:      0,
		BlockTime: "",
		PrintLogs: false,
	}
}

// BootstrapConfig is the wei-denominated genesis configuration applied to a
// freshly-deployed Anvil chain via Part C's p2p-bootstrap CLI.
//
// Parameter semantics mirror v1-eth-foundation.md § "Suggested initial
// bootstrap parameters". Values are kept as *big.Int (rather than uint256
// strings) so callers can scale the defaults without re-parsing.
type BootstrapConfig struct {
	// PremineEarnedScore is the founder's seeded EarnedScore (signed int).
	PremineEarnedScore int64

	// PremineDonatedWei is the founder's seeded DonatedVerified balance in wei.
	PremineDonatedWei *big.Int

	// WorkingStakeWei is the founder's initial deposit into Ledger.sol in wei.
	WorkingStakeWei *big.Int

	// PerNodeMaxCreditWei caps how much credit a single creditor will extend
	// to one debtor (in wei).
	PerNodeMaxCreditWei *big.Int

	// TotalExposureWei caps a single creditor's aggregate outstanding credit
	// across all debtors (in wei).
	TotalExposureWei *big.Int

	// MinIdentityCreationDonationWei is the on-chain floor for the donation
	// amount required to mint an identity NFT. The Sybil rule
	// MinIdentityCreationDonationWei >= 2 * PerNodeMaxCreditWei is enforced
	// on-chain, but we set a default here that already satisfies it.
	MinIdentityCreationDonationWei *big.Int

	// NetworkTaxBps is the per-job tax routed to the Safe, in basis points
	// (50..500 enforced by the CLI's config validator).
	NetworkTaxBps int64

	// VerifierQuorum is the audit verifier-set size used by the network.
	VerifierQuorum int64
}

// DefaultGenesis returns the bootstrap parameters from
// v1-eth-foundation.md § "Suggested initial bootstrap parameters":
//
//   - Founder premine EarnedScore: 100
//   - Founder premine DonatedVerified: 1 ETH
//   - Founder working stake: 1 ETH
//   - Per-client credit per node: 0.005 ETH
//   - Per-client total exposure: 1 ETH
//   - MinIdentityCreationDonation: 0.01 ETH (= 2 * perNodeMaxCreditWei)
//   - NetworkTaxBps: 100 (1.00%)
//   - VerifierQuorum: 1 (matches DeployAnvil.s.sol)
//
// All numeric ETH amounts are in wei.
func DefaultGenesis() BootstrapConfig {
	return BootstrapConfig{
		PremineEarnedScore:             100,
		PremineDonatedWei:              ethWei(1),
		WorkingStakeWei:                ethWei(1),
		PerNodeMaxCreditWei:            milliEthWei(5),  // 0.005 ETH = 5e15 wei
		TotalExposureWei:               ethWei(1),       // 1 ETH = 1e18 wei
		MinIdentityCreationDonationWei: milliEthWei(10), // 0.01 ETH = 1e16 wei (= 2 * perNodeMax)
		NetworkTaxBps:                  100,
		VerifierQuorum:                 1,
	}
}

// ethWei returns n * 1e18 as a *big.Int.
func ethWei(n int64) *big.Int {
	out := new(big.Int).SetInt64(n)
	return out.Mul(out, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
}

// milliEthWei returns n * 1e15 as a *big.Int (n milliETH).
func milliEthWei(n int64) *big.Int {
	out := new(big.Int).SetInt64(n)
	return out.Mul(out, new(big.Int).Exp(big.NewInt(10), big.NewInt(15), nil))
}

// BootstrapGenesis invokes Part C's p2p-bootstrap CLI to apply cfg to this
// Anvil instance (mint the founder identity, premine reputation/donation,
// set per-client credit policy, deposit working stake).
//
// Pre-conditions:
//   - Deploy must have run first; a.Contracts.{Registry,Ledger,Federation}
//     must be non-zero.
//   - The Go toolchain must be on PATH.
//   - The cmd/p2p-bootstrap directory must exist in the module.
//   - forge must be on PATH (the CLI shells out to it).
//
// If any of those preconditions fail in an obviously-skippable way (missing
// binary, missing module), the test is t.Skipped. All other failures are
// returned as errors.
func (a *Anvil) BootstrapGenesis(t *testing.T, cfg BootstrapConfig) error {
	t.Helper()

	moduleRoot, err := findModuleRoot()
	if err != nil {
		t.Skipf("cannot locate module root to find cmd/p2p-bootstrap: %v", err)
	}
	cliPath := filepath.Join(moduleRoot, "cmd", "p2p-bootstrap")
	if _, err := os.Stat(cliPath); err != nil {
		if os.IsNotExist(err) {
			t.Skipf("cmd/p2p-bootstrap not present at %s (Part C not landed yet); skipping bootstrap", cliPath)
		}
		return fmt.Errorf("stat %s: %w", cliPath, err)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skipf("go toolchain not on PATH; cannot run cmd/p2p-bootstrap: %v", err)
	}

	zero := common.Address{}
	if a.Contracts.Registry == zero || a.Contracts.Ledger == zero || a.Contracts.Federation == zero {
		return fmt.Errorf("BootstrapGenesis: Anvil.Contracts not populated (call Deploy first)")
	}

	// Write a temp YAML config + key file. The CLI is config-driven: it
	// reads chain/founder/genesis/credit_policy/network_params from YAML and
	// passes them as env vars to BootstrapGenesis.s.sol. We supply the
	// contract addresses (REGISTRY_ADDRESS, LEDGER_ADDRESS, FEDERATION_ADDRESS)
	// via the exec.Command environment because the CLI forwards os.Environ()
	// to forge but doesn't model addresses in YAML yet.
	tmpDir := t.TempDir()
	keyPath := filepath.Join(tmpDir, "founder.key")
	if err := os.WriteFile(keyPath, []byte(a.Accounts.Founder.PrivateKeyHex), 0o600); err != nil {
		return fmt.Errorf("write founder key file: %w", err)
	}
	yamlPath := filepath.Join(tmpDir, "bootstrap.yaml")
	if err := os.WriteFile(yamlPath, []byte(renderBootstrapYAML(a, keyPath, cfg)), 0o600); err != nil {
		return fmt.Errorf("write bootstrap yaml: %w", err)
	}

	args := []string{
		"run", "./cmd/p2p-bootstrap", "genesis",
		"--config", yamlPath,
	}
	cmd := exec.Command("go", args...)
	cmd.Dir = moduleRoot
	cmd.Env = append(os.Environ(),
		"GOWORK=off",
		"REGISTRY_ADDRESS="+a.Contracts.Registry.Hex(),
		"LEDGER_ADDRESS="+a.Contracts.Ledger.Hex(),
		"FEDERATION_ADDRESS="+a.Contracts.Federation.Hex(),
		"FOUNDER_ADDRESS="+a.Accounts.Founder.Address,
	)
	out, runErr := cmd.CombinedOutput()
	if runErr != nil {
		return fmt.Errorf("p2p-bootstrap genesis failed: %w\noutput:\n%s", runErr, string(out))
	}
	return nil
}

// renderBootstrapYAML produces the YAML body the p2p-bootstrap CLI expects.
// All ETH amounts are converted from wei to decimal ETH strings (the CLI
// re-parses them via EthToWei).
func renderBootstrapYAML(a *Anvil, keyFilePath string, cfg BootstrapConfig) string {
	return fmt.Sprintf(`chain:
  rpc: %q
  chain_id: %d
founder:
  address: %q
  key_file: %q
genesis:
  premine_earned_score: %d
  premine_donated_eth: %q
  working_stake_eth: %q
credit_policy:
  per_node_max_eth: %q
  total_exposure_eth: %q
network_params:
  min_identity_creation_donation_eth: %q
  network_tax_bps: %d
  verifier_quorum: %d
safe:
  address: ""
`,
		a.URL,
		a.ChainID,
		a.Accounts.Founder.Address,
		keyFilePath,
		cfg.PremineEarnedScore,
		weiToEthString(cfg.PremineDonatedWei),
		weiToEthString(cfg.WorkingStakeWei),
		weiToEthString(cfg.PerNodeMaxCreditWei),
		weiToEthString(cfg.TotalExposureWei),
		weiToEthString(cfg.MinIdentityCreationDonationWei),
		cfg.NetworkTaxBps,
		cfg.VerifierQuorum,
	)
}

// weiToEthString formats wei as a decimal ETH string suitable for the CLI's
// EthToWei round-trip. Whole-ETH values come out as "1" / "5"; sub-ETH
// values come out as "0.005" / "0.01" with trailing zeros trimmed.
func weiToEthString(w *big.Int) string {
	if w == nil || w.Sign() == 0 {
		return "0"
	}
	weiPerEth := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	intPart := new(big.Int).Quo(w, weiPerEth)
	fracPart := new(big.Int).Mod(w, weiPerEth)
	if fracPart.Sign() == 0 {
		return intPart.String()
	}
	fracStr := fracPart.String()
	if len(fracStr) < 18 {
		fracStr = strings.Repeat("0", 18-len(fracStr)) + fracStr
	}
	fracStr = strings.TrimRight(fracStr, "0")
	return intPart.String() + "." + fracStr
}

// findModuleRoot walks up from the current working directory looking for a
// go.mod file. Returns the directory containing go.mod.
func findModuleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found from %s upward", dir)
		}
		dir = parent
	}
}
