package gomtui

import "github.com/charmbracelet/bubbles/key"

// CommitTargetKeyMap defines the key bindings for the CommitTarget view
type CommitTargetKeyMap struct {
	Back   key.Binding // esc - go back
	Select key.Binding // enter - drill down to selected module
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
	}
}
