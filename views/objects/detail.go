package objects

import (
	"context"
	"fmt"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	model "github.com/dariy/anytype-tui/gen/pkg/lib/pb/model"
	"github.com/dariy/anytype-tui/internal/anytype"
	"github.com/dariy/anytype-tui/internal/msgs"
	"github.com/dariy/anytype-tui/renderer"
)

// objectContentMsg is an internal message carrying a loaded object.
type objectContentMsg struct {
	content *anytype.ObjectContent
	err     error
}

type fileDownloadedMsg struct {
	objectID string
	path     string
	err      error
}

// DetailModel shows an object's content in a scrollable viewport.
type DetailModel struct {
	vp        viewport.Model
	client    *anytype.Client
	spaceID   string
	objectID  string
	content   *anytype.ObjectContent
	expanded  map[string]bool
	filePaths map[string]string // objectID -> local path
	width     int
	height    int
	ready     bool
	// toggleIDs tracks ids of toggle blocks in DFS order for cursor selection.
	toggleIDs []string
	cursor    int // index into toggleIDs; -1 means no selection
}

var titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("33")).MarginBottom(1)

func NewDetail(client *anytype.Client, spaceID string, width, height int) DetailModel {
	vp := viewport.New(width, height-1)
	return DetailModel{
		vp:        vp,
		client:    client,
		spaceID:   spaceID,
		expanded:  make(map[string]bool),
		filePaths: make(map[string]string),
		cursor:    -1,
		width:     width,
		height:    height,
	}
}

func (m *DetailModel) LoadCmd(objectID string) tea.Cmd {
	m.objectID = objectID
	client := m.client
	spaceID := m.spaceID
	if objectID == "" {
		return func() tea.Msg { return objectContentMsg{content: nil} }
	}
	if spaceID == "" {
		return nil
	}
	return func() tea.Msg {
		content, err := client.ShowObject(context.Background(), spaceID, objectID)
		return objectContentMsg{content: content, err: err}
	}
}

func (m *DetailModel) downloadFilesCmd(content *anytype.ObjectContent) tea.Cmd {
	if content == nil {
		return nil
	}
	m.client.DebugLog(fmt.Sprintf("downloadFilesCmd: type=%v, layout=%v, blocks=%d", content.Type, content.Layout, len(content.Blocks)))
	var cmds []tea.Cmd
	// If the object itself is an image or file object, try to find its fileId in details.
	isImage := content.Type == model.SmartBlockType_File || content.Type == model.SmartBlockType_FileObject || content.Layout == model.ObjectType_image || content.Layout == model.ObjectType_file
	if isImage {
		if d, ok := content.Details[m.objectID]; ok {
			fileID := anytype.StringField(d, "fileId")
			if fileID == "" {
				fileID = anytype.StringField(d, "hash")
			}
			if fileID == "" {
				fileID = anytype.StringField(d, "targetObjectId")
			}
			if fileID == "" {
				fileID = anytype.StringField(d, "objectId")
			}
			m.client.DebugLog(fmt.Sprintf("Direct object detected: fileID=%s", fileID))
			if fileID != "" {
				if _, ok := m.filePaths[fileID]; !ok {
					cmds = append(cmds, func() tea.Msg {
						path, err := m.client.DownloadFile(context.Background(), fileID)
						return fileDownloadedMsg{objectID: fileID, path: path, err: err}
					})
				}
			}
		}
	}

	for _, b := range content.Blocks {
		if c, ok := b.Content.(*model.Block_File); ok && c.File != nil && c.File.Type == model.Block_Content_File_Image {
			fileID := c.File.TargetObjectId
			m.client.DebugLog(fmt.Sprintf("Block image detected: fileID=%s", fileID))
			if fileID != "" {
				if _, ok := m.filePaths[fileID]; !ok {
					cmds = append(cmds, func() tea.Msg {
						path, err := m.client.DownloadFile(context.Background(), fileID)
						return fileDownloadedMsg{objectID: fileID, path: path, err: err}
					})
				}
			}
		}
	}
	return tea.Batch(cmds...)
}

func (m DetailModel) Init() tea.Cmd { return nil }

