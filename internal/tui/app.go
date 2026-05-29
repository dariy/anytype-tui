package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"github.com/dariy/anytype-tui/internal/anytype"
	"github.com/dariy/anytype-tui/internal/config"
	authview "github.com/dariy/anytype-tui/views/auth"
	loadingview "github.com/dariy/anytype-tui/views/loading"
	objectsview "github.com/dariy/anytype-tui/views/objects"
	spacesview "github.com/dariy/anytype-tui/views/spaces"
	statusbar "github.com/dariy/anytype-tui/views/status"
)

// ViewState tracks which screen is active.
type ViewState int

const (
	ViewLoading ViewState = iota
	ViewAuth              // waiting for mnemonic input
	ViewMain              // miller column view
)

type Pane int

const (
	PaneSpaces Pane = iota
	PaneObjects
	PaneDetails
)

// AppModel is the root Bubble Tea model. It owns the ViewState machine and
// delegates rendering and input to whichever sub-model is active.
type AppModel struct {
	state       ViewState
	activePane  Pane
	showSpaces  bool
	client      *anytype.Client
	addr        string
	daemonPath  string
	phrase      string // non-empty: skip interactive mnemonic prompt
	activeSpace string
	width       int
	height      int

	prevSpaceIdx  int
	prevObjectIdx int

	loading   loadingview.Model
	statusBar statusbar.Model
	help      help.Model
	showHelp  bool

	// sub-models
	authChallenge tea.Model
	spaceList     spacesview.Model
	objectLists   []objectsview.Model
	objectDetail  objectsview.DetailModel
}

// clientReadyMsg carries the gRPC client after a successful dial.
type clientReadyMsg struct{ client *anytype.Client }

// NewAppModel returns an AppModel wired to addr with an optional daemon binary override.
// phrase, if non-empty, is used directly for mnemonic auth instead of prompting.
func NewAppModel(addr, daemonPath, phrase string) AppModel {
	return AppModel{
		state:         ViewLoading,
		showSpaces:    true,
		activePane:    PaneSpaces,
		prevSpaceIdx:  -1,
		prevObjectIdx: -1,
		addr:          addr,
		daemonPath:    daemonPath,
		phrase:        phrase,
		loading:       loadingview.New(),
		statusBar:     statusbar.New(),
		help:          help.New(),
		objectLists:   make([]objectsview.Model, 0),
	}
}

func (m AppModel) Init() tea.Cmd {
	return tea.Batch(m.loading.Init(), m.probeDaemonCmd())
}

func (m AppModel) probeDaemonCmd() tea.Cmd {
	addr, binPath := m.addr, m.daemonPath
	return func() tea.Msg {
		grpcAddr, err := anytype.EnsureRunning(context.Background(), addr, binPath, nil)
		if err != nil {
			return DaemonFailedMsg{Err: err}
		}
		return DaemonReadyMsg{Addr: grpcAddr}
	}
}

func (m AppModel) connectClientCmd() tea.Cmd {
	addr := m.addr
	return func() tea.Msg {
		client, err := anytype.New(addr)
		if err != nil {
			return DaemonFailedMsg{Err: fmt.Errorf("connect gRPC: %w", err)}
		}
		return clientReadyMsg{client: client}
	}
}

func (m AppModel) authCmd() tea.Cmd {
	client, phrase := m.client, m.phrase
	return func() tea.Msg {
		// Try stored appKey first (Path B).
		cfg, _ := config.Load()
		if cfg.AppKey != "" {
			if err := client.ReconnectWithAppKey(context.Background(), cfg.AppKey); err == nil {
				return AuthSuccessMsg{}
			}
		}
		// Fall back to mnemonic from --phrase flag (Path A, no prompt).
		if phrase != "" {
			if err := client.RecoverWithMnemonic(context.Background(), phrase); err != nil {
				return AuthFailedMsg{Err: err}
			}
			return AuthSuccessMsg{}
		}
		return AuthFailedMsg{Err: fmt.Errorf("no saved session; authentication required")}
	}
}

