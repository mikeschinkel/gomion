package gomtui

import (
	"image/color"

	"github.com/mikeschinkel/go-tealeaves/tealayout"
)

// taggingTreeAdapter wraps TaggingTreeModel for use inside a TreeContentLayout.
//
// Unlike DrillDownModel/FileIntentTreeModel, TaggingTreeModel is NOT self-framed.
// The border is applied externally (previously in renderLeftPane). This adapter
// implements Styler so tealayout subtracts border/padding before calling SetSize,
// and the Content() renders the prompt + tree without the frame (tealayout applies
// the frame via the Style).
//
// The model field must be synced from TaggingModel.treePane in View() before
// each layout.Render() call to handle BubbleTea value-copy semantics.
type taggingTreeAdapter struct {
	model       TaggingTreeModel
	prompt      string // "Assign Release Tag:" rendered above tree
	borderColor color.Color
	focusColor  color.Color
	focused     bool
	state       tagState
}

// Content implements tealayout.ContentProvider.
func (a *taggingTreeAdapter) Content() string {
	if a.state == tagStateLoading {
		return "Loading..."
	}
	return a.prompt + "\n" + a.model.View().Content
}

// SetSize implements tealayout.SetSizer.
// tealayout calls this with content dimensions (border/padding already subtracted
// because this adapter implements Styler).
func (a *taggingTreeAdapter) SetSize(w, h int) {
	// Subtract 1 line for the prompt
	treeHeight := h - 1
	if treeHeight < 1 {
		treeHeight = 1
	}
	a.model = a.model.SetSize(0, treeHeight)
}

// SizeHint implements tealayout.SizeHinter.
func (a *taggingTreeAdapter) SizeHint(availW, availH int) tealayout.SizeHint {
	// LayoutWidth returns content width; add border(2) + padding(2) = 4
	desired := a.model.LayoutWidth() + 4
	if desired < 30 {
		desired = 30
	}
	return tealayout.SizeHint{
		Desired: tealayout.Size{Width: desired, Height: availH},
		Max:     tealayout.Size{Width: -1, Height: -1},
	}
}

// Focus implements tealayout.Focusable.
func (a *taggingTreeAdapter) Focus() {
	a.focused = true
}

// Blur implements tealayout.Focusable.
func (a *taggingTreeAdapter) Blur() {
	a.focused = false
}

// currentBorderColor returns the border color based on focus state.
func (a *taggingTreeAdapter) currentBorderColor() color.Color {
	if a.focused {
		return a.focusColor
	}
	return a.borderColor
}
