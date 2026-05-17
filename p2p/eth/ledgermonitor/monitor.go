package ledgermonitor

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
)

// Reference: the abigen event structs this monitor consumes (see
// p2p/eth/abigen/ledger.go for the canonical definitions).
//
//	type LedgerStakeDeposited struct {
//	    Node      common.Address
//	    WeiAmount *big.Int
//	    Raw       types.Log
//	}
//	type LedgerStakeWithdrawn struct {
//	    Node      common.Address
//	    WeiAmount *big.Int
//	    Raw       types.Log
//	}
//	type LedgerStakeLocked struct {
//	    JobId     [32]byte
//	    Worker    common.Address
//	    Publisher common.Address
//	    StakeWei  *big.Int
//	    GrossWei  *big.Int
//	    Raw       types.Log
//	}
//	type LedgerJobSettled struct {
//	    JobId         [32]byte
//	    Worker        common.Address
//	    PaidWei       *big.Int
//	    NetworkTaxWei *big.Int
//	    PoolTaxWei    *big.Int
//	    Raw           types.Log
//	}
//	type LedgerJobSlashed struct {
//	    JobId            [32]byte
//	    SlashedStakeWei  *big.Int
//	    SlashFractionBps uint16
//	    Raw              types.Log
//	}

// StakeSnapshot is the per-node observability summary the Monitor builds
// up from StakeDeposited and StakeWithdrawn events. The values are
// running aggregates over events seen since the daemon started — they
// are NOT the authoritative on-chain balance (re-bootstrap or query the
// contract directly for that). Wei amounts are decimal strings to avoid
// JSON float precision loss.
type StakeSnapshot struct {
	// Node is the 0x-prefixed lowercase hex of the node's address.
	Node string `json:"node"`

	// DepositedWei is the cumulative wei deposited by this node since the
	// monitor started, formatted as a decimal string.
	DepositedWei string `json:"deposited_wei"`

	// WithdrawnWei is the cumulative wei withdrawn, decimal string.
	WithdrawnWei string `json:"withdrawn_wei"`

	// LastEventAt is the wall-clock time of the most recent stake event
	// observed for this node.
	LastEventAt time.Time `json:"last_event_at"`

	// LastEventBlock is the block number of the most recent stake event.
	LastEventBlock uint64 `json:"last_event_block"`

	// LastEventTx is the transaction hash of the most recent stake event.
	LastEventTx string `json:"last_event_tx,omitempty"`
}

// JobLifecycle is the per-jobId summary the Monitor builds up from
// StakeLocked, JobSettled, and JobSlashed events. Fields are filled in
// as events arrive.
type JobLifecycle struct {
	// JobID is the bytes32 jobId hex-encoded without the 0x prefix.
	JobID string `json:"job_id"`

	// Locked is set when StakeLocked has been observed for this jobId.
	Locked      bool      `json:"locked"`
	Worker      string    `json:"worker,omitempty"`
	Publisher   string    `json:"publisher,omitempty"`
	StakeWei    string    `json:"stake_wei,omitempty"`
	GrossWei    string    `json:"gross_wei,omitempty"`
	LockedAt    time.Time `json:"locked_at,omitempty"`
	LockedBlock uint64    `json:"locked_block,omitempty"`
	LockedTx    string    `json:"locked_tx,omitempty"`

	// Settled is set when JobSettled has been observed for this jobId.
	Settled       bool      `json:"settled"`
	PaidWei       string    `json:"paid_wei,omitempty"`
	NetworkTaxWei string    `json:"network_tax_wei,omitempty"`
	PoolTaxWei    string    `json:"pool_tax_wei,omitempty"`
	SettledAt     time.Time `json:"settled_at,omitempty"`
	SettledBlock  uint64    `json:"settled_block,omitempty"`
	SettledTx     string    `json:"settled_tx,omitempty"`

	// Slashed is set when JobSlashed has been observed for this jobId.
	Slashed          bool      `json:"slashed"`
	SlashedStakeWei  string    `json:"slashed_stake_wei,omitempty"`
	SlashFractionBps uint16    `json:"slash_fraction_bps,omitempty"`
	SlashedAt        time.Time `json:"slashed_at,omitempty"`
	SlashedBlock     uint64    `json:"slashed_block,omitempty"`
	SlashedTx        string    `json:"slashed_tx,omitempty"`
}

