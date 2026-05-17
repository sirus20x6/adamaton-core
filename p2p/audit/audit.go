// audit.go — the AuditEngine implementation.
//
// The engine is the integrator for the package: it owns the verifier
// registry, the in-process replay against the registered
// ReferenceComputer, the similarity scoring (via the C++ hot path), the
// audit history ring buffer, and the per-(category, node) audit rate
// (delegated to the rateController in control.go).
//
// Concurrency. Engine exposes a single sync.RWMutex. The fast paths
// (SubmitJobForAudit, CurrentAuditRate) take only the read lock; the
// write paths (RegisterVerifier, SetReferenceComputer, recording an
// outcome) take the write lock. The reference computer's Compute call
// is potentially slow and never runs under the lock — we snapshot the
// pointer under RLock, release, then dispatch.
//
// v0 simplifications, documented in-line where they happen:
//
//   - Replay is single-process. We call the registered ReferenceComputer
//     once and treat its output as the canonical reference. The
//     "Verifiers" recorded on the AuditOutcome are selected from the
//     registry but no separate compute happens on each verifier; real
//     distinct verifiers are a v1+ concern.
//   - Pool independence is enforced pairwise among selected verifiers.
//     The orchestrator does not currently pass the worker's pool through
//     to the audit engine, so we cannot exclude the worker's own pool
//     from candidates; v1+ will plumb that through.
//   - History is a ring buffer of fixed capacity (AuditHistorySize).
//     We never persist it.

package audit

