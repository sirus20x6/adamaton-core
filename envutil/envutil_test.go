package envutil

import (
	"testing"
)

func TestGetEnvOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		setValue      string
		setEnv       bool
		defaultValue string
		expected     string
	}{
		{
			name:         "returns env value when set",
			key:          "TEST_ENVUTIL_VAR",
			setValue:      "custom-value",
			setEnv:       true,
			defaultValue: "default-value",
			expected:     "custom-value",
		},
		{
			name:         "returns default when not set",
			key:          "TEST_ENVUTIL_MISSING",
			setEnv:       false,
			defaultValue: "default-value",
			expected:     "default-value",
		},
		{
			name:         "returns default when set to empty",
			key:          "TEST_ENVUTIL_EMPTY",
			setValue:      "",
			setEnv:       true,
			defaultValue: "default-value",
			expected:     "default-value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setEnv {
				t.Setenv(tt.key, tt.setValue)
			}

			result := GetEnvOrDefault(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("GetEnvOrDefault(%q, %q) = %q, want %q", tt.key, tt.defaultValue, result, tt.expected)
			}
		})
	}
}

func TestMaskToken(t *testing.T) {
	tests := []struct {
		name     string
		token    string
		expected string
	}{
		{
			name:     "empty token",
			token:    "",
			expected: "<NOT_SET>",
		},
		{
			name:     "short token (8 chars)",
			token:    "12345678",
			expected: "<MASKED>",
		},
		{
			name:     "short token (4 chars)",
			token:    "abcd",
			expected: "<MASKED>",
		},
		{
			name:     "normal token",
			token:    "ghp_1234567890abcdef",
			expected: "ghp_****cdef",
		},
		{
			name:     "exactly 9 chars",
			token:    "123456789",
			expected: "1234****6789",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaskToken(tt.token)
			if result != tt.expected {
				t.Errorf("MaskToken(%q) = %q, want %q", tt.token, result, tt.expected)
			}
		})
	}
}
