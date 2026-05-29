package renderer

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	model "github.com/dariy/anytype-tui/gen/pkg/lib/pb/model"
	"github.com/dariy/anytype-tui/internal/anytype"
)

var (
	styleH1 = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("33"))
	styleH2 = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	styleH3 = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("45"))

	styleQuote = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244")).
			Italic(true).
			BorderLeft(true).
			BorderStyle(lipgloss.ThickBorder()).
			BorderForeground(lipgloss.Color("240")).
			PaddingLeft(1)

	styleCode = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("150")).
			PaddingLeft(1).
			PaddingRight(1)

	styleCallout = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			PaddingLeft(1).PaddingRight(1)

	styleRule = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

// RenderBlocks converts the block tree in content to a plain-text string
// suitable for a terminal viewport of the given width.
// expanded controls which toggle blocks show their children (nil = all collapsed).
// filePaths maps targetObjectId (of file blocks) to local paths on disk for previews.
func RenderBlocks(content *anytype.ObjectContent, width int, expanded map[string]bool, filePaths map[string]string) string {
	if content == nil || len(content.Blocks) == 0 {
		return ""
	}

	index := make(map[string]*model.Block, len(content.Blocks))
	for _, b := range content.Blocks {
		index[b.Id] = b
	}

	root, ok := index[content.RootID]
	if !ok {
		return ""
	}
	if expanded == nil {
		expanded = map[string]bool{}
	}

	var lines []string
	dfs(&lines, index, root, 0, width, expanded, filePaths)
	return strings.Join(lines, "\n")
}

func dfs(lines *[]string, index map[string]*model.Block, b *model.Block, depth int, width int, expanded map[string]bool, filePaths map[string]string) {
	line, recurseDepth := renderBlock(b, depth, width, expanded, filePaths)
	if line != "" {
		*lines = append(*lines, line)
	}

	// Toggle blocks only show children when expanded.
	if isToggle(b) && !expanded[b.Id] {
		return
	}

	childDepth := recurseDepth
	for _, childID := range b.ChildrenIds {
		child, ok := index[childID]
		if !ok {
			continue
		}
		dfs(lines, index, child, childDepth, width, expanded, filePaths)
	}
}

func isToggle(b *model.Block) bool {
	if t, ok := b.Content.(*model.Block_Text); ok {
		return t.Text != nil && t.Text.Style == model.Block_Content_Text_Toggle
	}
	return false
}

func isStructural(b *model.Block) bool {
	switch b.Content.(type) {
	case *model.Block_Layout, *model.Block_Smartblock:
		return true
	}
	return false
}

// renderBlock renders a single block. Returns (rendered line, child depth to use).
// Structural blocks return "" and pass depth through to children.
func renderBlock(b *model.Block, depth int, width int, expanded map[string]bool, filePaths map[string]string) (string, int) {
	if isStructural(b) {
		return "", depth
	}

	indent := strings.Repeat("  ", depth)
	childDepth := depth + 1

	switch c := b.Content.(type) {
	case *model.Block_Text:
		line := renderText(indent, c.Text, width, expanded[b.Id])
		return line, childDepth

	case *model.Block_Div:
		rule := strings.Repeat("─", max(width-len(indent), 4))
		return indent + styleRule.Render(rule), childDepth

	case *model.Block_Bookmark:
		if c.Bookmark != nil {
			title := c.Bookmark.Title
			if title == "" {
				title = c.Bookmark.Url
			}
			return indent + lipgloss.NewStyle().Foreground(lipgloss.Color("33")).Render("[→ "+title+"]"), childDepth
		}

	case *model.Block_Link:
		if c.Link != nil {
			return indent + lipgloss.NewStyle().Foreground(lipgloss.Color("33")).Render("[→ "+c.Link.TargetBlockId+"]"), childDepth
		}

	case *model.Block_File:
		if c.File != nil {
			if c.File.Type == model.Block_Content_File_Image {
				if path, ok := filePaths[c.File.TargetObjectId]; ok {
					imgStr := RenderImage(path, width-len(indent))
					// Indent all lines of the image.
					imgStr = strings.ReplaceAll(imgStr, "\n", "\n"+indent)
					return indent + imgStr, childDepth
				}
				return indent + lipgloss.NewStyle().Foreground(lipgloss.Color("244")).Render("[image: downloading...]"), childDepth
			}
			name := c.File.Name
			if name == "" {
				name = "file"
			}
			return indent + lipgloss.NewStyle().Foreground(lipgloss.Color("244")).Render("[file: "+name+"]"), childDepth
		}

	case *model.Block_Dataview:
		return indent + lipgloss.NewStyle().Foreground(lipgloss.Color("244")).Render("[DB]"), childDepth

	case *model.Block_Latex:
		if c.Latex != nil {
			return indent + lipgloss.NewStyle().Foreground(lipgloss.Color("244")).Render("[LaTeX: "+c.Latex.Text+"]"), childDepth
		}
	}
	return "", childDepth
}

func renderText(indent string, t *model.Block_Content_Text, width int, isExpanded bool) string {
	if t == nil {
		return ""
	}
	text := t.Text

	switch t.Style {
	case model.Block_Content_Text_Title:
		return styleH1.Render(text)
	case model.Block_Content_Text_Header1:
		return indent + styleH1.Render("# "+text)
	case model.Block_Content_Text_Header2:
		return indent + styleH2.Render("## "+text)
	case model.Block_Content_Text_Header3:
		return indent + styleH3.Render("### "+text)
	case model.Block_Content_Text_Quote:
		return styleQuote.Render(indent + text)
	case model.Block_Content_Text_Code:
		return styleCode.Render(indent + text)
	case model.Block_Content_Text_Marked:
		return indent + "• " + text
	case model.Block_Content_Text_Numbered:
		return indent + "1. " + text
	case model.Block_Content_Text_Checkbox:
		check := "[ ]"
		if t.Checked {
			check = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Render("[x]")
		}
		return indent + check + " " + text
	case model.Block_Content_Text_Callout:
		icon := t.IconEmoji
		if icon == "" {
			icon = "💬"
		}
		inner := indent + icon + " " + text
		w := width - 4
		if w < 10 {
			w = 10
		}
		return styleCallout.Width(w).Render(inner)
	case model.Block_Content_Text_Toggle:
		arrow := "▶"
		if isExpanded {
			arrow = "▼"
		}
		return indent + fmt.Sprintf("%s %s", arrow, text)
	default:
		return indent + text
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
