package ledger_test

import (
	"errors"
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/ledger"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// TestPropertyConservation runs random sequences of Deposit / Withdraw /
// LockForJob / ReleaseFromJob / PayoutFromReserve and asserts the global
// conservation invariant after every operation:
//
//	sum(node.Available) + sum(node.Locked) + InsuranceReserve()
//	  ==
//	totalDeposited - totalWithdrawn
//
// We intentionally skip SettleJob from the random op mix. SettleJob in the
// v0 implementation credits the worker and reserve without debiting any
// caller — its `value` parameter represents the publisher's payment, which
// in v0 is not modeled inside the engine. Including it here would require
// counting every successful settle as an implicit external deposit. The
// remaining five ops (Deposit, Withdraw, Lock, Release, PayoutFromReserve)
// are either external (Deposit, Withdraw) or pure internal redistributions
// (Lock <-> Available, Release Available <-> Reserve, Payout
// Reserve -> Available); these trivially preserve the invariant and the
// test still exercises the dust-free rounding in ReleaseFromJob plus the
// locking guard on WithdrawStake.
func TestPropertyConservation(t *testing.T) {
	seed := time.Now().UnixNano()
	t.Logf("seed=%d", seed)

	iterations := 1000
	opsPerIter := 50
	if testing.Short() {
		iterations = 50
	}

	rng := rand.New(rand.NewSource(seed))

	nodes := []types.NodeID{"nodeA", "nodeB", "nodeC", "nodeD", "nodeE"}

	for iter := 0; iter < iterations; iter++ {
		runConservationIteration(t, rng, iter, opsPerIter, nodes)
		if t.Failed() {
			return
		}
	}
}

// runConservationIteration runs one full sequence with a fresh engine.
// Split out so a panic inside a single iteration can be recovered without
// killing the whole property test.
func runConservationIteration(t *testing.T, rng *rand.Rand, iter, opsPerIter int, nodes []types.NodeID) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("iter %d: panic during random ops: %v", iter, r)
		}
	}()

	eng := ledger.New()

	// Pre-seed each node so locks and withdraws have headroom.
	const preSeed = 1_000_000 * types.USDC
	var totalDeposited types.Money
	var totalWithdrawn types.Money
	for _, n := range nodes {
		if err := eng.DepositStakeAs(n, preSeed); err != nil {
			t.Fatalf("iter %d: pre-seed deposit for %s: %v", iter, n, err)
		}
		totalDeposited += preSeed
	}

	// jobMap tracks currently-locked jobs we created during this
	// iteration so we can target Release at a real job.
	type pendingJob struct {
		jobID  types.JobID
		node   types.NodeID
		amount types.Money
	}
	var pending []pendingJob

	pickPending := func() (pendingJob, int, bool) {
		if len(pending) == 0 {
			return pendingJob{}, -1, false
		}
		idx := rng.Intn(len(pending))
		return pending[idx], idx, true
	}
	removePending := func(idx int) {
		pending[idx] = pending[len(pending)-1]
		pending = pending[:len(pending)-1]
	}

	randNode := func() types.NodeID { return nodes[rng.Intn(len(nodes))] }
	// 1..1000 USDC, in whole USDC units.
	randAmount := func() types.Money {
		return types.Money(rng.Intn(1000)+1) * types.USDC
	}

	for step := 0; step < opsPerIter; step++ {
		op := rng.Intn(5)
		var opName string

		switch op {
		case 0: // Deposit
			opName = "Deposit"
			n := randNode()
			amt := randAmount()
			if err := eng.DepositStakeAs(n, amt); err != nil {
				t.Errorf("iter %d step %d %s(%s, %d): unexpected err %v",
					iter, step, opName, n, amt, err)
				return
			}
			totalDeposited += amt

		case 1: // Withdraw
			opName = "Withdraw"
			n := randNode()
			amt := randAmount()
			err := eng.WithdrawStakeAs(n, amt)
			switch {
			case err == nil:
				totalWithdrawn += amt
			case errors.Is(err, ledger.ErrInsufficientFunds),
				errors.Is(err, ledger.ErrLockedFundsBlockWithdraw):
				// Expected rejection paths — don't count toward
				// totalWithdrawn.
			default:
				t.Errorf("iter %d step %d %s(%s, %d): unexpected err %v",
					iter, step, opName, n, amt, err)
				return
			}

		case 2: // LockForJob
			opName = "LockForJob"
			n := randNode()
			amt := randAmount()
			jobID := types.JobID(fmt.Sprintf("iter%d-step%d", iter, step))
			err := eng.LockForJob(n, n, jobID, amt, 0)
			switch {
			case err == nil:
				pending = append(pending, pendingJob{jobID, n, amt})
			case errors.Is(err, ledger.ErrInsufficientFunds):
				// Available too low; fine.
			default:
				t.Errorf("iter %d step %d %s(%s, %s, %d): unexpected err %v",
					iter, step, opName, n, jobID, amt, err)
				return
			}

		case 3: // ReleaseFromJob
			opName = "ReleaseFromJob"
			pj, idx, ok := pickPending()
			if !ok {
				continue
			}
			slash := rng.Float64() // 0..1
			_, _, err := eng.ReleaseFromJob(pj.jobID, slash)
			if err != nil {
				t.Errorf("iter %d step %d %s(%s, %v): unexpected err %v",
					iter, step, opName, pj.jobID, slash, err)
				return
			}
			removePending(idx)

		case 4: // PayoutFromReserve
			opName = "PayoutFromReserve"
			reserve, _ := eng.InsuranceReserve()
			if reserve <= 0 {
				continue
			}
			n := randNode()
			// 1..min(reserve, 1000 USDC).
			cap := reserve
			if cap > 1000*types.USDC {
				cap = 1000 * types.USDC
			}
			amt := types.Money(rng.Int63n(int64(cap))) + 1
			err := eng.PayoutFromReserve(n, amt, "property-test")
			if err != nil {
				if errors.Is(err, ledger.ErrReserveInsufficient) {
					// Possible if reserve changed between read
					// and call (shouldn't here, single goroutine,
					// but harmless).
					continue
				}
				t.Errorf("iter %d step %d %s(%s, %d): unexpected err %v",
					iter, step, opName, n, amt, err)
				return
			}
		}

		// Per-step conservation check.
		lhs := totalSystemValue(t, eng, nodes)
		rhs := totalDeposited - totalWithdrawn
		if lhs != rhs {
			t.Errorf("iter %d step %d after %s: conservation violation lhs=%d rhs=%d delta=%d totalDeposited=%d totalWithdrawn=%d",
				iter, step, opName, lhs, rhs, lhs-rhs, totalDeposited, totalWithdrawn)
			return
		}
	}
}

// totalSystemValue computes sum(Available) + sum(Locked) + InsuranceReserve
// across all known nodes.
func totalSystemValue(t *testing.T, eng *ledger.LedgerEngine, nodes []types.NodeID) types.Money {
	t.Helper()
	var total types.Money
	for _, n := range nodes {
		s, err := eng.GetStake(n)
		if err != nil {
			t.Fatalf("GetStake(%s): %v", n, err)
		}
		total += s.Available
		for _, v := range s.Locked {
			total += v
		}
	}
	// PayoutFromReserve can target the same nodes; reserve is global.
	reserve, _ := eng.InsuranceReserve()
	total += reserve
	return total
}
