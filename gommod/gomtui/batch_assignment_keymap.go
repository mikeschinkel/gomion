package gomtui

import "charm.land/bubbles/v2/key"

// BatchAssignmentKeyMap defines the key bindings for the BatchAssignment view
type BatchAssignmentKeyMap struct {
	// Navigation
	Exit         key.Binding // esc - exit back to FileIntentModel
	CycleFocus   key.Binding // tab - cycle focus between panes
	ToggleLayout key.Binding // alt+t - toggle between full view and code-only view

	// Actions
	AskAI       key.Binding // a/A - ask AI for assignment recommendations
	Reorganize  key.Binding // r/R - reorganize tree based on current assignments
	SwitchBatch key.Binding // alt+a - switch to different batch
	NewGroup    key.Binding // n - create new commit group

	// Commit message editing (when CommitGroup selected)
	EditMessage     key.Binding // e - edit commit message
	SelectMessage   key.Binding // m - open message selector modal
	GenerateMessage key.Binding // g - generate commit message via AI
	Commit          key.Binding // c - execute commit
	CopyMessages    key.Binding // ctrl+c - copy all messages to clipboard
	PasteMessage    key.Binding // ctrl+v - paste message from clipboard

	// Tree pane navigation (when tree focused)
	TreeUp       key.Binding // ↑ - move up in tree
	TreeDown     key.Binding // ↓ - move down in tree
	TreeExpand   key.Binding // → or enter - expand node
	TreeCollapse key.Binding // ← - collapse node
	ResetTree    key.Binding // alt+r - reset tree expansion to smart defaults

	// Code pane navigation and selection (when code focused)
	CodeUp         key.Binding // ↑ - move cursor up
	CodeDown       key.Binding // ↓ - move cursor down
	CodeSelectUp   key.Binding // shift+↑ - extend selection up
	CodeSelectDown key.Binding // shift+↓ - extend selection down
	CodeSelectAll  key.Binding // ctrl+a - toggle block selection
	CodePageUp     key.Binding // pgup/ctrl+b - page up
	CodePageDown   key.Binding // pgdown/ctrl+f - page down
	CodeGoToTop    key.Binding // ctrl+home/g - go to top
	CodeGoToBottom key.Binding // ctrl+end/G - go to bottom

	// Code pane horizontal scrolling
	ScrollLeft  key.Binding // ← - scroll left
	ScrollRight key.Binding // → - scroll right
	ScrollHome  key.Binding // home - jump to column 0
	ScrollEnd   key.Binding // end - jump to end of longest line

	// Line assignment keys (when code pane focused)
	// Plain numbers assign cursor line (or Shift+arrow selection)
	AssignLineGroup1 key.Binding // 1 - assign cursor line to group 1
	AssignLineGroup2 key.Binding // 2 - assign cursor line to group 2
	AssignLineGroup3 key.Binding // 3 - assign cursor line to group 3
	AssignLineGroup4 key.Binding // 4 - assign cursor line to group 4
	AssignLineGroup5 key.Binding // 5 - assign cursor line to group 5
	AssignLineGroup6 key.Binding // 6 - assign cursor line to group 6
	AssignLineGroup7 key.Binding // 7 - assign cursor line to group 7
	AssignLineGroup8 key.Binding // 8 - assign cursor line to group 8
	UnassignLine     key.Binding // 0 - unassign cursor line

	// Block assignment keys (Alt+number assigns entire current block)
	AssignBlockGroup1 key.Binding // alt+1 - assign current block to group 1
	AssignBlockGroup2 key.Binding // alt+2 - assign current block to group 2
	AssignBlockGroup3 key.Binding // alt+3 - assign current block to group 3
	AssignBlockGroup4 key.Binding // alt+4 - assign current block to group 4
	AssignBlockGroup5 key.Binding // alt+5 - assign current block to group 5
	AssignBlockGroup6 key.Binding // alt+6 - assign current block to group 6
	AssignBlockGroup7 key.Binding // alt+7 - assign current block to group 7
	AssignBlockGroup8 key.Binding // alt+8 - assign current block to group 8
	UnassignBlock     key.Binding // alt+0 - unassign current block
	// Note: Double-tap Alt+n assigns ALL blocks in file to group n
	// Double-tap Alt+0 clears all assignments in file
}

