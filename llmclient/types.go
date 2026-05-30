// Package llmclient is the single LLM call site for the evo monorepo.
//
// Every service that talks to an LLM (r2g entity extraction, evolve mutate,
// delegator agent runs, nano-research stages) routes through Client.Complete
// (or one of the compatibility shims). Each call:
//
//  1. Hits an OpenAI-compatible chat-completions endpoint (vLLM, Anthropic
//     via CCSAVER, etc.) determined by Client.BaseURL.
//  2. Resolves a session id (lazy create on first call if zero).
//  3. Enqueues a row to evo.llm_traces stamped with the caller's model_id,
//     the (optionally injected) SkillRAE context, the memory snippets, the
//     full prompt and response, token counts, and latency.
//
// The trace write is fire-and-forget — a backpressured TraceSink drains
// rows into Postgres in a goroutine and drops on full so the LLM hot path
// never blocks on the DB. Drops are exported on /metrics so they are loud.
//
// This separation is load-bearing for self-distillation: closed-weight
// models (Claude Opus via Claude Code) and open-weight trainable models
// (local Qwen) MUST never be conflated in the training dataset. The
// evo.models.trainable flag is the single source of truth — the
// downstream HarvestCandidatesActivity refuses any pair whose model has
// trainable=false.
package llmclient

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Session is a lightweight handle threaded through a logical activity that
// may emit many LLM calls (a nano-research run, a delegator task, an r2g
// extract batch). Created eagerly at workflow start for traced services;
// lazily at first Complete() for ad-hoc callers.
type Session struct {
	// ID is the evo.llm_sessions.id. If zero, Client.Complete will mint
	// one on first call and reuse it for subsequent calls on the same
	// Client instance.
	ID uuid.UUID

	// Kind identifies the call category for later analysis. Examples:
	// "nano-research", "delegator", "r2g-extract", "evolve-mutate".
	Kind string

	// ExternalID links back to the originating row in the owning service
	// (e.g. nano-research run id, delegator task id, r2g document id).
	// Lets a query reconstruct all LLM calls for a given research run.
	ExternalID string
}

// Message is the chat-completions message shape — identical wire format to
// the bespoke type r2g/internal/llm.Message currently defines, so existing
// callers' marshalling code keeps working.
type Message struct {
	Role    string `json:"role"` // system | user | assistant
	Content string `json:"content"`
}

// CompletionOptions tunes a single call. Mirrors r2g/internal/llm's options
// shape verbatim so r2g becomes a type re-export of this package in Phase F.
type CompletionOptions struct {
	Temperature   *float64
	TopP          *float64
	MaxTokens     int
	StopSequences []string

	// GuidedJSON is a JSON Schema passed to vLLM as the `guided_json`
	// extra-body field. Non-vLLM backends ignore it. Critical for qwen3
	// structured output (see r2g/internal/llm/client.go:55-60 for the
	// empirical motivation).
	GuidedJSON map[string]any

	// DisableThinking turns off qwen3's chain-of-thought. Sends BOTH
	// chat_template_kwargs={"enable_thinking": false} AND a leading
	// "/no_think" prefix on the first non-system message, so either
	// vLLM-side or tokenizer-side handling suffices.
	DisableThinking bool
}

// ChatRequest is the structured input to Client.Complete. The free-form
// User string is the actual stage prompt; SkillContext and MemoryContext
// are prepended in the assembled prompt AND stored separately on the
// trace row so a later analysis can see what context was injected
// independent of how it was rendered.
//
// Session is per-call: when non-zero, the trace row uses these values
// directly without touching any shared Client state. This is what
// makes Complete safe to invoke concurrently from N parallel
// activities sharing the same Client instance (the v1 design mutated
// Client.session per call, which raced under workflow.Go fan-out
// even when all callers wrote the same session id — better to plumb
// it explicitly than to fight memory ordering).
type ChatRequest struct {
	Session         Session // optional per-call override; falls back to Client.session
	System          string
	User            string
	SkillContext    string
	MemoryContext   string
	PreviousTraceID *uuid.UUID
	Stage           string // e.g. "IDEATION" for nano-research; empty otherwise
	Opts            CompletionOptions
	Metadata        map[string]any
}

// ChatResponse is what Client.Complete returns. TraceID is the id of the
// just-enqueued evo.llm_traces row — callers chain it forward into the
// next ChatRequest.PreviousTraceID for explicit turn linkage.
type ChatResponse struct {
	Text         string
	InputTokens  int
	OutputTokens int
	LatencyMs    int
	TraceID      uuid.UUID
	Model        string // wire name returned by the backend
	Raw          json.RawMessage
}

// StreamChunk is one delta delivered by Client.CompleteStream as the
// backend streams an SSE response. Delta is the incremental text for this
// chunk (the choices[0].delta.content fragment, or the reasoning fragment
// when content is empty). Done is true on the synthetic final chunk emitted
// after the stream terminates (either an explicit "[DONE]" sentinel or a
// finish_reason); on the final chunk Delta is empty and the cumulative text
// plus any usage figures are carried on the ChatResponse returned by
// CompleteStream, not here.
type StreamChunk struct {
	// Delta is the incremental text for this chunk. Empty on the final
	// (Done) chunk.
	Delta string
	// Reasoning reports whether this delta came from the reasoning channel
	// (qwen3 CoT) rather than the content channel. Callers that render
	// thinking separately can branch on it; most can ignore it.
	Reasoning bool
	// Done marks the terminal chunk. After a Done chunk no further chunks
	// are delivered.
	Done bool
	// FinishReason is the backend's finish_reason, populated on the Done
	// chunk when the stream carried one (e.g. "stop", "length").
	FinishReason string
}

// StreamHandler receives each StreamChunk in order as the response streams.
// Returning a non-nil error aborts the stream early; CompleteStream returns
// that error wrapped. The handler is always called from CompleteStream's
// own goroutine (the caller's), never concurrently, so it needs no locking.
type StreamHandler func(StreamChunk) error

// ExternalTrace records a trace for a subprocess-shaped agent invocation
// (opencode/codex/gemini-cli) where llmclient never sees the HTTP body.
// One row per RunAgent invocation, not per internal LLM turn — distillation
// cares about (input the pipeline sent, final answer it got back), not the
// CLI's scratchpad.
type ExternalTrace struct {
	Session         Session
	ModelID         string
	Stage           string
	SkillContext    string
	MemoryContext   string
	Prompt          string
	Response        string
	PreviousTraceID *uuid.UUID
	InputTokens     int
	OutputTokens    int
	Latency         time.Duration
	Metadata        map[string]any
}

// traceRow is the internal queue payload — flattened ChatRequest +
// ChatResponse + bookkeeping, ready for the TraceSink writer.
type traceRow struct {
	ID              uuid.UUID
	SessionID       uuid.UUID
	SessionKind     string
	SessionExternal string
	PreviousTraceID *uuid.UUID
	ModelID         string
	Stage           string
	SkillContext    string
	MemoryContext   string
	Prompt          string
	Response        string
	InputTokens     int
	OutputTokens    int
	LatencyMs       int
	Metadata        json.RawMessage
}
