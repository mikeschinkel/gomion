package bubbleutils

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Deprecated: StatusBarStyle is replaced by bubblestatus.Styles.
// Use bubblestatus.Model instead for status bar rendering.
type StatusBarStyle struct {
	KeyStyle       lipgloss.Style // Style for key labels (e.g., [esc])
	LabelStyle     lipgloss.Style // Style for key descriptions
	SeparatorStyle lipgloss.Style // Style for separators between keys
	Separator      string         // Separator text (default: "  ")
}

// Deprecated: DefaultStatusBarStyle is replaced by bubblestatus.DefaultStyles().
func DefaultStatusBarStyle() StatusBarStyle {
	return StatusBarStyle{
		KeyStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("86")). // Cyan
			Bold(true),
		LabelStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("246")), // Gray
		SeparatorStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")), // Darker gray
		Separator: "  ",
	}
}

// Deprecated: RenderStatusBar is replaced by bubblestatus.Model.View().
// Use bubblestatus.Model with SetMenuItems() and SetIndicators() instead.
func RenderStatusBar(keys []KeyMeta, style StatusBarStyle) string {
	if len(keys) == 0 {
		return ""
	}

	var parts []string

	for _, k := range keys {
		// Get the first key from the binding
		keyStr := ""
		if len(k.Binding.Keys()) > 0 {
			keyStr = k.Binding.Keys()[0]
		}

		// Get label: prefer StatusBarLabel, then binding help
		label := k.StatusBarLabel
		if label == "" {
			label = k.Binding.Help().Desc
		}

		// Render: [key] label
		keyPart := style.KeyStyle.Render("[" + keyStr + "]")
		labelPart := style.LabelStyle.Render(label)

		parts = append(parts, keyPart+" "+labelPart)
	}

	sep := style.SeparatorStyle.Render(style.Separator)
	return strings.Join(parts, sep)
}

// Deprecated: RenderStatusBarDefault is replaced by bubblestatus.Model.View().
func RenderStatusBarDefault(keys []KeyMeta) string {
	return RenderStatusBar(keys, DefaultStatusBarStyle())
}
