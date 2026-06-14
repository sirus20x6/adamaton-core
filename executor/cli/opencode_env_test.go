package cli

import (
	"strings"
	"testing"
)

// TestOpencodeBaseEnvExcludesSecrets pins the allowlist: opencode runs
// against a local vLLM via its own config, so the env it gets must never
// carry the operator's API keys / DSNs.
func TestOpencodeBaseEnvExcludesSecrets(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "sk-secret")
	t.Setenv("POSTGRES_DSN", "postgres://secret")
	t.Setenv("GITHUB_TOKEN", "ghp_secret")
	t.Setenv("OPENAI_API_KEY", "sk-openai")
	t.Setenv("PATH", "/usr/bin")
	t.Setenv("HOME", "/home/x")

	env := opencodeBaseEnv()
	for _, k := range []string{"ANTHROPIC_API_KEY", "POSTGRES_DSN", "GITHUB_TOKEN", "OPENAI_API_KEY"} {
		if _, ok := env[k]; ok {
			t.Errorf("opencodeBaseEnv leaked secret %s", k)
		}
	}
	if env["PATH"] != "/usr/bin" || env["HOME"] != "/home/x" {
		t.Errorf("opencodeBaseEnv must carry PATH/HOME, got %v", env)
	}
}

// TestOpencodeServeEnvIsolated guards the long-lived daemon's environment:
// it must be the allowlist plus the autoupdate disable, with no ambient
// secret keys OR values leaking through.
func TestOpencodeServeEnvIsolated(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "sk-secret")
	t.Setenv("POSTGRES_DSN", "postgres://secret")
	t.Setenv("PATH", "/usr/bin")
	t.Setenv("HOME", "/home/x")

	env := opencodeServeEnv()
	joined := strings.Join(env, "\n")
	for _, leak := range []string{"ANTHROPIC_API_KEY", "POSTGRES_DSN", "sk-secret", "postgres://secret"} {
		if strings.Contains(joined, leak) {
			t.Errorf("opencodeServeEnv leaked %q:\n%s", leak, joined)
		}
	}
	var hasAutoUpdate, hasPath bool
	for _, kv := range env {
		switch kv {
		case "OPENCODE_DISABLE_AUTOUPDATE=1":
			hasAutoUpdate = true
		case "PATH=/usr/bin":
			hasPath = true
		}
	}
	if !hasAutoUpdate {
		t.Error("opencodeServeEnv must set OPENCODE_DISABLE_AUTOUPDATE=1")
	}
	if !hasPath {
		t.Error("opencodeServeEnv must carry PATH")
	}
}
