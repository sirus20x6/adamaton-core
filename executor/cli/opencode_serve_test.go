package cli

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
)

func TestOpencodeServer_NotReady(t *testing.T) {
	srv := NewOpencodeServer(OpencodeServerOpts{Logger: silentLogger()})
	if srv.Ready() {
		t.Error("server should not be Ready() before Start()")
	}
	_, err := srv.Run(context.Background(), CLIInput{Prompt: "hi"})
	if err == nil {
		t.Fatal("Run before Start should return an error")
	}
	if !strings.Contains(err.Error(), "not ready") {
		t.Errorf("expected 'not ready' in error, got %v", err)
	}
}

func TestOpencodeServer_Stop_BeforeStart(t *testing.T) {
	srv := NewOpencodeServer(OpencodeServerOpts{Logger: silentLogger()})
	srv.Stop()
	srv.Stop() // double-stop should be a no-op, not panic
	if srv.Ready() {
		t.Error("Ready() must be false after Stop")
	}
}

func TestExtractServeText(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "text part only",
			body: `{"parts":[{"type":"text","text":"READY"}]}`,
			want: "READY",
		},
		{
			name: "skip step-start and reasoning",
			body: `{"parts":[
				{"type":"step-start"},
				{"type":"reasoning","text":"thinking..."},
				{"type":"text","text":"answer"},
				{"type":"step-finish"}
			]}`,
			want: "answer",
		},
		{
			name: "concat multiple text parts",
			body: `{"parts":[{"type":"text","text":"first"},{"type":"text","text":"second"}]}`,
			want: "first\nsecond",
		},
		{
			name: "empty parts",
			body: `{"parts":[]}`,
			want: "",
		},
		{
			name: "malformed json",
			body: `not json`,
			want: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := extractServeText([]byte(c.body))
			if got != c.want {
				t.Errorf("extractServeText: got %q, want %q", got, c.want)
			}
		})
	}
}

func TestExtractServeError(t *testing.T) {
	body := `{"info":{"error":{"data":{"message":"model X does not exist"}}},"parts":[]}`
	got := extractServeError([]byte(body))
	if got != "model X does not exist" {
		t.Errorf("got %q", got)
	}
	if extractServeError([]byte(`{"info":{}}`)) != "" {
		t.Error("missing error path should return empty string")
	}
	if extractServeError([]byte(`bad json`)) != "" {
		t.Error("malformed json should return empty string")
	}
}

func TestResolveModel(t *testing.T) {
	srv := &OpencodeServer{provider: "vllm", model: "qwen3.6-27b-nvfp8"}
	cases := []struct {
		input string
		wantP string
		wantM string
	}{
		{"", "vllm", "qwen3.6-27b-nvfp8"},
		{"vllm/qwen3.6-27b-nvfp8", "vllm", "qwen3.6-27b-nvfp8"},
		{"qwen3-coder-next", "vllm", "qwen3-coder-next"},
		{"openai/gpt-4o", "openai", "gpt-4o"},
	}
	for _, c := range cases {
		gotP, gotM := srv.resolveModel(c.input)
		if gotP != c.wantP || gotM != c.wantM {
			t.Errorf("resolveModel(%q) = (%q,%q), want (%q,%q)", c.input, gotP, gotM, c.wantP, c.wantM)
		}
	}
}

// fakeServeBackend stands in for `opencode serve` so we can exercise
// Run() without spawning the real binary.
type fakeServeBackend struct {
	mux       *http.ServeMux
	server    *httptest.Server
	sessions  int
	responses [][]byte // queued message responses
}

