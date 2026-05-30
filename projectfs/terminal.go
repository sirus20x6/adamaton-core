package projectfs

// Persistent, tmux-backed shells for the dashboard "Projects" feature. Each
// terminal is a long-lived `tmux` session whose shell survives a page reload, a
// network drop, and an apiserver restart/crash. These primitives own the tmux
// process management and the PTY<->websocket bridge; the apiserver layers the
// evo.terminal_sessions table, auth, and the boot reconciler/reaper on top.
//
// The whole feature is gated behind env PTY_BACKEND (tmux|none; default tmux) —
// when 'none', Enabled() reports false and callers 503.

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/creack/pty"
	"github.com/gorilla/websocket"
)

// Enabled reports whether the tmux backend is active: true unless PTY_BACKEND
// is explicitly "none". The empty default counts as enabled (tmux).
func Enabled() bool {
	return strings.TrimSpace(strings.ToLower(os.Getenv("PTY_BACKEND"))) != "none"
}

// CreateSession runs `tmux new-session -d -s id -x cols -y rows -c cwd command`.
// id is the caller-supplied session name (also the tmux session key). command
// is execed by tmux as the session's program (e.g. "bash", "htop"). It returns
// an error including tmux's combined output when the session can't be created.
func CreateSession(id, cwd, command string, cols, rows int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "tmux", "new-session", "-d",
		"-s", id,
		"-x", strconv.Itoa(cols),
		"-y", strconv.Itoa(rows),
		"-c", cwd,
		command,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return &tmuxError{op: "tmux new-session", err: err, output: strings.TrimSpace(string(out))}
	}
	return nil
}

// SessionExists reports whether a tmux session named id is currently running.
func SessionExists(id string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "tmux", "has-session", "-t", id).Run() == nil
}

// KillSession runs `tmux kill-session -t id`, swallowing the "session not
// found" case. Best-effort; the returned error is non-nil only on an
// unexpected tmux failure.
func KillSession(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "tmux", "kill-session", "-t", id).Run()
}

// ResizeSession runs `tmux resize-window -t id -x cols -y rows` so a fresh
// attach picks up the new geometry.
func ResizeSession(id string, cols, rows int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "tmux", "resize-window", "-t", id,
		"-x", strconv.Itoa(cols), "-y", strconv.Itoa(rows)).Run()
}

// BridgeWebsocket attaches a PTY running `tmux attach-session -t id` and bridges
// it to conn: pty output -> conn (binary frames), conn payload -> pty. It blocks
// until either side closes, then kills only the attach client (the tmux session
// persists for the next attach). A pty-start failure is reported to conn as a
// text frame and returned.
func BridgeWebsocket(conn *websocket.Conn, id string) error {
	// `tmux attach-session` (no -d) gives this connection its own client so
	// resize is per-attach. The session outlives the attach.
	attach := exec.Command("tmux", "attach-session", "-t", id)
	ptmx, err := pty.Start(attach)
	if err != nil {
		_ = conn.WriteMessage(websocket.TextMessage,
			[]byte("\r\n[adam: failed to attach terminal: "+err.Error()+"]\r\n"))
		return err
	}

	// Ensure the attach client is reaped and the pty closed on the way out.
	// Killing the attach client does NOT kill the tmux session.
	defer func() {
		_ = ptmx.Close()
		if attach.Process != nil {
			_ = attach.Process.Kill()
		}
		_ = attach.Wait()
	}()

	var once sync.Once
	done := make(chan struct{})
	closeDone := func() { once.Do(func() { close(done) }) }

	// pty -> ws. EOF (the attach client exited) ends the bridge.
	go func() {
		defer closeDone()
		buf := make([]byte, 4096)
		for {
			n, rerr := ptmx.Read(buf)
			if n > 0 {
				if werr := conn.WriteMessage(websocket.BinaryMessage, buf[:n]); werr != nil {
					return
				}
			}
			if rerr != nil {
				return
			}
		}
	}()

	// ws -> pty. A read error (client closed) ends the bridge.
	go func() {
		defer closeDone()
		for {
			_, msg, rerr := conn.ReadMessage()
			if rerr != nil {
				return
			}
			if len(msg) > 0 {
				if _, werr := ptmx.Write(msg); werr != nil {
					return
				}
			}
		}
	}()

	<-done
	return nil
}

// tmuxError carries the tmux operation, the underlying exec error, and tmux's
// trimmed output for a useful message.
type tmuxError struct {
	op     string
	err    error
	output string
}

func (e *tmuxError) Error() string {
	msg := e.op + ": " + e.err.Error()
	if e.output != "" {
		msg += ": " + e.output
	}
	return msg
}

func (e *tmuxError) Unwrap() error { return e.err }
