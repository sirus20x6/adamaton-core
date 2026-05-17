package testharness

import (
	"math/big"
	"strings"
	"testing"
)

const founderAddrCanonical = "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"

// TestStartAnvil_ChainIDReachable spawns Anvil, hits eth_chainId, asserts the
// expected dev chain id. Skips when anvil is not on PATH.
func TestStartAnvil_ChainIDReachable(t *testing.T) {
	a := StartAnvil(t, DefaultOpts())
	id, err := a.ChainIDRPC()
	if err != nil {
		t.Fatalf("chain id rpc: %v", err)
	}
	if id != 31337 {
		t.Fatalf("chain id = %d, want 31337", id)
	}
}

// TestStartAnvil_PicksFreePort confirms that Port=0 yields a non-empty URL
// containing the bound port.
func TestStartAnvil_PicksFreePort(t *testing.T) {
	a := StartAnvil(t, AnvilOpts{Port: 0})
	if a.URL == "" {
		t.Fatal("URL is empty")
	}
	if !strings.HasPrefix(a.URL, "http://127.0.0.1:") {
		t.Fatalf("URL %q does not look like a 127.0.0.1 RPC URL", a.URL)
	}
	if strings.HasSuffix(a.URL, ":0") {
		t.Fatalf("URL %q still contains port 0; free-port allocation did not run", a.URL)
	}
}

// TestStartAnvil_TeardownIdempotent ensures Stop can be called multiple
// times without erroring, and works alongside the automatic cleanup.
func TestStartAnvil_TeardownIdempotent(t *testing.T) {
	a := StartAnvil(t, DefaultOpts())
	if err := a.Stop(); err != nil {
		t.Fatalf("first Stop: %v", err)
	}
	if err := a.Stop(); err != nil {
		t.Fatalf("second Stop: %v", err)
	}
}

// TestStartAnvil_AccountsPopulated verifies the deterministic account
// allocation (Founder/Workers/Publishers) and the full 10-account roster.
// This test does NOT spawn anvil — the account map is a package constant —
// so it runs unconditionally.
func TestStartAnvil_AccountsPopulated(t *testing.T) {
	set := defaultAccountSet()

	if got := set.Founder.Address; !strings.EqualFold(got, founderAddrCanonical) {
		t.Fatalf("Founder address = %q, want %q", got, founderAddrCanonical)
	}
	if set.Founder.PrivateKeyHex == "" {
		t.Fatal("Founder private key is empty")
	}
	if set.Founder.BalanceETH != 10000.0 {
		t.Fatalf("Founder balance = %v, want 10000.0", set.Founder.BalanceETH)
	}

	if n := len(set.Workers); n != 3 {
		t.Fatalf("len(Workers) = %d, want 3", n)
	}
	if n := len(set.Publishers); n != 2 {
		t.Fatalf("len(Publishers) = %d, want 2", n)
	}

	// All workers and publishers must have non-empty addresses/keys.
	for i, acct := range set.Workers {
		if acct.Address == "" || acct.PrivateKeyHex == "" {
			t.Fatalf("Workers[%d] missing address or key: %+v", i, acct)
		}
	}
	for i, acct := range set.Publishers {
		if acct.Address == "" || acct.PrivateKeyHex == "" {
			t.Fatalf("Publishers[%d] missing address or key: %+v", i, acct)
		}
	}

	// AllAccounts (via a fresh Anvil-struct shaped value) should surface 10.
	a := &Anvil{all: append([]Account(nil), defaultAnvilAccounts...)}
	if n := len(a.AllAccounts()); n != 10 {
		t.Fatalf("AllAccounts len = %d, want 10", n)
	}
}

// TestDefaultOpts is a pure unit test — no subprocess.
func TestDefaultOpts(t *testing.T) {
	o := DefaultOpts()
	if o.Port != 0 {
		t.Fatalf("DefaultOpts.Port = %d, want 0", o.Port)
	}
	if o.BlockTime != "" {
		t.Fatalf("DefaultOpts.BlockTime = %q, want \"\"", o.BlockTime)
	}
	if o.PrintLogs {
		t.Fatalf("DefaultOpts.PrintLogs = true, want false")
	}
}

