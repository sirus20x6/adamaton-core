package providers

import (
	"bytes"
	"fmt"
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

func makeEmbeddingJob(id string, payload []byte) types.Job {
	return types.Job{
		ID:        types.JobID(id),
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP32,
		Payload:   payload,
		Value:     1 * types.USDC,
		OfferedAt: time.Now(),
		Publisher: types.NodeID("publisher"),
		Worker:    types.NodeID("worker-honest"),
	}
}

func TestHonestMockQuoteAcceptsEverything(t *testing.T) {
	p := NewHonestMock(types.PrecisionFP32)
	job := makeEmbeddingJob("j1", []byte("hello"))
	price, ok := p.Quote(job)
	if !ok {
		t.Fatal("expected Quote to accept")
	}
	if price != job.Value {
		t.Fatalf("price: got %d want %d", price, job.Value)
	}
}

func TestHonestMockDeterministic(t *testing.T) {
	p := NewHonestMock(types.PrecisionFP32)
	rng := rand.New(rand.NewSource(42))

	for i := 0; i < 1000; i++ {
		payload := make([]byte, 1+rng.Intn(256))
		rng.Read(payload)
		job := makeEmbeddingJob(fmt.Sprintf("j%d", i), payload)
		r1, err := p.Run(job)
		if err != nil {
			t.Fatalf("Run #%d (first): %v", i, err)
		}
		r2, err := p.Run(job)
		if err != nil {
			t.Fatalf("Run #%d (second): %v", i, err)
		}
		if !bytes.Equal(r1.Output, r2.Output) {
			t.Fatalf("payload %d: outputs differ across runs", i)
		}
		if r1.JobID != job.ID {
			t.Fatalf("JobID: got %q want %q", r1.JobID, job.ID)
		}
		if r1.Worker != job.Worker {
			t.Fatalf("Worker: got %q want %q", r1.Worker, job.Worker)
		}
		if r1.DoneAt.IsZero() {
			t.Fatal("DoneAt should be set")
		}
	}
}

func TestHonestMockOutputIsValidEmbedding(t *testing.T) {
	p := NewHonestMock(types.PrecisionFP32)
	job := makeEmbeddingJob("emb1", []byte("test payload"))
	r, err := p.Run(job)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(r.Output) != EmbeddingDim*4 {
		t.Fatalf("Output length: got %d want %d", len(r.Output), EmbeddingDim*4)
	}
	v, err := DeserializeEmbedding(r.Output)
	if err != nil {
		t.Fatalf("DeserializeEmbedding: %v", err)
	}
	// Should be unit length.
	var sumSq float64
	for _, f := range v {
		sumSq += float64(f) * float64(f)
	}
	norm := math.Sqrt(sumSq)
	if math.Abs(norm-1.0) > 1e-3 {
		t.Fatalf("vector not unit length: |v| = %f", norm)
	}
}

func TestHonestMockDifferentPayloadsDifferOutputs(t *testing.T) {
	p := NewHonestMock(types.PrecisionFP32)
	j1 := makeEmbeddingJob("j1", []byte("payload-A"))
	j2 := makeEmbeddingJob("j2", []byte("payload-B"))
	r1, err := p.Run(j1)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := p.Run(j2)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(r1.Output, r2.Output) {
		t.Fatal("different payloads should yield different outputs")
	}
}

func TestHonestMockRerankShape(t *testing.T) {
	p := NewHonestMock(types.PrecisionFP32)
	job := makeEmbeddingJob("rr1", []byte("query|doc1|doc2"))
	job.Category = types.JobRerank
	r, err := p.Run(job)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	scores, err := DeserializeRerankScores(r.Output)
	if err != nil {
		t.Fatalf("DeserializeRerankScores: %v", err)
	}
	if len(scores) == 0 {
		t.Fatal("expected at least one rerank score")
	}
}

func TestNewHonestMockDefaults(t *testing.T) {
	p := NewHonestMock("")
	if p.Precision != types.PrecisionFP32 {
		t.Fatalf("default precision: got %q want %q", p.Precision, types.PrecisionFP32)
	}
	if p.Model != "BGE-M3" {
		t.Fatalf("default model: got %q want BGE-M3", p.Model)
	}
}
