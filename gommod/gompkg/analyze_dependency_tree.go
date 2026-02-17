package gompkg

import (
	"github.com/mikeschinkel/gomion/gommod/bubbledep"
)

// NodeMeta contains pre-computed information about a tree node
type NodeMeta struct {
	ReferenceCount int        `json:"reference_count,omitempty"` // How many nodes depend on this
	MaxDepth       int        `json:"max_depth,omitempty"`       // Longest path from this node to any leaf
	ModuleKind     TargetKind `json:"module_kind,omitempty"`     // Module kind: exe, lib, test, etc.
	ModuleKindSet  bool       `json:"module_kind_set,omitempty"` // True if ModuleKind has been set
}

// AnalyzeTree performs a complete analysis of the tree and returns metadata for each node
func AnalyzeTree(t *bubbledep.Tree, determineKind func(bubbledep.Node) (TargetKind, bool)) map[*bubbledep.Tree]*NodeMeta {
	meta := make(map[*bubbledep.Tree]*NodeMeta)

	// Pass 1: Calculate max depths (bottom-up)
	calculateDepths(t, meta)

	// Pass 2: Count references (top-down, tracking visited to handle shared dependencies)
	visited := make(map[*bubbledep.Tree]bool)
	countReferences(t, meta, visited)

	// Pass 3: Determine module kinds (if callback provided)
	if determineKind != nil {
		determineKinds(t, meta, determineKind)
	}

	return meta
}

// ensureMeta ensures a metadata entry exists for the given tree node and returns it
func ensureMeta(t *bubbledep.Tree, meta map[*bubbledep.Tree]*NodeMeta) *NodeMeta {
	if meta[t] == nil {
		meta[t] = &NodeMeta{}
	}
	return meta[t]
}

// calculateDepths computes MaxDepth for each node (bottom-up traversal)
func calculateDepths(t *bubbledep.Tree, meta map[*bubbledep.Tree]*NodeMeta) (maxDepth int) {
	var childDepth int
	var child *bubbledep.Tree
	var m *NodeMeta

	if t == nil {
		goto end
	}

	// Ensure meta entry exists
	m = ensureMeta(t, meta)

	// Base case: leaf node has depth 0
	if len(t.Children) == 0 {
		m.MaxDepth = 0
		maxDepth = 0
		goto end
	}

	// Recursive case: max of children's depths + 1
	maxDepth = 0
	for _, child = range t.Children {
		childDepth = calculateDepths(child, meta)
		if childDepth > maxDepth {
			maxDepth = childDepth
		}
	}
	maxDepth++
	m.MaxDepth = maxDepth

end:
	return maxDepth
}

// countReferences counts how many times each node is referenced in the tree
func countReferences(t *bubbledep.Tree, meta map[*bubbledep.Tree]*NodeMeta, visited map[*bubbledep.Tree]bool) {
	var child *bubbledep.Tree
	var m *NodeMeta

	if t == nil {
		goto end
	}

	// Skip if we've already visited this node in this traversal path
	if visited[t] {
		goto end
	}

	// Mark as visited for this path
	visited[t] = true

	// Ensure meta entry exists
	m = ensureMeta(t, meta)

	// Increment reference count
	m.ReferenceCount++

	// Recurse to children
	for _, child = range t.Children {
		countReferences(child, meta, visited)
	}

	// Unmark for backtracking (allows counting in different paths)
	visited[t] = false

end:
	return
}

// determineKinds sets ModuleKind for each node using the provided callback
func determineKinds(t *bubbledep.Tree, meta map[*bubbledep.Tree]*NodeMeta, determiner func(bubbledep.Node) (TargetKind, bool)) {
	var child *bubbledep.Tree
	var m *NodeMeta
	var kind TargetKind
	var ok bool

	if t == nil {
		goto end
	}

	// Ensure metadata entry exists
	m = ensureMeta(t, meta)

	// Use callback to determine kind
	kind, ok = determiner(t.Node)
	if ok {
		m.ModuleKind = kind
		m.ModuleKindSet = true
	}

	// Recurse to children
	for _, child = range t.Children {
		determineKinds(child, meta, determiner)
	}

end:
	return
}
