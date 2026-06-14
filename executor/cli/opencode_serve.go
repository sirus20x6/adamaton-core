package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/sirus20x6/adamaton-core/subprocess"
)

// OpencodeServer manages a single long-lived `opencode serve` subprocess
// and exposes a Run() method that submits a one-shot prompt over HTTP.
//
// The server boots once at delegator-mcp startup so individual delegations
// skip the ~3-5s Node cold-start tax. A supervisor goroutine restarts the
// process on death with exponential backoff; while the server is down,
// Run() returns an error so the caller can fall back to a CLI spawn.
//
// All state mutations happen under mu except `ready`, which is an atomic
// bool flipped by the supervisor to gate Run() entries without locking
// the hot path.
type OpencodeServer struct {
	binary string
	port   int
	host   string
	logger *logrus.Logger
	client *http.Client

	provider string // e.g. "vllm" — picked from FindOpencodeProvider
	model    string // bare model id, e.g. "qwen3.6-27b-nvfp8"

	// superCtx is the long-lived context that bounds the supervisor and
	// the spawned subprocess. It's owned by the OpencodeServer (not the
	// caller of Start) so the boot ctx going out of scope can't kill
	// the serve. Stop() cancels superCtx to bring everything down.
	superCtx    context.Context
	superCancel context.CancelFunc

	mu        sync.Mutex
	cmd       *exec.Cmd
	cancel    context.CancelFunc
	exitCh    chan error // delivers the current child's exit; set in spawn under mu
	ready     atomic.Bool
	attached  atomic.Bool // true when piggybacking on a foreign healthy server we didn't spawn
	stopped   atomic.Bool
	startOnce sync.Once
	wg        sync.WaitGroup
}

// OpencodeServerOpts is the constructor surface.
type OpencodeServerOpts struct {
	Binary   string         // path to opencode (defaults to DefaultCLIBinaries["opencode"])
	Port     int            // 0 → 17890; checked once and pinned
	Host     string         // "" → 127.0.0.1
	Provider string         // "" → auto-detect via FindOpencodeProvider
	Model    string         // "" → auto-discover via ProbeLocalModels
	Logger   *logrus.Logger // "" → discard logger
}

// NewOpencodeServer constructs a server but does NOT start it. Call Start
// to spawn the subprocess and supervise it.
func NewOpencodeServer(opts OpencodeServerOpts) *OpencodeServer {
	bin := opts.Binary
	if bin == "" {
		if def, ok := DefaultCLIBinaries["opencode"]; ok {
			bin = def.Default
			if env := os.Getenv(def.EnvVar); env != "" {
				bin = env
			}
		}
	}
	port := opts.Port
	if port == 0 {
		port = 17890
	}
	host := opts.Host
	if host == "" {
		host = "127.0.0.1"
	}
	logger := opts.Logger
	if logger == nil {
		logger = logrus.New()
		logger.SetOutput(io.Discard)
	}
	return &OpencodeServer{
		binary:   bin,
		port:     port,
		host:     host,
		logger:   logger,
		client:   &http.Client{Timeout: 10 * time.Minute},
		provider: opts.Provider,
		model:    opts.Model,
	}
}

// Start spawns the subprocess, blocks until /global/health responds (or
// up to bootTimeout), and launches a supervisor goroutine that
// restarts the process on death until Stop() is called.
//
// `bootCtx` bounds ONLY the initial readiness wait — it has no effect
// on the spawned process or the supervisor. Cancelling bootCtx after
// Start returns is fine; only Stop() takes the server down.
func (s *OpencodeServer) Start(bootCtx context.Context, bootTimeout time.Duration) error {
	if bootTimeout <= 0 {
		bootTimeout = 15 * time.Second
	}
	var startErr error
	s.startOnce.Do(func() {
		// Long-lived supervisor context, decoupled from the caller's
		// boot context. Stop() is the only thing that cancels this.
		s.superCtx, s.superCancel = context.WithCancel(context.Background())
		startErr = s.startOnce_inner(bootCtx, bootTimeout)
	})
	return startErr
}

