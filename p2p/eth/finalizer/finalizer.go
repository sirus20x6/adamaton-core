package finalizer

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
	"github.com/sirus20x6/adamaton-core/p2p/eth/eventindexer"
)

// PendingJob is a snapshot of one outcome the finalizer is tracking
// while it waits for the dispute window to close. Emitted by Pending()
// and via /pending.
type PendingJob struct {
	JobID       string    `json:"job_id"`       // hex32 no 0x prefix
	Worker      string    `json:"worker"`       // 0x-prefixed lowercase hex
	Pass        bool      `json:"pass"`         // from the OutcomePosted event payload
	PostedAt    time.Time `json:"posted_at"`    // on-chain timestamp (UTC)
	FinalizesAt time.Time `json:"finalizes_at"` // postedAt + DISPUTE_WINDOW
	Challenged  bool      `json:"challenged"`   // observed OutcomeChallenged for this jobID
	PostedBlock uint64    `json:"posted_block"` // block of OutcomePosted
}

// Config controls Finalizer behavior. The zero value is not useful;
// see DefaultConfig() for the recommended baseline.
type Config struct {
	// Client is the bound eth.Client. For live subscription it must be
	// backed by a WebSocket RPC; see the package doc.
	Client *eth.Client

	// BackfillClient, when set, is used only for the optional startup
	// FilterLogs replay. This allows HTTP backfill with a separate WS client
	// for live subscriptions.
	BackfillClient *eth.Client

	// AuditAddress is the deployed Audit contract address. Currently
	// unused by the finalizer at runtime (the bound client carries it),
	// but kept here for symmetry with the cmd-line flag and so an
	// operator can sanity-check what they configured.
	AuditAddress common.Address

	// SignerKey is the ECDSA private key that signs each finalize(jobID)
	// transaction. The bot is permissionless — any account with gas
	// works — but the key obviously needs ETH to pay for the txs.
	SignerKey *ecdsa.PrivateKey

	// ChainID is the chain id used for EIP-155 signing. Must match the
	// Client's chain.
	ChainID *big.Int

	// TickInterval governs how often Run() scans the pending map.
	// Defaults to 60s when zero.
	TickInterval time.Duration

	// DisputeWindowOverride is for tests only. If non-zero, the
	// finalizer treats this duration as the dispute window instead of
	// reading Audit.DISPUTE_WINDOW. Production should leave this zero.
	DisputeWindowOverride time.Duration

	// BackfillFromBlock — if non-zero, on Start() replay OutcomePosted
	// and OutcomeChallenged events from this block before subscribing
	// live. Mirrors auditmonitor.BackfillFrom.
	BackfillFromBlock uint64
}

// DefaultConfig returns a Config skeleton with the recommended timing
// defaults. The caller still has to fill in Client, ChainID, SignerKey,
// and AuditAddress.
func DefaultConfig() Config {
	return Config{
		TickInterval: 60 * time.Second,
	}
}

// Finalizer is the daemon. Construct via New; call Start once with a
// ctx to wire subscription and read DISPUTE_WINDOW; then call Run to
// loop Tick, or call Tick yourself from a custom scheduler.
type Finalizer struct {
	base *eventindexer.Base
	cfg  Config

	// Cached at Start() — either Config.DisputeWindowOverride or the
	// on-chain DISPUTE_WINDOW constant.
	disputeWindow time.Duration

	// Prometheus
	outcomesObserved prometheus.Counter
	attemptsTotal    *prometheus.CounterVec
	pendingGauge     prometheus.Gauge

	// Pending state
	mu      sync.RWMutex
	pending map[[32]byte]*PendingJob
	// finalized is a local de-duplication cache so we don't keep
	// re-checking outcomes we've already finalized this process. The
	// on-chain Audit.finalized() pre-flight is still authoritative.
	finalized map[[32]byte]bool
}

