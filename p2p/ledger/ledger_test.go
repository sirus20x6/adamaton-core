package ledger_test

import (
	"errors"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/ledger"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// mustDeposit deposits and fails the test on any error.
func mustDeposit(t *testing.T, e *ledger.LedgerEngine, node types.NodeID, amount types.Money) {
	t.Helper()
	if err := e.DepositStakeAs(node, amount); err != nil {
		t.Fatalf("DepositStake(%s, %d): %v", node, amount, err)
	}
}

// mustLock locks and fails the test on any error.
func mustLock(t *testing.T, e *ledger.LedgerEngine, node types.NodeID, jobID types.JobID, amount types.Money) {
	t.Helper()
	if err := e.LockForJob(node, jobID, amount); err != nil {
		t.Fatalf("LockForJob(%s, %s, %d): %v", node, jobID, amount, err)
	}
}

// mustRelease releases and fails the test on any error.
func mustRelease(t *testing.T, e *ledger.LedgerEngine, jobID types.JobID, slashFraction float64) (slashed, returned types.Money) {
	t.Helper()
	slashed, returned, err := e.ReleaseFromJob(jobID, slashFraction)
	if err != nil {
		t.Fatalf("ReleaseFromJob(%s, %v): %v", jobID, slashFraction, err)
	}
	return slashed, returned
}

// mustSettle settles and fails the test on any error.
func mustSettle(t *testing.T, e *ledger.LedgerEngine, jobID types.JobID, worker types.NodeID, value types.Money, networkTaxRate, poolTaxRate float64) types.Money {
	t.Helper()
	paid, err := e.SettleJob(jobID, worker, value, networkTaxRate, poolTaxRate)
	if err != nil {
		t.Fatalf("SettleJob(%s, %s, %d, %v, %v): %v", jobID, worker, value, networkTaxRate, poolTaxRate, err)
	}
	return paid
}

// getAvailable reads Available for a node, failing on error.
func getAvailable(t *testing.T, e *ledger.LedgerEngine, node types.NodeID) types.Money {
	t.Helper()
	s, err := e.GetStake(node)
	if err != nil {
		t.Fatalf("GetStake(%s): %v", node, err)
	}
	return s.Available
}

// TestHonestJobFlow exercises the canonical happy path: deposit, lock,
// clean release, settle with the default network+pool tax pair.
//
// NOTE on the Available assertion: the part-2-ledger.md § 2.7 spec example
// says "Available is 90 + (10 * 0.97) = 99.7 USDC", but that calculation
// conflates the released collateral with the settled payment. Per the
// contract in 01-contracts.md, the locked stake and the job value are
// separate quantities (orchestrator locks `value * stakeMultiplier`, and
// SettleJob credits `value` to the worker on top of the returned lock).
// The actual behavior — which we assert here — is:
//
//	Deposit 100  -> Available = 100
//	Lock    10   -> Available =  90, Locked = 10
//	Release(0.0) -> Available = 100, Locked =  0    (10 returned)
//	Settle(10)   -> Available = 109.7               (+9.7 net payment)
//
// Reserve grows by exactly 3% of value (300_000 micro).
func TestHonestJobFlow(t *testing.T) {
	e := ledger.New()
	const node types.NodeID = "node-A"
	const jobID types.JobID = "job-1"

	mustDeposit(t, e, node, 100*types.USDC)
	mustLock(t, e, node, jobID, 10*types.USDC)
	slashed, returned := mustRelease(t, e, jobID, 0.0)
	if slashed != 0 || returned != 10*types.USDC {
		t.Fatalf("ReleaseFromJob(0.0): got (slashed=%d, returned=%d), want (0, %d)",
			slashed, returned, 10*types.USDC)
	}
	paid := mustSettle(t, e, jobID, node, 10*types.USDC, 0.01, 0.02)

	// 10 USDC * 0.97 = 9_700_000 micro-USDC.
	wantPaid := types.Money(9_700_000)
	if paid != wantPaid {
		t.Fatalf("SettleJob: got paid=%d, want %d", paid, wantPaid)
	}

	// Available = 100 USDC (full lock returned on clean release)
	//           + 10 USDC * 0.97 (net settlement payment)
	//           = 109.7 USDC = 109_700_000 micro.
	wantAvailable := types.Money(109_700_000)
	if got := getAvailable(t, e, node); got != wantAvailable {
		t.Fatalf("Available after settle: got %d, want %d", got, wantAvailable)
	}

	// Reserve = 10 USDC * 0.03 = 300_000 micro.
	wantReserve := types.Money(300_000)
	if got, _ := e.InsuranceReserve(); got != wantReserve {
		t.Fatalf("InsuranceReserve: got %d, want %d", got, wantReserve)
	}
}

// TestFullSlash exercises a 100% slash: the locked amount goes entirely
// to the reserve and the lock is cleared. Per the brief, we do NOT attempt
// SettleJob after a full slash — the spec note "no SettleJob possible" is
// procedural (the orchestrator wouldn't call it) rather than a contract
// enforced by the engine.
func TestFullSlash(t *testing.T) {
	e := ledger.New()
	const node types.NodeID = "node-A"
	const jobID types.JobID = "job-1"

	mustDeposit(t, e, node, 100*types.USDC)
	mustLock(t, e, node, jobID, 10*types.USDC)
	slashed, returned := mustRelease(t, e, jobID, 1.0)

	if slashed != 10*types.USDC {
		t.Fatalf("slashed: got %d, want %d", slashed, 10*types.USDC)
	}
	if returned != 0 {
		t.Fatalf("returned: got %d, want 0", returned)
	}
	if got, _ := e.InsuranceReserve(); got != 10*types.USDC {
		t.Fatalf("InsuranceReserve: got %d, want %d", got, 10*types.USDC)
	}
	if got := getAvailable(t, e, node); got != 90*types.USDC {
		t.Fatalf("Available: got %d, want %d", got, 90*types.USDC)
	}

	// After full slash, the locked map for this jobID is empty.
	s, err := e.GetStake(node)
	if err != nil {
		t.Fatalf("GetStake: %v", err)
	}
	if len(s.Locked) != 0 {
		t.Fatalf("Locked after full slash: got %v, want empty", s.Locked)
	}
	if _, present := s.Locked[jobID]; present {
		t.Fatalf("Locked[%s] still present after full slash", jobID)
	}
}

// TestPartialSlash splits the locked amount 50/50.
func TestPartialSlash(t *testing.T) {
	e := ledger.New()
	const node types.NodeID = "node-A"
	const jobID types.JobID = "job-1"

	mustDeposit(t, e, node, 100*types.USDC)
	mustLock(t, e, node, jobID, 10*types.USDC)
	slashed, returned := mustRelease(t, e, jobID, 0.5)

	if slashed != 5*types.USDC {
		t.Fatalf("slashed: got %d, want %d", slashed, 5*types.USDC)
	}
	if returned != 5*types.USDC {
		t.Fatalf("returned: got %d, want %d", returned, 5*types.USDC)
	}
	if got, _ := e.InsuranceReserve(); got != 5*types.USDC {
		t.Fatalf("InsuranceReserve: got %d, want %d", got, 5*types.USDC)
	}
	// Available = 90 + 5 returned = 95 USDC.
	if got := getAvailable(t, e, node); got != 95*types.USDC {
		t.Fatalf("Available: got %d, want %d", got, 95*types.USDC)
	}
}

// TestTaxAccounting isolates the tax-split assertion: 3% to the reserve,
// 97% to the worker, on a clean release.
func TestTaxAccounting(t *testing.T) {
	e := ledger.New()
	const node types.NodeID = "node-A"
	const jobID types.JobID = "job-1"
	const value = 10 * types.USDC

	mustDeposit(t, e, node, 100*types.USDC)
	mustLock(t, e, node, jobID, value)
	mustRelease(t, e, jobID, 0.0)

	reserveBefore, _ := e.InsuranceReserve()
	availableBefore := getAvailable(t, e, node)

	paid := mustSettle(t, e, jobID, node, value, 0.01, 0.02)

	// Worker received exactly 97% of value.
	wantPaid := types.Money(9_700_000)
	if paid != wantPaid {
		t.Fatalf("paid: got %d, want %d (97%% of %d)", paid, wantPaid, value)
	}

	// Reserve grew by exactly 3% of value.
	wantReserveDelta := types.Money(300_000)
	reserveAfter, _ := e.InsuranceReserve()
	if got := reserveAfter - reserveBefore; got != wantReserveDelta {
		t.Fatalf("reserve delta: got %d, want %d (3%% of %d)", got, wantReserveDelta, value)
	}

	// Available grew by exactly paid.
	if got := getAvailable(t, e, node) - availableBefore; got != paid {
		t.Fatalf("available delta: got %d, want %d", got, paid)
	}
}

// TestTaxCapGuard verifies that combined tax rates above 0.5 are rejected.
func TestTaxCapGuard(t *testing.T) {
	e := ledger.New()
	const node types.NodeID = "node-A"
	const jobID types.JobID = "job-1"

	mustDeposit(t, e, node, 100*types.USDC)
	mustLock(t, e, node, jobID, 10*types.USDC)
	mustRelease(t, e, jobID, 0.0)

	// 0.3 + 0.3 = 0.6 > 0.5 cap.
	_, err := e.SettleJob(jobID, node, 10*types.USDC, 0.3, 0.3)
	if err == nil {
		t.Fatal("SettleJob with combined tax 0.6 should error, got nil")
	}
	if !errors.Is(err, ledger.ErrTaxRatesTooHigh) {
		t.Fatalf("SettleJob error: got %v, want errors.Is(err, ErrTaxRatesTooHigh)", err)
	}
}

// TestWithdrawGuards verifies that locked funds block withdrawals and that
// a withdrawal succeeds once the lock is released.
func TestWithdrawGuards(t *testing.T) {
	e := ledger.New()
	const node types.NodeID = "node-A"
	const jobID types.JobID = "job-1"

	mustDeposit(t, e, node, 100*types.USDC)
	mustLock(t, e, node, jobID, 10*types.USDC)

	// Withdraw while a lock exists must fail.
	err := e.WithdrawStakeAs(node, 50*types.USDC)
	if err == nil {
		t.Fatal("WithdrawStake while lock held should error, got nil")
	}
	if !errors.Is(err, ledger.ErrLockedFundsBlockWithdraw) {
		t.Fatalf("WithdrawStake error: got %v, want errors.Is(err, ErrLockedFundsBlockWithdraw)", err)
	}

	// Release the lock with no slash; available should now be 100 again.
	mustRelease(t, e, jobID, 0.0)

	if err := e.WithdrawStakeAs(node, 50*types.USDC); err != nil {
		t.Fatalf("WithdrawStake after release: %v", err)
	}
	if got := getAvailable(t, e, node); got != 50*types.USDC {
		t.Fatalf("Available after withdraw: got %d, want %d", got, 50*types.USDC)
	}
}

// TestLockGuardSameJobID verifies that a JobID may only be locked once
// across the entire engine, regardless of which node is locking.
func TestLockGuardSameJobID(t *testing.T) {
	e := ledger.New()
	const nodeA types.NodeID = "node-A"
	const nodeB types.NodeID = "node-B"
	const jobID types.JobID = "job-X"

	mustDeposit(t, e, nodeA, 100*types.USDC)
	mustDeposit(t, e, nodeB, 100*types.USDC)

	// First lock succeeds.
	if err := e.LockForJob(nodeA, jobID, 10*types.USDC); err != nil {
		t.Fatalf("first LockForJob: %v", err)
	}

	// Re-locking on the same node errors.
	err := e.LockForJob(nodeA, jobID, 10*types.USDC)
	if err == nil {
		t.Fatal("re-lock on same node should error, got nil")
	}
	if !errors.Is(err, ledger.ErrJobAlreadyLocked) {
		t.Fatalf("re-lock error: got %v, want errors.Is(err, ErrJobAlreadyLocked)", err)
	}

	// Locking the same jobID on a different node also errors (jobIDs are
	// globally unique across all nodes).
	err = e.LockForJob(nodeB, jobID, 10*types.USDC)
	if err == nil {
		t.Fatal("cross-node lock on same jobID should error, got nil")
	}
	if !errors.Is(err, ledger.ErrJobAlreadyLocked) {
		t.Fatalf("cross-node lock error: got %v, want errors.Is(err, ErrJobAlreadyLocked)", err)
	}
}

// TestCapitalEfficiency verifies that small locks accumulate correctly and
// that an over-budget lock errors without leaving partial state.
func TestCapitalEfficiency(t *testing.T) {
	e := ledger.New()
	const node types.NodeID = "node-A"

	mustDeposit(t, e, node, 100*types.USDC)

	// 10 jobs of 1 USDC each.
	for i := 0; i < 10; i++ {
		jobID := types.JobID("job-" + string(rune('0'+i)))
		mustLock(t, e, node, jobID, 1*types.USDC)
	}

	s, err := e.GetStake(node)
	if err != nil {
		t.Fatalf("GetStake: %v", err)
	}

	var sumLocked types.Money
	for _, amt := range s.Locked {
		sumLocked += amt
	}
	if sumLocked != 10*types.USDC {
		t.Fatalf("sum(Locked): got %d, want %d", sumLocked, 10*types.USDC)
	}
	if s.Available != 90*types.USDC {
		t.Fatalf("Available: got %d, want %d", s.Available, 90*types.USDC)
	}

	// 11th lock for 95 USDC must fail (only 90 available).
	err = e.LockForJob(node, "job-X", 95*types.USDC)
	if err == nil {
		t.Fatal("over-budget lock should error, got nil")
	}
	if !errors.Is(err, ledger.ErrInsufficientFunds) {
		t.Fatalf("over-budget lock error: got %v, want errors.Is(err, ErrInsufficientFunds)", err)
	}

	// State unchanged after the failed lock.
	s2, err := e.GetStake(node)
	if err != nil {
		t.Fatalf("GetStake after failed lock: %v", err)
	}
	if s2.Available != 90*types.USDC {
		t.Fatalf("Available after failed lock: got %d, want %d", s2.Available, 90*types.USDC)
	}
	if len(s2.Locked) != 10 {
		t.Fatalf("len(Locked) after failed lock: got %d, want 10", len(s2.Locked))
	}
}

// TestTaxRateGuards verifies UpdateNetworkTaxRate bounds and default.
func TestTaxRateGuards(t *testing.T) {
	t.Run("default rate before any update", func(t *testing.T) {
		e := ledger.New()
		if got, _ := e.NetworkTaxRate(); got != ledger.DefaultNetworkTaxRate {
			t.Fatalf("default NetworkTaxRate: got %v, want %v", got, ledger.DefaultNetworkTaxRate)
		}
	})

	cases := []struct {
		name    string
		rate    float64
		wantErr bool
	}{
		{"zero rate below floor", 0, true},
		{"above ceiling 0.1", 0.1, true},
		{"below floor 0.001", 0.001, true},
		{"above ceiling 0.06", 0.06, true},
		{"floor edge accepted", ledger.NetworkTaxFloor, false},
		{"ceiling edge accepted", ledger.NetworkTaxCeiling, false},
		{"valid 0.01", 0.01, false},
		{"valid 0.025", 0.025, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := ledger.New()
			err := e.UpdateNetworkTaxRate(tc.rate)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("UpdateNetworkTaxRate(%v) should error, got nil", tc.rate)
				}
				if !errors.Is(err, ledger.ErrTaxRateOutOfRange) {
					t.Fatalf("UpdateNetworkTaxRate(%v) error: got %v, want errors.Is(err, ErrTaxRateOutOfRange)", tc.rate, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("UpdateNetworkTaxRate(%v): %v", tc.rate, err)
			}
			if got, _ := e.NetworkTaxRate(); got != tc.rate {
				t.Fatalf("NetworkTaxRate after update: got %v, want %v", got, tc.rate)
			}
		})
	}
}

