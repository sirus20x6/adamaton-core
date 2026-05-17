package ledger

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// Network tax rate bounds. The engine enforces only the bounds; the
// orchestrator (or a separate controller) drives the rate.
const (
	NetworkTaxFloor       = 0.005
	NetworkTaxCeiling     = 0.05
	DefaultNetworkTaxRate = 0.01
)

// MaxCombinedTaxRate caps networkTax + poolTax at settlement, defending
// against caller mistakes that would push paid <= 0.
const MaxCombinedTaxRate = 0.5

// Sentinel errors. Methods wrap these with context via fmt.Errorf("%w");
// callers should use errors.Is for matching.
var (
	ErrInsufficientFunds        = errors.New("insufficient funds")
	ErrJobNotFound              = errors.New("job not found")
	ErrJobAlreadyLocked         = errors.New("job already locked")
	ErrLockedFundsBlockWithdraw = errors.New("locked funds block withdraw")
	ErrInvalidAmount            = errors.New("invalid amount")
	ErrTaxRateOutOfRange        = errors.New("tax rate out of range")
	ErrTaxRatesTooHigh          = errors.New("tax rates too high")
	ErrJobStillLocked           = errors.New("job still locked")
	ErrReserveInsufficient      = errors.New("insurance reserve insufficient")
)

// LedgerEngine is the in-memory v0 implementation of iface.LedgerEngine.
// All methods are safe for concurrent use.
type LedgerEngine struct {
	mu sync.RWMutex

	stakes           map[types.NodeID]*stakeRecord
	jobOwners        map[types.JobID]types.NodeID // which node holds each locked job
	insuranceReserve types.Money
	networkTaxRate   float64
	journal          []JournalEntry
}

// Compile-time assertion that LedgerEngine satisfies the frozen interface.
var _ iface.LedgerEngine = (*LedgerEngine)(nil)

// New returns a ready LedgerEngine with default tax rate and empty state.
func New() *LedgerEngine {
	return &LedgerEngine{
		stakes:         make(map[types.NodeID]*stakeRecord),
		jobOwners:      make(map[types.JobID]types.NodeID),
		networkTaxRate: DefaultNetworkTaxRate,
	}
}

// getOrCreate returns the stake record for node, creating one on demand.
// Caller must hold the write lock.
func (e *LedgerEngine) getOrCreate(node types.NodeID) *stakeRecord {
	r, ok := e.stakes[node]
	if !ok {
		r = newStakeRecord()
		e.stakes[node] = r
	}
	return r
}

