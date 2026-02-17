package gomtui

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"sort"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/bubbletree"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// BatchAssignmentTreeModel wraps bubbletree.Model for hierarchical file display in batch assignment
type BatchAssignmentTreeModel struct {
	model      bubbletree.Model[BatchAssignmentNodeData]
	viewMode   gompkg.ReviewViewMode
	review     *gompkg.CommitReview
	fileBlocks map[dt.RelFilepath]*gompkg.FileBlockInfo // Reference to parent's fileBlocks for divergence detection
	width      int                                      // Stored width for preserving during rebuild
	height     int
	Logger     *slog.Logger
}

// NewBatchAssignmentTreeModel creates a new batch assignment tree model
func NewBatchAssignmentTreeModel(review *gompkg.CommitReview, files []dt.RelFilepath, height int, logger *slog.Logger, fileBlocks map[dt.RelFilepath]*gompkg.FileBlockInfo) (m BatchAssignmentTreeModel) {
	m = BatchAssignmentTreeModel{
		viewMode:   review.ViewMode,
		review:     review,
		fileBlocks: fileBlocks,
		height:     height,
		Logger:     logger,
	}

	m = m.rebuildTree(files)
	m.model = m.model.SetSize(0, height)

	return m
}

// SetViewMode switches the view mode and rebuilds the tree
func (m BatchAssignmentTreeModel) SetViewMode(mode gompkg.ReviewViewMode) BatchAssignmentTreeModel {
	m.viewMode = mode
	m.review.ViewMode = mode

	files := m.getAllFiles()
	m = m.rebuildTree(files)

	return m
}

// SetFileBlocks updates the fileBlocks reference and rebuilds the tree.
// Call this when fileBlocks is updated to refresh divergence indicators.
func (m BatchAssignmentTreeModel) SetFileBlocks(fileBlocks map[dt.RelFilepath]*gompkg.FileBlockInfo) BatchAssignmentTreeModel {
	m.fileBlocks = fileBlocks
	files := m.getAllFiles()
	m = m.rebuildTree(files)
	return m
}

// UpdateDivergenceIndicators updates the DivergentGroups field on existing file nodes
// without rebuilding the tree structure. This preserves expanded/collapsed state and focus.
// Call this after assignment changes to refresh visual indicators.
func (m BatchAssignmentTreeModel) UpdateDivergenceIndicators(fileBlocks map[dt.RelFilepath]*gompkg.FileBlockInfo) BatchAssignmentTreeModel {
	m.fileBlocks = fileBlocks

	// Walk all nodes in the tree and update divergence indicators for file nodes
	tree := m.model.Tree()
	if tree == nil {
		return m
	}

	for _, rootNode := range tree.Nodes() {
		m.updateNodeDivergence(rootNode)
	}

	return m
}

// updateNodeDivergence recursively updates DivergentGroups on file nodes
func (m BatchAssignmentTreeModel) updateNodeDivergence(node *bubbletree.Node[BatchAssignmentNodeData]) {
	data := node.Data()

	if data.Kind == BANodeFile {
		// Use the GroupID stored in the node data (set when tree was built)
		// This is the actual tree position, not the batch structure
		treeGroupID := data.GroupID

		// Calculate divergent groups from fileBlocks
		var divergentGroups []int
		if m.fileBlocks != nil {
			if blockInfo, ok := m.fileBlocks[data.FilePath]; ok {
				divergentGroups = blockInfo.GetDivergentGroups(treeGroupID)
				// Sort for consistent display order
				sort.Ints(divergentGroups)
			}
		}

		// Update in place
		data.DivergentGroups = divergentGroups
	}

	// Recurse into children
	for _, child := range node.Children() {
		m.updateNodeDivergence(child)
	}
}

