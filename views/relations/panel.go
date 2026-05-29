package relations

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	model "github.com/dariy/anytype-tui/gen/pkg/lib/pb/model"
	"github.com/dariy/anytype-tui/internal/anytype"
	"github.com/dariy/anytype-tui/renderer"
)

var (
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(lipgloss.Color("240")).
			PaddingLeft(1)

	keyStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	valueStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	sepStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

// featured relations shown first, in order.
var featuredKeys = []string{"name", "type", "createdDate", "lastModifiedDate", "creator"}

// Model is a side panel that shows relation key/value pairs for an object.
type Model struct {
	visible bool
	content *anytype.ObjectContent
	width   int
	height  int
}

func New(width, height int) Model {
	return Model{width: width / 3, height: height}
}

func (m Model) IsVisible() bool { return m.visible }

func (m *Model) SetContent(c *anytype.ObjectContent) { m.content = c }

func (m Model) Toggle() Model {
	m.visible = !m.visible
	return m
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width / 3
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "tab" {
			return m.Toggle(), nil
		}
	}
	return m, nil
}

func (m Model) View() string {
	if !m.visible || m.content == nil {
		return ""
	}

	selfDetails := m.content.Details[m.content.RootID]
	links := m.content.RelationLinks

	// Build a format map from relation links.
	formatMap := make(map[string]model.RelationFormat, len(links))
	for _, rl := range links {
		formatMap[rl.Key] = rl.Format
	}

	var rows []string
	shown := map[string]bool{}

	// Featured relations first.
	for _, key := range featuredKeys {
		if selfDetails == nil {
			continue
		}
		v, ok := selfDetails.Fields[key]
		if !ok {
			continue
		}
		format := formatMap[key]
		dict := renderer.BuildSelectDict(m.content.Relations, key)
		val := renderer.FormatRelationValue(v, format, dict, m.content.Details)
		if val == "" {
			continue
		}
		rows = append(rows, keyStyle.Render(key)+": "+valueStyle.Render(val))
		shown[key] = true
	}

	// Separator.
	remaining := countRemaining(links, shown, selfDetails)
	if len(rows) > 0 && remaining > 0 {
		rows = append(rows, sepStyle.Render("---"))
	}

	// Remaining relations.
	for _, rl := range links {
		if shown[rl.Key] || selfDetails == nil {
			continue
		}
		v, ok := selfDetails.Fields[rl.Key]
		if !ok {
			continue
		}
		dict := renderer.BuildSelectDict(m.content.Relations, rl.Key)
		val := renderer.FormatRelationValue(v, rl.Format, dict, m.content.Details)
		if val == "" {
			continue
		}
		rows = append(rows, keyStyle.Render(rl.Key)+": "+valueStyle.Render(val))
	}

	content := strings.Join(rows, "\n")
	w := m.width - 4
	if w < 10 {
		w = 10
	}
	return panelStyle.Width(w).Height(m.height - 2).Render(content)
}

func countRemaining(links []*model.RelationLink, shown map[string]bool, details interface{}) int {
	n := 0
	for _, rl := range links {
		if !shown[rl.Key] {
			n++
		}
	}
	return n
}