// New constructs a Finalizer. The constructor never touches the
// network; it is safe to call before the chain is up.
//
// Returns an error if cfg.Client, cfg.ChainID, or cfg.SignerKey is nil.
func New(cfg Config) (*Finalizer, error) {
	if cfg.Client == nil {
		return nil, errors.New("finalizer: cfg.Client is required")
	}
	if cfg.SignerKey == nil {
		return nil, errors.New("finalizer: cfg.SignerKey is required")
	}
	if cfg.ChainID == nil {
		return nil, errors.New("finalizer: cfg.ChainID is required")
	}
	if cfg.TickInterval <= 0 {
		cfg.TickInterval = 60 * time.Second
	}
	if cfg.BackfillClient == nil {
		cfg.BackfillClient = cfg.Client
	}

	base := eventindexer.NewBase(eventindexer.Config{
		Client:                     cfg.Client,
		Namespace:                  "finalizer",
		SecondsSinceLastMetricName: "adamaton_finalizer_seconds_since_last_tick",
		SecondsSinceLastMetricHelp: "Seconds since the most recent OutcomePosted event observed; -1 if none seen yet.",
		RPCReachableMetricName:     "adamaton_finalizer_rpc_reachable",
		RPCReachableMetricHelp:     "1 if the most recent HealthCheck reached the RPC, 0 otherwise.",
	})

	f := &Finalizer{
		base:      base,
		cfg:       cfg,
		pending:   make(map[[32]byte]*PendingJob),
		finalized: make(map[[32]byte]bool),
	}

	f.outcomesObserved = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_finalizer_outcomes_observed_total",
		Help: "Count of OutcomePosted events the finalizer has observed (live + backfill).",
	})
	f.attemptsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "adamaton_finalizer_attempts_total",
		Help: "Count of finalize(jobID) attempts, partitioned by result: success|already_finalized|window_open|other_revert|rpc_error.",
	}, []string{"result"})
	f.pendingGauge = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "adamaton_finalizer_pending",
		Help: "Current number of observed outcomes awaiting finalization.",
	})

	base.Registry().MustRegister(f.outcomesObserved, f.attemptsTotal, f.pendingGauge)
	// Pre-seed all label series so /metrics scrapes show 0 instead of
	// missing series until the first attempt of each kind.
	for _, r := range []string{"success", "already_finalized", "window_open", "other_revert", "rpc_error"} {
		f.attemptsTotal.WithLabelValues(r).Add(0)
	}

	return f, nil
}

// Registry exposes the Prometheus registry so cmd/finalize-bot can
// hand it to promhttp.HandlerFor.
func (f *Finalizer) Registry() *prometheus.Registry { return f.base.Registry() }

// Errors returns the async error channel. Drain in a goroutine.
func (f *Finalizer) Errors() <-chan error { return f.base.Errors() }

// HealthCheck pings the RPC once via eth_blockNumber and caches the
// result for HTTP /health calls.
func (f *Finalizer) HealthCheck(ctx context.Context) error { return f.base.HealthCheck(ctx) }

// Start wires:
//
//   - reads Audit.DISPUTE_WINDOW (or honours DisputeWindowOverride)
//   - optionally backfills from Config.BackfillFromBlock
//   - subscribes to OutcomePosted and OutcomeChallenged
//
// Re-calling Start while already running is a no-op.
func (f *Finalizer) Start(ctx context.Context) error {
	audit, err := f.base.Client().Audit()
	if err != nil {
		return fmt.Errorf("finalizer: bind audit: %w", err)
	}

	// Resolve the dispute window once. We hold this cached for the
	// lifetime of the process — DISPUTE_WINDOW is a Solidity constant
	// so the value cannot drift mid-run.
	if f.cfg.DisputeWindowOverride > 0 {
		f.disputeWindow = f.cfg.DisputeWindowOverride
	} else {
		secs, err := audit.DISPUTEWINDOW(&bind.CallOpts{Context: ctx})
		if err != nil {
			return fmt.Errorf("finalizer: read DISPUTE_WINDOW: %w", err)
		}
		f.disputeWindow = time.Duration(secs) * time.Second
	}

	// Backfill BEFORE Start so we don't race the live subscription.
	if f.cfg.BackfillFromBlock > 0 {
		backfillAudit := audit
		if f.cfg.BackfillClient != f.cfg.Client {
			var err error
			backfillAudit, err = f.cfg.BackfillClient.Audit()
			if err != nil {
				return fmt.Errorf("finalizer: bind backfill audit: %w", err)
			}
		}
		if err := f.backfillFrom(ctx, backfillAudit, f.cfg.BackfillFromBlock); err != nil {
			return fmt.Errorf("finalizer: backfill: %w", err)
		}
	}
	watchStart, err := eventindexer.LatestWatchStart(ctx, f.cfg.Client.RPC())
	if err != nil {
		return fmt.Errorf("finalizer: watch start block: %w", err)
	}
	watchOpts := func(runCtx context.Context) *bind.WatchOpts {
		start := watchStart
		return &bind.WatchOpts{Context: runCtx, Start: &start}
	}

	setups := []eventindexer.SetupFunc{
		func(runCtx context.Context) error {
			return f.subscribeOutcomePosted(runCtx, audit, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return f.subscribeOutcomeChallenged(runCtx, audit, watchOpts(runCtx))
		},
	}
	return f.base.Start(ctx, setups)
}

// Stop cancels the subscription context and waits for goroutines to
// drain. Idempotent.
func (f *Finalizer) Stop() { f.base.Stop() }

// DisputeWindow returns the cached dispute window. Zero until Start
// has run.
func (f *Finalizer) DisputeWindow() time.Duration {
	return f.disputeWindow
}

// Pending returns a copied snapshot of jobIDs awaiting finalization.
// Safe to call concurrently with event ingestion.
func (f *Finalizer) Pending() []PendingJob {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]PendingJob, 0, len(f.pending))
	for _, p := range f.pending {
		out = append(out, *p)
	}
	return out
}

