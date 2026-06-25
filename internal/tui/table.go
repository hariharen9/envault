package tui

import (
	"fmt"
	"strings"
)

// Column defines a table column.
type Column struct {
	Title string
	Width int
}

// Table renders a formatted table in the terminal.
type Table struct {
	columns []Column
	rows    [][]string
}

// NewTable creates a new table with the given columns.
func NewTable(columns []Column) *Table {
	return &Table{
		columns: columns,
		rows:    [][]string{},
	}
}

// AddRow adds a row to the table.
func (t *Table) AddRow(values ...string) {
	t.rows = append(t.rows, values)
}

// Render renders the table as a string.
func (t *Table) Render() string {
	var b strings.Builder

	// Calculate column widths
	widths := make([]int, len(t.columns))
	for i, col := range t.columns {
		widths[i] = col.Width
		if widths[i] == 0 {
			widths[i] = len(col.Title)
		}
	}

	// Adjust widths based on content
	for _, row := range t.rows {
		for i, cell := range row {
			if i < len(widths) {
				// Strip ANSI codes for width calculation
				plainLen := plainLength(cell)
				if plainLen > widths[i] {
					widths[i] = plainLen
				}
			}
		}
	}

	// Render header
	header := "  "
	for i, col := range t.columns {
		header += StyleMuted.Render(padRight(col.Title, widths[i])) + "  "
		_ = i
	}
	b.WriteString(header + "\n")

	// Render separator
	sep := "  "
	totalWidth := 0
	for _, w := range widths {
		totalWidth += w + 2
	}
	sep += HorizontalRule(totalWidth)
	b.WriteString(sep + "\n")

	// Render rows
	for _, row := range t.rows {
		line := "  "
		for i, cell := range row {
			if i < len(widths) {
				plainLen := plainLength(cell)
				padding := widths[i] - plainLen
				if padding < 0 {
					padding = 0
				}
				line += cell + strings.Repeat(" ", padding) + "  "
			}
		}
		b.WriteString(line + "\n")
	}

	return b.String()
}

// padRight pads a string with spaces to the right.
func padRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

// plainLength returns the visible length of a string, stripping ANSI codes.
func plainLength(s string) int {
	inEscape := false
	length := 0
	for _, r := range s {
		if r == '\x1b' {
			inEscape = true
			continue
		}
		if inEscape {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}
		length++
	}
	return length
}

// SimpleTable renders a quick key-value table.
func SimpleTable(rows [][]string) string {
	if len(rows) == 0 {
		return ""
	}

	// Find max key width
	maxWidth := 0
	for _, row := range rows {
		if len(row) > 0 && len(row[0]) > maxWidth {
			maxWidth = len(row[0])
		}
	}

	var b strings.Builder
	for _, row := range rows {
		if len(row) >= 2 {
			key := padRight(row[0], maxWidth)
			b.WriteString(fmt.Sprintf("  %s  %s\n", StyleMuted.Render(key), row[1]))
		}
	}
	return b.String()
}
