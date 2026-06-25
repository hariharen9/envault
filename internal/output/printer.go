// Package output provides formatted output helpers for the envault CLI.
package output

import (
	"fmt"
	"os"
	"time"

	"github.com/hariharen9/envault/internal/tui"
)

// Printer handles formatted CLI output with consistent styling.
type Printer struct {
	quiet   bool
	verbose bool
	json    bool
	noColor bool
}

// NewPrinter creates a new output printer.
func NewPrinter(quiet, verbose, jsonMode, noColor bool) *Printer {
	return &Printer{
		quiet:   quiet,
		verbose: verbose,
		json:    jsonMode,
		noColor: noColor,
	}
}

// DefaultPrinter returns a printer with default settings.
func DefaultPrinter() *Printer {
	return &Printer{}
}

// Success prints a success message with ✓ prefix.
func (p *Printer) Success(msg string) {
	if p.quiet {
		return
	}
	fmt.Fprintf(os.Stderr, "  %s %s\n", tui.StyleSuccess.Render(tui.IconSuccess), msg)
}

// Successf prints a formatted success message.
func (p *Printer) Successf(format string, args ...interface{}) {
	p.Success(fmt.Sprintf(format, args...))
}

// Error prints an error message with ✗ prefix.
func (p *Printer) Error(msg string) {
	fmt.Fprintf(os.Stderr, "\n  %s %s\n", tui.StyleError.Render(tui.IconError), tui.StyleError.Render(msg))
}

// Errorf prints a formatted error message.
func (p *Printer) Errorf(format string, args ...interface{}) {
	p.Error(fmt.Sprintf(format, args...))
}

// ErrorWithHelp prints an error with additional help text.
func (p *Printer) ErrorWithHelp(msg string, help string) {
	fmt.Fprintf(os.Stderr, "\n  %s %s\n\n", tui.StyleError.Render(tui.IconError), tui.StyleError.Render(msg))
	fmt.Fprintf(os.Stderr, "  %s\n\n", tui.StyleMuted.Render(help))
}

// Warning prints a warning message with ⚠ prefix.
func (p *Printer) Warning(msg string) {
	if p.quiet {
		return
	}
	fmt.Fprintf(os.Stderr, "  %s %s\n", tui.StyleWarning.Render(tui.IconWarning), tui.StyleWarning.Render(msg))
}

// Warningf prints a formatted warning message.
func (p *Printer) Warningf(format string, args ...interface{}) {
	p.Warning(fmt.Sprintf(format, args...))
}

// Info prints an info message with → prefix.
func (p *Printer) Info(msg string) {
	if p.quiet {
		return
	}
	fmt.Fprintf(os.Stderr, "  %s %s\n", tui.StyleAccent.Render(tui.IconAction), msg)
}

// Infof prints a formatted info message.
func (p *Printer) Infof(format string, args ...interface{}) {
	p.Info(fmt.Sprintf(format, args...))
}

// Print prints a message without prefix.
func (p *Printer) Print(msg string) {
	if p.quiet {
		return
	}
	fmt.Fprintln(os.Stderr, msg)
}

// Printf prints a formatted message.
func (p *Printer) Printf(format string, args ...interface{}) {
	if p.quiet {
		return
	}
	fmt.Fprintf(os.Stderr, format, args...)
}

// Verbose prints a message only in verbose mode.
func (p *Printer) Verbose(msg string) {
	if !p.verbose {
		return
	}
	fmt.Fprintf(os.Stderr, "  %s\n", tui.StyleFaint.Render(msg))
}

// Verbosef prints a formatted verbose message.
func (p *Printer) Verbosef(format string, args ...interface{}) {
	p.Verbose(fmt.Sprintf(format, args...))
}

// Newline prints an empty line.
func (p *Printer) Newline() {
	if p.quiet {
		return
	}
	fmt.Fprintln(os.Stderr)
}

// Heading prints a styled heading.
func (p *Printer) Heading(msg string) {
	if p.quiet {
		return
	}
	fmt.Fprintf(os.Stderr, "\n  %s\n", tui.StyleHeading.Render(msg))
}

// Subheading prints a styled subheading.
func (p *Printer) Subheading(msg string) {
	if p.quiet {
		return
	}
	fmt.Fprintf(os.Stderr, "  %s\n", tui.StyleSubhead.Render(msg))
}

// KeyValue prints a key-value pair.
func (p *Printer) KeyValue(key, value string) {
	if p.quiet {
		return
	}
	fmt.Fprintf(os.Stderr, "  %s  %s\n", tui.StyleMuted.Render(key+":"), value)
}

// Separator prints a horizontal rule.
func (p *Printer) Separator(width int) {
	if p.quiet {
		return
	}
	fmt.Fprintf(os.Stderr, "  %s\n", tui.HorizontalRule(width))
}

// FormatRelativeTime formats a time as a human-readable relative string.
func FormatRelativeTime(t time.Time) string {
	if t.IsZero() {
		return "never"
	}

	d := time.Since(t)

	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		mins := int(d.Minutes())
		if mins == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", mins)
	case d < 24*time.Hour:
		hours := int(d.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	case d < 7*24*time.Hour:
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	case d < 30*24*time.Hour:
		weeks := int(d.Hours() / 24 / 7)
		if weeks == 1 {
			return "1 week ago"
		}
		return fmt.Sprintf("%d weeks ago", weeks)
	default:
		months := int(d.Hours() / 24 / 30)
		if months == 1 {
			return "1 month ago"
		}
		return fmt.Sprintf("%d months ago", months)
	}
}

// FormatDuration formats a duration as a human-readable string.
func FormatDuration(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%dµs", d.Microseconds())
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.1fs", d.Seconds())
}

// IsQuiet returns true if the printer is in quiet mode.
func (p *Printer) IsQuiet() bool {
	return p.quiet
}

// IsJSON returns true if the printer is in JSON mode.
func (p *Printer) IsJSON() bool {
	return p.json
}
