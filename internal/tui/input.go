package tui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

// InputModel is a Bubble Tea model for text input.
type InputModel struct {
	input    textinput.Model
	label    string
	done     bool
	quitting bool
}

// NewInput creates a new text input prompt.
func NewInput(label, placeholder string) InputModel {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.Focus()
	ti.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccent))
	ti.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorTextPrimary))

	return InputModel{
		input: ti,
		label: label,
	}
}

// NewPasswordInput creates a new password input (masked).
func NewPasswordInput(label, placeholder string) InputModel {
	m := NewInput(label, placeholder)
	m.input.EchoMode = textinput.EchoPassword
	m.input.EchoCharacter = '•'
	return m
}

func (m InputModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m InputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			m.done = true
			return m, tea.Quit
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m InputModel) View() string {
	if m.done {
		return fmt.Sprintf("  %s %s\n", m.label, StyleAccent.Render(m.input.Value()))
	}
	return fmt.Sprintf("  %s %s\n", m.label, m.input.View())
}

// Value returns the entered text.
func (m InputModel) Value() string {
	return m.input.Value()
}

// WasQuitted returns true if the user pressed Ctrl+C or Esc.
func (m InputModel) WasQuitted() bool {
	return m.quitting
}

// RunInput runs a text input prompt and returns the entered value.
func RunInput(label, placeholder string) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("interactive input requires a terminal")
	}

	model := NewInput(label, placeholder)
	p := tea.NewProgram(model)
	result, err := p.Run()
	if err != nil {
		return "", err
	}

	m := result.(InputModel)
	if m.WasQuitted() {
		return "", fmt.Errorf("cancelled")
	}
	return m.Value(), nil
}
