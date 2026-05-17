package testharness

import (
	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// Harness bundles the three stub engines plus a ComputeProvider so an
// integration test can drive jobs through the orchestrator without manually
// wiring each engine.
//
// The harness deliberately does NOT instantiate an Orchestrator. The
// orchestrator type lives in p2p/orchestrator; importing it from
// p2p/testharness would risk an import cycle (the integration test in
// p2p/orchestrator imports p2p/testharness). The integration test
// constructs the orchestrator itself with h.Ledger / h.Audit / h.Federation
// / h.Provider.
type Harness struct {
	Ledger     *StubLedger
	Audit      *StubAudit
	Federation *StubFederation
	Provider   iface.ComputeProvider
}

// HarnessOptions configures a new Harness.
type HarnessOptions struct {
	// Provider is the ComputeProvider supplied to the orchestrator. Must
	// be non-nil — there is no useful default. Tests typically pass an
	// honest mock; tests that need to exercise audit failure can pass a
	// malicious one and use StubAudit.Overrides to make the audit catch.
	Provider iface.ComputeProvider

	// PassByDefault is propagated to the StubAudit. When true, jobs that
	// have no entry in StubAudit.Overrides come back as audited+passing.
	// When false, those jobs come back as not-audited.
	PassByDefault bool

	// InitialBalances pre-funds the named nodes with the given stake. The
	// map is iterated once during NewHarness; subsequent changes have no
	// effect.
	InitialBalances map[types.NodeID]types.Gwei
}

// NewHarness wires up a fresh harness with stub engines, the provided
// provider, and any initial stake balances. Panics if Provider is nil; this
// is a programming error in test code, not a runtime condition.
func NewHarness(opts HarnessOptions) *Harness {
	if opts.Provider == nil {
		panic("testharness: HarnessOptions.Provider must be non-nil")
	}
	h := &Harness{
		Ledger:     NewStubLedger(),
		Audit:      NewStubAudit(opts.PassByDefault),
		Federation: NewStubFederation(),
		Provider:   opts.Provider,
	}
	for node, amount := range opts.InitialBalances {
		if amount <= 0 {
			continue
		}
		// Panic on error is fine here; InitialBalances is test-controlled.
		// DepositStakeAs is the test-only helper; the iface DepositStake
		// only credits the stub's bound Identity, but the harness needs to
		// seed many distinct nodes from one fixture map.
		if err := h.Ledger.DepositStakeAs(node, amount); err != nil {
			panic("testharness: InitialBalances DepositStake failed: " + err.Error())
		}
	}
	return h
}

// FundNode is a thin wrapper around the stub's test-only DepositStakeAs that
// panics on error; tests use it to top up balances without bothering with the
// return value. It bypasses the iface (which is bound to one signer) so a
// single harness can fund any number of nodes.
func (h *Harness) FundNode(node types.NodeID, amount types.Gwei) {
	if err := h.Ledger.DepositStakeAs(node, amount); err != nil {
		panic("testharness: FundNode: " + err.Error())
	}
}

// CreatePool registers a new pool with the given operator and tax, returning
// the new PoolID. Panics on error.
func (h *Harness) CreatePool(operator types.NodeID, tax float64) types.PoolID {
	id, err := h.Federation.RegisterPool(operator, iface.PoolParams{
		Operator: operator,
		Tax:      tax,
	})
	if err != nil {
		panic("testharness: CreatePool: " + err.Error())
	}
	return id
}