func (s *OpencodeServer) startOnce_inner(bootCtx context.Context, bootTimeout time.Duration) error {
	if s.binary == "" {
		return errors.New("opencode binary not configured")
	}
	if _, err := os.Stat(s.binary); err != nil {
		return fmt.Errorf("opencode binary not found: %w", err)
	}
	// If a healthy opencode already owns the port, attach to it instead of
	// spawning a competitor. Multiple delegator-mcp instances pointed at the
	// same fixed port would otherwise each spawn `opencode serve`, lose the
	// bind race with EADDRINUSE, and crash-loop — and because waitReady's
	// health check is answered by the *other* server, the supervisor mistakes
	// the dead child for "ready" and never backs off. Each dead process leaks
	// a ~4MB native renderer .so into $TMPDIR, which adds up to hundreds of
	// GB/day in tmpfs.
	if s.probeHealth(bootCtx) {
		s.attached.Store(true)
		s.ready.Store(true)
		s.logger.WithField("port", s.port).Info("opencode serve already healthy; attaching instead of spawning")
		s.wg.Add(1)
		go s.supervise()
		return nil
	}
	// Spawn under the supervisor context so the process outlives bootCtx.
	if err := s.spawn(s.superCtx); err != nil {
		return err
	}
	// Wait for ready under bootCtx so the caller's timeout governs how
	// long we block on first-boot readiness.
	if err := s.waitReady(bootCtx, bootTimeout); err != nil {
		s.killCurrent()
		return fmt.Errorf("opencode serve never became ready: %w", err)
	}
	s.ready.Store(true)
	s.wg.Add(1)
	go s.supervise()
	return nil
}

// supervise watches the spawned process and respawns on death (with
// exponential backoff capped at 30s) until Stop is called. Runs under
// s.superCtx so cancellation comes only from Stop().
func (s *OpencodeServer) supervise() {
	defer s.wg.Done()
	backoff := time.Second
	for {
		if s.stopped.Load() {
			return
		}

		// Phase 1: wait for whatever we're tracking to go away.
		if s.attached.Load() {
			// Piggybacking on a foreign healthy server — poll until it dies.
			if !s.sleep(2 * time.Second) {
				return
			}
			if s.probeHealth(s.superCtx) {
				continue
			}
			s.logger.WithField("port", s.port).Warn("attached opencode serve disappeared; taking over")
		} else {
			s.mu.Lock()
			exit := s.exitCh
			s.mu.Unlock()
			if exit == nil {
				return
			}
			select {
			case <-s.superCtx.Done():
				return
			case <-exit:
			}
			if s.stopped.Load() {
				return
			}
			s.logger.Warn("opencode serve exited; restarting")
		}
		s.ready.Store(false)

		// Phase 2: bring it back up. If another instance now owns the port,
		// attach rather than fight for the bind (the loop that caused the
		// tmpfs .so leak). Otherwise spawn our own after backoff.
		if s.probeHealth(s.superCtx) {
			s.attached.Store(true)
			s.ready.Store(true)
			backoff = time.Second
			s.logger.WithField("port", s.port).Info("opencode serve already healthy; attaching")
			continue
		}
		if !s.sleep(backoff) {
			return
		}
		if spawnErr := s.spawn(s.superCtx); spawnErr != nil {
			s.logger.WithError(spawnErr).Error("opencode serve respawn failed")
			backoff = minDuration(backoff*2, 30*time.Second)
			continue
		}
		if waitErr := s.waitReady(s.superCtx, 15*time.Second); waitErr != nil {
			s.logger.WithError(waitErr).Error("opencode serve respawned but never became ready")
			s.killCurrent()
			backoff = minDuration(backoff*2, 30*time.Second)
			continue
		}
		s.ready.Store(true)
		backoff = time.Second
		s.logger.Info("opencode serve respawned and ready")
	}
}

// sleep waits for d or until Stop()/superCtx cancellation. It returns false
// when the supervisor should exit.
func (s *OpencodeServer) sleep(d time.Duration) bool {
	select {
	case <-s.superCtx.Done():
		return false
	case <-time.After(d):
		return !s.stopped.Load()
	}
}

// spawn starts the subprocess and stores it in s.cmd. Caller must hold
// no locks; spawn handles its own locking. stdout/stderr are routed
// to /dev/null — opencode's logs are noisy and would clutter our own.
// opencodeServeEnv is the environment for the long-lived `opencode serve`
// daemon: the shared opencode allowlist (opencodeBaseEnv) plus the
// autoupdate disable, as a "K=V" slice for exec.Cmd.Env. Built from the
// allowlist rather than os.Environ() so the daemon never inherits the
// parent's secrets.
func opencodeServeEnv() []string {
	env := opencodeBaseEnv()
	env["OPENCODE_DISABLE_AUTOUPDATE"] = "1"
	out := make([]string, 0, len(env))
	for k, v := range env {
		out = append(out, k+"="+v)
	}
	return out
}

