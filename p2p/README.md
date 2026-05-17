# core/p2p — Adamaton P2P decentralized compute network (v0)

This package is v0 of the Adamaton P2P decentralized compute network: a
marketplace where nodes exchange compute for crypto, anchored by a stake +
audit + reputation system. v0 scope is intentionally narrow — embedding and
rerank workloads only (audit-tractable), in-memory state, single Go process,
no real networking and no real chain. See the umbrella design docs under
`docs/p2p-plan/` for the full vision, design decisions, and sequencing.

## Packages

- `types/` — shared Go types (Money, NodeID, Job, AuditOutcome, Pool, ...).
- `iface/` — engine interface contracts (LedgerEngine, AuditEngine, FederationEngine, ComputeProvider, ReferenceComputer).
- `orchestrator/` — job-lifecycle state machine that drives offers through quote, stake-lock, execute, audit, settle.
- `providers/` — `ComputeProvider` implementations (honest mock, malicious mock, real BGE-M3 wrapper over `octen`).
- `testharness/` — integration scaffolding plus in-memory stub engines used until Parts 2/3/4 are wired.
- `audit/` — `AuditEngine` implementation (decision logic, control law, verifier selection). C++23 similarity hot path lives under `audit/cxx/`.
- `ledger/` — `LedgerEngine` implementation (stake, escrow, slashing, tax, insurance reserve).
- `federation/` — `FederationEngine` implementation (pool registry, reputation, tier verification, telemetry).
- `cppexample/` — minimal cgo + C++23 example library that establishes the canonical FFI scaffolding pattern used by `audit/cxx/`.

## Design

The canonical design documents live in the Adamaton umbrella repo at
`docs/p2p-plan/`:

- `docs/p2p-plan/00-shared-context.md` — system overview and design decisions.
- `docs/p2p-plan/01-contracts.md` — frozen Go interfaces, types, and C++ FFI conventions.
- `docs/p2p-plan/part-1-foundation.md` — Part 1 (this package's bootstrap) plan.
- `docs/p2p-plan/part-2-ledger.md`, `part-3-audit.md`, `part-4-federation.md` — engine-specific plans.
