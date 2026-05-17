package providers

import (
	"crypto/sha256"
	"encoding/binary"
	"math/rand"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// Static interface assertion.
var _ iface.ComputeProvider = (*HonestMock)(nil)

// HonestMock is a deterministic ComputeProvider that returns the same output
// for the same input, always. It does NOT run a real model; it derives a
// stable, L2-normalized 1024-dim float32 vector from a SHA-256 hash of the
// job payload. Tests use HonestMock when they want predictable provider
// behavior to exercise the audit engine, ledger, or orchestrator.
//
// Same payload twice yields a bit-exact equal Output. Different payloads
// yield different vectors (collision space is 2^256).
type HonestMock struct {
	// Precision is the precision the worker claims to serve at. Default
	// is fp32 (set by the zero value through the helper below).
	Precision types.Precision
	// Model is the model name the worker advertises. Default "BGE-M3".
	Model string
}

// NewHonestMock builds a HonestMock with the given declared precision.
// Empty precision defaults to fp32; empty model defaults to "BGE-M3".
func NewHonestMock(precision types.Precision) *HonestMock {
	if precision == "" {
		precision = types.PrecisionFP32
	}
	return &HonestMock{Precision: precision, Model: "BGE-M3"}
}

// Quote accepts every job at face value in v0. The marketplace will
// eventually filter on category, model, and price floor, but the
// foundation layer is intentionally permissive — pricing policy is a
// concern of higher-level code.
func (p *HonestMock) Quote(job types.Job) (types.Money, bool) {
	return job.Value, true
}

// Run produces a deterministic L2-normalized 1024-dim f32 vector derived
// from SHA-256(job.Payload), serialized in the package wire format.
//
// For rerank jobs the payload schema is not yet finalized; v0 mock behavior
// is to emit a single dummy int32 score derived from the payload hash so
// that wire-format round-trips work. Once the rerank payload schema lands
// the mock should emit one score per pair.
func (p *HonestMock) Run(job types.Job) (types.JobReceipt, error) {
	output := deterministicOutput(job)
	return types.JobReceipt{
		JobID:  job.ID,
		Worker: job.Worker,
		Output: output,
		DoneAt: time.Now(),
	}, nil
}

// deterministicOutput is the canonical "honest" output for a given job.
// It is also used by MaliciousMock when not lying, so the two providers
// share a single source of truth for the honest path.
func deterministicOutput(job types.Job) []byte {
	switch job.Category {
	case types.JobRerank:
		// v0 placeholder: one score per job, derived from payload hash.
		// Replace with real pair-by-pair scoring once the rerank payload
		// schema is defined.
		h := sha256.Sum256(job.Payload)
		score := int32(binary.LittleEndian.Uint32(h[:4]))
		return SerializeRerankScores([]int32{score})
	default:
		// Embedding job (or unknown category — default to embedding shape
		// because it's the dominant v0 workload).
		v := vectorFromPayload(job.Payload)
		return SerializeEmbedding(v)
	}
}

// vectorFromPayload returns a deterministic, L2-normalized EmbeddingDim
// float32 vector derived from SHA-256(payload). The hash seeds a
// math/rand.Rand which is read EmbeddingDim times. Same payload → same
// vector across processes, architectures, and Go versions (math/rand's
// algorithm is fixed and not subject to platform variance).
func vectorFromPayload(payload []byte) []float32 {
	h := sha256.Sum256(payload)
	// Mix all 32 hash bytes into the rand seed by xoring four int64s.
	var seed int64
	for i := 0; i < 4; i++ {
		seed ^= int64(binary.LittleEndian.Uint64(h[i*8 : i*8+8]))
	}
	rng := rand.New(rand.NewSource(seed))

	v := make([]float32, EmbeddingDim)
	for i := range v {
		// NormFloat64 gives a standard normal — good distribution before
		// L2 normalization. Float32 cast keeps the wire format honest.
		v[i] = float32(rng.NormFloat64())
	}
	// L2-normalize; cosine similarity assumes unit-length vectors.
	if err := l2Normalize(v); err != nil {
		// Astronomically unlikely (a hash that produces all-zero floats).
		// Fall back to a deterministic basis vector so tests don't break.
		v[0] = 1.0
	}
	return v
}