// TestPayoutFromReserve verifies reserve-funded transfers debit the reserve
// and credit the recipient, and that over-budget payouts error.
func TestPayoutFromReserve(t *testing.T) {
	e := ledger.New()
	const node types.NodeID = "node-A"
	const recipient types.NodeID = "node-R"
	const jobID types.JobID = "job-1"

	// Seed the reserve with 10 USDC via a full slash.
	mustDeposit(t, e, node, 100*types.USDC)
	mustLock(t, e, node, jobID, 10*types.USDC)
	mustRelease(t, e, jobID, 1.0)

	if got, _ := e.InsuranceReserve(); got != 10*types.USDC {
		t.Fatalf("reserve after full slash: got %d, want %d", got, 10*types.USDC)
	}

	// Over-budget payout fails.
	err := e.PayoutFromReserve(recipient, 11*types.USDC, "test")
	if err == nil {
		t.Fatal("PayoutFromReserve(11 USDC) from 10 USDC reserve should error, got nil")
	}
	if !errors.Is(err, ledger.ErrReserveInsufficient) {
		t.Fatalf("PayoutFromReserve over-budget error: got %v, want errors.Is(err, ErrReserveInsufficient)", err)
	}

	// In-budget payout succeeds, debits reserve, credits recipient.
	if err := e.PayoutFromReserve(recipient, 3*types.USDC, "audit_reward"); err != nil {
		t.Fatalf("PayoutFromReserve(3 USDC): %v", err)
	}
	if got, _ := e.InsuranceReserve(); got != 7*types.USDC {
		t.Fatalf("reserve after payout: got %d, want %d", got, 7*types.USDC)
	}
	if got := getAvailable(t, e, recipient); got != 3*types.USDC {
		t.Fatalf("recipient Available: got %d, want %d", got, 3*types.USDC)
	}
}

