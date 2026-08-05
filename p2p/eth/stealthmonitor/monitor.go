package stealthmonitor

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
	"github.com/sirus20x6/adamaton-core/p2p/eth/eventindexer"
)

// DefaultRingCapacity is the in-memory cap on retained announcements.
// 1000 covers a comfortably-busy v1.x network without unbounded
// growth; persistent indexing is a v2 concern.
const DefaultRingCapacity = 1000

// Announcement is the JSON shape of one ERC-5564 Announce log. Field
// names match the cmd/adamaton-wallet stealth scan input format so
// `stealth scan --input` can consume /announcements verbatim.
type Announcement struct {
	SchemeID        uint8     `json:"scheme_id"`
	StealthAddress  string    `json:"stealth_address"`
	Caller          string    `json:"caller"`
	EphemeralPubKey string    `json:"ephemeral_pubkey"` // 0x-prefixed hex
	Metadata        string    `json:"metadata"`         // 0x-prefixed hex
	ObservedAt      time.Time `json:"observed_at"`
	Block           uint64    `json:"block"`
	Tx              string    `json:"tx"`
}

// Monitor subscribes to a deployed StealthAnnouncer's Announce events
// and serves them. Construct with New, call Start once, call Stop on
// shutdown. Errors() returns the async subscription error channel.
type Monitor struct {
	base          *eventindexer.Base
	announcerAddr common.Address
	ringCap       int

	// Prometheus
	announcementsObserved prometheus.Counter

	// State
	mu            sync.RWMutex
	ring          []Announcement // bounded; newest LAST
	totalObserved uint64         // monotonic — survives ring eviction
}

// Config bundles the inputs to New. Defaults are filled when zero.
type Config struct {
	Client        *eth.Client
	AnnouncerAddr common.Address // required; 0x...
	RingCapacity  int            // 0 → DefaultRingCapacity
}

// New constructs a Monitor. The constructor never touches the network.
func New(cfg Config) (*Monitor, error) {
	if cfg.Client == nil {
		return nil, fmt.Errorf("stealthmonitor: Client is required")
	}
	if cfg.AnnouncerAddr == (common.Address{}) {
		return nil, fmt.Errorf("stealthmonitor: AnnouncerAddr is required")
	}
	cap := cfg.RingCapacity
	if cap <= 0 {
		cap = DefaultRingCapacity
	}

	base := eventindexer.NewBase(eventindexer.Config{
		Client:                     cfg.Client,
		Namespace:                  "stealthmonitor",
		SecondsSinceLastMetricName: "adamaton_stealth_seconds_since_last_event",
		SecondsSinceLastMetricHelp: "Seconds since the most recent StealthAnnouncer event; -1 if none seen yet.",
		RPCReachableMetricName:     "adamaton_stealth_rpc_reachable",
		RPCReachableMetricHelp:     "1 if the most recent HealthCheck reached the RPC, 0 otherwise.",
	})

	m := &Monitor{
		base:          base,
		announcerAddr: cfg.AnnouncerAddr,
		ringCap:       cap,
		ring:          make([]Announcement, 0, cap),
	}
	m.announcementsObserved = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "adamaton_stealth_announcements_total",
		Help: "Count of StealthAnnouncer.Announce events observed since monitor start (NOT capped at ring capacity).",
	})
	base.Registry().MustRegister(m.announcementsObserved)
	return m, nil
}

// Registry exposes the Prometheus registry for promhttp.HandlerFor.
func (m *Monitor) Registry() *prometheus.Registry { return m.base.Registry() }

// Errors returns the async error channel from the underlying base.
// Drain in a goroutine; the channel is closed by Stop.
func (m *Monitor) Errors() <-chan error { return m.base.Errors() }

// HealthCheck delegates to the base; safe to call from a poller.
func (m *Monitor) HealthCheck(ctx context.Context) error { return m.base.HealthCheck(ctx) }

// AnnouncerAddress returns the address this monitor is bound to.
// Useful for /health introspection or operator logs.
func (m *Monitor) AnnouncerAddress() common.Address { return m.announcerAddr }

// Announcements returns a copied snapshot of the current ring (oldest
// first). Safe to call concurrently with ingestion.
func (m *Monitor) Announcements() []Announcement {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Announcement, len(m.ring))
	copy(out, m.ring)
	return out
}

// TotalObserved returns the monotonic count of announcements seen
// since the monitor started — survives ring eviction.
func (m *Monitor) TotalObserved() uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.totalObserved
}