// rebuildTree rebuilds the tree using commit-first view
func (m BatchAssignmentTreeModel) rebuildTree(files []dt.RelFilepath) BatchAssignmentTreeModel {
	var nodes []*bubbletree.Node[BatchAssignmentNodeData]

	// Always use commit-first view (file-first view removed)
	batch := m.review.ActiveBatch()
	if batch != nil {
		nodes = m.buildCommitFirstTree(batch)
	}

	provider := NewBatchAssignmentNodeProvider(m.review, m.viewMode)
	tree := bubbletree.NewTree(nodes, &bubbletree.TreeArgs[BatchAssignmentNodeData]{
		NodeProvider: provider,
	})

	m.model = bubbletree.NewModel(tree, m.height)

	// Restore stored width if we have one (preserves size through rebuild)
	if m.width > 0 {
		m.model = m.model.SetSize(m.width, m.height)
	}

	return m
}

// buildCommitFirstTree creates tree grouped by commit groups
func (m BatchAssignmentTreeModel) buildCommitFirstTree(batch *gompkg.CommitBatch) (nodes []*bubbletree.Node[BatchAssignmentNodeData]) {
	// Create synthetic root for proper tree depth (same pattern as buildFileFirstTree)
	// This ensures groupNodes have parent pointers so AncestorIsLastChild() works correctly
	syntheticRoot := bubbletree.NewNode(".", ".", BatchAssignmentNodeData{
		Kind:     BANodeDirectory,
		FilePath: ".",
	})

	// Count non-empty groups to decide on initial expand state
	nonEmptyGroupCount := 0
	for _, group := range batch.Groups {
		if len(m.getFilesForGroup(group)) > 0 {
			nonEmptyGroupCount++
		}
	}

	// Add commit groups that have files assigned (skip empty groups)
	for _, group := range batch.Groups {
		files := m.getFilesForGroup(group)
		if len(files) == 0 {
			continue // Skip empty groups
		}

		groupNode := bubbletree.NewNode(
			fmt.Sprintf("group-%d", group.ID),
			fmt.Sprintf("%d. %s", group.ID, group.Name),
			BatchAssignmentNodeData{
				Kind:      BANodeCommitGroup,
				GroupID:   group.ID,
				GroupName: group.Name,
			},
		)

		children := m.buildFileTreeNodes(groupNode, files, group.ID)
		groupNode.SetChildren(children)

		// Auto-expand if only one group, otherwise start collapsed
		// so users see high-level commit themes first
		groupNode.SetExpanded(nonEmptyGroupCount == 1)

		syntheticRoot.AddChild(groupNode)
	}

	// Add "Not Assigned" pseudo-group if there are unassigned files
	unassignedFiles := m.getUnassignedFiles(batch)
	if len(unassignedFiles) > 0 {
		unassignedNode := bubbletree.NewNode(
			"group-unassigned",
			"Not Assigned",
			BatchAssignmentNodeData{
				Kind:      BANodeUnassigned,
				GroupID:   0, // 0 = unassigned
				GroupName: "Not Assigned",
			},
		)

		children := m.buildFileTreeNodes(unassignedNode, unassignedFiles, 0)
		unassignedNode.SetChildren(children)
		unassignedNode.SetExpanded(true) // Start expanded so users see unassigned files

		syntheticRoot.AddChild(unassignedNode)
	}

	// Return children of synthetic root (groupNodes now have proper parent pointers)
	return syntheticRoot.Children()
}

