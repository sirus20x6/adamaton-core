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
//
// v1.0 tightening: methods that the on-chain contract attributes to
// msg.sender (DepositStake, WithdrawStake) no longer take a `node` arg.
// The engine resolves them against its bound Identity. Tests that need
// to seed many nodes from one engine instance should use the test-only
// DepositStakeAs / WithdrawStakeAs helpers.
//
// v1.0 lockForJob 5-arg: LockForJob escrows BOTH the worker's stake AND
// the publisher's gross payment in a single lockRecord. SettleJob and
// ReleaseFromJob are mutually exclusive — each consumes the lock; never
// both for the same jobID. On slash, publisher gross is refunded in full.
type LedgerEngine struct {
	mu sync.RWMutex

	identity         types.NodeID
	stakes           map[types.NodeID]*stakeRecord
	locks            map[types.JobID]*lockRecord
	insuranceReserve types.Money
	networkTaxRate   float64
	journal          []JournalEntry
}

// lockRecord stores both legs of an in-flight job. Worker's stake and
// publisher's gross are debited at LockForJob and held until consumed by
// SettleJob (clean path) or ReleaseFromJob (slash path).
type lockRecord struct {
	Worker    types.NodeID
	Publisher types.NodeID
	Stake     types.Money
	Gross     types.Money
}

// Compile-time assertion that LedgerEngine satisfies the frozen interface.
var _ iface.LedgerEngine = (*LedgerEngine)(nil)

// ErrIdentityUnbound is returned by methods that operate on the engine's
// bound Identity when no identity has been set. Tests should call
// SetIdentity, or use the *As helpers that take an explicit node.
var ErrIdentityUnbound = errors.New("ledger engine identity not bound; call SetIdentity or use *As helpers")

// New returns a ready LedgerEngine with default tax rate and empty state.
func New() *LedgerEngine {
	return &LedgerEngine{
		stakes:         make(map[types.NodeID]*stakeRecord),
		locks:          make(map[types.JobID]*lockRecord),
		networkTaxRate: DefaultNetworkTaxRate,
	}
}

// SetIdentity binds the engine to a node. DepositStake / WithdrawStake
// (the iface methods the on-chain contract attributes to msg.sender)
// resolve against this identity.
func (e *LedgerEngine) SetIdentity(node types.NodeID) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.identity = node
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

// DepositStake credits the engine's bound identity. Errors if no identity
// is bound — use SetIdentity first or call DepositStakeAs directly.
func (e *LedgerEngine) DepositStake(amount types.Gwei) error {
	e.mu.RLock()
	id := e.identity
	e.mu.RUnlock()
	if id == "" {
		return ErrIdentityUnbound
	}
	return e.DepositStakeAs(id, amount)
}

