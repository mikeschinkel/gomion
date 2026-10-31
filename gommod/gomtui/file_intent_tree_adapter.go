package gomtui

import (
	"image/color"

	"github.com/mikeschinkel/go-tealeaves/tealayout"
)

// fileIntentTreeAdapter wraps FileIntentTreeModel to implement tealayout interfaces
// (ContentProvider, SetSizer, SizeHinter, Focusable) for use inside a
// TreeContentLayout. FileIntentTreeModel is self-framed, so this adapter
// intentionally does NOT implement Styler.
//
// The model field must be synced from FileIntentModel.FolderTree in View()
// before each layout.Render() call to handle BubbleTea value-copy semantics.
type fileIntentTreeAdapter struct {
	model       FileIntentTreeModel
	borderColor color.Color
	focusColor  color.Color
}

// Content implements tealayout.ContentProvider.
func (a *fileIntentTreeAdapter) Content() string {
	return a.model.View().Content
}

// SetSize implements tealayout.SetSizer.
func (a *fileIntentTreeAdapter) SetSize(w, h int) {
	a.model = a.model.SetSize(w, h)
}

// SizeHint implements tealayout.SizeHinter.
func (a *fileIntentTreeAdapter) SizeHint(availW, availH int) tealayout.SizeHint {
	desired := a.model.RequiredWidth()
	return tealayout.SizeHint{
		Desired: tealayout.Size{Width: desired, Height: availH},
		Max:     tealayout.Size{Width: -1, Height: -1},
	}
}

// Focus implements tealayout.Focusable.
func (a *fileIntentTreeAdapter) Focus() {
	a.model = a.model.SetBorderColor(a.focusColor)
}

// Blur implements tealayout.Focusable.
func (a *fileIntentTreeAdapter) Blur() {
	a.model = a.model.SetBorderColor(a.borderColor)
}
