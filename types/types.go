// /thearray/gogents/internal/types/types.go
package types

import "time"

// LLMCheckResult represents the result of an LLM agent check (used by internal/llm)
type LLMCheckResult struct {
	Agent      string   `json:"agent"`
	Verdict    string   `json:"verdict"` // "PASS", "FAIL", "WARNING"
	Rationale  string   `json:"rationale"`
	Confidence float64  `json:"confidence"` // 0.0 - 1.0
	Severity   string   `json:"severity"`   // "LOW", "MEDIUM", "HIGH", "CRITICAL"
	Category   string   `json:"category"`   // "SECURITY", "PERFORMANCE", "QUALITY", etc.
	Details    []string `json:"details"`    // Specific issues found
}

// AgentConfig represents configuration for individual agents
type AgentConfig struct {
	Enabled     bool    `mapstructure:"enabled"`
	Weight      float64 `mapstructure:"weight"`      // Vote weight (default 1.0)
	Required    bool    `mapstructure:"required"`    // Must pass for merge
	MaxTokens   int     `mapstructure:"max_tokens"`  // Override global setting
	Temperature float64 `mapstructure:"temperature"` // Override global setting
}

// ReviewSummary provides an overview of all agent results
type ReviewSummary struct {
	TotalAgents    int     `json:"totalAgents"`
	PassedAgents   int     `json:"passedAgents"`
	FailedAgents   int     `json:"failedAgents"`
	WarningAgents  int     `json:"warningAgents"`
	OverallScore   float64 `json:"overallScore"`   // Weighted score 0.0-1.0
	Recommendation string  `json:"recommendation"` // "MERGE", "REVIEW", "BLOCK"
	CriticalIssues int     `json:"criticalIssues"`
	HighIssues     int     `json:"highIssues"`
}

// GiteaConfig represents Gitea server configuration
type GiteaConfig struct {
	BaseURL       string        `mapstructure:"base_url"`       // e.g., https://git.company.local
	Token         string        `mapstructure:"token"`          // Gitea access token
	Username      string        `mapstructure:"username"`       // Gitea username
	Timeout       time.Duration `mapstructure:"timeout"`        // HTTP timeout
	Insecure      bool          `mapstructure:"insecure"`       // Skip TLS verification
	WebhookSecret string        `mapstructure:"webhook_secret"` // Webhook secret for validation
}

// Config represents application configuration
type Config struct {
	API struct {
		Token       string   `mapstructure:"token"`
		CORSOrigins []string `mapstructure:"cors_origins"`
		BindAddress string   `mapstructure:"bind_address"`
	} `mapstructure:"api"`

	GitHub struct {
		Token string `mapstructure:"token"`
	} `mapstructure:"github"`

	// Gitea configuration for self-hosted Git service
	Gitea GiteaConfig `mapstructure:"gitea"`

	VLLM struct {
		Endpoint    string        `mapstructure:"endpoint"`
		Timeout     time.Duration `mapstructure:"timeout"`
		MaxTokens   int           `mapstructure:"max_tokens"`
		Temperature float64       `mapstructure:"temperature"`
	} `mapstructure:"vllm"`

	// Enhanced LLM configuration (replaces/extends VLLM)
	LLM LLMConfig `mapstructure:"llm"`

	MCP struct {
		ServerURL string        `mapstructure:"server_url"`
		Timeout   time.Duration `mapstructure:"timeout"`
	} `mapstructure:"mcp"`

	Temporal struct {
		Address   string `mapstructure:"address"`
		Namespace string `mapstructure:"namespace"`
		TaskQueue string `mapstructure:"task_queue"`
	} `mapstructure:"temporal"`

	Postgres struct {
		DSN      string `mapstructure:"dsn"`
		MaxConns int32  `mapstructure:"max_conns"`
		MinConns int32  `mapstructure:"min_conns"`
	} `mapstructure:"postgres"`

	// DeepResearch points at the LearningCircuit/local-deep-research
	// instance (typically a LAN host behind Caddy with a self-signed
	// cert, e.g. https://deepresearch.local). The dashboard's
	// /api/v1/system/status uses it for the deepresearch health pill,
	// and /api/v1/research/* proxies through it to avoid CORS + cert
	// prompts in the browser.
	DeepResearch struct {
		URL string `mapstructure:"url"`
	} `mapstructure:"deepresearch"`

	Workflow struct {
		PassThreshold      float64 `mapstructure:"pass_threshold"` // Weighted threshold (default 0.7)
		MergeMethod        string  `mapstructure:"merge_method"`
		RequireAllCritical bool    `mapstructure:"require_all_critical"` // All critical agents must pass
		BlockOnCritical    bool    `mapstructure:"block_on_critical"`    // Block merge if any critical issues
	} `mapstructure:"workflow"`

	Agents struct {
		Security        AgentConfig `mapstructure:"security"`
		Performance     AgentConfig `mapstructure:"performance"`
		Const           AgentConfig `mapstructure:"const"`
		Documentation   AgentConfig `mapstructure:"documentation"`
		Testing         AgentConfig `mapstructure:"testing"`
		Architecture    AgentConfig `mapstructure:"architecture"`
		Accessibility   AgentConfig `mapstructure:"accessibility"`
		Compliance      AgentConfig `mapstructure:"compliance"`
		Dependencies    AgentConfig `mapstructure:"dependencies"`
		Style           AgentConfig `mapstructure:"style"`
		Maintainability AgentConfig `mapstructure:"maintainability"`
		BusinessLogic   AgentConfig `mapstructure:"business_logic"`
	} `mapstructure:"agents"`

	Logging struct {
		Level  string `mapstructure:"level"`
		Format string `mapstructure:"format"`
	} `mapstructure:"logging"`
}

