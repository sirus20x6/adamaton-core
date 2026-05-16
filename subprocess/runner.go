// Package subprocess runs short-lived CLI agents (codex, gemini, opencode)
// with bounded output, context-driven timeouts, and SIGTERM-grace-SIGKILL
// teardown. It mirrors the delegator's TS process-runner.
//
// Use Run for a fire-and-forget call where you want stdout/stderr returned
// when the process exits. Pass OnStdout/OnStderr callbacks to stream output
// while the process is still running (e.g. so a Temporal heartbeat-pump can
// surface progress).
package subprocess

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Sentinel byte caps. Outputs larger than these are truncated; the byte
// counters in Result tell the caller how much data the child actually
// produced so a "the child blew the cap" error can be distinguished from
// "the child completed normally."
const (
	DefaultTimeout    = 5 * time.Minute
	DefaultMaxStdout  = 1 << 20 // 1 MiB
	DefaultMaxStderr  = 1 << 20 // 1 MiB
	DefaultGracePeriod = 10 * time.Second
)

// Options controls how Run spawns the child.
type Options struct {
	// Cwd is the working directory. Empty means inherit.
	Cwd string
	// Env is merged into os.Environ() — entries here override inherited values.
	// Pass an empty map to inherit unchanged. Set explicit "" values to unset
	// a variable (we filter empty values from the merged env).
	//
	// When IsolateEnv is true, os.Environ() is NOT inherited: only the
	// explicit entries in Env reach the child. Empty values are still
	// dropped. Use this when spawning untrusted agents (codex, gemini,
	// opencode) so secrets like ANTHROPIC_API_KEY / POSTGRES_DSN /
	// GITHUB_TOKEN that happen to be in the parent environment can't be
	// exfiltrated by the child.
	Env map[string]string
	// IsolateEnv selects the env-merge mode for the child. False (default)
	// preserves the historical behaviour: os.Environ() is inherited and
	// Env overrides on top. True suppresses inheritance — the child sees
	// only what Env supplies. Existing callers that don't set this field
	// are not regressed.
	IsolateEnv bool
	// Timeout bounds total wall-clock time. Zero falls back to DefaultTimeout.
	// Negative disables (use a context timeout instead).
	Timeout time.Duration
	// GracePeriod is how long we wait between SIGTERM and SIGKILL after
	// timeout. Zero falls back to DefaultGracePeriod.
	GracePeriod time.Duration
	// MaxStdout caps captured stdout bytes. Zero falls back to DefaultMaxStdout.
	// Output beyond the cap is dropped from the captured buffer but still
	// reaches OnStdout (the caller decides whether to drop or aggregate it).
	MaxStdout int
	// MaxStderr caps captured stderr bytes. Same semantics as MaxStdout.
	MaxStderr int
	// OnStdout is called with each chunk of stdout as it arrives. Nil to skip.
	// Callbacks run on goroutines synchronized with the read loop, so do not
	// block forever inside them.
	OnStdout func([]byte)
	// OnStderr mirrors OnStdout for stderr.
	OnStderr func([]byte)
}

// Result is what a finished subprocess produced.
type Result struct {
	ExitCode    int
	Stdout      string
	Stderr      string
	TimedOut    bool
	// Signal is non-empty when the kernel terminated the process by signal
	// (e.g. "killed", "terminated"). For normal exit it is empty.
	Signal      string
	StdoutBytes int // total bytes the child wrote, including any beyond the cap
	StderrBytes int
	// Truncated reports whether StdoutBytes or StderrBytes exceeded the cap.
	Truncated bool
}

// ErrSpawnFailed is returned when the OS rejects the spawn outright (binary
// not found, permission denied). Callers can errors.Is against it.
var ErrSpawnFailed = errors.New("subprocess: spawn failed")

