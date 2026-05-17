package federation

import (
	"errors"
	"fmt"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// maxPoolTax is the inclusive upper bound on the operator-declared pool
// tax. The spec range is 0..0.1.
const maxPoolTax = 0.1

// RegisterPool creates a new pool with the given operator as its sole
// initial member. Returns the freshly minted PoolID.
func (e *Engine) RegisterPool(operator types.NodeID, params iface.PoolParams) (types.PoolID, error) {
	if operator == "" {
		return "", errors.New("federation: operator NodeID is empty")
	}
	if params.Tax < 0 || params.Tax > maxPoolTax {
		return "", fmt.Errorf("federation: tax %v outside [0, %v]", params.Tax, maxPoolTax)
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if existing, ok := e.nodeToPool[operator]; ok {
		return "", fmt.Errorf("federation: operator %q is already a member of pool %q", operator, existing)
	}

	e.poolSeq++
	id := types.PoolID(fmt.Sprintf("pool-%d", e.poolSeq))

	rec := &poolRecord{
		id:          id,
		operator:    operator,
		tax:         params.Tax,
		kycRequired: params.KYCRequired,
		members:     []types.NodeID{operator},
	}
	// Seed lastTier with the current computation so a follow-up
	// RecordSettlement only fires tier_change on a real transition.
	rec.lastTier = computeTier(rec.totalStake, len(rec.members), rec.volume)

	e.pools[id] = rec
	e.nodeToPool[operator] = id

	e.emitLocked(types.TelemetryEvent{
		Kind: "pool_create",
		Payload: map[string]any{
			"pool":     string(id),
			"operator": string(operator),
			"tax":      params.Tax,
		},
		At: time.Now(),
	})

	return id, nil
}

// JoinPool adds the engine's bound identity to the given pool. Errors
// if no identity is bound — use SetIdentity first or call JoinPoolAs.
func (e *Engine) JoinPool(pool types.PoolID, attestation []byte) error {
	e.mu.RLock()
	id := e.identity
	e.mu.RUnlock()
	if id == "" {
		return ErrIdentityUnbound
	}
	return e.JoinPoolAs(id, pool, attestation)
}

// JoinPoolAs adds a specific node to the given pool. Test-only helper;
// not part of the iface. The attestation is recorded as proof of intent;
// v0 accepts any non-empty byte slice.
func (e *Engine) JoinPoolAs(node types.NodeID, pool types.PoolID, attestation []byte) error {
	if node == "" {
		return errors.New("federation: node NodeID is empty")
	}
	if len(attestation) == 0 {
		return errors.New("federation: attestation is empty")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	rec, ok := e.pools[pool]
	if !ok {
		return fmt.Errorf("federation: pool %q not found", pool)
	}
	if existing, ok := e.nodeToPool[node]; ok {
		return fmt.Errorf("federation: node %q is already a member of pool %q", node, existing)
	}

	rec.members = append(rec.members, node)
	e.nodeToPool[node] = pool

	e.emitLocked(types.TelemetryEvent{
		Kind: "pool_join",
		Payload: map[string]any{
			"pool": string(pool),
			"node": string(node),
		},
		At: time.Now(),
	})

	return nil
}

// LeavePool removes the engine's bound identity from its pool. Errors
// if no identity is bound — use SetIdentity first or call LeavePoolAs.
func (e *Engine) LeavePool() error {
	e.mu.RLock()
	id := e.identity
	e.mu.RUnlock()
	if id == "" {
		return ErrIdentityUnbound
	}
	return e.LeavePoolAs(id)
}

// LeavePoolAs removes a specific node from whichever pool it currently
// belongs to and drops any pool endorsement. Test-only helper; not part
// of the iface.
func (e *Engine) LeavePoolAs(node types.NodeID) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	poolID, ok := e.nodeToPool[node]
	if !ok {
		return fmt.Errorf("federation: node %q is not in any pool", node)
	}
	rec, ok := e.pools[poolID]
	if !ok {
		// Inconsistent state — index points at a pool that doesn't exist.
		// Clean up the stale index entry and surface the error.
		delete(e.nodeToPool, node)
		return fmt.Errorf("federation: node %q indexed to missing pool %q", node, poolID)
	}

	// Remove node from members in place, preserving order.
	for i, m := range rec.members {
		if m == node {
			rec.members = append(rec.members[:i], rec.members[i+1:]...)
			break
		}
	}
	delete(e.nodeToPool, node)
	delete(e.endorsements, node)

	e.emitLocked(types.TelemetryEvent{
		Kind: "pool_leave",
		Payload: map[string]any{
			"pool": string(poolID),
			"node": string(node),
		},
		At: time.Now(),
	})

	return nil
}

// GetPool returns the public view of a pool, with tier and effective
// KYCRequired recomputed from current state.
func (e *Engine) GetPool(pool types.PoolID) (types.Pool, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	rec, ok := e.pools[pool]
	if !ok {
		return types.Pool{}, fmt.Errorf("federation: pool %q not found", pool)
	}
	return e.poolViewLocked(rec), nil
}

// PoolOf returns the PoolID a node currently belongs to, or ("", false)
// if the node is solo / unknown.
func (e *Engine) PoolOf(node types.NodeID) (types.PoolID, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	id, ok := e.nodeToPool[node]
	return id, ok
}

// PoolTaxRate returns the operator-declared tax for a pool. Returns 0 for
// an unknown pool so the orchestrator can call this safely for solo
// workers (where the answer is "no pool tax").
func (e *Engine) PoolTaxRate(pool types.PoolID) float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()

	rec, ok := e.pools[pool]
	if !ok {
		return 0
	}
	return rec.tax
}

// RecordSettlement adds a settled job's gross value to the pool's rolling
// volume counter and emits a tier_change event if the new volume crosses
// a tier boundary.
func (e *Engine) RecordSettlement(pool types.PoolID, value types.Money) error {
	if value <= 0 {
		return fmt.Errorf("federation: settlement value %d must be > 0", value)
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	rec, ok := e.pools[pool]
	if !ok {
		return fmt.Errorf("federation: pool %q not found", pool)
	}

	rec.volume += value
	newTier := computeTier(rec.totalStake, len(rec.members), rec.volume)
	if newTier != rec.lastTier {
		oldTier := rec.lastTier
		rec.lastTier = newTier
		e.emitLocked(types.TelemetryEvent{
			Kind: "tier_change",
			Payload: map[string]any{
				"pool":     string(pool),
				"old_tier": oldTier,
				"new_tier": newTier,
			},
			At: time.Now(),
		})
	}

	return nil
}