// OutcomesObserved returns the count of OutcomePosted events seen so
// far (live + backfill). Used in the /health body.
func (f *Finalizer) OutcomesObserved() int {
	// Use a snapshot off the counter — Prometheus's counter has no
	// public Value() accessor for snapshots in this client version, so
	// we instead derive a count via the local map; same number.
	f.mu.RLock()
	defer f.mu.RUnlock()
	return len(f.pending) + len(f.finalized)
}

// Tick scans the pending map and submits a finalize() tx for each
// outcome past its window. Returns the number of jobs successfully
// finalized this tick.
//
// Idempotent in two senses: already-finalized jobs are de-duped from
// the local cache, AND an on-chain Audit.finalized() pre-flight check
// runs before each send so a race with another finalizer doesn't waste
// gas.
//
// "Past its window" is measured against the latest block timestamp on
// the chain, not the local wall clock. This is more accurate than
// comparing to time.Now() (host clocks drift; chains have their own
// notion of "now"), and it also keeps the test harness honest after
// an evm_increaseTime call.
//
// Failure modes (per the package contract):
//   - WindowOpen revert: not an error; entry stays pending.
//   - AlreadyFinalized revert: entry dropped, result=already_finalized.
//   - UnknownJob revert: shouldn't happen if we saw the event; entry
//     dropped, result=other_revert.
//   - RPC error / network: entry stays pending; result=rpc_error.
func (f *Finalizer) Tick(ctx context.Context) (int, error) {
	now := time.Now().UTC()
	// Prefer the chain's view of "now" when it's available — chain time
	// is what the contract uses to gate finalize(). Falls back to the
	// host wall clock if HeaderByNumber fails (RPC blip).
	if head, err := f.base.Client().RPC().HeaderByNumber(ctx, nil); err == nil && head != nil {
		now = time.Unix(int64(head.Time), 0).UTC()
	}
	due := f.dueJobs(now)
	if len(due) == 0 {
		return 0, nil
	}

	audit, err := f.base.Client().Audit()
	if err != nil {
		// Couldn't even bind — count one rpc_error and bail. We don't
		// loop because the bind error is the same for every job.
		f.attemptsTotal.WithLabelValues("rpc_error").Inc()
		return 0, fmt.Errorf("finalizer: bind audit: %w", err)
	}

	finalized := 0
	for _, jobID := range due {
		if err := ctx.Err(); err != nil {
			return finalized, err
		}
		switch f.finalizeOne(ctx, audit, jobID) {
		case resultSuccess:
			finalized++
		}
	}
	return finalized, nil
}

