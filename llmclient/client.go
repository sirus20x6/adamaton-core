package llmclient

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// Retry knobs for transient (429 / 5xx / transport) failures in postChat.
// Bounded exponential backoff with full jitter; capped at maxRetries
// attempts beyond the first. A 429/503 carrying Retry-After overrides the
// computed backoff (clamped to retryMaxBackoff) so we honour the server's
// own pacing.
const (
	maxRetries      = 4
	retryBaseDelay  = 200 * time.Millisecond
	retryMaxBackoff = 10 * time.Second
)

// Client is the one type every service uses. Pool/Sink may be nil — in
// which case Complete still works but writes no trace row, so this is a
// strict superset of r2g/internal/llm.Client's surface (drop-in
// compatible via the CompleteText shim).
type Client struct {
	// BaseURL points at an OpenAI-compatible chat-completions endpoint.
	// Trailing "/" is trimmed; the client appends "/chat/completions".
	BaseURL string

	// APIKey is sent as Bearer token. Empty is acceptable for backends
	// that don't enforce auth (vLLM dev mode).
	APIKey string

	// Model is the wire name sent to the backend (e.g. "Qwen/Qwen3.6-27B-Instruct").
	Model string

	// ModelID is the foreign key into evo.models. Required for tracing;
	// if empty and Sink is non-nil, trace writes are silently skipped.
	ModelID string

	// HTTP overrides the default http.Client (300s timeout). Optional.
	HTTP *http.Client

	// Sink is the shared async trace writer. nil disables tracing.
	Sink *TraceSink

	// Logger is the package logger. nil → logrus.New() at WarnLevel.
	Logger *logrus.Logger

	// session is resolved on first Complete/CompleteText/RecordExternal
	// call. Protected by sessionMu so concurrent first calls don't
	// double-mint.
	sessionMu sync.Mutex
	session   Session
}

// NewClient constructs a Client with the default HTTP timeout. Mirrors
// r2g/internal/llm.NewClient's signature so the retrofit is a one-line
// constructor swap.
func NewClient(baseURL, apiKey, model string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		Model:   model,
		HTTP:    &http.Client{Timeout: 300 * time.Second},
	}
}

// AttachSession sets the eagerly-created session a workflow has already
// established. Use this at workflow start so all stage calls share the
// same evo.llm_sessions row. Returns the resolved Session for callers
// that want to thread it elsewhere.
func (c *Client) AttachSession(s Session) Session {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	c.session = s
	return s
}

// resolveSession returns the current session, lazy-minting if absent.
func (c *Client) resolveSession() Session {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()
	if c.session.ID == uuid.Nil {
		c.session.ID = uuid.New()
		if c.session.Kind == "" {
			c.session.Kind = "ad-hoc"
		}
	}
	return c.session
}

func (c *Client) logger() *logrus.Logger {
	if c.Logger != nil {
		return c.Logger
	}
	l := logrus.New()
	l.SetLevel(logrus.WarnLevel)
	return l
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 300 * time.Second}
}

// Complete fires a chat-completions request, enqueues a trace row, and
// returns the response. The TraceID on ChatResponse is the just-minted
// evo.llm_traces.id; chain it into the next call's PreviousTraceID for
// explicit turn linkage.
func (c *Client) Complete(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	if c.BaseURL == "" {
		return ChatResponse{}, errors.New("llmclient: BaseURL required")
	}
	if c.Model == "" {
		return ChatResponse{}, errors.New("llmclient: Model required")
	}

	messages := assembleMessages(req)
	if len(messages) == 0 {
		return ChatResponse{}, errors.New("llmclient: empty messages after assembly")
	}

	body, err := buildRequestBody(c.Model, messages, req.Opts)
	if err != nil {
		return ChatResponse{}, err
	}

	// Bail before dialing if the caller's context is already done — an
	// expired deadline or an explicit cancel should not fire a doomed
	// request (and postChat's retry loop, having nothing to retry, would
	// otherwise surface a confusing transport error instead of the cause).
	if err := ctx.Err(); err != nil {
		return ChatResponse{}, fmt.Errorf("llmclient: %w", err)
	}

	start := time.Now()
	parsed, raw, err := c.postChat(ctx, body)
	latency := time.Since(start)
	if err != nil {
		return ChatResponse{}, err
	}

	text := parsed.preferredText()
	resp := ChatResponse{
		Text:         text,
		InputTokens:  parsed.Usage.PromptTokens,
		OutputTokens: parsed.Usage.CompletionTokens,
		LatencyMs:    int(latency.Milliseconds()),
		Model:        c.Model,
		Raw:          raw,
	}

	resp.TraceID = c.enqueueTrace(req, text, resp.InputTokens, resp.OutputTokens, resp.LatencyMs)
	return resp, nil
}

