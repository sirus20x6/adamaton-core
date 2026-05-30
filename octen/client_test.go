package octen

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/sirupsen/logrus"
)

// fakeOcten stands in for the deepresearch sidecar's /v1/embeddings.
// It returns one deterministic embedding per input string, sized to
// EmbedDim, so callers can verify dim/round-trip without depending
// on a real model. inputs containing "boom" trigger a 500.
type fakeOcten struct {
	t           *testing.T
	server      *httptest.Server
	queryInputs [][]string
	docInputs   [][]string
}

func newFakeOcten(t *testing.T) *fakeOcten {
	t.Helper()
	f := &fakeOcten{t: t}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model     string   `json:"model"`
			Input     []string `json:"input"`
			InputType string   `json:"input_type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad req: "+err.Error(), http.StatusBadRequest)
			return
		}
		switch req.InputType {
		case "query":
			f.queryInputs = append(f.queryInputs, req.Input)
		case "document":
			f.docInputs = append(f.docInputs, req.Input)
		}
		for _, in := range req.Input {
			if strings.Contains(in, "boom") {
				http.Error(w, "synthetic failure", http.StatusInternalServerError)
				return
			}
		}
		items := make([]map[string]any, len(req.Input))
		for i, in := range req.Input {
			items[i] = map[string]any{
				"object":    "embedding",
				"embedding": deterministicEmbedding(in),
				"index":     i,
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"object": "list",
			"data":   items,
			"model":  req.Model,
		})
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	f.server = httptest.NewServer(mux)
	t.Cleanup(f.server.Close)
	return f
}

// deterministicEmbedding produces a unit-ish vector that's stable per
// input string. Different inputs produce visibly different vectors so
// cosine search can rank them.
func deterministicEmbedding(s string) []float32 {
	out := make([]float32, EmbedDim)
	// Hash-based fill: cheap, deterministic.
	hashed := uint32(2166136261)
	for _, b := range []byte(s) {
		hashed ^= uint32(b)
		hashed *= 16777619
	}
	for i := range out {
		hashed ^= uint32(i)
		hashed *= 16777619
		out[i] = float32(int32(hashed%2000)-1000) / 1000.0
	}
	return out
}

func TestClient_Disabled(t *testing.T) {
	c := NewClient("", "", silentLogger(t))
	if c.Enabled() {
		t.Error("empty base URL should mean disabled")
	}
	vec, err := c.EmbedQuery(context.Background(), "hello")
	if err != nil {
		t.Errorf("disabled EmbedQuery should not error, got %v", err)
	}
	if vec != nil {
		t.Errorf("disabled EmbedQuery should return nil vector, got len=%d", len(vec))
	}
	vecs, err := c.EmbedPassage(context.Background(), []string{"a", "b"})
	if err != nil {
		t.Errorf("disabled EmbedPassage should not error, got %v", err)
	}
	if vecs != nil {
		t.Errorf("disabled EmbedPassage should return nil, got %v", vecs)
	}
}

func TestClient_EmbedQuery_PrefixesQueryType(t *testing.T) {
	f := newFakeOcten(t)
	c := NewClient(f.server.URL, "octen-test", silentLogger(t))
	vec, err := c.EmbedQuery(context.Background(), "find authentication code")
	if err != nil {
		t.Fatalf("EmbedQuery: %v", err)
	}
	if len(vec) != EmbedDim {
		t.Errorf("dim mismatch: got %d want %d", len(vec), EmbedDim)
	}
	if len(f.queryInputs) != 1 {
		t.Fatalf("expected 1 query call, got %d", len(f.queryInputs))
	}
	if got := f.queryInputs[0]; len(got) != 1 || got[0] != "find authentication code" {
		t.Errorf("query input mismatch: %v", got)
	}
}

func TestClient_EmbedPassage_BatchAndOrder(t *testing.T) {
	f := newFakeOcten(t)
	c := NewClient(f.server.URL, "octen-test", silentLogger(t))
	vecs, err := c.EmbedPassage(context.Background(), []string{"alpha", "beta", "gamma"})
	if err != nil {
		t.Fatalf("EmbedPassage: %v", err)
	}
	if len(vecs) != 3 {
		t.Fatalf("expected 3 vectors, got %d", len(vecs))
	}
	if len(f.docInputs) != 1 || len(f.docInputs[0]) != 3 {
		t.Errorf("expected 1 batched doc call with 3 inputs, got %v", f.docInputs)
	}
	// Same input should produce same output across calls — proves
	// reorder-by-index is honoured.
	again, _ := c.EmbedPassage(context.Background(), []string{"beta"})
	if again[0][0] != vecs[1][0] {
		t.Errorf("deterministic embed should be stable across calls")
	}
}

func TestClient_HTTPError(t *testing.T) {
	f := newFakeOcten(t)
	c := NewClient(f.server.URL, "octen-test", silentLogger(t))
	_, err := c.EmbedQuery(context.Background(), "this boom should 500")
	if err == nil {
		t.Fatal("expected HTTP error for 'boom' input")
	}
	if !strings.Contains(err.Error(), "HTTP 500") {
		t.Errorf("expected HTTP 500 in error, got %v", err)
	}
}

func TestClient_EmptyPassage(t *testing.T) {
	f := newFakeOcten(t)
	c := NewClient(f.server.URL, "octen-test", silentLogger(t))
	vecs, err := c.EmbedPassage(context.Background(), nil)
	if err != nil {
		t.Errorf("nil input should not error, got %v", err)
	}
	if vecs != nil {
		t.Errorf("nil input should return nil, got %v", vecs)
	}
}

func TestClient_HTTPError_IncludesBodyTail(t *testing.T) {
	// The sidecar's own error message must reach the caller, not just a
	// bare status code. The fake returns "synthetic failure" as the 500
	// body for any "boom" input.
	f := newFakeOcten(t)
	c := NewClient(f.server.URL, "octen-test", silentLogger(t))
	_, err := c.EmbedQuery(context.Background(), "this boom should 500")
	if err == nil {
		t.Fatal("expected HTTP error")
	}
	if !strings.Contains(err.Error(), "HTTP 500") {
		t.Errorf("expected HTTP 500 in error, got %v", err)
	}
	if !strings.Contains(err.Error(), "synthetic failure") {
		t.Errorf("expected response body tail in error, got %v", err)
	}
}

// dimMismatchServer returns a single embedding of the given dimension,
// ignoring EmbedDim — used to drive the negative-case dim check.
func dimMismatchServer(t *testing.T, dim int) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad req", http.StatusBadRequest)
			return
		}
		items := make([]map[string]any, len(req.Input))
		for i := range req.Input {
			items[i] = map[string]any{
				"object":    "embedding",
				"embedding": make([]float32, dim),
				"index":     i,
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"object": "list",
			"data":   items,
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestClient_EmbedQuery_DimMismatchRejected(t *testing.T) {
	// Sidecar misconfigured / wrong model swapped in: emits 768-dim
	// vectors where pgvector(1024) is expected. The client must reject
	// rather than silently corrupt the index.
	srv := dimMismatchServer(t, 768)
	c := NewClient(srv.URL, "octen-test", silentLogger(t))
	_, err := c.EmbedQuery(context.Background(), "anything")
	if err == nil {
		t.Fatal("expected dim-mismatch error, got nil")
	}
	if !strings.Contains(err.Error(), "dim mismatch") {
		t.Errorf("expected 'dim mismatch' in error, got %v", err)
	}
	if !strings.Contains(err.Error(), "768") || !strings.Contains(err.Error(), "1024") {
		t.Errorf("error should report got=768 want=1024, got %v", err)
	}
}

// rerankServer stands in for the deepresearch sidecar's /v1/rerank
// cross-encoder. It scores each document by length (longer = more relevant,
// a deterministic stand-in for a real model) and — crucially — returns the
// results SORTED BY SCORE DESCENDING, not in input order, so the client's
// reorder-by-index logic is actually exercised. A query containing "boom"
// triggers a 500.
func rerankServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/rerank", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model     string   `json:"model"`
			Query     string   `json:"query"`
			Documents []string `json:"documents"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad req: "+err.Error(), http.StatusBadRequest)
			return
		}
		if strings.Contains(req.Query, "boom") {
			http.Error(w, "synthetic rerank failure", http.StatusInternalServerError)
			return
		}
		type item struct {
			Index          int     `json:"index"`
			RelevanceScore float64 `json:"relevance_score"`
		}
		results := make([]item, len(req.Documents))
		for i, d := range req.Documents {
			results[i] = item{Index: i, RelevanceScore: float64(len(d))}
		}
		// Sort descending by score so the response order != input order.
		sort.Slice(results, func(a, b int) bool {
			return results[a].RelevanceScore > results[b].RelevanceScore
		})
		_ = json.NewEncoder(w).Encode(map[string]any{"results": results})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestClient_Rerank_ReordersByIndex(t *testing.T) {
	srv := rerankServer(t)
	c := NewClient(srv.URL, "octen-test", silentLogger(t))
	docs := []string{"short", "a much longer document here", "mid len"}
	res, err := c.Rerank(context.Background(), "find the relevant one", docs)
	if err != nil {
		t.Fatalf("Rerank: %v", err)
	}
	if len(res) != len(docs) {
		t.Fatalf("got %d results, want %d", len(res), len(docs))
	}
	// Despite the server returning score-sorted results, output[i] must
	// correspond to docs[i] (score == len(docs[i])).
	for i, d := range docs {
		if res[i].Index != i {
			t.Errorf("res[%d].Index=%d, want %d (reorder-by-index failed)", i, res[i].Index, i)
		}
		if res[i].Score != float64(len(d)) {
			t.Errorf("res[%d].Score=%v, want %v", i, res[i].Score, float64(len(d)))
		}
	}
}

