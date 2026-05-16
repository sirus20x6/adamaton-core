// /thearray/gogents/internal/config/config.go
package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/sirus20x6/adamomaton-core/envutil"
	"github.com/sirus20x6/adamomaton-core/types"
)

// canonicalLLMEndpoint is the single canonical default endpoint for the
// generic LLM HTTP client. The vLLM-specific endpoint default still appends
// "/generate" because that's the path vLLM's own native API uses, but for
// the modern OpenAI-compatible LLM client we point at the bare host:port.
const canonicalLLMEndpoint = "http://localhost:8000"

// canonicalVLLMEndpoint matches canonicalLLMEndpoint's host but adds the
// vLLM "/generate" path so existing vLLM deployments keep working without
// reconfiguration.
const canonicalVLLMEndpoint = canonicalLLMEndpoint + "/generate"

// DefaultConfig returns a config with sensible defaults
func DefaultConfig() *types.Config {
	defaultAgents := types.GetDefaultAgentConfig()

	cfg := &types.Config{}

	cfg.API.Token = firstEnv("API_TOKEN", "GOGENTS_API_TOKEN")
	// Default CORS allowlist excludes port 8080 (banned, conflicts too often
	// with other services per global guidance). 7891 is the demo UI; 9123 is
	// the apiserver — both kept aligned with the project port allowlist.
	cfg.API.CORSOrigins = splitCSV(envutil.GetEnvOrDefault("API_CORS_ORIGINS",
		"http://localhost:3000,http://localhost:5173,http://localhost:7891,http://localhost:9123"))
	cfg.API.BindAddress = envutil.GetEnvOrDefault("API_BIND_ADDRESS", "127.0.0.1")

	cfg.GitHub.Token = os.Getenv("GITHUB_TOKEN")

	cfg.Gitea = types.GiteaConfig{
		BaseURL:       os.Getenv("GITEA_BASE_URL"),
		Token:         os.Getenv("GITEA_TOKEN"),
		Username:      os.Getenv("GITEA_USERNAME"),
		WebhookSecret: os.Getenv("GITEA_WEBHOOK_SECRET"),
		Timeout:       30 * time.Second,
	}

	cfg.VLLM.Endpoint = envutil.GetEnvOrDefault("VLLM_ENDPOINT", canonicalVLLMEndpoint)
	cfg.VLLM.Timeout = 2 * time.Minute
	cfg.VLLM.MaxTokens = 512
	cfg.VLLM.Temperature = 0.1

	cfg.MCP.ServerURL = envutil.GetEnvOrDefault("MCP_SERVER_URL", "http://localhost:3000")
	cfg.MCP.Timeout = 1 * time.Minute

	cfg.Temporal.Address = envutil.GetEnvOrDefault("TEMPORAL_ADDRESS", "localhost:7233")
	cfg.Temporal.Namespace = envutil.GetEnvOrDefault("TEMPORAL_NAMESPACE", "default")
	cfg.Temporal.TaskQueue = "pr-review"

	// Postgres: phase-0 default is the dev container at :5433 with the
	// paradedb image (bundles pg_search + pgvector). Override via
	// POSTGRES_DSN / GOGENTS_POSTGRES_DSN in any non-default deployment.
	cfg.Postgres.DSN = envutil.GetEnvOrDefault("POSTGRES_DSN",
		"postgres://gogents:gogents-dev@localhost:5433/gogents?sslmode=disable")
	cfg.Postgres.MaxConns = 16
	cfg.Postgres.MinConns = 2

	// Workflow.PassThreshold defaults to 0.75 — a slight margin above the
	// arithmetic midpoint so a 50/50 verdict split tilts to "review" rather
	// than "merge". The matching field comment in types.Config has been
	// kept in sync to avoid a code-vs-comment mismatch.
	cfg.Workflow.PassThreshold = 0.75
	cfg.Workflow.MergeMethod = "squash"
	cfg.Workflow.RequireAllCritical = true
	cfg.Workflow.BlockOnCritical = true

	cfg.Agents.Security = defaultAgents[types.AgentSecurity]
	cfg.Agents.Performance = defaultAgents[types.AgentPerformance]
	cfg.Agents.Const = defaultAgents[types.AgentConst]
	cfg.Agents.Documentation = defaultAgents[types.AgentDocumentation]
	cfg.Agents.Testing = defaultAgents[types.AgentTesting]
	cfg.Agents.Architecture = defaultAgents[types.AgentArchitecture]
	cfg.Agents.Accessibility = defaultAgents[types.AgentAccessibility]
	cfg.Agents.Compliance = defaultAgents[types.AgentCompliance]
	cfg.Agents.Dependencies = defaultAgents[types.AgentDependencies]
	cfg.Agents.Style = defaultAgents[types.AgentStyle]
	cfg.Agents.Maintainability = defaultAgents[types.AgentMaintainability]
	cfg.Agents.BusinessLogic = defaultAgents[types.AgentBusinessLogic]

	cfg.LLM = types.LLMConfig{
		Backend:            types.BackendVLLM,
		Endpoint:           envutil.GetEnvOrDefault("LLM_ENDPOINT", canonicalLLMEndpoint),
		DefaultMaxTokens:   512,
		DefaultTemperature: 0.1,
		Timeout:            2 * time.Minute,
		RetryAttempts:      3,
		UseChatAPI:         true,
	}

	cfg.Logging.Level = envutil.GetEnvOrDefault("LOG_LEVEL", "info")
	cfg.Logging.Format = "json"

	return cfg
}

