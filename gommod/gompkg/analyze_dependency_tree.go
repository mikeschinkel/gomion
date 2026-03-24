package gompkg

import (
	"github.com/mikeschinkel/go-tealeaves/teatree"
)

// NodeMeta contains pre-computed information about a tree node
type NodeMeta struct {
	ReferenceCount int        `json:"reference_count,omitempty"` // How many nodes depend on this
	MaxDepth       int        `json:"max_depth,omitempty"`       // Longest path from this node to any leaf
	ModuleKind     TargetKind `json:"module_kind,omitempty"`     // Module kind: exe, lib, test, etc.
	ModuleKindSet  bool       `json:"module_kind_set,omitempty"` // True if ModuleKind has been set
}

// AnalyzeTree performs a complete analysis of the tree and returns metadata for each node
func AnalyzeTree(t *teatree.Node[GomionNodeData], determineKind func(*teatree.Node[GomionNodeData]) (TargetKind, bool)) map[*teatree.Node[GomionNodeData]]*NodeMeta {
	meta := make(map[*teatree.Node[GomionNodeData]]*NodeMeta)

	// Pass 1: Calculate max depths (bottom-up, tracking visited to handle cycles)
	visited := make(map[*teatree.Node[GomionNodeData]]bool)
	calculateDepths(t, meta, visited)

	// Pass 2: Count references (top-down, tracking visited to handle shared dependencies)
	clear(visited)
	countReferences(t, meta, visited)

	// Pass 3: Determine module kinds (if callback provided)
	if determineKind != nil {
		clear(visited)
		determineKinds(t, meta, visited, determineKind)
	}

	return meta
}

// ensureMeta ensures a metadata entry exists for the given tree node and returns it
func ensureMeta(t *teatree.Node[GomionNodeData], meta map[*teatree.Node[GomionNodeData]]*NodeMeta) *NodeMeta {
	if meta[t] == nil {
		meta[t] = &NodeMeta{}
	}
	return meta[t]
}

// calculateDepths computes MaxDepth for each node (bottom-up traversal)
// Uses visited set to break cycles (shared nodes via dependency cache)
func calculateDepths(t *teatree.Node[GomionNodeData], meta map[*teatree.Node[GomionNodeData]]*NodeMeta, visited map[*teatree.Node[GomionNodeData]]bool) (maxDepth int) {
	var childDepth int
	var child *teatree.Node[GomionNodeData]
	var m *NodeMeta

	if t == nil {
		goto end
	}

	// Break cycles: skip nodes already being processed in this traversal path
	if visited[t] {
		goto end
	}
	visited[t] = true

	// Ensure meta entry exists
	m = ensureMeta(t, meta)

	// Base case: leaf node has depth 0
	if !t.HasChildren() {
		m.MaxDepth = 0
		maxDepth = 0
		goto done
	}

	// Recursive case: max of children's depths + 1
	maxDepth = 0
	for _, child = range t.Children() {
		childDepth = calculateDepths(child, meta, visited)
		if childDepth > maxDepth {
			maxDepth = childDepth
		}
	}
	maxDepth++
	m.MaxDepth = maxDepth

done:
	// Unmark for backtracking (allows visiting from different paths)
	visited[t] = false

end:
	return maxDepth
}

// countReferences counts how many times each node is referenced in the tree
func countReferences(t *teatree.Node[GomionNodeData], meta map[*teatree.Node[GomionNodeData]]*NodeMeta, visited map[*teatree.Node[GomionNodeData]]bool) {
	var child *teatree.Node[GomionNodeData]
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
	for _, child = range t.Children() {
		countReferences(child, meta, visited)
	}

	// Unmark for backtracking (allows counting in different paths)
	visited[t] = false

end:
	return
}

// determineKinds sets ModuleKind for each node using the provided callback
// Uses visited set to break cycles (shared nodes via dependency cache)
func determineKinds(t *teatree.Node[GomionNodeData], meta map[*teatree.Node[GomionNodeData]]*NodeMeta, visited map[*teatree.Node[GomionNodeData]]bool, determiner func(*teatree.Node[GomionNodeData]) (TargetKind, bool)) {
	var child *teatree.Node[GomionNodeData]
	var m *NodeMeta
	var kind TargetKind
	var ok bool

	if t == nil {
		goto end
	}

	// Break cycles: skip nodes already being processed in this traversal path
	if visited[t] {
		goto end
	}
	visited[t] = true

	// Ensure metadata entry exists
	m = ensureMeta(t, meta)

	// Use callback to determine kind
	kind, ok = determiner(t)
	if ok {
		m.ModuleKind = kind
		m.ModuleKindSet = true
	}

	// Recurse to children
	for _, child = range t.Children() {
		determineKinds(child, meta, visited, determiner)
	}

	// Unmark for backtracking (allows visiting from different paths)
	visited[t] = false

end:
	return
}
