package gomtui

import "charm.land/bubbles/v2/key"

// CommitMessageEditorKeyMap defines the key bindings for the commit message editor
type CommitMessageEditorKeyMap struct {
	// Read-only mode keys
	Edit     key.Binding // e - enter edit mode
	Messages key.Binding // m - open message selector
	Commit   key.Binding // c - execute commit

	// Edit mode keys
	NextField key.Binding // tab - move to next field (type → subject → body)
	PrevField key.Binding // shift+tab - move to previous field
	Save      key.Binding // ctrl+s/alt+s - save changes
	Cancel    key.Binding // esc - cancel edit (preserves unsaved text)
	Clear     key.Binding // alt+c - clear both fields
}

// DefaultCommitMessageEditorKeyMap returns the default key bindings for the commit message editor
func DefaultCommitMessageEditorKeyMap() CommitMessageEditorKeyMap {
	return CommitMessageEditorKeyMap{
		// Read-only mode
		Edit: key.NewBinding(
			key.WithKeys("e", "E"),
			key.WithHelp("e", "edit message"),
		),
		Messages: key.NewBinding(
			key.WithKeys("m", "M"),
			key.WithHelp("m", "messages"),
		),
		Commit: key.NewBinding(
			key.WithKeys("c", "C"),
			key.WithHelp("c", "commit"),
		),

		// Edit mode
		NextField: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "next field"),
		),
		PrevField: key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("shift+tab", "prev field"),
		),
		Save: key.NewBinding(
			key.WithKeys("ctrl+s", "alt+s"),
			key.WithHelp("ctrl+s", "save"),
		),
		Cancel: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "cancel"),
		),
		Clear: key.NewBinding(
			key.WithKeys("alt+c"),
			key.WithHelp("alt+c", "clear"),
		),
	}
}
