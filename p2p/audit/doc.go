// Package audit implements the AuditEngine — the verification engine of the
// p2p compute network.
//
// # Overview
//
// AuditEngine decides whether a completed job will be re-run by independent
// verifiers, performs the replay, and produces an AuditOutcome that drives
// the slash math and the reputation update in the orchestrator.
//
// The package splits into a Go shell and a C++23 hot path:
//
//   - Go owns the control law, verifier selection, in-memory state, and
//     deserialisation of worker outputs.
//   - C++ owns the math: cosine similarity for embeddings, Kendall's tau-b
//     for rerank scores. Built inline by cgo from cxx/similarity.cpp. The
//     contract is the C ABI declared in cxx/include/p2p_audit_capi.h.
//
// # Adaptive control law
//
// CurrentAuditRate is driven by three time-scales:
//
//   - A baseline rate (BaselineAuditRate, 5% when healthy) plus
//   - A per-node bump driven by recent failures, plus
//   - A per-category bump driven by an EMA of category fraud.
//
// The rate is clamped to [FloorAuditRate, 1.0]; the floor is the
// independent thermometer that catches collusion against the adaptive
// signal.
//
// # Precision-declared serving
//
// Workers advertise the precision they serve (fp32 / fp16 / int8). Audits
// compare against the declared precision's reference output, and the
// similarity threshold is precision-dependent. Cheating (claiming fp16,
// secretly serving int8) drops similarity below the fp16 threshold even
// when the int8 numbers themselves are valid.
//
// # Verifier independence
//
// RegisterVerifier captures each verifier's pool affiliation. Selection
// rejects two verifiers from the same pool. v0 simulates the replay by
// calling the registered ReferenceComputer in-process; real distributed
// verifiers are v1+.
//
// # Out of scope (v0)
//
//   - Real distributed verifiers (in-process replay only)
//   - Auditor payment (Ledger handles it; we don't call Ledger)
//   - SIMD/BLAS acceleration of similarity (scalar loop is fine)
//   - Persistence (state is in-memory; reset on restart)
package audit