// Start subscribes to StealthAnnouncer.Announce events. Re-calling
// while already running is a no-op.
func (m *Monitor) Start(ctx context.Context) error {
	announcer, err := m.bindAnnouncer()
	if err != nil {
		return err
	}
	watchStart, err := eventindexer.LatestWatchStart(ctx, m.base.Client().RPC())
	if err != nil {
		return fmt.Errorf("stealthmonitor: watch start block: %w", err)
	}
	watchOpts := func(runCtx context.Context) *bind.WatchOpts {
		start := watchStart
		return &bind.WatchOpts{Context: runCtx, Start: &start}
	}
	setups := []eventindexer.SetupFunc{
		func(runCtx context.Context) error {
			return m.subscribeAnnounce(runCtx, announcer, watchOpts(runCtx))
		},
	}
	return m.base.Start(ctx, setups)
}

// Stop cancels the subscription and waits for the consumer goroutine
// to drain. Idempotent.
func (m *Monitor) Stop() { m.base.Stop() }

// BackfillFrom replays Announce events from fromBlock through the
// chain head via FilterLogs (no WS required). Idempotent: re-running
// past events just re-applies them to the ring in observed order, so
// the newest events at the tail are correct. Must NOT be called
// after Start (see Base.RefuseIfStarted).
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
		return fmt.Errorf("stealthmonitor: nil client")
	}
	announcer, err := abigen.NewStealthAnnouncer(m.announcerAddr, client.RPC())
	if err != nil {
		return err
	}
	return eventindexer.BackfillChunks(ctx, client.RPC(), fromBlock, func(opts *bind.FilterOpts) error {
		it, err := announcer.FilterAnnounce(opts, nil, nil, nil)
		if err != nil {
			return fmt.Errorf("stealthmonitor: FilterAnnounce: %w", err)
		}
		defer it.Close()
		for it.Next() {
			m.handleAnnounce(it.Event)
		}
		if err := it.Error(); err != nil {
			return fmt.Errorf("stealthmonitor: FilterAnnounce iterator: %w", err)
		}
		return nil
	})
}

func (m *Monitor) bindAnnouncer() (*abigen.StealthAnnouncer, error) {
	return abigen.NewStealthAnnouncer(m.announcerAddr, m.base.Client().RPC())
}

func (m *Monitor) subscribeAnnounce(ctx context.Context, a *abigen.StealthAnnouncer, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.StealthAnnouncerAnnounce, 16)
	sub, err := a.WatchAnnounce(opts, sink, nil, nil, nil)
	if err != nil {
		return fmt.Errorf("stealthmonitor: WatchAnnounce: %w", err)
	}
	eventindexer.SubscribeLoop(m.base, ctx, (<-chan *abigen.StealthAnnouncerAnnounce)(sink), sub, m.handleAnnounce)
	return nil
}

// handleAnnounce ingests one Announce event. Called for both live
// subscriptions and backfill; the ring + Prometheus counter are the
// same data path either way.
func (m *Monitor) handleAnnounce(ev *abigen.StealthAnnouncerAnnounce) {
	if ev == nil {
		return
	}
	// Solidity uint256 schemeId maps to *big.Int in Go; cast safely
	// to uint8 for the JSON shape (currently only 0x01 is defined;
	// higher schemes would land here untruncated only when the
	// JSON shape grows).
	var schemeID uint8
	if ev.SchemeId != nil && ev.SchemeId.IsUint64() {
		s := ev.SchemeId.Uint64()
		if s <= 0xff {
			schemeID = uint8(s)
		}
	}
	a := Announcement{
		SchemeID:        schemeID,
		StealthAddress:  strings.ToLower(ev.StealthAddress.Hex()),
		Caller:          strings.ToLower(ev.Caller.Hex()),
		EphemeralPubKey: "0x" + hex.EncodeToString(ev.EphemeralPubKey),
		Metadata:        "0x" + hex.EncodeToString(ev.Metadata),
		ObservedAt:      time.Now().UTC(),
		Block:           ev.Raw.BlockNumber,
		Tx:              ev.Raw.TxHash.Hex(),
	}

	m.mu.Lock()
	if len(m.ring) >= m.ringCap {
		// Drop oldest by shifting; the ring is small (default 1000),
		// so the cost is negligible compared to RPC overhead per
		// event. If profiling shows otherwise, swap for a head/tail
		// index pair.
		copy(m.ring, m.ring[1:])
		m.ring = m.ring[:m.ringCap-1]
	}
	m.ring = append(m.ring, a)
	m.totalObserved++
	m.mu.Unlock()

	m.announcementsObserved.Inc()
	m.base.RecordEvent(a.ObservedAt)
}
