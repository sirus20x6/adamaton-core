package federationmonitor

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
// p2p/eth/abigen/federation.go for the canonical definitions).
//
//	type FederationCreditExtended struct {
//	    Creditor  common.Address
//	    Debtor    common.Address
//	    WeiAmount *big.Int
//	    Raw       types.Log
//	}
//	type FederationCreditPolicySet struct {
//	    Creditor         common.Address
//	    PerNodeMaxWei    *big.Int
//	    TotalExposureWei *big.Int
//	    Raw              types.Log
//	}
//	type FederationCreditRepaid struct {
//	    Creditor  common.Address
//	    Debtor    common.Address
//	    WeiAmount *big.Int
//	    Raw       types.Log
//	}
//	type FederationDonationCredited struct {
//	    Node      common.Address
//	    WeiAmount *big.Int
//	    Raw       types.Log
//	}
//	type FederationRepUpdated struct {
//	    Node            common.Address
//	    NewEarnedScore  *big.Int
//	    NewDefaultCount uint32
//	    Raw             types.Log
//	}
//	type FederationIdentityBurnTriggered struct {
//	    Node common.Address
//	    Raw  types.Log
//	}
//	type FederationPoolRegistered struct {
//	    PoolId   [32]byte
//	    Operator common.Address
//	    TaxBps   uint16
//	    Raw      types.Log
//	}
//	type FederationPoolJoined struct {
//	    Node   common.Address
//	    PoolId [32]byte
//	    Raw    types.Log
//	}
//	type FederationPoolLeft struct {
//	    Node   common.Address
//	    PoolId [32]byte
//	    Raw    types.Log
//	}
//	type FederationGenesisBootstrapped struct {
//	    Founder            common.Address
//	    PremineEarnedScore *big.Int
//	    PremineDonatedWei  *big.Int
//	    Raw                types.Log
//	}

// CreditLine is a creditor->debtor edge with running totals built up
// from CreditExtended and CreditRepaid events. Wei amounts are decimal
// strings to avoid JSON float precision loss; they are cumulative over
// events seen since the monitor started or since the BackfillFrom origin.
type CreditLine struct {
	Creditor       string    `json:"creditor"`
	Debtor         string    `json:"debtor"`
	ExtendedWei    string    `json:"extended_wei"`
	RepaidWei      string    `json:"repaid_wei"`
	LastEventAt    time.Time `json:"last_event_at"`
	LastEventBlock uint64    `json:"last_event_block"`
	LastEventTx    string    `json:"last_event_tx,omitempty"`
}

// CreditPolicy is per-creditor policy from CreditPolicySet. The latest
// observed policy wins.
type CreditPolicy struct {
	Creditor         string    `json:"creditor"`
	PerNodeMaxWei    string    `json:"per_node_max_wei"`
	TotalExposureWei string    `json:"total_exposure_wei"`
	SetAt            time.Time `json:"set_at"`
	SetBlock         uint64    `json:"set_block"`
	SetTx            string    `json:"set_tx,omitempty"`
}

// ReputationSnapshot is per-node reputation aggregated from RepUpdated
// (latest absolute EarnedScore + DefaultCount), DonationCredited (running
// sum), and IdentityBurnTriggered (latched).
type ReputationSnapshot struct {
	Node              string    `json:"node"`
	EarnedScore       string    `json:"earned_score"`
	DefaultCount      uint32    `json:"default_count"`
	DonationsTotalWei string    `json:"donations_total_wei"`
	Burned            bool      `json:"burned"`
	BurnedAt          time.Time `json:"burned_at,omitempty"`
	BurnedTx          string    `json:"burned_tx,omitempty"`
	LastEventAt       time.Time `json:"last_event_at"`
	LastEventBlock    uint64    `json:"last_event_block"`
}

