// Package cli spawns local agent CLIs (codex, gemini, opencode) as
// subprocesses. The orchestrator-facing path: prompt-in, parsed
// text-out, plus an optional fast HTTP route to a long-lived `opencode
// serve` to skip subprocess cold-start.
//
// Lives in core/ so both delegator (the agent orchestrator) and
// workflow-builder (plugin-graph runner) can depend on it without
// depending on each other. workflow-builder wraps *CLIExecutor in a
// thin adapter that adds the Execute(*PluginNode, input) plugin
// surface (workflow-builder/executor.CLIPlugin); delegator uses
// CLIExecutor.RunAgent directly.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/sirus20x6/adamaton-core/subprocess"
)

// CLIExecutor spawns local agent CLIs (codex, gemini, opencode) as
// subprocesses. It is the Go port of the TS delegator's per-agent
// buildCommand+parseOutput logic.
type CLIExecutor struct {
	// Specs maps an agent name (e.g. "codex") to its command-building +
	// output-parsing spec. Replace entries to override per-agent behaviour
	// in tests.
	Specs map[string]*AgentSpec

	// OpencodeServe, when non-nil and ready, replaces the subprocess
	// spawn path for the "opencode" agent with a single HTTP call to a
	// long-lived `opencode serve` process. The CLI fallback is preserved
	// — if the server isn't ready (boot failed, mid-restart), RunAgent
	// transparently spawns a fresh CLI as before.
	OpencodeServe *OpencodeServer
}

// CLIInput is what callers pass to RunAgent. Field names mirror what the
// MCP delegate_task tool exposes.
type CLIInput struct {
	Prompt     string
	WorkingDir string
	Model      string
	Timeout    int // seconds; 0 → subprocess.DefaultTimeout
	OnStdout   func([]byte)
	OnStderr   func([]byte)
}

// CLIOutput is what RunAgent returns. Parsed is the per-agent flattened
// text response; Raw is the full subprocess.Result for callers that want
// stderr, exit code, byte counts, etc.
type CLIOutput struct {
	Parsed string
	Raw    *subprocess.Result
}

// AgentSpec describes how to invoke and parse output for one CLI agent.
type AgentSpec struct {
	// Binary is the absolute path of the CLI binary. Resolved from
	// AgentSpec.BinaryEnv or AgentSpec.Default at NewDefaultCLIExecutor time.
	Binary string
	// BinaryEnv, if set, names an environment variable that overrides
	// Binary. Empty = no override possible.
	BinaryEnv string
	// DefaultModel is the model name used when CLIInput.Model is empty.
	// Discovered at NewDefaultCLIExecutor time for local agents (opencode)
	// by probing the vLLM /v1/models endpoint, so the served model name
	// flows through to the CLI via -m even if the CLI's own config is
	// stale. Empty for cloud agents (codex/gemini) — those use their own
	// auth-scoped defaults.
	DefaultModel string
	// BuildArgs returns the argv (without the binary itself) for a given input.
	BuildArgs func(in CLIInput, spec *AgentSpec) []string
	// BuildEnv returns env overrides to merge over the parent environment.
	// Returning an entry with an empty value unsets that variable.
	BuildEnv func(in CLIInput) map[string]string
	// ParseOutput flattens stdout into a single text response.
	ParseOutput func(stdout, stderr string) string
}

// DefaultCLIBinaries lists the per-agent default install paths and the
// environment variable that overrides each. Operators can set GOGENTS_CODEX_BIN
// etc to relocate without rebuilding.
var DefaultCLIBinaries = map[string]struct {
	Default string
	EnvVar  string
}{
	"codex":    {Default: "/home/sirus/.local/bin/codex", EnvVar: "GOGENTS_CODEX_BIN"},
	"gemini":   {Default: "/home/sirus/.local/bin/gemini", EnvVar: "GOGENTS_GEMINI_BIN"},
	"opencode": {Default: "/home/sirus/.opencode/bin/opencode", EnvVar: "GOGENTS_OPENCODE_BIN"},
}