func (s *OpencodeServer) spawn(parent context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ctx, cancel := context.WithCancel(parent)
	cmd := exec.CommandContext(ctx, s.binary,
		"serve",
		"--port", fmt.Sprintf("%d", s.port),
		"--hostname", s.host,
		"--log-level", "WARN",
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// Allowlisted env, NOT os.Environ(). This is a long-lived daemon; giving
	// it the parent's full environment leaked the operator's secrets
	// (ANTHROPIC_API_KEY / POSTGRES_DSN / GITHUB_TOKEN / ...) into it for its
	// entire lifetime. opencode only needs its config dir + locale (see
	// opencodeBaseEnv), plus the autoupdate disable.
	cmd.Env = opencodeServeEnv()
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		cancel()
		return fmt.Errorf("spawn opencode serve: %w", err)
	}
	// One goroutine owns Wait(); its result is delivered on a buffered channel
	// so both waitReady (boot) and supervise can observe the child's exit
	// without racing on Wait(). Buffered so the send never blocks if nobody
	// is listening.
	exit := make(chan error, 1)
	go func() { exit <- cmd.Wait() }()
	s.cmd = cmd
	s.cancel = cancel
	s.exitCh = exit
	s.attached.Store(false)
	s.logger.WithField("pid", cmd.Process.Pid).WithField("port", s.port).Info("opencode serve spawned")
	return nil
}

// waitReady polls /global/health until our own child is serving, the child
// exits, or timeout. Watching the child's exit channel is what stops a
// foreign server on the same port from masking a crashed child as "ready" —
// the bug that drove the tmpfs .so leak. Callers only invoke waitReady after
// confirming (via probeHealth) that the port was free before spawning, so a
// 200 here means our child bound it.
func (s *OpencodeServer) waitReady(ctx context.Context, timeout time.Duration) error {
	s.mu.Lock()
	exit := s.exitCh
	s.mu.Unlock()
	deadline := time.Now().Add(timeout)
	for {
		if time.Now().After(deadline) {
			return errors.New("ready timeout")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-exit:
			return fmt.Errorf("opencode serve exited before ready (port likely already in use): %w", err)
		default:
		}
		if s.probeHealth(ctx) {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// probeHealth reports whether something answers 200 on /global/health within
// a short timeout. It deliberately does not distinguish our child from a
// foreign opencode — callers use it both to decide whether to attach and to
// confirm readiness.
func (s *OpencodeServer) probeHealth(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	url := fmt.Sprintf("http://%s:%d/global/health", s.host, s.port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == 200
}

// killCurrent kills the spawned process (and its children) without
// signaling the supervisor to stop. Used when boot or rebot fails.
func (s *OpencodeServer) killCurrent() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cmd != nil && s.cmd.Process != nil {
		_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL)
	}
	if s.cancel != nil {
		s.cancel()
	}
}

// Stop terminates the supervisor and the subprocess. Safe to call
// multiple times; subsequent calls are no-ops.
func (s *OpencodeServer) Stop() {
	if !s.stopped.CompareAndSwap(false, true) {
		return
	}
	if s.superCancel != nil {
		s.superCancel()
	}
	s.killCurrent()
	// Don't wait on s.wg here — the supervisor goroutine reads s.stopped
	// every loop and watches s.superCtx.Done(), so it'll exit on its own.
}

// Ready reports whether the server is currently up and accepting requests.
// Used by callers that want to fall back to CLI spawn when the server
// is mid-restart.
func (s *OpencodeServer) Ready() bool {
	return s.ready.Load() && !s.stopped.Load()
}

// --- Run path ---

// Run submits a single prompt to the server, returning the assistant's
// concatenated text response. The model.providerID/model.modelID body
// fields are required by the server even when opencode's config holds
// the same defaults — without them, opencode picks the soup-a093 fork
// instead of the served qwen3.6-27b-nvfp8.
func (s *OpencodeServer) Run(ctx context.Context, in CLIInput) (string, error) {
	if !s.Ready() {
		return "", errors.New("opencode serve not ready")
	}
	provider, model := s.resolveModel(in.Model)
	if provider == "" || model == "" {
		return "", errors.New("opencode serve: provider/model unresolved")
	}

	sessionID, err := s.createSession(ctx, in.WorkingDir)
	if err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	timeout := secondsToDuration(in.Timeout)
	if timeout == 0 {
		timeout = 5 * time.Minute
	}
	msgCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	body, err := s.postMessage(msgCtx, sessionID, provider, model, in.Prompt)
	if err != nil {
		return "", fmt.Errorf("post message: %w", err)
	}
	text := extractServeText(body)
	if text == "" {
		// Surface the upstream error if there is one — opencode wraps
		// vLLM 4xx/5xx in info.error.data.message.
		if upstream := extractServeError(body); upstream != "" {
			return "", fmt.Errorf("opencode serve: %s", upstream)
		}
		return "", errors.New("opencode serve returned empty response")
	}
	return strings.TrimSpace(text), nil
}

// resolveModel honours an explicit input.Model ("provider/model"), and
// otherwise uses the server's configured pair from NewOpencodeServerOpts.
func (s *OpencodeServer) resolveModel(input string) (provider, model string) {
	if input != "" {
		// Accept "provider/model" or just "model" with provider falling
		// back to the configured default.
		if i := strings.IndexByte(input, '/'); i > 0 {
			return input[:i], input[i+1:]
		}
		return s.provider, input
	}
	return s.provider, s.model
}

// createSession POSTs an empty body to /session and returns the new id.
// Opencode's session resource defaults the project + cwd from the
// directory query string when provided, but we let it pick automatically
// to avoid coupling delegations to a fixed cwd.
func (s *OpencodeServer) createSession(ctx context.Context, _ string) (string, error) {
	url := fmt.Sprintf("http://%s:%d/session", s.host, s.port)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader([]byte("{}")))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("create session: HTTP %d: %s", resp.StatusCode, b)
	}
	var got struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		return "", fmt.Errorf("decode session id: %w", err)
	}
	if got.ID == "" {
		return "", errors.New("create session: empty id")
	}
	return got.ID, nil
}

