package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/sirus20x6/adamaton-core/octen"
	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// rerankScoreScale fixes the float→int32 quantization for rerank scores on
// the wire. The serde wire format carries int32 scores (the audit engine
// compares element-for-element), but the octen cross-encoder emits float
// relevance scores. Multiplying by this scale and rounding preserves ~6
// significant decimal digits of ordering signal while keeping the score
// well inside int32 range for any sane relevance value. Honest providers
// MUST agree on this constant so two independent runs serialize bit-equal
// scores for the same sidecar output.
const rerankScoreScale = 1e6

// RerankPayload is the JSON contract for a rerank job's Payload. A rerank
// Job carries a single query plus the candidate documents to score; the
// provider returns one int32 score per document, in document order, via
// SerializeRerankScores. The HonestMock placeholder predates this schema
// (it emitted a single hash-derived score); BGEHonest is the first provider
// to honour the real shape.
type RerankPayload struct {
	Query     string   `json:"query"`
	Documents []string `json:"documents"`
}

// quantizeRerankScore maps a float relevance score to the int32 wire form
// used by SerializeRerankScores, clamping to int32 bounds so a pathological
// sidecar value can't wrap around.
func quantizeRerankScore(f float64) int32 {
	scaled := math.Round(f * rerankScoreScale)
	if scaled > math.MaxInt32 {
		return math.MaxInt32
	}
	if scaled < math.MinInt32 {
		return math.MinInt32
	}
	return int32(scaled)
}

// Static interface assertion.
var _ iface.ComputeProvider = (*BGEHonest)(nil)

// BGEHonest is the "real" BGE-M3 embedding provider. It wraps the existing
// octen package, which is an HTTP client for the deepresearch sidecar's
// /v1/embeddings endpoint serving Octen-Embedding-0.6B (a Qwen3-Embedding
// LoRA, 1024-dim — matches BGE-M3's dimensionality and is the v0 stand-in
// for true BGE-M3).
//
// Job.Payload contract for embedding jobs: UTF-8 encoded input text. The
// provider passes this to octen.EmbedQuery as a single query string, gets
// back a 1024-dim []float32, L2-normalizes it (octen returns model-raw
// vectors that are *approximately* unit-length but we re-normalize to be
// strict about the wire contract), and serializes it via SerializeEmbedding.
//
// Fallback behavior: if no octen client URL is configured (i.e. the
// sidecar isn't deployed in the test environment), Run falls back to
// HonestMock. This keeps BGEHonest usable as a stand-in for "real compute"
// in unit tests without requiring the network/sidecar. The fallback is
// documented per-call by checking p.IsRealBackend().
//
// TODO(v1+): octen does not currently expose a Precision knob (fp32 vs
// fp16 vs int8) — the sidecar always serves whatever quantization it was
// loaded with. Once the sidecar grows a per-request precision selector,
// thread p.Precision through to the octen call. Surfaced separately; do
// not modify octen from within the foundation work.
//
// Rerank: in real-backend mode rerank jobs are scored against the
// deepresearch sidecar's /v1/rerank cross-encoder via octen.Rerank (the
// job Payload is a JSON RerankPayload of query + documents). When no real
// backend is configured the rerank path falls back to HonestMock's
// placeholder scoring, same as the embedding path.
type BGEHonest struct {
	Precision types.Precision
	Model     string

	// embedder is the underlying octen client. nil means "fallback to
	// HonestMock" (see IsRealBackend).
	embedder *octen.Client
	// fallback is the deterministic provider used when no octen client is
	// available. Always set so Run is safe to call.
	fallback *HonestMock

	// embedTimeout caps a single embed call (separate from octen's own
	// internal timeout, which is generous).
	embedTimeout time.Duration
}

// BGEConfig configures NewBGEHonest. Empty BaseURL forces fallback mode.
type BGEConfig struct {
	// BaseURL is the deepresearch sidecar URL (e.g. http://localhost:7376).
	// Empty → fallback to HonestMock.
	BaseURL string
	// Model is the model name passed to octen. Default: octen-embed-0.6b.
	Model string
	// Logger is optional; nil → a default logger is used.
	Logger *logrus.Logger
	// Timeout for a single Run call. Default: 5s.
	Timeout time.Duration
}

