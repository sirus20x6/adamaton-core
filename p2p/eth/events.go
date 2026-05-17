package eth

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"

	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
)

// EventSubscriber wires an *eth.Client to a *Cache, watching the four v1.0
// contracts (Ledger, Federation, Audit) and invalidating cache keys when
// chain events fire. v1.0 is intentionally simple: one goroutine per event
// sink, all driven by the abigen-generated Watch* helpers.
//
// Cache-key conventions (must match what the ledger/federation/audit adapters
// use when populating the cache):
//
//	"ledger:stake:<node-hex>"       -> Stake info for node (free + locked)
//	"ledger:joblock:<jobId-hex>"    -> Per-job lock amount
//	"ledger:reserve"                -> Insurance reserve total
//	"fed:rep:<node-hex>"            -> Reputation
//	"fed:debt:<creditor>:<debtor>"  -> Outstanding credit
//	"fed:pool:<poolId-hex>"         -> Pool metadata
//	"fed:poolof:<node-hex>"         -> Pool membership reverse lookup
//	"audit:outcome:<jobId-hex>"     -> Audit outcome state
//
// Subscription transport: the underlying ethclient.Client's WatchLogs is what
// the abigen Watch* helpers ride on. Over a plain HTTP endpoint go-ethereum
// implements that via filter polling, which works but is high-latency; for
// production deploys point Client at a WebSocket RPC (ws://, wss://) so the
// subscriptions ride on a real eth_subscribe push channel. Start surfaces
// the first setup error verbatim — including the "notifications not
// supported" error that some HTTP-only providers return.
type EventSubscriber struct {
	client *Client
	cache  *Cache

	startMu  sync.Mutex
	started  bool
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	errors   chan error
	stopOnce sync.Once
}

// NewEventSubscriber returns a subscriber bound to the given client + cache.
// Passing nil for either is allowed at construction time but Start will
// return an error in that case.
func NewEventSubscriber(c *Client, cache *Cache) *EventSubscriber {
	return &EventSubscriber{
		client: c,
		cache:  cache,
		errors: make(chan error, 16),
	}
}

// Errors returns a read-only channel of async subscription errors. Callers
// must drain it; the channel is closed only after Stop returns. The channel
// is non-nil even when Start has not been called.
func (s *EventSubscriber) Errors() <-chan error {
	return s.errors
}

// Start kicks off goroutines for each watched event. It returns the first
// error encountered while setting up subscriptions; on success it returns nil
// immediately and the watches run until Stop is called.
//
// If Start has already been called successfully, calling it again returns
// nil without re-subscribing (subsequent calls are a no-op until Stop).
func (s *EventSubscriber) Start(ctx context.Context) error {
	s.startMu.Lock()
	defer s.startMu.Unlock()
	if s.started {
		return nil
	}
	if s.client == nil {
		return fmt.Errorf("%w: events: nil client", ErrRPC)
	}
	if s.cache == nil {
		return fmt.Errorf("%w: events: nil cache", ErrRPC)
	}

	ledger, err := s.client.Ledger()
	if err != nil {
		return fmt.Errorf("events: bind Ledger: %w", err)
	}
	federation, err := s.client.Federation()
	if err != nil {
		return fmt.Errorf("events: bind Federation: %w", err)
	}
	audit, err := s.client.Audit()
	if err != nil {
		return fmt.Errorf("events: bind Audit: %w", err)
	}

	runCtx, cancel := context.WithCancel(ctx)
	watchOpts := &bind.WatchOpts{Context: runCtx}

	// Each subscribe* helper sets up its sink + go-ethereum subscription, spawns
	// a goroutine, and returns the first setup error verbatim. If any fails,
	// we cancel and roll back already-started goroutines.
	setups := []func() error{
		func() error { return s.subscribeStakeDeposited(runCtx, ledger, watchOpts) },
		func() error { return s.subscribeStakeWithdrawn(runCtx, ledger, watchOpts) },
		func() error { return s.subscribeStakeLocked(runCtx, ledger, watchOpts) },
		func() error { return s.subscribeJobSlashed(runCtx, ledger, watchOpts) },
		func() error { return s.subscribeJobSettled(runCtx, ledger, watchOpts) },
		func() error { return s.subscribeRepUpdated(runCtx, federation, watchOpts) },
		func() error { return s.subscribeCreditExtended(runCtx, federation, watchOpts) },
		func() error { return s.subscribeCreditRepaid(runCtx, federation, watchOpts) },
		func() error { return s.subscribePoolRegistered(runCtx, federation, watchOpts) },
		func() error { return s.subscribeOutcomePosted(runCtx, audit, watchOpts) },
		func() error { return s.subscribeOutcomeFinalized(runCtx, audit, watchOpts) },
	}
	for _, setup := range setups {
		if err := setup(); err != nil {
			cancel()
			s.wg.Wait()
			return err
		}
	}

	s.cancel = cancel
	s.started = true
	return nil
}

// Stop cancels the subscription context and waits for goroutines to drain.
// Idempotent: safe to call multiple times. After Stop returns, the Errors
// channel is closed.
func (s *EventSubscriber) Stop() {
	s.stopOnce.Do(func() {
		s.startMu.Lock()
		if s.cancel != nil {
			s.cancel()
		}
		s.startMu.Unlock()
		s.wg.Wait()
		close(s.errors)
	})
}

// emitErr forwards a non-nil error to the subscriber's error channel.
// Non-blocking: drops the error if the channel buffer is full (callers should
// drain promptly).
func (s *EventSubscriber) emitErr(err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	select {
	case s.errors <- err:
	default:
	}
}