// Run spawns cmd with args under opts and waits for it to exit, returning
// captured output and the exit status. ctx cancellation triggers the same
// SIGTERM-grace-SIGKILL teardown as Timeout.
func Run(ctx context.Context, cmd string, args []string, opts Options) (*Result, error) {
	if opts.Timeout == 0 {
		opts.Timeout = DefaultTimeout
	}
	if opts.GracePeriod == 0 {
		opts.GracePeriod = DefaultGracePeriod
	}
	if opts.MaxStdout == 0 {
		opts.MaxStdout = DefaultMaxStdout
	}
	if opts.MaxStderr == 0 {
		opts.MaxStderr = DefaultMaxStderr
	}

	runCtx := ctx
	var cancelTimeout context.CancelFunc
	if opts.Timeout > 0 {
		runCtx, cancelTimeout = context.WithTimeout(ctx, opts.Timeout)
		defer cancelTimeout()
	}

	c := exec.Command(cmd, args...) //nolint:gosec // command is operator-chosen, not user input
	c.Dir = opts.Cwd
	c.Env = mergeEnv(opts.Env, opts.IsolateEnv)

	configureProcessGroup(c)

	stdout, err := c.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("%w: stdout pipe: %v", ErrSpawnFailed, err)
	}
	stderr, err := c.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("%w: stderr pipe: %v", ErrSpawnFailed, err)
	}

	// Close stdin immediately — agents don't need interactive input.
	c.Stdin = nil

	if err := c.Start(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSpawnFailed, err)
	}

	type captured struct {
		buf       strings.Builder
		bytes     int
		truncated bool
		mu        sync.Mutex
	}
	var outCap, errCap captured

	captureLoop := func(r io.Reader, max int, cap *captured, cb func([]byte)) {
		buf := make([]byte, 32*1024)
		for {
			n, rerr := r.Read(buf)
			if n > 0 {
				chunk := buf[:n]
				cap.mu.Lock()
				cap.bytes += n
				if cap.buf.Len() < max {
					room := max - cap.buf.Len()
					if n <= room {
						cap.buf.Write(chunk)
					} else {
						cap.buf.Write(chunk[:room])
						cap.truncated = true
					}
				} else {
					cap.truncated = true
				}
				cap.mu.Unlock()
				if cb != nil {
					// Copy because the buffer is reused on the next read.
					out := make([]byte, n)
					copy(out, chunk)
					cb(out)
				}
			}
			if rerr != nil {
				return
			}
		}
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); captureLoop(stdout, opts.MaxStdout, &outCap, opts.OnStdout) }()
	go func() { defer wg.Done(); captureLoop(stderr, opts.MaxStderr, &errCap, opts.OnStderr) }()

	// Teardown watcher: when ctx fires (timeout, parent cancel), send SIGTERM,
	// wait the grace period, then SIGKILL the whole process group.
	teardownDone := make(chan struct{})
	go func() {
		defer close(teardownDone)
		select {
		case <-runCtx.Done():
		case <-teardownDone:
			return
		}
		if c.Process == nil {
			return
		}
		_ = signalProcessGroup(c.Process.Pid, syscall.SIGTERM)
		select {
		case <-time.After(opts.GracePeriod):
			_ = signalProcessGroup(c.Process.Pid, syscall.SIGKILL)
		}
	}()

	wg.Wait()
	waitErr := c.Wait()
	// Stop the teardown goroutine if Wait returned without it firing.
	select {
	case <-teardownDone:
	default:
		// Channel still open — we'll signal via Done if ctx still hot.
	}

	res := &Result{
		Stdout:      outCap.buf.String(),
		Stderr:      errCap.buf.String(),
		StdoutBytes: outCap.bytes,
		StderrBytes: errCap.bytes,
		Truncated:   outCap.truncated || errCap.truncated,
		ExitCode:    -1,
	}

	timedOut := errors.Is(runCtx.Err(), context.DeadlineExceeded)
	res.TimedOut = timedOut

	if waitErr == nil {
		res.ExitCode = 0
		return res, nil
	}

	var ee *exec.ExitError
	if errors.As(waitErr, &ee) {
		res.ExitCode = ee.ExitCode()
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			res.Signal = ws.Signal().String()
		}
		// Subprocess exiting non-zero is not a Run error — report via Result.
		return res, nil
	}

	return res, fmt.Errorf("subprocess wait: %w", waitErr)
}

// mergeEnv produces the child's environment. When isolate is false (the
// default), os.Environ() is the base and overrides are layered on top —
// empty values unset a parent variable. When isolate is true, the parent
// environment is NOT consulted: only the explicit overrides reach the
// child, with empty values still filtered out. Isolation is the right
// choice for untrusted child processes that should not see ambient
// secrets (API keys, DB DSNs, etc) from the parent.
func mergeEnv(overrides map[string]string, isolate bool) []string {
	if isolate {
		if len(overrides) == 0 {
			return []string{}
		}
		out := make([]string, 0, len(overrides))
		for k, v := range overrides {
			if v == "" {
				continue
			}
			out = append(out, k+"="+v)
		}
		return out
	}
	if len(overrides) == 0 {
		return os.Environ()
	}
	parent := os.Environ()
	idx := make(map[string]int, len(parent))
	for i, kv := range parent {
		eq := strings.IndexByte(kv, '=')
		if eq <= 0 {
			continue
		}
		idx[kv[:eq]] = i
	}
	for k, v := range overrides {
		entry := k + "=" + v
		if v == "" {
			if i, ok := idx[k]; ok {
				parent[i] = ""
			}
			continue
		}
		if i, ok := idx[k]; ok {
			parent[i] = entry
		} else {
			parent = append(parent, entry)
		}
	}
	out := parent[:0]
	for _, kv := range parent {
		if kv == "" {
			continue
		}
		out = append(out, kv)
	}
	return out
}
