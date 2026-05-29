package status

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

// Level categorizes a status message by severity.
type Level int

const (
	Info  Level = iota
	Warn
	Error
)

// Msg carries a text update to display in the status bar.
type Msg struct {
	Text  string
	Level Level
}

// TickMsg triggers the auto-clear check.
type TickMsg struct{ Time time.Time }

// Model is a 1-line status bar. Text auto-clears after 3 seconds of inactivity.
type Model struct {
	text        string
	level       Level
	lastMsgTime time.Time
	context     string // left side: space name or other context
	hint        string // right side: key hint
	width       int
}

func New() Model { return Model{} }

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil

	case Msg:
		m.text = msg.Text
		m.level = msg.Level
		m.lastMsgTime = time.Now()
		return m, nil

	case TickMsg:
		if m.text != "" && time.Since(m.lastMsgTime) > 3*time.Second {
			m.text = ""
			m.level = Info
		}
		return m, nil
	}
	return m, nil
}

func (m *Model) SetContext(ctx string) { m.context = ctx }
func (m *Model) SetHint(hint string)   { m.hint = hint }

func (m Model) View() string {
	bg := lipgloss.Color("236")
	fg := lipgloss.Color("252")

	switch m.level {
	case Error:
		bg = lipgloss.Color("1")
		fg = lipgloss.Color("15")
	case Warn:
		bg = lipgloss.Color("3")
		fg = lipgloss.Color("0")
	}

	style := lipgloss.NewStyle().Background(bg).Foreground(fg).Padding(0, 1)

	text := strings.ReplaceAll(m.text, "\n", " ")

	if m.width > 0 {
		leftWidth := runewidth.StringWidth(m.context)
		rightWidth := runewidth.StringWidth(m.hint)
		midWidth := m.width - leftWidth - rightWidth - 4
		if midWidth < 0 {
			midWidth = 0
		}
		mid := runewidth.Truncate(text, midWidth, "...")

		row := lipgloss.JoinHorizontal(
			lipgloss.Left,
			lipgloss.NewStyle().Background(bg).Foreground(fg).Padding(0, 1).Width(leftWidth+2).Render(m.context),
			lipgloss.NewStyle().Background(bg).Foreground(fg).Width(midWidth).Align(lipgloss.Center).Render(mid),
			lipgloss.NewStyle().Background(bg).Foreground(fg).Padding(0, 1).Width(rightWidth+2).Align(lipgloss.Right).Render(m.hint),
		)
		return row
	}

	return style.Render(m.text)
}