// Pool is per-pool state from PoolRegistered + PoolJoined / PoolLeft.
// Members is the current member list (add on Join, remove on Leave).
// MemberCount mirrors len(Members) for callers consuming /pools JSON.
type Pool struct {
	PoolID       string    `json:"pool_id"`
	Operator     string    `json:"operator"`
	TaxBps       uint16    `json:"tax_bps"`
	Members      []string  `json:"members"`
	MemberCount  int       `json:"member_count"`
	RegisteredAt time.Time `json:"registered_at"`
	RegisteredTx string    `json:"registered_tx,omitempty"`
}

// Snapshot is the aggregate observability view returned to callers that
// want every state map in one struct.
type Snapshot struct {
	CreditLines    []CreditLine         `json:"credit_lines"`
	CreditPolicies []CreditPolicy       `json:"credit_policies"`
	Reputations    []ReputationSnapshot `json:"reputations"`
	Pools          []Pool               `json:"pools"`
}

// Monitor subscribes to the Federation contract's primary events and
// exposes observability surfaces: a Prometheus registry, snapshot
// accessors, and helpers consumed by the HTTP handlers in http.go.
//
// Construct via New; call Start once with a ctx; call Stop on shutdown.
// Errors() returns a channel of async subscription errors that the
// caller must drain.
type Monitor struct {
	base *eventindexer.Base

	// Prometheus
	creditExtendedWei  prometheus.Counter
	creditRepaidWei    prometheus.Counter
	donationsCreditWei prometheus.Counter
	reputationUpdates  prometheus.Counter
	identityBurns      prometheus.Counter
	poolRegistrations  prometheus.Counter
	poolJoins          prometheus.Counter
	poolLeaves         prometheus.Counter

	// State
	mu          sync.RWMutex
	creditLines map[string]*CreditLine         // key = creditor + ":" + debtor
	policies    map[string]*CreditPolicy       // key = creditor
	reps        map[string]*ReputationSnapshot // key = node
	pools       map[string]*Pool               // key = pool ID hex
}

// New constructs a Monitor bound to client. The constructor never
// touches the network; it is safe to call before the chain is up.
func New(client *eth.Client) *Monitor {
	base := eventindexer.NewBase(eventindexer.Config{
		Client:                     client,
		Namespace:                  "federationmonitor",
		SecondsSinceLastMetricName: "adamaton_federation_seconds_since_last_event",
		SecondsSinceLastMetricHelp: "Seconds since the most recent Federation event of any kind; -1 if none seen yet.",
		RPCReachableMetricName:     "adamaton_federation_rpc_reachable",
		RPCReachableMetricHelp:     "1 if the most recent HealthCheck reached the RPC, 0 otherwise.",
	})
	m := &Monitor{
		base:        base,
		creditLines: make(map[string]*CreditLine),
		policies:    make(map[string]*CreditPolicy),
		reps:        make(map[string]*ReputationSnapshot),
		pools:       make(map[string]*Pool),
	}
	// Counter values are float64; wei is uint256. We downcast via
	// big.Int -> float64, which silently loses precision above 2^53.
	// v1.0 credit lines are well under that boundary (see doc.go).
	m.creditExtendedWei = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_federation_credit_extended_wei_total",
		Help: "Running sum of wei extended via Federation.CreditExtended events observed since monitor start. Float64 — precision loss above 2^53 wei.",
	})
	m.creditRepaidWei = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_federation_credit_repaid_wei_total",
		Help: "Running sum of wei repaid via Federation.CreditRepaid events observed since monitor start. Float64 — precision loss above 2^53 wei.",
	})
	m.donationsCreditWei = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_federation_donations_credited_wei_total",
		Help: "Running sum of wei credited via Federation.DonationCredited events observed since monitor start. Float64 — precision loss above 2^53 wei.",
	})
	m.reputationUpdates = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_federation_reputation_updates_total",
		Help: "Count of Federation.RepUpdated events observed.",
	})
	m.identityBurns = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_federation_identity_burns_total",
		Help: "Count of Federation.IdentityBurnTriggered events observed.",
	})
	m.poolRegistrations = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_federation_pool_registrations_total",
		Help: "Count of Federation.PoolRegistered events observed.",
	})
	m.poolJoins = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_federation_pool_joins_total",
		Help: "Count of Federation.PoolJoined events observed.",
	})
	m.poolLeaves = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_federation_pool_leaves_total",
		Help: "Count of Federation.PoolLeft events observed.",
	})
	base.Registry().MustRegister(
		m.creditExtendedWei,
		m.creditRepaidWei,
		m.donationsCreditWei,
		m.reputationUpdates,
		m.identityBurns,
		m.poolRegistrations,
		m.poolJoins,
		m.poolLeaves,
	)
	return m
}