// Snapshot is the aggregate observability view returned to callers that
// want both halves of the Monitor's state in one struct.
type Snapshot struct {
	Stakes []StakeSnapshot `json:"stakes"`
	Jobs   []JobLifecycle  `json:"jobs"`
}

// Monitor subscribes to the Ledger contract's stake and job events and
// exposes observability surfaces: a Prometheus registry, snapshot
// accessors, and helpers consumed by the HTTP handlers in http.go.
//
// Construct via New; call Start once with a ctx; call Stop on shutdown.
// Errors() returns a channel of async subscription errors that the
// caller must drain.
type Monitor struct {
	client *eth.Client

	// Prometheus
	registry         *prometheus.Registry
	stakeDeposited   prometheus.Counter
	stakeWithdrawn   prometheus.Counter
	jobsSettled      prometheus.Counter
	jobsSlashed      prometheus.Counter
	jobsLocked       prometheus.Counter
	secondsSinceLast prometheus.GaugeFunc

	// State
	mu           sync.RWMutex
	stakes       map[string]*StakeSnapshot
	jobs         map[string]*JobLifecycle
	lastEventAt  time.Time
	startedAt    time.Time
	rpcReachable bool
	rpcCheckedAt time.Time

	// Subscription lifecycle
	startMu  sync.Mutex
	started  bool
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	errors   chan error
	stopOnce sync.Once
}

// New constructs a Monitor bound to client. The constructor never
// touches the network; it is safe to call before the chain is up.
func New(client *eth.Client) *Monitor {
	m := &Monitor{
		client:       client,
		registry:     prometheus.NewRegistry(),
		stakes:       make(map[string]*StakeSnapshot),
		jobs:         make(map[string]*JobLifecycle),
		startedAt:    time.Now(),
		rpcReachable: true,
		errors:       make(chan error, 16),
	}
	// Counter values are float64; wei is uint256. We downcast via
	// big.Int -> float64, which silently loses precision above 2^53.
	// v1.0 stakes are well under that boundary (see doc.go).
	m.stakeDeposited = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_ledger_stake_deposited_wei_total",
		Help: "Running sum of wei deposited via Ledger.StakeDeposited events observed since monitor start. Float64 — precision loss above 2^53 wei.",
	})
	m.stakeWithdrawn = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_ledger_stake_withdrawn_wei_total",
		Help: "Running sum of wei withdrawn via Ledger.StakeWithdrawn events observed since monitor start. Float64 — precision loss above 2^53 wei.",
	})
	m.jobsSettled = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_ledger_jobs_settled_total",
		Help: "Count of Ledger.JobSettled events observed.",
	})
	m.jobsSlashed = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_ledger_jobs_slashed_total",
		Help: "Count of Ledger.JobSlashed events observed.",
	})
	m.jobsLocked = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_ledger_jobs_locked_total",
		Help: "Running count of Ledger.StakeLocked events observed (active-locks-created, not currently-active count).",
	})
	m.secondsSinceLast = prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "adamaton_ledger_seconds_since_last_event",
		Help: "Seconds since the most recent Ledger event of any kind; -1 if none seen yet.",
	}, m.secondsSinceLastFn)
	m.registry.MustRegister(
		m.stakeDeposited,
		m.stakeWithdrawn,
		m.jobsSettled,
		m.jobsSlashed,
		m.jobsLocked,
		m.secondsSinceLast,
	)
	return m
}

// Registry exposes the Prometheus registry so callers can hand it to
// promhttp.HandlerFor.
func (m *Monitor) Registry() *prometheus.Registry { return m.registry }