// TestDustFreeRounding verifies that ReleaseFromJob never loses or invents
// dust: slashed + returned == locked exactly. The fraction 0.3 of 7 rounds
// to 2 (round-half-to-even on 2.1 = 2), so returned = 7 - 2 = 5.
func TestDustFreeRounding(t *testing.T) {
	e := ledger.New()
	const node types.NodeID = "node-A"
	const jobID types.JobID = "job-1"

	// Use raw micro-USDC for precision: deposit 1_000_000, lock 7 micro.
	mustDeposit(t, e, node, types.Money(1_000_000))
	mustLock(t, e, node, jobID, types.Money(7))

	slashed, returned, err := e.ReleaseFromJob(jobID, 0.3)
	if err != nil {
		t.Fatalf("ReleaseFromJob: %v", err)
	}

	const wantSlashed types.Money = 2
	const wantReturned types.Money = 5
	if slashed != wantSlashed {
		t.Fatalf("slashed: got %d, want %d", slashed, wantSlashed)
	}
	if returned != wantReturned {
		t.Fatalf("returned: got %d, want %d", returned, wantReturned)
	}
	if slashed+returned != 7 {
		t.Fatalf("slashed+returned: got %d, want 7 (no dust)", slashed+returned)
	}
}

// TestDepositInvalidAmount verifies that zero and negative deposits are
// rejected with ErrInvalidAmount.
func TestDepositInvalidAmount(t *testing.T) {
	e := ledger.New()
	const node types.NodeID = "node-A"

	for _, amt := range []types.Money{0, -5, -1, types.Money(-1 * types.USDC)} {
		err := e.DepositStakeAs(node, amt)
		if err == nil {
			t.Fatalf("DepositStake(%d) should error, got nil", amt)
		}
		if !errors.Is(err, ledger.ErrInvalidAmount) {
			t.Fatalf("DepositStake(%d) error: got %v, want errors.Is(err, ErrInvalidAmount)", amt, err)
		}
	}

	// Available is still zero.
	if got := getAvailable(t, e, node); got != 0 {
		t.Fatalf("Available after rejected deposits: got %d, want 0", got)
	}
}
