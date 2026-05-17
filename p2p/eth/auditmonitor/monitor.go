package auditmonitor

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
)

// Outcome captures the observable state of one job's audit outcome on
// the on-chain Audit contract, as accumulated by the Monitor from event
// observations. Fields are filled in as events arrive: Posted first
// (Worker, Pass, SimilarityBps), then optionally Challenged, then
// optionally FinalizedChallenged.
type Outcome struct {
	// JobID is the bytes32 jobId hex-encoded without the 0x prefix.
	JobID string `json:"job_id"`

	// Worker is the 0x-prefixed lowercase hex of the worker address.
	Worker string `json:"worker"`

	// Pass and SimilarityBps come straight from OutcomePosted's indexed
	// fields. SeverityBps is NOT in the event payload and would require
	// a contract read; the monitor leaves it out by design (operators
	// can `cast call audit.outcomes(jobId)` for the detail).
	Pass          bool   `json:"pass"`
	SimilarityBps uint16 `json:"similarity_bps"`

	// PostedAt is the wall-clock time the monitor observed the event,
	// not the on-chain timestamp. Use PostedBlock to correlate with
	// the chain.
	PostedAt    time.Time `json:"posted_at"`
	PostedBlock uint64    `json:"posted_block"`
	PostedTx    string    `json:"posted_tx,omitempty"`

	// Challenged is set true the first time an OutcomeChallenged event
	// is observed for this jobId. v1.0 challenges are flag-only — the
	// proof argument is dropped in the contract — so all we record is
	// "someone called challenge."
	Challenged   bool      `json:"challenged"`
	Challenger   string    `json:"challenger,omitempty"`
	ChallengedAt time.Time `json:"challenged_at,omitempty"`
	ChallengedTx string    `json:"challenged_tx,omitempty"`

	// FinalizedChallenged is set when finalize() ran on a challenged
	// outcome (the OutcomeFinalizedChallenged event). v1.0 cannot
	// reach finalize() in practice — Ledger.settleJob reverts — so
	// this should remain false until v1.1.
	FinalizedChallenged   bool      `json:"finalized_challenged"`
	FinalizedChallengedAt time.Time `json:"finalized_challenged_at,omitempty"`
}

// Monitor subscribes to the Audit contract's outcome events and exposes
// observability surfaces: a Prometheus registry, a snapshot accessor,
// and helpers consumed by the HTTP handlers in http.go.
//
// Construct via New; call Start once with a ctx; call Stop on shutdown.
// Errors() returns a channel of async subscription errors that the
// caller must drain.
type Monitor struct {
	client *eth.Client

	// Prometheus
	registry            *prometheus.Registry
	outcomesTotal       *prometheus.CounterVec
	challengesTotal     prometheus.Counter
	finalizedChallenged prometheus.Counter
	pendingOutcomes     prometheus.Gauge
	secondsSinceLast    prometheus.GaugeFunc

	// State
	mu           sync.RWMutex
	outcomes     map[string]*Outcome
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
		outcomes:     make(map[string]*Outcome),
		startedAt:    time.Now(),
		rpcReachable: true,
		errors:       make(chan error, 16),
	}
	m.outcomesTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "adamaton_audit_outcomes_total",
		Help: "Count of OutcomePosted events observed, partitioned by pass=true/false.",
	}, []string{"pass"})
	m.challengesTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_audit_challenges_total",
		Help: "Count of OutcomeChallenged events observed.",
	})
	m.finalizedChallenged = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_audit_finalized_challenged_total",
		Help: "Count of OutcomeFinalizedChallenged events observed.",
	})
	m.pendingOutcomes = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "adamaton_audit_outcomes_pending",
		Help: "Number of posted outcomes the monitor has observed that are not yet finalized.",
	})
	m.secondsSinceLast = prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "adamaton_audit_seconds_since_last_outcome",
		Help: "Seconds since the most recent OutcomePosted event; -1 if none seen yet.",
	}, m.secondsSinceLastFn)
	m.registry.MustRegister(
		m.outcomesTotal,
		m.challengesTotal,
		m.finalizedChallenged,
		m.pendingOutcomes,
		m.secondsSinceLast,
	)
	return m
}

// Registry exposes the Prometheus registry so cmd/audit-monitor can
// hand it to promhttp.HandlerFor.
func (m *Monitor) Registry() *prometheus.Registry { return m.registry }

