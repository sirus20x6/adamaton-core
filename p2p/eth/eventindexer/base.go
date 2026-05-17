package eventindexer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/event"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
)

// Base contains the lifecycle, error-channel, and health-check plumbing
// shared by every v1.0 event-monitor daemon. Concrete monitors keep a
// *Base field and forward their Start / Stop / Errors / Registry /
// HealthCheck methods to it.
type Base struct {
	client    *eth.Client
	namespace string

	registry          *prometheus.Registry
	secondsSinceLast  prometheus.GaugeFunc
	rpcReachableGauge prometheus.GaugeFunc

	// Lifecycle
	startMu  sync.Mutex
	started  bool
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	errors   chan error
	stopOnce sync.Once

	// Mutable state
	stateMu      sync.RWMutex
	lastEventAt  time.Time
	startedAt    time.Time
	rpcReachable bool
	rpcCheckedAt time.Time
}

// HealthSnapshot is the read-only view of the base's RPC reachability
// and last-event timestamp. Concrete monitors render this into their
// HTTP /health bodies.
type HealthSnapshot struct {
	RPCReachable bool
	RPCCheckedAt time.Time
	LastEventAt  time.Time
}

// Config configures NewBase. The metric name and help text are
// per-namespace because each existing monitor already publishes a
// specifically-named "seconds since last event" gauge that operators
// and dashboards depend on.
type Config struct {
	// Client is the bound eth.Client the base uses for HealthCheck.
	Client *eth.Client

	// Namespace prefixes error messages ("audit", "ledger", "federation").
	Namespace string

	// SecondsSinceLastMetricName is the canonical Prometheus name for
	// the "seconds since last event" gauge — auditmonitor uses
	// "adamaton_audit_seconds_since_last_outcome", ledgermonitor uses
	// "adamaton_ledger_seconds_since_last_event", etc.
	SecondsSinceLastMetricName string

	// SecondsSinceLastMetricHelp is the help text for that gauge.
	SecondsSinceLastMetricHelp string

	// RPCReachableMetricName is the canonical Prometheus name for the
	// "RPC reachable" gauge (1 = up, 0 = down). audit-monitor uses
	// "adamaton_audit_rpc_reachable", ledger uses
	// "adamaton_ledger_rpc_reachable", federation uses
	// "adamaton_federation_rpc_reachable".
	//
	// If empty, the gauge is not registered — preserves backward
	// compatibility for tests that constructed a Base without it.
	RPCReachableMetricName string

	// RPCReachableMetricHelp is the help text for the rpc_reachable gauge.
	RPCReachableMetricHelp string
}

// NewBase returns a Base for a monitor. The constructor never touches
// the network; it is safe to call before the chain is up.
func NewBase(cfg Config) *Base {
	b := &Base{
		client:       cfg.Client,
		namespace:    cfg.Namespace,
		registry:     prometheus.NewRegistry(),
		startedAt:    time.Now(),
		rpcReachable: true,
		errors:       make(chan error, 16),
	}
	b.secondsSinceLast = prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: cfg.SecondsSinceLastMetricName,
		Help: cfg.SecondsSinceLastMetricHelp,
	}, b.SecondsSinceLastEvent)
	b.registry.MustRegister(b.secondsSinceLast)
	if cfg.RPCReachableMetricName != "" {
		b.rpcReachableGauge = prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: cfg.RPCReachableMetricName,
			Help: cfg.RPCReachableMetricHelp,
		}, func() float64 {
			b.stateMu.RLock()
			defer b.stateMu.RUnlock()
			if b.rpcReachable {
				return 1
			}
			return 0
		})
		b.registry.MustRegister(b.rpcReachableGauge)
	}
	return b
}

// Client returns the bound eth.Client. Concrete monitors call it to
// bind their abigen contract types inside Start.
func (b *Base) Client() *eth.Client { return b.client }

// Namespace returns the namespace string the base was constructed with.
func (b *Base) Namespace() string { return b.namespace }

// Registry exposes the Prometheus registry. Concrete monitors register
// their own counters/gauges onto it during construction.
func (b *Base) Registry() *prometheus.Registry { return b.registry }

// Errors returns the async error channel. Drain in a goroutine; the
// channel is closed by Stop.
func (b *Base) Errors() <-chan error { return b.errors }

// Started returns true if Start has been called and Stop has not.
func (b *Base) Started() bool {
	b.startMu.Lock()
	defer b.startMu.Unlock()
	return b.started
}

// Start invokes each setup function in order while holding the start
// mutex; on success, the run context becomes cancelable via Stop. If
// any setup returns an error, the run context is canceled, the wg is
// drained, and the error is returned verbatim.
//
// Re-calling Start while already running is a no-op (returns nil).
//
// Concrete monitors pass closures over their abigen Watch* helpers:
//
//	return m.base.Start(ctx, []eventindexer.SetupFunc{
//	    func(c context.Context) error { return m.subscribeOutcomePosted(c, audit, opts) },
//	    ...
//	})
func (b *Base) Start(ctx context.Context, setups []SetupFunc) error {
	b.startMu.Lock()
	defer b.startMu.Unlock()
	if b.started {
		return nil
	}
	if b.client == nil {
		return fmt.Errorf("%s: nil client", b.namespace)
	}
	runCtx, cancel := context.WithCancel(ctx)
	for _, setup := range setups {
		if err := setup(runCtx); err != nil {
			cancel()
			b.wg.Wait()
			return err
		}
	}
	b.cancel = cancel
	b.started = true
	return nil
}

