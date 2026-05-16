// /thearray/gogents/internal/config/config_test.go
package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/sirus20x6/adamomaton-core/envutil"
	"github.com/sirus20x6/adamomaton-core/types"
)

func TestDefaultConfig(t *testing.T) {
	// Set test environment variables
	t.Setenv("GITHUB_TOKEN", "test-token")
	t.Setenv("VLLM_ENDPOINT", "http://test:8000")

	config := DefaultConfig()

	if config.GitHub.Token != "test-token" {
		t.Errorf("Expected GitHub token to be 'test-token', got %s", config.GitHub.Token)
	}

	if config.VLLM.Endpoint != "http://test:8000" {
		t.Errorf("Expected vLLM endpoint to be 'http://test:8000', got %s", config.VLLM.Endpoint)
	}

	if config.VLLM.MaxTokens != 512 {
		t.Errorf("Expected MaxTokens to be 512, got %d", config.VLLM.MaxTokens)
	}

	if config.Temporal.TaskQueue != "pr-review" {
		t.Errorf("Expected TaskQueue to be 'pr-review', got %s", config.Temporal.TaskQueue)
	}

	if config.Workflow.PassThreshold != 0.75 {
		t.Errorf("Expected PassThreshold to be 0.75, got %f", config.Workflow.PassThreshold)
	}

	// Verify LLM config defaults are set
	if config.LLM.Endpoint == "" {
		t.Error("Expected LLM endpoint to be set")
	}
	if config.LLM.Timeout == 0 {
		t.Error("Expected LLM timeout to be non-zero")
	}
	if !config.LLM.UseChatAPI {
		t.Error("Expected LLM UseChatAPI to be true")
	}
}

func TestValidateConfig(t *testing.T) {
	// Test valid config
	validConfig := DefaultConfig()
	validConfig.GitHub.Token = "valid-token"

	err := validateConfig(validConfig)
	if err != nil {
		t.Errorf("Expected valid config to pass validation, got error: %v", err)
	}

	// Test missing both GitHub token and Gitea URL
	invalidConfig := DefaultConfig()
	invalidConfig.GitHub.Token = ""

	err = validateConfig(invalidConfig)
	if err == nil {
		t.Error("Expected validation to fail when both GitHub token and Gitea URL are missing")
	}

	// Test Gitea-only config (no GitHub token) is valid
	giteaOnlyConfig := DefaultConfig()
	giteaOnlyConfig.GitHub.Token = ""
	giteaOnlyConfig.Gitea.BaseURL = "https://gitea.example.com"

	err = validateConfig(giteaOnlyConfig)
	if err != nil {
		t.Errorf("Expected Gitea-only config to pass validation, got error: %v", err)
	}

	// Test invalid merge method
	invalidConfig = DefaultConfig()
	invalidConfig.GitHub.Token = "valid-token"
	invalidConfig.Workflow.MergeMethod = "invalid"

	err = validateConfig(invalidConfig)
	if err == nil {
		t.Error("Expected validation to fail for invalid merge method")
	}

	// Test invalid pass threshold (out of range)
	invalidConfig = DefaultConfig()
	invalidConfig.GitHub.Token = "valid-token"
	invalidConfig.Workflow.PassThreshold = -0.1

	err = validateConfig(invalidConfig)
	if err == nil {
		t.Error("Expected validation to fail for negative pass threshold")
	}
}

func TestGetEnvOrDefault(t *testing.T) {
	// Test with existing environment variable
	t.Setenv("TEST_VAR", "test-value")

	result := envutil.GetEnvOrDefault("TEST_VAR", "default-value")
	if result != "test-value" {
		t.Errorf("Expected 'test-value', got %s", result)
	}

	// Test with non-existing environment variable
	result = envutil.GetEnvOrDefault("NON_EXISTING_VAR", "default-value")
	if result != "default-value" {
		t.Errorf("Expected 'default-value', got %s", result)
	}
}

