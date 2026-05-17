package federation

import (
	"fmt"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// creditPolicy is the engine-internal credit-line policy for a single
// publisher (creditor). PerNodeMax bounds the debt extendable to any
// single worker; TotalExposure bounds aggregate concurrent debt across
// all workers. Both in gwei.
type creditPolicy struct {
	PerNodeMax    types.Gwei
	TotalExposure types.Gwei
}

// SetPerClientCredit installs or replaces the credit policy for the
// engine's bound identity (publisher). The contract enforces
// `perNodeMax * 2 <= minIdentityCreationDonation` on-chain via the
// Federation.sol Sybil-floor rule; this in-memory engine accepts any
// non-negative values that satisfy `perNodeMax <= totalExposure`.
//
// Errors if no identity is bound — use SetIdentity first or call
// SetPerClientCreditAs.
func (e *Engine) SetPerClientCredit(perNodeMax types.Gwei, totalExposure types.Gwei) error {
	e.mu.RLock()
	id := e.identity
	e.mu.RUnlock()
	if id == "" {
		return ErrIdentityUnbound
	}
	return e.SetPerClientCreditAs(id, perNodeMax, totalExposure)
}

// SetPerClientCreditAs installs a credit policy for a specific publisher.
// Test-only helper; not part of the iface.
func (e *Engine) SetPerClientCreditAs(client types.NodeID, perNodeMax types.Gwei, totalExposure types.Gwei) error {
	if perNodeMax < 0 || totalExposure < 0 {
		return fmt.Errorf("federation: credit policy values must be non-negative, got perNodeMax=%d totalExposure=%d", perNodeMax, totalExposure)
	}
	if perNodeMax > totalExposure {
		return fmt.Errorf("federation: perNodeMax %d > totalExposure %d", perNodeMax, totalExposure)
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	e.creditPolicies[client] = creditPolicy{
		PerNodeMax:    perNodeMax,
		TotalExposure: totalExposure,
	}
	e.emitLocked(types.TelemetryEvent{
		Kind:    "credit_policy_set",
		Payload: map[string]any{"creditor": string(client)},
	})
	return nil
}

// ConsumeCredit charges `amount` against (creditor → debtor). Returns
// (true, nil) if the consumption fits within the creditor's policy;
// (false, nil) if it would exceed perNodeMax or totalExposure (or no
// policy is set). Errors only on negative amount.
//
// The boolean-return rather than error pattern matches the orchestrator
// contract: a soft-no should short-circuit the job lifecycle without
// surfacing as a fault, while a negative amount is genuinely malformed
// and should error.
func (e *Engine) ConsumeCredit(creditor, debtor types.NodeID, amount types.Gwei) (bool, error) {
	if amount < 0 {
		return false, fmt.Errorf("federation: consume amount must be non-negative, got %d", amount)
	}
	if amount == 0 {
		return true, nil
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	policy, ok := e.creditPolicies[creditor]
	if !ok {
		return false, nil
	}

	exposure := e.totalExposure[creditor]
	if exposure+amount > policy.TotalExposure {
		return false, nil
	}

	debtMap, ok := e.debts[creditor]
	if !ok {
		debtMap = make(map[types.NodeID]types.Gwei)
		e.debts[creditor] = debtMap
	}
	if debtMap[debtor]+amount > policy.PerNodeMax {
		return false, nil
	}

	debtMap[debtor] += amount
	e.totalExposure[creditor] = exposure + amount
	e.emitLocked(types.TelemetryEvent{
		Kind:    "credit_extended",
		Payload: map[string]any{"creditor": string(creditor), "debtor": string(debtor)},
	})
	return true, nil
}

// RepayCredit unwinds outstanding debt for (creditor → debtor). If
// `amount` exceeds the recorded debt, the call is clamped to the
// recorded amount (matching the v1.0 contract's idempotent repay
// behavior). Errors only on negative amount.
func (e *Engine) RepayCredit(creditor, debtor types.NodeID, amount types.Gwei) error {
	if amount < 0 {
		return fmt.Errorf("federation: repay amount must be non-negative, got %d", amount)
	}
	if amount == 0 {
		return nil
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	debtMap, ok := e.debts[creditor]
	if !ok {
		return nil
	}
	current, ok := debtMap[debtor]
	if !ok || current == 0 {
		return nil
	}

	repay := amount
	if repay > current {
		repay = current
	}
	debtMap[debtor] = current - repay
	if debtMap[debtor] == 0 {
		delete(debtMap, debtor)
		if len(debtMap) == 0 {
			delete(e.debts, creditor)
		}
	}
	e.totalExposure[creditor] -= repay
	if e.totalExposure[creditor] == 0 {
		delete(e.totalExposure, creditor)
	}
	e.emitLocked(types.TelemetryEvent{
		Kind:    "credit_repaid",
		Payload: map[string]any{"creditor": string(creditor), "debtor": string(debtor)},
	})
	return nil
}

// OutstandingDebt returns the recorded debt for (creditor → debtor).
// Returns 0 if no debt is recorded. Never errors in the v0 in-memory
// implementation; the error return exists to match the iface signature
// adopted from the on-chain adapter.
func (e *Engine) OutstandingDebt(creditor, debtor types.NodeID) (types.Gwei, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	debtMap, ok := e.debts[creditor]
	if !ok {
		return 0, nil
	}
	return debtMap[debtor], nil
}
