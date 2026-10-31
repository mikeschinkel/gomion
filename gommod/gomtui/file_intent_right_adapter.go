package gomtui

import (
	"image/color"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/mikeschinkel/go-tealeaves/tealayout"
)

// fileIntentRightAdapter is the right-pane widget for FileIntentModel's
// TreeContentLayout. It handles content switching between file content and
// directory table modes, with appropriate border handling for each:
//   - File content mode: renders content inside a styled border
//   - Table mode: renders the self-framed FilesTable without extra border
//
// The adapter implements ContentProvider, SetSizer, and Focusable.
// It intentionally does NOT implement Styler because it manages its own
// frame rendering internally.
type fileIntentRightAdapter struct {
	renderFunc  func(width, height int, focused bool) string
	width       int
	height      int
	focused     bool
	borderColor color.Color
	focusColor  color.Color
}

// Content implements tealayout.ContentProvider.
func (a *fileIntentRightAdapter) Content() string {
	if a.renderFunc == nil {
		return ""
	}
	return a.renderFunc(a.width, a.height, a.focused)
}

// SetSize implements tealayout.SetSizer.
func (a *fileIntentRightAdapter) SetSize(w, h int) {
	a.width = w
	a.height = h
}

// SizeHint implements tealayout.SizeHinter.
// The right pane uses Flex(1) so SizeHint is not strictly needed,
// but providing it ensures the layout engine has complete info.
func (a *fileIntentRightAdapter) SizeHint(availW, availH int) tealayout.SizeHint {
	return tealayout.SizeHint{
		Min: tealayout.Size{Width: 10, Height: availH},
		Max: tealayout.Size{Width: -1, Height: -1},
	}
}

// Focus implements tealayout.Focusable.
func (a *fileIntentRightAdapter) Focus() {
	a.focused = true
}

// Blur implements tealayout.Focusable.
func (a *fileIntentRightAdapter) Blur() {
	a.focused = false
}

// borderColor returns the appropriate border color based on focus state.
func (a *fileIntentRightAdapter) currentBorderColor() color.Color {
	if a.focused {
		return a.focusColor
	}
	return a.borderColor
}

// renderFileContent renders file content inside a styled border.
func (a *fileIntentRightAdapter) renderFileContent(content string) string {
	return lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(a.currentBorderColor()).
		Width(a.width).
		Height(a.height).
		PaddingLeft(1).
		Render(content)
}

// renderTable renders the self-framed table without extra borders.
func (a *fileIntentRightAdapter) renderTable(content string) string {
	return lipgloss.NewStyle().
		Width(a.width).
		Height(a.height).
		Render(content)
}