func TestClient_Rerank_Disabled(t *testing.T) {
	c := NewClient("", "", silentLogger(t))
	res, err := c.Rerank(context.Background(), "q", []string{"a", "b"})
	if err != nil {
		t.Errorf("disabled Rerank should not error, got %v", err)
	}
	if res != nil {
		t.Errorf("disabled Rerank should return nil, got %v", res)
	}
}

func TestClient_Rerank_EmptyDocs(t *testing.T) {
	srv := rerankServer(t)
	c := NewClient(srv.URL, "octen-test", silentLogger(t))
	res, err := c.Rerank(context.Background(), "q", nil)
	if err != nil {
		t.Errorf("empty docs should not error, got %v", err)
	}
	if res != nil {
		t.Errorf("empty docs should return nil, got %v", res)
	}
}

func TestClient_Rerank_HTTPError(t *testing.T) {
	srv := rerankServer(t)
	c := NewClient(srv.URL, "octen-test", silentLogger(t))
	_, err := c.Rerank(context.Background(), "this boom should 500", []string{"a"})
	if err == nil {
		t.Fatal("expected HTTP error for 'boom' query")
	}
	if !strings.Contains(err.Error(), "HTTP 500") {
		t.Errorf("expected HTTP 500 in error, got %v", err)
	}
	if !strings.Contains(err.Error(), "synthetic rerank failure") {
		t.Errorf("expected body tail in error, got %v", err)
	}
}

func TestClient_Rerank_CountMismatchRejected(t *testing.T) {
	// Sidecar returns fewer results than documents — the client must reject
	// rather than silently produce a short score slice.
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/rerank", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"results": []map[string]any{{"index": 0, "relevance_score": 1.0}},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "octen-test", silentLogger(t))
	_, err := c.Rerank(context.Background(), "q", []string{"a", "b", "c"})
	if err == nil {
		t.Fatal("expected count-mismatch error")
	}
	if !strings.Contains(err.Error(), "1 results for 3 documents") {
		t.Errorf("expected count mismatch detail, got %v", err)
	}
}

func silentLogger(t *testing.T) *logrus.Logger {
	t.Helper()
	l := logrus.New()
	l.SetLevel(logrus.WarnLevel)
	l.SetOutput(io.Discard)
	return l
}