// Errors returns the async error channel. Drain in a goroutine; the
// channel is closed by Stop.
func (m *Monitor) Errors() <-chan error { return m.errors }

// Start subscribes to Audit.OutcomePosted / OutcomeChallenged /
// OutcomeFinalizedChallenged and spawns one consumer goroutine per
// subscription. Returns the first setup error verbatim.
//
// Re-calling Start while already running is a no-op.
func (m *Monitor) Start(ctx context.Context) error {
	m.startMu.Lock()
	defer m.startMu.Unlock()
	if m.started {
		return nil
	}
	if m.client == nil {
		return errors.New("auditmonitor: nil client")
	}
	audit, err := m.client.Audit()
	if err != nil {
		return fmt.Errorf("auditmonitor: bind audit: %w", err)
	}

	runCtx, cancel := context.WithCancel(ctx)
	watchOpts := &bind.WatchOpts{Context: runCtx}

	setups := []func() error{
		func() error { return m.subscribeOutcomePosted(runCtx, audit, watchOpts) },
		func() error { return m.subscribeOutcomeChallenged(runCtx, audit, watchOpts) },
		func() error { return m.subscribeOutcomeFinalizedChallenged(runCtx, audit, watchOpts) },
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

// BackfillFrom replays audit-contract events from fromBlock through the
// chain's latest block, invoking the same handle* callbacks that live
// subscriptions use. Idempotent for already-seen jobIDs (later writes win).
//
// Call BEFORE Start to bootstrap recent state on daemon restart. Calling
// AFTER Start is not supported in v1.0 and returns an error to discourage
// concurrent backfill + live races.
//
// Unlike the live Watch* subscriptions, FilterLogs works over plain HTTP
// — no WebSocket transport is required for backfill.
func (m *Monitor) BackfillFrom(ctx context.Context, fromBlock uint64) error {
	m.startMu.Lock()
	alreadyStarted := m.started
	m.startMu.Unlock()
	if alreadyStarted {
		return errors.New("auditmonitor: BackfillFrom must be called before Start")
	}
	if m.client == nil {
		return errors.New("auditmonitor: nil client")
	}
	audit, err := m.client.Audit()
	if err != nil {
		return fmt.Errorf("auditmonitor: bind audit: %w", err)
	}
	opts := &bind.FilterOpts{Start: fromBlock, End: nil, Context: ctx}

	postedIt, err := audit.FilterOutcomePosted(opts, nil, nil)
	if err != nil {
		return fmt.Errorf("auditmonitor: FilterOutcomePosted: %w", err)
	}
	defer postedIt.Close()
	for postedIt.Next() {
		m.handleOutcomePosted(postedIt.Event)
	}
	if err := postedIt.Error(); err != nil {
		return fmt.Errorf("auditmonitor: iterate OutcomePosted: %w", err)
	}

	challengedIt, err := audit.FilterOutcomeChallenged(opts, nil, nil)
	if err != nil {
		return fmt.Errorf("auditmonitor: FilterOutcomeChallenged: %w", err)
	}
	defer challengedIt.Close()
	for challengedIt.Next() {
		m.handleOutcomeChallenged(challengedIt.Event)
	}
	if err := challengedIt.Error(); err != nil {
		return fmt.Errorf("auditmonitor: iterate OutcomeChallenged: %w", err)
	}

	finalizedIt, err := audit.FilterOutcomeFinalizedChallenged(opts, nil)
	if err != nil {
		return fmt.Errorf("auditmonitor: FilterOutcomeFinalizedChallenged: %w", err)
	}
	defer finalizedIt.Close()
	for finalizedIt.Next() {
		m.handleOutcomeFinalizedChallenged(finalizedIt.Event)
	}
	if err := finalizedIt.Error(); err != nil {
		return fmt.Errorf("auditmonitor: iterate OutcomeFinalizedChallenged: %w", err)
	}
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

// Outcomes returns a copied snapshot of currently-observed outcomes.
// Safe to call concurrently with event ingestion.
func (m *Monitor) Outcomes() []Outcome {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Outcome, 0, len(m.outcomes))
	for _, o := range m.outcomes {
		out = append(out, *o)
	}
	return out
}

// SecondsSinceLastEvent returns time since the most recent observed
// OutcomePosted, or -1 if none have been seen.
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
		return errors.New("auditmonitor: nil client")
	}
	rpc := m.client.RPC()
	if rpc == nil {
		m.mu.Lock()
		m.rpcReachable = false
		m.rpcCheckedAt = time.Now().UTC()
		m.mu.Unlock()
		return errors.New("auditmonitor: nil rpc handle")
	}
	if _, err := rpc.BlockNumber(ctx); err != nil {
		m.mu.Lock()
		m.rpcReachable = false
		m.rpcCheckedAt = time.Now().UTC()
		m.mu.Unlock()
		return fmt.Errorf("auditmonitor: eth_blockNumber: %w", err)
	}
	m.mu.Lock()
	m.rpcReachable = true
	m.rpcCheckedAt = time.Now().UTC()
	m.mu.Unlock()
	return nil
}