// Registry exposes the Prometheus registry so callers can hand it to
// promhttp.HandlerFor.
func (m *Monitor) Registry() *prometheus.Registry { return m.base.Registry() }

// Errors returns the async error channel. Drain in a goroutine; the
// channel is closed by Stop.
func (m *Monitor) Errors() <-chan error { return m.base.Errors() }

// Start subscribes to all ten Federation events the monitor consumes
// and spawns one consumer goroutine per subscription. Returns the first
// setup error verbatim.
//
// Re-calling Start while already running is a no-op.
func (m *Monitor) Start(ctx context.Context) error {
	fed, err := m.base.Client().Federation()
	if err != nil {
		return fmt.Errorf("federationmonitor: bind federation: %w", err)
	}
	watchStart, err := eventindexer.LatestWatchStart(ctx, m.base.Client().RPC())
	if err != nil {
		return fmt.Errorf("federationmonitor: watch start block: %w", err)
	}
	watchOpts := func(runCtx context.Context) *bind.WatchOpts {
		start := watchStart
		return &bind.WatchOpts{Context: runCtx, Start: &start}
	}

	setups := []eventindexer.SetupFunc{
		func(runCtx context.Context) error {
			return m.subscribeCreditExtended(runCtx, fed, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeCreditPolicySet(runCtx, fed, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeCreditRepaid(runCtx, fed, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeDonationCredited(runCtx, fed, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeRepUpdated(runCtx, fed, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeIdentityBurnTriggered(runCtx, fed, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribePoolRegistered(runCtx, fed, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribePoolJoined(runCtx, fed, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribePoolLeft(runCtx, fed, watchOpts(runCtx))
		},
		func(runCtx context.Context) error {
			return m.subscribeGenesisBootstrapped(runCtx, fed, watchOpts(runCtx))
		},
	}
	return m.base.Start(ctx, setups)
}

// BackfillFrom replays Federation-contract events from fromBlock through
// the chain's latest block, invoking the same handle* callbacks that live
// subscriptions use. Idempotent for already-seen keys (later writes win;
// running totals accumulate).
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
		return fmt.Errorf("federationmonitor: nil client")
	}
	fed, err := client.Federation()
	if err != nil {
		return fmt.Errorf("federationmonitor: bind federation: %w", err)
	}
	return eventindexer.BackfillChunks(ctx, client.RPC(), fromBlock, func(opts *bind.FilterOpts) error {
		if err := m.backfillCreditExtended(fed, opts); err != nil {
			return err
		}
		if err := m.backfillCreditPolicySet(fed, opts); err != nil {
			return err
		}
		if err := m.backfillCreditRepaid(fed, opts); err != nil {
			return err
		}
		if err := m.backfillDonationCredited(fed, opts); err != nil {
			return err
		}
		if err := m.backfillRepUpdated(fed, opts); err != nil {
			return err
		}
		if err := m.backfillIdentityBurnTriggered(fed, opts); err != nil {
			return err
		}
		if err := m.backfillPoolRegistered(fed, opts); err != nil {
			return err
		}
		if err := m.backfillPoolJoined(fed, opts); err != nil {
			return err
		}
		if err := m.backfillPoolLeft(fed, opts); err != nil {
			return err
		}
		if err := m.backfillGenesisBootstrapped(fed, opts); err != nil {
			return err
		}
		return nil
	})
}

// Stop cancels the subscription context and waits for goroutines to
// drain. Idempotent — calling Stop twice is safe.
func (m *Monitor) Stop() { m.base.Stop() }

// CreditLines returns a copied snapshot of currently-observed credit-line
// totals. Safe to call concurrently with event ingestion.
func (m *Monitor) CreditLines() []CreditLine {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]CreditLine, 0, len(m.creditLines))
	for _, c := range m.creditLines {
		out = append(out, *c)
	}
	return out
}

// CreditPolicies returns a copied snapshot of the latest CreditPolicySet
// per creditor. Safe to call concurrently with event ingestion.
func (m *Monitor) CreditPolicies() []CreditPolicy {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]CreditPolicy, 0, len(m.policies))
	for _, p := range m.policies {
		out = append(out, *p)
	}
	return out
}

// Reputations returns a copied snapshot of per-node reputation state.
// Safe to call concurrently with event ingestion.
func (m *Monitor) Reputations() []ReputationSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]ReputationSnapshot, 0, len(m.reps))
	for _, r := range m.reps {
		// Defensive copy of slices isn't required here — the struct has
		// no slice fields. But Members in Pool does, so be careful there.
		out = append(out, *r)
	}
	return out
}