// DefaultBatchAssignmentKeyMap returns the default key bindings for the BatchAssignment view
func DefaultBatchAssignmentKeyMap() BatchAssignmentKeyMap {
	return BatchAssignmentKeyMap{
		// Navigation
		Exit: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back"),
		),
		CycleFocus: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "cycle focus"),
		),
		ToggleLayout: key.NewBinding(
			key.WithKeys("l", "L"),
			key.WithHelp("l", "toggle layout"),
		),

		// Actions
		AskAI: key.NewBinding(
			key.WithKeys("a", "A"),
			key.WithHelp("a", "assignment recs"),
		),
		Reorganize: key.NewBinding(
			key.WithKeys("r", "R"),
			key.WithHelp("r", "reorganize"),
		),
		SwitchBatch: key.NewBinding(
			key.WithKeys("b", "B"),
			key.WithHelp("b", "switch batch"),
		),
		NewGroup: key.NewBinding(
			key.WithKeys("n", "N"),
			key.WithHelp("n", "new group"),
		),

		// Commit message editing (when CommitGroup selected)
		EditMessage: key.NewBinding(
			key.WithKeys("e", "E"),
			key.WithHelp("e", "edit message"),
		),
		SelectMessage: key.NewBinding(
			key.WithKeys("m", "M"),
			key.WithHelp("m", "messages"),
		),
		GenerateMessage: key.NewBinding(
			key.WithKeys("g"),
			key.WithHelp("g", "gen msg"),
		),
		Commit: key.NewBinding(
			key.WithKeys("c", "C"),
			key.WithHelp("c", "commit"),
		),
		CopyMessages: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "copy all messages"),
		),
		PasteMessage: key.NewBinding(
			key.WithKeys("ctrl+v"),
			key.WithHelp("ctrl+v", "paste message"),
		),

		// Tree pane navigation
		TreeUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "move up"),
		),
		TreeDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "move down"),
		),
		TreeExpand: key.NewBinding(
			key.WithKeys("right", "l", "enter"),
			key.WithHelp("→/l/enter", "expand"),
		),
		TreeCollapse: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←/h", "collapse"),
		),
		ResetTree: key.NewBinding(
			key.WithKeys("alt+r"),
			key.WithHelp("alt+r", "reset tree"),
		),

		// Code pane navigation and selection
		CodeUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "move up"),
		),
		CodeDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "move down"),
		),
		CodeSelectUp: key.NewBinding(
			key.WithKeys("shift+up"),
			key.WithHelp("shift+↑", "select up"),
		),
		CodeSelectDown: key.NewBinding(
			key.WithKeys("shift+down"),
			key.WithHelp("shift+↓", "select down"),
		),
		CodeSelectAll: key.NewBinding(
			key.WithKeys("ctrl+a"),
			key.WithHelp("ctrl+a", "toggle block select"),
		),
		CodePageUp: key.NewBinding(
			key.WithKeys("pgup", "ctrl+b", "ctrl+u"),
			key.WithHelp("pgup/ctrl+b/u", "page up"),
		),
		CodePageDown: key.NewBinding(
			key.WithKeys("pgdown", "ctrl+f", "ctrl+d"),
			key.WithHelp("pgdn/ctrl+f/d", "page down"),
		),
		CodeGoToTop: key.NewBinding(
			key.WithKeys("cmd+up", "alt+up", "ctrl+home", "g"),
			key.WithHelp("cmd/alt+↑/g", "go to top"),
		),
		CodeGoToBottom: key.NewBinding(
			key.WithKeys("cmd+down", "alt+down", "ctrl+end", "G"),
			key.WithHelp("cmd/alt+↓/G", "go to bottom"),
		),

		// Code pane horizontal scrolling
		ScrollLeft: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←/h", "scroll left"),
		),
		ScrollRight: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "scroll right"),
		),
		ScrollHome: key.NewBinding(
			key.WithKeys("home"),
			key.WithHelp("home", "start of line"),
		),
		ScrollEnd: key.NewBinding(
			key.WithKeys("end"),
			key.WithHelp("end", "end of line"),
		),

		// Line assignment keys (plain numbers assign cursor line)
		AssignLineGroup1: key.NewBinding(
			key.WithKeys("1"),
			key.WithHelp("1", "line → group 1"),
		),
		AssignLineGroup2: key.NewBinding(
			key.WithKeys("2"),
			key.WithHelp("2", "line → group 2"),
		),
		AssignLineGroup3: key.NewBinding(
			key.WithKeys("3"),
			key.WithHelp("3", "line → group 3"),
		),
		AssignLineGroup4: key.NewBinding(
			key.WithKeys("4"),
			key.WithHelp("4", "line → group 4"),
		),
		AssignLineGroup5: key.NewBinding(
			key.WithKeys("5"),
			key.WithHelp("5", "line → group 5"),
		),
		AssignLineGroup6: key.NewBinding(
			key.WithKeys("6"),
			key.WithHelp("6", "line → group 6"),
		),
		AssignLineGroup7: key.NewBinding(
			key.WithKeys("7"),
			key.WithHelp("7", "line → group 7"),
		),
		AssignLineGroup8: key.NewBinding(
			key.WithKeys("8"),
			key.WithHelp("8", "line → group 8"),
		),
		UnassignLine: key.NewBinding(
			key.WithKeys("0"),
			key.WithHelp("0", "unassign line"),
		),

		// Block assignment keys (Alt+number assigns entire current block)
		AssignBlockGroup1: key.NewBinding(
			key.WithKeys("alt+1"),
			key.WithHelp("alt+1", "block → group 1"),
		),
		AssignBlockGroup2: key.NewBinding(
			key.WithKeys("alt+2"),
			key.WithHelp("alt+2", "block → group 2"),
		),
		AssignBlockGroup3: key.NewBinding(
			key.WithKeys("alt+3"),
			key.WithHelp("alt+3", "block → group 3"),
		),
		AssignBlockGroup4: key.NewBinding(
			key.WithKeys("alt+4"),
			key.WithHelp("alt+4", "block → group 4"),
		),
		AssignBlockGroup5: key.NewBinding(
			key.WithKeys("alt+5"),
			key.WithHelp("alt+5", "block → group 5"),
		),
		AssignBlockGroup6: key.NewBinding(
			key.WithKeys("alt+6"),
			key.WithHelp("alt+6", "block → group 6"),
		),
		AssignBlockGroup7: key.NewBinding(
			key.WithKeys("alt+7"),
			key.WithHelp("alt+7", "block → group 7"),
		),
		AssignBlockGroup8: key.NewBinding(
			key.WithKeys("alt+8"),
			key.WithHelp("alt+8", "block → group 8"),
		),
		UnassignBlock: key.NewBinding(
			key.WithKeys("alt+0"),
			key.WithHelp("alt+0", "unassign block (2x=all)"),
		),
		// Note: Double-tap Alt+n assigns ALL blocks in file to group n
	}
}
