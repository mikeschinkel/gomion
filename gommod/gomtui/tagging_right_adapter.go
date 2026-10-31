package gomtui

import (
	"image/color"

	"github.com/mikeschinkel/go-tealeaves/tealayout"
)

// taggingRightAdapter is the right-pane widget for TaggingModel's
// TreeContentLayout. It handles the 3 right-pane modes (split, metaOnly,
// diffOnly) plus fullscreen diff. The renderFunc is set before each Render()
// call to capture the current TaggingModel state.
//
// This adapter intentionally does NOT implement Styler — it manages its own
// frame rendering internally (including the connected separator in split mode).
type taggingRightAdapter struct {
	renderFunc  func(width, height int, focused bool) string
	width       int
	height      int
	focused     bool
	borderColor color.Color
	focusColor  color.Color
}

// Content implements tealayout.ContentProvider.
func (a *taggingRightAdapter) Content() string {
	if a.renderFunc == nil {
		return ""
	}
	return a.renderFunc(a.width, a.height, a.focused)
}

// SetSize implements tealayout.SetSizer.
func (a *taggingRightAdapter) SetSize(w, h int) {
	a.width = w
	a.height = h
}

// SizeHint implements tealayout.SizeHinter.
func (a *taggingRightAdapter) SizeHint(availW, availH int) tealayout.SizeHint {
	return tealayout.SizeHint{
		Min: tealayout.Size{Width: 10, Height: availH},
		Max: tealayout.Size{Width: -1, Height: -1},
	}
}

// Focus implements tealayout.Focusable.
func (a *taggingRightAdapter) Focus() {
	a.focused = true
}

// Blur implements tealayout.Focusable.
func (a *taggingRightAdapter) Blur() {
	a.focused = false
}

// currentBorderColor returns the border color based on focus state.
func (a *taggingRightAdapter) currentBorderColor() color.Color {
	if a.focused {
		return a.focusColor
	}
	return a.borderColor
}