// NewDefaultCLIExecutor returns a CLIExecutor wired with the standard
// codex/gemini/opencode specs. Binary paths come from the env vars in
// DefaultCLIBinaries with fallback to the in-repo defaults.
//
// On startup it probes the local vLLM /v1/models endpoint (best-effort,
// 2s timeout) and uses the first served model as the DefaultModel for
// opencode. This makes the spawn model-agnostic — no manual config
// edits when the loaded model name changes. Probe failure is silent;
// opencode falls back to its own ~/.opencode/config default.
func NewDefaultCLIExecutor() *CLIExecutor {
	specs := map[string]*AgentSpec{
		"codex":    codexSpec(),
		"gemini":   geminiSpec(),
		"opencode": opencodeSpec(),
	}
	for name, spec := range specs {
		if def, ok := DefaultCLIBinaries[name]; ok {
			spec.Binary = def.Default
			spec.BinaryEnv = def.EnvVar
			if env := os.Getenv(def.EnvVar); env != "" {
				spec.Binary = env
			}
		}
	}
	if models, err := ProbeLocalModels(context.Background(), localModelsURL()); err == nil && len(models) > 0 {
		discovered := models[0]
		// opencode's -m wants "${provider}/${model}". Look up the
		// provider key in opencode's config; without it we'd send the
		// raw model name, which opencode parses as a provider with
		// empty model. Skip the prefix when no match — opencode then
		// falls back to its own config default.
		if provider := FindOpencodeProvider(localModelsURL()); provider != "" {
			specs["opencode"].DefaultModel = provider + "/" + discovered
			fmt.Fprintf(os.Stderr, "executor: discovered local model %q (opencode arg: %s/%s) from %s\n",
				discovered, provider, discovered, localModelsURL())
		} else {
			fmt.Fprintf(os.Stderr, "executor: discovered local model %q from %s but no opencode provider mapping; falling back to opencode's config default\n",
				discovered, localModelsURL())
		}
	} else if err != nil {
		fmt.Fprintf(os.Stderr, "executor: local-model probe failed (%v); opencode will use its own config\n", err)
	}
	return &CLIExecutor{Specs: specs}
}

// RunAgent spawns the CLI for the given agent name, returning the parsed
// response on success. For "opencode" with an OpencodeServe attached and
// ready, the call is routed over HTTP instead of fork+exec.
func (e *CLIExecutor) RunAgent(ctx context.Context, agent string, in CLIInput) (*CLIOutput, error) {
	spec, ok := e.Specs[agent]
	if !ok {
		return nil, fmt.Errorf("unknown agent %q", agent)
	}
	if spec.Binary == "" {
		return nil, fmt.Errorf("agent %q has no binary configured", agent)
	}

	// Fast path for opencode: if a serve process is up, hit HTTP and
	// skip the ~3-5s Node cold-start. Falls through to subprocess
	// spawn on serve unavailability so callers never see a hard
	// failure due to the optimisation layer.
	if agent == "opencode" && e.OpencodeServe != nil && e.OpencodeServe.Ready() {
		// Resolve the model via the spec the same way the CLI path
		// would, so DefaultModel auto-discovery flows through.
		hint := pickModel(in, spec)
		if hint != "" {
			in.Model = hint
		}
		text, err := e.OpencodeServe.Run(ctx, in)
		if err == nil {
			return &CLIOutput{Parsed: text, Raw: serveResult(text)}, nil
		}
		// Log and fall through. The serve path errored; CLI spawn is
		// the durable fallback.
		fmt.Fprintf(os.Stderr, "executor: opencode serve failed (%v); falling back to subprocess\n", err)
	}

	args := spec.BuildArgs(in, spec)
	env := spec.BuildEnv(in)

	res, err := subprocess.Run(ctx, spec.Binary, args, subprocess.Options{
		Cwd: in.WorkingDir,
		Env: env,
		// IsolateEnv prevents the child from inheriting ambient secrets
		// from the parent's os.Environ() (ANTHROPIC_API_KEY, POSTGRES_DSN,
		// GITHUB_TOKEN, …). Each spec's BuildEnv must supply every
		// variable the CLI legitimately needs — PATH, HOME, LANG, plus
		// its own auth credential.
		IsolateEnv: true,
		Timeout:    secondsToDuration(in.Timeout),
		OnStdout:   in.OnStdout,
		OnStderr:   in.OnStderr,
	})
	if err != nil {
		return nil, fmt.Errorf("spawn %s: %w", agent, err)
	}

	parsed := spec.ParseOutput(res.Stdout, res.Stderr)
	return &CLIOutput{Parsed: parsed, Raw: res}, nil
}

