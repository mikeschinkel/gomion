package gomtui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/bubbletree"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// FileIntentNodeProvider implements bubbletree.NodeProvider for File nodes
type FileIntentNodeProvider struct {
	bubbletree.NodeProvider[bubbletree.File]
	intentionFunc func(dt.RelFilepath) gomion.FileIntent
}

// NewFileIntentNodeProvider creates a new file node provider with compact 2-space indentation
func NewFileIntentNodeProvider(intentionFunc func(dt.RelFilepath) gomion.FileIntent) *FileIntentNodeProvider {
	controls := bubbletree.TriangleExpanderControls
	//controls:= bubbletree.PlusExpanderControls
	//controls:= bubbletree.NoExpanderControls
	return &FileIntentNodeProvider{
		NodeProvider:  bubbletree.NewCompactNodeProvider[bubbletree.File](controls),
		intentionFunc: intentionFunc,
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

	return fmt.Sprintf("[%s]", renderRGBColor(disp.Key(), IntentColor(disp)))
}

// Style returns the lipgloss style based on intent and focus state
func (p *FileIntentNodeProvider) Style(node *bubbletree.FileNode, tree *bubbletree.Tree[bubbletree.File]) (style lipgloss.Style) {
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

	style = styleWithRGBColor(IntentColor(disp))
	if tree.IsFocusedNode(node) {
		// Use inverse video for better accessibility
		return style.Reverse(true)
	}

	// Use intent color for non-focused items
	return style
}