// Pools returns a copied snapshot of currently-tracked pool state.
// Members slices are deep-copied so callers can mutate without racing
// the monitor.
func (m *Monitor) Pools() []Pool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Pool, 0, len(m.pools))
	for _, p := range m.pools {
		cp := *p
		if p.Members != nil {
			cp.Members = append([]string(nil), p.Members...)
		}
		out = append(out, cp)
	}
	return out
}

// Snapshot returns the union of CreditLines / CreditPolicies /
// Reputations / Pools in one struct.
func (m *Monitor) Snapshot() Snapshot {
	return Snapshot{
		CreditLines:    m.CreditLines(),
		CreditPolicies: m.CreditPolicies(),
		Reputations:    m.Reputations(),
		Pools:          m.Pools(),
	}
}

// SecondsSinceLastEvent returns time since the most recent observed
// Federation event of any kind, or -1 if none have been seen.
func (m *Monitor) SecondsSinceLastEvent() float64 { return m.base.SecondsSinceLastEvent() }

// HealthCheck pings the RPC once via eth_blockNumber and caches the
// result for HTTP /health calls. Caller decides cadence; the embedded
// check inside the Monitor's lifecycle is not automatic.
//
// BlockNumber is the cheapest call that actually traverses the network —
// checking only the cached ChainID would mark a long-dead RPC healthy
// because chain ID is resolved once at dial time.
func (m *Monitor) HealthCheck(ctx context.Context) error { return m.base.HealthCheck(ctx) }

// ---------------------------------------------------------------------
// Live subscriptions
// ---------------------------------------------------------------------

func (m *Monitor) subscribeCreditExtended(ctx context.Context, fed *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationCreditExtended, 16)
	sub, err := fed.WatchCreditExtended(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: WatchCreditExtended: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, (<-chan *abigen.FederationCreditExtended)(sink), sub, m.handleCreditExtended)
	return nil
}

func (m *Monitor) subscribeCreditPolicySet(ctx context.Context, fed *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationCreditPolicySet, 16)
	sub, err := fed.WatchCreditPolicySet(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: WatchCreditPolicySet: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, (<-chan *abigen.FederationCreditPolicySet)(sink), sub, m.handleCreditPolicySet)
	return nil
}

func (m *Monitor) subscribeCreditRepaid(ctx context.Context, fed *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationCreditRepaid, 16)
	sub, err := fed.WatchCreditRepaid(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: WatchCreditRepaid: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, (<-chan *abigen.FederationCreditRepaid)(sink), sub, m.handleCreditRepaid)
	return nil
}

func (m *Monitor) subscribeDonationCredited(ctx context.Context, fed *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationDonationCredited, 16)
	sub, err := fed.WatchDonationCredited(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: WatchDonationCredited: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, (<-chan *abigen.FederationDonationCredited)(sink), sub, m.handleDonationCredited)
	return nil
}

func (m *Monitor) subscribeRepUpdated(ctx context.Context, fed *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationRepUpdated, 16)
	sub, err := fed.WatchRepUpdated(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: WatchRepUpdated: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, (<-chan *abigen.FederationRepUpdated)(sink), sub, m.handleRepUpdated)
	return nil
}

