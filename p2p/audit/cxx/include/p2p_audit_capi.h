// p2p_audit_capi.h — C ABI for the p2p audit hot path.
//
// Only POD types, pointers, and integers cross this boundary. The
// implementation lives in p2p/audit/cxx/similarity.cpp and is built inline
// by cgo at `go build` time. See docs/p2p-plan/01-contracts.md
// "C++ FFI conventions" for the canonical pattern.
//
// All functions are pure (no allocation, no globals) and reentrant. Errors
// are signalled via sentinel return values (NaN for doubles) — no errno.
#ifndef P2P_AUDIT_CAPI_H
#define P2P_AUDIT_CAPI_H

#ifdef __cplusplus
extern "C" {
#endif

// p2p_cosine_similarity computes dot(a, b) / (||a|| * ||b||).
//
// Inputs:
//   a, b : pointers to len contiguous float32 values
//   len  : vector length, must be > 0
//
// Returns:
//   the cosine similarity in [-1.0, 1.0] on success,
//   NaN if either pointer is null, len <= 0, or either vector has zero
//   norm (division by zero is treated as invalid input rather than
//   silently producing +/-Inf or NaN from arithmetic).
double p2p_cosine_similarity(const float* a, const float* b, int len);

// p2p_kendall_tau computes Kendall's tau-b rank correlation on two equal-
// length integer ranking vectors.
//
// Inputs:
//   rank_a, rank_b : pointers to len contiguous int32 ranks
//   len            : vector length, must be > 1
//
// Returns:
//   tau-b in [-1.0, 1.0] on success,
//   NaN if either pointer is null or len <= 1.
//
// Tau-b handles ties via the standard denominator:
//   tau_b = (C - D) / sqrt((C + D + Tx) * (C + D + Ty))
// where C, D are concordant/discordant pair counts and Tx, Ty are the
// counts of pairs tied only in x or only in y respectively.
//
// Complexity: O(n^2). Acceptable for v0 (rerank inputs are n=10..100).
// v1+ can switch to an O(n log n) merge-sort-with-inversions algorithm
// without changing this ABI.
double p2p_kendall_tau(const int* rank_a, const int* rank_b, int len);

#ifdef __cplusplus
}
#endif

#endif // P2P_AUDIT_CAPI_H