// CompleteStream is the streaming counterpart to Complete. It opens an SSE
// chat-completions request (stream:true) and invokes handler once per delta
// as tokens arrive, then returns a fully-assembled ChatResponse with the
// concatenated text, token counts (when the backend sends a final usage
// chunk), and a freshly-enqueued trace row — identical bookkeeping to
// Complete, so a streaming caller still shows up in evo.llm_traces.
//
// The non-streaming Complete API is untouched; callers opt into streaming
// explicitly. handler may be nil, in which case CompleteStream still drains
// the stream and returns the assembled response (useful for "stream to
// reduce TTFB but only act on the final text").
//
// Unlike postChat, CompleteStream does NOT retry: a stream that fails partway
// has already delivered partial deltas to the handler, so silently restarting
// would double-emit. Transient setup failures (before the first byte) surface
// as a plain error the caller can choose to retry at a higher level.
func (c *Client) CompleteStream(ctx context.Context, req ChatRequest, handler StreamHandler) (ChatResponse, error) {
	if c.BaseURL == "" {
		return ChatResponse{}, errors.New("llmclient: BaseURL required")
	}
	if c.Model == "" {
		return ChatResponse{}, errors.New("llmclient: Model required")
	}

	messages := assembleMessages(req)
	if len(messages) == 0 {
		return ChatResponse{}, errors.New("llmclient: empty messages after assembly")
	}

	body, err := buildRequestBodyStream(c.Model, messages, req.Opts, true)
	if err != nil {
		return ChatResponse{}, err
	}
	if err := ctx.Err(); err != nil {
		return ChatResponse{}, fmt.Errorf("llmclient: %w", err)
	}

	start := time.Now()
	text, inTok, outTok, err := c.streamChat(ctx, body, handler)
	latency := time.Since(start)
	if err != nil {
		return ChatResponse{}, err
	}

	resp := ChatResponse{
		Text:         text,
		InputTokens:  inTok,
		OutputTokens: outTok,
		LatencyMs:    int(latency.Milliseconds()),
		Model:        c.Model,
	}
	resp.TraceID = c.enqueueTrace(req, text, inTok, outTok, resp.LatencyMs)
	return resp, nil
}