func TestConfigTimeouts(t *testing.T) {
	config := DefaultConfig()

	expectedVLLMTimeout := 2 * time.Minute
	if config.VLLM.Timeout != expectedVLLMTimeout {
		t.Errorf("Expected vLLM timeout to be %v, got %v", expectedVLLMTimeout, config.VLLM.Timeout)
	}

	expectedMCPTimeout := 1 * time.Minute
	if config.MCP.Timeout != expectedMCPTimeout {
		t.Errorf("Expected MCP timeout to be %v, got %v", expectedMCPTimeout, config.MCP.Timeout)
	}

	expectedLLMTimeout := 2 * time.Minute
	if config.LLM.Timeout != expectedLLMTimeout {
		t.Errorf("Expected LLM timeout to be %v, got %v", expectedLLMTimeout, config.LLM.Timeout)
	}

	expectedGiteaTimeout := 30 * time.Second
	if config.Gitea.Timeout != expectedGiteaTimeout {
		t.Errorf("Expected Gitea timeout to be %v, got %v", expectedGiteaTimeout, config.Gitea.Timeout)
	}
}

func TestLoadConfigReadsDocumentedGiteaEnv(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("GITEA_BASE_URL", "https://gitea.example.com")
	t.Setenv("GITEA_TOKEN", "gitea-token")
	t.Setenv("GITEA_WEBHOOK_SECRET", "webhook-secret")

	cfg, err := LoadConfig("")
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Gitea.BaseURL != "https://gitea.example.com" {
		t.Fatalf("unexpected Gitea base URL: %q", cfg.Gitea.BaseURL)
	}
	if cfg.Gitea.Token != "gitea-token" {
		t.Fatalf("unexpected Gitea token: %q", cfg.Gitea.Token)
	}
	if cfg.Gitea.WebhookSecret != "webhook-secret" {
		t.Fatalf("unexpected webhook secret: %q", cfg.Gitea.WebhookSecret)
	}
}

func TestPublicAPIBindRequiresToken(t *testing.T) {
	cfg := DefaultConfig()
	cfg.GitHub.Token = "valid-token"
	cfg.API.BindAddress = "0.0.0.0"
	cfg.API.Token = ""

	if err := validateConfig(cfg); err == nil {
		t.Fatal("expected public API bind without token to fail")
	}

	cfg.API.Token = "api-token"
	if err := validateConfig(cfg); err != nil {
		t.Fatalf("expected public API bind with token to pass: %v", err)
	}
}

func TestValidateConfig_VLLMOnlyRequiredForVLLMBackend(t *testing.T) {
	// vLLM endpoint should NOT be required when backend is something else.
	cfg := DefaultConfig()
	cfg.GitHub.Token = "valid-token"
	cfg.LLM.Backend = types.BackendOpenAI
	cfg.VLLM.Endpoint = ""

	if err := validateConfig(cfg); err != nil {
		t.Fatalf("expected non-vLLM backend with empty vllm endpoint to pass: %v", err)
	}

	// But IS required when backend is vllm
	cfg.LLM.Backend = types.BackendVLLM
	cfg.VLLM.Endpoint = ""
	if err := validateConfig(cfg); err == nil {
		t.Fatal("expected vllm backend with empty vllm endpoint to fail")
	}
}

func TestValidateConfig_MCPNotRequired(t *testing.T) {
	// MCP server URL is optional; absence should not block validation.
	cfg := DefaultConfig()
	cfg.GitHub.Token = "valid-token"
	cfg.MCP.ServerURL = ""

	if err := validateConfig(cfg); err != nil {
		t.Fatalf("expected empty MCP server URL to pass validation: %v", err)
	}
}

func TestValidateConfig_GiteaInsecureRequiresOptIn(t *testing.T) {
	cfg := DefaultConfig()
	cfg.GitHub.Token = "valid-token"
	cfg.Gitea.Insecure = true

	// Without opt-in env or viper key, must fail
	t.Setenv("GOGENTS_ALLOW_INSECURE_GITEA_TLS", "")
	loadedViper = nil
	if err := validateConfig(cfg); err == nil {
		t.Fatal("expected gitea.insecure without opt-in to fail validation")
	}

	// Env opt-in passes
	t.Setenv("GOGENTS_ALLOW_INSECURE_GITEA_TLS", "true")
	if err := validateConfig(cfg); err != nil {
		t.Fatalf("expected env opt-in to allow gitea.insecure: %v", err)
	}
}

func TestLoadConfig_GiteaAllowInsecureTLSViaConfigFile(t *testing.T) {
	t.Setenv("GOGENTS_ALLOW_INSECURE_GITEA_TLS", "")
	t.Setenv("GITHUB_TOKEN", "tok")

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	const content = `
gitea:
  base_url: https://gitea.example.com
  token: gitea-token
  insecure: true
  allow_insecure_tls: true
`
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("expected viper opt-in to allow gitea.insecure: %v", err)
	}
	if !cfg.Gitea.Insecure {
		t.Fatalf("expected Insecure=true after load")
	}
}