func newFakeServeBackend(t *testing.T) *fakeServeBackend {
	t.Helper()
	f := &fakeServeBackend{}
	f.mux = http.NewServeMux()
	f.mux.HandleFunc("/global/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})
	f.mux.HandleFunc("/session", func(w http.ResponseWriter, r *http.Request) {
		f.sessions++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"ses_fake"}`))
	})
	f.mux.HandleFunc("/session/ses_fake/message", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if len(f.responses) == 0 {
			_, _ = w.Write([]byte(`{"parts":[{"type":"text","text":"DEFAULT_FAKE"}]}`))
			return
		}
		body := f.responses[0]
		f.responses = f.responses[1:]
		_, _ = w.Write(body)
	})
	f.server = httptest.NewServer(f.mux)
	t.Cleanup(f.server.Close)
	return f
}

// newServerForFake builds an OpencodeServer that talks to a fake backend
// without ever spawning a subprocess. We mark it Ready by hand to skip
// the real boot path.
func newServerForFake(t *testing.T, f *fakeServeBackend) *OpencodeServer {
	srv := NewOpencodeServer(OpencodeServerOpts{
		Provider: "vllm",
		Model:    "qwen3.6-27b-nvfp8",
		Logger:   silentLogger(),
	})
	// Override host:port to point at the test server.
	addr := strings.TrimPrefix(f.server.URL, "http://")
	colon := strings.IndexByte(addr, ':')
	srv.host = addr[:colon]
	// Parse port via simple atoi to keep deps minimal.
	var port int
	for i := colon + 1; i < len(addr); i++ {
		port = port*10 + int(addr[i]-'0')
	}
	srv.port = port
	srv.ready.Store(true)
	t.Cleanup(srv.Stop)
	return srv
}

func TestOpencodeServer_Run_Success(t *testing.T) {
	f := newFakeServeBackend(t)
	f.responses = [][]byte{
		[]byte(`{"parts":[{"type":"reasoning","text":"thinking"},{"type":"text","text":"  hello  "}]}`),
	}
	srv := newServerForFake(t, f)
	got, err := srv.Run(context.Background(), CLIInput{Prompt: "say hi"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got != "hello" {
		t.Errorf("Run = %q, want %q", got, "hello")
	}
	if f.sessions != 1 {
		t.Errorf("expected 1 session created, got %d", f.sessions)
	}
}

func TestOpencodeServer_Run_UpstreamError(t *testing.T) {
	f := newFakeServeBackend(t)
	f.responses = [][]byte{
		[]byte(`{"info":{"error":{"data":{"message":"the model does not exist"}}},"parts":[]}`),
	}
	srv := newServerForFake(t, f)
	_, err := srv.Run(context.Background(), CLIInput{Prompt: "x"})
	if err == nil {
		t.Fatal("expected error from upstream")
	}
	if !strings.Contains(err.Error(), "the model does not exist") {
		t.Errorf("expected upstream error in message, got %v", err)
	}
}

func TestOpencodeServer_Run_EmptyResponse(t *testing.T) {
	f := newFakeServeBackend(t)
	f.responses = [][]byte{[]byte(`{"parts":[]}`)}
	srv := newServerForFake(t, f)
	_, err := srv.Run(context.Background(), CLIInput{Prompt: "x"})
	if err == nil {
		t.Fatal("expected error on empty response")
	}
	if !strings.Contains(err.Error(), "empty response") {
		t.Errorf("expected 'empty response' in error, got %v", err)
	}
}

func TestOpencodeServer_Run_ServerError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/global/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("/session", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		_, _ = w.Write([]byte(`{"error":"internal"}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	srv := NewOpencodeServer(OpencodeServerOpts{Provider: "vllm", Model: "x", Logger: silentLogger()})
	addr := strings.TrimPrefix(server.URL, "http://")
	colon := strings.IndexByte(addr, ':')
	srv.host = addr[:colon]
	var port int
	for i := colon + 1; i < len(addr); i++ {
		port = port*10 + int(addr[i]-'0')
	}
	srv.port = port
	srv.ready.Store(true)
	defer srv.Stop()

	_, err := srv.Run(context.Background(), CLIInput{Prompt: "x"})
	if err == nil {
		t.Fatal("expected error from 500 response")
	}
}

// TestOpencodeServer_RealBoot exercises the actual opencode binary if
// available — boots a server on a random high port, then immediately
// stops it. Keeps the test cheap (no message round-trip) but verifies
// the spawn + supervise + shutdown machinery against the real binary.
func TestOpencodeServer_RealBoot(t *testing.T) {
	bin := os.Getenv("GOGENTS_OPENCODE_BIN")
	if bin == "" {
		bin = DefaultCLIBinaries["opencode"].Default
	}
	if _, err := os.Stat(bin); err != nil {
		t.Skipf("opencode binary not installed at %s; skipping", bin)
	}
	srv := NewOpencodeServer(OpencodeServerOpts{
		Binary: bin,
		Port:   19999,
		Logger: silentLogger(),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Start(ctx, 20*time.Second); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !srv.Ready() {
		t.Fatal("expected Ready() after Start")
	}
	srv.Stop()
	if srv.Ready() {
		t.Error("Ready() must be false after Stop")
	}
}

// TestOpencodeServer_AttachesToExisting verifies the leak fix: when a healthy
// opencode already owns the port, Start attaches to it instead of spawning a
// competing subprocess that would EADDRINUSE-crashloop and leak native .so
// files into tmpfs.
func TestOpencodeServer_AttachesToExisting(t *testing.T) {
	f := newFakeServeBackend(t) // /global/health answers 200
	srv := NewOpencodeServer(OpencodeServerOpts{Binary: "/bin/sh", Logger: silentLogger()})
	addr := strings.TrimPrefix(f.server.URL, "http://")
	colon := strings.IndexByte(addr, ':')
	srv.host = addr[:colon]
	var port int
	for i := colon + 1; i < len(addr); i++ {
		port = port*10 + int(addr[i]-'0')
	}
	srv.port = port

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Start(ctx, 3*time.Second); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(srv.Stop)

	if !srv.Ready() {
		t.Fatal("expected Ready() after attaching to an existing server")
	}
	if !srv.attached.Load() {
		t.Error("expected attached=true when a healthy server already owns the port")
	}
	srv.mu.Lock()
	cmd := srv.cmd
	srv.mu.Unlock()
	if cmd != nil {
		t.Error("must not spawn a subprocess when attaching to an existing server")
	}
}

func silentLogger() *logrus.Logger {
	l := logrus.New()
	l.SetOutput(&silentWriter{})
	return l
}

type silentWriter struct{}

func (silentWriter) Write(p []byte) (int, error) { return len(p), nil }

// avoid unused import warnings in build tags / partial test runs
var _ = errors.New
