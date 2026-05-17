package ledger_test

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/ledger"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// TestConcurrentLockSameNode pounds LockForJob on a single node from many
// goroutines with unique jobIDs. The lock acquires the engine's write
// mutex, so the contract here is consistency: no double-lock, no lost
// lock, and the Available + Locked accounting reconciles to the starting
// deposit exactly.
//
// Must pass under `go test -race`.
func TestConcurrentLockSameNode(t *testing.T) {
	t.Parallel()
	const (
		goroutines    = 100
		iterations    = 10
		lockAmount    = types.USDC
		startingFunds = 10_000 * types.USDC
	)
	const node = types.NodeID("nodeA")

	eng := ledger.New()
	if err := eng.DepositStakeAs(node, startingFunds); err != nil {
		t.Fatalf("seed deposit: %v", err)
	}

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		g := g
		// Each goroutine gets its own rand source so the global rand
		// lock is never contended (we mostly use the index here, but
		// having an isolated Source matches the brief).
		src := rand.NewSource(int64(g) * 7919)
		_ = rand.New(src)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				jobID := types.JobID(fmt.Sprintf("job-g%d-i%d", g, i))
				if err := eng.LockForJob(node, node, jobID, lockAmount, 0); err != nil {
					t.Errorf("LockForJob(%s): %v", jobID, err)
					return
				}
			}
		}()
	}
	wg.Wait()

	stake, err := eng.GetStake(node)
	if err != nil {
		t.Fatalf("GetStake: %v", err)
	}
	expectedLockedCount := goroutines * iterations
	expectedLockedSum := types.Money(expectedLockedCount) * lockAmount
	expectedAvailable := startingFunds - expectedLockedSum

	if stake.Available != expectedAvailable {
		t.Errorf("Available mismatch: got %d, want %d", stake.Available, expectedAvailable)
	}
	if len(stake.Locked) != expectedLockedCount {
		t.Errorf("Locked count mismatch: got %d, want %d", len(stake.Locked), expectedLockedCount)
	}
	var sum types.Money
	for _, v := range stake.Locked {
		sum += v
	}
	if sum != expectedLockedSum {
		t.Errorf("Locked sum mismatch: got %d, want %d", sum, expectedLockedSum)
	}
}

// TestConcurrentDepositWithdraw interleaves equal counts of Deposit and
// Withdraw on a single node. With a starting balance large enough that no
// withdraw can underflow, the final Available must equal the starting
// balance exactly (operations cancel).
//
// Must pass under `go test -race`.
func TestConcurrentDepositWithdraw(t *testing.T) {
	t.Parallel()
	const (
		goroutines = 100
		opsEach    = 100 // 100 Deposit + 100 Withdraw per goroutine
		opAmount   = types.USDC
		// Floor must be >= goroutines*opsEach*opAmount so we cannot
		// underflow even if all withdraws race to the front of the
		// queue. 100*100*1 = 10_000 USDC ops, 100_000 USDC floor.
		startingFunds = 100_000 * types.USDC
	)
	const node = types.NodeID("nodeA")

	eng := ledger.New()
	if err := eng.DepositStakeAs(node, startingFunds); err != nil {
		t.Fatalf("seed deposit: %v", err)
	}

	var wg sync.WaitGroup
	wg.Add(goroutines)
	var depositErrs, withdrawErrs int64
	for g := 0; g < goroutines; g++ {
		g := g
		go func() {
			defer wg.Done()
			r := rand.New(rand.NewSource(int64(g)*131 + 1))
			// Interleave the two op kinds randomly; total counts of
			// each kind per goroutine are exactly opsEach.
			ops := make([]bool, 0, opsEach*2) // false=deposit, true=withdraw
			for i := 0; i < opsEach; i++ {
				ops = append(ops, false)
				ops = append(ops, true)
			}
			r.Shuffle(len(ops), func(i, j int) { ops[i], ops[j] = ops[j], ops[i] })
			for _, isWithdraw := range ops {
				if isWithdraw {
					if err := eng.WithdrawStakeAs(node, opAmount); err != nil {
						atomic.AddInt64(&withdrawErrs, 1)
						t.Errorf("WithdrawStake: %v", err)
						return
					}
				} else {
					if err := eng.DepositStakeAs(node, opAmount); err != nil {
						atomic.AddInt64(&depositErrs, 1)
						t.Errorf("DepositStake: %v", err)
						return
					}
				}
			}
		}()
	}
	wg.Wait()

	if depositErrs != 0 || withdrawErrs != 0 {
		t.Fatalf("op errors: deposit=%d withdraw=%d", depositErrs, withdrawErrs)
	}

	stake, err := eng.GetStake(node)
	if err != nil {
		t.Fatalf("GetStake: %v", err)
	}
	if stake.Available != startingFunds {
		t.Errorf("final Available: got %d, want %d (delta %d)",
			stake.Available, startingFunds, stake.Available-startingFunds)
	}
	if len(stake.Locked) != 0 {
		t.Errorf("Locked map should be empty, got %d entries", len(stake.Locked))
	}
}

