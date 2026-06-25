package env

import "strings"

// RedactValue replaces the value with dots for display, preserving length hint.
func RedactValue(value string) string {
	if value == "" {
		return "(empty)"
	}
	if len(value) <= 4 {
		return "••••••"
	}
	return "••••••"
}

// RedactValuePartial shows the first few characters and redacts the rest.
func RedactValuePartial(value string) string {
	if value == "" {
		return "(empty)"
	}
	if len(value) <= 6 {
		return "••••••"
	}
	return value[:3] + strings.Repeat("•", 6)
}

// ShouldRedact determines if a key's value should be redacted by default.
// Keys containing these substrings are always redacted.
func ShouldRedact(key string) bool {
	key = strings.ToUpper(key)
	sensitivePatterns := []string{
		"KEY", "SECRET", "PASSWORD", "TOKEN", "AUTH",
		"CREDENTIAL", "PRIVATE", "API_KEY", "APIKEY",
		"ACCESS_KEY", "PASSPHRASE", "SIGNING",
	}
	for _, pattern := range sensitivePatterns {
		if strings.Contains(key, pattern) {
			return true
		}
	}
	return false
}