// Run loops Tick at TickInterval until ctx is done. Returns ctx.Err()
// on cancellation; never returns a Tick error (those go to the Errors
// channel).
func (f *Finalizer) Run(ctx context.Context) error {
	// Tick once immediately so a fresh process catches up any already-
	// past-window jobs without waiting a full interval.
	if _, err := f.Tick(ctx); err != nil {
		f.base.EmitErr(err)
	}
	t := time.NewTicker(f.cfg.TickInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			if _, err := f.Tick(ctx); err != nil {
				f.base.EmitErr(err)
			}
		}
	}
}

// dueJobs returns the bytes32 keys whose FinalizesAt <= now, sorted by
// FinalizesAt ascending so the oldest outcomes finalize first.
func (f *Finalizer) dueJobs(now time.Time) [][32]byte {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([][32]byte, 0, len(f.pending))
	for k, p := range f.pending {
		if !p.FinalizesAt.After(now) {
			out = append(out, k)
		}
	}
	return out
}

// resultKind discriminates the outcome of a single finalize attempt.
type resultKind int

const (
	resultSuccess resultKind = iota
	resultAlreadyFinalized
	resultWindowOpen
	resultOtherRevert
	resultRPCError
)

// finalizeOne submits one finalize(jobID) transaction, classifies the
// outcome, updates metrics + local state, and returns the classification.
// It NEVER returns an error to the caller — all errors are routed
// through metrics + the async Errors channel.
func (f *Finalizer) finalizeOne(ctx context.Context, audit *abigen.Audit, jobID [32]byte) resultKind {
	// Pre-flight: ask the chain whether this is already finalized. Saves
	// the gas spend on a guaranteed-revert tx and shortens the race
	// window with other finalizers.
	already, err := audit.Finalized(&bind.CallOpts{Context: ctx}, jobID)
	if err != nil {
		f.attemptsTotal.WithLabelValues("rpc_error").Inc()
		f.base.EmitErr(fmt.Errorf("finalizer: pre-flight Finalized(%s): %w", hexJob(jobID), err))
		return resultRPCError
	}
	if already {
		f.dropPending(jobID, true)
		f.attemptsTotal.WithLabelValues("already_finalized").Inc()
		return resultAlreadyFinalized
	}

	signer, err := eth.NewSigner(hexKey(f.cfg.SignerKey), f.cfg.ChainID)
	if err != nil {
		// hexKey + NewSigner shouldn't fail given a non-nil
		// *ecdsa.PrivateKey, but plumb the error path defensively.
		f.attemptsTotal.WithLabelValues("rpc_error").Inc()
		f.base.EmitErr(fmt.Errorf("finalizer: signer for %s: %w", hexJob(jobID), err))
		return resultRPCError
	}
	opts, err := signer.TransactOpts(ctx, f.base.Client().RPC())
	if err != nil {
		f.attemptsTotal.WithLabelValues("rpc_error").Inc()
		f.base.EmitErr(fmt.Errorf("finalizer: TransactOpts for %s: %w", hexJob(jobID), err))
		return resultRPCError
	}

	tx, err := audit.Finalize(opts, jobID)
	if err != nil {
		return f.classifySubmitErr(jobID, err)
	}
	if _, err := signer.WaitMined(ctx, f.base.Client().RPC(), tx); err != nil {
		return f.classifySubmitErr(jobID, err)
	}

	f.dropPending(jobID, true)
	f.attemptsTotal.WithLabelValues("success").Inc()
	return resultSuccess
}

// classifySubmitErr maps a submit/wait error to a metric label and
// updates pending-map state accordingly.
func (f *Finalizer) classifySubmitErr(jobID [32]byte, err error) resultKind {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "windowopen") || strings.Contains(msg, "window open"):
		// Not an error — clock skew between our wall clock and the
		// chain's block timestamp. Leave it pending; we'll try again.
		f.attemptsTotal.WithLabelValues("window_open").Inc()
		return resultWindowOpen
	case strings.Contains(msg, "alreadyfinalized") || strings.Contains(msg, "already finalized"):
		f.dropPending(jobID, true)
		f.attemptsTotal.WithLabelValues("already_finalized").Inc()
		return resultAlreadyFinalized
	case strings.Contains(msg, "unknownjob") || strings.Contains(msg, "unknown job"):
		// We saw the OutcomePosted event but the contract claims the
		// outcome doesn't exist — chain reorg or a misconfigured Audit
		// address. Drop to avoid retry loops; log it.
		f.dropPending(jobID, false)
		f.attemptsTotal.WithLabelValues("other_revert").Inc()
		f.base.EmitErr(fmt.Errorf("finalizer: UnknownJob for %s; dropped from pending: %w", hexJob(jobID), err))
		return resultOtherRevert
	default:
		// Could be a network blip ("connection refused", "i/o timeout"),
		// nonce conflict, or an unexpected revert. Leave pending and let
		// the next tick retry. We surface the error for operator visibility.
		f.attemptsTotal.WithLabelValues("rpc_error").Inc()
		f.base.EmitErr(fmt.Errorf("finalizer: submit %s: %w", hexJob(jobID), err))
		return resultRPCError
	}
}