func (m *Monitor) subscribeIdentityBurnTriggered(ctx context.Context, fed *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationIdentityBurnTriggered, 16)
	sub, err := fed.WatchIdentityBurnTriggered(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: WatchIdentityBurnTriggered: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, (<-chan *abigen.FederationIdentityBurnTriggered)(sink), sub, m.handleIdentityBurnTriggered)
	return nil
}

func (m *Monitor) subscribePoolRegistered(ctx context.Context, fed *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationPoolRegistered, 16)
	sub, err := fed.WatchPoolRegistered(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: WatchPoolRegistered: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, (<-chan *abigen.FederationPoolRegistered)(sink), sub, m.handlePoolRegistered)
	return nil
}

func (m *Monitor) subscribePoolJoined(ctx context.Context, fed *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationPoolJoined, 16)
	sub, err := fed.WatchPoolJoined(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: WatchPoolJoined: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, (<-chan *abigen.FederationPoolJoined)(sink), sub, m.handlePoolJoined)
	return nil
}

func (m *Monitor) subscribePoolLeft(ctx context.Context, fed *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationPoolLeft, 16)
	sub, err := fed.WatchPoolLeft(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: WatchPoolLeft: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, (<-chan *abigen.FederationPoolLeft)(sink), sub, m.handlePoolLeft)
	return nil
}

func (m *Monitor) subscribeGenesisBootstrapped(ctx context.Context, fed *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationGenesisBootstrapped, 16)
	sub, err := fed.WatchGenesisBootstrapped(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: WatchGenesisBootstrapped: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, (<-chan *abigen.FederationGenesisBootstrapped)(sink), sub, m.handleGenesisBootstrapped)
	return nil
}

// ---------------------------------------------------------------------
// Backfill (Filter* iterators)
// ---------------------------------------------------------------------

func (m *Monitor) backfillCreditExtended(fed *abigen.Federation, opts *bind.FilterOpts) error {
	it, err := fed.FilterCreditExtended(opts, nil, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: FilterCreditExtended: %w", err)
	}
	defer it.Close()
	for it.Next() {
		m.handleCreditExtended(it.Event)
	}
	if err := it.Error(); err != nil {
		return fmt.Errorf("federationmonitor: iterate CreditExtended: %w", err)
	}
	return nil
}

func (m *Monitor) backfillCreditPolicySet(fed *abigen.Federation, opts *bind.FilterOpts) error {
	it, err := fed.FilterCreditPolicySet(opts, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: FilterCreditPolicySet: %w", err)
	}
	defer it.Close()
	for it.Next() {
		m.handleCreditPolicySet(it.Event)
	}
	if err := it.Error(); err != nil {
		return fmt.Errorf("federationmonitor: iterate CreditPolicySet: %w", err)
	}
	return nil
}

func (m *Monitor) backfillCreditRepaid(fed *abigen.Federation, opts *bind.FilterOpts) error {
	it, err := fed.FilterCreditRepaid(opts, nil, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: FilterCreditRepaid: %w", err)
	}
	defer it.Close()
	for it.Next() {
		m.handleCreditRepaid(it.Event)
	}
	if err := it.Error(); err != nil {
		return fmt.Errorf("federationmonitor: iterate CreditRepaid: %w", err)
	}
	return nil
}

func (m *Monitor) backfillDonationCredited(fed *abigen.Federation, opts *bind.FilterOpts) error {
	it, err := fed.FilterDonationCredited(opts, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: FilterDonationCredited: %w", err)
	}
	defer it.Close()
	for it.Next() {
		m.handleDonationCredited(it.Event)
	}
	if err := it.Error(); err != nil {
		return fmt.Errorf("federationmonitor: iterate DonationCredited: %w", err)
	}
	return nil
}

