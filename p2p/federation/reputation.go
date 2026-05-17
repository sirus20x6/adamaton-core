package federation

import (
	"errors"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// GetReputation returns a value copy of the reputation record for node.
//
// If the node has never been seen, a zero record is lazily initialized and
// returned (no error). The returned types.Reputation is a snapshot:
// mutating it does not affect engine state. The PoolEndorsement field is
// populated from the engine's endorsement index for the node (0 if none).
func (e *Engine) GetReputation(node types.NodeID) (types.Reputation, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	rec := e.getOrInitRepLocked(node)
	return types.Reputation{
		NodeID:          node,
		EarnedScore:     rec.earnedScore,
		DonatedVerified: rec.donatedVerified,
		PoolEndorsement: e.endorsements[node],
	}, nil
}

// AddDonationCredit increments node's verified-donated compute total by
// verifiedValue. Used to raise the donation-derived ceiling on the
// effective reputation cap. Emits a donation_credit_added event.
func (e *Engine) AddDonationCredit(node types.NodeID, verifiedValue types.Money) error {
	if node == "" {
		return errors.New("federation: AddDonationCredit: empty node")
	}
	if verifiedValue <= 0 {
		return errors.New("federation: AddDonationCredit: verifiedValue must be > 0")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	rec := e.getOrInitRepLocked(node)
	rec.donatedVerified += verifiedValue

	e.emitLocked(types.TelemetryEvent{
		Kind: "donation_credit_added",
		Payload: map[string]any{
			"node":  node,
			"value": verifiedValue,
		},
		At: time.Now(),
	})
	return nil
}

// OnAuditOutcome applies an audit outcome to the affected worker's
// reputation. Pass=true increments EarnedScore by 1; Pass=false decrements
// by 10 with a floor of 0. Always emits an audit_outcome_processed event.
//
// TEMP-V0 ATTRIBUTION GAP: types.AuditOutcome does not carry the worker's
// NodeID, and this engine has no job→worker mapping. Until the interface
// is revised, OnAuditOutcome treats outcome.Verifiers[0] as the worker by
// convention — the orchestrator (which owns the job→worker map) MUST
// arrange the call so this holds. When Verifiers is empty there is nothing
// to attribute, so we emit and return.
// TODO(p2p): extend types.AuditOutcome with an explicit Worker NodeID and
// drop the Verifiers[0] convention.
func (e *Engine) OnAuditOutcome(outcome types.AuditOutcome) error {
	if outcome.JobID == "" {
		return errors.New("federation: OnAuditOutcome: empty JobID")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	emit := func() {
		e.emitLocked(types.TelemetryEvent{
			Kind: "audit_outcome_processed",
			Payload: map[string]any{
				"audit_id": outcome.ID,
				"job_id":   outcome.JobID,
				"pass":     outcome.Pass,
				"severity": outcome.Severity,
			},
			At: time.Now(),
		})
	}

	if len(outcome.Verifiers) == 0 {
		// Nothing to attribute. Still surface the event so observers see
		// the audit completed.
		emit()
		return nil
	}

	worker := outcome.Verifiers[0] // TEMP-V0 convention; see godoc above.
	rec := e.getOrInitRepLocked(worker)
	if outcome.Pass {
		rec.earnedScore += 1
	} else {
		rec.earnedScore -= 10
		if rec.earnedScore < 0 {
			rec.earnedScore = 0
		}
	}
	emit()
	return nil
}

// EffectiveReputationCap returns the maximum reputation-derived score the
// node may apply, per spec §4.5:
//
//	donatedCap = DonatedVerified / USDC          (integer floor)
//	if pooled:  rawCap = EarnedScore + PoolEndorsement
//	if solo:    rawCap = min(EarnedScore, SoloCap)
//	return     min(rawCap, donatedCap)
//
// A node with no rep record returns 0. The donation ceiling always binds.
func (e *Engine) EffectiveReputationCap(node types.NodeID) int64 {
	e.mu.Lock()
	defer e.mu.Unlock()

	rec := e.getOrInitRepLocked(node)
	donatedCap := int64(rec.donatedVerified / types.USDC)

	var rawCap int64
	if _, pooled := e.nodeToPool[node]; pooled {
		rawCap = rec.earnedScore + e.endorsements[node]
	} else {
		rawCap = min(rec.earnedScore, SoloCap)
	}
	return min(rawCap, donatedCap)
}

// SetPoolEndorsement sets the operator-granted endorsement amount for a
// member of the given pool. The node MUST currently be a member of the
// named pool; otherwise this is rejected. Negative amounts are accepted
// (the spec does not forbid demerits) — callers that want positive-only
// must validate upstream. Emits an endorsement_set event.
func (e *Engine) SetPoolEndorsement(pool types.PoolID, node types.NodeID, amount int64) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, ok := e.pools[pool]; !ok {
		return errors.New("federation: SetPoolEndorsement: pool not found")
	}
	if e.nodeToPool[node] != pool {
		return errors.New("federation: SetPoolEndorsement: node is not a member of pool")
	}

	e.endorsements[node] = amount

	e.emitLocked(types.TelemetryEvent{
		Kind: "endorsement_set",
		Payload: map[string]any{
			"pool":   pool,
			"node":   node,
			"amount": amount,
		},
		At: time.Now(),
	})
	return nil
}

// RevokePoolEndorsement clears any endorsement recorded for the node. The
// call is idempotent: revoking a node that has no endorsement returns nil.
// The endorsement_revoke event is always emitted (no subjective filtering).
func (e *Engine) RevokePoolEndorsement(node types.NodeID) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	delete(e.endorsements, node)

	e.emitLocked(types.TelemetryEvent{
		Kind: "endorsement_revoke",
		Payload: map[string]any{
			"node": node,
		},
		At: time.Now(),
	})
	return nil
}