// LoadConfig loads configuration from file and environment variables
func LoadConfig(configPath string) (*types.Config, error) {
	config := DefaultConfig()

	v := viper.New()

	// Set defaults for all configuration values
	setViperDefaults(v, config)

	// Read from config file if provided
	if configPath != "" {
		// Warn (don't fail) on world- or group-readable config files. Config can
		// contain gitea.token, github.token, llm.api_key, gitea.webhook_secret,
		// api.token, etc. Hard-failing would break too many existing deployments,
		// but a loud warning gives operators a chance to chmod 600 the file.
		if info, statErr := os.Stat(configPath); statErr == nil {
			perm := info.Mode().Perm()
			if perm&0o077 != 0 {
				logrus.WithFields(logrus.Fields{
					"config_path": configPath,
					"mode":        fmt.Sprintf("%04o", perm),
				}).Warnf("config file is group/world-readable; secrets may leak — consider chmod 600")
			}
		}

		v.SetConfigFile(configPath)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// Read from environment variables (with prefix)
	v.SetEnvPrefix("GOGENTS")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	bindEnvAliases(v)

	// Unmarshal into config struct
	if err := v.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	applyEnvListOverrides(config)

	// Stash the viper instance so validateConfig can read keys (like
	// gitea.allow_insecure_tls) that don't have struct-field counterparts in
	// types.Config — letting YAML toggle insecure TLS without requiring a
	// breaking change to the shared types package.
	loadedViper = v

	// Validate required fields
	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return config, nil
}

// loadedViper holds the most recent viper instance produced by LoadConfig so
// helpers like validateConfig can read keys that aren't reflected as struct
// fields. It's only consulted when LoadConfig was the entry point — callers
// that build a *types.Config directly (e.g. tests using DefaultConfig) get
// nil, and the env-variable fallback applies.
var loadedViper *viper.Viper

func applyEnvListOverrides(config *types.Config) {
	if value := firstEnv("API_CORS_ORIGINS", "GOGENTS_API_CORS_ORIGINS"); value != "" {
		config.API.CORSOrigins = splitCSV(value)
	}
}

// setViperDefaults sets all default values in viper
func setViperDefaults(v *viper.Viper, config *types.Config) {
	// Core configuration
	v.SetDefault("api.token", config.API.Token)
	v.SetDefault("api.cors_origins", config.API.CORSOrigins)
	v.SetDefault("api.bind_address", config.API.BindAddress)
	v.SetDefault("github.token", config.GitHub.Token)
	v.SetDefault("vllm.endpoint", config.VLLM.Endpoint)
	v.SetDefault("vllm.timeout", config.VLLM.Timeout)
	v.SetDefault("vllm.max_tokens", config.VLLM.MaxTokens)
	v.SetDefault("vllm.temperature", config.VLLM.Temperature)
	v.SetDefault("mcp.server_url", config.MCP.ServerURL)
	v.SetDefault("mcp.timeout", config.MCP.Timeout)
	v.SetDefault("temporal.address", config.Temporal.Address)
	v.SetDefault("temporal.namespace", config.Temporal.Namespace)
	v.SetDefault("temporal.task_queue", config.Temporal.TaskQueue)
	v.SetDefault("postgres.dsn", config.Postgres.DSN)
	v.SetDefault("postgres.max_conns", config.Postgres.MaxConns)
	v.SetDefault("postgres.min_conns", config.Postgres.MinConns)
	v.SetDefault("workflow.pass_threshold", config.Workflow.PassThreshold)
	v.SetDefault("workflow.merge_method", config.Workflow.MergeMethod)
	v.SetDefault("workflow.require_all_critical", config.Workflow.RequireAllCritical)
	v.SetDefault("workflow.block_on_critical", config.Workflow.BlockOnCritical)
	v.SetDefault("llm.backend", config.LLM.Backend)
	v.SetDefault("llm.endpoint", config.LLM.Endpoint)
	v.SetDefault("llm.api_key", config.LLM.APIKey)
	v.SetDefault("llm.model_name", config.LLM.ModelName)
	v.SetDefault("llm.default_max_tokens", config.LLM.DefaultMaxTokens)
	v.SetDefault("llm.default_temperature", config.LLM.DefaultTemperature)
	v.SetDefault("llm.timeout", config.LLM.Timeout)
	v.SetDefault("llm.retry_attempts", config.LLM.RetryAttempts)
	v.SetDefault("llm.use_chat_api", config.LLM.UseChatAPI)
	v.SetDefault("gitea.base_url", config.Gitea.BaseURL)
	v.SetDefault("gitea.token", config.Gitea.Token)
	v.SetDefault("gitea.webhook_secret", config.Gitea.WebhookSecret)
	v.SetDefault("gitea.timeout", config.Gitea.Timeout)
	v.SetDefault("gitea.insecure", config.Gitea.Insecure)
	v.SetDefault("gitea.allow_insecure_tls", false)
	v.SetDefault("logging.level", config.Logging.Level)
	v.SetDefault("logging.format", config.Logging.Format)

	// Agent configurations
	setAgentDefaults(v, "agents.security", config.Agents.Security)
	setAgentDefaults(v, "agents.performance", config.Agents.Performance)
	setAgentDefaults(v, "agents.const", config.Agents.Const)
	setAgentDefaults(v, "agents.documentation", config.Agents.Documentation)
	setAgentDefaults(v, "agents.testing", config.Agents.Testing)
	setAgentDefaults(v, "agents.architecture", config.Agents.Architecture)
	setAgentDefaults(v, "agents.accessibility", config.Agents.Accessibility)
	setAgentDefaults(v, "agents.compliance", config.Agents.Compliance)
	setAgentDefaults(v, "agents.dependencies", config.Agents.Dependencies)
	setAgentDefaults(v, "agents.style", config.Agents.Style)
	setAgentDefaults(v, "agents.maintainability", config.Agents.Maintainability)
	setAgentDefaults(v, "agents.business_logic", config.Agents.BusinessLogic)
}

// setAgentDefaults sets defaults for an individual agent configuration
func setAgentDefaults(v *viper.Viper, prefix string, agentConfig types.AgentConfig) {
	v.SetDefault(prefix+".enabled", agentConfig.Enabled)
	v.SetDefault(prefix+".weight", agentConfig.Weight)
	v.SetDefault(prefix+".required", agentConfig.Required)
	v.SetDefault(prefix+".max_tokens", agentConfig.MaxTokens)
	v.SetDefault(prefix+".temperature", agentConfig.Temperature)
}

// validateConfig validates that required configuration is present
func validateConfig(config *types.Config) error {
	// At least one platform (GitHub or Gitea) must be configured
	if config.GitHub.Token == "" && config.Gitea.BaseURL == "" {
		return fmt.Errorf("either github token or gitea base URL is required")
	}

	// vLLM and MCP are only required when actually used. The vLLM endpoint
	// only matters when the LLM backend is set to vllm; MCP is only consumed
	// by the MCP-aware workflow path. When a deployment uses a different LLM
	// backend (openai/anthropic/ollama) and skips the MCP integration, these
	// being empty is fine.
	if config.LLM.Backend == types.BackendVLLM && config.VLLM.Endpoint == "" {
		return fmt.Errorf("vLLM endpoint is required when llm.backend=%q", types.BackendVLLM)
	}

	if config.Temporal.Address == "" {
		return fmt.Errorf("Temporal address is required")
	}

	if config.API.BindAddress == "0.0.0.0" || config.API.BindAddress == "::" {
		if config.API.Token == "" {
			return fmt.Errorf("api token is required when binding API to a public address")
		}
	}

	// gitea.insecure is dangerous (skips TLS verify). It must be paired with
	// an explicit allow-flag, which can be set either via the env variable
	// (the legacy entry point) or via gitea.allow_insecure_tls in YAML/viper.
	if config.Gitea.Insecure && !allowInsecureGiteaTLS() {
		return fmt.Errorf("gitea.insecure requires gitea.allow_insecure_tls=true (or GOGENTS_ALLOW_INSECURE_GITEA_TLS=true)")
	}

	if config.Workflow.PassThreshold < 0.0 || config.Workflow.PassThreshold > 1.0 {
		return fmt.Errorf("pass threshold must be between 0.0 and 1.0")
	}

	validMergeMethods := map[string]bool{
		"merge":  true,
		"squash": true,
		"rebase": true,
	}
	if !validMergeMethods[config.Workflow.MergeMethod] {
		return fmt.Errorf("invalid merge method: %s", config.Workflow.MergeMethod)
	}

	// Validate agent configurations
	if err := validateAgentConfigs(config); err != nil {
		return fmt.Errorf("agent configuration error: %w", err)
	}

	return nil
}

func bindEnvAliases(v *viper.Viper) {
	aliases := map[string][]string{
		"api.token":                {"API_TOKEN", "GOGENTS_API_TOKEN"},
		"api.cors_origins":         {"API_CORS_ORIGINS", "GOGENTS_API_CORS_ORIGINS"},
		"api.bind_address":         {"API_BIND_ADDRESS", "GOGENTS_API_BIND_ADDRESS"},
		"github.token":             {"GITHUB_TOKEN", "GOGENTS_GITHUB_TOKEN"},
		"gitea.base_url":           {"GITEA_BASE_URL", "GOGENTS_GITEA_BASE_URL"},
		"gitea.token":              {"GITEA_TOKEN", "GOGENTS_GITEA_TOKEN"},
		"gitea.username":           {"GITEA_USERNAME", "GOGENTS_GITEA_USERNAME"},
		"gitea.webhook_secret":     {"GITEA_WEBHOOK_SECRET", "GOGENTS_GITEA_WEBHOOK_SECRET"},
		"gitea.allow_insecure_tls": {"GOGENTS_ALLOW_INSECURE_GITEA_TLS"},
		"vllm.endpoint":            {"VLLM_ENDPOINT", "GOGENTS_VLLM_ENDPOINT"},
		"llm.endpoint":             {"LLM_ENDPOINT", "GOGENTS_LLM_ENDPOINT"},
		"llm.api_key":              {"LLM_API_KEY", "GOGENTS_LLM_API_KEY"},
		"mcp.server_url":           {"MCP_SERVER_URL", "GOGENTS_MCP_SERVER_URL"},
		"temporal.address":         {"TEMPORAL_ADDRESS", "GOGENTS_TEMPORAL_ADDRESS"},
		"temporal.namespace":       {"TEMPORAL_NAMESPACE", "GOGENTS_TEMPORAL_NAMESPACE"},
		"temporal.task_queue":      {"TEMPORAL_TASK_QUEUE", "GOGENTS_TEMPORAL_TASK_QUEUE"},
		"postgres.dsn":             {"POSTGRES_DSN", "GOGENTS_POSTGRES_DSN"},
		"postgres.max_conns":       {"POSTGRES_MAX_CONNS", "GOGENTS_POSTGRES_MAX_CONNS"},
		"postgres.min_conns":       {"POSTGRES_MIN_CONNS", "GOGENTS_POSTGRES_MIN_CONNS"},
		"logging.level":            {"LOG_LEVEL", "GOGENTS_LOG_LEVEL"},
	}

	for key, envs := range aliases {
		args := append([]string{key}, envs...)
		_ = v.BindEnv(args...)
	}
}

// allowInsecureGiteaTLS reports whether the operator has explicitly opted in
// to skipping TLS verification for Gitea. Precedence:
//
//  1. The viper instance produced by LoadConfig is consulted first. It binds
//     gitea.allow_insecure_tls to GOGENTS_ALLOW_INSECURE_GITEA_TLS (see
//     bindEnvAliases) so YAML, env, and per-call overrides all flow through
//     the same key.
//  2. If LoadConfig was not the entry point (e.g. tests calling DefaultConfig
//     + validateConfig directly) loadedViper is nil; we then fall back to a
//     direct env read so the legacy entry point keeps working.
//
// Default is always false — operators must explicitly opt in.
func allowInsecureGiteaTLS() bool {
	if loadedViper != nil && loadedViper.GetBool("gitea.allow_insecure_tls") {
		return true
	}
	// Backwards-compat fallback for callers that bypass LoadConfig.
	if os.Getenv("GOGENTS_ALLOW_INSECURE_GITEA_TLS") == "true" {
		return true
	}
	return false
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	return ""
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// validateAgentConfigs validates individual agent configurations
func validateAgentConfigs(config *types.Config) error {
	agents := map[string]types.AgentConfig{
		"security":        config.Agents.Security,
		"performance":     config.Agents.Performance,
		"const":           config.Agents.Const,
		"documentation":   config.Agents.Documentation,
		"testing":         config.Agents.Testing,
		"architecture":    config.Agents.Architecture,
		"accessibility":   config.Agents.Accessibility,
		"compliance":      config.Agents.Compliance,
		"dependencies":    config.Agents.Dependencies,
		"style":           config.Agents.Style,
		"maintainability": config.Agents.Maintainability,
		"business_logic":  config.Agents.BusinessLogic,
	}

	for name, agentCfg := range agents {
		if agentCfg.Weight < 0.0 {
			return fmt.Errorf("agent %s: weight cannot be negative", name)
		}
		if agentCfg.MaxTokens < 0 {
			return fmt.Errorf("agent %s: max_tokens cannot be negative", name)
		}
		if agentCfg.Temperature < 0.0 || agentCfg.Temperature > 2.0 {
			return fmt.Errorf("agent %s: temperature must be between 0.0 and 2.0", name)
		}
	}

	return nil
}
