// mock_ref_computer.go — test helper for the AuditEngine. Returns a fixed,
// pre-serialized output (per JobCategory) regardless of the input payload.
//
// Exposed (exported) so Part 1's integration harness can reuse it without
// re-implementing a no-op ReferenceComputer. Production code wires a real
// model runner (BGE-M3 via the octen package) instead.

package audit

import "github.com/sirus20x6/adamaton-core/p2p/types"

// MockRefComputer is a deterministic iface.ReferenceComputer for tests.
// The fields below are read on each Compute call; mutating them between
// calls is fine in a single-goroutine test.
type MockRefComputer struct {
	// EmbeddingValue is the canonical embedding the mock claims the model
	// would produce. Serialized fresh on every call so the wire format is
	// exercised through the audit path.
	EmbeddingValue []float32

	// RerankValue is the canonical rerank ranking the mock claims the
	// model would produce. Serialized fresh on every call.
	RerankValue []int32

	// Err, if non-nil, is returned from Compute regardless of category.
	// Useful for fault-injection tests.
	Err error
}

// Compute satisfies iface.ReferenceComputer.
func (m *MockRefComputer) Compute(job types.Job) ([]byte, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	switch job.Category {
	case types.JobEmbedding:
		return SerializeEmbedding(m.EmbeddingValue), nil
	case types.JobRerank:
		return SerializeRerankScores(m.RerankValue), nil
	}
	return nil, ErrUnsupportedCategory
}