// NewBGEHonest builds a BGE-M3 honest provider. ctx is reserved for v1+
// initialization (e.g. a health probe) — in v0 the function does not block
// on the sidecar so it is always quick.
//
// If cfg.BaseURL is empty, the provider transparently falls back to
// HonestMock for every Run call. The static iface assertion still holds.
func NewBGEHonest(ctx context.Context, precision types.Precision, cfg BGEConfig) (*BGEHonest, error) {
	_ = ctx // reserved for future health-probe behavior
	if precision == "" {
		precision = types.PrecisionFP32
	}
	model := cfg.Model
	if model == "" {
		model = "octen-embed-0.6b"
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	logger := cfg.Logger
	if logger == nil {
		logger = logrus.New()
	}

	p := &BGEHonest{
		Precision:    precision,
		Model:        "BGE-M3",
		fallback:     NewHonestMock(precision),
		embedTimeout: timeout,
	}
	if cfg.BaseURL != "" {
		p.embedder = octen.NewClient(cfg.BaseURL, model, logger)
	}
	return p, nil
}

// IsRealBackend reports whether Run will call the real octen sidecar (true)
// or transparently fall back to HonestMock (false). Used by tests to assert
// the right expectation for the current environment.
func (p *BGEHonest) IsRealBackend() bool {
	return p.embedder != nil && p.embedder.Enabled()
}

// Quote accepts every job at face value, same policy as the mocks.
// Pricing policy belongs to higher-level code.
func (p *BGEHonest) Quote(job types.Job) (types.Money, bool) {
	return job.Value, true
}

// Run executes the job. In real-backend mode it calls octen.EmbedQuery with
// the payload as UTF-8 text (embedding jobs) or octen.Rerank with the
// RerankPayload-decoded payload (rerank jobs). In fallback mode — or for
// rerank jobs when no real backend is configured — it delegates to
// HonestMock.
func (p *BGEHonest) Run(job types.Job) (types.JobReceipt, error) {
	if !p.IsRealBackend() {
		return p.fallback.Run(job)
	}
	if job.Category == types.JobRerank {
		return p.runRerank(job)
	}

	ctx, cancel := context.WithTimeout(context.Background(), p.embedTimeout)
	defer cancel()

	text := string(job.Payload)
	vec, err := p.embedder.EmbedQuery(ctx, text)
	if err != nil {
		return types.JobReceipt{}, fmt.Errorf("bge_honest: octen embed: %w", err)
	}
	if len(vec) != EmbeddingDim {
		return types.JobReceipt{}, fmt.Errorf("bge_honest: octen returned %d-dim vector, want %d", len(vec), EmbeddingDim)
	}
	// Re-normalize defensively — octen returns model-raw vectors, which are
	// usually unit-length but we want a strict invariant on the wire.
	if err := l2Normalize(vec); err != nil {
		return types.JobReceipt{}, fmt.Errorf("bge_honest: degenerate zero vector from octen")
	}
	return types.JobReceipt{
		JobID:  job.ID,
		Worker: job.Worker,
		Output: SerializeEmbedding(vec),
		DoneAt: time.Now(),
	}, nil
}

// runRerank handles a rerank job against the real octen sidecar. The job's
// Payload is a JSON-encoded RerankPayload (query + documents); the receipt's
// Output is the SerializeRerankScores wire form, one int32 score per
// document in document order. Scores are quantized from the sidecar's float
// relevance scores via quantizeRerankScore so the int32 wire contract holds.
func (p *BGEHonest) runRerank(job types.Job) (types.JobReceipt, error) {
	var payload RerankPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return types.JobReceipt{}, fmt.Errorf("bge_honest: rerank payload: %w", err)
	}
	if len(payload.Documents) == 0 {
		return types.JobReceipt{}, fmt.Errorf("bge_honest: rerank payload has no documents")
	}

	ctx, cancel := context.WithTimeout(context.Background(), p.embedTimeout)
	defer cancel()

	results, err := p.embedder.Rerank(ctx, payload.Query, payload.Documents)
	if err != nil {
		return types.JobReceipt{}, fmt.Errorf("bge_honest: octen rerank: %w", err)
	}
	if len(results) != len(payload.Documents) {
		return types.JobReceipt{}, fmt.Errorf("bge_honest: octen rerank returned %d scores, want %d",
			len(results), len(payload.Documents))
	}

	scores := make([]int32, len(results))
	for i, r := range results {
		scores[i] = quantizeRerankScore(r.Score)
	}
	return types.JobReceipt{
		JobID:  job.ID,
		Worker: job.Worker,
		Output: SerializeRerankScores(scores),
		DoneAt: time.Now(),
	}, nil
}