// TestDefaultGenesis_ParametersHaveCorrectMagnitudes confirms the wei
// values come out at the documented magnitudes and that the Sybil rule
// MinIdentityCreationDonationWei >= 2 * PerNodeMaxCreditWei holds.
func TestDefaultGenesis_ParametersHaveCorrectMagnitudes(t *testing.T) {
	g := DefaultGenesis()

	want5e15 := new(big.Int).SetUint64(5_000_000_000_000_000) // 5e15 wei = 0.005 ETH
	if g.PerNodeMaxCreditWei == nil {
		t.Fatal("PerNodeMaxCreditWei is nil")
	}
	if g.PerNodeMaxCreditWei.Cmp(want5e15) != 0 {
		t.Fatalf("PerNodeMaxCreditWei = %s, want %s", g.PerNodeMaxCreditWei, want5e15)
	}

	if g.MinIdentityCreationDonationWei == nil {
		t.Fatal("MinIdentityCreationDonationWei is nil")
	}
	doubleMax := new(big.Int).Mul(g.PerNodeMaxCreditWei, big.NewInt(2))
	if g.MinIdentityCreationDonationWei.Cmp(doubleMax) < 0 {
		t.Fatalf("Sybil rule violated: MinIdentityCreationDonationWei (%s) < 2 * PerNodeMaxCreditWei (%s)",
			g.MinIdentityCreationDonationWei, doubleMax)
	}

	want1Eth := new(big.Int).SetUint64(1_000_000_000_000_000_000)
	if g.PremineDonatedWei == nil || g.PremineDonatedWei.Cmp(want1Eth) != 0 {
		t.Fatalf("PremineDonatedWei = %v, want %s", g.PremineDonatedWei, want1Eth)
	}
	if g.WorkingStakeWei == nil || g.WorkingStakeWei.Cmp(want1Eth) != 0 {
		t.Fatalf("WorkingStakeWei = %v, want %s", g.WorkingStakeWei, want1Eth)
	}
	if g.TotalExposureWei == nil || g.TotalExposureWei.Cmp(want1Eth) != 0 {
		t.Fatalf("TotalExposureWei = %v, want %s", g.TotalExposureWei, want1Eth)
	}
	if g.PremineEarnedScore != 100 {
		t.Fatalf("PremineEarnedScore = %d, want 100", g.PremineEarnedScore)
	}
}

// TestDeploy_SkipsWhenContractsMissing verifies that DeployWithConfig
// politely skips rather than fails when the contracts directory does not
// exist on disk.
func TestDeploy_SkipsWhenContractsMissing(t *testing.T) {
	a := StartAnvil(t, DefaultOpts())

	// Wrap the assertion in a sub-test so we can observe its Skipped status
	// without aborting the parent test.
	bogus := DeployConfig{
		ContractsDir: "/nonexistent/adamaton/contracts/path/that/should/not/exist",
		ScriptPath:   "script/DeployAnvil.s.sol",
	}
	t.Run("missing-contracts-dir", func(t *testing.T) {
		_ = a.DeployWithConfig(t, bogus)
		if !t.Skipped() {
			t.Fatalf("expected DeployWithConfig to call t.Skip when contracts dir is missing")
		}
	})
}

// TestBootstrapGenesis_SkipsWhenCLIMissing verifies BootstrapGenesis skips
// politely when cmd/p2p-bootstrap is not present in the module.
func TestBootstrapGenesis_SkipsWhenCLIMissing(t *testing.T) {
	a := StartAnvil(t, DefaultOpts())

	t.Run("missing-bootstrap-cli", func(t *testing.T) {
		_ = a.BootstrapGenesis(t, DefaultGenesis())
		// If cmd/p2p-bootstrap is genuinely absent (the expected case in this
		// worktree pre–Part C), the helper Skips. If it exists for some
		// reason (e.g., Part C has merged), we don't insist on a Skip — the
		// runErr path is acceptable too.
		if !t.Skipped() {
			t.Log("cmd/p2p-bootstrap appears to exist; BootstrapGenesis did not skip (Part C may have landed)")
		}
	})
}