func (m AppModel) propagateWindowSize(msg tea.WindowSizeMsg) (AppModel, []tea.Cmd) {
	var cmds []tea.Cmd

	updated, cmd := m.loading.Update(msg)
	m.loading = updated.(loadingview.Model)
	cmds = append(cmds, cmd)

	updated2, cmd := m.statusBar.Update(msg)
	m.statusBar = updated2.(statusbar.Model)
	cmds = append(cmds, cmd)

	if m.authChallenge != nil {
		u, c := m.authChallenge.Update(msg)
		m.authChallenge = u
		cmds = append(cmds, c)
	}

	if m.state == ViewMain {
		sw, ow, dw := m.paneWidths()
		bh := m.bodyHeight()

		u, c := m.spaceList.Update(tea.WindowSizeMsg{Width: max(sw-1, 0), Height: bh})
		m.spaceList = u.(spacesview.Model)
		cmds = append(cmds, c)

		for i := range m.objectLists {
			width := ow
			if i < len(m.objectLists)-1 {
				width = sw
			}
			u2, c2 := m.objectLists[i].Update(tea.WindowSizeMsg{Width: max(width-1, 0), Height: bh})
			m.objectLists[i] = u2.(objectsview.Model)
			cmds = append(cmds, c2)
		}

		u3, c3 := m.objectDetail.Update(tea.WindowSizeMsg{Width: max(dw-1, 0), Height: bh})
		m.objectDetail = u3.(objectsview.DetailModel)
		cmds = append(cmds, c3)
	}

	return m, cmds
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.Width = msg.Width
		updated, cmds := m.propagateWindowSize(msg)
		return updated, tea.Batch(cmds...)

	case tea.KeyMsg:
		// ctrl+c always quits regardless of state.
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		if m.state == ViewMain {
			// If we're in an input mode (like searching in object list), skip global navigation keys
			isSearching := m.spaceList.IsSearching()
			if !isSearching && len(m.objectLists) > 0 {
				isSearching = m.objectLists[len(m.objectLists)-1].IsSearching()
			}

			if isSearching {
				goto delegate
			}

			switch msg.String() {
			case "s":
				m.showSpaces = !m.showSpaces
				// Recalculate widths
				sw, ow, dw := m.paneWidths()
				u, _ := m.spaceList.Update(tea.WindowSizeMsg{Width: sw, Height: m.bodyHeight()})
				m.spaceList = u.(spacesview.Model)

				bh := m.bodyHeight()
				for i := range m.objectLists {
					width := ow
					if i < len(m.objectLists)-1 {
						width = sw
					}
					u2, _ := m.objectLists[i].Update(tea.WindowSizeMsg{Width: max(width-1, 0), Height: bh})
					m.objectLists[i] = u2.(objectsview.Model)
				}

				u3, _ := m.objectDetail.Update(tea.WindowSizeMsg{Width: dw, Height: m.bodyHeight()})
				m.objectDetail = u3.(objectsview.DetailModel)
				return m, nil
			case "l", "right":
				if m.activePane == PaneSpaces {
					m.activePane = PaneObjects
					return m, nil
				}
			case "h", "left":
				if m.activePane == PaneDetails {
					m.activePane = PaneObjects
					return m, nil
				}
			}
		}

	delegate:
		// When searching, we want to block most global keys (like 'q' to quit)
		// so the user can type freely. ctrl+c is already handled above.
		isSearching := false
		if m.state == ViewMain {
			isSearching = m.spaceList.IsSearching()
			if !isSearching && len(m.objectLists) > 0 {
				isSearching = m.objectLists[len(m.objectLists)-1].IsSearching()
			}
		}

		switch {
		case key.Matches(msg, GlobalKeys.Quit):
			if m.state != ViewAuth && !isSearching {
				return m, tea.Quit
			}
		case key.Matches(msg, GlobalKeys.Help):
			if !isSearching {
				m.showHelp = !m.showHelp
				return m, nil
			}
		}

	case spinner.TickMsg:
		updated, cmd := m.loading.Update(msg)
		m.loading = updated.(loadingview.Model)
		return m, cmd

	case TickMsg:
		updated, cmd := m.statusBar.Update(statusbar.TickMsg{Time: msg.Time})
		m.statusBar = updated.(statusbar.Model)
		return m, cmd

	case StatusMsg:
		updated, cmd := m.statusBar.Update(statusbar.Msg{Text: msg.Text, Level: statusbar.Level(msg.Level)})
		m.statusBar = updated.(statusbar.Model)
		return m, cmd

	case anytype.StatusMsg:
		updated, cmd := m.statusBar.Update(statusbar.Msg{Text: msg.Text, Level: statusbar.Info})
		m.statusBar = updated.(statusbar.Model)
		return m, cmd

	case DaemonReadyMsg:
		m.addr = msg.Addr
		m.loading = m.loading.WithStatus("Connecting…")
		return m, m.connectClientCmd()

	case DaemonFailedMsg:
		updated, cmd := m.statusBar.Update(statusbar.Msg{Text: "daemon: " + msg.Err.Error(), Level: statusbar.Error})
		m.statusBar = updated.(statusbar.Model)
		return m, cmd

	case clientReadyMsg:
		m.client = msg.client
		m.loading = m.loading.WithStatus("Authenticating…")
		return m, m.authCmd()

	case AuthSuccessMsg:
		m.state = ViewMain
		m.activePane = PaneSpaces
		m.showSpaces = true
		sw, ow, dw := m.paneWidths()
		sl := spacesview.New(m.client, max(sw-1, 0), m.bodyHeight())
		m.spaceList = sl
		ol := objectsview.New(m.client, "", "", max(ow-1, 0), m.bodyHeight())
		m.objectLists = []objectsview.Model{ol}
		dv := objectsview.NewDetail(m.client, "", max(dw-1, 0), m.bodyHeight())
		m.objectDetail = dv
		return m, sl.Init()

	case AuthFailedMsg:
		m.state = ViewAuth
		updated, cmd := m.statusBar.Update(statusbar.Msg{Text: msg.Err.Error(), Level: statusbar.Warn})
		m.statusBar = updated.(statusbar.Model)
		client := m.client
		solve := func(mnemonic string) error {
			return client.RecoverWithMnemonic(context.Background(), mnemonic)
		}
		cm := authview.NewMnemonicModel(solve)
		m.authChallenge = cm
		return m, tea.Batch(cmd, cm.Init())

	case authview.SolvedMsg:
		if msg.Err == nil {
			return m, func() tea.Msg { return AuthSuccessMsg{} }
		}
		return m.delegateToActive(msg)

	case SpacesLoadedMsg:
		// Logic handled in spaceList.Update
		return m.delegateToActive(msg)

	case SpaceSelectedMsg:
		m.activeSpace = msg.SpaceID
		m.showSpaces = true
		_, ow, _ := m.paneWidths()
		ol := objectsview.New(m.client, msg.SpaceID, "", max(ow-1, 0), m.bodyHeight())
		m.objectLists = []objectsview.Model{ol}
		m.activePane = PaneObjects
		return m, ol.Init()

	case ObjectsLoadedMsg:
		return m.delegateToActive(msg)

	case FolderOpenedMsg:
		m.showSpaces = false
		_, ow, _ := m.paneWidths()
		ol := objectsview.New(m.client, m.activeSpace, msg.Filter, max(ow-1, 0), m.bodyHeight())
		m.objectLists = append(m.objectLists, ol)
		m.activePane = PaneObjects
		return m, ol.Init()

	case ObjectOpenedMsg:
		_, _, dw := m.paneWidths()
		dv := objectsview.NewDetail(m.client, m.activeSpace, max(dw-1, 0), m.bodyHeight())
		m.objectDetail = dv
		m.activePane = PaneDetails
		return m, dv.LoadCmd(msg.ObjectID)

	case BackMsg:
		switch m.activePane {
		case PaneDetails:
			m.activePane = PaneObjects
		case PaneObjects:
			if len(m.objectLists) > 1 {
				m.objectLists = m.objectLists[:len(m.objectLists)-1]
				if len(m.objectLists) == 1 {
					m.showSpaces = true
				}
			} else {
				m.activePane = PaneSpaces
			}
		case PaneSpaces:
			// already at root
		}
		return m, nil

	case ErrorMsg:
		updated, cmd := m.statusBar.Update(statusbar.Msg{Text: msg.Err.Error(), Level: statusbar.Error})
		m.statusBar = updated.(statusbar.Model)
		return m, cmd
	}

	updated, cmd := m.delegateToActive(msg)
	m = updated.(AppModel)

	if m.state == ViewMain {
		// Detect selection changes and trigger Miller Column updates
		currSpaceIdx := m.spaceList.SelectedIdx()
		if currSpaceIdx != m.prevSpaceIdx {
			m.prevSpaceIdx = currSpaceIdx
			m.prevObjectIdx = -1 // reset object selection on space change
			id, _ := m.spaceList.SelectedItem()
			if id != "" && id != m.activeSpace {
				m.activeSpace = id
				// Trigger object list load
				_, ow, _ := m.paneWidths()
				ol := objectsview.New(m.client, id, "", max(ow-1, 0), m.bodyHeight())
				m.objectLists = []objectsview.Model{ol}
				cmds = append(cmds, ol.Init())
			}
		}

		if len(m.objectLists) > 0 {
			activeList := m.objectLists[len(m.objectLists)-1]
			currObjectIdx := activeList.SelectedIdx()
			if currObjectIdx != m.prevObjectIdx {
				m.prevObjectIdx = currObjectIdx
				id, _ := activeList.SelectedItem()
				if id != "" {
					// Trigger object detail load
					cmds = append(cmds, m.objectDetail.LoadCmd(id))
				} else {
					// Clear details
					cmds = append(cmds, m.objectDetail.LoadCmd(""))
				}
			}
		}
	}

	return m, tea.Batch(append(cmds, cmd)...)
}

