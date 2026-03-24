package gomtui

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// FileIntentNodeProvider implements teatree.NodeProvider for File nodes
type FileIntentNodeProvider struct {
	teatree.NodeProvider[teatree.File]
	intentionFunc func(dt.RelFilepath) gomion.FileIntent
	colors        GomionColors
}

// NewFileIntentNodeProvider creates a new file node provider with compact 2-space indentation
func NewFileIntentNodeProvider(intentionFunc func(dt.RelFilepath) gomion.FileIntent, colors GomionColors) *FileIntentNodeProvider {
	controls := teatree.TriangleExpanderControls
	//controls:= teatree.PlusExpanderControls
	//controls:= teatree.NoExpanderControls
	return &FileIntentNodeProvider{
		NodeProvider:  teatree.NewCompactNodeProvider[teatree.File](controls),
		intentionFunc: intentionFunc,
		colors:        colors,
	}
}

// Text returns the formatted display name (filename)
func (p *FileIntentNodeProvider) Text(node *FileIntentNode) string {
	// Use the node's name (which may have been set explicitly via SetName)
	// This allows us to rename the root node from "." to the module name
	return node.Name()
}

// Suffix returns the file intent suffix
func (p *FileIntentNodeProvider) Suffix(node *FileIntentNode) string {
	var disp gomion.FileIntent

	// Check if this is a directory (has children)
	if node.HasChildren() {
		// Directory - calculate display intent from children
		disp = CalculateDirectoryIntent(node, p.intentionFunc)
	} else {
		// File - look up stored intent
		path := node.Data().Path
		disp = p.intentionFunc(path)
	}

	return fmt.Sprintf("[%s]", p.colors.IntentColor(disp).Render(disp.Key()))
}

// Style returns the lipgloss style based on intent and focus state
func (p *FileIntentNodeProvider) Style(node *teatree.FileNode, tree *teatree.Tree[teatree.File]) (style lipgloss.Style) {
	var disp gomion.FileIntent

	// Check if this is a directory (has children)
	if node.HasChildren() {
		// Directory - calculate display intent from children
		disp = CalculateDirectoryIntent(node, p.intentionFunc)
	} else {
		// File - look up stored intent
		path := node.Data().Path
		disp = p.intentionFunc(path)
	}

	style = p.colors.IntentColor(disp).Foreground()
	if tree.IsFocusedNode(node) {
		// Use inverse video for better accessibility
		return style.Reverse(true)
	}

	// Use intent color for non-focused items
	return style
}