func (m *Monitor) backfillRepUpdated(fed *abigen.Federation, opts *bind.FilterOpts) error {
	it, err := fed.FilterRepUpdated(opts, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: FilterRepUpdated: %w", err)
	}
	defer it.Close()
	for it.Next() {
		m.handleRepUpdated(it.Event)
	}
	if err := it.Error(); err != nil {
		return fmt.Errorf("federationmonitor: iterate RepUpdated: %w", err)
	}
	return nil
}

func (m *Monitor) backfillIdentityBurnTriggered(fed *abigen.Federation, opts *bind.FilterOpts) error {
	it, err := fed.FilterIdentityBurnTriggered(opts, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: FilterIdentityBurnTriggered: %w", err)
	}
	defer it.Close()
	for it.Next() {
		m.handleIdentityBurnTriggered(it.Event)
	}
	if err := it.Error(); err != nil {
		return fmt.Errorf("federationmonitor: iterate IdentityBurnTriggered: %w", err)
	}
	return nil
}

func (m *Monitor) backfillPoolRegistered(fed *abigen.Federation, opts *bind.FilterOpts) error {
	it, err := fed.FilterPoolRegistered(opts, nil, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: FilterPoolRegistered: %w", err)
	}
	defer it.Close()
	for it.Next() {
		m.handlePoolRegistered(it.Event)
	}
	if err := it.Error(); err != nil {
		return fmt.Errorf("federationmonitor: iterate PoolRegistered: %w", err)
	}
	return nil
}

func (m *Monitor) backfillPoolJoined(fed *abigen.Federation, opts *bind.FilterOpts) error {
	it, err := fed.FilterPoolJoined(opts, nil, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: FilterPoolJoined: %w", err)
	}
	defer it.Close()
	for it.Next() {
		m.handlePoolJoined(it.Event)
	}
	if err := it.Error(); err != nil {
		return fmt.Errorf("federationmonitor: iterate PoolJoined: %w", err)
	}
	return nil
}

func (m *Monitor) backfillPoolLeft(fed *abigen.Federation, opts *bind.FilterOpts) error {
	it, err := fed.FilterPoolLeft(opts, nil, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: FilterPoolLeft: %w", err)
	}
	defer it.Close()
	for it.Next() {
		m.handlePoolLeft(it.Event)
	}
	if err := it.Error(); err != nil {
		return fmt.Errorf("federationmonitor: iterate PoolLeft: %w", err)
	}
	return nil
}