import (
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// Tunable knobs. All exported for inspection; we may convert to
// Engine-level config once the orchestrator wants to override them.
const (
	// AuditHistorySize caps the ring buffer of recent AuditOutcomes.
	AuditHistorySize = 10000

	// embeddingVerifiersTarget is the desired verifier set size for
	// embedding audits.
	embeddingVerifiersTarget = 3

	// rerankVerifiersTarget is the desired verifier set size for rerank
	// audits.
	rerankVerifiersTarget = 5
)

// EmbeddingThresholdByPrecision maps a worker's declared precision to
// the minimum cosine similarity an honest output is allowed to fall to.
// Below this we declare the audit failed. The tighter threshold for
// higher declared precision is how we catch precision lies (claiming
// fp16 but secretly serving int8).
var EmbeddingThresholdByPrecision = map[types.Precision]float64{
	types.PrecisionFP32: 0.9999,
	types.PrecisionFP16: 0.999,
	types.PrecisionINT8: 0.99,
}

// RerankThreshold is the Kendall tau-b threshold for a rerank audit to
// pass. Rerank outputs are integer rankings so we don't shade the
// threshold by precision the way we do for embeddings.
const RerankThreshold = 0.95

// Sentinel errors exposed for callers to type-check against.
var (
	ErrNoReferenceComputer = errors.New("audit: SetReferenceComputer must be called before audits")
	ErrUnsupportedCategory = errors.New("audit: unsupported job category")
	ErrPrecisionUnknown    = errors.New("audit: unknown precision")
	ErrInvalidWeight       = errors.New("audit: verifier weight must be > 0")
)

// verifierRecord is the engine's view of a registered verifier. Weight
// biases selection; Pool drives pairwise independence.
type verifierRecord struct {
	Node   types.NodeID
	Weight int64
	Pool   types.PoolID
}

// Engine implements iface.AuditEngine. Zero value is NOT usable; call
// NewEngine (or NewEngineWithSeed for deterministic tests).
type Engine struct {
	mu sync.RWMutex

	verifiers map[types.NodeID]verifierRecord

	// history is a ring buffer; histPos points at the next slot to
	// overwrite once we reach AuditHistorySize.
	history []types.AuditOutcome
	histPos int

	rateCtrl *rateController
	refComp  iface.ReferenceComputer

	// jobCategory indexes audited jobs to their JobCategory so a late
	// ReportDetectedFraud can feed the category EMA. types.AuditOutcome
	// carries the audited Worker now (post-foundation merge) but not the
	// Category, so we still need this side index.
	jobCategory map[types.JobID]types.JobCategory

	// rng is the engine's source of randomness for audit-rate rolls and
	// verifier selection. Tests inject a seed via NewEngineWithSeed.
	rng *rand.Rand

	// nextSeq generates AuditOutcome.ID values. Monotonic; we don't
	// care about the absolute value as long as it's unique within a
	// process lifetime.
	nextSeq uint64

	// v1.0 on-chain posting wiring. All fields are guarded by e.mu; they
	// MAY be reconfigured at runtime (SetOnchainPoster) but in practice
	// callers set them once at construction. See posting.go for the
	// signing + dispatch path.
	poster        iface.OnchainPoster
	verifierKey   *ecdsa.PrivateKey
	signer        SignerFunc     // overrides the default key-based signer
	signingDomain *signingDomain // chainID + auditAddr for digest construction
	warnFn        func(string, ...any)
}

// Verify the struct satisfies the locked interface at compile time.
var _ iface.AuditEngine = (*Engine)(nil)

// NewEngine returns an Engine seeded from the wall clock. Use
// NewEngineWithSeed in tests that need determinism. Options configure
// optional v1.0 on-chain posting state (verifier key, signing domain).
func NewEngine(opts ...EngineOption) *Engine {
	return NewEngineWithSeed(time.Now().UnixNano(), opts...)
}

// NewEngineWithSeed returns an Engine whose RNG is seeded
// deterministically. Used by tests; production callers should use
// NewEngine. Options configure optional v1.0 on-chain posting state.
func NewEngineWithSeed(seed int64, opts ...EngineOption) *Engine {
	e := &Engine{
		verifiers:   make(map[types.NodeID]verifierRecord),
		history:     make([]types.AuditOutcome, 0, AuditHistorySize),
		rateCtrl:    newRateController(),
		jobCategory: make(map[types.JobID]types.JobCategory),
		rng:         rand.New(rand.NewSource(seed)),
		warnFn:      func(format string, args ...any) { fmt.Printf(format+"\n", args...) },
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// RegisterVerifier stores a verifier with its stake-backed weight and
// pool affiliation. Weight must be positive; weight <= 0 returns an
// error. Re-registering an existing NodeID overwrites the prior record
// (so a verifier can update weight or change pool).
func (e *Engine) RegisterVerifier(node types.NodeID, weight int64, pool types.PoolID) error {
	if weight <= 0 {
		return ErrInvalidWeight
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.verifiers[node] = verifierRecord{Node: node, Weight: weight, Pool: pool}
	return nil
}

// SetReferenceComputer wires the model runner used to produce the
// reference output that every audited receipt is compared against.
// Must be called before any audit; SubmitJobForAudit / ForceAudit will
// return ErrNoReferenceComputer if not set.
func (e *Engine) SetReferenceComputer(rc iface.ReferenceComputer) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.refComp = rc
}

// CurrentAuditRate delegates to the rate controller.
func (e *Engine) CurrentAuditRate(category types.JobCategory, node types.NodeID) float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.rateCtrl.currentAuditRate(category, node)
}

// SubmitJobForAudit rolls against the current per-(category, node) audit
// rate; if the roll succeeds (rate > draw), it runs the audit and returns
// (true, outcome, nil). If the roll fails, returns (false, nil, nil) and
// the receipt skates through without verification.
//
// The draw and the rate lookup happen under RLock so concurrent rate
// changes can't tear; the actual audit work runs without the lock held.
func (e *Engine) SubmitJobForAudit(
	job types.Job,
	receipt types.JobReceipt,
) (bool, *types.AuditOutcome, error) {
	e.mu.RLock()
	rate := e.rateCtrl.currentAuditRate(job.Category, receipt.Worker)
	draw := e.rng.Float64()
	e.mu.RUnlock()

	if rate <= draw {
		return false, nil, nil
	}
	outcome, err := e.performAudit(job, receipt)
	if err != nil {
		return true, nil, err
	}
	return true, &outcome, nil
}

// ForceAudit runs the audit unconditionally. Used by the orchestrator
// for high-value or otherwise-suspicious jobs (and by tests to get
// deterministic behaviour).
func (e *Engine) ForceAudit(job types.Job, receipt types.JobReceipt) (types.AuditOutcome, error) {
	return e.performAudit(job, receipt)
}

// ReportDetectedFraud feeds an externally-discovered fraud event back
// into the control law. The audit engine itself already feeds its own
// outcomes in via performAudit; this hook is for callers (the
// orchestrator) that learn of fraud through some other channel and want
// the same control-law side effects.
//
// The audited worker is read directly from outcome.Worker (foundation
// added that field; AuditEngine populates it from job.Worker at audit
// creation time). The JobCategory is not on AuditOutcome, so we look it
// up from a side index populated by performAudit; if the JobID is
// unknown to the engine we silently no-op on the category EMA but still
// update the per-worker window.
func (e *Engine) ReportDetectedFraud(outcome types.AuditOutcome) {
	e.mu.Lock()
	defer e.mu.Unlock()
	category, ok := e.jobCategory[outcome.JobID]
	if !ok {
		return
	}
	e.rateCtrl.recordOutcome(outcome.Worker, category, outcome.Pass, outcome.Severity)
}

// performAudit runs the full audit pipeline:
//
//  1. Snapshot the reference computer pointer under RLock.
//  2. Run the reference computation without the lock held (it can be
//     slow; we don't want to block readers / RegisterVerifier callers).
//  3. Select the verifier set (pool-pairwise-independent).
//  4. Deserialize worker output + reference, score similarity, derive
//     pass/severity.
//  5. Build the AuditOutcome, append to the ring buffer, feed the
//     control law.
func (e *Engine) performAudit(
	job types.Job,
	receipt types.JobReceipt,
) (types.AuditOutcome, error) {
	e.mu.RLock()
	refComp := e.refComp
	e.mu.RUnlock()
	if refComp == nil {
		return types.AuditOutcome{}, ErrNoReferenceComputer
	}

	refOutput, err := refComp.Compute(job)
	if err != nil {
		return types.AuditOutcome{}, fmt.Errorf("audit: reference computer: %w", err)
	}

	similarity, threshold, err := e.scoreReceipt(job, receipt, refOutput)
	if err != nil {
		return types.AuditOutcome{}, err
	}

	pass, severity := classifyResult(similarity, threshold)

	// Select verifiers + assign AuditID. Both need the lock — selection
	// reads the registry, the ID generator increments nextSeq.
	e.mu.Lock()
	verifiers := e.selectVerifiersLocked(job.Category)
	seq := e.nextSeq
	e.nextSeq++
	outcome := types.AuditOutcome{
		ID:          types.AuditID(fmt.Sprintf("audit-%016x", seq)),
		JobID:       receipt.JobID,
		Worker:      job.Worker,
		Verifiers:   verifiers,
		Similarity:  similarity,
		Pass:        pass,
		Severity:    severity,
		PerformedAt: time.Now(),
	}
	e.recordOutcomeLocked(outcome, job.Category)
	e.mu.Unlock()

	// Best-effort on-chain publish. Runs OUTSIDE the lock so a slow RPC
	// can't stall concurrent audits, and errors never propagate — the
	// chain is a write-through cache, not the authoritative outcome
	// source (see posting.go).
	e.tryPostOutcome(outcome)

	return outcome, nil
}

// scoreReceipt deserializes both the worker output and the reference
// output and computes the similarity score appropriate to the job's
// category. Also returns the threshold the caller will compare against
// so the precision lookup happens in one place.
func (e *Engine) scoreReceipt(
	job types.Job,
	receipt types.JobReceipt,
	refOutput []byte,
) (similarity, threshold float64, err error) {
	switch job.Category {
	case types.JobEmbedding:
		workerVec, derr := DeserializeEmbedding(receipt.Output)
		if derr != nil {
			return 0, 0, fmt.Errorf("audit: deserialize worker embedding: %w", derr)
		}
		refVec, derr := DeserializeEmbedding(refOutput)
		if derr != nil {
			return 0, 0, fmt.Errorf("audit: deserialize reference embedding: %w", derr)
		}
		t, ok := EmbeddingThresholdByPrecision[job.Precision]
		if !ok {
			return 0, 0, fmt.Errorf("%w: %q", ErrPrecisionUnknown, job.Precision)
		}
		return cosineSimilarity(workerVec, refVec), t, nil

	case types.JobRerank:
		workerRanks, derr := DeserializeRerankScores(receipt.Output)
		if derr != nil {
			return 0, 0, fmt.Errorf("audit: deserialize worker ranks: %w", derr)
		}
		refRanks, derr := DeserializeRerankScores(refOutput)
		if derr != nil {
			return 0, 0, fmt.Errorf("audit: deserialize reference ranks: %w", derr)
		}
		return kendallTau(workerRanks, refRanks), RerankThreshold, nil

	default:
		return 0, 0, fmt.Errorf("%w: %q", ErrUnsupportedCategory, job.Category)
	}
}

// classifyResult turns a (similarity, threshold) pair into (pass,
// severity). NaN inputs (zero-norm reference vectors, degenerate rerank
// inputs) are treated as catastrophic-disagreement: severity = 1,
// pass = false.
func classifyResult(similarity, threshold float64) (bool, float64) {
	if math.IsNaN(similarity) || math.IsNaN(threshold) {
		return false, 1.0
	}
	pass := similarity >= threshold
	severity := 0.0
	if threshold > 0 {
		severity = (threshold - similarity) / threshold
	}
	if severity < 0 {
		severity = 0
	}
	if severity > 1 {
		severity = 1
	}
	return pass, severity
}

// recordOutcomeLocked appends to the history ring buffer, indexes the
// (jobID -> category) tuple, and feeds the rate controller. The worker
// is read from outcome.Worker (populated at outcome construction).
// Caller must hold e.mu (write).
func (e *Engine) recordOutcomeLocked(
	outcome types.AuditOutcome,
	category types.JobCategory,
) {
	if len(e.history) < AuditHistorySize {
		e.history = append(e.history, outcome)
	} else {
		e.history[e.histPos] = outcome
		e.histPos = (e.histPos + 1) % AuditHistorySize
	}
	e.jobCategory[outcome.JobID] = category
	e.rateCtrl.recordOutcome(outcome.Worker, category, outcome.Pass, outcome.Severity)
}

// selectVerifiersLocked picks up to N verifiers (3 for embedding, 5 for
// rerank) such that no two come from the same pool. The orchestrator
// doesn't currently surface the audited worker's own pool, so we don't
// exclude that pool here — the pairwise-independence rule is the
// guarantee for v0.
//
// Selection algorithm:
//
//  1. Snapshot the registry to a slice and Fisher-Yates shuffle it.
//     This gives a random base order with no weighting bias.
//  2. Bias the front by weight: a stable sort by weight descending
//     keeps higher-weighted verifiers earlier on ties from the shuffle,
//     so the greedy walk in step 3 prefers them but the random walk
//     still has the final word among equal weights.
//  3. Greedy walk: take each candidate iff its pool is not yet
//     represented in the chosen set. Stop at target N.
//  4. If we couldn't fill N, return what we have and print a warning
//     (the audit still runs, per § 3.6).
//
// Caller must hold e.mu (write).
func (e *Engine) selectVerifiersLocked(category types.JobCategory) []types.NodeID {
	target := embeddingVerifiersTarget
	if category == types.JobRerank {
		target = rerankVerifiersTarget
	}

	candidates := make([]verifierRecord, 0, len(e.verifiers))
	for _, v := range e.verifiers {
		candidates = append(candidates, v)
	}
	e.rng.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})
	// Stable weight bias: bubble higher weights forward without
	// disturbing intra-weight shuffle order. For small registries the
	// O(n^2) is irrelevant; replace if the verifier pool grows.
	for i := 1; i < len(candidates); i++ {
		for j := i; j > 0 && candidates[j].Weight > candidates[j-1].Weight; j-- {
			candidates[j], candidates[j-1] = candidates[j-1], candidates[j]
		}
	}

	selected := make([]types.NodeID, 0, target)
	usedPools := make(map[types.PoolID]struct{}, target)
	for _, c := range candidates {
		if _, taken := usedPools[c.Pool]; taken {
			continue
		}
		selected = append(selected, c.Node)
		usedPools[c.Pool] = struct{}{}
		if len(selected) >= target {
			break
		}
	}

	if len(selected) < target {
		// v0 — no logger dependency, just stderr. The plan explicitly
		// permits a warning + degraded audit when the verifier pool
		// can't cover the target.
		fmt.Printf(
			"audit: warning: only %d verifiers available (target %d) for category %q\n",
			len(selected), target, category,
		)
	}
	return selected
}
