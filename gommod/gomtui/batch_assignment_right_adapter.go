package gomtui

import (
	"image/color"

	"github.com/mikeschinkel/go-tealeaves/tealayout"
)

// batchRightAdapter is the right-pane widget for BatchAssignmentModel's
// TreeContentLayout. It handles content switching between split diff
// (with T-connector borders), message editor, and context info pane.
//
// This adapter intentionally does NOT implement Styler — it manages its own
// frame rendering internally (including custom T-connector borders in split mode).
type batchRightAdapter struct {
	renderFunc  func(width, height int, focused bool) string
	width       int
	height      int
	focused     bool
	borderColor color.Color
	focusColor  color.Color
}

// Content implements tealayout.ContentProvider.
func (a *batchRightAdapter) Content() string {
	if a.renderFunc == nil {
		return ""
	}
	return a.renderFunc(a.width, a.height, a.focused)
}

// SetSize implements tealayout.SetSizer.
func (a *batchRightAdapter) SetSize(w, h int) {
	a.width = w
	a.height = h
}

// SizeHint implements tealayout.SizeHinter.
func (a *batchRightAdapter) SizeHint(availW, availH int) tealayout.SizeHint {
	return tealayout.SizeHint{
		Min: tealayout.Size{Width: 10, Height: availH},
		Max: tealayout.Size{Width: -1, Height: -1},
	}
}

// Focus implements tealayout.Focusable.
func (a *batchRightAdapter) Focus() {
	a.focused = true
}

// Blur implements tealayout.Focusable.
func (a *batchRightAdapter) Blur() {
	a.focused = false
}

// currentBorderColor returns the border color based on focus state.
func (a *batchRightAdapter) currentBorderColor() color.Color {
	if a.focused {
		return a.focusColor
	}
	return a.borderColor
}
