package federation

// This file is the FederationEngine wire-up surface.
//
// The Engine type, its internal state, and its constructor live in state.go.
// Method implementations are split across pools.go, tiers.go, reputation.go,
// and telemetry.go (one file per concern). All methods receive *Engine and
// share the single sync.RWMutex declared in state.go.
//
// Lock discipline (engine-wide):
//   - Every public *Engine method acquires e.mu (write lock for mutators,
//     read lock for pure observers).
//   - Methods MUST NOT call other public *Engine methods while holding the
//     lock — that would re-enter the same mutex and deadlock. Use the
//     internal *Locked helpers in state.go (emitLocked, getOrInitRepLocked,
//     poolViewLocked) instead.
//
// The compile-time interface assertion lives in state.go so its breakage
// surfaces alongside the field definitions it depends on.
