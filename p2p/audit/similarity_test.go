// similarity_test.go — Go-level FFI tests for the cgo wrappers around the
// C++ similarity hot path. These tests exercise the boundary (slice→
// pointer casts, short-circuit guards, concurrent reentrancy); the math
// itself is covered by the doctest suite at cxx/tests/similarity_test.cpp.
package audit

import (
	"math"
	"sync"
	"testing"
)

const floatTol = 1e-6

func approxEqual(got, want float64) bool {
	return math.Abs(got-want) < floatTol
}

func TestCosineIdentical(t *testing.T) {
	a := []float32{1, 2, 3, 4}
	b := []float32{1, 2, 3, 4}
	got := cosineSimilarity(a, b)
	if !approxEqual(got, 1.0) {
		t.Fatalf("cosineSimilarity(identical) = %v, want ~1.0", got)
	}
}

func TestCosineOrthogonal(t *testing.T) {
	a := []float32{1, 0, 0, 0}
	b := []float32{0, 1, 0, 0}
	got := cosineSimilarity(a, b)
	if !approxEqual(got, 0.0) {
		t.Fatalf("cosineSimilarity(orthogonal) = %v, want ~0.0", got)
	}
}

func TestCosineAntiparallel(t *testing.T) {
	a := []float32{1, 2, 3, 4}
	b := []float32{-1, -2, -3, -4}
	got := cosineSimilarity(a, b)
	if !approxEqual(got, -1.0) {
		t.Fatalf("cosineSimilarity(antiparallel) = %v, want ~-1.0", got)
	}
}

func TestCosineEmpty(t *testing.T) {
	got := cosineSimilarity(nil, nil)
	if got != 0 {
		t.Fatalf("cosineSimilarity(empty) = %v, want 0", got)
	}
	// Also empty-but-non-nil slices.
	if got := cosineSimilarity([]float32{}, []float32{}); got != 0 {
		t.Fatalf("cosineSimilarity([]{}, []{}) = %v, want 0", got)
	}
}

func TestCosineMismatchedLen(t *testing.T) {
	a := []float32{1, 2, 3}
	b := []float32{1, 2}
	got := cosineSimilarity(a, b)
	if got != 0 {
		t.Fatalf("cosineSimilarity(len 3 vs 2) = %v, want 0", got)
	}
}

func TestKendallTauIdentical(t *testing.T) {
	a := []int32{1, 2, 3, 4, 5}
	b := []int32{1, 2, 3, 4, 5}
	got := kendallTau(a, b)
	if !approxEqual(got, 1.0) {
		t.Fatalf("kendallTau(identical) = %v, want ~1.0", got)
	}
}

func TestKendallTauReversed(t *testing.T) {
	a := []int32{1, 2, 3, 4, 5}
	b := []int32{5, 4, 3, 2, 1}
	got := kendallTau(a, b)
	if !approxEqual(got, -1.0) {
		t.Fatalf("kendallTau(reversed) = %v, want ~-1.0", got)
	}
}

func TestKendallTauEmpty(t *testing.T) {
	if got := kendallTau(nil, nil); got != 0 {
		t.Fatalf("kendallTau(empty) = %v, want 0", got)
	}
	if got := kendallTau([]int32{}, []int32{}); got != 0 {
		t.Fatalf("kendallTau([]{}, []{}) = %v, want 0", got)
	}
	// Mismatched length is also a wrapper short-circuit.
	if got := kendallTau([]int32{1, 2, 3}, []int32{1, 2}); got != 0 {
		t.Fatalf("kendallTau(len 3 vs 2) = %v, want 0", got)
	}
}

// TestRace fires 100 goroutines through cosineSimilarity in parallel on
// shared read-only input. Run with `go test -race` to assert there is no
// hidden mutable state across the FFI boundary.
func TestRace(t *testing.T) {
	a := []float32{1, 2, 3, 4, 5, 6, 7, 8}
	b := []float32{1, 2, 3, 4, 5, 6, 7, 8}

	const n = 100
	var wg sync.WaitGroup
	wg.Add(n)
	errs := make(chan float64, n)

	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			got := cosineSimilarity(a, b)
			if !approxEqual(got, 1.0) {
				errs <- got
			}
		}()
	}
	wg.Wait()
	close(errs)
	for bad := range errs {
		t.Fatalf("concurrent cosineSimilarity returned %v, want ~1.0", bad)
	}
}