// Errors returns the async error channel. Drain in a goroutine; the
// channel is closed by Stop.
func (m *Monitor) Errors() <-chan error { return m.errors }

// Start subscribes to Ledger.StakeDeposited / StakeWithdrawn /
// StakeLocked / JobSettled / JobSlashed and spawns one consumer
// goroutine per subscription. Returns the first setup error verbatim.
//
// Re-calling Start while already running is a no-op.
func (m *Monitor) Start(ctx context.Context) error {
	m.startMu.Lock()
	defer m.startMu.Unlock()
	if m.started {
		return nil
	}
	if m.client == nil {
		return errors.New("ledgermonitor: nil client")
	}
	ledger, err := m.client.Ledger()
	if err != nil {
		return fmt.Errorf("ledgermonitor: bind ledger: %w", err)
	}

	runCtx, cancel := context.WithCancel(ctx)
	watchOpts := &bind.WatchOpts{Context: runCtx}

	setups := []func() error{
		func() error { return m.subscribeStakeDeposited(runCtx, ledger, watchOpts) },
		func() error { return m.subscribeStakeWithdrawn(runCtx, ledger, watchOpts) },
		func() error { return m.subscribeStakeLocked(runCtx, ledger, watchOpts) },
		func() error { return m.subscribeJobSettled(runCtx, ledger, watchOpts) },
		func() error { return m.subscribeJobSlashed(runCtx, ledger, watchOpts) },
	}
	for _, setup := range setups {
		if err := setup(); err != nil {
			cancel()
			m.wg.Wait()
			return err
		}
	}

	m.cancel = cancel
	m.started = true
	return nil
}

// Stop cancels the subscription context and waits for goroutines to
// drain. Idempotent — calling Stop twice is safe.
func (m *Monitor) Stop() {
	m.stopOnce.Do(func() {
		m.startMu.Lock()
		if m.cancel != nil {
			m.cancel()
		}
		m.startMu.Unlock()
		m.wg.Wait()
		close(m.errors)
	})
}

// Stakes returns a copied snapshot of currently-observed stake summaries.
// Safe to call concurrently with event ingestion.
func (m *Monitor) Stakes() []StakeSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]StakeSnapshot, 0, len(m.stakes))
	for _, s := range m.stakes {
		out = append(out, *s)
	}
	return out
}

// Jobs returns a copied snapshot of currently-observed job lifecycle
// summaries. Safe to call concurrently with event ingestion.
func (m *Monitor) Jobs() []JobLifecycle {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]JobLifecycle, 0, len(m.jobs))
	for _, j := range m.jobs {
		out = append(out, *j)
	}
	return out
}

// Snapshot returns the union of Stakes() and Jobs() in one struct.
func (m *Monitor) Snapshot() Snapshot {
	return Snapshot{Stakes: m.Stakes(), Jobs: m.Jobs()}
}

// SecondsSinceLastEvent returns time since the most recent observed
// Ledger event of any kind, or -1 if none have been seen.
func (m *Monitor) SecondsSinceLastEvent() float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.lastEventAt.IsZero() {
		return -1
	}
	return time.Since(m.lastEventAt).Seconds()
}

// HealthCheck pings the RPC once via eth_blockNumber and caches the
// result for HTTP /health calls. Caller decides cadence; the embedded
// check inside the Monitor's lifecycle is not automatic.
//
// BlockNumber is the cheapest call that actually traverses the network —
// checking only the cached ChainID would mark a long-dead RPC healthy
// because chain ID is resolved once at dial time.
func (m *Monitor) HealthCheck(ctx context.Context) error {
	if m.client == nil {
		return errors.New("ledgermonitor: nil client")
	}
	rpc := m.client.RPC()
	if rpc == nil {
		m.mu.Lock()
		m.rpcReachable = false
		m.rpcCheckedAt = time.Now().UTC()
		m.mu.Unlock()
		return errors.New("ledgermonitor: nil rpc handle")
	}
	if _, err := rpc.BlockNumber(ctx); err != nil {
		m.mu.Lock()
		m.rpcReachable = false
		m.rpcCheckedAt = time.Now().UTC()
		m.mu.Unlock()
		return fmt.Errorf("ledgermonitor: eth_blockNumber: %w", err)
	}
	m.mu.Lock()
	m.rpcReachable = true
	m.rpcCheckedAt = time.Now().UTC()
	m.mu.Unlock()
	return nil
}