// buildFileTreeNodes builds a file/directory tree under the given parent.
// parentGroupID is the commit group this tree belongs to (0 for unassigned).
// Used to detect divergent assignments (blocks assigned to other groups).
// Node IDs are prefixed with group ID to ensure uniqueness across groups.
func (m BatchAssignmentTreeModel) buildFileTreeNodes(parent *bubbletree.Node[BatchAssignmentNodeData], files []dt.RelFilepath, parentGroupID int) (nodes []*bubbletree.Node[BatchAssignmentNodeData]) {
	if len(files) == 0 {
		return []*bubbletree.Node[BatchAssignmentNodeData]{}
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i] < files[j]
	})

	// Helper to create group-prefixed node ID
	makeNodeID := func(path string) string {
		return fmt.Sprintf("g%d:%s", parentGroupID, path)
	}

	nodeMap := make(map[string]*bubbletree.Node[BatchAssignmentNodeData])
	nodeMap["."] = parent

	for _, file := range files {
		if file == "" {
			continue
		}

		segments := file.Split("/")
		currentPath := ""

		for i := 0; i < len(segments)-1; i++ {
			segment := segments[i]
			switch {
			case currentPath == "":
				currentPath = string(segment)
			default:
				currentPath = currentPath + "/" + string(segment)
			}

			_, exists := nodeMap[currentPath]
			if exists {
				continue
			}

			dirNode := bubbletree.NewNode(
				makeNodeID(currentPath),
				filepath.Base(currentPath),
				BatchAssignmentNodeData{
					Kind:     BANodeDirectory,
					FilePath: dt.RelFilepath(currentPath),
					GroupID:  parentGroupID,
				},
			)
			dirNode.SetText(currentPath)

			parentPath := filepath.Dir(currentPath)
			if parentPath == "" {
				parentPath = "."
			}
			parentNode := nodeMap[parentPath]
			parentNode.AddChild(dirNode)
			nodeMap[currentPath] = dirNode
		}

		// Calculate divergent groups for this file
		var divergentGroups []int
		if m.fileBlocks != nil {
			if blockInfo, ok := m.fileBlocks[file]; ok {
				divergentGroups = blockInfo.GetDivergentGroups(parentGroupID)
				// Sort for consistent display order
				sort.Ints(divergentGroups)
			}
		}

		fileNode := bubbletree.NewNode(
			makeNodeID(string(file)),
			string(file.Base()),
			BatchAssignmentNodeData{
				Kind:            BANodeFile,
				FilePath:        file,
				GroupID:         parentGroupID, // Store the tree group for divergence calculation
				DivergentGroups: divergentGroups,
			},
		)
		fileNode.SetText(string(file))
		fileNode.SetExpanded(false)

		parentPath := file.Dir()
		if parentPath == "" {
			parentPath = "."
		}
		parentNode := nodeMap[string(parentPath)]
		parentNode.AddChild(fileNode)
	}

	return parent.Children()
}

// getFilesForGroup returns ALL files assigned to this group.
// Files stay in their assigned group even if their blocks point to other groups.
// Block-level assignments are tracked separately for divergence indicators.
func (m BatchAssignmentTreeModel) getFilesForGroup(group *gompkg.CommitGroup) (files []dt.RelFilepath) {
	files = make([]dt.RelFilepath, 0, len(group.Assignments))
	for _, assignment := range group.Assignments {
		files = append(files, assignment.FilePath)
	}
	return files
}

// getUnassignedFiles returns files that are not in any group's Assignments list.
// These are files in fileBlocks that haven't been assigned a home group yet.
func (m BatchAssignmentTreeModel) getUnassignedFiles(batch *gompkg.CommitBatch) (files []dt.RelFilepath) {
	// Collect all files that have a home group (are in some group's Assignments)
	filesWithHomeGroup := make(map[dt.RelFilepath]bool)

	for _, group := range batch.Groups {
		for _, assignment := range group.Assignments {
			filesWithHomeGroup[assignment.FilePath] = true
		}
	}

	// Find files in fileBlocks that don't have a home group
	for path := range m.fileBlocks {
		if !filesWithHomeGroup[path] {
			files = append(files, path)
		}
	}

	return files
}

// getAllFiles returns all files from the review
func (m BatchAssignmentTreeModel) getAllFiles() (files []dt.RelFilepath) {
	batch := m.review.ActiveBatch()
	if batch == nil {
		return []dt.RelFilepath{}
	}

	fileSet := make(map[dt.RelFilepath]bool)
	for _, group := range batch.Groups {
		for _, assignment := range group.Assignments {
			fileSet[assignment.FilePath] = true
		}
	}

	files = make([]dt.RelFilepath, 0, len(fileSet))
	for file := range fileSet {
		files = append(files, file)
	}

	return files
}

// fileMove represents a file that needs to be moved from one group to another
type fileMove struct {
	filePath    dt.RelFilepath
	fromGroupID int
	toGroupID   int
	fileNode    *bubbletree.Node[BatchAssignmentNodeData]
}

