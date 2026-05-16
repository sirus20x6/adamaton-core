package cli

import (
	"context"
	"strings"
	"testing"
)

func TestCLIExecutor_RunAgent_OpencodeStub(t *testing.T) {
	// Use /bin/sh as a stand-in for opencode, emit a single-line JSONL
	// {"type":"assistant","content":"hello"} and assert ParseOutput
	// extracts just "hello".
	exec := &CLIExecutor{
		Specs: map[string]*AgentSpec{
			"fake": {
				Binary: "/bin/sh",
				BuildArgs: func(_ CLIInput, _ *AgentSpec) []string {
					return []string{"-c", `printf '%s\n' '{"type":"assistant","content":"hello"}'`}
				},
				BuildEnv: func(_ CLIInput) map[string]string { return nil },
				ParseOutput: parseJSONLAssistant("opencode"),
			},
		},
	}
	out, err := exec.RunAgent(context.Background(), "fake", CLIInput{Prompt: "hi"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Parsed != "hello" {
		t.Errorf("expected parsed=hello, got %q", out.Parsed)
	}
	if out.Raw.ExitCode != 0 {
		t.Errorf("expected exit 0, got %d", out.Raw.ExitCode)
	}
}

func TestCLIExecutor_UnknownAgent(t *testing.T) {
	exec := &CLIExecutor{Specs: map[string]*AgentSpec{}}
	_, err := exec.RunAgent(context.Background(), "nope", CLIInput{Prompt: "x"})
	if err == nil {
		t.Fatal("expected error for unknown agent")
	}
}

func TestCLIExecutor_NoBinary(t *testing.T) {
	exec := &CLIExecutor{
		Specs: map[string]*AgentSpec{
			"empty": {
				Binary:      "",
				BuildArgs:   func(_ CLIInput, _ *AgentSpec) []string { return nil },
				BuildEnv:    func(_ CLIInput) map[string]string { return nil },
				ParseOutput: func(s, _ string) string { return s },
			},
		},
	}
	_, err := exec.RunAgent(context.Background(), "empty", CLIInput{Prompt: "x"})
	if err == nil || !strings.Contains(err.Error(), "no binary") {
		t.Fatalf("expected no-binary error, got %v", err)
	}
}

func TestParseJSONLAssistant_Codex(t *testing.T) {
	parser := parseJSONLAssistant("codex")
	stdout := strings.Join([]string{
		`{"type":"thinking","content":"x"}`,
		`{"type":"message","role":"assistant","content":"answer one"}`,
		`{"message":{"role":"assistant","content":"answer two"}}`,
		`{"content":"orphan"}`,
	}, "\n")
	got := parser(stdout, "")
	for _, want := range []string{"answer one", "answer two", "orphan"} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in output; got %q", want, got)
		}
	}
}

func TestParseJSONLAssistant_OpencodeFallsBackToRaw(t *testing.T) {
	parser := parseJSONLAssistant("opencode")
	stdout := "no json here, just text\n"
	got := parser(stdout, "")
	if !strings.Contains(got, "no json here") {
		t.Errorf("expected raw fallback to contain text; got %q", got)
	}
}

func TestParseGeminiJSON_ResponseField(t *testing.T) {
	stdout := `{"response":"ok then","extra":1}`
	got := parseGeminiJSON(stdout, "")
	if got != "ok then" {
		t.Errorf("expected 'ok then', got %q", got)
	}
}

func TestParseGeminiJSON_ArrayOfRoles(t *testing.T) {
	stdout := `[{"role":"user","content":"hi"},{"role":"model","content":"world"}]`
	got := parseGeminiJSON(stdout, "")
	if !strings.Contains(got, "world") {
		t.Errorf("expected 'world' in array parse; got %q", got)
	}
}

func TestParseGeminiJSON_FallsBackOnInvalid(t *testing.T) {
	stdout := "not json"
	got := parseGeminiJSON(stdout, "")
	if got != "not json" {
		t.Errorf("expected raw passthrough; got %q", got)
	}
}

func TestNewDefaultCLIExecutor_BinaryEnvOverride(t *testing.T) {
	t.Setenv("GOGENTS_OPENCODE_BIN", "/custom/opencode")
	exec := NewDefaultCLIExecutor()
	if got := exec.Specs["opencode"].Binary; got != "/custom/opencode" {
		t.Errorf("expected env override to apply; got %q", got)
	}
	if got := exec.Specs["codex"].BinaryEnv; got != "GOGENTS_CODEX_BIN" {
		t.Errorf("expected codex BinaryEnv to be set; got %q", got)
	}
}