// --- per-agent specs ---

func codexSpec() *AgentSpec {
	return &AgentSpec{
		BuildArgs: func(in CLIInput, spec *AgentSpec) []string {
			args := []string{"exec", "--full-auto", "--skip-git-repo-check", "-C", in.WorkingDir}
			if model := pickModel(in, spec); model != "" {
				args = append(args, "-m", model)
			}
			args = append(args, in.Prompt)
			return args
		},
		BuildEnv: func(_ CLIInput) map[string]string {
			// Isolated env: every var the child sees must be listed here.
			// PATH/HOME/LANG/TERM are baseline Unix expectations; without
			// them codex (a Node CLI) misbehaves on locale-sensitive paths.
			// OPENAI_API_KEY is the only secret intentionally forwarded.
			return map[string]string{
				"PATH":           os.Getenv("PATH"),
				"HOME":           os.Getenv("HOME"),
				"LANG":           os.Getenv("LANG"),
				"TERM":           os.Getenv("TERM"),
				"OPENAI_API_KEY": os.Getenv("OPENAI_API_KEY"),
			}
		},
		ParseOutput: parseJSONLAssistant("codex"),
	}
}

func geminiSpec() *AgentSpec {
	return &AgentSpec{
		BuildArgs: func(in CLIInput, spec *AgentSpec) []string {
			args := []string{"-p", in.Prompt, "-y", "-o", "json"}
			if model := pickModel(in, spec); model != "" {
				args = append(args, "-m", model)
			}
			return args
		},
		BuildEnv: func(_ CLIInput) map[string]string {
			proxy := os.Getenv("GEMINI_API_BASE")
			if proxy == "" {
				proxy = "http://localhost:19456"
			}
			// Isolated env: PATH/HOME/LANG/TERM/XDG_CONFIG_HOME so the CLI
			// can find its config dir; GEMINI_API_BASE points at our
			// CCSAVER proxy; GEMINI_API_KEY is the only auth secret
			// forwarded.
			return map[string]string{
				"GEMINI_API_BASE": proxy,
				"GEMINI_API_KEY":  os.Getenv("GEMINI_API_KEY"),
				"PATH":            os.Getenv("PATH"),
				"HOME":            os.Getenv("HOME"),
				"LANG":            os.Getenv("LANG"),
				"TERM":            os.Getenv("TERM"),
				"XDG_CONFIG_HOME": os.Getenv("XDG_CONFIG_HOME"),
			}
		},
		ParseOutput: parseGeminiJSON,
	}
}

func opencodeSpec() *AgentSpec {
	return &AgentSpec{
		BuildArgs: func(in CLIInput, spec *AgentSpec) []string {
			args := []string{"run", "--format", "json", "--agent", "build"}
			if model := pickModel(in, spec); model != "" {
				args = append(args, "-m", model)
			}
			args = append(args, in.Prompt)
			return args
		},
		BuildEnv: func(_ CLIInput) map[string]string {
			return opencodeBaseEnv()
		},
		ParseOutput: parseJSONLAssistant("opencode"),
	}
}

// opencodeBaseEnv is the allowlisted environment opencode needs. opencode
// is a Node CLI that reads its own config from ~/.opencode (HOME /
// XDG_CONFIG_HOME) and routes to a local vLLM by default, so it needs no
// API key. Shared by the one-shot spec (BuildEnv) and the long-lived
// `opencode serve` daemon so NEITHER inherits the parent's ambient secrets
// (ANTHROPIC_API_KEY / POSTGRES_DSN / GITHUB_TOKEN / ...). PATH/HOME/LANG/
// TERM/XDG_CONFIG_HOME cover its config + locale needs.
func opencodeBaseEnv() map[string]string {
	return map[string]string{
		"PATH":            os.Getenv("PATH"),
		"HOME":            os.Getenv("HOME"),
		"LANG":            os.Getenv("LANG"),
		"TERM":            os.Getenv("TERM"),
		"XDG_CONFIG_HOME": os.Getenv("XDG_CONFIG_HOME"),
	}
}

