package gomtui

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/bubbletree"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// FileIntentTree wraps bubbletree. for hierarchical file display
type FileIntentTree struct {
	tree *bubbletree.Tree[bubbletree.File]
}

// NewFileIntentTree creates a new folder tree model from a flat list of files
func NewFileIntentTree(files []*bubbletree.File, rootName string, intentionFunc func(dt.RelFilepath) gomion.FileIntent) (m FileIntentTree) {

	// Build file tree from files
	// If rootName is provided, paths are prefixed (e.g., "go-dt/foo.go") to create
	// a single root node. The node's text field stores the real path for file I/O.
	var rootPath dt.PathSegment
	if rootName != "" {
		rootPath = dt.PathSegment(rootName)
	}

	nodes := bubbletree.BuildFileTree(files, bubbletree.BuildFileTreeArgs{
		RootPath: rootPath,
	})

	// Expand first level by default
	for _, node := range nodes {
		if node.HasChildren() {
			node.SetExpanded(true)
		}
	}

	// Create tree with custom provider
	tree := bubbletree.NewTree[bubbletree.File](nodes, &bubbletree.TreeArgs[bubbletree.File]{
		NodeProvider: NewFileIntentNodeProvider(intentionFunc),
	})

	return FileIntentTree{tree: tree}
}

// NewEmptyFileIntentTree creates an empty tree with a message
func NewEmptyFileIntentTree(message string, width, height int, intentionFn func(dt.RelFilepath) gomion.FileIntent) FileIntentTree {
	// Create a single node with the message
	nodes := []*bubbletree.FileNode{
		bubbletree.NewNode("empty", message, bubbletree.File{
			Path: dt.RelFilepath(""),
		}),
	}
	tree := bubbletree.NewTree[bubbletree.File](nodes, &bubbletree.TreeArgs[bubbletree.File]{
		NodeProvider: NewFileIntentNodeProvider(intentionFn),
	})

	return FileIntentTree{tree: tree}
}

func (m FileIntentTree) HasTree() bool {
	return m.tree != nil
}

// SelectedFile returns the currently selected file/folder
func (m FileIntentTree) SelectedFile() *bubbletree.File {
	node := m.tree.FocusedNode()
	if node == nil {
		return nil
	}
	return node.Data()
}

// SelectedNode returns the currently selected node
func (m FileIntentTree) SelectedNode() *bubbletree.FileNode {
	return m.tree.FocusedNode()
}
