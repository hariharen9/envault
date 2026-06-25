package tui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"
)

// SelectItem represents an item in a selection list.
type SelectItem struct {
	Label       string
	Description string
	Value       string
}

// SelectModel is a Bubble Tea model for arrow-key selection lists.
type SelectModel struct {
	title    string
	items    []SelectItem
	cursor   int
	selected int
	done     bool
	quitting bool
}

// NewSelect creates a new selection list.
func NewSelect(title string, items []SelectItem) SelectModel {
	return SelectModel{
		title:    title,
		items:    items,
		cursor:   0,
		selected: -1,
	}
}

func (m SelectModel) Init() tea.Cmd {
	return nil
}

func (m SelectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "enter":
			m.selected = m.cursor
			m.done = true
			return m, tea.Quit
		case "ctrl+c", "esc", "q":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m SelectModel) View() string {
	if m.done {
		item := m.items[m.selected]
		return fmt.Sprintf("  %s %s\n", m.title, StyleAccent.Render(item.Label))
	}

	var b strings.Builder
	if m.title != "" {
		b.WriteString(fmt.Sprintf("  %s\n", m.title))
	}

	for i, item := range m.items {
		cursor := "  "
		style := StyleUnselected
		if i == m.cursor {
			cursor = StyleCursor.Render("  " + IconCursor + " ")
			style = StyleSelected
		} else {
			cursor = "    "
		}

		label := style.Render(item.Label)
		if item.Description != "" {
			desc := StyleMuted.Render(" — " + item.Description)
			b.WriteString(fmt.Sprintf("%s%s%s\n", cursor, label, desc))
		} else {
			b.WriteString(fmt.Sprintf("%s%s\n", cursor, label))
		}
	}

	b.WriteString(StyleFaint.Render("\n  (Use ↑/↓ arrows, Enter to select, Esc to cancel)\n"))
	return b.String()
}

// SelectedItem returns the selected item, or nil if cancelled.
func (m SelectModel) SelectedItem() *SelectItem {
	if m.selected < 0 || m.selected >= len(m.items) || m.quitting {
		return nil
	}
	return &m.items[m.selected]
}

// SelectedIndex returns the selected index, or -1 if cancelled.
func (m SelectModel) SelectedIndex() int {
	if m.quitting {
		return -1
	}
	return m.selected
}

// RunSelect runs a selection prompt and returns the selected item.
func RunSelect(title string, items []SelectItem) (*SelectItem, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, fmt.Errorf("interactive selection requires a terminal")
	}

	model := NewSelect(title, items)
	p := tea.NewProgram(model)
	result, err := p.Run()
	if err != nil {
		return nil, err
	}

	m := result.(SelectModel)
	return m.SelectedItem(), nil
}
