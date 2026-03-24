package gomtui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// FileIntentKeyMap defines the key bindings for the FileIntent view
type FileIntentKeyMap struct {
	// Navigation & Control
	Back          key.Binding // esc - go back to previous view
	Save          key.Binding // ctrl+s - manual save
	TogglePane    key.Binding // tab - switch between left/right pane
	ReversePane   key.Binding // shift+tab - switch panes in reverse
	ApplyIgnore   key.Binding // alt+a - apply ignore/exclude intents
	Commits       key.Binding // enter - drill down to BatchAssignmentUI
	Verify        key.Binding // v - run verification (vet, test, lint)
	Refresh       key.Binding // ctrl+r - refresh table data

	// FileIntent keys (linked to gomion.FileIntent byte constants)
	Commit  key.Binding // c - mark file for commit
	Omit    key.Binding // o - omit file from commit
	Ignore  key.Binding // i - add to .gitignore
	Exclude key.Binding // x - add to .git/info/exclude
}

// DefaultFileIntentKeyMap returns the default key bindings for the FileIntent view
func DefaultFileIntentKeyMap() FileIntentKeyMap {
	return FileIntentKeyMap{
		Back: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back to commit targets"),
		),
		Save: key.NewBinding(
			key.WithKeys("ctrl+s"),
			key.WithHelp("ctrl+s", "save commit plan"),
		),
		TogglePane: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "switch pane"),
		),
		ReversePane: key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("shift+tab", "switch pane (reverse)"),
		),
		ApplyIgnore: key.NewBinding(
			key.WithKeys("alt+a"),
			key.WithHelp("alt+a", "apply ignore/exclude patterns"),
		),
		Commits: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "commits"),
		),
		Verify: key.NewBinding(
			key.WithKeys("v", "V"),
			key.WithHelp("v", "run verification"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("ctrl+r"),
			key.WithHelp("ctrl+r", "refresh table"),
		),

		// FileIntent keys - bridge to byte constants (case-insensitive)
		Commit: key.NewBinding(
			key.WithKeys(string(gomion.CommitIntent), strings.ToUpper(string(gomion.CommitIntent))),
			key.WithHelp("c", "mark for commit"),
		),
		Omit: key.NewBinding(
			key.WithKeys(string(gomion.OmitIntent), strings.ToUpper(string(gomion.OmitIntent))),
			key.WithHelp("o", "omit from commit"),
		),
		Ignore: key.NewBinding(
			key.WithKeys(string(gomion.GitIgnoreIntent), strings.ToUpper(string(gomion.GitIgnoreIntent))),
			key.WithHelp("i", "add to .gitignore"),
		),
		Exclude: key.NewBinding(
			key.WithKeys(string(gomion.GitExcludeIntent), strings.ToUpper(string(gomion.GitExcludeIntent))),
			key.WithHelp("x", "add to .git/info/exclude"),
		),
	}
}

// IntentFromKeyMsg extracts a FileIntent from a key message if it matches an intent key
func (k FileIntentKeyMap) IntentFromKeyMsg(msg tea.KeyPressMsg) (intent gomion.FileIntent, matched bool) {
	switch {
	case key.Matches(msg, k.Commit):
		return gomion.CommitIntent, true
	case key.Matches(msg, k.Omit):
		return gomion.OmitIntent, true
	case key.Matches(msg, k.Ignore):
		return gomion.GitIgnoreIntent, true
	case key.Matches(msg, k.Exclude):
		return gomion.GitExcludeIntent, true
	default:
		return gomion.UnspecifiedIntent, false
	}
}