// DepositStake increments the node's Available balance.
func (e *LedgerEngine) DepositStake(node types.NodeID, amount types.Money) error {
	if amount <= 0 {
		return fmt.Errorf("deposit stake for %s: %w", node, ErrInvalidAmount)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	r := e.getOrCreate(node)
	r.available += amount
	return nil
}

// WithdrawStake decrements Available. Rejects withdrawal if any job is
// currently locked for the node — locked capital must clear before exit.
func (e *LedgerEngine) WithdrawStake(node types.NodeID, amount types.Money) error {
	if amount <= 0 {
		return fmt.Errorf("withdraw stake for %s: %w", node, ErrInvalidAmount)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	r, ok := e.stakes[node]
	if !ok {
		return fmt.Errorf("withdraw stake for %s: %w", node, ErrInsufficientFunds)
	}
	if len(r.locked) > 0 {
		return fmt.Errorf("withdraw stake for %s: %w", node, ErrLockedFundsBlockWithdraw)
	}
	if r.available < amount {
		return fmt.Errorf("withdraw stake for %s: %w", node, ErrInsufficientFunds)
	}
	r.available -= amount
	return nil
}

// GetStake returns a deep copy of the node's stake. An unknown node returns
// a zero-value Stake (Available 0, empty Locked) — not an error — so the
// orchestrator can probe without first depositing.
func (e *LedgerEngine) GetStake(node types.NodeID) (types.Stake, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	r, ok := e.stakes[node]
	if !ok {
		return types.Stake{NodeID: node, Locked: map[types.JobID]types.Money{}}, nil
	}
	return r.snapshot(node), nil
}

// LockForJob moves amount from the node's Available into Locked[jobID].
// A jobID may only be locked once across the entire engine.
func (e *LedgerEngine) LockForJob(node types.NodeID, jobID types.JobID, amount types.Money) error {
	if amount <= 0 {
		return fmt.Errorf("lock for job %s: %w", jobID, ErrInvalidAmount)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, already := e.jobOwners[jobID]; already {
		return fmt.Errorf("lock for job %s: %w", jobID, ErrJobAlreadyLocked)
	}
	r := e.getOrCreate(node)
	if r.available < amount {
		return fmt.Errorf("lock for job %s on %s: %w", jobID, node, ErrInsufficientFunds)
	}
	r.available -= amount
	r.locked[jobID] = amount
	e.jobOwners[jobID] = node
	return nil
}

// ReleaseFromJob splits the locked amount between the insurance reserve
// (slashed) and the node's Available (returned). The two portions sum to
// the original locked amount exactly: we round one and derive the other by
// subtraction so no dust is lost.
func (e *LedgerEngine) ReleaseFromJob(jobID types.JobID, slashFraction float64) (slashed, returned types.Money, err error) {
	if math.IsNaN(slashFraction) || slashFraction < 0 || slashFraction > 1 {
		return 0, 0, fmt.Errorf("release from job %s: %w", jobID, ErrInvalidAmount)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	node, ok := e.jobOwners[jobID]
	if !ok {
		return 0, 0, fmt.Errorf("release from job %s: %w", jobID, ErrJobNotFound)
	}
	r := e.stakes[node]
	locked, ok := r.locked[jobID]
	if !ok {
		// jobOwners and locked map disagree — internal invariant violation.
		return 0, 0, fmt.Errorf("release from job %s: %w", jobID, ErrJobNotFound)
	}
	slashed = types.Money(math.Round(float64(locked) * slashFraction))
	returned = locked - slashed
	e.insuranceReserve += slashed
	r.available += returned
	delete(r.locked, jobID)
	delete(e.jobOwners, jobID)
	return slashed, returned, nil
}

// SettleJob distributes job value to the worker after the lock has been
// released. The orchestrator MUST call ReleaseFromJob first; SettleJob
// errors if the job is still locked.
func (e *LedgerEngine) SettleJob(jobID types.JobID, worker types.NodeID, value types.Money, networkTaxRate, poolTaxRate float64) (types.Money, error) {
	if value <= 0 {
		return 0, fmt.Errorf("settle job %s: %w", jobID, ErrInvalidAmount)
	}
	if networkTaxRate < 0 || poolTaxRate < 0 || math.IsNaN(networkTaxRate) || math.IsNaN(poolTaxRate) {
		return 0, fmt.Errorf("settle job %s: %w", jobID, ErrTaxRateOutOfRange)
	}
	if networkTaxRate+poolTaxRate > MaxCombinedTaxRate {
		return 0, fmt.Errorf("settle job %s: %w", jobID, ErrTaxRatesTooHigh)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, stillLocked := e.jobOwners[jobID]; stillLocked {
		return 0, fmt.Errorf("settle job %s: %w", jobID, ErrJobStillLocked)
	}
	networkTax := types.Money(math.Round(float64(value) * networkTaxRate))
	poolTax := types.Money(math.Round(float64(value) * poolTaxRate))
	paid := value - networkTax - poolTax
	if paid <= 0 {
		return 0, fmt.Errorf("settle job %s: %w", jobID, ErrTaxRatesTooHigh)
	}
	r := e.getOrCreate(worker)
	r.available += paid
	// v0 collapses pool tax into the network reserve. v1+ will route pool
	// tax to the pool operator.
	e.insuranceReserve += networkTax + poolTax
	e.appendEntry(JournalEntry{
		JobID:      jobID,
		Worker:     worker,
		Value:      value,
		NetworkTax: networkTax,
		PoolTax:    poolTax,
		Paid:       paid,
		At:         time.Now(),
	})
	return paid, nil
}

// NetworkTaxRate returns the current network tax rate.
func (e *LedgerEngine) NetworkTaxRate() float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.networkTaxRate
}

// UpdateNetworkTaxRate sets the network tax rate. Errors if newRate is
// outside [NetworkTaxFloor, NetworkTaxCeiling].
func (e *LedgerEngine) UpdateNetworkTaxRate(newRate float64) error {
	if math.IsNaN(newRate) || newRate < NetworkTaxFloor || newRate > NetworkTaxCeiling {
		return fmt.Errorf("update network tax rate to %v: %w", newRate, ErrTaxRateOutOfRange)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.networkTaxRate = newRate
	return nil
}

// InsuranceReserve returns the current reserve balance.
func (e *LedgerEngine) InsuranceReserve() types.Money {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.insuranceReserve
}

// PayoutFromReserve transfers amount from the insurance reserve to the
// recipient's Available balance and records a journal entry with reason.
func (e *LedgerEngine) PayoutFromReserve(to types.NodeID, amount types.Money, reason string) error {
	if amount <= 0 {
		return fmt.Errorf("payout from reserve to %s: %w", to, ErrInvalidAmount)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.insuranceReserve < amount {
		return fmt.Errorf("payout from reserve to %s: %w", to, ErrReserveInsufficient)
	}
	e.insuranceReserve -= amount
	r := e.getOrCreate(to)
	r.available += amount
	e.appendEntry(JournalEntry{
		Worker: to,
		Paid:   amount,
		Reason: reason,
		At:     time.Now(),
	})
	return nil
}
