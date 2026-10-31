package gomtui

import (
	"image/color"

	"github.com/mikeschinkel/go-tealeaves/tealayout"
)

// batchTreeAdapter wraps BatchAssignmentTreeModel for use inside a
// TreeContentLayout. The tree is NOT self-framed — the border and heading
// ("Assign to Commits:") are rendered by this adapter's Content() method
// with an external border applied by tealayout (since we don't implement Styler,
// the adapter manages its own border rendering).
//
// Actually, since the tree is rendered with heading + tree content inside a
// lipgloss border, and the border needs focus-aware coloring, we handle
// the border internally and do NOT implement Styler — tealayout passes
// the full allocated width to SetSize.
//
// The model field must be synced from BatchAssignmentModel.treePane in View()
// before each layout.Render() call to handle BubbleTea value-copy semantics.
type batchTreeAdapter struct {
	model       BatchAssignmentTreeModel
	heading     string // Rendered heading ("Assign to Commits:")
	borderColor color.Color
	focusColor  color.Color
	focused     bool
}

// Content implements tealayout.ContentProvider.
func (a *batchTreeAdapter) Content() string {
	content := a.heading + "\n" + a.model.View().Content
	return content
}

// SetSize implements tealayout.SetSizer.
func (a *batchTreeAdapter) SetSize(w, h int) {
	// Subtract 1 line for the heading
	treeHeight := h - 1
	if treeHeight < 1 {
		treeHeight = 1
	}
	a.model = a.model.SetSize(0, treeHeight)
}

// SizeHint implements tealayout.SizeHinter.
func (a *batchTreeAdapter) SizeHint(availW, availH int) tealayout.SizeHint {
	desired := a.model.LayoutWidth()
	headingLen := len(treeHeading)
	if desired < headingLen {
		desired = headingLen
	}
	// Add border(2) + padding(2) = 4
	desired += 4
	return tealayout.SizeHint{
		Desired: tealayout.Size{Width: desired, Height: availH},
		Max:     tealayout.Size{Width: -1, Height: -1},
	}
}

// Focus implements tealayout.Focusable.
func (a *batchTreeAdapter) Focus() {
	a.focused = true
}

// Blur implements tealayout.Focusable.
func (a *batchTreeAdapter) Blur() {
	a.focused = false
}

// currentBorderColor returns the border color based on focus state.
func (a *batchTreeAdapter) currentBorderColor() color.Color {
	if a.focused {
		return a.focusColor
	}
	return a.borderColor
}