func (m *Monitor) subscribeStakeDeposited(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerStakeDeposited, 16)
	sub, err := l.WatchStakeDeposited(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("ledgermonitor: WatchStakeDeposited: %w", err)
	}
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				m.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				m.handleStakeDeposited(ev)
			}
		}
	}()
	return nil
}

func (m *Monitor) subscribeStakeWithdrawn(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerStakeWithdrawn, 16)
	sub, err := l.WatchStakeWithdrawn(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("ledgermonitor: WatchStakeWithdrawn: %w", err)
	}
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				m.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				m.handleStakeWithdrawn(ev)
			}
		}
	}()
	return nil
}

func (m *Monitor) subscribeStakeLocked(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerStakeLocked, 16)
	sub, err := l.WatchStakeLocked(opts, sink, nil, nil, nil)
	if err != nil {
		return fmt.Errorf("ledgermonitor: WatchStakeLocked: %w", err)
	}
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				m.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				m.handleStakeLocked(ev)
			}
		}
	}()
	return nil
}

func (m *Monitor) subscribeJobSettled(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerJobSettled, 16)
	sub, err := l.WatchJobSettled(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("ledgermonitor: WatchJobSettled: %w", err)
	}
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				m.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				m.handleJobSettled(ev)
			}
		}
	}()
	return nil
}

func (m *Monitor) subscribeJobSlashed(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerJobSlashed, 16)
	sub, err := l.WatchJobSlashed(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("ledgermonitor: WatchJobSlashed: %w", err)
	}
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				m.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				m.handleJobSlashed(ev)
			}
		}
	}()
	return nil
}

func (m *Monitor) handleStakeDeposited(ev *abigen.LedgerStakeDeposited) {
	node := strings.ToLower(ev.Node.Hex())
	now := time.Now().UTC()
	amt := safeBig(ev.WeiAmount)

	m.mu.Lock()
	s, ok := m.stakes[node]
	if !ok {
		s = &StakeSnapshot{
			Node:         node,
			DepositedWei: "0",
			WithdrawnWei: "0",
		}
		m.stakes[node] = s
	}
	s.DepositedWei = addDecimal(s.DepositedWei, amt)
	s.LastEventAt = now
	s.LastEventBlock = ev.Raw.BlockNumber
	s.LastEventTx = ev.Raw.TxHash.Hex()
	m.lastEventAt = now
	m.mu.Unlock()

	m.stakeDeposited.Add(weiToFloat(amt))
}

func (m *Monitor) handleStakeWithdrawn(ev *abigen.LedgerStakeWithdrawn) {
	node := strings.ToLower(ev.Node.Hex())
	now := time.Now().UTC()
	amt := safeBig(ev.WeiAmount)

	m.mu.Lock()
	s, ok := m.stakes[node]
	if !ok {
		s = &StakeSnapshot{
			Node:         node,
			DepositedWei: "0",
			WithdrawnWei: "0",
		}
		m.stakes[node] = s
	}
	s.WithdrawnWei = addDecimal(s.WithdrawnWei, amt)
	s.LastEventAt = now
	s.LastEventBlock = ev.Raw.BlockNumber
	s.LastEventTx = ev.Raw.TxHash.Hex()
	m.lastEventAt = now
	m.mu.Unlock()

	m.stakeWithdrawn.Add(weiToFloat(amt))
}