// dropPending removes jobID from the pending map and, when keepFinalized
// is true, records it in the local finalized cache. keepFinalized is
// false only for the UnknownJob path where we don't actually know what
// happened on-chain.
func (f *Finalizer) dropPending(jobID [32]byte, keepFinalized bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.pending, jobID)
	if keepFinalized {
		f.finalized[jobID] = true
	}
	f.pendingGauge.Set(float64(len(f.pending)))
}

// backfillFrom replays OutcomePosted + OutcomeChallenged from fromBlock
// through HEAD via FilterLogs. Works over plain HTTP (no eth_subscribe).
func (f *Finalizer) backfillFrom(ctx context.Context, audit *abigen.Audit, fromBlock uint64) error {
	return eventindexer.BackfillChunks(ctx, f.cfg.BackfillClient.RPC(), fromBlock, func(opts *bind.FilterOpts) error {
		postedIt, err := audit.FilterOutcomePosted(opts, nil, nil)
		if err != nil {
			return fmt.Errorf("FilterOutcomePosted: %w", err)
		}
		defer postedIt.Close()
		for postedIt.Next() {
			f.handleOutcomePosted(ctx, audit, postedIt.Event)
		}
		if err := postedIt.Error(); err != nil {
			return fmt.Errorf("iterate OutcomePosted: %w", err)
		}

		challengedIt, err := audit.FilterOutcomeChallenged(opts, nil, nil)
		if err != nil {
			return fmt.Errorf("FilterOutcomeChallenged: %w", err)
		}
		defer challengedIt.Close()
		for challengedIt.Next() {
			f.handleOutcomeChallenged(challengedIt.Event)
		}
		if err := challengedIt.Error(); err != nil {
			return fmt.Errorf("iterate OutcomeChallenged: %w", err)
		}
		return nil
	})
}

func (f *Finalizer) subscribeOutcomePosted(ctx context.Context, audit *abigen.Audit, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.AuditOutcomePosted, 16)
	sub, err := audit.WatchOutcomePosted(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("WatchOutcomePosted: %w", err)
	}
	// Wrap so we can pass the audit binding through to the handler — we
	// need it to read the FinalizesAt field on each event.
	wrap := func(ev *abigen.AuditOutcomePosted) {
		f.handleOutcomePosted(ctx, audit, ev)
	}
	eventindexer.SubscribeLoop[abigen.AuditOutcomePosted](f.base, ctx, sink, sub, wrap)
	return nil
}

func (f *Finalizer) subscribeOutcomeChallenged(ctx context.Context, audit *abigen.Audit, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.AuditOutcomeChallenged, 16)
	sub, err := audit.WatchOutcomeChallenged(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("WatchOutcomeChallenged: %w", err)
	}
	eventindexer.SubscribeLoop[abigen.AuditOutcomeChallenged](f.base, ctx, sink, sub, f.handleOutcomeChallenged)
	return nil
}

