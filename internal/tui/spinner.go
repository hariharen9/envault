package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// SpinnerModel is a Bubble Tea model for an animated spinner.
type SpinnerModel struct {
	spinner spinner.Model
	label   string
	done    bool
	err     error
}

// SpinnerDoneMsg signals that the spinner operation is complete.
type SpinnerDoneMsg struct {
	Err error
}

// NewSpinner creates a new spinner with a label.
func NewSpinner(label string) SpinnerModel {
	s := spinner.New()
	s.Spinner = spinner.Spinner{
		Frames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		FPS:    80000000, // 80ms
	}
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccent))

	return SpinnerModel{
		spinner: s,
		label:   label,
	}
}

func (m SpinnerModel) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m SpinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return m, tea.Quit
		}

	case SpinnerDoneMsg:
		m.done = true
		m.err = msg.Err
		return m, tea.Quit

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m SpinnerModel) View() string {
	if m.done {
		if m.err != nil {
			return fmt.Sprintf("  %s %s\n", StyleError.Render(IconError), m.err.Error())
		}
		return ""
	}
	return fmt.Sprintf("  %s %s\n", m.spinner.View(), StyleMuted.Render(m.label))
}