// AgentType represents the different types of review agents
type AgentType string

const (
	AgentSecurity        AgentType = "Security"
	AgentPerformance     AgentType = "Performance"
	AgentConst           AgentType = "Const"
	AgentDocumentation   AgentType = "Documentation"
	AgentTesting         AgentType = "Testing"
	AgentArchitecture    AgentType = "Architecture"
	AgentAccessibility   AgentType = "Accessibility"
	AgentCompliance      AgentType = "Compliance"
	AgentDependencies    AgentType = "Dependencies"
	AgentStyle           AgentType = "Style"
	AgentMaintainability AgentType = "Maintainability"
	AgentBusinessLogic   AgentType = "BusinessLogic"
)

// VerdictType represents possible verdict outcomes
type VerdictType string

const (
	VerdictPass    VerdictType = "PASS"
	VerdictFail    VerdictType = "FAIL"
	VerdictWarning VerdictType = "WARNING"
)

// SeverityLevel represents issue severity levels
type SeverityLevel string

const (
	SeverityLow      SeverityLevel = "LOW"
	SeverityMedium   SeverityLevel = "MEDIUM"
	SeverityHigh     SeverityLevel = "HIGH"
	SeverityCritical SeverityLevel = "CRITICAL"
)

// LLMBackend represents different LLM backend types
type LLMBackend string

const (
	BackendVLLM      LLMBackend = "vllm"
	BackendOpenAI    LLMBackend = "openai"
	BackendAnthropic LLMBackend = "anthropic"
	BackendOllama    LLMBackend = "ollama"
)

// LLMConfig represents configuration for LLM backends
type LLMConfig struct {
	Backend            LLMBackend    `mapstructure:"backend"`
	Endpoint           string        `mapstructure:"endpoint"`
	APIKey             string        `mapstructure:"api_key"`
	ModelName          string        `mapstructure:"model_name"`
	DefaultMaxTokens   int           `mapstructure:"default_max_tokens"`
	DefaultTemperature float64       `mapstructure:"default_temperature"`
	Timeout            time.Duration `mapstructure:"timeout"`
	RetryAttempts      int           `mapstructure:"retry_attempts"`
	UseChatAPI         bool          `mapstructure:"use_chat_api"`
}

// GetDefaultAgentConfig returns default configuration for all agents
func GetDefaultAgentConfig() map[AgentType]AgentConfig {
	return map[AgentType]AgentConfig{
		AgentSecurity: {
			Enabled:     true,
			Weight:      2.0, // Security is critical
			Required:    true,
			MaxTokens:   512,
			Temperature: 0.1,
		},
		AgentPerformance: {
			Enabled:     true,
			Weight:      1.5,
			Required:    false,
			MaxTokens:   512,
			Temperature: 0.1,
		},
		AgentConst: {
			Enabled:     true,
			Weight:      1.0,
			Required:    false,
			MaxTokens:   256,
			Temperature: 0.1,
		},
		AgentDocumentation: {
			Enabled:     true,
			Weight:      1.0,
			Required:    false,
			MaxTokens:   512,
			Temperature: 0.2,
		},
		AgentTesting: {
			Enabled:     true,
			Weight:      1.5,
			Required:    false,
			MaxTokens:   512,
			Temperature: 0.1,
		},
		AgentArchitecture: {
			Enabled:     true,
			Weight:      1.5,
			Required:    false,
			MaxTokens:   768,
			Temperature: 0.2,
		},
		AgentAccessibility: {
			Enabled:     true,
			Weight:      1.0,
			Required:    false,
			MaxTokens:   512,
			Temperature: 0.1,
		},
		AgentCompliance: {
			Enabled:     true,
			Weight:      2.0, // Compliance is critical
			Required:    true,
			MaxTokens:   512,
			Temperature: 0.1,
		},
		AgentDependencies: {
			Enabled:     true,
			Weight:      1.5,
			Required:    false,
			MaxTokens:   512,
			Temperature: 0.1,
		},
		AgentStyle: {
			Enabled:     true,
			Weight:      0.5, // Style is least critical
			Required:    false,
			MaxTokens:   256,
			Temperature: 0.1,
		},
		AgentMaintainability: {
			Enabled:     true,
			Weight:      1.5,
			Required:    false,
			MaxTokens:   512,
			Temperature: 0.2,
		},
		AgentBusinessLogic: {
			Enabled:     true,
			Weight:      2.0, // Business logic correctness is critical
			Required:    true,
			MaxTokens:   768,
			Temperature: 0.1,
		},
	}
}
