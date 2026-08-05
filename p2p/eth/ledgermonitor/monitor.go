package ledgermonitor

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
	"github.com/sirus20x6/adamaton-core/p2p/eth/eventindexer"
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
//
// Lifecycle, RPC health-check, and subscription goroutine plumbing are
// delegated to eventindexer.Base; this Monitor owns only the domain
// state (per-node stake aggregates, per-jobId lifecycle entries) and
// the Ledger-specific Prometheus counters.
type Monitor struct {
	base *eventindexer.Base

	// Prometheus — domain counters only. The base owns the "seconds
	// since last event" gauge and the registry itself.
	stakeDeposited prometheus.Counter
	stakeWithdrawn prometheus.Counter
	jobsSettled    prometheus.Counter
	jobsSlashed    prometheus.Counter
	jobsLocked     prometheus.Counter

	// State
	mu     sync.RWMutex
	stakes map[string]*StakeSnapshot
	jobs   map[string]*JobLifecycle
}

// New constructs a Monitor bound to client. The constructor never
// touches the network; it is safe to call before the chain is up.
func New(client *eth.Client) *Monitor {
	m := &Monitor{
		base: eventindexer.NewBase(eventindexer.Config{
			Client:                     client,
			Namespace:                  "ledgermonitor",
			SecondsSinceLastMetricName: "adamaton_ledger_seconds_since_last_event",
			SecondsSinceLastMetricHelp: "Seconds since the most recent Ledger event of any kind; -1 if none seen yet.",
			RPCReachableMetricName:     "adamaton_ledger_rpc_reachable",
			RPCReachableMetricHelp:     "1 if the most recent HealthCheck reached the RPC, 0 otherwise.",
		}),
		stakes: make(map[string]*StakeSnapshot),
		jobs:   make(map[string]*JobLifecycle),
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
	m.base.Registry().MustRegister(
		m.stakeDeposited,
		m.stakeWithdrawn,
		m.jobsSettled,
		m.jobsSlashed,
		m.jobsLocked,
	)
	return m
}

// Registry exposes the Prometheus registry so callers can hand it to
// promhttp.HandlerFor.
func (m *Monitor) Registry() *prometheus.Registry { return m.base.Registry() }

// Errors returns the async error channel. Drain in a goroutine; the
// channel is closed by Stop.
func (m *Monitor) Errors() <-chan error { return m.base.Errors() }

// Start subscribes to Ledger.StakeDeposited / StakeWithdrawn /
// StakeLocked / JobSettled / JobSlashed and spawns one consumer
// goroutine per subscription. Returns the first setup error verbatim.
//
// Re-calling Start while already running is a no-op.
func (m *Monitor) Start(ctx context.Context) error {
	ledger, err := m.base.Client().Ledger()
	if err != nil {
		return fmt.Errorf("ledgermonitor: bind ledger: %w", err)
	}
	watchStart, err := eventindexer.LatestWatchStart(ctx, m.base.Client().RPC())
	if err != nil {
		return fmt.Errorf("ledgermonitor: watch start block: %w", err)
	}
	watchOpts := func(runCtx context.Context) *bind.WatchOpts {
		start := watchStart
		return &bind.WatchOpts{Context: runCtx, Start: &start}
	}
	return m.base.Start(ctx, []eventindexer.SetupFunc{
		func(runCtx context.Context) error {
			return m.subscribeStakeDeposited(runCtx, ledger, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeStakeWithdrawn(runCtx, ledger, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeStakeLocked(runCtx, ledger, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeJobSettled(runCtx, ledger, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeJobSlashed(runCtx, ledger, watchOpts(runCtx))
		},
	})
}

// BackfillFrom replays Ledger-contract events from fromBlock through the
// chain's latest block, invoking the same handle* callbacks that live
// subscriptions use. Idempotent for already-seen entries (later writes win).
//
// Call BEFORE Start to bootstrap recent state on daemon restart. Calling
// AFTER Start is not supported in v1.0 and returns an error to discourage
// concurrent backfill + live races.
//
// Unlike the live Watch* subscriptions, FilterLogs works over plain HTTP
// — no WebSocket transport is required for backfill.
func (m *Monitor) BackfillFrom(ctx context.Context, fromBlock uint64) error {
	return m.BackfillFromClient(ctx, m.base.Client(), fromBlock)
}

// BackfillFromClient is BackfillFrom using an explicit client. This lets
// daemons replay historical logs over HTTP while keeping their live WS client
// for subscriptions.
func (m *Monitor) BackfillFromClient(ctx context.Context, client *eth.Client, fromBlock uint64) error {
	if err := m.base.RefuseIfStarted("BackfillFrom"); err != nil {
		return err
	}
	if client == nil {
		return fmt.Errorf("ledgermonitor: nil client")
	}
	ledger, err := client.Ledger()
	if err != nil {
		return fmt.Errorf("ledgermonitor: bind ledger: %w", err)
	}
	return eventindexer.BackfillChunks(ctx, client.RPC(), fromBlock, func(opts *bind.FilterOpts) error {
		depositedIt, err := ledger.FilterStakeDeposited(opts, nil)
		if err != nil {
			return fmt.Errorf("ledgermonitor: FilterStakeDeposited: %w", err)
		}
		defer depositedIt.Close()
		for depositedIt.Next() {
			m.handleStakeDeposited(depositedIt.Event)
		}
		if err := depositedIt.Error(); err != nil {
			return fmt.Errorf("ledgermonitor: iterate StakeDeposited: %w", err)
		}

		withdrawnIt, err := ledger.FilterStakeWithdrawn(opts, nil)
		if err != nil {
			return fmt.Errorf("ledgermonitor: FilterStakeWithdrawn: %w", err)
		}
		defer withdrawnIt.Close()
		for withdrawnIt.Next() {
			m.handleStakeWithdrawn(withdrawnIt.Event)
		}
		if err := withdrawnIt.Error(); err != nil {
			return fmt.Errorf("ledgermonitor: iterate StakeWithdrawn: %w", err)
		}

		lockedIt, err := ledger.FilterStakeLocked(opts, nil, nil, nil)
		if err != nil {
			return fmt.Errorf("ledgermonitor: FilterStakeLocked: %w", err)
		}
		defer lockedIt.Close()
		for lockedIt.Next() {
			m.handleStakeLocked(lockedIt.Event)
		}
		if err := lockedIt.Error(); err != nil {
			return fmt.Errorf("ledgermonitor: iterate StakeLocked: %w", err)
		}

		settledIt, err := ledger.FilterJobSettled(opts, nil, nil)
		if err != nil {
			return fmt.Errorf("ledgermonitor: FilterJobSettled: %w", err)
		}
		defer settledIt.Close()
		for settledIt.Next() {
			m.handleJobSettled(settledIt.Event)
		}
		if err := settledIt.Error(); err != nil {
			return fmt.Errorf("ledgermonitor: iterate JobSettled: %w", err)
		}

		slashedIt, err := ledger.FilterJobSlashed(opts, nil)
		if err != nil {
			return fmt.Errorf("ledgermonitor: FilterJobSlashed: %w", err)
		}
		defer slashedIt.Close()
		for slashedIt.Next() {
			m.handleJobSlashed(slashedIt.Event)
		}
		if err := slashedIt.Error(); err != nil {
			return fmt.Errorf("ledgermonitor: iterate JobSlashed: %w", err)
		}
		return nil
	})
}

// Stop cancels the subscription context and waits for goroutines to
// drain. Idempotent — calling Stop twice is safe.
func (m *Monitor) Stop() { m.base.Stop() }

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
	return m.base.SecondsSinceLastEvent()
}

// HealthCheck pings the RPC once via eth_blockNumber and caches the
// result for HTTP /health calls. Caller decides cadence; the embedded
// check inside the Monitor's lifecycle is not automatic.
func (m *Monitor) HealthCheck(ctx context.Context) error {
	return m.base.HealthCheck(ctx)
}

func (m *Monitor) subscribeStakeDeposited(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerStakeDeposited, 16)
	sub, err := l.WatchStakeDeposited(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("ledgermonitor: WatchStakeDeposited: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, sink, sub, m.handleStakeDeposited)
	return nil
}

func (m *Monitor) subscribeStakeWithdrawn(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerStakeWithdrawn, 16)
	sub, err := l.WatchStakeWithdrawn(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("ledgermonitor: WatchStakeWithdrawn: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, sink, sub, m.handleStakeWithdrawn)
	return nil
}

func (m *Monitor) subscribeStakeLocked(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerStakeLocked, 16)
	sub, err := l.WatchStakeLocked(opts, sink, nil, nil, nil)
	if err != nil {
		return fmt.Errorf("ledgermonitor: WatchStakeLocked: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, sink, sub, m.handleStakeLocked)
	return nil
}

func (m *Monitor) subscribeJobSettled(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerJobSettled, 16)
	sub, err := l.WatchJobSettled(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("ledgermonitor: WatchJobSettled: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, sink, sub, m.handleJobSettled)
	return nil
}

func (m *Monitor) subscribeJobSlashed(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerJobSlashed, 16)
	sub, err := l.WatchJobSlashed(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("ledgermonitor: WatchJobSlashed: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, sink, sub, m.handleJobSlashed)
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
	m.mu.Unlock()

	m.base.RecordEvent(now)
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
	m.mu.Unlock()

	m.base.RecordEvent(now)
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
	m.mu.Unlock()

	m.base.RecordEvent(now)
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
	m.mu.Unlock()

	m.base.RecordEvent(now)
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
	m.mu.Unlock()

	m.base.RecordEvent(now)
	m.jobsSlashed.Inc()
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
