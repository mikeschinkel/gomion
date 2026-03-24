package gomtui

import "charm.land/bubbles/v2/key"

// TaggingKeyMap defines the key bindings for the Tagging view
type TaggingKeyMap struct {
	// Navigation
	Back       key.Binding // esc - go back to CommitTargetUI
	ScrollUp   key.Binding // ↑ - scroll commit list up
	ScrollDown key.Binding // ↓ - scroll commit list down
	PageUp     key.Binding // pgup - page up in commit list
	PageDown   key.Binding // pgdn - page down in commit list

	// Actions
	CreateTag key.Binding // t - create tag (opens confirmation modal)
	PushTag   key.Binding // p - push tag to remote
	EditMsg   key.Binding // e - edit tag message

	// Pane focus
	CycleFocus   key.Binding // tab - switch pane focus
	ToggleLayout key.Binding // l - cycle layout: split / meta / diff

	// Content pane scrolling (when right pane focused)
	Home key.Binding // home - scroll to top
	End  key.Binding // end - scroll to bottom

	// Annotations
	AnnotateBreaking    key.Binding // b - mark commit as breaking
	AnnotateNonBreaking key.Binding // f - mark commit as non-breaking (f = "fine")
	ClearAnnotation     key.Binding // space - clear annotation
	ToggleHide          key.Binding // h, s - toggle hide annotated commits
}

// DefaultTaggingKeyMap returns the default key bindings for the Tagging view
func DefaultTaggingKeyMap() TaggingKeyMap {
	return TaggingKeyMap{
		Back: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back"),
		),
		ScrollUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "scroll up"),
		),
		ScrollDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "scroll down"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup", "ctrl+b"),
			key.WithHelp("pgup", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown", "ctrl+f"),
			key.WithHelp("pgdn", "page down"),
		),
		CreateTag: key.NewBinding(
			key.WithKeys("t", "T"),
			key.WithHelp("t", "create tag"),
		),
		PushTag: key.NewBinding(
			key.WithKeys("p", "P"),
			key.WithHelp("p", "push tag"),
		),
		EditMsg: key.NewBinding(
			key.WithKeys("e", "E"),
			key.WithHelp("e", "edit message"),
		),
		CycleFocus: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "switch pane"),
		),
		ToggleLayout: key.NewBinding(
			key.WithKeys("l", "L"),
			key.WithHelp("l", "cycle layout"),
		),
		Home: key.NewBinding(
			key.WithKeys("home"),
			key.WithHelp("home", "top"),
		),
		End: key.NewBinding(
			key.WithKeys("end"),
			key.WithHelp("end", "bottom"),
		),
		AnnotateBreaking: key.NewBinding(
			key.WithKeys("b", "B"),
			key.WithHelp("b", "mark breaking"),
		),
		AnnotateNonBreaking: key.NewBinding(
			key.WithKeys("f", "F"),
			key.WithHelp("f", "mark non-breaking"),
		),
		ClearAnnotation: key.NewBinding(
			key.WithKeys(" ", "-"),
			key.WithHelp("space", "clear annotation"),
		),
		ToggleHide: key.NewBinding(
			key.WithKeys("h", "H", "s", "S"),
			key.WithHelp("h/s", "toggle hide annotated"),
		),
	}
}