// ReorganizeInPlace moves files to their dominant groups without rebuilding the tree.
// Returns the number of files moved.
func (m BatchAssignmentTreeModel) ReorganizeInPlace() (BatchAssignmentTreeModel, int) {
	tree := m.model.Tree()
	if tree == nil {
		return m, 0
	}

	batch := m.review.ActiveBatch()
	if batch == nil {
		return m, 0
	}

	// Build map of group ID to group node
	groupNodes := make(map[int]*bubbletree.Node[BatchAssignmentNodeData])
	for _, node := range tree.Nodes() {
		data := node.Data()
		if data.Kind == BANodeCommitGroup || data.Kind == BANodeUnassigned {
			groupNodes[data.GroupID] = node
		}
	}

	// Collect files that need to move
	var moves []fileMove

	// Walk tree to find files with divergent assignments
	for _, rootNode := range tree.Nodes() {
		m.collectFileMoves(rootNode, &moves)
	}

	if len(moves) == 0 {
		return m, 0
	}

	// Execute moves
	for _, move := range moves {
		m.moveFileNode(move.fileNode, move.fromGroupID, move.toGroupID, groupNodes)
	}

	// Clear divergence indicators on all moved files (they're now in correct groups)
	for _, move := range moves {
		// Find the file node in its new location
		newNodeID := fmt.Sprintf("g%d:%s", move.toGroupID, move.filePath)
		if newNode := tree.FindByID(newNodeID); newNode != nil {
			data := newNode.Data()
			data.DivergentGroups = nil
			data.GroupID = move.toGroupID
		}
	}

	return m, len(moves)
}

// collectFileMoves recursively finds files that should move to a different group
func (m BatchAssignmentTreeModel) collectFileMoves(node *bubbletree.Node[BatchAssignmentNodeData], moves *[]fileMove) {
	data := node.Data()

	if data.Kind == BANodeFile && len(data.DivergentGroups) > 0 {
		// File has divergent assignments - determine dominant group
		dominantGroup := m.getDominantGroupForFile(data.FilePath)
		if dominantGroup != data.GroupID && dominantGroup != 0 {
			*moves = append(*moves, fileMove{
				filePath:    data.FilePath,
				fromGroupID: data.GroupID,
				toGroupID:   dominantGroup,
				fileNode:    node,
			})
		}
	}

	// Recurse into children
	for _, child := range node.Children() {
		m.collectFileMoves(child, moves)
	}
}

// getDominantGroupForFile returns the group ID with the most assigned lines
func (m BatchAssignmentTreeModel) getDominantGroupForFile(filePath dt.RelFilepath) int {
	blockInfo, ok := m.fileBlocks[filePath]
	if !ok || blockInfo == nil {
		return 0
	}

	// Count lines per group
	groupLineCounts := make(map[int]int)
	for _, block := range blockInfo.Blocks {
		for _, groupID := range block.LineGroupIDs {
			if groupID != 0 {
				groupLineCounts[groupID]++
			}
		}
	}

	// Find group with most lines
	maxLines := 0
	dominantGroup := 0
	for groupID, count := range groupLineCounts {
		if count > maxLines {
			maxLines = count
			dominantGroup = groupID
		}
	}

	return dominantGroup
}

