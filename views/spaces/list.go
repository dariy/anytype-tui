package spaces

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dariy/anytype-tui/internal/anytype"
	"github.com/dariy/anytype-tui/internal/msgs"
)

const searchDebounce = 300 * time.Millisecond

// item implements list.Item for a single space.
type item struct {
	id        string
	name      string
	isDeleted bool
}

func (i item) Title() string {
	return strings.ReplaceAll(i.name, "\n", " ")
}
func (i item) Description() string { return "" }
func (i item) FilterValue() string { return i.name }

// spacesLoadedMsg is an internal message carrying loaded spaces.
type spacesLoadedMsg struct {
	query  string
	spaces []anytype.SpaceInfo
	err    error
}

// debounceMsg is sent after the debounce timer fires.
type debounceMsg struct{ query string }

// spaceOpenedMsg is emitted after WorkspaceOpen succeeds.
type spaceOpenedMsg struct {
	spaceID string
	info    *anytype.AccountInfo
	err     error
}

// Model is the space-browser view.
type Model struct {
	list        list.Model
	searchInput textinput.Model
	searching   bool
	client      *anytype.Client
	allSpaces   []anytype.SpaceInfo
	showDeleted bool
	width       int
	height      int
}

func New(client *anytype.Client, width, height int) Model {
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false
	l := list.New(nil, delegate, width, height)
	l.Title = "Spaces"
	l.SetShowHelp(false)

	ti := textinput.New()
	ti.Placeholder = "Search spaces…"
	ti.Prompt = " / "
	ti.Focus()
	ti.Width = max(width-6, 0)

	return Model{
		list:        l,
		searchInput: ti,
		client:      client,
		width:       width,
		height:      height,
	}
}

func (m Model) Init() tea.Cmd {
	return m.loadSpacesCmd("")
}

func (m Model) loadSpacesCmd(query string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		spaces, err := client.GetSpaces(context.Background(), query)
		return spacesLoadedMsg{query: query, spaces: spaces, err: err}
	}
}

func debounceCmd(query string) tea.Cmd {
	return func() tea.Msg {
		time.Sleep(searchDebounce)
		return debounceMsg{query: query}
	}
}

func (m Model) openSpaceCmd(spaceID string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		info, err := client.OpenWorkspace(context.Background(), spaceID)
		return spaceOpenedMsg{spaceID: spaceID, info: info, err: err}
	}
}

func (m Model) updateListItems() Model {
	items := make([]list.Item, 0, len(m.allSpaces))
	for _, s := range m.allSpaces {
		if s.IsDeleted && !m.showDeleted {
			continue
		}
		items = append(items, item{id: s.ID, name: s.Name, isDeleted: s.IsDeleted})
	}
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].(item).name) < strings.ToLower(items[j].(item).name)
	})
	m.list.SetItems(items)
	if len(items) == 0 {
		m.list.Title = "Spaces (none found)"
	} else {
		m.list.Title = "Spaces"
	}
	return m
}

func (m Model) SelectedIdx() int {
	return m.list.Index()
}

func (m Model) IsSearching() bool {
	return m.searching
}

func (m Model) SelectedItem() (id, name string) {
	if sel := m.list.SelectedItem(); sel != nil {
		it := sel.(item)
		return it.id, it.name
	}
	return "", ""
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.list.SetSize(msg.Width, m.listHeight())
		m.searchInput.Width = max(msg.Width-6, 0)
		return m, nil

	case spacesLoadedMsg:
		if msg.err != nil {
			return m, func() tea.Msg { return msgs.ErrorMsg{Err: msg.err} }
		}
		m.allSpaces = msg.spaces
		m = m.updateListItems()
		return m, nil

	case debounceMsg:
		if m.searchInput.Value() == msg.query {
			return m, m.loadSpacesCmd(msg.query)
		}
		return m, nil

	case spaceOpenedMsg:
		if msg.err != nil {
			return m, func() tea.Msg { return msgs.ErrorMsg{Err: msg.err} }
		}
		return m, func() tea.Msg { return msgs.SpaceSelectedMsg{SpaceID: msg.spaceID} }

	case tea.KeyMsg:
		if m.searching {
			switch msg.Type {
			case tea.KeyEsc:
				m.searching = false
				m.searchInput.Blur()
				m.searchInput.SetValue("")
				m.list.SetSize(m.width, m.listHeight())
				return m, m.loadSpacesCmd("")
			case tea.KeyEnter:
				m.searching = false
				m.searchInput.Blur()
				m.list.SetSize(m.width, m.listHeight())
				return m, nil
			default:
				var cmd tea.Cmd
				m.searchInput, cmd = m.searchInput.Update(msg)
				q := m.searchInput.Value()
				return m, tea.Batch(cmd, debounceCmd(q))
			}
		}

		switch msg.String() {
		case "h":
			m.showDeleted = !m.showDeleted
			m = m.updateListItems()
			return m, nil
		case "r", "f5":
			return m, m.loadSpacesCmd(m.searchInput.Value())
		case "/":
			m.searching = true
			m.searchInput.Focus()
			m.list.SetSize(m.width, m.listHeight())
			return m, textinput.Blink
		case "enter":
			if sel := m.list.SelectedItem(); sel != nil {
				it := sel.(item)
				return m, m.openSpaceCmd(it.id)
			}
		case "esc", "backspace":
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m Model) listHeight() int {
	h := m.height
	if m.searching {
		h -= 4
	}
	return h
}

func (m Model) View() string {
	if len(m.list.Items()) == 0 && !m.searching {
		return "Loading spaces…"
	}

	var top string
	if m.searching {
		searchStyle := lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(lipgloss.Color("33")).
			Padding(0, 1)
		top = searchStyle.Render(m.searchInput.View()) + "\n"

		if len(m.list.Items()) == 0 {
			return top + "No results"
		}
	}
	return top + m.list.View()
}
