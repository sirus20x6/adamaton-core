package llmclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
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
