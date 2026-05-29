package renderer

import (
	"sort"

	"github.com/charmbracelet/lipgloss"

	model "github.com/dariy/anytype-tui/gen/pkg/lib/pb/model"
)

// anytypeColors maps Anytype color names to approximate ANSI colors.
var anytypeColors = map[string]lipgloss.Color{
	"grey":    lipgloss.Color("244"),
	"yellow":  lipgloss.Color("220"),
	"orange":  lipgloss.Color("208"),
	"red":     lipgloss.Color("160"),
	"pink":    lipgloss.Color("211"),
	"purple":  lipgloss.Color("135"),
	"blue":    lipgloss.Color("33"),
	"ice":     lipgloss.Color("45"),
	"teal":    lipgloss.Color("30"),
	"lime":    lipgloss.Color("154"),
	"green":   lipgloss.Color("40"),
	"default": lipgloss.Color("252"),
}

// anytypeBgColors maps Anytype background color names to approximate ANSI colors.
var anytypeBgColors = map[string]lipgloss.Color{
	"grey":   lipgloss.Color("235"),
	"yellow": lipgloss.Color("58"),
	"orange": lipgloss.Color("94"),
	"red":    lipgloss.Color("88"),
	"pink":   lipgloss.Color("125"),
	"purple": lipgloss.Color("54"),
	"blue":   lipgloss.Color("18"),
	"ice":    lipgloss.Color("23"),
	"teal":   lipgloss.Color("22"),
	"lime":   lipgloss.Color("28"),
	"green":  lipgloss.Color("22"),
}

// ApplyMarks applies inline marks (bold, italic, links, colors, etc.) to text.
// Marks are applied by styling each rune range.
func ApplyMarks(text string, marks []*model.Block_Content_Text_Mark) string {
	if len(marks) == 0 || text == "" {
		return text
	}

	runes := []rune(text)
	n := len(runes)

	// Sort marks by start position.
	sorted := make([]*model.Block_Content_Text_Mark, len(marks))
	copy(sorted, marks)
	sort.Slice(sorted, func(i, j int) bool {
		ri, rj := sorted[i].Range, sorted[j].Range
		if ri == nil || rj == nil {
			return false
		}
		return ri.From < rj.From
	})

	var result string
	pos := 0

	for _, m := range sorted {
		if m.Range == nil {
			continue
		}
		from := int(m.Range.From)
		to := int(m.Range.To)
		if from < 0 {
			from = 0
		}
		if to > n {
			to = n
		}
		if from >= to {
			continue
		}

		// Append unstyled text before this mark.
		if pos < from {
			result += string(runes[pos:from])
		}

		segment := string(runes[from:to])
		result += applyMark(segment, m)
		pos = to
	}

	// Append remaining unstyled text.
	if pos < n {
		result += string(runes[pos:])
	}
	return result
}

func applyMark(segment string, m *model.Block_Content_Text_Mark) string {
	switch m.Type {
	case model.Block_Content_Text_Mark_Bold:
		return lipgloss.NewStyle().Bold(true).Render(segment)
	case model.Block_Content_Text_Mark_Italic:
		return lipgloss.NewStyle().Italic(true).Render(segment)
	case model.Block_Content_Text_Mark_Strikethrough:
		return lipgloss.NewStyle().Strikethrough(true).Render(segment)
	case model.Block_Content_Text_Mark_Underscored:
		return lipgloss.NewStyle().Underline(true).Render(segment)
	case model.Block_Content_Text_Mark_Keyboard:
		return lipgloss.NewStyle().Background(lipgloss.Color("236")).Foreground(lipgloss.Color("250")).Render(segment)
	case model.Block_Content_Text_Mark_Link:
		url := m.Param
		if url != "" {
			return lipgloss.NewStyle().Foreground(lipgloss.Color("33")).Underline(true).Render(segment) + " (" + url + ")"
		}
		return lipgloss.NewStyle().Foreground(lipgloss.Color("33")).Underline(true).Render(segment)
	case model.Block_Content_Text_Mark_TextColor:
		if c, ok := anytypeColors[m.Param]; ok {
			return lipgloss.NewStyle().Foreground(c).Render(segment)
		}
		return segment
	case model.Block_Content_Text_Mark_BackgroundColor:
		if c, ok := anytypeBgColors[m.Param]; ok {
			return lipgloss.NewStyle().Background(c).Render(segment)
		}
		return segment
	case model.Block_Content_Text_Mark_Mention, model.Block_Content_Text_Mark_Object:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("135")).Render("@" + segment)
	default:
		return segment
	}
}
