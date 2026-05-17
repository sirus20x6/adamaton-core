package testharness_test

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
)

// TestE2E_Bootstrap_OnChainStatePopulated is the Phase 5 entry-point smoke:
// spin up Anvil, run Part A's deploy script, run Part C's bootstrap CLI,
// then assert the on-chain state matches the configuration we sent in.
//
// The test is automatically skipped on hosts without anvil/forge/cmd-p2p-bootstrap
// (see DeployWithConfig / BootstrapGenesis skip semantics).
func TestE2E_Bootstrap_OnChainStatePopulated(t *testing.T) {
	a := testharness.StartAnvil(t, testharness.DefaultOpts())

	if err := a.Deploy(t); err != nil {
		t.Fatalf("deploy: %v", err)
	}
	if t.Skipped() {
		return
	}

	cfg := testharness.DefaultGenesis()
	if err := a.BootstrapGenesis(t, cfg); err != nil {
		t.Fatalf("bootstrap genesis: %v", err)
	}
	if t.Skipped() {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, err := a.Client(ctx)
	if err != nil {
		t.Fatalf("anvil client: %v", err)
	}

	founder := common.HexToAddress(a.Accounts.Founder.Address)
	callOpts := &bind.CallOpts{Context: ctx}

	// Registry: founder must hold exactly one identity NFT.
	registry, err := client.Registry()
	if err != nil {
		t.Fatalf("bind Registry: %v", err)
	}
	minted, err := registry.IsMinted(callOpts, founder)
	if err != nil {
		t.Fatalf("Registry.IsMinted(founder): %v", err)
	}
	if !minted {
		t.Errorf("Registry.IsMinted(founder) = false, want true")
	}
	bal, err := registry.BalanceOf(callOpts, founder)
	if err != nil {
		t.Fatalf("Registry.BalanceOf(founder): %v", err)
	}
	if bal.Cmp(big.NewInt(1)) != 0 {
		t.Errorf("Registry.BalanceOf(founder) = %s, want 1", bal.String())
	}

	// Federation: genesisDone latched true; reputation premined; founder
	// credit policy applied.
	federation, err := client.Federation()
	if err != nil {
		t.Fatalf("bind Federation: %v", err)
	}
	done, err := federation.GenesisDone(callOpts)
	if err != nil {
		t.Fatalf("Federation.GenesisDone: %v", err)
	}
	if !done {
		t.Errorf("Federation.GenesisDone = false, want true")
	}

	rep, err := federation.Reputations(callOpts, founder)
	if err != nil {
		t.Fatalf("Federation.Reputations(founder): %v", err)
	}
	if rep.EarnedScore.Cmp(big.NewInt(cfg.PremineEarnedScore)) != 0 {
		t.Errorf("EarnedScore = %s, want %d", rep.EarnedScore, cfg.PremineEarnedScore)
	}
	if rep.DonatedVerified.Cmp(cfg.PremineDonatedWei) != 0 {
		t.Errorf("DonatedVerified = %s wei, want %s wei", rep.DonatedVerified, cfg.PremineDonatedWei)
	}
	if rep.DefaultCount != 0 {
		t.Errorf("DefaultCount = %d, want 0", rep.DefaultCount)
	}

	policy, err := federation.CreditPolicies(callOpts, founder)
	if err != nil {
		t.Fatalf("Federation.CreditPolicies(founder): %v", err)
	}
	if policy.PerNodeMaxWei.Cmp(cfg.PerNodeMaxCreditWei) != 0 {
		t.Errorf("PerNodeMaxWei = %s, want %s", policy.PerNodeMaxWei, cfg.PerNodeMaxCreditWei)
	}
	if policy.TotalExposureWei.Cmp(cfg.TotalExposureWei) != 0 {
		t.Errorf("TotalExposureWei = %s, want %s", policy.TotalExposureWei, cfg.TotalExposureWei)
	}

	// Ledger: founder's working stake reflects the deposit.
	ledger, err := client.Ledger()
	if err != nil {
		t.Fatalf("bind Ledger: %v", err)
	}
	stake, err := ledger.GetStake(callOpts, founder)
	if err != nil {
		t.Fatalf("Ledger.GetStake(founder): %v", err)
	}
	if stake.Available.Cmp(cfg.WorkingStakeWei) != 0 {
		t.Errorf("Ledger.getStake(founder).available = %s wei, want %s wei", stake.Available, cfg.WorkingStakeWei)
	}
	if stake.LockedTotal.Sign() != 0 {
		t.Errorf("Ledger.getStake(founder).lockedTotal = %s wei, want 0 (nothing locked yet)", stake.LockedTotal)
	}
}
