package subprocess

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRun_HappyPath(t *testing.T) {
	res, err := Run(context.Background(), "/bin/sh", []string{"-c", "echo hello && echo world >&2"}, Options{
		Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("expected exit 0, got %d", res.ExitCode)
	}
	if !strings.Contains(res.Stdout, "hello") {
		t.Errorf("expected stdout to contain 'hello', got %q", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "world") {
		t.Errorf("expected stderr to contain 'world', got %q", res.Stderr)
	}
	if res.TimedOut {
		t.Error("did not expect timeout")
	}
}

func TestRun_NonZeroExit(t *testing.T) {
	res, err := Run(context.Background(), "/bin/sh", []string{"-c", "exit 7"}, Options{
		Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ExitCode != 7 {
		t.Fatalf("expected exit 7, got %d", res.ExitCode)
	}
}

func TestRun_TimeoutSendsSIGTERM(t *testing.T) {
	start := time.Now()
	res, err := Run(context.Background(), "/bin/sh", []string{"-c", "sleep 10"}, Options{
		Timeout:     200 * time.Millisecond,
		GracePeriod: 100 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.TimedOut {
		t.Error("expected TimedOut to be true")
	}
	if res.ExitCode == 0 {
		t.Error("did not expect clean exit on timeout")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("teardown took too long: %v", elapsed)
	}
}

func TestRun_OutputCap(t *testing.T) {
	// Generate ~5KB to cap of 1KB.
	res, err := Run(context.Background(), "/bin/sh", []string{"-c", "head -c 5000 /dev/zero | tr '\\0' x"}, Options{
		Timeout:   5 * time.Second,
		MaxStdout: 1024,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Stdout) > 1024 {
		t.Errorf("captured stdout exceeds cap: %d", len(res.Stdout))
	}
	if !res.Truncated {
		t.Error("expected Truncated=true when output exceeded cap")
	}
	if res.StdoutBytes < 5000 {
		t.Errorf("expected StdoutBytes >= 5000 (real bytes), got %d", res.StdoutBytes)
	}
}

func TestRun_StreamsCallbacks(t *testing.T) {
	var outChunks, errChunks atomic.Int32
	res, err := Run(context.Background(), "/bin/sh", []string{"-c", "echo a && echo b >&2 && echo c"}, Options{
		Timeout:  5 * time.Second,
		OnStdout: func(_ []byte) { outChunks.Add(1) },
		OnStderr: func(_ []byte) { errChunks.Add(1) },
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("expected exit 0, got %d", res.ExitCode)
	}
	if outChunks.Load() == 0 {
		t.Error("OnStdout was never called")
	}
	if errChunks.Load() == 0 {
		t.Error("OnStderr was never called")
	}
}

func TestRun_EnvOverride(t *testing.T) {
	res, err := Run(context.Background(), "/bin/sh", []string{"-c", "echo $FOO"}, Options{
		Timeout: 5 * time.Second,
		Env:     map[string]string{"FOO": "bar"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Stdout, "bar") {
		t.Errorf("expected stdout to contain 'bar', got %q", res.Stdout)
	}
}

func TestRun_IsolateEnv_DropsParentVars(t *testing.T) {
	// Set a "secret" in the parent env; without IsolateEnv it should be
	// inherited by the child, with IsolateEnv it must not.
	t.Setenv("SUBPROCESS_TEST_SECRET", "leak-me")

	// Default (non-isolated): child sees the var.
	res, err := Run(context.Background(), "/bin/sh", []string{"-c", "echo X${SUBPROCESS_TEST_SECRET}X"}, Options{
		Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Stdout, "leak-me") {
		t.Errorf("non-isolated child should inherit parent env; got stdout %q", res.Stdout)
	}

	// Isolated: child must NOT see the var even though it's in os.Environ().
	res, err = Run(context.Background(), "/bin/sh", []string{"-c", "echo X${SUBPROCESS_TEST_SECRET}X"}, Options{
		Timeout:    5 * time.Second,
		IsolateEnv: true,
		Env:        map[string]string{"PATH": "/usr/bin:/bin"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(res.Stdout, "leak-me") {
		t.Errorf("isolated child leaked parent env; got stdout %q", res.Stdout)
	}
	if !strings.Contains(res.Stdout, "XX") {
		t.Errorf("isolated child should see empty var expansion; got stdout %q", res.Stdout)
	}
}

func TestRun_IsolateEnv_ExplicitVarsReachChild(t *testing.T) {
	res, err := Run(context.Background(), "/bin/sh", []string{"-c", "echo $FOO-$BAR"}, Options{
		Timeout:    5 * time.Second,
		IsolateEnv: true,
		Env:        map[string]string{"FOO": "one", "BAR": "two", "PATH": "/usr/bin:/bin"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Stdout, "one-two") {
		t.Errorf("expected stdout to contain 'one-two', got %q", res.Stdout)
	}
}

func TestRun_SpawnFailureBinaryMissing(t *testing.T) {
	_, err := Run(context.Background(), "/this/binary/does/not/exist", nil, Options{
		Timeout: 1 * time.Second,
	})
	if err == nil {
		t.Fatal("expected ErrSpawnFailed for missing binary")
	}
}

func TestRun_ContextCancelKillsChild(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(150 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	res, err := Run(ctx, "/bin/sh", []string{"-c", "sleep 10"}, Options{
		Timeout:     5 * time.Second,
		GracePeriod: 100 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Cancellation isn't a deadline-exceeded so TimedOut should be false; but
	// the child should have died in well under 5s.
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("teardown after cancel took too long: %v", elapsed)
	}
	if res.ExitCode == 0 {
		t.Error("did not expect clean exit when context cancelled")
	}
}
