package gomtui

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/bubbletree"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

type FileIntentNode = bubbletree.FileNode

// getChildFiles extracts File pointers from a tree node's direct children.
// Filters out folders (nodes with children) and returns only files.
// Used to get the list of files to display in directory table.

type NodeChildrenGetter[T any] interface {
	Children() []*bubbletree.Node[T]
}

func GetNodeChildData[T any](getter NodeChildrenGetter[T]) (datum []*T) {
	if getter == nil {
		return nil
	}
	children := getter.Children()
	datum = make([]*T, 0, len(children))
	for _, child := range children {
		// Skip folders - only include leaf nodes (files)
		if !child.HasChildren() {
			data := child.Data()
			if data != nil {
				datum = append(datum, data)
			}
		}
	}
	return datum
}

// GetAllDescendantPaths recursively collects all FILE paths under a node
// (EXCLUDES the node itself if it's a directory)
// Used for cascading intent changes to all files in a directory
func GetAllDescendantPaths(node *FileIntentNode) []dt.RelFilepath {
	if node == nil {
		return nil
	}

	var paths []dt.RelFilepath

	// Only add this node's path if it's a FILE (no children)
	// Skip directory nodes - we never store directories in commit plan
	if !node.HasChildren() {
		data := node.Data()
		if data != nil {
			paths = append(paths, data.Path)
		}
	}

	// Recursively add all children's paths
	if node.HasChildren() {
		for _, child := range node.Children() {
			childPaths := GetAllDescendantPaths(child)
			paths = append(paths, childPaths...)
		}
	}

	return paths
}

// CalculateDirectoryIntent computes display intent for a directory
// based on its descendant files' intentions.
//
// Returns:
// - MixedIntent if children have different intentions
// - Uniform intent (CommitIntent, OmitIntent, etc.) if all children have same intent
// - UnspecifiedIntent if directory is empty or has no file descendants
func CalculateDirectoryIntent(
	node *FileIntentNode,
	intentionFunc func(dt.RelFilepath) gomion.FileIntent,
) gomion.FileIntent {
	if node == nil || !node.HasChildren() {
		// Not a directory or leaf node - return unspecified
		return gomion.UnspecifiedIntent
	}

	// Collect all descendant file paths (excludes directories)
	filePaths := GetAllDescendantPaths(node)

	if len(filePaths) == 0 {
		// Empty directory (no file descendants)
		return gomion.UnspecifiedIntent
	}

	// Get intent of first file
	firstDisp := intentionFunc(filePaths[0])

	// Check if all files have same intent
	for _, path := range filePaths[1:] {
		if intentionFunc(path) != firstDisp {
			// Found different intent - it's mixed
			return gomion.MixedIntent
		}
	}

	// All files have same intent
	return firstDisp
}