// DepositStakeAs credits a specific node. Test-only helper for fixtures
// that seed multiple identities from one engine instance; not part of
// the iface.
func (e *LedgerEngine) DepositStakeAs(node types.NodeID, amount types.Gwei) error {
	if amount <= 0 {
		return fmt.Errorf("deposit stake for %s: %w", node, ErrInvalidAmount)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	r := e.getOrCreate(node)
	r.available += amount
	return nil
}

// WithdrawStake debits the engine's bound identity. Errors if no identity
// is bound — use SetIdentity first or call WithdrawStakeAs directly.
func (e *LedgerEngine) WithdrawStake(amount types.Gwei) error {
	e.mu.RLock()
	id := e.identity
	e.mu.RUnlock()
	if id == "" {
		return ErrIdentityUnbound
	}
	return e.WithdrawStakeAs(id, amount)
}

// WithdrawStakeAs debits a specific node. Test-only helper; not part of
// the iface.
func (e *LedgerEngine) WithdrawStakeAs(node types.NodeID, amount types.Gwei) error {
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

// LockForJob escrows both legs of the trade: worker's stake from
// worker.available, publisher's gross from publisher.available. SettleJob
// and ReleaseFromJob are mutually exclusive consumers of the lock record.
// A jobID may only be locked once across the entire engine.
func (e *LedgerEngine) LockForJob(worker, publisher types.NodeID, jobID types.JobID, stake, gross types.Gwei) error {
	if stake < 0 || gross < 0 {
		return fmt.Errorf("lock for job %s: %w", jobID, ErrInvalidAmount)
	}
	if stake == 0 && gross == 0 {
		return fmt.Errorf("lock for job %s: %w", jobID, ErrInvalidAmount)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, already := e.locks[jobID]; already {
		return fmt.Errorf("lock for job %s: %w", jobID, ErrJobAlreadyLocked)
	}
	wr := e.getOrCreate(worker)
	if stake > 0 && wr.available < stake {
		return fmt.Errorf("lock for job %s on worker %s: %w", jobID, worker, ErrInsufficientFunds)
	}
	pr := e.getOrCreate(publisher)
	if gross > 0 && pr.available < gross {
		return fmt.Errorf("lock for job %s on publisher %s: %w", jobID, publisher, ErrInsufficientFunds)
	}
	wr.available -= stake
	pr.available -= gross
	wr.locked[jobID] = stake
	if publisher != worker && gross > 0 {
		pr.locked[jobID] = gross
	}
	e.locks[jobID] = &lockRecord{Worker: worker, Publisher: publisher, Stake: stake, Gross: gross}
	return nil
}

// ReleaseFromJob is the slash-path consumer of the lock record. Slashes
// the worker's stake by slashFraction (rest returns to worker.available)
// and refunds the publisher's gross in full. Mutually exclusive with
// SettleJob for the same jobID.
func (e *LedgerEngine) ReleaseFromJob(jobID types.JobID, slashFraction float64) (slashed, returned types.Gwei, err error) {
	if math.IsNaN(slashFraction) || slashFraction < 0 || slashFraction > 1 {
		return 0, 0, fmt.Errorf("release from job %s: %w", jobID, ErrInvalidAmount)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	lk, ok := e.locks[jobID]
	if !ok {
		return 0, 0, fmt.Errorf("release from job %s: %w", jobID, ErrJobNotFound)
	}
	slashed = types.Money(math.Round(float64(lk.Stake) * slashFraction))
	if slashed > lk.Stake {
		slashed = lk.Stake
	}
	returned = lk.Stake - slashed
	e.insuranceReserve += slashed
	if wr, ok := e.stakes[lk.Worker]; ok {
		wr.available += returned
		delete(wr.locked, jobID)
	}
	if pr, ok := e.stakes[lk.Publisher]; ok && lk.Gross > 0 {
		pr.available += lk.Gross
		if lk.Publisher != lk.Worker {
			delete(pr.locked, jobID)
		}
	}
	delete(e.locks, jobID)
	return slashed, returned, nil
}

// SettleJob is the clean-path consumer of the lock record. Reads worker,
// publisher, stake, gross from the lock; deducts network + pool taxes
// from gross, pays the remainder to the worker, releases the worker's
// stake. Mutually exclusive with ReleaseFromJob for the same jobID.
func (e *LedgerEngine) SettleJob(jobID types.JobID, poolTaxRate float64) (types.Gwei, error) {
	if poolTaxRate < 0 || math.IsNaN(poolTaxRate) {
		return 0, fmt.Errorf("settle job %s: %w", jobID, ErrTaxRateOutOfRange)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	lk, ok := e.locks[jobID]
	if !ok {
		return 0, fmt.Errorf("settle job %s: %w", jobID, ErrJobNotFound)
	}
	if lk.Gross <= 0 {
		return 0, fmt.Errorf("settle job %s: %w", jobID, ErrInvalidAmount)
	}
	netRate := e.networkTaxRate
	if netRate+poolTaxRate > MaxCombinedTaxRate {
		return 0, fmt.Errorf("settle job %s: %w", jobID, ErrTaxRatesTooHigh)
	}
	networkTax := types.Money(math.Round(float64(lk.Gross) * netRate))
	poolTax := types.Money(math.Round(float64(lk.Gross) * poolTaxRate))
	paid := lk.Gross - networkTax - poolTax
	if paid <= 0 {
		return 0, fmt.Errorf("settle job %s: %w", jobID, ErrTaxRatesTooHigh)
	}
	wr := e.getOrCreate(lk.Worker)
	wr.available += paid + lk.Stake // settle releases the stake AND pays gross-tax
	delete(wr.locked, jobID)
	if lk.Publisher != lk.Worker {
		if pr, ok := e.stakes[lk.Publisher]; ok {
			delete(pr.locked, jobID)
		}
	}
	// v0 collapses pool tax into the network reserve. v1+ will route pool
	// tax to the pool operator.
	e.insuranceReserve += networkTax + poolTax
	e.appendEntry(JournalEntry{
		JobID:      jobID,
		Worker:     lk.Worker,
		Value:      lk.Gross,
		NetworkTax: networkTax,
		PoolTax:    poolTax,
		Paid:       paid,
		At:         time.Now(),
	})
	delete(e.locks, jobID)
	return paid, nil
}

// NetworkTaxRate returns the current network tax rate. The error return
// is always nil for the in-memory engine; it exists to satisfy the v1.0
// iface, which widened the signature so the on-chain adapter can
// propagate RPC failures rather than silently degrade to 0.
func (e *LedgerEngine) NetworkTaxRate() (float64, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.networkTaxRate, nil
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

// InsuranceReserve returns the current reserve balance. The error return
// is always nil for the in-memory engine; it exists to satisfy the v1.0
// iface (see NetworkTaxRate for the same rationale).
func (e *LedgerEngine) InsuranceReserve() (types.Gwei, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.insuranceReserve, nil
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

// CommitStealth is a no-op for the in-memory ledger — there's no
// on-chain settle path to dispatch through, and the existing
// orchestrator unit tests aren't testing stealth-routing behaviour
// against this implementation (that's the eth-backed e2e harness's
// job). Returning nil keeps the interface satisfied without
// growing in-memory state for a v1.0-era surface.
func (e *LedgerEngine) CommitStealth(jobID types.JobID, stealthAddress []byte, schemeID uint8, ephemeralPubKey, metadata []byte) error {
	return nil
}