// --- Ledger ---

func (s *EventSubscriber) subscribeStakeDeposited(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerStakeDeposited, 8)
	sub, err := l.WatchStakeDeposited(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("events: WatchStakeDeposited: %w", err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				s.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				s.cache.Invalidate("ledger:stake:" + ev.Node.Hex())
			}
		}
	}()
	return nil
}

func (s *EventSubscriber) subscribeStakeWithdrawn(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerStakeWithdrawn, 8)
	sub, err := l.WatchStakeWithdrawn(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("events: WatchStakeWithdrawn: %w", err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				s.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				s.cache.Invalidate("ledger:stake:" + ev.Node.Hex())
			}
		}
	}()
	return nil
}

func (s *EventSubscriber) subscribeStakeLocked(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerStakeLocked, 8)
	// indexed filters: jobId, worker, publisher. Pass nil to receive everything.
	sub, err := l.WatchStakeLocked(opts, sink, nil, nil, nil)
	if err != nil {
		return fmt.Errorf("events: WatchStakeLocked: %w", err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				s.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				// Both legs of the trade have their balance affected by the lock.
				s.cache.Invalidate("ledger:stake:" + ev.Worker.Hex())
				s.cache.Invalidate("ledger:stake:" + ev.Publisher.Hex())
				s.cache.Invalidate("ledger:joblock:" + hexBytes(ev.JobId[:]))
			}
		}
	}()
	return nil
}

func (s *EventSubscriber) subscribeJobSlashed(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerJobSlashed, 8)
	sub, err := l.WatchJobSlashed(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("events: WatchJobSlashed: %w", err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				s.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				s.cache.Invalidate("ledger:joblock:" + hexBytes(ev.JobId[:]))
				s.cache.Invalidate("ledger:reserve")
			}
		}
	}()
	return nil
}

func (s *EventSubscriber) subscribeJobSettled(ctx context.Context, l *abigen.Ledger, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.LedgerJobSettled, 8)
	sub, err := l.WatchJobSettled(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("events: WatchJobSettled: %w", err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				s.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				s.cache.Invalidate("ledger:joblock:" + hexBytes(ev.JobId[:]))
				s.cache.Invalidate("ledger:stake:" + ev.Worker.Hex())
				s.cache.Invalidate("ledger:reserve")
			}
		}
	}()
	return nil
}

// --- Federation ---

func (s *EventSubscriber) subscribeRepUpdated(ctx context.Context, f *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationRepUpdated, 8)
	sub, err := f.WatchRepUpdated(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("events: WatchRepUpdated: %w", err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				s.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				s.cache.Invalidate("fed:rep:" + ev.Node.Hex())
			}
		}
	}()
	return nil
}

func (s *EventSubscriber) subscribeCreditExtended(ctx context.Context, f *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationCreditExtended, 8)
	sub, err := f.WatchCreditExtended(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("events: WatchCreditExtended: %w", err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				s.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				s.cache.Invalidate("fed:debt:" + ev.Creditor.Hex() + ":" + ev.Debtor.Hex())
			}
		}
	}()
	return nil
}

func (s *EventSubscriber) subscribeCreditRepaid(ctx context.Context, f *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationCreditRepaid, 8)
	sub, err := f.WatchCreditRepaid(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("events: WatchCreditRepaid: %w", err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				s.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				s.cache.Invalidate("fed:debt:" + ev.Creditor.Hex() + ":" + ev.Debtor.Hex())
			}
		}
	}()
	return nil
}

func (s *EventSubscriber) subscribePoolRegistered(ctx context.Context, f *abigen.Federation, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.FederationPoolRegistered, 8)
	sub, err := f.WatchPoolRegistered(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("events: WatchPoolRegistered: %w", err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				s.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				s.cache.Invalidate("fed:pool:" + hexBytes(ev.PoolId[:]))
				s.cache.Invalidate("fed:poolof:" + ev.Operator.Hex())
			}
		}
	}()
	return nil
}

// --- Audit ---

func (s *EventSubscriber) subscribeOutcomePosted(ctx context.Context, a *abigen.Audit, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.AuditOutcomePosted, 8)
	sub, err := a.WatchOutcomePosted(opts, sink, nil, nil)
	if err != nil {
		return fmt.Errorf("events: WatchOutcomePosted: %w", err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				s.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				s.cache.Invalidate("audit:outcome:" + hexBytes(ev.JobId[:]))
			}
		}
	}()
	return nil
}

func (s *EventSubscriber) subscribeOutcomeFinalized(ctx context.Context, a *abigen.Audit, opts *bind.WatchOpts) error {
	sink := make(chan *abigen.AuditOutcomeFinalized, 8)
	sub, err := a.WatchOutcomeFinalized(opts, sink, nil)
	if err != nil {
		return fmt.Errorf("events: WatchOutcomeFinalized: %w", err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer sub.Unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-sub.Err():
				s.emitErr(err)
				return
			case ev := <-sink:
				if ev == nil {
					continue
				}
				s.cache.Invalidate("audit:outcome:" + hexBytes(ev.JobId[:]))
			}
		}
	}()
	return nil
}

// hexBytes returns a 0x-prefixed lowercase hex string for a fixed-size hash.
// Matches the convention used by common.Hash.Hex() but works on [32]byte
// slices passed directly from abigen-generated event structs.
func hexBytes(b []byte) string {
	return "0x" + hex.EncodeToString(b)
}
