// /thearray/gogents/internal/types/types_test.go
package types

import (
	"testing"
)

func TestReviewSummary(t *testing.T) {
	summary := ReviewSummary{
		TotalAgents:    12,
		PassedAgents:   8,
		FailedAgents:   3,
		WarningAgents:  1,
		OverallScore:   0.75,
		Recommendation: "MERGE",
		CriticalIssues: 0,
		HighIssues:     1,
	}

	if summary.TotalAgents != 12 {
		t.Errorf("Expected TotalAgents to be 12, got %d", summary.TotalAgents)
	}

	if summary.PassedAgents != 8 {
		t.Errorf("Expected PassedAgents to be 8, got %d", summary.PassedAgents)
	}

	if summary.OverallScore != 0.75 {
		t.Errorf("Expected OverallScore to be 0.75, got %f", summary.OverallScore)
	}

	if summary.Recommendation != "MERGE" {
		t.Errorf("Expected Recommendation to be 'MERGE', got %s", summary.Recommendation)
	}

	// Verify totals add up
	total := summary.PassedAgents + summary.FailedAgents + summary.WarningAgents
	if total != summary.TotalAgents {
		t.Errorf("Agent counts don't add up: %d + %d + %d != %d",
			summary.PassedAgents, summary.FailedAgents, summary.WarningAgents, summary.TotalAgents)
	}
}

func TestAgentTypes(t *testing.T) {
	// Test that all agent type constants are properly defined
	agentTypes := []AgentType{
		AgentSecurity, AgentPerformance, AgentConst, AgentDocumentation,
		AgentTesting, AgentArchitecture, AgentAccessibility, AgentCompliance,
		AgentDependencies, AgentStyle, AgentMaintainability, AgentBusinessLogic,
	}

	for _, agentType := range agentTypes {
		if string(agentType) == "" {
			t.Errorf("Agent type is empty: %s", agentType)
		}
	}
}

func TestVerdictTypes(t *testing.T) {
	verdicts := []VerdictType{VerdictPass, VerdictFail, VerdictWarning}
	expectedValues := []string{"PASS", "FAIL", "WARNING"}

	for i, verdict := range verdicts {
		if string(verdict) != expectedValues[i] {
			t.Errorf("Expected verdict %s, got %s", expectedValues[i], string(verdict))
		}
	}
}

func TestSeverityLevels(t *testing.T) {
	severities := []SeverityLevel{SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical}
	expectedValues := []string{"LOW", "MEDIUM", "HIGH", "CRITICAL"}

	for i, severity := range severities {
		if string(severity) != expectedValues[i] {
			t.Errorf("Expected severity %s, got %s", expectedValues[i], string(severity))
		}
	}
}

func TestLLMCheckResult(t *testing.T) {
	result := LLMCheckResult{
		Agent:      "Security",
		Verdict:    string(VerdictFail),
		Rationale:  "SQL injection vulnerability found",
		Confidence: 0.9,
		Severity:   string(SeverityHigh),
		Category:   "SECURITY",
		Details:    []string{"Unsanitized input in database query"},
	}

	if result.Agent != "Security" {
		t.Errorf("Expected Agent to be 'Security', got %s", result.Agent)
	}

	if result.Confidence != 0.9 {
		t.Errorf("Expected Confidence to be 0.9, got %f", result.Confidence)
	}

	if len(result.Details) != 1 {
		t.Errorf("Expected 1 detail, got %d", len(result.Details))
	}
}

func TestGiteaConfig(t *testing.T) {
	cfg := GiteaConfig{
		BaseURL:       "https://git.example.com",
		Token:         "test-token",
		Username:      "testuser",
		Insecure:      false,
		WebhookSecret: "secret",
	}

	if cfg.BaseURL != "https://git.example.com" {
		t.Errorf("Expected BaseURL 'https://git.example.com', got %s", cfg.BaseURL)
	}

	if cfg.Token != "test-token" {
		t.Errorf("Expected Token 'test-token', got %s", cfg.Token)
	}
}

// Benchmark tests for performance-critical functions
func BenchmarkLLMCheckResultCreation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = LLMCheckResult{
			Agent:      "Security",
			Verdict:    string(VerdictPass),
			Rationale:  "No issues found",
			Confidence: 0.95,
			Severity:   string(SeverityLow),
			Category:   "SECURITY",
			Details:    []string{"Input validation correct", "No injection vectors"},
		}
	}
}
