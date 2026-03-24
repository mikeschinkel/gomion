package gompkg

// TreeUIState holds UI state for the tree view that should be persisted across sessions.
// TODO: Is this not a gomtui
type TreeUIState struct {
	// ExpandedNodes maps node IDs to their expanded state (true = expanded)
	ExpandedNodes map[string]bool
	// FocusedNodeID is the ID of the node that had focus when state was saved
	FocusedNodeID string
}