func TestLoadConfig_PermissiveFileWarn(t *testing.T) {
	// Writing a 0o644 file shouldn't fail loading; the test just ensures we
	// don't panic on the perms branch and that loading still produces a
	// valid config. The warning itself is observable via logrus (not asserted).
	t.Setenv("GITHUB_TOKEN", "tok")
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "loose.yaml")
	if err := os.WriteFile(cfgPath, []byte("github:\n  token: from-file\n"), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	if _, err := LoadConfig(cfgPath); err != nil {
		t.Fatalf("LoadConfig with permissive file: %v", err)
	}
}

func TestDefaultEndpoints_Aligned(t *testing.T) {
	cfg := DefaultConfig()
	// LLM uses bare host:port; vLLM appends /generate. Both should share
	// the same host:port so the canonical default is unambiguous.
	if cfg.LLM.Endpoint != canonicalLLMEndpoint {
		t.Fatalf("LLM.Endpoint = %q, want %q", cfg.LLM.Endpoint, canonicalLLMEndpoint)
	}
	if cfg.VLLM.Endpoint != canonicalVLLMEndpoint {
		t.Fatalf("VLLM.Endpoint = %q, want %q", cfg.VLLM.Endpoint, canonicalVLLMEndpoint)
	}
}

// TestDefaultCORS_NoPort8080 guards against regressing the default CORS
// allowlist back to including the banned port 8080.
func TestDefaultCORS_NoPort8080(t *testing.T) {
	t.Setenv("API_CORS_ORIGINS", "")
	t.Setenv("GOGENTS_API_CORS_ORIGINS", "")
	cfg := DefaultConfig()
	for _, origin := range cfg.API.CORSOrigins {
		if origin == "http://localhost:8080" {
			t.Fatalf("default CORS origins must not include port 8080: %v", cfg.API.CORSOrigins)
		}
	}
	// Sanity-check that the documented ports ARE present.
	want := map[string]bool{
		"http://localhost:3000": false,
		"http://localhost:5173": false,
		"http://localhost:7891": false,
		"http://localhost:9123": false,
	}
	for _, origin := range cfg.API.CORSOrigins {
		if _, ok := want[origin]; ok {
			want[origin] = true
		}
	}
	for origin, present := range want {
		if !present {
			t.Errorf("default CORS allowlist missing %q (got %v)", origin, cfg.API.CORSOrigins)
		}
	}
}

// TestAllowInsecureGiteaTLS_ViperPrecedence ensures the YAML key is checked
// first and the env-var fallback only runs when loadedViper is nil or its
// value is false. validateConfig observes this as "any opt-in path enables
// it" — that's the intended semantics.
func TestAllowInsecureGiteaTLS_ViperPrecedence(t *testing.T) {
	// Reset between subtests.
	t.Cleanup(func() { loadedViper = nil })

	// 1. Both unset -> false.
	loadedViper = nil
	t.Setenv("GOGENTS_ALLOW_INSECURE_GITEA_TLS", "")
	if allowInsecureGiteaTLS() {
		t.Fatalf("expected false when both env and viper are unset")
	}

	// 2. Env-only fallback (loadedViper nil) -> true.
	t.Setenv("GOGENTS_ALLOW_INSECURE_GITEA_TLS", "true")
	if !allowInsecureGiteaTLS() {
		t.Fatalf("expected true when env opt-in is set and viper is nil")
	}

	// 3. Viper key true wins regardless of env state.
	t.Setenv("GOGENTS_ALLOW_INSECURE_GITEA_TLS", "")
	v := viper.New()
	v.Set("gitea.allow_insecure_tls", true)
	loadedViper = v
	if !allowInsecureGiteaTLS() {
		t.Fatalf("expected true when viper key is set")
	}

	// 4. Viper key false + env true -> env fallback applies. Documents that
	// the helper is a boolean OR ("any opt-in path enables it") rather than
	// "viper exclusively wins".
	t.Setenv("GOGENTS_ALLOW_INSECURE_GITEA_TLS", "true")
	v = viper.New()
	v.Set("gitea.allow_insecure_tls", false)
	loadedViper = v
	if !allowInsecureGiteaTLS() {
		t.Fatalf("expected true when env opt-in is set even though viper key is false")
	}
}
