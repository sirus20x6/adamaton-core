// Package envutil provides common environment variable helpers.
package envutil

import "os"

// GetEnvOrDefault returns the value of an environment variable or a default.
func GetEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// MaskToken masks a token string for safe logging.
func MaskToken(token string) string {
	if token == "" {
		return "<NOT_SET>"
	}
	if len(token) <= 8 {
		return "<MASKED>"
	}
	return token[:4] + "****" + token[len(token)-4:]
}