func (m *Monitor) backfillGenesisBootstrapped(fed *abigen.Federation, opts *bind.FilterOpts) error {
	it, err := fed.FilterGenesisBootstrapped(opts, nil)
	if err != nil {
		return fmt.Errorf("federationmonitor: FilterGenesisBootstrapped: %w", err)
	}
	defer it.Close()
	for it.Next() {
		m.handleGenesisBootstrapped(it.Event)
	}
	if err := it.Error(); err != nil {
		return fmt.Errorf("federationmonitor: iterate GenesisBootstrapped: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------
// Event handlers
// ---------------------------------------------------------------------

func (m *Monitor) handleCreditExtended(ev *abigen.FederationCreditExtended) {
	creditor := strings.ToLower(ev.Creditor.Hex())
	debtor := strings.ToLower(ev.Debtor.Hex())
	key := creditor + ":" + debtor
	now := time.Now().UTC()
	amt := safeBig(ev.WeiAmount)

	m.mu.Lock()
	c, ok := m.creditLines[key]
	if !ok {
		c = &CreditLine{
			Creditor:    creditor,
			Debtor:      debtor,
			ExtendedWei: "0",
			RepaidWei:   "0",
		}
		m.creditLines[key] = c
	}
	c.ExtendedWei = addDecimal(c.ExtendedWei, amt)
	c.LastEventAt = now
	c.LastEventBlock = ev.Raw.BlockNumber
	c.LastEventTx = ev.Raw.TxHash.Hex()
	m.mu.Unlock()

	m.base.RecordEvent(now)
	m.creditExtendedWei.Add(weiToFloat(amt))
}

func (m *Monitor) handleCreditPolicySet(ev *abigen.FederationCreditPolicySet) {
	creditor := strings.ToLower(ev.Creditor.Hex())
	now := time.Now().UTC()

	m.mu.Lock()
	p, ok := m.policies[creditor]
	if !ok {
		p = &CreditPolicy{Creditor: creditor}
		m.policies[creditor] = p
	}
	p.PerNodeMaxWei = safeBig(ev.PerNodeMaxWei).String()
	p.TotalExposureWei = safeBig(ev.TotalExposureWei).String()
	p.SetAt = now
	p.SetBlock = ev.Raw.BlockNumber
	p.SetTx = ev.Raw.TxHash.Hex()
	m.mu.Unlock()

	m.base.RecordEvent(now)
}

func (m *Monitor) handleCreditRepaid(ev *abigen.FederationCreditRepaid) {
	creditor := strings.ToLower(ev.Creditor.Hex())
	debtor := strings.ToLower(ev.Debtor.Hex())
	key := creditor + ":" + debtor
	now := time.Now().UTC()
	amt := safeBig(ev.WeiAmount)

	m.mu.Lock()
	c, ok := m.creditLines[key]
	if !ok {
		c = &CreditLine{
			Creditor:    creditor,
			Debtor:      debtor,
			ExtendedWei: "0",
			RepaidWei:   "0",
		}
		m.creditLines[key] = c
	}
	c.RepaidWei = addDecimal(c.RepaidWei, amt)
	c.LastEventAt = now
	c.LastEventBlock = ev.Raw.BlockNumber
	c.LastEventTx = ev.Raw.TxHash.Hex()
	m.mu.Unlock()

	m.base.RecordEvent(now)
	m.creditRepaidWei.Add(weiToFloat(amt))
}

func (m *Monitor) handleDonationCredited(ev *abigen.FederationDonationCredited) {
	node := strings.ToLower(ev.Node.Hex())
	now := time.Now().UTC()
	amt := safeBig(ev.WeiAmount)

	m.mu.Lock()
	r, ok := m.reps[node]
	if !ok {
		r = &ReputationSnapshot{
			Node:              node,
			EarnedScore:       "0",
			DonationsTotalWei: "0",
		}
		m.reps[node] = r
	}
	r.DonationsTotalWei = addDecimal(r.DonationsTotalWei, amt)
	r.LastEventAt = now
	r.LastEventBlock = ev.Raw.BlockNumber
	m.mu.Unlock()

	m.base.RecordEvent(now)
	m.donationsCreditWei.Add(weiToFloat(amt))
}

func (m *Monitor) handleRepUpdated(ev *abigen.FederationRepUpdated) {
	node := strings.ToLower(ev.Node.Hex())
	now := time.Now().UTC()

	m.mu.Lock()
	r, ok := m.reps[node]
	if !ok {
		r = &ReputationSnapshot{
			Node:              node,
			EarnedScore:       "0",
			DonationsTotalWei: "0",
		}
		m.reps[node] = r
	}
	// RepUpdated.NewEarnedScore is the absolute latest value, not a
	// delta — overwrite rather than accumulate.
	r.EarnedScore = safeBig(ev.NewEarnedScore).String()
	r.DefaultCount = ev.NewDefaultCount
	r.LastEventAt = now
	r.LastEventBlock = ev.Raw.BlockNumber
	m.mu.Unlock()

	m.base.RecordEvent(now)
	m.reputationUpdates.Inc()
}

func (m *Monitor) handleIdentityBurnTriggered(ev *abigen.FederationIdentityBurnTriggered) {
	node := strings.ToLower(ev.Node.Hex())
	now := time.Now().UTC()

	m.mu.Lock()
	r, ok := m.reps[node]
	if !ok {
		r = &ReputationSnapshot{
			Node:              node,
			EarnedScore:       "0",
			DonationsTotalWei: "0",
		}
		m.reps[node] = r
	}
	r.Burned = true
	r.BurnedAt = now
	r.BurnedTx = ev.Raw.TxHash.Hex()
	r.LastEventAt = now
	r.LastEventBlock = ev.Raw.BlockNumber
	m.mu.Unlock()

	m.base.RecordEvent(now)
	m.identityBurns.Inc()
}

func (m *Monitor) handlePoolRegistered(ev *abigen.FederationPoolRegistered) {
	poolID := hex.EncodeToString(ev.PoolId[:])
	now := time.Now().UTC()

	m.mu.Lock()
	p, ok := m.pools[poolID]
	if !ok {
		p = &Pool{
			PoolID:  poolID,
			Members: []string{},
		}
		m.pools[poolID] = p
	}
	p.Operator = strings.ToLower(ev.Operator.Hex())
	p.TaxBps = ev.TaxBps
	p.RegisteredAt = now
	p.RegisteredTx = ev.Raw.TxHash.Hex()
	m.mu.Unlock()

	m.base.RecordEvent(now)
	m.poolRegistrations.Inc()
}

func (m *Monitor) handlePoolJoined(ev *abigen.FederationPoolJoined) {
	poolID := hex.EncodeToString(ev.PoolId[:])
	node := strings.ToLower(ev.Node.Hex())
	now := time.Now().UTC()

	m.mu.Lock()
	p, ok := m.pools[poolID]
	if !ok {
		p = &Pool{
			PoolID:  poolID,
			Members: []string{},
		}
		m.pools[poolID] = p
	}
	// Append only if the node isn't already a member — guards against
	// duplicate-event replay during backfill+live overlap.
	already := false
	for _, existing := range p.Members {
		if existing == node {
			already = true
			break
		}
	}
	if !already {
		p.Members = append(p.Members, node)
	}
	p.MemberCount = len(p.Members)
	m.mu.Unlock()

	m.base.RecordEvent(now)
	m.poolJoins.Inc()
}

func (m *Monitor) handlePoolLeft(ev *abigen.FederationPoolLeft) {
	poolID := hex.EncodeToString(ev.PoolId[:])
	node := strings.ToLower(ev.Node.Hex())
	now := time.Now().UTC()

	m.mu.Lock()
	p, ok := m.pools[poolID]
	if !ok {
		// Leave with no prior Register/Join is anomalous but possible if
		// backfill starts past the Register block. Create the pool stub
		// so /pools still surfaces the event lineage; Members stays empty.
		p = &Pool{
			PoolID:  poolID,
			Members: []string{},
		}
		m.pools[poolID] = p
	}
	// Remove the first matching member entry; preserves order for the
	// remaining slice. No-op if the node isn't present.
	for i, member := range p.Members {
		if member == node {
			p.Members = append(p.Members[:i], p.Members[i+1:]...)
			break
		}
	}
	p.MemberCount = len(p.Members)
	m.mu.Unlock()

	m.base.RecordEvent(now)
	m.poolLeaves.Inc()
}

func (m *Monitor) handleGenesisBootstrapped(ev *abigen.FederationGenesisBootstrapped) {
	founder := strings.ToLower(ev.Founder.Hex())
	now := time.Now().UTC()
	premineScore := safeBig(ev.PremineEarnedScore)
	premineDonated := safeBig(ev.PremineDonatedWei)

	m.mu.Lock()
	r, ok := m.reps[founder]
	if !ok {
		r = &ReputationSnapshot{
			Node:              founder,
			EarnedScore:       "0",
			DonationsTotalWei: "0",
		}
		m.reps[founder] = r
	}
	// Treat genesis as authoritative for the founder's starting state.
	// RepUpdated semantics: EarnedScore is the absolute latest, so we
	// also overwrite here; DonatedVerified pre-mine is reflected as a
	// running-total entry on the donations counter (no separate event
	// per the contract — it's atomic with GenesisBootstrapped).
	r.EarnedScore = premineScore.String()
	r.DonationsTotalWei = addDecimal(r.DonationsTotalWei, premineDonated)
	r.LastEventAt = now
	r.LastEventBlock = ev.Raw.BlockNumber
	m.mu.Unlock()

	m.base.RecordEvent(now)
}

// ---------------------------------------------------------------------
// Helpers (lifted from ledgermonitor; re-defined locally per task spec)
// ---------------------------------------------------------------------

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