func (m *Monitor) handleStakeLocked(ev *abigen.LedgerStakeLocked) {
	jobID := hex.EncodeToString(ev.JobId[:])
	now := time.Now().UTC()

	m.mu.Lock()
	j, ok := m.jobs[jobID]
	if !ok {
		j = &JobLifecycle{JobID: jobID}
		m.jobs[jobID] = j
	}
	j.Locked = true
	j.Worker = strings.ToLower(ev.Worker.Hex())
	j.Publisher = strings.ToLower(ev.Publisher.Hex())
	j.StakeWei = safeBig(ev.StakeWei).String()
	j.GrossWei = safeBig(ev.GrossWei).String()
	j.LockedAt = now
	j.LockedBlock = ev.Raw.BlockNumber
	j.LockedTx = ev.Raw.TxHash.Hex()
	m.lastEventAt = now
	m.mu.Unlock()

	m.jobsLocked.Inc()
}

func (m *Monitor) handleJobSettled(ev *abigen.LedgerJobSettled) {
	jobID := hex.EncodeToString(ev.JobId[:])
	now := time.Now().UTC()

	m.mu.Lock()
	j, ok := m.jobs[jobID]
	if !ok {
		j = &JobLifecycle{JobID: jobID}
		m.jobs[jobID] = j
	}
	j.Settled = true
	// Worker comes through JobSettled as well; backfill it in case
	// StakeLocked was missed for this jobId.
	j.Worker = strings.ToLower(ev.Worker.Hex())
	j.PaidWei = safeBig(ev.PaidWei).String()
	j.NetworkTaxWei = safeBig(ev.NetworkTaxWei).String()
	j.PoolTaxWei = safeBig(ev.PoolTaxWei).String()
	j.SettledAt = now
	j.SettledBlock = ev.Raw.BlockNumber
	j.SettledTx = ev.Raw.TxHash.Hex()
	m.lastEventAt = now
	m.mu.Unlock()

	m.jobsSettled.Inc()
}

func (m *Monitor) handleJobSlashed(ev *abigen.LedgerJobSlashed) {
	jobID := hex.EncodeToString(ev.JobId[:])
	now := time.Now().UTC()

	m.mu.Lock()
	j, ok := m.jobs[jobID]
	if !ok {
		j = &JobLifecycle{JobID: jobID}
		m.jobs[jobID] = j
	}
	j.Slashed = true
	j.SlashedStakeWei = safeBig(ev.SlashedStakeWei).String()
	j.SlashFractionBps = ev.SlashFractionBps
	j.SlashedAt = now
	j.SlashedBlock = ev.Raw.BlockNumber
	j.SlashedTx = ev.Raw.TxHash.Hex()
	m.lastEventAt = now
	m.mu.Unlock()

	m.jobsSlashed.Inc()
}

func (m *Monitor) secondsSinceLastFn() float64 { return m.SecondsSinceLastEvent() }

func (m *Monitor) emitErr(err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	select {
	case m.errors <- err:
	default:
	}
}

// safeBig returns x or new(big.Int) if x is nil, so downstream
// arithmetic never panics on a malformed event payload.
func safeBig(x *big.Int) *big.Int {
	if x == nil {
		return new(big.Int)
	}
	return x
}

// addDecimal parses cur as a decimal big.Int, adds delta, and returns
// the decimal string. Returns delta.String() if cur is unparseable
// (which shouldn't happen — we initialize all entries to "0").
func addDecimal(cur string, delta *big.Int) string {
	c, ok := new(big.Int).SetString(cur, 10)
	if !ok {
		return delta.String()
	}
	return new(big.Int).Add(c, delta).String()
}

// weiToFloat downcasts wei to float64 for Prometheus counters. Loses
// precision above 2^53 wei; see doc.go for the rationale.
func weiToFloat(w *big.Int) float64 {
	if w == nil {
		return 0
	}
	f, _ := new(big.Float).SetInt(w).Float64()
	return f
}
