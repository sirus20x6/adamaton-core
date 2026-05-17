// similarity_cgo.go — thin cgo wrappers around the C++23 hot path declared
// in cxx/include/p2p_audit_capi.h. The C++ implementation is built inline
// by `go build` from cxx/similarity.cpp; see docs/p2p-plan/01-contracts.md
// "C++ FFI conventions" for the canonical pattern.
//
// Platform assumption: Go's int32 and C's `int` are both 32-bit on the
// target platforms (linux/amd64, linux/arm64), so we cast []int32 storage
// to (*C.int) directly. If a future port targets a platform where C.int
// is not 32-bit, the kendallTau wrapper must convert into a heap-allocated
// C buffer instead.
package audit

/*
#cgo CXXFLAGS: -std=c++23 -fno-exceptions -fno-rtti -O3 -Wall -Wextra -Wpedantic
#cgo CPPFLAGS: -I${SRCDIR}/cxx/include
#include "p2p_audit_capi.h"
*/
import "C"

import "unsafe"

// cosineSimilarity computes cosine of two equal-length f32 vectors via the
// C++ hot path. Returns 0 (not NaN) when inputs are obviously bad
// (mismatched length, empty); for the precise NaN semantics of the
// underlying call (zero-norm vector, etc.) see p2p_audit_capi.h.
func cosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	return float64(C.p2p_cosine_similarity(
		(*C.float)(unsafe.Pointer(&a[0])),
		(*C.float)(unsafe.Pointer(&b[0])),
		C.int(len(a)),
	))
}

// kendallTau computes Kendall's tau-b on two equal-length int32 ranking
// vectors. Returns 0 on mismatched/empty inputs; otherwise returns the
// C++ result (which may be NaN by design — caller decides whether to
// treat NaN as a failed audit).
//
// The cast from *int32 to *C.int relies on the platform assumption
// documented at package level.
func kendallTau(rankA, rankB []int32) float64 {
	if len(rankA) == 0 || len(rankA) != len(rankB) {
		return 0
	}
	return float64(C.p2p_kendall_tau(
		(*C.int)(unsafe.Pointer(&rankA[0])),
		(*C.int)(unsafe.Pointer(&rankB[0])),
		C.int(len(rankA)),
	))
}
