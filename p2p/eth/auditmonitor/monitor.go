package auditmonitor

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
	"github.com/sirus20x6/adamaton-core/p2p/eth/eventindexer"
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

	// LeafHash is the Phase 8.3 deterministic leaf commitment a worker
	// includes in their off-chain Merkle tree of audit-outcome leaves.
	// Empty hex on outcomes posted BEFORE the Phase 8.3 Audit upgrade
	// (those have no leafHash in their event payload); 32-byte hex
	// for newer outcomes. Workers rebuilding their tree from this
	// endpoint should skip entries with empty leaf_hash.
	LeafHash string `json:"leaf_hash,omitempty"`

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
	base *eventindexer.Base

	// Prometheus
	outcomesTotal       *prometheus.CounterVec
	challengesTotal     prometheus.Counter
	finalizedChallenged prometheus.Counter
	pendingOutcomes     prometheus.Gauge

	// State
	mu       sync.RWMutex
	outcomes map[string]*Outcome
}

// New constructs a Monitor bound to client. The constructor never
// touches the network; it is safe to call before the chain is up.
func New(client *eth.Client) *Monitor {
	base := eventindexer.NewBase(eventindexer.Config{
		Client:                     client,
		Namespace:                  "auditmonitor",
		SecondsSinceLastMetricName: "adamaton_audit_seconds_since_last_outcome",
		SecondsSinceLastMetricHelp: "Seconds since the most recent OutcomePosted event; -1 if none seen yet.",
		RPCReachableMetricName:     "adamaton_audit_rpc_reachable",
		RPCReachableMetricHelp:     "1 if the most recent HealthCheck reached the RPC, 0 otherwise.",
	})
	m := &Monitor{
		base:     base,
		outcomes: make(map[string]*Outcome),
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
	base.Registry().MustRegister(
		m.outcomesTotal,
		m.challengesTotal,
		m.finalizedChallenged,
		m.pendingOutcomes,
	)
	return m
}

// Registry exposes the Prometheus registry so cmd/audit-monitor can
// hand it to promhttp.HandlerFor.
func (m *Monitor) Registry() *prometheus.Registry { return m.base.Registry() }

// Errors returns the async error channel. Drain in a goroutine; the
// channel is closed by Stop.
func (m *Monitor) Errors() <-chan error { return m.base.Errors() }

// Start subscribes to Audit.OutcomePosted / OutcomeChallenged /
// OutcomeFinalizedChallenged and spawns one consumer goroutine per
// subscription. Returns the first setup error verbatim.
//
// Re-calling Start while already running is a no-op.
func (m *Monitor) Start(ctx context.Context) error {
	audit, err := m.base.Client().Audit()
	if err != nil {
		return fmt.Errorf("auditmonitor: bind audit: %w", err)
	}
	watchStart, err := eventindexer.LatestWatchStart(ctx, m.base.Client().RPC())
	if err != nil {
		return fmt.Errorf("auditmonitor: watch start block: %w", err)
	}
	watchOpts := func(runCtx context.Context) *bind.WatchOpts {
		start := watchStart
		return &bind.WatchOpts{Context: runCtx, Start: &start}
	}

	setups := []eventindexer.SetupFunc{
		func(runCtx context.Context) error {
			return m.subscribeOutcomePosted(runCtx, audit, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeOutcomeChallenged(runCtx, audit, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeOutcomeFinalizedChallenged(runCtx, audit, watchOpts(runCtx))
		},
	}
	return m.base.Start(ctx, setups)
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
		return fmt.Errorf("auditmonitor: nil client")
	}
	audit, err := client.Audit()
	if err != nil {
		return fmt.Errorf("auditmonitor: bind audit: %w", err)
	}
	return eventindexer.BackfillChunks(ctx, client.RPC(), fromBlock, func(opts *bind.FilterOpts) error {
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
	})
}

// Stop cancels the subscription context and waits for goroutines to
// drain. Idempotent — calling Stop twice is safe.
func (m *Monitor) Stop() { m.base.Stop() }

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
func (m *Monitor) SecondsSinceLastEvent() float64 { return m.base.SecondsSinceLastEvent() }

// HealthCheck pings the RPC once via eth_blockNumber and caches the
// result for HTTP /health calls. Caller decides cadence; the embedded
// check inside the Monitor's lifecycle is not automatic.
//
// BlockNumber is the cheapest call that actually traverses the network —
// checking only the cached ChainID would mark a long-dead RPC healthy
// because chain ID is resolved once at dial time.
func (m *Monitor) HealthCheck(ctx context.Context) error { return m.base.HealthCheck(ctx) }

func (m *Monitor) subscribeOutcomePosted(ctx context.Context, audit *abigen.Audit, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.AuditOutcomePosted, 16)
	sub, err := audit.WatchOutcomePosted(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("auditmonitor: WatchOutcomePosted: %w", err)
	}
	eventindexer.SubscribeLoop[abigen.AuditOutcomePosted](m.base, ctx, sink, sub, m.handleOutcomePosted)
	return nil
}

func (m *Monitor) subscribeOutcomeChallenged(ctx context.Context, audit *abigen.Audit, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.AuditOutcomeChallenged, 16)
	sub, err := audit.WatchOutcomeChallenged(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("auditmonitor: WatchOutcomeChallenged: %w", err)
	}
	eventindexer.SubscribeLoop[abigen.AuditOutcomeChallenged](m.base, ctx, sink, sub, m.handleOutcomeChallenged)
	return nil
}

