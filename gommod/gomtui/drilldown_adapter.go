package gomtui

import (
	"image/color"

	"github.com/mikeschinkel/go-tealeaves/tealayout"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// drillDownAdapter wraps teatree.DrillDownModel to implement tealayout interfaces
// (ContentProvider, SetSizer, SizeHinter, Focusable) for use inside a
// TreeContentLayout. DrillDownModel is self-framed (renders its own border),
// so this adapter intentionally does NOT implement Styler.
type drillDownAdapter struct {
	model       *teatree.DrillDownModel[gompkg.GomionNodeData]
	borderColor color.Color
	focusColor  color.Color
}

// Content implements tealayout.ContentProvider.
func (a *drillDownAdapter) Content() string {
	return a.model.View().Content
}

// SetSize implements tealayout.SetSizer.
func (a *drillDownAdapter) SetSize(w, h int) {
	a.model.Width = w
	a.model.Height = h
}

// SizeHint implements tealayout.SizeHinter.
// Returns the desired width including DrillDownModel's own border chrome.
func (a *drillDownAdapter) SizeHint(availW, availH int) tealayout.SizeHint {
	desired := calculateDrillDownWidth(a.model)
	return tealayout.SizeHint{
		Desired: tealayout.Size{Width: desired, Height: availH},
		Max:     tealayout.Size{Width: -1, Height: -1},
	}
}

// Focus implements tealayout.Focusable.
func (a *drillDownAdapter) Focus() {
	a.model.BorderStyle = a.model.BorderStyle.BorderForeground(a.focusColor)
}

// Blur implements tealayout.Focusable.
func (a *drillDownAdapter) Blur() {
	a.model.BorderStyle = a.model.BorderStyle.BorderForeground(a.borderColor)
}

// calculateDrillDownWidth determines the width needed for a DrillDownModel
// based on the longest line in the path viewer.
//
// Width = max content line width + border chrome (2 for RoundedBorder).
// Content lines are measured to match DrillDownModel.View() format exactly:
//
//	Prompt:    " <prompt>"                → 1 + len(prompt)
//	Path item: " ▶ <name> " or "   <name> " → 4 + len(name)
func calculateDrillDownWidth(model *teatree.DrillDownModel[gompkg.GomionNodeData]) int {
	var maxLen int
	var lineLen int

	// Check prompt length: View() renders as " " + prompt
	if model.Prompt != "" {
		promptLen := 1 + len(model.Prompt)
		if promptLen > maxLen {
			maxLen = promptLen
		}
	}

	// Check each path item (prefix + name)
	// View() renders as: fmt.Sprintf(" %s%s ", prefix, name)
	// where prefix is "▶ " (2 display cols) or "  " (2 cols)
	// Total: 1 + 2 + len(name) + 1 = 4 + len(name)
	for _, node := range model.Path {
		lineLen = 4 + len(node.Name())
		if lineLen > maxLen {
			maxLen = lineLen
		}
	}

	// Add border chrome only (RoundedBorder = 2 columns, no padding)
	return maxLen + model.BorderStyle.GetHorizontalBorderSize()
}