func (m *DetailModel) rerender() {
	if m.content == nil {
		return
	}
	title := titleStyle.Render(m.content.Name)
	body := renderer.RenderBlocks(m.content, m.width, m.expanded, m.filePaths)

	// If it's an image/file object and we have no blocks, show the image if downloaded.
	isImage := m.content.Type == model.SmartBlockType_File || m.content.Type == model.SmartBlockType_FileObject || m.content.Layout == model.ObjectType_image || m.content.Layout == model.ObjectType_file
	if isImage && len(m.content.Blocks) == 0 {
		if d, ok := m.content.Details[m.objectID]; ok {
			fileID := anytype.StringField(d, "fileId")
			if fileID == "" {
				fileID = anytype.StringField(d, "hash")
			}
			if fileID == "" {
				fileID = anytype.StringField(d, "targetObjectId")
			}
			if fileID == "" {
				fileID = anytype.StringField(d, "objectId")
			}
			m.client.DebugLog(fmt.Sprintf("rerender direct image: fileID=%s", fileID))
			if fileID != "" {
				if path, ok := m.filePaths[fileID]; ok {
					m.client.DebugLog(fmt.Sprintf("rendering image from path: %s", path))
					body = renderer.RenderImage(path, m.width)
				} else {
					body = "[image downloading...]"
				}
			}
		}
	}

	m.vp.SetContent(title + "\n\n" + body)
}

// collectToggles builds a flat list of toggle block IDs in DFS order.
func collectToggles(content *anytype.ObjectContent) []string {
	if content == nil {
		return nil
	}
	index := make(map[string]*model.Block, len(content.Blocks))
	for _, b := range content.Blocks {
		index[b.Id] = b
	}
	var ids []string
	var walk func(id string)
	walk = func(id string) {
		b, ok := index[id]
		if !ok {
			return
		}
		if t, ok2 := b.Content.(*model.Block_Text); ok2 && t.Text != nil && t.Text.Style == model.Block_Content_Text_Toggle {
			ids = append(ids, id)
		}
		for _, cid := range b.ChildrenIds {
			walk(cid)
		}
	}
	walk(content.RootID)
	return ids
}

func (m DetailModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.vp.Width = msg.Width
		m.vp.Height = msg.Height - 1
		if m.ready {
			m.rerender()
		}
		return m, nil

	case objectContentMsg:
		if msg.err != nil {
			return m, func() tea.Msg { return msgs.ErrorMsg{Err: msg.err} }
		}
		m.ready = true
		m.content = msg.content
		if msg.content != nil {
			// We don't have the objectID here easily, but we can set it in LoadCmd
		}
		m.toggleIDs = collectToggles(msg.content)
		m.rerender()
		return m, m.downloadFilesCmd(msg.content)

	case fileDownloadedMsg:
		if msg.err == nil {
			m.filePaths[msg.objectID] = msg.path
			m.rerender()
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "r", "f5":
			if m.objectID != "" {
				return m, m.LoadCmd(m.objectID)
			}
		case "esc", "backspace":
			return m, func() tea.Msg { return msgs.BackMsg{} }
		case "j":
			m.vp.LineDown(1)
			return m, nil
		case "k":
			m.vp.LineUp(1)
			return m, nil
		case "g":
			m.vp.GotoTop()
			return m, nil
		case "G":
			m.vp.GotoBottom()
			return m, nil
		case "ctrl+d":
			m.vp.HalfViewDown()
			return m, nil
		case "ctrl+u":
			m.vp.HalfViewUp()
			return m, nil
		case " ":
			// Toggle the focused toggle block.
			if m.cursor >= 0 && m.cursor < len(m.toggleIDs) {
				id := m.toggleIDs[m.cursor]
				m.expanded[id] = !m.expanded[id]
				m.rerender()
			}
			return m, nil
		case "tab":
			// Advance cursor to next toggle block.
			if len(m.toggleIDs) > 0 {
				m.cursor = (m.cursor + 1) % len(m.toggleIDs)
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

func (m DetailModel) View() string {
	if !m.ready {
		return "Loading object…"
	}
	scrollPct := fmt.Sprintf(" %d%% ", int(m.vp.ScrollPercent()*100))
	bar := lipgloss.NewStyle().
		Background(lipgloss.Color("236")).
		Foreground(lipgloss.Color("244")).
		Width(m.width).
		Align(lipgloss.Right).
		Render(scrollPct)
	return m.vp.View() + "\n" + bar
}
