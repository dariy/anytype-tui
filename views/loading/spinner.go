package loading

import (
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Model is a centered loading spinner with a status line below it.
type Model struct {
	spinner spinner.Model
	status  string
	width   int
	height  int
}

func New() Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	return Model{spinner: s}
}

func (m Model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m Model) WithStatus(text string) Model {
	m.status = text
	return m
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) View() string {
	line := m.spinner.View() + " " + m.status

	if m.width == 0 || m.height == 0 {
		return line
	}

	// Center vertically and horizontally.
	padTop := (m.height - 2) / 2
	if padTop < 0 {
		padTop = 0
	}
	centered := lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(line)
	return strings.Repeat("\n", padTop) + centered
}