// TestConcurrentSettleAndLockNoDeadlock runs two flavors of full job
// lifecycle in parallel: one set releases with no slash, then settles to
// the worker; another set releases with a full slash to the insurance
// reserve. They share the engine mutex, so this is mostly a deadlock /
// liveness check, plus the global conservation invariant after join.
//
// A 5s context bounds the test — if any goroutine deadlocks the join,
// the test fails with a clear message rather than hanging the suite.
//
// Must pass under `go test -race`.
func TestConcurrentSettleAndLockNoDeadlock(t *testing.T) {
	t.Parallel()
	const (
		settleGoroutines = 50
		slashGoroutines  = 50
		lockAmount       = 100 * types.USDC
		settleValue      = 50 * types.USDC
		startingFunds    = 100_000 * types.USDC
	)
	const (
		worker    = types.NodeID("worker")
		worker2   = types.NodeID("worker2")
		publisher = types.NodeID("publisher")
	)

	// R2's lockForJob 5-arg model: publisher escrows gross at lock time.
	// Fund the publisher with enough to back every settle call upfront.
	publisherFunds := types.Gwei(settleGoroutines * 5 * int(settleValue))

	eng := ledger.New()
	if err := eng.DepositStakeAs(worker, startingFunds); err != nil {
		t.Fatalf("seed deposit worker: %v", err)
	}
	if err := eng.DepositStakeAs(publisher, publisherFunds); err != nil {
		t.Fatalf("seed deposit publisher: %v", err)
	}
	// Brief: "Deposit 0 USDC to worker2" — DepositStake rejects
	// non-positive, so prime the node by depositing a tiny amount and
	// withdrawing it back. The conservation invariant uses
	// totalDeposits-totalWithdraws so this nets to 0.
	if err := eng.DepositStakeAs(worker2, types.USDC); err != nil {
		t.Fatalf("seed deposit worker2: %v", err)
	}
	if err := eng.WithdrawStakeAs(worker2, types.USDC); err != nil {
		t.Fatalf("seed withdraw worker2: %v", err)
	}
	// Net cash injected by the test driver via Deposit/Withdraw.
	netInjected := startingFunds + publisherFunds

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(settleGoroutines + slashGoroutines)

	// Settle path: lock (worker stake + publisher gross), settle. In R2's
	// model settle alone releases the stake AND pays gross-tax to worker;
	// there is no separate Release before Settle. No fresh money enters
	// the system — settleInjections stays 0; the publisher's gross is
	// already in netInjected via the seed deposit.
	var settleInjections int64
	for g := 0; g < settleGoroutines; g++ {
		g := g
		go func() {
			defer wg.Done()
			for i := 0; i < 5; i++ {
				jobID := types.JobID(fmt.Sprintf("settle-g%d-i%d", g, i))
				if err := eng.LockForJob(worker, publisher, jobID, lockAmount, settleValue); err != nil {
					t.Errorf("settle lock %s: %v", jobID, err)
					return
				}
				if _, err := eng.SettleJob(jobID, 0.01); err != nil {
					t.Errorf("settle %s: %v", jobID, err)
					return
				}
			}
		}()
	}

	// Slash path: lock, release with full slash (1.0). Pure internal
	// redistribution (Available -> InsuranceReserve), conservation
	// invariant unaffected.
	for g := 0; g < slashGoroutines; g++ {
		g := g
		go func() {
			defer wg.Done()
			for i := 0; i < 5; i++ {
				jobID := types.JobID(fmt.Sprintf("slash-g%d-i%d", g, i))
				if err := eng.LockForJob(worker, worker, jobID, lockAmount, 0); err != nil {
					t.Errorf("slash lock %s: %v", jobID, err)
					return
				}
				if _, _, err := eng.ReleaseFromJob(jobID, 1.0); err != nil {
					t.Errorf("slash release %s: %v", jobID, err)
					return
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// goroutines all completed
	case <-ctx.Done():
		t.Fatalf("deadlock or hang: goroutines did not complete within 5s (%v)", ctx.Err())
	}

	// Conservation invariant: total system value == net injected.
	s1, _ := eng.GetStake(worker)
	s2, _ := eng.GetStake(worker2)
	var lockedSum types.Money
	for _, v := range s1.Locked {
		lockedSum += v
	}
	for _, v := range s2.Locked {
		lockedSum += v
	}
	reserve, _ := eng.InsuranceReserve()
	total := s1.Available + s2.Available + lockedSum + reserve
	expected := netInjected + types.Money(atomic.LoadInt64(&settleInjections))
	if total != expected {
		t.Errorf("conservation violation: total=%d expected=%d delta=%d "+
			"(worker.Available=%d worker2.Available=%d locked=%d reserve=%d)",
			total, expected, total-expected,
			s1.Available, s2.Available, lockedSum, reserve)
	}
}