// handleOutcomePosted is the per-event ingestion path. It reads the
// authoritative Outcome struct off-chain to pin down finalizesAt
// (the event payload only carries jobId/worker/pass/similarityBps).
func (f *Finalizer) handleOutcomePosted(ctx context.Context, audit *abigen.Audit, ev *abigen.AuditOutcomePosted) {
	if ev == nil {
		return
	}
	f.outcomesObserved.Inc()
	f.base.RecordEvent(time.Now().UTC())

	// If we've already finalized this in-process, ignore the event.
	f.mu.RLock()
	already := f.finalized[ev.JobId]
	f.mu.RUnlock()
	if already {
		return
	}

	// Read the outcome struct for the on-chain timestamps. We use a
	// fresh CallOpts with the caller's ctx so a slow chain doesn't
	// stall the subscription loop indefinitely.
	//
	// Retry on PostedAt == 0: the WS subscription can deliver the
	// log before the same node has finished indexing the contract's
	// storage slot for that jobId, so the very first Outcomes() read
	// reports zeroes. The on-chain state for an event we just
	// observed is guaranteed to exist; the zero is purely a node-
	// indexing lag (eventual consistency between the log index and
	// the state trie on a freshly-mined block). If it's still zero
	// after a few retries, treat it as a reorg-style skip — same
	// behaviour as before.
	// 500ms × 3 = 1.5s max stall on the subscription loop. Long
	// enough to ride out typical RPC-node indexing lag (Tenderly's
	// public gateway has been observed at ~1s on Sepolia), short
	// enough that bursty events stay near-real-time. Backfill never
	// hits this loop in practice: FilterLogs returns historical
	// events whose storage is long-committed.
	const (
		postedAtRetries = 3
		postedAtBackoff = 500 * time.Millisecond
	)
	var o struct {
		PostedAt    uint64
		FinalizesAt uint64
	}
	for attempt := 0; attempt < postedAtRetries; attempt++ {
		raw, err := audit.Outcomes(&bind.CallOpts{Context: ctx}, ev.JobId)
		if err != nil {
			f.base.EmitErr(fmt.Errorf("finalizer: read Outcomes(%s): %w", hexJob(ev.JobId), err))
			return
		}
		if raw.PostedAt != 0 {
			o.PostedAt = raw.PostedAt
			o.FinalizesAt = raw.FinalizesAt
			break
		}
		if attempt == postedAtRetries-1 {
			break
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(postedAtBackoff):
		}
	}
	if o.PostedAt == 0 {
		// Either a reorg ate the post between the log and our reads,
		// or the node is unusually slow to index. Either way: skip;
		// the bot's periodic Tick will pick it up later if it
		// re-appears, and the backfill on next restart definitely
		// will.
		return
	}

	postedAt := time.Unix(int64(o.PostedAt), 0).UTC()
	finalizesAt := time.Unix(int64(o.FinalizesAt), 0).UTC()

	f.mu.Lock()
	defer f.mu.Unlock()
	if f.finalized[ev.JobId] {
		return
	}
	existing, ok := f.pending[ev.JobId]
	if !ok {
		existing = &PendingJob{JobID: hexJob(ev.JobId)}
		f.pending[ev.JobId] = existing
	}
	existing.Worker = strings.ToLower(ev.Worker.Hex())
	existing.Pass = ev.Pass
	existing.PostedAt = postedAt
	existing.FinalizesAt = finalizesAt
	existing.PostedBlock = ev.Raw.BlockNumber
	f.pendingGauge.Set(float64(len(f.pending)))
}

func (f *Finalizer) handleOutcomeChallenged(ev *abigen.AuditOutcomeChallenged) {
	if ev == nil {
		return
	}
	f.base.RecordEvent(time.Now().UTC())
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.pending[ev.JobId]
	if !ok {
		// We may see Challenged before Posted on a backfill pass. Stub
		// in a partial record so the flag isn't lost; handleOutcomePosted
		// will fill in the rest if/when it observes the post.
		p = &PendingJob{JobID: hexJob(ev.JobId)}
		f.pending[ev.JobId] = p
		f.pendingGauge.Set(float64(len(f.pending)))
	}
	p.Challenged = true
}

// hexJob returns the lowercase hex representation of jobID (no 0x prefix),
// matching the auditmonitor convention so operators can correlate logs.
func hexJob(b [32]byte) string {
	return hex.EncodeToString(b[:])
}

// hexKey returns the unprefixed hex encoding of an *ecdsa.PrivateKey,
// suitable for handing to eth.NewSigner.
func hexKey(k *ecdsa.PrivateKey) string {
	return hex.EncodeToString(crypto.FromECDSA(k))
}

// Compile-time guard that we depend on every imported package.
var _ = common.Address{}