// moveFileNode moves a file node from one group to another
func (m BatchAssignmentTreeModel) moveFileNode(
	fileNode *bubbletree.Node[BatchAssignmentNodeData],
	fromGroupID, toGroupID int,
	groupNodes map[int]*bubbletree.Node[BatchAssignmentNodeData],
) {
	data := fileNode.Data()
	filePath := data.FilePath

	// Remove from current parent
	parent := fileNode.Parent()
	if parent != nil {
		parent.RemoveChild(fileNode.ID())
		// Clean up empty directory nodes
		m.cleanupEmptyDirs(parent)
	}

	// Find or create target location
	targetGroup := groupNodes[toGroupID]
	if targetGroup == nil {
		return // Target group doesn't exist
	}

	// Create directory path in target group if needed
	// Convert DirPath to RelDirPath (both are string-based types)
	targetParent := m.ensureDirectoryPath(targetGroup, dt.RelDirPath(filePath.Dir()), toGroupID)

	// Create new file node with correct ID for target group
	newNodeID := fmt.Sprintf("g%d:%s", toGroupID, filePath)
	newFileNode := bubbletree.NewNode(
		newNodeID,
		string(filePath.Base()),
		BatchAssignmentNodeData{
			Kind:            BANodeFile,
			FilePath:        filePath,
			GroupID:         toGroupID,
			DivergentGroups: nil, // No longer divergent
		},
	)
	newFileNode.SetText(string(filePath))
	newFileNode.SetExpanded(false)

	// Insert in sorted order
	targetParent.InsertChildSorted(newFileNode, func(a, b *bubbletree.Node[BatchAssignmentNodeData]) bool {
		return a.Name() < b.Name()
	})
}

// cleanupEmptyDirs removes empty directory nodes up the tree
func (m BatchAssignmentTreeModel) cleanupEmptyDirs(node *bubbletree.Node[BatchAssignmentNodeData]) {
	data := node.Data()

	// Only clean up directory nodes
	if data.Kind != BANodeDirectory {
		return
	}

	// If directory still has children, don't remove
	if len(node.Children()) > 0 {
		return
	}

	// Remove this empty directory
	parent := node.Parent()
	if parent != nil {
		parent.RemoveChild(node.ID())
		// Recurse up
		m.cleanupEmptyDirs(parent)
	}
}

// ensureDirectoryPath creates directory nodes as needed and returns the parent for the file
func (m BatchAssignmentTreeModel) ensureDirectoryPath(
	groupNode *bubbletree.Node[BatchAssignmentNodeData],
	dirPath dt.RelDirPath,
	groupID int,
) *bubbletree.Node[BatchAssignmentNodeData] {
	if dirPath == "" || dirPath == "." {
		return groupNode
	}

	// Helper to create group-prefixed node ID
	makeNodeID := func(path string) string {
		return fmt.Sprintf("g%d:%s", groupID, path)
	}

	segments := dirPath.Split()
	currentParent := groupNode
	currentPath := ""

	for _, segment := range segments {
		if segment == "" {
			continue
		}

		if currentPath == "" {
			currentPath = string(segment)
		} else {
			currentPath = currentPath + "/" + string(segment)
		}

		nodeID := makeNodeID(currentPath)

		// Check if directory already exists
		var existingDir *bubbletree.Node[BatchAssignmentNodeData]
		for _, child := range currentParent.Children() {
			if child.ID() == nodeID {
				existingDir = child
				break
			}
		}

		if existingDir != nil {
			currentParent = existingDir
			continue
		}

		// Create new directory node
		dirNode := bubbletree.NewNode(
			nodeID,
			string(segment),
			BatchAssignmentNodeData{
				Kind:     BANodeDirectory,
				FilePath: dt.RelFilepath(currentPath),
				GroupID:  groupID,
			},
		)
		dirNode.SetText(currentPath)
		dirNode.SetExpanded(true) // Expand so new file is visible

		// Insert in sorted order
		currentParent.InsertChildSorted(dirNode, func(a, b *bubbletree.Node[BatchAssignmentNodeData]) bool {
			return a.Name() < b.Name()
		})

		currentParent = dirNode
	}

	return currentParent
}

// SelectedFile returns the currently selected file path and whether a file is selected
func (m BatchAssignmentTreeModel) SelectedFile() (file dt.RelFilepath, ok bool) {
	node := m.model.FocusedNode()
	if node == nil {
		return "", false
	}

	data := node.Data()
	if data.Kind != BANodeFile {
		return "", false
	}

	return data.FilePath, true
}

// FocusedNode returns the currently focused node
func (m BatchAssignmentTreeModel) FocusedNode() *bubbletree.Node[BatchAssignmentNodeData] {
	return m.model.FocusedNode()
}