// postMessage POSTs to /session/:id/message and returns the raw response
// body for the caller to parse. The body shape comes from the opencode
// SDK's SessionPromptData type.
func (s *OpencodeServer) postMessage(ctx context.Context, sessionID, provider, model, prompt string) ([]byte, error) {
	url := fmt.Sprintf("http://%s:%d/session/%s/message", s.host, s.port, sessionID)
	body := map[string]any{
		"model": map[string]string{
			"providerID": provider,
			"modelID":    model,
		},
		"agent": "build",
		"parts": []map[string]string{
			{"type": "text", "text": prompt},
		},
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("post message: HTTP %d: %s", resp.StatusCode, b)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 16*1024*1024))
}

// extractServeText pulls the assistant's text from a message response.
// Opencode returns parts in an array where each is one of: step-start,
// reasoning, text, tool_use, tool_result. We concatenate every type=text
// entry's `text` field in order.
func extractServeText(body []byte) string {
	var got struct {
		Parts []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"parts"`
	}
	if err := json.Unmarshal(body, &got); err != nil {
		return ""
	}
	var out strings.Builder
	for _, p := range got.Parts {
		if p.Type == "text" && p.Text != "" {
			if out.Len() > 0 {
				out.WriteByte('\n')
			}
			out.WriteString(p.Text)
		}
	}
	return out.String()
}

// extractServeError plucks an upstream error message from the response
// envelope (info.error.data.message) for surfacing to the caller.
func extractServeError(body []byte) string {
	var got struct {
		Info struct {
			Error struct {
				Data struct {
					Message string `json:"message"`
				} `json:"data"`
			} `json:"error"`
		} `json:"info"`
	}
	if err := json.Unmarshal(body, &got); err != nil {
		return ""
	}
	return got.Info.Error.Data.Message
}

// --- helpers ---

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

// runResult mirrors *subprocess.Result enough that callers using
// CLIOutput.Raw don't need to distinguish serve from CLI paths.
func serveResult(parsed string) *subprocess.Result {
	return &subprocess.Result{
		Stdout:   parsed,
		ExitCode: 0,
	}
}