func (m *Monitor) subscribeOutcomeFinalizedChallenged(ctx context.Context, audit *abigen.Audit, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.AuditOutcomeFinalizedChallenged, 16)
	sub, err := audit.WatchOutcomeFinalizedChallenged(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("auditmonitor: WatchOutcomeFinalizedChallenged: %w", err)
	}
	eventindexer.SubscribeLoop[abigen.AuditOutcomeFinalizedChallenged](m.base, ctx, sink, sub, m.handleOutcomeFinalizedChallenged)
	return nil
}

func (m *Monitor) handleOutcomePosted(ev *abigen.AuditOutcomePosted) {
	jobID := hex.EncodeToString(ev.JobId[:])
	now := time.Now().UTC()
	m.mu.Lock()
	o, ok := m.outcomes[jobID]
	if !ok {
		o = &Outcome{JobID: jobID}
		m.outcomes[jobID] = o
	}
	o.Worker = strings.ToLower(ev.Worker.Hex())
	o.Pass = ev.Pass
	o.SimilarityBps = ev.SimilarityBps
	o.PostedAt = now
	o.PostedBlock = ev.Raw.BlockNumber
	o.PostedTx = ev.Raw.TxHash.Hex()
	// Pre-Phase-8.3 outcomes emit zero bytes for LeafHash; preserve
	// "empty" by leaving o.LeafHash unset rather than hex-encoding
	// 32 zero bytes (which would look like a real leaf to consumers).
	if ev.LeafHash != ([32]byte{}) {
		o.LeafHash = "0x" + hex.EncodeToString(ev.LeafHash[:])
	}
	pending := 0
	for _, x := range m.outcomes {
		if !x.FinalizedChallenged {
			pending++
		}
	}
	m.mu.Unlock()
	m.base.RecordEvent(now)
	passLabel := "false"
	if ev.Pass {
		passLabel = "true"
	}
	m.outcomesTotal.WithLabelValues(passLabel).Inc()
	m.pendingOutcomes.Set(float64(pending))
}

func (m *Monitor) handleOutcomeChallenged(ev *abigen.AuditOutcomeChallenged) {
	jobID := hex.EncodeToString(ev.JobId[:])
	now := time.Now().UTC()
	m.mu.Lock()
	o, ok := m.outcomes[jobID]
	if !ok {
		o = &Outcome{JobID: jobID}
		m.outcomes[jobID] = o
	}
	o.Challenged = true
	o.Challenger = strings.ToLower(ev.Challenger.Hex())
	o.ChallengedAt = now
	o.ChallengedTx = ev.Raw.TxHash.Hex()
	m.mu.Unlock()
	m.base.RecordEvent(now)
	m.challengesTotal.Inc()
}

func (m *Monitor) handleOutcomeFinalizedChallenged(ev *abigen.AuditOutcomeFinalizedChallenged) {
	jobID := hex.EncodeToString(ev.JobId[:])
	now := time.Now().UTC()
	m.mu.Lock()
	o, ok := m.outcomes[jobID]
	if !ok {
		o = &Outcome{JobID: jobID}
		m.outcomes[jobID] = o
	}
	o.FinalizedChallenged = true
	o.FinalizedChallengedAt = now
	pending := 0
	for _, x := range m.outcomes {
		if !x.FinalizedChallenged {
			pending++
		}
	}
	m.mu.Unlock()
	m.base.RecordEvent(now)
	m.finalizedChallenged.Inc()
	m.pendingOutcomes.Set(float64(pending))
}
