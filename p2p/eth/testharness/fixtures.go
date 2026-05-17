package testharness

import (
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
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

// BootstrapConfig is the gwei-/wei-denominated genesis configuration that
// Part C's p2p-bootstrap CLI will accept. Values are encoded as *big.Int
// (rather than uint256 / common.Address) so this package stays free of a
// go-ethereum import.
//
// Parameter semantics mirror v1-eth-foundation.md § "Suggested initial
// bootstrap parameters".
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
//
// All numeric values are in wei.
func DefaultGenesis() BootstrapConfig {
	return BootstrapConfig{
		PremineEarnedScore:             100,
		PremineDonatedWei:              ethWei(1),
		WorkingStakeWei:                ethWei(1),
		PerNodeMaxCreditWei:            milliEthWei(5),  // 0.005 ETH = 5_000_000 gwei = 5e15 wei
		TotalExposureWei:               ethWei(1),       // 1 ETH = 10^9 gwei = 1e18 wei
		MinIdentityCreationDonationWei: milliEthWei(10), // 0.01 ETH = 10_000_000 gwei = 1e16 wei (= 2 * perNodeMax)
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
// Part D ships a stub of this method. It performs the env checks today —
// looking for cmd/p2p-bootstrap inside the module — and skips the test if
// the CLI is absent. Part C will replace the exec body with the real flag
// shape; the signature stays frozen.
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

	// TODO(part-c): replace with the real flag shape from Part C's CLI spec.
	// Anticipated invocation:
	//
	//   go run ./cmd/p2p-bootstrap genesis \
	//     --rpc <URL> \
	//     --key <FounderKey> \
	//     --premine-earned-score <int64> \
	//     --premine-donated-wei <decimal> \
	//     --working-stake-wei <decimal> \
	//     --per-node-max-credit-wei <decimal> \
	//     --total-exposure-wei <decimal> \
	//     --min-identity-donation-wei <decimal>
	args := []string{
		"run", "./cmd/p2p-bootstrap", "genesis",
		"--rpc", a.URL,
		"--key", a.Accounts.Founder.PrivateKeyHex,
		"--premine-earned-score", fmt.Sprintf("%d", cfg.PremineEarnedScore),
		"--premine-donated-wei", bigString(cfg.PremineDonatedWei),
		"--working-stake-wei", bigString(cfg.WorkingStakeWei),
		"--per-node-max-credit-wei", bigString(cfg.PerNodeMaxCreditWei),
		"--total-exposure-wei", bigString(cfg.TotalExposureWei),
		"--min-identity-donation-wei", bigString(cfg.MinIdentityCreationDonationWei),
	}
	cmd := exec.Command("go", args...)
	cmd.Dir = moduleRoot
	cmd.Env = append(os.Environ(),
		"GOWORK=off",
		"ANVIL_RPC_URL="+a.URL,
		"FOUNDER_PRIVATE_KEY="+a.Accounts.Founder.PrivateKeyHex,
	)
	out, runErr := cmd.CombinedOutput()
	if runErr != nil {
		return fmt.Errorf("p2p-bootstrap genesis failed: %w\noutput:\n%s", runErr, string(out))
	}
	return nil
}

func bigString(n *big.Int) string {
	if n == nil {
		return "0"
	}
	return n.String()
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
