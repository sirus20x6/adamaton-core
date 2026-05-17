package federation

import (
	"errors"
	"sync"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// ErrIdentityUnbound is returned by methods that operate on the engine's
// bound identity (JoinPool, LeavePool, SetPerClientCredit) when no
// identity has been set. Tests should call SetIdentity, or use the *As
// helpers that take an explicit node.
var ErrIdentityUnbound = errors.New("federation engine identity not bound; call SetIdentity or use *As helpers")

// SoloCap is the maximum EarnedScore a solo (non-pooled) node can apply
// toward its effective reputation cap. Pooled nodes can exceed this via
// pool endorsement. Configurable later; constant for v0.
const SoloCap int64 = 100

// telemetryCapacity is the max number of events the in-memory ring buffer
// holds before it begins evicting the oldest event on each emit.
const telemetryCapacity = 10000

// poolRecord is the engine-internal representation of a pool. The public
// type returned to callers is types.Pool, which is materialized from this
// record (with a freshly-computed tier) by GetPool.
type poolRecord struct {
	id          types.PoolID
	operator    types.NodeID
	tax         float64
	kycRequired bool // operator-declared; effective KYC may be forced on by tier >= 3
	members     []types.NodeID
	totalStake  types.Money // tracked via UpdatePoolStake (orchestrator-fed)
	volume      types.Money // 30-day rolling in spec; v0 keeps an unbounded counter
	lastTier    int         // last computed tier, used to detect transitions
}

// reputationRecord is the engine-internal representation of a node's
// reputation. The public type returned is types.Reputation, which is
// materialized by GetReputation. PoolEndorsement lives on the engine
// (indexed by node) and is folded in at materialization time.
type reputationRecord struct {
	earnedScore     int64
	donatedVerified types.Money
}

// Engine is the in-memory FederationEngine implementation. Construct with
// New(). All methods are safe for concurrent use.
//
// v1.0 tightening: methods that the on-chain contract attributes to
// msg.sender (JoinPool, LeavePool, SetPerClientCredit) no longer take
// a `node`/`client` arg. The engine resolves them against its bound
// identity. Tests that seed many nodes from one engine should use the
// *As helpers.
type Engine struct {
	mu sync.RWMutex

	identity types.NodeID

	// Pool registry
	pools      map[types.PoolID]*poolRecord
	nodeToPool map[types.NodeID]types.PoolID
	poolSeq    int64 // monotonically increasing for PoolID generation

	// Reputation
	reputations  map[types.NodeID]*reputationRecord
	endorsements map[types.NodeID]int64

	// Credit lines (v1.0). creditPolicies is indexed by creditor
	// (publisher). debts is creditor → debtor → outstanding gwei.
	// totalExposure mirrors the sum of a creditor's debts for O(1)
	// exposure checks on ConsumeCredit.
	creditPolicies map[types.NodeID]creditPolicy
	debts          map[types.NodeID]map[types.NodeID]types.Gwei
	totalExposure  map[types.NodeID]types.Gwei

	// Telemetry
	events []types.TelemetryEvent
}

// New returns a fresh FederationEngine with zero state.
func New() *Engine {
	return &Engine{
		pools:          make(map[types.PoolID]*poolRecord),
		nodeToPool:     make(map[types.NodeID]types.PoolID),
		reputations:    make(map[types.NodeID]*reputationRecord),
		endorsements:   make(map[types.NodeID]int64),
		creditPolicies: make(map[types.NodeID]creditPolicy),
		debts:          make(map[types.NodeID]map[types.NodeID]types.Gwei),
		totalExposure:  make(map[types.NodeID]types.Gwei),
		events:         make([]types.TelemetryEvent, 0, 64),
	}
}

// SetIdentity binds the engine to a node. JoinPool / LeavePool /
// SetPerClientCredit (the iface methods the on-chain contract attributes
// to msg.sender) resolve against this identity.
func (e *Engine) SetIdentity(node types.NodeID) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.identity = node
}

// Compile-time check that *Engine satisfies the FederationEngine contract.
var _ iface.FederationEngine = (*Engine)(nil)

// emitLocked appends an event to the ring buffer. The caller MUST hold the
// write lock. EmitEvent (the public surface) acquires the lock and then
// delegates here, as do internal call sites such as RegisterPool or
// OnAuditOutcome that mutate state and emit in the same critical section.
func (e *Engine) emitLocked(event types.TelemetryEvent) {
	if len(e.events) >= telemetryCapacity {
		// Drop the oldest event. Copy is O(n) but n is bounded at
		// telemetryCapacity and v0 doesn't push enough volume to care.
		copy(e.events, e.events[1:])
		e.events = e.events[:len(e.events)-1]
	}
	e.events = append(e.events, event)
}

// getOrInitRepLocked returns the rep record for node, creating a zero
// record if absent. Caller MUST hold the write lock.
func (e *Engine) getOrInitRepLocked(node types.NodeID) *reputationRecord {
	r, ok := e.reputations[node]
	if !ok {
		r = &reputationRecord{}
		e.reputations[node] = r
	}
	return r
}

// poolViewLocked materializes the public types.Pool view from a record,
// recomputing the current tier and the effective KYCRequired flag.
// Caller MUST hold at least a read lock.
func (e *Engine) poolViewLocked(p *poolRecord) types.Pool {
	tier := computeTier(p.totalStake, len(p.members), p.volume)
	members := make([]types.NodeID, len(p.members))
	copy(members, p.members)
	return types.Pool{
		ID:          p.id,
		Tier:        tier,
		Tax:         p.tax,
		Operator:    p.operator,
		Members:     members,
		KYCRequired: p.kycRequired || tier >= 3,
		TotalStake:  p.totalStake,
		Volume:      p.volume,
	}
}