func (m *Monitor) subscribeOutcomePosted(ctx context.Context, audit *abigen.Audit, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.AuditOutcomePosted, 16)
	sub, err := audit.WatchOutcomePosted(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("auditmonitor: WatchOutcomePosted: %w", err)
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
				m.handleOutcomePosted(ev)
			}
		}
	}()
	return nil
}

func (m *Monitor) subscribeOutcomeChallenged(ctx context.Context, audit *abigen.Audit, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.AuditOutcomeChallenged, 16)
	sub, err := audit.WatchOutcomeChallenged(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("auditmonitor: WatchOutcomeChallenged: %w", err)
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
				m.handleOutcomeChallenged(ev)
			}
		}
	}()
	return nil
}

func (m *Monitor) subscribeOutcomeFinalizedChallenged(ctx context.Context, audit *abigen.Audit, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.AuditOutcomeFinalizedChallenged, 16)
	sub, err := audit.WatchOutcomeFinalizedChallenged(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("auditmonitor: WatchOutcomeFinalizedChallenged: %w", err)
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
				m.handleOutcomeFinalizedChallenged(ev)
			}
		}
	}()
	return nil
}

func (m *Monitor) handleOutcomePosted(ev *abigen.AuditOutcomePosted) {
	jobID := hex.EncodeToString(ev.JobId[:])
	m.mu.Lock()
	o, ok := m.outcomes[jobID]
	if !ok {
		o = &Outcome{JobID: jobID}
		m.outcomes[jobID] = o
	}
	o.Worker = strings.ToLower(ev.Worker.Hex())
	o.Pass = ev.Pass
	o.SimilarityBps = ev.SimilarityBps
	o.PostedAt = time.Now().UTC()
	o.PostedBlock = ev.Raw.BlockNumber
	o.PostedTx = ev.Raw.TxHash.Hex()
	m.lastEventAt = o.PostedAt
	pending := 0
	for _, x := range m.outcomes {
		if !x.FinalizedChallenged {
			pending++
		}
	}
	m.mu.Unlock()
	passLabel := "false"
	if ev.Pass {
		passLabel = "true"
	}
	m.outcomesTotal.WithLabelValues(passLabel).Inc()
	m.pendingOutcomes.Set(float64(pending))
}

func (m *Monitor) handleOutcomeChallenged(ev *abigen.AuditOutcomeChallenged) {
	jobID := hex.EncodeToString(ev.JobId[:])
	m.mu.Lock()
	o, ok := m.outcomes[jobID]
	if !ok {
		o = &Outcome{JobID: jobID}
		m.outcomes[jobID] = o
	}
	o.Challenged = true
	o.Challenger = strings.ToLower(ev.Challenger.Hex())
	o.ChallengedAt = time.Now().UTC()
	o.ChallengedTx = ev.Raw.TxHash.Hex()
	m.lastEventAt = o.ChallengedAt
	m.mu.Unlock()
	m.challengesTotal.Inc()
}

func (m *Monitor) handleOutcomeFinalizedChallenged(ev *abigen.AuditOutcomeFinalizedChallenged) {
	jobID := hex.EncodeToString(ev.JobId[:])
	m.mu.Lock()
	o, ok := m.outcomes[jobID]
	if !ok {
		o = &Outcome{JobID: jobID}
		m.outcomes[jobID] = o
	}
	o.FinalizedChallenged = true
	o.FinalizedChallengedAt = time.Now().UTC()
	m.lastEventAt = o.FinalizedChallengedAt
	pending := 0
	for _, x := range m.outcomes {
		if !x.FinalizedChallenged {
			pending++
		}
	}
	m.mu.Unlock()
	m.finalizedChallenged.Inc()
	m.pendingOutcomes.Set(float64(pending))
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
