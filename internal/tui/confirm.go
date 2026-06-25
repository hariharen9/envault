package tui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"
)

// ConfirmModel is a Bubble Tea model for Y/n confirmation prompts.
type ConfirmModel struct {
	prompt   string
	value    bool
	decided  bool
	quitting bool
}

// NewConfirm creates a new confirmation prompt.
// defaultYes determines if the default (Enter) is Yes or No.
func NewConfirm(prompt string, defaultYes bool) ConfirmModel {
	return ConfirmModel{
		prompt: prompt,
		value:  defaultYes,
	}
}

func (m ConfirmModel) Init() tea.Cmd {
	return nil
}

func (m ConfirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "y", "Y":
			m.value = true
			m.decided = true
			return m, tea.Quit
		case "n", "N":
			m.value = false
			m.decided = true
			return m, tea.Quit
		case "enter":
			m.decided = true
			return m, tea.Quit
		case "ctrl+c", "esc":
			m.value = false
			m.decided = true
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m ConfirmModel) View() string {
	if m.decided {
		if m.value {
			return fmt.Sprintf("  %s %s\n", m.prompt, StyleSuccess.Render("Yes"))
		}
		return fmt.Sprintf("  %s %s\n", m.prompt, StyleError.Render("No"))
	}

	hint := "[Y/n]"
	if !m.value {
		hint = "[y/N]"
	}
	return fmt.Sprintf("  %s %s ", m.prompt, StyleMuted.Render(hint))
}

// Confirmed returns true if the user confirmed.
func (m ConfirmModel) Confirmed() bool {
	return m.decided && m.value
}

// WasQuitted returns true if the user used Ctrl+C or Esc.
func (m ConfirmModel) WasQuitted() bool {
	return m.quitting
}

// RunConfirm runs a confirmation prompt and returns the result.
func RunConfirm(prompt string, defaultYes bool) (bool, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return defaultYes, nil
	}

	model := NewConfirm(prompt, defaultYes)
	p := tea.NewProgram(model)
	result, err := p.Run()
	if err != nil {
		return false, err
	}

	m := result.(ConfirmModel)
	return m.Confirmed(), nil
}

// RunConfirmDangerous runs a confirmation prompt that requires typing a specific word.
func RunConfirmDangerous(prompt, requiredWord string) (bool, error) {
	fmt.Fprintf(os.Stderr, "  %s\n", StyleWarning.Render(prompt))
	fmt.Fprintf(os.Stderr, "  Type %s to confirm: ", StyleError.Render(requiredWord))

	var input string
	fmt.Fscanln(os.Stdin, &input)
	return strings.TrimSpace(input) == requiredWord, nil
}