// SetupFunc is the signature of a per-subscription setup closure passed
// to Start. It receives the run context (already cancelable) and is
// expected to call SubscribeLoop or otherwise register a goroutine on
// the base's wg.
type SetupFunc func(runCtx context.Context) error

// Stop cancels the subscription context and waits for goroutines to
// drain. Idempotent.
func (b *Base) Stop() {
	b.stopOnce.Do(func() {
		b.startMu.Lock()
		if b.cancel != nil {
			b.cancel()
		}
		b.startMu.Unlock()
		b.wg.Wait()
		close(b.errors)
	})
}

// RefuseIfStarted returns an error appropriate for BackfillFrom-style
// methods that must not race the live subscription. op is the name of
// the calling method, used in the error message.
func (b *Base) RefuseIfStarted(op string) error {
	b.startMu.Lock()
	defer b.startMu.Unlock()
	if b.started {
		return fmt.Errorf("%s: %s must be called before Start", b.namespace, op)
	}
	return nil
}

// RecordEvent updates the lastEventAt timestamp. Concrete monitors call
// this inside each handle* method.
func (b *Base) RecordEvent(now time.Time) {
	b.stateMu.Lock()
	b.lastEventAt = now
	b.stateMu.Unlock()
}

// LastEventAt returns the most recent recorded event time, or the zero
// time if none has been recorded.
func (b *Base) LastEventAt() time.Time {
	b.stateMu.RLock()
	defer b.stateMu.RUnlock()
	return b.lastEventAt
}

// SecondsSinceLastEvent returns time since the most recent event, or
// -1 if none have been observed. Also used as the GaugeFunc backing the
// secondsSinceLast metric.
func (b *Base) SecondsSinceLastEvent() float64 {
	b.stateMu.RLock()
	defer b.stateMu.RUnlock()
	if b.lastEventAt.IsZero() {
		return -1
	}
	return time.Since(b.lastEventAt).Seconds()
}

// HealthCheck pings the RPC once via eth_blockNumber and caches the
// result. Caller decides cadence; the embedded check is not automatic.
//
// BlockNumber is the cheapest call that actually traverses the network —
// checking only the cached ChainID would mark a long-dead RPC healthy
// because chain ID is resolved once at dial time.
func (b *Base) HealthCheck(ctx context.Context) error {
	if b.client == nil {
		return errors.New(b.namespace + ": nil client")
	}
	rpc := b.client.RPC()
	if rpc == nil {
		b.markRPCDown()
		return errors.New(b.namespace + ": nil rpc handle")
	}
	if _, err := rpc.BlockNumber(ctx); err != nil {
		b.markRPCDown()
		return fmt.Errorf("%s: eth_blockNumber: %w", b.namespace, err)
	}
	b.markRPCUp()
	return nil
}

func (b *Base) markRPCUp() {
	b.stateMu.Lock()
	b.rpcReachable = true
	b.rpcCheckedAt = time.Now().UTC()
	b.stateMu.Unlock()
}

func (b *Base) markRPCDown() {
	b.stateMu.Lock()
	b.rpcReachable = false
	b.rpcCheckedAt = time.Now().UTC()
	b.stateMu.Unlock()
}

// Health returns a HealthSnapshot for HTTP /health bodies.
func (b *Base) Health() HealthSnapshot {
	b.stateMu.RLock()
	defer b.stateMu.RUnlock()
	return HealthSnapshot{
		RPCReachable: b.rpcReachable,
		RPCCheckedAt: b.rpcCheckedAt,
		LastEventAt:  b.lastEventAt,
	}
}

// EmitErr forwards err to the Errors() channel, dropping it if the
// channel is full. Nil and context-cancellation errors are skipped.
func (b *Base) EmitErr(err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	select {
	case b.errors <- err:
	default:
	}
}

// addGoroutine and doneGoroutine are used by SubscribeLoop. They are
// not exported because callers should always go through the helper.
func (b *Base) addGoroutine()  { b.wg.Add(1) }
func (b *Base) doneGoroutine() { b.wg.Done() }

// SubscribeLoop wires the standard "for-select drain" pattern used by
// every Watch* subscription. It registers a goroutine on the base's wg
// that pulls events from sink and invokes handle for each non-nil event.
//
// On ctx cancellation, the goroutine returns silently. On sub.Err(),
// the error is routed through EmitErr (except for context-cancellation
// noise) and the goroutine returns.
//
// Generic over the abigen-emitted event type T so callers don't need
// to assert types inside their handlers.
func SubscribeLoop[T any](
	b *Base,
	ctx context.Context,
	sink <-chan *T,
	sub event.Subscription,
	handle func(*T),
) {
	b.addGoroutine()
	go func() {
		defer b.doneGoroutine()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				b.EmitErr(err)
				return
			case ev := <-sink:
				if ev != nil {
					handle(ev)
				}
			}
		}
	}()
}
