package gomtui

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// FileIntentTree wraps teatree. for hierarchical file display
type FileIntentTree struct {
	tree *teatree.Tree[teatree.File]
}

// NewFileIntentTree creates a new folder tree model from a flat list of files
func NewFileIntentTree(files []*teatree.File, rootName string, intentionFunc func(dt.RelFilepath) gomion.FileIntent, colors GomionColors) (m FileIntentTree) {

	// Build file tree from files
	// If rootName is provided, paths are prefixed (e.g., "go-dt/foo.go") to create
	// a single root node. The node's text field stores the real path for file I/O.
	var rootPath dt.PathSegment
	if rootName != "" {
		rootPath = dt.PathSegment(rootName)
	}

	nodes := teatree.BuildFileTree(files, teatree.BuildFileTreeArgs{
		RootPath: rootPath,
	})

	collapseFileTreeSingleChildDirs(nodes)

	// Expand directory-only levels until files are visible
	for _, node := range nodes {
		expandUntilFilesVisible(node)
	}

	// Create tree with custom provider
	tree := teatree.NewTree[teatree.File](nodes, &teatree.TreeArgs[teatree.File]{
		NodeProvider: NewFileIntentNodeProvider(intentionFunc, colors),
	})

	return FileIntentTree{tree: tree}
}

// NewEmptyFileIntentTree creates an empty tree with a message
func NewEmptyFileIntentTree(message string, width, height int, intentionFn func(dt.RelFilepath) gomion.FileIntent, colors GomionColors) FileIntentTree {
	// Create a single node with the message
	nodes := []*teatree.FileNode{
		teatree.NewNode("empty", message, teatree.File{
			Path: dt.RelFilepath(""),
		}),
	}
	tree := teatree.NewTree[teatree.File](nodes, &teatree.TreeArgs[teatree.File]{
		NodeProvider: NewFileIntentNodeProvider(intentionFn, colors),
	})

	return FileIntentTree{tree: tree}
}

// collapseFileTreeSingleChildDirs merges single-child directory chains into one node.
// e.g., dir "dtx" with sole child dir "test" becomes "dtx/test".
func collapseFileTreeSingleChildDirs(nodes []*teatree.Node[teatree.File]) {
	for _, node := range nodes {
		if !node.HasChildren() {
			continue
		}
		for {
			children := node.Children()
			if len(children) != 1 {
				break
			}
			child := children[0]
			if !child.HasChildren() {
				break
			}
			node.SetName(node.Name() + "/" + child.Name())
			data := node.Data()
			childData := child.Data()
			data.Path = childData.Path
			node.SetText(string(childData.Path))
			node.SetExpanded(child.IsExpanded() || node.IsExpanded())
			node.SetChildren(child.Children())
		}
		collapseFileTreeSingleChildDirs(node.Children())
	}
}

func (m FileIntentTree) HasTree() bool {
	return m.tree != nil
}

// SelectedFile returns the currently selected file/folder
func (m FileIntentTree) SelectedFile() *teatree.File {
	node := m.tree.FocusedNode()
	if node == nil {
		return nil
	}
	return node.Data()
}

// SelectedNode returns the currently selected node
func (m FileIntentTree) SelectedNode() *teatree.FileNode {
	return m.tree.FocusedNode()
}