// Tree returns the underlying tree structure
func (m BatchAssignmentTreeModel) Tree() *bubbletree.Tree[BatchAssignmentNodeData] {
	return m.model.Tree()
}

// SetFocusedNode sets the focused node by ID
func (m BatchAssignmentTreeModel) SetFocusedNode(nodeID string) BatchAssignmentTreeModel {
	m.model = m.model.SetFocusedNode(nodeID)
	return m
}

// SetSize updates the model dimensions
func (m BatchAssignmentTreeModel) SetSize(width, height int) BatchAssignmentTreeModel {
	m.width = width
	m.height = height
	m.model = m.model.SetSize(width, height)
	return m
}

// Init initializes the model
func (m BatchAssignmentTreeModel) Init() tea.Cmd {
	return m.model.Init()
}

// Update handles messages and updates the model
func (m BatchAssignmentTreeModel) Update(msg tea.Msg) (BatchAssignmentTreeModel, tea.Cmd) {
	var cmd tea.Cmd
	m.model, cmd = m.model.Update(msg)
	return m, cmd
}

// View renders the tree
func (m BatchAssignmentTreeModel) View() string {
	return m.model.View()
}

// Height returns the current height
func (m BatchAssignmentTreeModel) Height() int {
	return m.height
}

// LayoutWidth returns the actual width needed by the tree content
func (m BatchAssignmentTreeModel) LayoutWidth() int {
	return m.model.MaxLineWidth()
}

// CaptureTreeState captures the current expanded/collapsed state of all nodes
// and the focused node ID for persistence across sessions.
func (m BatchAssignmentTreeModel) CaptureTreeState() *gompkg.TreeUIState {
	tree := m.model.Tree()
	if tree == nil {
		return nil
	}

	state := &gompkg.TreeUIState{
		ExpandedNodes: make(map[string]bool),
	}

	// Capture focused node
	focusedNode := m.model.FocusedNode()
	if focusedNode != nil {
		state.FocusedNodeID = focusedNode.ID()
	}

	// Walk all nodes and capture expanded state
	for _, rootNode := range tree.Nodes() {
		m.captureNodeState(rootNode, state.ExpandedNodes)
	}

	return state
}

// captureNodeState recursively captures expanded state for a node and its children.
// Stores both expanded and collapsed states to properly restore nodes that differ
// from their build-time defaults (e.g., the "unassigned" group starts expanded).
func (m BatchAssignmentTreeModel) captureNodeState(node *bubbletree.Node[BatchAssignmentNodeData], expandedNodes map[string]bool) {
	// Store expanded state for nodes that have children (leaf nodes don't expand)
	if len(node.Children()) > 0 {
		expandedNodes[node.ID()] = node.IsExpanded()
	}

	for _, child := range node.Children() {
		m.captureNodeState(child, expandedNodes)
	}
}

// RestoreTreeState applies saved expanded/collapsed state to the tree nodes
// and restores focus. Call this after rebuilding the tree.
func (m BatchAssignmentTreeModel) RestoreTreeState(state *gompkg.TreeUIState) BatchAssignmentTreeModel {
	if state == nil {
		return m
	}

	tree := m.model.Tree()
	if tree == nil {
		return m
	}

	// Apply expanded state to all nodes
	if state.ExpandedNodes != nil {
		for _, rootNode := range tree.Nodes() {
			m.restoreNodeState(rootNode, state.ExpandedNodes)
		}
	}

	// Restore focused node
	if state.FocusedNodeID != "" {
		m.model = m.model.SetFocusedNode(state.FocusedNodeID)
	}

	return m
}

// restoreNodeState recursively applies expanded state to a node and its children
func (m BatchAssignmentTreeModel) restoreNodeState(node *bubbletree.Node[BatchAssignmentNodeData], expandedNodes map[string]bool) {
	expanded, hasState := expandedNodes[node.ID()]
	if hasState {
		node.SetExpanded(expanded)
	}

	for _, child := range node.Children() {
		m.restoreNodeState(child, expandedNodes)
	}
}
