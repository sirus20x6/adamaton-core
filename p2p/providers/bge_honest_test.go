package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

func TestNewBGEHonestNoBaseURLFallsBack(t *testing.T) {
	p, err := NewBGEHonest(context.Background(), types.PrecisionFP32, BGEConfig{})
	if err != nil {
		t.Fatalf("NewBGEHonest: %v", err)
	}
	if p == nil {
		t.Fatal("provider is nil")
	}
	if p.IsRealBackend() {
		t.Fatal("expected fallback mode with empty BaseURL")
	}
}

func TestNewBGEHonestWithBaseURLIsReal(t *testing.T) {
	// Note: this only checks that the client is *configured*, not that the
	// sidecar is reachable — that would require infra.
	p, err := NewBGEHonest(context.Background(), types.PrecisionFP32, BGEConfig{
		BaseURL: "http://localhost:7376",
	})
	if err != nil {
		t.Fatalf("NewBGEHonest: %v", err)
	}
	if !p.IsRealBackend() {
		t.Fatal("expected real-backend mode when BaseURL is set")
	}
}

func TestBGEHonestQuoteAccepts(t *testing.T) {
	p, err := NewBGEHonest(context.Background(), types.PrecisionFP32, BGEConfig{})
	if err != nil {
		t.Fatal(err)
	}
	job := makeEmbeddingJob("j1", []byte("hello"))
	price, ok := p.Quote(job)
	if !ok {
		t.Fatal("expected Quote to accept")
	}
	if price != job.Value {
		t.Fatalf("price: got %d want %d", price, job.Value)
	}
}

func TestBGEHonestFallbackRunMatchesHonestMock(t *testing.T) {
	// In fallback mode, BGEHonest.Run should produce a valid embedding
	// receipt identical to what HonestMock produces for the same input.
	p, err := NewBGEHonest(context.Background(), types.PrecisionFP32, BGEConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if p.IsRealBackend() {
		t.Skip("real backend wired; this test only exercises the fallback path")
	}

	honest := NewHonestMock(types.PrecisionFP32)
	job := makeEmbeddingJob("emb1", []byte("the quick brown fox"))

	bgeReceipt, err := p.Run(job)
	if err != nil {
		t.Fatalf("BGEHonest.Run: %v", err)
	}
	honestReceipt, err := honest.Run(job)
	if err != nil {
		t.Fatalf("HonestMock.Run: %v", err)
	}

	if bgeReceipt.JobID != job.ID {
		t.Fatalf("JobID: got %q want %q", bgeReceipt.JobID, job.ID)
	}
	if bgeReceipt.Worker != job.Worker {
		t.Fatalf("Worker: got %q want %q", bgeReceipt.Worker, job.Worker)
	}
	if bgeReceipt.DoneAt.IsZero() {
		t.Fatal("DoneAt should be set")
	}
	if len(bgeReceipt.Output) != EmbeddingDim*4 {
		t.Fatalf("Output length: got %d want %d", len(bgeReceipt.Output), EmbeddingDim*4)
	}
	if string(bgeReceipt.Output) != string(honestReceipt.Output) {
		t.Fatal("fallback BGEHonest output should match HonestMock byte-for-byte")
	}
}

func TestBGEHonestFallbackRerank(t *testing.T) {
	p, err := NewBGEHonest(context.Background(), types.PrecisionFP32, BGEConfig{})
	if err != nil {
		t.Fatal(err)
	}
	job := makeEmbeddingJob("rr1", []byte("q|d1|d2"))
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

// TestBGEHonestRealRerankViaOcten wires BGEHonest to a fake /v1/rerank
// sidecar and asserts the receipt carries one quantized int32 score per
// document, in document order, derived from the sidecar's float scores.
func TestBGEHonestRealRerankViaOcten(t *testing.T) {
	// Fake sidecar: scores each document by its length, returned in REVERSE
	// (score-sorted) order so the octen client's reorder-by-index is what
	// makes the receipt come out document-ordered.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/rerank" {
			http.Error(w, "wrong path", http.StatusNotFound)
			return
		}
		var req struct {
			Query     string   `json:"query"`
			Documents []string `json:"documents"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		type item struct {
			Index          int     `json:"index"`
			RelevanceScore float64 `json:"relevance_score"`
		}
		results := make([]item, len(req.Documents))
		for i, d := range req.Documents {
			results[len(req.Documents)-1-i] = item{Index: i, RelevanceScore: float64(len(d))}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": results})
	}))
	defer srv.Close()

	p, err := NewBGEHonest(context.Background(), types.PrecisionFP32, BGEConfig{BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if !p.IsRealBackend() {
		t.Fatal("expected real backend with BaseURL set")
	}

	docs := []string{"a", "bbbb", "cc"}
	payload, err := json.Marshal(RerankPayload{Query: "q", Documents: docs})
	if err != nil {
		t.Fatal(err)
	}
	job := makeEmbeddingJob("rr-real", payload)
	job.Category = types.JobRerank

	r, err := p.Run(job)
	if err != nil {
		t.Fatalf("Run rerank: %v", err)
	}
	scores, err := DeserializeRerankScores(r.Output)
	if err != nil {
		t.Fatalf("DeserializeRerankScores: %v", err)
	}
	if len(scores) != len(docs) {
		t.Fatalf("got %d scores, want %d", len(scores), len(docs))
	}
	for i, d := range docs {
		want := quantizeRerankScore(float64(len(d)))
		if scores[i] != want {
			t.Errorf("scores[%d]=%d, want %d (doc=%q)", i, scores[i], want, d)
		}
	}
}

// TestBGEHonestRealRerankBadPayload asserts a non-JSON rerank payload is
// rejected in real-backend mode rather than silently mis-scored.
func TestBGEHonestRealRerankBadPayload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"results": []any{}})
	}))
	defer srv.Close()

	p, err := NewBGEHonest(context.Background(), types.PrecisionFP32, BGEConfig{BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	job := makeEmbeddingJob("rr-bad", []byte("not json"))
	job.Category = types.JobRerank
	if _, err := p.Run(job); err == nil {
		t.Fatal("expected error for non-JSON rerank payload")
	}
}

func TestBGEHonestDefaults(t *testing.T) {
	p, err := NewBGEHonest(context.Background(), "", BGEConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if p.Precision != types.PrecisionFP32 {
		t.Fatalf("default precision: got %q want %q", p.Precision, types.PrecisionFP32)
	}
	if p.Model != "BGE-M3" {
		t.Fatalf("default model: got %q want BGE-M3", p.Model)
	}
}
