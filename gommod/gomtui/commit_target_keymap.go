package gomtui

import "charm.land/bubbles/v2/key"

// CommitTargetKeyMap defines the key bindings for the CommitTarget view
type CommitTargetKeyMap struct {
	Back       key.Binding // esc - go back
	Select     key.Binding // enter - drill down to selected module
	TogglePane key.Binding // tab - switch focus between panes
}

// DefaultCommitTargetKeyMap returns the default key bindings for the CommitTarget view
func DefaultCommitTargetKeyMap() CommitTargetKeyMap {
	return CommitTargetKeyMap{
		Back: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back"),
		),
		Select: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select module"),
		),
		TogglePane: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "switch pane"),
		),
	}
}
