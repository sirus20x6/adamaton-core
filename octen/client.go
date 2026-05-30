// Package octen wraps the deepresearch sidecar's /v1/embeddings
// endpoint (OpenAI-compatible) — the Octen-Embedding-0.6B model (a
// Qwen3-Embedding LoRA) that emits 1024-dim vectors used by SkillRAE
// dense retrieval, contextmode dense search, evolve memory queries,
// and the nano-research skill compile path.
//
// Splitting this client out of delegator/contextmode lets the embedder
// be reused without pulling in the rest of contextmode's RAG stack —
// evolve only needs the embed call, not the chunker/compressor/index.
package octen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// EmbedDim is the embedding dimension Octen-Embedding-0.6B emits.
// Hard-coded here because pgvector's vector(N) requires the dim at
// index-creation time. If a different embedder is wired in, change
// this AND the migration's vector(...) declaration in lock-step.
const EmbedDim = 1024

// embedTimeout bounds a single embed call. 45ms per query on CPU is
// the deepresearch-measured wall clock; the budget here is generous
// so a transient sidecar pause doesn't bubble into the caller's view.
const embedTimeout = 5 * time.Second

// Client is a thin HTTP wrapper around the deepresearch sidecar's
// /v1/embeddings endpoint. When BaseURL is empty, every method
// returns nil + nil to signal "no embedder configured" — callers
// treat that as a graceful degradation back to BM25-only retrieval.
type Client struct {
	BaseURL string
	Model   string
	HTTP    *http.Client
	Logger  *logrus.Logger
}

// NewClient builds a client with sensible defaults. baseURL="" returns
// a disabled client (every method short-circuits).
func NewClient(baseURL, model string, logger *logrus.Logger) *Client {
	return &Client{
		BaseURL: baseURL,
		Model:   model,
		HTTP:    &http.Client{Timeout: embedTimeout},
		Logger:  logger,
	}
}

// Enabled reports whether the client has a backing URL.
func (c *Client) Enabled() bool {
	return c != nil && c.BaseURL != ""
}

type embedReq struct {
	Model     string   `json:"model,omitempty"`
	Input     []string `json:"input"`
	InputType string   `json:"input_type,omitempty"`
}

type embedRespItem struct {
	Embedding []float32 `json:"embedding"`
	Index     int       `json:"index"`
}

type embedResp struct {
	Data []embedRespItem `json:"data"`
}

// EmbedQuery returns a single query embedding with the "query"
// input_type prefix (so Octen / Qwen3-Embedding apply their asymmetric
// instruction template). Returns nil + nil when the client is disabled.
func (c *Client) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	if !c.Enabled() {
		return nil, nil
	}
	out, err := c.embed(ctx, []string{text}, "query")
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, errors.New("octen: empty response")
	}
	return out[0], nil
}

// EmbedPassage returns one embedding per input string with the
// "document" prefix. Caller batches up to ~32 passages per call (the
// sidecar handles batching internally). Returns nil + nil when
// disabled.
func (c *Client) EmbedPassage(ctx context.Context, texts []string) ([][]float32, error) {
	if !c.Enabled() {
		return nil, nil
	}
	if len(texts) == 0 {
		return nil, nil
	}
	return c.embed(ctx, texts, "document")
}

type rerankReq struct {
	Model     string   `json:"model,omitempty"`
	Query     string   `json:"query"`
	Documents []string `json:"documents"`
	TopN      int      `json:"top_n,omitempty"`
}

// rerankRespItem mirrors the deepresearch sidecar's /v1/rerank result
// shape (Jina/Cohere-compatible): each item carries the original document
// index and a float relevance score. The response is NOT guaranteed to be
// in input order — it may be sorted by score — so callers must reorder by
// Index.
type rerankRespItem struct {
	Index          int     `json:"index"`
	RelevanceScore float64 `json:"relevance_score"`
}

type rerankResp struct {
	Results []rerankRespItem `json:"results"`
}