// parseJSONLAssistant returns a parser that walks newline-delimited JSON
// objects looking for assistant-role messages. Both codex and opencode
// emit this shape; they differ only in field names, which the parser
// covers exhaustively.
func parseJSONLAssistant(agent string) func(stdout, stderr string) string {
	return func(stdout, _ string) string {
		lines := strings.Split(strings.TrimSpace(stdout), "\n")
		var messages []string
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var obj map[string]interface{}
			if err := json.Unmarshal([]byte(line), &obj); err != nil {
				messages = append(messages, line)
				continue
			}
			if msg := extractAssistantMessage(obj, agent); msg != "" {
				messages = append(messages, msg)
			}
		}
		if len(messages) == 0 {
			return stdout
		}
		return strings.Join(messages, "\n")
	}
}

// extractAssistantMessage matches the variety of JSONL shapes the agent
// CLIs emit. Mirrors the TS parseOutput logic in delegator/src/server.ts.
func extractAssistantMessage(obj map[string]interface{}, agent string) string {
	objType, _ := obj["type"].(string)
	role, _ := obj["role"].(string)

	if agent == "codex" {
		if objType == "message" && role == "assistant" {
			if c, ok := obj["content"].(string); ok {
				return c
			}
		}
		if msg, ok := obj["message"].(map[string]interface{}); ok {
			if r, _ := msg["role"].(string); r == "assistant" {
				if c, ok := msg["content"].(string); ok {
					return c
				}
			}
		}
		if c, ok := obj["content"].(string); ok {
			return c
		}
	}

	if agent == "opencode" {
		// Opencode's `run --format json` emits one JSONL event per
		// step/text/tool_use/step_finish. Assistant text lives on
		// `type:"text"` events inside `part.text`. Tool calls also have a
		// `part` but with `type:"tool"` — those we drop.
		if objType == "text" {
			if part, ok := obj["part"].(map[string]interface{}); ok {
				if pt, _ := part["type"].(string); pt == "text" {
					if t, ok := part["text"].(string); ok && t != "" {
						return t
					}
				}
			}
		}
		// Older/alternate shapes — flat assistant message at the root.
		if objType == "assistant" || role == "assistant" {
			if c, ok := obj["content"].(string); ok && c != "" {
				return c
			}
			if t, ok := obj["text"].(string); ok && t != "" {
				return t
			}
		}
	}

	return ""
}

// parseGeminiJSON pulls the response text out of a single Gemini JSON
// payload. Falls back to raw stdout when the response shape is unknown.
func parseGeminiJSON(stdout, _ string) string {
	stdout = strings.TrimSpace(stdout)
	if stdout == "" {
		return ""
	}
	var data interface{}
	if err := json.Unmarshal([]byte(stdout), &data); err != nil {
		return stdout
	}
	switch v := data.(type) {
	case map[string]interface{}:
		for _, key := range []string{"response", "text", "content"} {
			if s, ok := v[key].(string); ok && s != "" {
				return s
			}
		}
		// Last resort — return the raw JSON so the caller still sees something.
		b, _ := json.MarshalIndent(v, "", "  ")
		return string(b)
	case []interface{}:
		var texts []string
		for _, e := range v {
			entry, ok := e.(map[string]interface{})
			if !ok {
				continue
			}
			role, _ := entry["role"].(string)
			if role != "model" && role != "assistant" {
				continue
			}
			if c, ok := entry["content"].(string); ok && c != "" {
				texts = append(texts, c)
				continue
			}
			if t, ok := entry["text"].(string); ok && t != "" {
				texts = append(texts, t)
			}
		}
		if len(texts) > 0 {
			return strings.Join(texts, "\n")
		}
		b, _ := json.MarshalIndent(v, "", "  ")
		return string(b)
	}
	return stdout
}

// pickModel resolves the model name for a given invocation: caller-supplied
// CLIInput.Model wins; otherwise the spec's DefaultModel (set by the
// vLLM probe on startup for local agents) is used; otherwise empty,
// meaning the CLI falls back to its own config.
func pickModel(in CLIInput, spec *AgentSpec) string {
	if in.Model != "" {
		return in.Model
	}
	if spec != nil {
		return spec.DefaultModel
	}
	return ""
}

// secondsToDuration converts a possibly-zero seconds value into a Duration,
// handing zero back unchanged so subprocess.Run can apply its own default.
func secondsToDuration(secs int) time.Duration {
	if secs <= 0 {
		return 0
	}
	return time.Duration(secs) * time.Second
}
