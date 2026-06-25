package output

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

// DetectColorSupport checks if the terminal supports colors.
func DetectColorSupport() bool {
	// Check NO_COLOR environment variable (https://no-color.org/)
	if os.Getenv("NO_COLOR") != "" {
		return false
	}

	// Check ENVAULT_NO_COLOR
	if os.Getenv("ENVAULT_NO_COLOR") != "" {
		return false
	}

	// Check if stdout is a terminal
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		return false
	}

	// Check TERM
	if os.Getenv("TERM") == "dumb" {
		return false
	}

	return true
}

// DisableColors disables all lipgloss color output.
func DisableColors() {
	lipgloss.SetColorProfile(0) // No color
}

// EnableColors enables color output based on terminal capability.
func EnableColors() {
	// lipgloss auto-detects, but we can force it
}

// SetupColors configures color output based on settings.
func SetupColors(colorEnabled bool) {
	if !colorEnabled || !DetectColorSupport() {
		DisableColors()
	}
}
