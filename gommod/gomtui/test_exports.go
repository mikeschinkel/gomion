//go:build test

package gomtui

import (
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// Test accessors for unexported fields, compiled only under build tag test
// so gomtui's test module (gomtui/test) can reach them.

func (m DiffPaneModel) GetCursorLine() int {
	return m.cursorLine
}

func (m *DiffPaneModel) SetCursorLine(line int) {
	m.cursorLine = line
}

func (m DiffPaneModel) IsFocused() bool {
	return m.focused
}

func (m DiffPaneModel) GetWidth() int {
	return m.width
}

func (m DiffPaneModel) GetHeight() int {
	return m.height
}

func (m DiffPaneModel) ViewportWidth() int {
	return m.viewport.Width()
}

func (m DiffPaneModel) ViewportHeight() int {
	return m.viewport.Height()
}

func (m DiffPaneModel) GetGutterChars() []rune {
	return m.gutterChars
}

// CommitTargetModel test accessors

// TestSetRoot injects a dependency tree root node for testing without Initialize().
func (m *CommitTargetModel) TestSetRoot(root *teatree.Node[gompkg.GomionNodeData]) {
	m.root = root
}
