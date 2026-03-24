package gomtui

import (
	"fmt"
	"log/slog"
	"strconv"

	"charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-tealeaves/teatree"
)

func teaMsgAttrs(msg tea.Msg) (attr slog.Attr) {
	km, ok := msg.(tea.KeyPressMsg)
	if !ok {
		attr = slog.String("msg_type", fmt.Sprintf("%T", msg))
		goto end
	}
	attr = slog.String("key_msg", km.String())
end:
	return attr
}

// clearScreenCmd forces a full terminal repaint. Bubble Tea v2's differential
// renderer does not fully clear stale content when transitioning between views
// with different widths. Batch this with any view transition (drill down/up,
// breadcrumb navigation) to prevent stale border/content artifacts.
func clearScreenCmd() tea.Msg {
	return tea.ClearScreen()
}

func appendCmd(cmds []tea.Cmd, cmd tea.Cmd) []tea.Cmd {
	if cmd == nil {
		goto end
	}
	if len(cmds) == 0 {
		cmds = []tea.Cmd{cmd}
		goto end
	}
	cmds = append(cmds, cmd)
end:
	return cmds
}

// expandUntilFilesVisible recursively expands directory nodes until leaf
// (file) nodes become visible. At each node: if all children are directories,
// expand and recurse. If any child is a leaf, expand this node (making files
// visible) but stop — don't recurse into sibling directories at this level.
func expandUntilFilesVisible[T any](node *teatree.Node[T]) {
	if !node.HasChildren() {
		return
	}

	// Check if any child is a leaf (file)
	hasLeaf := false
	for _, child := range node.Children() {
		if !child.HasChildren() {
			hasLeaf = true
			break
		}
	}

	node.SetExpanded(true)

	if hasLeaf {
		// Files visible at this level — stop recursing
		return
	}

	// All children are directories — recurse into each
	for _, child := range node.Children() {
		expandUntilFilesVisible(child)
	}
}

// toWords converts integers 0..1000 into English words in Title Case.
// Examples:
//
//	7   -> "Seven"
//	99  -> "Ninety Nine"
//	305 -> "Three Hundred Five"
//	1000-> "One Thousand"
//
// For values outside 0..1000, it returns strconv.Itoa(n).
func toWords(n int) string {
	if n < 0 || n > 1000 {
		return strconv.Itoa(n)
	}
	if n == 0 {
		return "Zero"
	}
	if n == 1000 {
		return "One Thousand"
	}

	ones := []string{
		"", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine",
	}
	teens := []string{
		"Ten", "Eleven", "Twelve", "Thirteen", "Fourteen",
		"Fifteen", "Sixteen", "Seventeen", "Eighteen", "Nineteen",
	}
	tens := []string{
		"", "", "Twenty", "Thirty", "Forty", "Fifty", "Sixty", "Seventy", "Eighty", "Ninety",
	}

	parts := make([]string, 0, 4)

	if n >= 100 {
		h := n / 100
		parts = append(parts, ones[h], "Hundred")
		n = n % 100
	}

	if n >= 20 {
		t := n / 10
		parts = append(parts, tens[t])
		n = n % 10
		if n > 0 {
			parts = append(parts, ones[n])
		}
	} else if n >= 10 {
		parts = append(parts, teens[n-10])
	} else if n > 0 {
		parts = append(parts, ones[n])
	}

	// join with single spaces (no deps)
	out := parts[0]
	for i := 1; i < len(parts); i++ {
		out += " " + parts[i]
	}
	return out
}