func (m AppModel) delegateToActive(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch m.state {
	case ViewAuth:
		if m.authChallenge != nil {
			updated, cmd := m.authChallenge.Update(msg)
			m.authChallenge = updated
			cmds = append(cmds, cmd)
		}
	case ViewMain:
		// Always update all sub-models so they can handle background messages (e.g. data loaded)
		// but only the active pane should handle key events.
		var cmd tea.Cmd

		keyMsg, isKey := msg.(tea.KeyMsg)

		var u tea.Model
		// Pane 1: Spaces OR Objects[len-2]
		if isKey && m.activePane == PaneSpaces {
			if len(m.objectLists) > 1 {
				u, cmd = m.objectLists[len(m.objectLists)-2].Update(keyMsg)
				m.objectLists[len(m.objectLists)-2] = u.(objectsview.Model)
			} else {
				u, cmd = m.spaceList.Update(keyMsg)
				m.spaceList = u.(spacesview.Model)
			}
		} else if !isKey {
			u, cmd = m.spaceList.Update(msg)
			m.spaceList = u.(spacesview.Model)
		}
		cmds = append(cmds, cmd)

		// Pane 2: Objects[len-1]
		if len(m.objectLists) > 0 {
			if isKey && m.activePane == PaneObjects {
				u, cmd = m.objectLists[len(m.objectLists)-1].Update(keyMsg)
				m.objectLists[len(m.objectLists)-1] = u.(objectsview.Model)
			} else if !isKey {
				// Update ALL object lists for background messages
				for i := range m.objectLists {
					u, cmd = m.objectLists[i].Update(msg)
					m.objectLists[i] = u.(objectsview.Model)
					cmds = append(cmds, cmd)
				}
			}
		}
		// Note: if !isKey, we already updated them above. 
		// But wait, the loop above already appends cmds.

		if isKey && m.activePane == PaneDetails {
			u, cmd = m.objectDetail.Update(keyMsg)
			m.objectDetail = u.(objectsview.DetailModel)
		} else if !isKey {
			u, cmd = m.objectDetail.Update(msg)
			m.objectDetail = u.(objectsview.DetailModel)
		}
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m AppModel) bodyHeight() int {
	h := m.height
	h -= lipgloss.Height(m.renderBreadcrumbs())
	h -= lipgloss.Height(m.statusBar.View())
	if m.showHelp {
		h -= lipgloss.Height(m.help.View(GlobalKeys))
	}
	if h < 0 {
		return 0
	}
	return h
}

func (m AppModel) paneWidths() (sw, ow, dw int) {
	w := m.width
	if !m.showSpaces && len(m.objectLists) <= 1 {
		// Divide w into Objects (2/5) and Details (3/5)
		ow = w * 2 / 5
		dw = w - ow
		return 0, ow, dw
	}
	// Proportions: 1/6, 1/3, 1/2
	sw = w / 6
	ow = w / 3
	dw = w - sw - ow
	return sw, ow, dw
}

func (m AppModel) View() string {
	if m.state == ViewLoading {
		return m.loading.View() + "\n" + m.statusBar.View()
	}
	if m.state == ViewAuth {
		if m.authChallenge != nil {
			return m.authChallenge.View() + "\n" + m.statusBar.View()
		}
		return "Connecting to Anytype desktop…\n" + m.statusBar.View()
	}

	header := m.renderBreadcrumbs()
	footer := m.statusBar.View()
	if m.showHelp {
		footer = m.help.View(GlobalKeys) + "\n" + footer
	}

	body := m.renderBody(m.bodyHeight())

	return header + "\n" + body + "\n" + footer
}

func (m AppModel) renderBreadcrumbs() string {
	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Padding(0, 1).
		Bold(true)

	_, spaceName := m.spaceList.SelectedItem()
	if spaceName == "" {
		spaceName = "No Space"
	}

	var parts []string
	parts = append(parts, spaceName)

	for _, ol := range m.objectLists {
		_, name := ol.SelectedItem()
		if name != "" {
			parts = append(parts, name)
		}
	}

	// Sanitize to prevent multiline breadcrumbs from breaking layout
	content := strings.Join(parts, " / ")
	content = strings.ReplaceAll(content, "\n", " ")

	if m.width > 0 {
		// Truncate to width - 2 to account for Padding(0, 1)
		content = runewidth.Truncate(content, m.width-2, "...")
	}

	return style.Render(content)
}

func (m AppModel) renderBody(availHeight int) string {
	sw, ow, dw := m.paneWidths()

	activeStyle := lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, false, true).BorderForeground(lipgloss.Color("33"))
	inactiveStyle := lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, false, true).BorderForeground(lipgloss.Color("240"))

	var panes []string
	if m.showSpaces {
		sView := m.spaceList.View()
		if m.activePane == PaneSpaces {
			sView = activeStyle.Width(sw - 1).Height(availHeight).Render(sView)
		} else {
			sView = inactiveStyle.Width(sw - 1).Height(availHeight).Render(sView)
		}
		panes = append(panes, sView)
	} else if len(m.objectLists) > 1 {
		// Show the previous object list in the first pane
		sView := m.objectLists[len(m.objectLists)-2].View()
		if m.activePane == PaneSpaces {
			sView = activeStyle.Width(sw - 1).Height(availHeight).Render(sView)
		} else {
			sView = inactiveStyle.Width(sw - 1).Height(availHeight).Render(sView)
		}
		panes = append(panes, sView)
	}

	if len(m.objectLists) > 0 {
		oView := m.objectLists[len(m.objectLists)-1].View()
		if m.activePane == PaneObjects {
			oView = activeStyle.Width(ow - 1).Height(availHeight).Render(oView)
		} else {
			oView = inactiveStyle.Width(ow - 1).Height(availHeight).Render(oView)
		}
		panes = append(panes, oView)
	}

	dView := m.objectDetail.View()
	if m.activePane == PaneDetails {
		dView = activeStyle.Width(dw - 1).Height(availHeight).Render(dView)
	} else {
		dView = inactiveStyle.Width(dw - 1).Height(availHeight).Render(dView)
	}
	panes = append(panes, dView)

	return lipgloss.JoinHorizontal(lipgloss.Top, panes...)
}