// RerankResult pairs a document's original index with its relevance score,
// in the caller's original document order (Rerank reorders by Index before
// returning). Score is the sidecar's raw relevance score; higher is more
// relevant. The cross-encoder is not calibrated to any fixed range, so
// treat scores as ordinal, not absolute.
type RerankResult struct {
	Index int
	Score float64
}

// Rerank scores each document against the query using the deepresearch
// sidecar's /v1/rerank cross-encoder endpoint. It returns one RerankResult
// per input document, in the SAME order as the documents slice (the
// sidecar's response, which may be score-sorted, is reordered by index
// before returning). Returns nil + nil when the client is disabled, and
// nil + nil when documents is empty.
func (c *Client) Rerank(ctx context.Context, query string, documents []string) ([]RerankResult, error) {
	if !c.Enabled() {
		return nil, nil
	}
	if len(documents) == 0 {
		return nil, nil
	}

	body, err := json.Marshal(rerankReq{
		Model:     c.Model,
		Query:     query,
		Documents: documents,
	})
	if err != nil {
		return nil, fmt.Errorf("octen: rerank marshal: %w", err)
	}

	reqCtx, cancel := context.WithTimeout(ctx, embedTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost,
		c.BaseURL+"/v1/rerank", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("octen: rerank build req: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("octen: rerank do: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		return nil, fmt.Errorf("octen: rerank HTTP %d: %s", resp.StatusCode, tail(string(respBody), 200))
	}

	var parsed rerankResp
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("octen: rerank decode: %w", err)
	}
	if len(parsed.Results) != len(documents) {
		return nil, fmt.Errorf("octen: rerank got %d results for %d documents",
			len(parsed.Results), len(documents))
	}

	// Reorder by index so output[i] corresponds to documents[i] regardless
	// of whether the sidecar sorted by score.
	out := make([]RerankResult, len(documents))
	seen := make([]bool, len(documents))
	for _, item := range parsed.Results {
		if item.Index < 0 || item.Index >= len(out) {
			return nil, fmt.Errorf("octen: rerank index %d out of range", item.Index)
		}
		if seen[item.Index] {
			return nil, fmt.Errorf("octen: rerank duplicate index %d", item.Index)
		}
		seen[item.Index] = true
		out[item.Index] = RerankResult{Index: item.Index, Score: item.RelevanceScore}
	}
	return out, nil
}

func (c *Client) embed(ctx context.Context, inputs []string, inputType string) ([][]float32, error) {
	body, err := json.Marshal(embedReq{
		Model:     c.Model,
		Input:     inputs,
		InputType: inputType,
	})
	if err != nil {
		return nil, fmt.Errorf("octen: marshal: %w", err)
	}

	reqCtx, cancel := context.WithTimeout(ctx, embedTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost,
		c.BaseURL+"/v1/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("octen: build req: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("octen: do: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Include a bounded tail of the body so the sidecar's own error
		// message (model not loaded, bad input_type, OOM) reaches the
		// caller's logs instead of a bare status code. Mirrors llmclient's
		// HTTP-error formatting.
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		return nil, fmt.Errorf("octen: HTTP %d: %s", resp.StatusCode, tail(string(respBody), 200))
	}

	var parsed embedResp
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("octen: decode: %w", err)
	}
	if len(parsed.Data) != len(inputs) {
		return nil, fmt.Errorf("octen: got %d embeddings for %d inputs", len(parsed.Data), len(inputs))
	}

	// Reorder by `index` since the response isn't guaranteed to match
	// input order.
	out := make([][]float32, len(inputs))
	for _, item := range parsed.Data {
		if item.Index < 0 || item.Index >= len(out) {
			return nil, fmt.Errorf("octen: index %d out of range", item.Index)
		}
		if len(item.Embedding) != EmbedDim {
			return nil, fmt.Errorf("octen: embedding dim mismatch: got %d want %d",
				len(item.Embedding), EmbedDim)
		}
		out[item.Index] = item.Embedding
	}
	return out, nil
}

// tail returns the last n bytes of s, prefixed with "..." when truncated.
// Mirrors llmclient.tail so embed errors surface the sidecar's own message.
func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "..." + s[len(s)-n:]
}
