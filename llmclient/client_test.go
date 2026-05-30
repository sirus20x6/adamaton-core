package llmclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func fakeChatServer(t *testing.T, responseText string, hits *atomic.Int64) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method != http.MethodPost {
			http.Error(w, "wrong method", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path != "/chat/completions" {
			http.Error(w, "wrong path: "+r.URL.Path, http.StatusNotFound)
			return
		}
		resp := map[string]any{
			"choices": []map[string]any{{
				"message":       map[string]any{"role": "assistant", "content": responseText},
				"finish_reason": "stop",
			}},
			"usage": map[string]int{"prompt_tokens": 42, "completion_tokens": 17, "total_tokens": 59},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
}

func TestCompleteWithoutSinkReturnsText(t *testing.T) {
	var hits atomic.Int64
	srv := fakeChatServer(t, "hello world", &hits)
	defer srv.Close()

	c := NewClient(srv.URL, "test-key", "qwen3.6-27b-base")
	resp, err := c.Complete(context.Background(), ChatRequest{
		System: "you are a test fixture",
		User:   "say hello",
	})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if resp.Text != "hello world" {
		t.Errorf("Text=%q want %q", resp.Text, "hello world")
	}
	if resp.InputTokens != 42 || resp.OutputTokens != 17 {
		t.Errorf("usage=(%d,%d) want (42,17)", resp.InputTokens, resp.OutputTokens)
	}
	if resp.TraceID == uuid.Nil {
		t.Error("TraceID should be non-nil even without a sink so callers can chain")
	}
	if hits.Load() != 1 {
		t.Errorf("hits=%d want 1", hits.Load())
	}
}

func TestCompleteTextShimMatchesR2GSurface(t *testing.T) {
	var hits atomic.Int64
	srv := fakeChatServer(t, "drop-in works", &hits)
	defer srv.Close()
	c := NewClient(srv.URL, "", "qwen3.6-27b-base")
	out, err := c.CompleteText(context.Background(), []Message{
		{Role: "system", Content: "be brief"},
		{Role: "user", Content: "ping"},
	}, CompletionOptions{MaxTokens: 16})
	if err != nil {
		t.Fatalf("CompleteText: %v", err)
	}
	if out != "drop-in works" {
		t.Errorf("got %q want %q", out, "drop-in works")
	}
}

func TestSkillAndMemoryContextLandInAssembledPrompt(t *testing.T) {
	req := ChatRequest{
		System:        "sys",
		SkillContext:  "skill",
		MemoryContext: "memory",
		User:          "user",
	}
	got := assembledPromptForTrace(req)
	for _, sub := range []string{"[system]", "sys", "[skill_context]", "skill", "[memory_context]", "memory", "[user]", "user"} {
		if !strings.Contains(got, sub) {
			t.Errorf("assembled prompt missing %q\n---\n%s\n---", sub, got)
		}
	}
}

func TestWithNoThinkPrefixSkipsSystem(t *testing.T) {
	in := []Message{
		{Role: "system", Content: "be quiet"},
		{Role: "user", Content: "ping"},
		{Role: "user", Content: "pong"},
	}
	out := withNoThinkPrefix(in)
	if out[0].Content != "be quiet" {
		t.Error("system message should be untouched")
	}
	if !strings.HasPrefix(out[1].Content, "/no_think\n") {
		t.Errorf("first user message should have /no_think prefix, got %q", out[1].Content)
	}
	if strings.HasPrefix(out[2].Content, "/no_think") {
		t.Error("only the first non-system message should be prefixed")
	}
}

func TestWithNoThinkPrefixIdempotent(t *testing.T) {
	in := []Message{{Role: "user", Content: "/no_think\nalready"}}
	out := withNoThinkPrefix(in)
	if out[0].Content != "/no_think\nalready" {
		t.Errorf("idempotent fail: %q", out[0].Content)
	}
}

func TestAttachSessionMintsIDWhenZero(t *testing.T) {
	c := NewClient("http://example.invalid", "", "m")
	got := c.AttachSession(Session{Kind: "test"})
	if got.ID == uuid.Nil {
		t.Error("AttachSession should mint a non-nil id when zero passed")
	}
	if got.Kind != "test" {
		t.Errorf("kind lost: %q", got.Kind)
	}
}

func TestSinkDropsWhenBufferFull(t *testing.T) {
	// Construct a sink with no DB pool — Enqueue will short-circuit before
	// touching the chan. We test the dropped path by enqueueing through a
	// sink that is configured but whose pool is nil.
	s := NewSink(SinkConfig{Pool: nil, Buffer: 1})
	for i := 0; i < 100; i++ {
		s.Enqueue(traceRow{ID: uuid.New(), SessionID: uuid.New()})
	}
	// With nil pool, Enqueue short-circuits to a no-op; this asserts the
	// guard rather than the drop semantics.
	if s.Dropped() != 0 {
		t.Errorf("nil-pool sink should silently no-op, not drop; got %d", s.Dropped())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	s.Stop(ctx)
}

// flakyChatServer fails the first failN requests with the given status,
// then succeeds with responseText. It records every hit so a test can
// assert the retry count. If retryAfter > 0 it is sent as a Retry-After
// header (delta-seconds) on the failing responses.
func flakyChatServer(t *testing.T, failN int, status int, retryAfterSecs int, responseText string, hits *atomic.Int64) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := hits.Add(1)
		if int(n) <= failN {
			if retryAfterSecs > 0 {
				w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfterSecs))
			}
			http.Error(w, "transient boom", status)
			return
		}
		resp := map[string]any{
			"choices": []map[string]any{{
				"message":       map[string]any{"role": "assistant", "content": responseText},
				"finish_reason": "stop",
			}},
			"usage": map[string]int{"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
}

func TestPostChatRetriesTransient5xxThenSucceeds(t *testing.T) {
	var hits atomic.Int64
	// Fail twice with 503, then succeed. With retryBaseDelay=200ms and full
	// jitter the total wait is small; bound the test with a context anyway.
	srv := flakyChatServer(t, 2, http.StatusServiceUnavailable, 0, "recovered", &hits)
	defer srv.Close()

	c := NewClient(srv.URL, "", "m")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	resp, err := c.Complete(ctx, ChatRequest{User: "hi"})
	if err != nil {
		t.Fatalf("Complete after retries: %v", err)
	}
	if resp.Text != "recovered" {
		t.Errorf("Text=%q want recovered", resp.Text)
	}
	if got := hits.Load(); got != 3 {
		t.Errorf("hits=%d want 3 (2 failures + 1 success)", got)
	}
}

func TestPostChatRetries429(t *testing.T) {
	var hits atomic.Int64
	srv := flakyChatServer(t, 1, http.StatusTooManyRequests, 0, "ok", &hits)
	defer srv.Close()
	c := NewClient(srv.URL, "", "m")
	if _, err := c.Complete(context.Background(), ChatRequest{User: "hi"}); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if got := hits.Load(); got != 2 {
		t.Errorf("hits=%d want 2 (1x 429 + 1 success)", got)
	}
}

func TestPostChatDoesNotRetryNonTransient4xx(t *testing.T) {
	var hits atomic.Int64
	// 400 is a hard failure — the same bad request will fail identically,
	// so we must not retry it.
	srv := flakyChatServer(t, 100, http.StatusBadRequest, 0, "unused", &hits)
	defer srv.Close()
	c := NewClient(srv.URL, "", "m")
	_, err := c.Complete(context.Background(), ChatRequest{User: "hi"})
	if err == nil {
		t.Fatal("expected error on persistent 400")
	}
	if !strings.Contains(err.Error(), "HTTP 400") {
		t.Errorf("error should carry HTTP 400, got %v", err)
	}
	if got := hits.Load(); got != 1 {
		t.Errorf("hits=%d want 1 (no retry on 4xx)", got)
	}
}

func TestPostChatGivesUpAfterMaxRetries(t *testing.T) {
	var hits atomic.Int64
	// Always 500. We should attempt 1 + maxRetries times then give up.
	srv := flakyChatServer(t, 1<<30, http.StatusInternalServerError, 0, "never", &hits)
	defer srv.Close()
	c := NewClient(srv.URL, "", "m")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_, err := c.Complete(ctx, ChatRequest{User: "hi"})
	if err == nil {
		t.Fatal("expected error after exhausting retries")
	}
	if got := hits.Load(); int(got) != maxRetries+1 {
		t.Errorf("hits=%d want %d (1 initial + %d retries)", got, maxRetries+1, maxRetries)
	}
}

func TestParseRetryAfter(t *testing.T) {
	if d := parseRetryAfter("3"); d != 3*time.Second {
		t.Errorf("delta-seconds: got %v want 3s", d)
	}
	if d := parseRetryAfter(""); d != 0 {
		t.Errorf("empty: got %v want 0", d)
	}
	if d := parseRetryAfter("-5"); d != 0 {
		t.Errorf("negative: got %v want 0", d)
	}
	if d := parseRetryAfter("not-a-number"); d != 0 {
		t.Errorf("garbage: got %v want 0", d)
	}
	// HTTP-date in the future yields a positive (approximate) duration.
	future := time.Now().Add(2 * time.Second).UTC().Format(http.TimeFormat)
	if d := parseRetryAfter(future); d <= 0 || d > 3*time.Second {
		t.Errorf("http-date: got %v want ~2s", d)
	}
}

func TestBackoffDelayRespectsRetryAfterAndCap(t *testing.T) {
	// Retry-After overrides computed backoff.
	if d := backoffDelay(0, 5*time.Second); d != 5*time.Second {
		t.Errorf("retry-after override: got %v want 5s", d)
	}
	// Retry-After above the cap is clamped.
	if d := backoffDelay(0, time.Hour); d != retryMaxBackoff {
		t.Errorf("retry-after clamp: got %v want %v", d, retryMaxBackoff)
	}
	// Full jitter keeps every computed delay within [0, cap].
	for attempt := 0; attempt < 20; attempt++ {
		d := backoffDelay(attempt, 0)
		if d < 0 || d > retryMaxBackoff {
			t.Errorf("attempt %d: delay %v out of [0, %v]", attempt, d, retryMaxBackoff)
		}
	}
}

func TestCompleteRespectsRetryAfterHeader(t *testing.T) {
	var hits atomic.Int64
	// One 429 carrying Retry-After: 1, then success. The retry must wait
	// at least ~1s (the server's pacing), not the sub-200ms base backoff.
	srv := flakyChatServer(t, 1, http.StatusTooManyRequests, 1, "paced", &hits)
	defer srv.Close()
	c := NewClient(srv.URL, "", "m")
	start := time.Now()
	resp, err := c.Complete(context.Background(), ChatRequest{User: "hi"})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if resp.Text != "paced" {
		t.Errorf("Text=%q want paced", resp.Text)
	}
	if elapsed := time.Since(start); elapsed < 900*time.Millisecond {
		t.Errorf("expected to honour Retry-After ~1s, only waited %v", elapsed)
	}
}

func TestCompleteReturnsImmediatelyOnDeadlineExceeded(t *testing.T) {
	var hits atomic.Int64
	srv := fakeChatServer(t, "unreached", &hits)
	defer srv.Close()
	c := NewClient(srv.URL, "", "m")
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, err := c.Complete(ctx, ChatRequest{User: "hi"})
	if err == nil {
		t.Fatal("expected deadline-exceeded error")
	}
	if !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Errorf("error should wrap deadline exceeded, got %v", err)
	}
	if got := hits.Load(); got != 0 {
		t.Errorf("no request should be sent on an already-expired ctx; hits=%d", got)
	}
}

func TestCompleteReturnsImmediatelyOnCancel(t *testing.T) {
	var hits atomic.Int64
	srv := fakeChatServer(t, "unreached", &hits)
	defer srv.Close()
	c := NewClient(srv.URL, "", "m")
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel before the call
	_, err := c.Complete(ctx, ChatRequest{User: "hi"})
	if err == nil {
		t.Fatal("expected cancellation error")
	}
	if !strings.Contains(err.Error(), context.Canceled.Error()) {
		t.Errorf("error should wrap context.Canceled, got %v", err)
	}
	if got := hits.Load(); got != 0 {
		t.Errorf("no request should be sent on a cancelled ctx; hits=%d", got)
	}
}

// TestSinkDropsOnFullBuffer exercises the real drop path (sink.go:155-162):
// a non-nil pool with a buffered channel that no worker is draining. We
// build the TraceSink directly (white-box, same package) with a sentinel
// pool and zero running workers so Enqueue's only outlet is the full
// channel — every enqueue past capacity must increment the drop counter.
func TestSinkDropsOnFullBuffer(t *testing.T) {
	const cap = 2
	s := &TraceSink{
		pool:    &pgxpool.Pool{}, // non-nil sentinel; never dereferenced by Enqueue
		ch:      make(chan traceRow, cap),
		metrics: NewSinkMetrics(),
	}
	const enqueued = 10
	for i := 0; i < enqueued; i++ {
		s.Enqueue(traceRow{ID: uuid.New(), SessionID: uuid.New()})
	}
	// The first `cap` rows fit in the buffer; the rest are dropped.
	wantDropped := int64(enqueued - cap)
	if got := s.Dropped(); got != wantDropped {
		t.Errorf("Dropped()=%d want %d", got, wantDropped)
	}
	// The buffer should hold exactly cap rows (none drained).
	if got := len(s.ch); got != cap {
		t.Errorf("buffered=%d want %d", got, cap)
	}
}

func TestAssembleMessagesOrder(t *testing.T) {
	msgs := assembleMessages(ChatRequest{
		System:        "S",
		SkillContext:  "K",
		MemoryContext: "M",
		User:          "U",
	})
	// 2 messages: one merged system + one user. Sections separated by
	// markdown H2 headers within the system body.
	if len(msgs) != 2 {
		t.Fatalf("len=%d want 2", len(msgs))
	}
	if msgs[0].Role != "system" {
		t.Errorf("msgs[0].Role=%s want system", msgs[0].Role)
	}
	for _, sub := range []string{"S", "## Skill context", "K", "## Memory snippets", "M"} {
		if !strings.Contains(msgs[0].Content, sub) {
			t.Errorf("system message missing %q in %q", sub, msgs[0].Content)
		}
	}
	if msgs[1].Role != "user" || msgs[1].Content != "U" {
		t.Errorf("msgs[1]=%v want (user,U)", msgs[1])
	}
}

// sseStreamServer emits an OpenAI-style SSE chat-completions stream: one
// data: line per delta, a final usage chunk, then a [DONE] sentinel. It
// asserts the request body carried stream:true so the streaming path is
// actually taken.
func sseStreamServer(t *testing.T, deltas []string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			http.Error(w, "wrong path: "+r.URL.Path, http.StatusNotFound)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		if stream, _ := body["stream"].(bool); !stream {
			http.Error(w, "expected stream:true", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		for _, d := range deltas {
			chunk := map[string]any{
				"choices": []map[string]any{{
					"delta": map[string]any{"content": d},
				}},
			}
			b, _ := json.Marshal(chunk)
			fmt.Fprintf(w, "data: %s\n\n", b)
			if flusher != nil {
				flusher.Flush()
			}
		}
		// Final chunk: finish_reason + usage (include_usage path).
		final := map[string]any{
			"choices": []map[string]any{{
				"delta":         map[string]any{},
				"finish_reason": "stop",
			}},
			"usage": map[string]int{"prompt_tokens": 11, "completion_tokens": 7, "total_tokens": 18},
		}
		fb, _ := json.Marshal(final)
		fmt.Fprintf(w, "data: %s\n\n", fb)
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
}

func TestCompleteStreamAssemblesDeltas(t *testing.T) {
	deltas := []string{"Hello", ", ", "stream", "ing", "!"}
	srv := sseStreamServer(t, deltas)
	defer srv.Close()

	c := NewClient(srv.URL, "test-key", "qwen3.6-27b-base")

	var got []string
	var sawDone bool
	resp, err := c.CompleteStream(context.Background(), ChatRequest{User: "go"}, func(ch StreamChunk) error {
		if ch.Done {
			sawDone = true
			if ch.FinishReason != "stop" {
				t.Errorf("done chunk FinishReason=%q want stop", ch.FinishReason)
			}
			return nil
		}
		got = append(got, ch.Delta)
		return nil
	})
	if err != nil {
		t.Fatalf("CompleteStream: %v", err)
	}
	if strings.Join(got, "") != strings.Join(deltas, "") {
		t.Errorf("streamed deltas=%q want %q", got, deltas)
	}
	if resp.Text != "Hello, streaming!" {
		t.Errorf("assembled Text=%q want %q", resp.Text, "Hello, streaming!")
	}
	if !sawDone {
		t.Error("handler never received a Done chunk")
	}
	if resp.InputTokens != 11 || resp.OutputTokens != 7 {
		t.Errorf("usage=(%d,%d) want (11,7)", resp.InputTokens, resp.OutputTokens)
	}
	if resp.TraceID == uuid.Nil {
		t.Error("TraceID should be non-nil so callers can chain")
	}
}

func TestCompleteStreamNilHandler(t *testing.T) {
	srv := sseStreamServer(t, []string{"a", "b", "c"})
	defer srv.Close()
	c := NewClient(srv.URL, "", "m")
	resp, err := c.CompleteStream(context.Background(), ChatRequest{User: "go"}, nil)
	if err != nil {
		t.Fatalf("CompleteStream(nil handler): %v", err)
	}
	if resp.Text != "abc" {
		t.Errorf("Text=%q want abc", resp.Text)
	}
}

func TestCompleteStreamHandlerAbort(t *testing.T) {
	srv := sseStreamServer(t, []string{"one", "two", "three"})
	defer srv.Close()
	c := NewClient(srv.URL, "", "m")
	abortErr := fmt.Errorf("caller bailed")
	_, err := c.CompleteStream(context.Background(), ChatRequest{User: "go"}, func(ch StreamChunk) error {
		if ch.Delta == "two" {
			return abortErr
		}
		return nil
	})
	if err == nil {
		t.Fatal("expected abort error from handler")
	}
	if !strings.Contains(err.Error(), "caller bailed") {
		t.Errorf("error should wrap handler error, got %v", err)
	}
}

func TestCompleteStreamHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "model not loaded", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "", "m")
	_, err := c.CompleteStream(context.Background(), ChatRequest{User: "go"}, nil)
	if err == nil {
		t.Fatal("expected HTTP error")
	}
	if !strings.Contains(err.Error(), "HTTP 503") || !strings.Contains(err.Error(), "model not loaded") {
		t.Errorf("error should carry status + body, got %v", err)
	}
}

func TestCompleteStreamReasoningDelta(t *testing.T) {
	// When content is empty but reasoning is present (qwen3 CoT), the delta
	// comes from the reasoning channel and Reasoning is flagged.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		chunk := map[string]any{
			"choices": []map[string]any{{
				"delta": map[string]any{"content": "", "reasoning": "thinking..."},
			}},
		}
		b, _ := json.Marshal(chunk)
		fmt.Fprintf(w, "data: %s\n\n", b)
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "", "m")
	var reasoningSeen bool
	resp, err := c.CompleteStream(context.Background(), ChatRequest{User: "go"}, func(ch StreamChunk) error {
		if !ch.Done && ch.Reasoning {
			reasoningSeen = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("CompleteStream: %v", err)
	}
	if !reasoningSeen {
		t.Error("expected a reasoning-flagged delta")
	}
	if resp.Text != "thinking..." {
		t.Errorf("Text=%q want thinking...", resp.Text)
	}
}
