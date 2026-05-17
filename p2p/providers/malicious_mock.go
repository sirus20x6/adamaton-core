package providers

import (
	"math/rand"
	"sync"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// Static interface assertion.
var _ iface.ComputeProvider = (*MaliciousMock)(nil)

// MaliciousMock is a ComputeProvider that lies with configurable probability.
// With probability FraudRate it returns a fresh, uncorrelated unit vector
// (NOT derived from the job payload); otherwise it returns the same output
// HonestMock would have returned.
//
// The Seed seeds the per-instance *rand.Rand so the malicious decision (and
// the malicious vector itself) is fully reproducible across runs given the
// same input ordering.
type MaliciousMock struct {
	// HonestBehavior is delegated to when the malicious roll does NOT fire.
	HonestBehavior HonestMock
	// FraudRate is the probability in [0, 1] that any given Run lies.
	FraudRate float64
	// Seed seeded the rng at construction time. Recorded for round-trip
	// reproducibility tests; do not mutate.
	Seed int64

	mu  sync.Mutex
	rng *rand.Rand
}

// NewMaliciousMock builds a MaliciousMock with the given declared precision,
// fraud rate, and rng seed. FraudRate is clamped into [0, 1].
func NewMaliciousMock(precision types.Precision, fraudRate float64, seed int64) *MaliciousMock {
	if precision == "" {
		precision = types.PrecisionFP32
	}
	if fraudRate < 0 {
		fraudRate = 0
	}
	if fraudRate > 1 {
		fraudRate = 1
	}
	return &MaliciousMock{
		HonestBehavior: HonestMock{Precision: precision, Model: "BGE-M3"},
		FraudRate:      fraudRate,
		Seed:           seed,
		rng:            rand.New(rand.NewSource(seed)),
	}
}

// Quote accepts every job at face value (same policy as HonestMock).
// A real attacker would also accept everything; the lying happens at Run.
func (p *MaliciousMock) Quote(job types.Job) (types.Money, bool) {
	return job.Value, true
}

// Run decides per-call whether to lie. If the roll lands below FraudRate,
// it emits a fresh random unit vector that has no relationship to the
// payload — the audit engine will see a near-zero cosine similarity against
// the honest reference output and slash the worker. Otherwise it returns
// exactly what HonestMock would have produced.
func (p *MaliciousMock) Run(job types.Job) (types.JobReceipt, error) {
	p.mu.Lock()
	roll := p.rng.Float64()
	p.mu.Unlock()

	if roll < p.FraudRate {
		out := p.fraudulentOutput(job)
		return types.JobReceipt{
			JobID:  job.ID,
			Worker: job.Worker,
			Output: out,
			DoneAt: time.Now(),
		}, nil
	}
	return p.HonestBehavior.Run(job)
}

// fraudulentOutput emits a category-appropriate, uncorrelated random output.
// For embeddings, a fresh L2-normalized random unit vector. For reranks, a
// random int32 score per pair (here a single score, matching the v0 honest
// placeholder shape).
func (p *MaliciousMock) fraudulentOutput(job types.Job) []byte {
	p.mu.Lock()
	defer p.mu.Unlock()

	switch job.Category {
	case types.JobRerank:
		// Single placeholder score with no relation to the payload.
		score := int32(p.rng.Uint32())
		return SerializeRerankScores([]int32{score})
	default:
		v := make([]float32, EmbeddingDim)
		for i := range v {
			v[i] = float32(p.rng.NormFloat64())
		}
		// L2-normalize so the output still claims to be a valid unit
		// vector — the audit engine should catch the lie via low cosine
		// similarity, not because the output has the wrong shape.
		if err := l2Normalize(v); err != nil {
			v[0] = 1.0
		}
		return SerializeEmbedding(v)
	}
}
