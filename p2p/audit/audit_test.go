// audit_test.go — engine-level scenarios from part-3-audit.md § 3.6.
//
// Every test uses NewEngineWithSeed(42) for determinism. The mock
// reference computer (mock_ref_computer.go) is shared with the
// integration harness; tests that need a "honest" worker construct a
// receipt with the SAME serialized bytes the mock would produce.

package audit

import (
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

const testSeed = 42

// makeVector returns a deterministic random unit-ish vector of dim n
// using its own rand source so tests don't perturb the engine's rng.
func makeVector(dim int, seed int64) []float32 {
	r := rand.New(rand.NewSource(seed))
	v := make([]float32, dim)
	for i := range v {
		v[i] = float32(r.NormFloat64())
	}
	return v
}

// nearlyEqualVec returns v scaled by a tiny perturbation so the
// cosine-similarity-to-reference lands in a target band. Used by the
// precision-threshold tests.
//
// The perturbation is "add small noise". We tune `noise` to land where
// we want: smaller noise → higher cosine sim. The exact mapping isn't
// analytic; tests assert the band, not an exact target.
func nearlyEqualVec(base []float32, noise float64, seed int64) []float32 {
	r := rand.New(rand.NewSource(seed))
	out := make([]float32, len(base))
	for i, x := range base {
		out[i] = x + float32(noise*r.NormFloat64())
	}
	return out
}

// scaleVec returns base scaled by k. Cosine similarity is scale-invariant
// so this is mainly here for clarity when constructing test inputs.
func scaleVec(base []float32, k float32) []float32 {
	out := make([]float32, len(base))
	for i, x := range base {
		out[i] = x * k
	}
	return out
}

// embedJob is a small helper to construct a Job + JobReceipt pair for
// the embedding scenarios. workerOutput is the bytes the worker claims;
// the reference computer is set up by the caller.
func embedJob(
	id types.JobID,
	worker types.NodeID,
	precision types.Precision,
	workerOutput []byte,
) (types.Job, types.JobReceipt) {
	job := types.Job{
		ID:        id,
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: precision,
		Worker:    worker,
		Value:     1 * types.USDC,
	}
	receipt := types.JobReceipt{
		JobID:  id,
		Worker: worker,
		Output: workerOutput,
		DoneAt: time.Now(),
	}
	return job, receipt
}

func rerankJob(
	id types.JobID,
	worker types.NodeID,
	workerRanks []int32,
) (types.Job, types.JobReceipt) {
	job := types.Job{
		ID:        id,
		Category:  types.JobRerank,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP16,
		Worker:    worker,
		Value:     1 * types.USDC,
	}
	receipt := types.JobReceipt{
		JobID:  id,
		Worker: worker,
		Output: SerializeRerankScores(workerRanks),
		DoneAt: time.Now(),
	}
	return job, receipt
}

// (1) Honest passes.
func TestHonestPasses(t *testing.T) {
	engine := NewEngineWithSeed(testSeed)
	v := makeVector(1024, 1)
	engine.SetReferenceComputer(&MockRefComputer{EmbeddingValue: v})

	job, receipt := embedJob("j-honest", "worker-1", types.PrecisionFP16, SerializeEmbedding(v))
	out, err := engine.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if !out.Pass {
		t.Fatalf("expected Pass=true, got Pass=false (sim=%v)", out.Similarity)
	}
	if math.Abs(out.Similarity-1.0) > 1e-5 {
		t.Fatalf("expected similarity ≈ 1.0, got %v", out.Similarity)
	}
	if out.Severity > 1e-9 {
		t.Fatalf("expected severity ≈ 0, got %v", out.Severity)
	}
	if out.JobID != receipt.JobID {
		t.Fatalf("expected JobID %q, got %q", receipt.JobID, out.JobID)
	}
}

// (2) Dishonest fails.
func TestDishonestFails(t *testing.T) {
	engine := NewEngineWithSeed(testSeed)
	v := makeVector(1024, 1)
	w := makeVector(1024, 99) // unrelated vector
	engine.SetReferenceComputer(&MockRefComputer{EmbeddingValue: v})

	job, receipt := embedJob("j-dishonest", "worker-2", types.PrecisionFP16, SerializeEmbedding(w))
	out, err := engine.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if out.Pass {
		t.Fatalf("expected Pass=false, got Pass=true (sim=%v)", out.Similarity)
	}
	if out.Severity <= 0.5 {
		t.Fatalf("expected severity > 0.5, got %v", out.Severity)
	}
}

// (3) Precision threshold (FP16): output is a slight perturbation of V
// so cosine sim sits between the int8 and fp16 thresholds. Audit must
// fail under FP16.
func TestPrecisionThresholdFP16(t *testing.T) {
	engine := NewEngineWithSeed(testSeed)
	v := makeVector(1024, 1)
	engine.SetReferenceComputer(&MockRefComputer{EmbeddingValue: v})

	// Build a perturbed vector and binary-search the noise level so
	// similarity lands in (0.99, 0.999) — between int8 and fp16
	// thresholds. We don't need exact targeting; we just need a value
	// that is provably in band.
	var workerVec []float32
	var sim float64
	for noise := 0.05; noise < 1.0; noise *= 1.1 {
		workerVec = nearlyEqualVec(v, noise, 7)
		sim = cosineSimilarity(workerVec, v)
		if sim > 0.99 && sim < 0.999 {
			break
		}
	}
	if !(sim > 0.99 && sim < 0.999) {
		t.Fatalf("setup error: could not land similarity in (0.99, 0.999), got %v", sim)
	}

	job, receipt := embedJob("j-fp16-bad", "worker-3", types.PrecisionFP16, SerializeEmbedding(workerVec))
	out, err := engine.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if out.Pass {
		t.Fatalf("expected Pass=false at FP16 threshold (sim=%v), got Pass=true", out.Similarity)
	}
}

// (4) Precision mismatch: worker declares FP16 but its output matches
// only the int8 reference quality (cosine ~ 0.99). Audit must fail
// under FP16 even though the int8 numbers are themselves valid.
func TestPrecisionMismatch(t *testing.T) {
	engine := NewEngineWithSeed(testSeed)
	v := makeVector(1024, 1)
	engine.SetReferenceComputer(&MockRefComputer{EmbeddingValue: v})

	// Perturb so similarity sits at ~0.99 (the int8 threshold). Same
	// binary-search idiom as test 3 but a different target band.
	var workerVec []float32
	var sim float64
	for noise := 0.05; noise < 2.0; noise *= 1.1 {
		workerVec = nearlyEqualVec(v, noise, 11)
		sim = cosineSimilarity(workerVec, v)
		if sim > 0.985 && sim < 0.995 {
			break
		}
	}
	if !(sim > 0.985 && sim < 0.995) {
		t.Fatalf("setup error: could not land similarity ~0.99, got %v", sim)
	}

	job, receipt := embedJob("j-mismatch", "worker-4", types.PrecisionFP16, SerializeEmbedding(workerVec))
	out, err := engine.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if out.Pass {
		t.Fatalf("expected Pass=false under FP16 (sim=%v, int8 reference quality)", out.Similarity)
	}
	if out.Severity <= 0 {
		t.Fatalf("expected severity > 0, got %v", out.Severity)
	}
}

// (5) Adaptive rate — healthy. 100 honest ForceAudits on one node keep
// the per-node bump at 0; the rate stays at baseline.
func TestAdaptiveRateHealthy(t *testing.T) {
	engine := NewEngineWithSeed(testSeed)
	v := makeVector(1024, 1)
	engine.SetReferenceComputer(&MockRefComputer{EmbeddingValue: v})

	worker := types.NodeID("honest-node")
	for i := 0; i < 100; i++ {
		job, receipt := embedJob(
			types.JobID("j-healthy-"+itoa(i)),
			worker,
			types.PrecisionFP16,
			SerializeEmbedding(v),
		)
		if _, err := engine.ForceAudit(job, receipt); err != nil {
			t.Fatalf("ForceAudit[%d]: %v", i, err)
		}
	}
	rate := engine.CurrentAuditRate(types.JobEmbedding, worker)
	if math.Abs(rate-BaselineAuditRate) > 0.01 {
		t.Fatalf("expected rate near baseline %v (±0.01), got %v", BaselineAuditRate, rate)
	}
}

// (6) Adaptive rate — fraud spike. 10 dishonest ForceAudits in a row
// pin one node's rate at 1.0 (the egregious-severity rule).
func TestAdaptiveRateFraudSpike(t *testing.T) {
	engine := NewEngineWithSeed(testSeed)
	v := makeVector(1024, 1)
	w := makeVector(1024, 99) // unrelated
	engine.SetReferenceComputer(&MockRefComputer{EmbeddingValue: v})

	worker := types.NodeID("fraud-node")
	for i := 0; i < 10; i++ {
		job, receipt := embedJob(
			types.JobID("j-fraud-"+itoa(i)),
			worker,
			types.PrecisionFP16,
			SerializeEmbedding(w),
		)
		if _, err := engine.ForceAudit(job, receipt); err != nil {
			t.Fatalf("ForceAudit[%d]: %v", i, err)
		}
	}
	rate := engine.CurrentAuditRate(types.JobEmbedding, worker)
	if rate < 0.999 {
		t.Fatalf("expected rate ≈ 1.0 after fraud spike, got %v", rate)
	}
}

// (7) Floor maintained: a brand-new node with no history still sees at
// least the FloorAuditRate.
func TestFloorMaintained(t *testing.T) {
	engine := NewEngineWithSeed(testSeed)
	rate := engine.CurrentAuditRate(types.JobEmbedding, types.NodeID("ghost"))
	if rate < FloorAuditRate {
		t.Fatalf("expected rate ≥ FloorAuditRate (%v), got %v", FloorAuditRate, rate)
	}
}

// (8) Reranker: ref ranks [1,2,3] vs worker [3,1,2] → Kendall tau is
// low (-1/3), audit fails.
func TestReranker(t *testing.T) {
	engine := NewEngineWithSeed(testSeed)
	engine.SetReferenceComputer(&MockRefComputer{RerankValue: []int32{1, 2, 3}})

	job, receipt := rerankJob("j-rerank", "worker-rr", []int32{3, 1, 2})
	out, err := engine.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if out.Pass {
		t.Fatalf("expected Pass=false on bad rerank, sim=%v", out.Similarity)
	}
	if out.Similarity >= RerankThreshold {
		t.Fatalf("expected sim < %v, got %v", RerankThreshold, out.Similarity)
	}
}

// (9) Verifier independence: 4 verifiers split 2/2 across pools A and
// B. ForceAudit; the verifier set must have at most one per pool.
func TestVerifierIndependence(t *testing.T) {
	engine := NewEngineWithSeed(testSeed)
	v := makeVector(1024, 1)
	engine.SetReferenceComputer(&MockRefComputer{EmbeddingValue: v})

	mustReg := func(node types.NodeID, pool types.PoolID) {
		if err := engine.RegisterVerifier(node, 100, pool); err != nil {
			t.Fatalf("RegisterVerifier(%q): %v", node, err)
		}
	}
	mustReg("vA1", "pool-A")
	mustReg("vA2", "pool-A")
	mustReg("vB1", "pool-B")
	mustReg("vB2", "pool-B")

	job, receipt := embedJob("j-indep", "worker-X", types.PrecisionFP16, SerializeEmbedding(v))
	out, err := engine.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}

	// At most one verifier per pool, since the registry only has 2
	// pools and pairwise independence allows ≤ 2 picks.
	poolOf := map[types.NodeID]types.PoolID{
		"vA1": "pool-A", "vA2": "pool-A",
		"vB1": "pool-B", "vB2": "pool-B",
	}
	seen := map[types.PoolID]types.NodeID{}
	for _, n := range out.Verifiers {
		p := poolOf[n]
		if prev, dup := seen[p]; dup {
			t.Fatalf("two verifiers from pool %q: %q and %q", p, prev, n)
		}
		seen[p] = n
	}
	// With 2 pools available the engine fills 2 of 3 target slots.
	if len(out.Verifiers) != 2 {
		t.Fatalf("expected 2 verifiers (2 pools available, target 3), got %d: %v",
			len(out.Verifiers), out.Verifiers)
	}
}

// (10) Insufficient verifiers: target is 3 but we register only 2 (in
// distinct pools so neither is filtered). Audit runs; Verifiers length
// is 2.
func TestInsufficientVerifiers(t *testing.T) {
	engine := NewEngineWithSeed(testSeed)
	v := makeVector(1024, 1)
	engine.SetReferenceComputer(&MockRefComputer{EmbeddingValue: v})

	if err := engine.RegisterVerifier("only-1", 100, "pool-A"); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}
	if err := engine.RegisterVerifier("only-2", 100, "pool-B"); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}

	job, receipt := embedJob("j-thin", "worker-Y", types.PrecisionFP16, SerializeEmbedding(v))
	out, err := engine.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if len(out.Verifiers) != 2 {
		t.Fatalf("expected 2 verifiers (only 2 registered, target 3), got %d", len(out.Verifiers))
	}
}

// --- helpers ---------------------------------------------------------

// itoa is a tiny int-to-string helper so test cases don't pull strconv
// in their hot loops just to format job IDs.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
