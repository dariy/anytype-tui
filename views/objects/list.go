package objects

import (
	"context"
	"fmt"
	"os"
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

// item implements list.Item for a single object or a type folder.
type item struct {
	id          string
	name        string
	typeName    string
	rawTypeName string
	iconEmoji   string
	isFolder    bool
	count       int
}

func (i item) Title() string {
	if i.isFolder {
		return fmt.Sprintf("> [%s] (%d)", i.typeName, i.count)
	}
	title := strings.ReplaceAll(i.name, "\n", " ")
	if title == "" {
		title = "(unnamed)"
	}
	if i.iconEmoji != "" {
		title = i.iconEmoji + " " + title
	}
	return fmt.Sprintf("%s [%s]", title, i.typeName)
}
func (i item) Description() string { return "" }
func (i item) FilterValue() string { return i.name }

// objectsLoadedMsg is an internal message carrying loaded objects.
type objectsLoadedMsg struct {
	query   string
	objects []anytype.ObjectSummary
	err     error
}

// debounceMsg is sent after the debounce timer fires.
type debounceMsg struct{ query string }

// Model is the object-browser view for a selected space.
type Model struct {
	list        list.Model
	searchInput textinput.Model
	searching   bool
	client      *anytype.Client
	spaceID     string
	filterType  string
	allObjects  []item
	width       int
	height      int
}

func New(client *anytype.Client, spaceID string, filterType string, width, height int) Model {
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false
	delegate.SetSpacing(0)
	l := list.New(nil, delegate, width, height)
	l.Title = "Objects"
	l.SetShowHelp(false)

	ti := textinput.New()
	ti.Placeholder = "Search objects…"
	ti.Prompt = " / "
	ti.Focus() // Start with focus to enable blinking if needed, but Model.searching controls it
	ti.Width = max(width-6, 0)

	return Model{
		list:        l,
		searchInput: ti,
		client:      client,
		spaceID:     spaceID,
		filterType:  filterType,
		width:       width,
		height:      height,
	}
}

func (m Model) Init() tea.Cmd {
	return m.loadObjectsCmd("")
}

func (m Model) loadObjectsCmd(query string) tea.Cmd {
	client := m.client
	spaceID := m.spaceID
	if spaceID == "" {
		return nil
	}
	return func() tea.Msg {
		objs, err := client.SearchObjects(context.Background(), spaceID, query, 1000)
		return objectsLoadedMsg{query: query, objects: objs, err: err}
	}
}

func debounceCmd(query string) tea.Cmd {
	return func() tea.Msg {
		time.Sleep(searchDebounce)
		return debounceMsg{query: query}
	}
}

func (m Model) SelectedIdx() int {
	return m.list.Index()
}

func (m Model) IsSearching() bool {
	return m.searching
}

func (m Model) IsInSubList() bool {
	return m.filterType != ""
}

func (m Model) SelectedItem() (id, name string) {
	if sel := m.list.SelectedItem(); sel != nil {
		it := sel.(item)
		if it.isFolder {
			return "", "[" + it.typeName + "]"
		}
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

	case objectsLoadedMsg:
		if msg.err != nil {
			return m, func() tea.Msg { return msgs.ErrorMsg{Err: msg.err} }
		}
		var all []item
		foundTypes := make(map[string]bool)
		for _, o := range msg.objects {
			if o.ID == "" {
				continue
			}
			tName := TypeDisplayName(o.TypeName)
			foundTypes[tName] = true
			all = append(all, item{
				id:          o.ID,
				name:        o.Name,
				typeName:    tName,
				rawTypeName: o.TypeName,
				iconEmoji:   TypeIcon(o.IconEmoji, o.TypeName),
			})
		}
		// DEBUG: Dump all objects to a file for inspection
		f, _ := os.Create("objects_dump.txt")
		if f != nil {
			for _, o := range msg.objects {
				fmt.Fprintf(f, "ID: %s | Name: %s | RawType: %s | DisplayType: %s\n", 
					o.ID, o.Name, o.TypeName, TypeDisplayName(o.TypeName))
			}
			f.Close()
		}

		sort.Slice(all, func(i, j int) bool {
			return strings.ToLower(all[i].name) < strings.ToLower(all[j].name)
		})
		m.allObjects = all
		m.refreshList()
		return m, nil

	case debounceMsg:
		// Only fire if the current search text still matches.
		if m.searchInput.Value() == msg.query {
			return m, m.loadObjectsCmd(msg.query)
		}
		return m, nil

	case tea.KeyMsg:
		if m.searching {
			switch msg.Type {
			case tea.KeyEsc:
				m.searching = false
				m.searchInput.Blur()
				m.searchInput.SetValue("")
				m.list.SetSize(m.width, m.listHeight())
				return m, m.loadObjectsCmd("")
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
		case "r", "f5":
			return m, m.loadObjectsCmd(m.searchInput.Value())
		case "/":
			m.searching = true
			m.searchInput.Focus()
			m.list.SetSize(m.width, m.listHeight())
			return m, textinput.Blink
		case "enter", "l", "right":
			if sel := m.list.SelectedItem(); sel != nil {
				it := sel.(item)
				if it.isFolder {
					var filter string
					if m.filterType == "" && it.typeName != "All" && it.typeName != "Properties" && it.typeName != "Types" {
						filter = "typeid:" + it.id + "|" + it.name
					} else {
						filter = it.typeName
					}
					return m, func() tea.Msg {
						return msgs.FolderOpenedMsg{
							ID:     it.id,
							Name:   it.name,
							Filter: filter,
						}
					}
				}
				if m.filterType == "Types" {
					return m, func() tea.Msg {
						return msgs.FolderOpenedMsg{
							ID:     it.id,
							Name:   it.name,
							Filter: "typeid:" + it.id + "|" + it.name,
						}
					}
				}
				return m, func() tea.Msg { return msgs.ObjectOpenedMsg{ObjectID: it.id} }
			}
		case "esc", "backspace", "h", "left":
			return m, func() tea.Msg { return msgs.BackMsg{} }
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *Model) refreshList() {
	var items []list.Item
	
	// Dynamically identify what IDs are used for "Type" and "Relation" types.
	var typeTypeID, relationTypeID string
	for _, o := range m.allObjects {
		if o.name == "Type" && (o.rawTypeName == o.id || strings.Contains(strings.ToLower(o.rawTypeName), "type")) {
			typeTypeID = o.id
		}
		if o.name == "Relation" && (strings.Contains(strings.ToLower(o.rawTypeName), "type") || o.rawTypeName == typeTypeID) {
			relationTypeID = o.id
		}
	}

	// Fallback to known stable CIDs if not found dynamically
	if typeTypeID == "" {
		typeTypeID = "bafyreic5yz7hooj4u7nfwfvl45lfdshzoxhgba6hekuxb5pjsnrd2546cq"
	}
	if relationTypeID == "" {
		relationTypeID = "bafyreied4mjoteohzpl2k3qulnhdv2imitvyuq4fwm5fqwchg43tesnjxu"
	}

	// Helper to identify system objects
	isProperty := func(o item) bool {
		if o.id == relationTypeID || o.rawTypeName == relationTypeID {
			return true
		}
		rawLow := strings.ToLower(o.rawTypeName)
		tLow := strings.ToLower(o.typeName)
		return strings.Contains(rawLow, "relation") || strings.Contains(rawLow, "property") ||
			strings.Contains(tLow, "relation") || strings.Contains(tLow, "property") ||
			o.rawTypeName == "ot-relation" || o.rawTypeName == "5"
	}
	isType := func(o item) bool {
		if o.id == typeTypeID || o.rawTypeName == typeTypeID {
			return true
		}
		rawLow := strings.ToLower(o.rawTypeName)
		tLow := strings.ToLower(o.typeName)
		return strings.Contains(rawLow, "type") || strings.Contains(tLow, "type") ||
			o.rawTypeName == "ot-type" || o.rawTypeName == "4"
	}

	// Build a dynamic map of Type ID -> Human Readable Name
	typeNameMap := make(map[string]string)
	for _, o := range m.allObjects {
		if isType(o) || isProperty(o) {
			typeNameMap[o.id] = o.name
		}
	}
	// Fallback for types that might not have their definition object in the first 5000 results
	resolveTypeName := func(o item) string {
		if name, ok := typeNameMap[o.rawTypeName]; ok && name != "" {
			return name
		}
		return o.typeName // Fallback to what TypeDisplayName provided
	}

	prepareItem := func(o item) item {
		o.typeName = resolveTypeName(o)
		if o.typeName == "Collection" || o.typeName == "Set" {
			o.isFolder = true
		}
		return o
	}

	if m.filterType == "" {
		// Root view: System collections and promoted types
		var propCount, typeCount, allCount int
		typeCounts := make(map[string]int)
		for _, o := range m.allObjects {
			if isProperty(o) {
				propCount++
			} else if isType(o) {
				typeCount++
			} else {
				allCount++
				typeCounts[o.rawTypeName]++
			}
		}

		items = append(items, item{typeName: "All", count: allCount, isFolder: true})
		items = append(items, item{typeName: "Properties", count: propCount, isFolder: true})
		items = append(items, item{typeName: "Types", count: typeCount, isFolder: true})

		// Helper to identify system types
		isSystemType := func(o item) bool {
			if len(o.id) < 5 || strings.HasPrefix(o.id, "ot-") {
				return true
			}
			switch strings.ToLower(o.name) {
			case "page", "note", "task", "set", "collection", "type", "relation", "property", "space", "image", "file", "audio", "video", "bookmark", "contact", "person", "place", "project", "event", "recipe", "book", "movie", "participant", "profile":
				return true
			}
			return false
		}

		var userTypes []item
		var systemTypes []item
		for _, o := range m.allObjects {
			if isType(o) {
				count := typeCounts[o.id]
				// Anytype's "Type" type can also have objects (the type definitions themselves)
				if o.id == typeTypeID {
					count = typeCount
				}
				it := item{
					id:       o.id,
					name:     o.name,
					typeName: o.name,
					isFolder: true,
					count:    count,
				}
				if isSystemType(o) {
					systemTypes = append(systemTypes, it)
				} else {
					userTypes = append(userTypes, it)
				}
			}
		}
		sort.Slice(userTypes, func(i, j int) bool {
			return strings.ToLower(userTypes[i].name) < strings.ToLower(userTypes[j].name)
		})
		sort.Slice(systemTypes, func(i, j int) bool {
			return strings.ToLower(systemTypes[i].name) < strings.ToLower(systemTypes[j].name)
		})
		for _, it := range userTypes {
			items = append(items, it)
		}
		for _, it := range systemTypes {
			items = append(items, it)
		}

		// Also add Collections and Sets as top-level folders if they are in allObjects
		for _, o := range m.allObjects {
			if o.typeName == "Collection" || o.typeName == "Set" {
				items = append(items, item{
					id:        o.id,
					name:      o.name,
					typeName:  o.typeName,
					iconEmoji: o.iconEmoji,
					isFolder:  true,
				})
			}
		}
	} else if m.filterType == "All" {
		for _, o := range m.allObjects {
			if !isProperty(o) && !isType(o) {
				items = append(items, prepareItem(o))
			}
		}
	} else if m.filterType == "Properties" {
		for _, o := range m.allObjects {
			if isProperty(o) {
				items = append(items, prepareItem(o))
			}
		}
	} else if m.filterType == "Types" {
		for _, o := range m.allObjects {
			if isType(o) {
				items = append(items, prepareItem(o))
			}
		}
	} else if strings.HasPrefix(m.filterType, "typeid:") {
		parts := strings.SplitN(m.filterType[7:], "|", 2)
		typeID := parts[0]
		for _, o := range m.allObjects {
			if o.rawTypeName == typeID {
				items = append(items, prepareItem(o))
			}
		}
	} else {
		// Legacy fallback: Filtered view for other types (if any)
		for _, o := range m.allObjects {
			if o.typeName == m.filterType {
				items = append(items, prepareItem(o))
			}
		}
	}

	m.list.SetItems(items)

	title := "Objects"
	if m.filterType != "" {
		displayFilter := m.filterType
		if strings.HasPrefix(displayFilter, "typeid:") {
			parts := strings.SplitN(displayFilter[7:], "|", 2)
			if len(parts) > 1 {
				displayFilter = parts[1]
			} else {
				displayFilter = parts[0]
			}
		}
		title += " / " + displayFilter
	}
	m.list.Title = title
}


func (m *Model) listHeight() int {
	h := m.height
	if m.searching {
		h -= 4 // 3 for search input box, 1 for newline
	}
	return h
}

func (m Model) View() string {
	if len(m.list.Items()) == 0 && !m.searching {
		return "Loading objects…"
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