// streamSSEChunk is the per-line SSE payload shape for a streaming
// chat-completions response. delta.content carries the incremental text;
// delta.reasoning carries qwen3 CoT fragments when content is empty. usage
// (when present, typically only on the final chunk with include_usage) gives
// the token totals.
type streamSSEChunk struct {
	Choices []struct {
		Delta struct {
			Content   string `json:"content"`
			Reasoning string `json:"reasoning"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// streamChat performs a single streaming attempt, parsing the SSE body line
// by line. It returns the concatenated text and token counts. handler (when
// non-nil) is invoked per delta and a Done chunk at the end; a handler error
// aborts the stream. No retry — see CompleteStream's contract.
func (c *Client) streamChat(ctx context.Context, body []byte, handler StreamHandler) (string, int, int, error) {
	url := c.BaseURL + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", 0, 0, fmt.Errorf("llmclient: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	if c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	resp, err := c.httpClient().Do(httpReq)
	if err != nil {
		return "", 0, 0, fmt.Errorf("llmclient: POST %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		return "", 0, 0, fmt.Errorf("llmclient: HTTP %d: %s", resp.StatusCode, tail(string(raw), 200))
	}

	var (
		buf           strings.Builder
		inTok, outTok int
		finishReason  string
	)
	scanner := bufio.NewScanner(resp.Body)
	// SSE data lines can be large (a whole JSON chunk); raise the cap well
	// above bufio's 64KB default so a big delta line isn't truncated.
	scanner.Buffer(make([]byte, 0, 64<<10), 4<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			// Skip SSE comments, event: lines, and blank separators.
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			break
		}
		var chunk streamSSEChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return buf.String(), inTok, outTok,
				fmt.Errorf("llmclient: stream parse: %w (chunk: %s)", err, tail(data, 200))
		}
		if chunk.Usage != nil {
			inTok = chunk.Usage.PromptTokens
			outTok = chunk.Usage.CompletionTokens
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		ch := chunk.Choices[0]
		if ch.FinishReason != "" {
			finishReason = ch.FinishReason
		}
		delta := ch.Delta.Content
		isReasoning := false
		if delta == "" && ch.Delta.Reasoning != "" {
			delta = ch.Delta.Reasoning
			isReasoning = true
		}
		if delta == "" {
			continue
		}
		buf.WriteString(delta)
		if handler != nil {
			if herr := handler(StreamChunk{Delta: delta, Reasoning: isReasoning}); herr != nil {
				return buf.String(), inTok, outTok,
					fmt.Errorf("llmclient: stream handler aborted: %w", herr)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return buf.String(), inTok, outTok, fmt.Errorf("llmclient: stream read: %w", err)
	}
	if handler != nil {
		if herr := handler(StreamChunk{Done: true, FinishReason: finishReason}); herr != nil {
			return buf.String(), inTok, outTok,
				fmt.Errorf("llmclient: stream handler aborted on done: %w", herr)
		}
	}
	return buf.String(), inTok, outTok, nil
}

// CompleteText is the drop-in shim for r2g/internal/llm.Client.Complete.
// Matches the existing signature so r2g's call sites compile unchanged
// after the package becomes a type re-export.
func (c *Client) CompleteText(ctx context.Context, msgs []Message, opts CompletionOptions) (string, error) {
	if len(msgs) == 0 {
		return "", errors.New("llmclient: empty messages")
	}
	// Lift the messages into a ChatRequest so the trace writer sees them
	// as one coherent prompt. System/User assembly is collapsed back into
	// the assembled messages list for the wire call.
	req := ChatRequest{
		User: serializeMessagesForTrace(msgs),
		Opts: opts,
	}
	body, err := buildRequestBody(c.Model, msgs, opts)
	if err != nil {
		return "", err
	}
	start := time.Now()
	parsed, _, err := c.postChat(ctx, body)
	latency := time.Since(start)
	if err != nil {
		return "", err
	}
	text := parsed.preferredText()
	c.enqueueTrace(req, text, parsed.Usage.PromptTokens, parsed.Usage.CompletionTokens, int(latency.Milliseconds()))
	return text, nil
}

// RecordExternal writes a trace row for a subprocess-shaped agent call
// (opencode/codex/gemini-cli) where llmclient never sees the HTTP body.
// One row per RunAgent invocation; the CLI's internal turn count belongs
// in Metadata["internal_turns"].
func (c *Client) RecordExternal(ctx context.Context, t ExternalTrace) (uuid.UUID, error) {
	if t.ModelID == "" {
		return uuid.Nil, errors.New("llmclient: RecordExternal requires ModelID")
	}
	if c.Sink == nil || c.Sink.pool == nil {
		// Tracing disabled — return a non-nil id so callers can carry
		// forward without special-casing the disabled case.
		return uuid.New(), nil
	}
	sess := t.Session
	if sess.ID == uuid.Nil {
		sess = c.resolveSession()
	}
	meta := marshalMetadata(t.Metadata)
	id := uuid.New()
	c.Sink.Enqueue(traceRow{
		ID:              id,
		SessionID:       sess.ID,
		SessionKind:     sess.Kind,
		SessionExternal: sess.ExternalID,
		PreviousTraceID: t.PreviousTraceID,
		ModelID:         t.ModelID,
		Stage:           t.Stage,
		SkillContext:    t.SkillContext,
		MemoryContext:   t.MemoryContext,
		Prompt:          t.Prompt,
		Response:        t.Response,
		InputTokens:     t.InputTokens,
		OutputTokens:    t.OutputTokens,
		LatencyMs:       int(t.Latency.Milliseconds()),
		Metadata:        meta,
	})
	return id, nil
}

func (c *Client) enqueueTrace(req ChatRequest, response string, inTok, outTok, latMs int) uuid.UUID {
	if c.Sink == nil || c.Sink.pool == nil {
		return uuid.New()
	}
	if c.ModelID == "" {
		c.logger().Warn("llmclient: ModelID empty; skipping trace write")
		return uuid.New()
	}
	// Per-call Session wins over the shared Client session. This is what
	// makes Complete safe under concurrent invocation from a shared Client
	// (e.g. the 3 parallel REVIEW reviewers all using one *llmclient.Client).
	var sess Session
	if req.Session.ID != uuid.Nil {
		sess = req.Session
	} else {
		sess = c.resolveSession()
	}
	id := uuid.New()
	c.Sink.Enqueue(traceRow{
		ID:              id,
		SessionID:       sess.ID,
		SessionKind:     sess.Kind,
		SessionExternal: sess.ExternalID,
		PreviousTraceID: req.PreviousTraceID,
		ModelID:         c.ModelID,
		Stage:           req.Stage,
		SkillContext:    req.SkillContext,
		MemoryContext:   req.MemoryContext,
		Prompt:          assembledPromptForTrace(req),
		Response:        response,
		InputTokens:     inTok,
		OutputTokens:    outTok,
		LatencyMs:       latMs,
		Metadata:        marshalMetadata(req.Metadata),
	})
	return id
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Role      string `json:"role"`
			Content   string `json:"content"`
			Reasoning string `json:"reasoning"` // qwen3 CoT lands here when content empty
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

func (p chatResponse) preferredText() string {
	if len(p.Choices) == 0 {
		return ""
	}
	msg := p.Choices[0].Message
	if msg.Content != "" {
		return msg.Content
	}
	return msg.Reasoning
}

// postChat fires the chat-completions request with bounded exponential
// backoff + full jitter for transient failures (HTTP 429, any 5xx, and
// transport errors). A non-transient failure (4xx other than 429, a parse
// error, zero choices) returns immediately — retrying those would just burn
// the same error. When the server sends a Retry-After header on a 429/503,
// it overrides the computed backoff so we follow the backend's own pacing.
func (c *Client) postChat(ctx context.Context, body []byte) (chatResponse, json.RawMessage, error) {
	var (
		parsed chatResponse
		raw    json.RawMessage
		err    error
	)
	for attempt := 0; ; attempt++ {
		// Honour cancellation before each attempt so a dead context doesn't
		// fire a doomed request or sleep through a backoff.
		if cerr := ctx.Err(); cerr != nil {
			if err != nil {
				return chatResponse{}, raw, err
			}
			return chatResponse{}, raw, fmt.Errorf("llmclient: %w", cerr)
		}

		var (
			status     int
			retryAfter time.Duration
		)
		parsed, raw, status, retryAfter, err = c.postChatOnce(ctx, body)
		if err == nil {
			return parsed, raw, nil
		}
		if !isTransientStatus(status) || attempt >= maxRetries {
			return chatResponse{}, raw, err
		}

		delay := backoffDelay(attempt, retryAfter)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return chatResponse{}, raw, fmt.Errorf("llmclient: %w (last error: %v)", ctx.Err(), err)
		case <-timer.C:
		}
	}
}

// postChatOnce performs a single attempt. status is the HTTP status code
// (0 on a transport error); retryAfter is the parsed Retry-After header
// (0 if absent or unparseable). These let the caller decide whether to
// retry and how long to wait.
func (c *Client) postChatOnce(ctx context.Context, body []byte) (chatResponse, json.RawMessage, int, time.Duration, error) {
	url := c.BaseURL + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return chatResponse{}, nil, 0, 0, fmt.Errorf("llmclient: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	resp, err := c.httpClient().Do(httpReq)
	if err != nil {
		// Transport error (connection refused, reset, timeout). status 0 is
		// treated as transient so a flaky backend gets retried.
		return chatResponse{}, nil, 0, 0, fmt.Errorf("llmclient: POST %s: %w", url, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if resp.StatusCode >= 400 {
		ra := parseRetryAfter(resp.Header.Get("Retry-After"))
		return chatResponse{}, raw, resp.StatusCode, ra,
			fmt.Errorf("llmclient: HTTP %d: %s", resp.StatusCode, tail(string(raw), 200))
	}
	var parsed chatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return chatResponse{}, raw, resp.StatusCode, 0,
			fmt.Errorf("llmclient: parse response: %w (body: %s)", err, tail(string(raw), 200))
	}
	if len(parsed.Choices) == 0 {
		return parsed, raw, resp.StatusCode, 0, errors.New("llmclient: backend returned zero choices")
	}
	return parsed, raw, resp.StatusCode, 0, nil
}

// isTransientStatus reports whether a failed attempt is worth retrying.
// status 0 = transport error (retry); 429 = rate limited (retry); any 5xx
// = backend hiccup (retry). Everything else (other 4xx, parse/zero-choices
// with a 2xx status) is a hard failure.
func isTransientStatus(status int) bool {
	return status == 0 || status == http.StatusTooManyRequests || status >= 500
}

// backoffDelay computes the wait before the next attempt. Base grows
// exponentially (retryBaseDelay << attempt), is capped at retryMaxBackoff,
// then full-jittered to 0..cap so concurrent clients don't synchronise. A
// server-supplied Retry-After wins outright (clamped to retryMaxBackoff).
func backoffDelay(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		if retryAfter > retryMaxBackoff {
			return retryMaxBackoff
		}
		return retryAfter
	}
	d := retryBaseDelay << attempt
	if d > retryMaxBackoff || d <= 0 {
		d = retryMaxBackoff
	}
	// Full jitter: uniform random in [0, d]. rand's default source is fine
	// here — we want decorrelation, not crypto-grade randomness.
	return time.Duration(rand.Int63n(int64(d) + 1))
}

// parseRetryAfter handles the two RFC 7231 forms: delta-seconds (an integer)
// and an HTTP-date. Returns 0 when absent or unparseable.
func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

// assembleMessages builds the wire-format []Message from a ChatRequest.
// System + SkillContext + MemoryContext get merged into a SINGLE system
// message — some vLLM builds (notably qwen3.6-27b-nvfp8) reject the
// "multiple system messages" or "system after user" shapes that earlier
// drafts of this client produced. Sections are separated by H2 headers
// so a reader can still tell which span is which when inspecting trace
// rows.
func assembleMessages(req ChatRequest) []Message {
	out := make([]Message, 0, 2)
	var sys strings.Builder
	if req.System != "" {
		sys.WriteString(req.System)
	}
	if req.SkillContext != "" {
		if sys.Len() > 0 {
			sys.WriteString("\n\n")
		}
		sys.WriteString("## Skill context\n\n")
		sys.WriteString(req.SkillContext)
	}
	if req.MemoryContext != "" {
		if sys.Len() > 0 {
			sys.WriteString("\n\n")
		}
		sys.WriteString("## Memory snippets\n\n")
		sys.WriteString(req.MemoryContext)
	}
	if sys.Len() > 0 {
		out = append(out, Message{Role: "system", Content: sys.String()})
	}
	if req.User != "" {
		out = append(out, Message{Role: "user", Content: req.User})
	}
	return out
}

// assembledPromptForTrace flattens the four-part request into a single
// string for evo.llm_traces.prompt. The skill_context and memory_context
// columns hold the same content separately; the prompt column carries
// the final assembled view so a reader can see what the model actually
// got without re-rendering.
func assembledPromptForTrace(req ChatRequest) string {
	var b strings.Builder
	if req.System != "" {
		b.WriteString("[system]\n")
		b.WriteString(req.System)
		b.WriteString("\n\n")
	}
	if req.SkillContext != "" {
		b.WriteString("[skill_context]\n")
		b.WriteString(req.SkillContext)
		b.WriteString("\n\n")
	}
	if req.MemoryContext != "" {
		b.WriteString("[memory_context]\n")
		b.WriteString(req.MemoryContext)
		b.WriteString("\n\n")
	}
	if req.User != "" {
		b.WriteString("[user]\n")
		b.WriteString(req.User)
	}
	return strings.TrimSpace(b.String())
}

// serializeMessagesForTrace renders a free-form []Message as text for the
// CompleteText shim's trace prompt. Each message becomes "[role]\n<content>".
func serializeMessagesForTrace(msgs []Message) string {
	var b strings.Builder
	for i, m := range msgs {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString("[")
		b.WriteString(m.Role)
		b.WriteString("]\n")
		b.WriteString(m.Content)
	}
	return b.String()
}

func buildRequestBody(model string, messages []Message, opts CompletionOptions) ([]byte, error) {
	return buildRequestBodyStream(model, messages, opts, false)
}

// buildRequestBodyStream is buildRequestBody with an explicit stream flag.
// When stream is true the OpenAI-compatible backend returns an SSE byte
// stream of "data: {json}\n\n" chunks instead of one JSON object. All other
// option handling (temperature, guided_json, no-think) is identical so the
// streaming and non-streaming wire bodies differ only in the stream field.
func buildRequestBodyStream(model string, messages []Message, opts CompletionOptions, stream bool) ([]byte, error) {
	req := map[string]any{
		"model":    model,
		"messages": messages,
		"stream":   stream,
	}
	if stream {
		// Ask OpenAI-compatible backends (vLLM, llama-server) to include a
		// usage object on the final SSE chunk so CompleteStream can report
		// token counts without a second non-streaming call.
		req["stream_options"] = map[string]any{"include_usage": true}
	}
	if opts.Temperature != nil {
		req["temperature"] = *opts.Temperature
	}
	if opts.TopP != nil {
		req["top_p"] = *opts.TopP
	}
	if opts.MaxTokens > 0 {
		req["max_tokens"] = opts.MaxTokens
	}
	if len(opts.StopSequences) > 0 {
		req["stop"] = opts.StopSequences
	}
	if opts.GuidedJSON != nil {
		req["guided_json"] = opts.GuidedJSON
	}
	if opts.DisableThinking {
		req["chat_template_kwargs"] = map[string]any{"enable_thinking": false}
		req["messages"] = withNoThinkPrefix(messages)
	}
	return json.Marshal(req)
}

// withNoThinkPrefix prepends "/no_think\n" to the first non-system
// message so a qwen3 build that ignores chat_template_kwargs still gets
// the hint via the prompt. Returns a fresh slice; input is not mutated.
// Mirrors r2g/internal/llm.withNoThinkPrefix verbatim (empirical fix
// documented at r2g/internal/llm/client.go:177-192).
func withNoThinkPrefix(in []Message) []Message {
	out := make([]Message, len(in))
	copy(out, in)
	for i, m := range out {
		if m.Role == "system" {
			continue
		}
		if strings.HasPrefix(m.Content, "/no_think") {
			break
		}
		out[i].Content = "/no_think\n" + m.Content
		break
	}
	return out
}

func marshalMetadata(meta map[string]any) json.RawMessage {
	if len(meta) == 0 {
		return json.RawMessage(`{}`)
	}
	b, err := json.Marshal(meta)
	if err != nil {
		return json.RawMessage(`{}`)
	}
	return b
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "..." + s[len(s)-n:]
}
