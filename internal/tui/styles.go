// Package tui provides Bubble Tea / Lipgloss TUI components for envault.
// All interactive elements use a consistent design system: dark-first,
// developer-native, with intentional color choices.
package tui

import "github.com/charmbracelet/lipgloss"

// Color palette — from the spec's TUI Design System (Section 9)
const (
	// Base
	ColorBackground = "#0D1117"
	ColorSurface    = "#161B22"
	ColorBorder     = "#30363D"

	// Text
	ColorTextPrimary = "#E6EDF3"
	ColorTextMuted   = "#8B949E"
	ColorTextFaint   = "#484F58"

	// Accent
	ColorAccent       = "#58A6FF"
	ColorAccentGreen  = "#3FB950"
	ColorAccentYellow = "#D29922"
	ColorAccentRed    = "#F85149"

	// Special
	ColorSecret = "#6E40C9"
	ColorEnv    = "#39D353"
)

// Styles — reusable Lipgloss styles
var (
	// Text styles
	StyleBold    = lipgloss.NewStyle().Bold(true)
	StyleItalic  = lipgloss.NewStyle().Italic(true)
	StyleFaint   = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorTextFaint))
	StyleMuted   = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorTextMuted))
	StylePrimary = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorTextPrimary))

	// Accent styles
	StyleAccent  = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccent)).Bold(true)
	StyleSuccess = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccentGreen))
	StyleWarning = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccentYellow))
	StyleError   = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccentRed))
	StyleSecret  = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSecret))
	StyleEnv     = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorEnv)).Bold(true)

	// Display styles
	StyleHeading   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorAccent))
	StyleSubhead   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorTextPrimary))
	StyleCode      = lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color(ColorAccentGreen))
	StyleKeyName   = lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color(ColorAccentGreen))
	StyleFileName  = lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color(ColorAccentGreen))
	StyleTimestamp = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorTextFaint))

	// Interactive
	StyleSelected   = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccent)).Bold(true)
	StyleUnselected = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorTextMuted))
	StyleCursor     = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccent)).Bold(true)

	// Layout
	StyleIndent = lipgloss.NewStyle().PaddingLeft(2)
	StyleBox    = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(ColorBorder)).
			Padding(0, 1)

	// Diff styles
	StyleDiffAdded   = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccentGreen))
	StyleDiffRemoved = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccentRed))
	StyleDiffChanged = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccentYellow))
)

// Icons — Unicode iconography (no special font needed)
const (
	IconSuccess    = "✓"
	IconError      = "✗"
	IconWarning    = "⚠"
	IconPush       = "↑"
	IconPull       = "↓"
	IconAction     = "→"
	IconVault      = "◈"
	IconSeparator  = "·"
	IconHRule      = "─"
	IconVRule      = "│"
	IconCursor     = "❯"
	IconTreeBranch = "├──"
	IconTreeLast   = "└──"
)

// Banner returns the envault ASCII art banner.
func Banner() string {
	banner := `
  ███████╗███╗  ██╗██╗   ██╗ █████╗ ██╗   ██╗██╗  ████████╗
  ██╔════╝████╗ ██║██║   ██║██╔══██╗██║   ██║██║  ╚══██╔══╝
  █████╗  ██╔██╗██║╚██╗ ██╔╝███████║██║   ██║██║     ██║
  ██╔══╝  ██║╚████║ ╚████╔╝ ██╔══██║██║   ██║██║     ██║
  ███████╗██║ ╚███║  ╚██╔╝  ██║  ██║╚██████╔╝███████╗██║
  ╚══════╝╚═╝  ╚══╝   ╚═╝   ╚═╝  ╚═╝ ╚═════╝ ╚══════╝╚═╝`

	return StyleAccent.Render(banner)
}

// Tagline returns the envault tagline.
func Tagline() string {
	return StyleMuted.Render("  Your secrets. Every project. One command.")
}

// HorizontalRule returns a horizontal rule of the given width.
func HorizontalRule(width int) string {
	rule := ""
	for i := 0; i < width; i++ {
		rule += IconHRule
	}
	return StyleFaint.Render(rule)
}
