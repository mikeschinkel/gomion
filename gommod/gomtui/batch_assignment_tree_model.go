package gomtui

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"sort"

	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// BatchAssignmentTreeModel wraps teatree.Model for hierarchical file display in batch assignment
type BatchAssignmentTreeModel struct {
	model      teatree.TreeModel[BatchAssignmentNodeData]
	review     *gompkg.CommitReview
	fileBlocks map[dt.RelFilepath]*gompkg.FileBlockInfo // Reference to parent's fileBlocks for divergence detection
	width      int                                      // Stored width for preserving during rebuild
	height     int
	colors     GomionColors
	Logger     *slog.Logger
}

// NewBatchAssignmentTreeModel creates a new batch assignment tree model
func NewBatchAssignmentTreeModel(review *gompkg.CommitReview, files []dt.RelFilepath, height int, logger *slog.Logger, fileBlocks map[dt.RelFilepath]*gompkg.FileBlockInfo, colors GomionColors) (m BatchAssignmentTreeModel) {
	m = BatchAssignmentTreeModel{
		review:     review,
		fileBlocks: fileBlocks,
		height:     height,
		colors:     colors,
		Logger:     logger,
	}

	m = m.rebuildTree(files)
	m.model = m.model.SetSize(0, height)

	return m
}

// RebuildTree rebuilds the tree from the current review data.
// Call after batch switch, AI grouping, or when the tree needs a full refresh.
func (m BatchAssignmentTreeModel) RebuildTree() BatchAssignmentTreeModel {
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
//
// Divergence means: the data groups for a file don't match the tree groups.
// This indicates a reorg is needed. After a reorg or fresh load,
// divergence should always be empty.
//
// When a file has divergence, ALL nodes of that file are marked (not just stale ones).
// This ensures indicators are visible regardless of which group nodes are expanded.
func (m BatchAssignmentTreeModel) UpdateDivergenceIndicators() BatchAssignmentTreeModel {
	tree := m.model.Tree()
	if tree == nil {
		return m
	}

	batch := m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	// Step 1: Collect all tree groups and stored assignment versions for each file
	fileTreeGroups := make(map[dt.RelFilepath]map[int]bool)
	fileTreeVersions := make(map[dt.RelFilepath]int)
	for _, rootNode := range tree.Nodes() {
		m.collectFileTreeGroups(rootNode, fileTreeGroups)
		m.collectFileTreeVersions(rootNode, fileTreeVersions)
	}

	// Step 2: Compute per-file divergence (data groups vs tree groups, or version mismatch)
	// A file diverges if the group sets differ OR if assignments changed since tree was built.
	fileDivergence := make(map[dt.RelFilepath][]int) // filePath → data group IDs (only for divergent files)
	for filePath, treeGroups := range fileTreeGroups {
		var dataGroupIDs []int
		if m.fileBlocks != nil {
			if blockInfo, ok := m.fileBlocks[filePath]; ok {
				dataGroupIDs = batch.GetGroupIDsForFile(filePath, blockInfo.Blocks)
			}
		}
		if dataGroupIDs == nil {
			dataGroupIDs = batch.GetAllGroupIDsForFile(filePath)
		}

		// Compare data groups vs tree groups
		dataSet := make(map[int]bool, len(dataGroupIDs))
		for _, gid := range dataGroupIDs {
			dataSet[gid] = true
		}

		diverges := len(dataSet) != len(treeGroups)
		if !diverges {
			for gid := range dataSet {
				if !treeGroups[gid] {
					diverges = true
					break
				}
			}
		}

		// Also detect intra-group redistribution via version counter
		if !diverges {
			currentVersion := batch.FileAssignmentVersion(filePath)
			storedVersion := fileTreeVersions[filePath]
			diverges = currentVersion != storedVersion
		}

		if diverges {
			sort.Ints(dataGroupIDs)
			fileDivergence[filePath] = dataGroupIDs
		}
	}

	// Step 3: Apply divergence to ALL file nodes (not just stale ones)
	for _, rootNode := range tree.Nodes() {
		m.applyFileDivergence(rootNode, fileDivergence)
	}

	return m
}

// collectFileTreeGroups walks the tree and records which groups each file appears in.
func (m BatchAssignmentTreeModel) collectFileTreeGroups(node *teatree.Node[BatchAssignmentNodeData], result map[dt.RelFilepath]map[int]bool) {
	data := node.Data()
	if data.Kind == BANodeFile {
		if result[data.FilePath] == nil {
			result[data.FilePath] = make(map[int]bool)
		}
		result[data.FilePath][data.GroupID] = true
	}
	for _, child := range node.Children() {
		m.collectFileTreeGroups(child, result)
	}
}

// collectFileTreeVersions walks the tree and records the stored AssignmentVersion
// for each file. Uses the first encountered node's version (all nodes for the same
// file are built at the same time with the same version).
func (m BatchAssignmentTreeModel) collectFileTreeVersions(node *teatree.Node[BatchAssignmentNodeData], result map[dt.RelFilepath]int) {
	data := node.Data()
	if data.Kind == BANodeFile {
		if _, exists := result[data.FilePath]; !exists {
			result[data.FilePath] = data.AssignmentVersion
		}
	}
	for _, child := range node.Children() {
		m.collectFileTreeVersions(child, result)
	}
}

// applyFileDivergence recursively sets DivergentGroups on file nodes.
// If the file is in fileDivergence, ALL nodes of that file get marked with the
// data groups — indicating what the file's group membership will be after reorg.
// Indicators are sticky: once set, they persist until the tree is rebuilt (reorg,
// batch switch, etc.). This prevents false negatives from intermediate states.
func (m BatchAssignmentTreeModel) applyFileDivergence(node *teatree.Node[BatchAssignmentNodeData], fileDivergence map[dt.RelFilepath][]int) {
	data := node.Data()

	if data.Kind == BANodeFile {
		dataGroups, diverges := fileDivergence[data.FilePath]
		if diverges {
			data.DivergentGroups = dataGroups
		}
		// No else — existing indicators persist until reorg rebuilds the tree
	}

	for _, child := range node.Children() {
		m.applyFileDivergence(child, fileDivergence)
	}
}

// EnsureFileInTree ensures a file exists somewhere in the tree.
// Between reorgs, files are NOT moved — only added to "Not Assigned" if not in tree at all.
// Reorg rebuilds the tree with correct multi-group membership.
func (m BatchAssignmentTreeModel) EnsureFileInTree(filePath dt.RelFilepath) BatchAssignmentTreeModel {
	var batch *gompkg.CommitBatch
	var tree *teatree.Tree[BatchAssignmentNodeData]

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	tree = m.model.Tree()
	if tree == nil {
		return m
	}

	// Check if file already exists anywhere in the tree
	for _, rootNode := range tree.Nodes() {
		data := rootNode.Data()
		nodeID := fmt.Sprintf("g%d:%s", data.GroupID, filePath)
		if tree.FindByID(nodeID) != nil {
			return m // Already in tree — nothing to do
		}
	}

	// File not in tree at all — add to "Not Assigned"
	groupNodes := make(map[int]*teatree.Node[BatchAssignmentNodeData])
	for _, node := range tree.Nodes() {
		data := node.Data()
		if data.Kind == BANodeCommitGroup || data.Kind == BANodeUnassigned {
			groupNodes[data.GroupID] = node
		}
	}

	targetGroupNode := groupNodes[0]
	if targetGroupNode == nil {
		// Create "Not Assigned" pseudo-group node
		targetGroupNode = teatree.NewNode(
			"group-unassigned",
			"Not Assigned",
			BatchAssignmentNodeData{
				Kind:      BANodeUnassigned,
				GroupID:   0,
				GroupName: "Not Assigned",
			},
		)
		targetGroupNode.SetExpanded(true)
		nodes := tree.Nodes()
		nodes = append(nodes, targetGroupNode)
		tree.SetNodes(nodes)
	}

	newNodeID := fmt.Sprintf("g%d:%s", 0, filePath)
	newFileNode := teatree.NewNode(
		newNodeID,
		string(filePath.Base()),
		BatchAssignmentNodeData{
			Kind:     BANodeFile,
			FilePath: filePath,
			GroupID:  0,
		},
	)
	newFileNode.SetText(string(filePath))
	newFileNode.SetExpanded(false)

	targetParent := m.ensureDirectoryPath(targetGroupNode, dt.RelDirPath(filePath.Dir()), 0)
	targetParent.InsertChildSorted(newFileNode, func(a, b *teatree.Node[BatchAssignmentNodeData]) bool {
		return a.Name() < b.Name()
	})

	return m
}

// rebuildTree rebuilds the tree using commit-first view
func (m BatchAssignmentTreeModel) rebuildTree(files []dt.RelFilepath) BatchAssignmentTreeModel {
	var nodes []*teatree.Node[BatchAssignmentNodeData]

	// Always use commit-first view (file-first view removed)
	batch := m.review.ActiveBatch()
	if batch != nil {
		nodes = m.buildCommitFirstTree(batch)
	}

	provider := NewBatchAssignmentNodeProvider(m.review, m.colors)
	tree := teatree.NewTree(nodes, &teatree.TreeArgs[BatchAssignmentNodeData]{
		NodeProvider: provider,
	})

	m.model = teatree.NewTreeModel(tree, m.height)

	// Restore stored width if we have one (preserves size through rebuild)
	if m.width > 0 {
		m.model = m.model.SetSize(m.width, m.height)
	}

	return m
}

// moduleLabel returns the display label for the module root node.
// For root modules: repo base name (e.g. "go-dt").
// For sub-modules: repo base + module path (e.g. "go-dt/dtx").
func (m BatchAssignmentTreeModel) moduleLabel() string {
	repoBase := string(m.review.RepoRoot.Base())
	if m.review.ModulePath.IsRoot() {
		return repoBase
	}
	return repoBase + "/" + string(m.review.ModulePath)
}

// wrapWithModuleNode wraps or renames tree children to show the module root.
// For root modules: creates a synthetic directory node wrapping all children.
// For sub-modules: renames the top-level directory node to the full module label.
func (m BatchAssignmentTreeModel) wrapWithModuleNode(
	children []*teatree.Node[BatchAssignmentNodeData],
	parentGroupID int,
) []*teatree.Node[BatchAssignmentNodeData] {
	label := m.moduleLabel()
	modulePath := m.review.ModulePath

	if modulePath.IsRoot() {
		// Root module: create synthetic directory node wrapping all children
		moduleNode := teatree.NewNode(
			fmt.Sprintf("g%d:module-root", parentGroupID),
			label,
			BatchAssignmentNodeData{
				Kind:     BANodeDirectory,
				FilePath: ".",
				GroupID:  parentGroupID,
			},
		)
		moduleNode.SetText(label)
		moduleNode.SetExpanded(true)
		moduleNode.SetChildren(children)
		return []*teatree.Node[BatchAssignmentNodeData]{moduleNode}
	}

	// Sub-module: find the top-level directory node matching modulePath
	// and rename its display text to the full module label
	for _, child := range children {
		data := child.Data()
		if data.Kind == BANodeDirectory && string(data.FilePath) == string(modulePath) {
			child.SetText(label)
			break
		}
	}
	return children
}

// buildCommitFirstTree creates tree grouped by commit groups
func (m BatchAssignmentTreeModel) buildCommitFirstTree(batch *gompkg.CommitBatch) (nodes []*teatree.Node[BatchAssignmentNodeData]) {
	// Create synthetic root for proper tree depth (same pattern as buildFileFirstTree)
	// This ensures groupNodes have parent pointers so AncestorIsLastChild() works correctly
	syntheticRoot := teatree.NewNode(".", ".", BatchAssignmentNodeData{
		Kind:     BANodeDirectory,
		FilePath: ".",
	})

	// Add commit groups that have files assigned (skip empty groups)
	for _, group := range batch.Groups {
		files := m.getFilesForGroup(group)
		if len(files) == 0 {
			continue // Skip empty groups
		}

		groupNode := teatree.NewNode(
			fmt.Sprintf("group-%d", group.ID),
			fmt.Sprintf("%d. %s", group.ID, group.Name),
			BatchAssignmentNodeData{
				Kind:      BANodeCommitGroup,
				GroupID:   group.ID,
				GroupName: group.Name,
			},
		)

		children := m.buildFileTreeNodes(groupNode, files, group.ID)
		collapseSingleChildDirs(children)
		children = m.wrapWithModuleNode(children, group.ID)
		groupNode.SetChildren(children)

		// Default to expanded; RestoreTreeState will collapse any that the
		// user previously collapsed. This ensures newly created groups are
		// visible after reorg instead of hidden as collapsed empty-looking nodes.
		groupNode.SetExpanded(true)

		syntheticRoot.AddChild(groupNode)
	}

	// Add "Not Assigned" pseudo-group if there are unassigned files
	unassignedFiles := m.getUnassignedFiles(batch)
	if len(unassignedFiles) > 0 {
		unassignedNode := teatree.NewNode(
			"group-unassigned",
			"Not Assigned",
			BatchAssignmentNodeData{
				Kind:      BANodeUnassigned,
				GroupID:   0, // 0 = unassigned
				GroupName: "Not Assigned",
			},
		)

		children := m.buildFileTreeNodes(unassignedNode, unassignedFiles, 0)
		collapseSingleChildDirs(children)
		children = m.wrapWithModuleNode(children, 0)
		unassignedNode.SetChildren(children)
		unassignedNode.SetExpanded(true) // Start expanded so users see unassigned files

		syntheticRoot.AddChild(unassignedNode)
	}

	// Return children of synthetic root (groupNodes now have proper parent pointers)
	return syntheticRoot.Children()
}

// collapseSingleChildDirs merges single-child directory chains into one node.
// e.g., dir "dtx" with sole child dir "test" becomes "dtx/test".
func collapseSingleChildDirs(nodes []*teatree.Node[BatchAssignmentNodeData]) {
	for _, node := range nodes {
		data := node.Data()
		if data.Kind != BANodeDirectory {
			continue
		}
		// While this dir has exactly one child and that child is also a directory,
		// merge the child into this node
		for {
			children := node.Children()
			if len(children) != 1 {
				break
			}
			child := children[0]
			childData := child.Data()
			if childData.Kind != BANodeDirectory {
				break
			}
			// Merge: combine display name, adopt grandchildren
			node.SetName(node.Name() + "/" + child.Name())
			data.FilePath = childData.FilePath
			node.SetText(string(childData.FilePath))
			node.SetExpanded(child.IsExpanded() || node.IsExpanded())
			node.SetChildren(child.Children())
		}
		// Recurse into (possibly new) children
		collapseSingleChildDirs(node.Children())
	}
}

// buildFileTreeNodes builds a file/directory tree under the given parent.
// parentGroupID is the commit group this tree belongs to (0 for unassigned).
// Used to detect divergent assignments (blocks assigned to other groups).
// Node IDs are prefixed with group ID to ensure uniqueness across groups.
func (m BatchAssignmentTreeModel) buildFileTreeNodes(parent *teatree.Node[BatchAssignmentNodeData], files []dt.RelFilepath, parentGroupID int) (nodes []*teatree.Node[BatchAssignmentNodeData]) {
	batch := m.review.ActiveBatch()

	if len(files) == 0 {
		return []*teatree.Node[BatchAssignmentNodeData]{}
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i] < files[j]
	})

	// Helper to create group-prefixed node ID
	makeNodeID := func(path string) string {
		return fmt.Sprintf("g%d:%s", parentGroupID, path)
	}

	nodeMap := make(map[string]*teatree.Node[BatchAssignmentNodeData])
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

			dirNode := teatree.NewNode(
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

		// No divergence after a fresh tree build — the tree was just built
		// reactively from the data, so tree groups match data groups by definition.
		// Divergence only appears between reorgs via UpdateDivergenceIndicators().
		var assignmentVersion int
		if batch != nil {
			assignmentVersion = batch.FileAssignmentVersion(file)
		}
		fileNode := teatree.NewNode(
			makeNodeID(string(file)),
			string(file.Base()),
			BatchAssignmentNodeData{
				Kind:              BANodeFile,
				FilePath:          file,
				GroupID:           parentGroupID,
				AssignmentVersion: assignmentVersion,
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

// getFilesForGroup derives files that belong to this group reactively.
// Scans batch.FileAssignments and returns files where at least one line is assigned to group.ID.
func (m BatchAssignmentTreeModel) getFilesForGroup(group *gompkg.CommitGroup) (files []dt.RelFilepath) {
	batch := m.review.ActiveBatch()
	if batch == nil {
		return nil
	}
	return batch.FilePathsForGroup(group.ID)
}

// getUnassignedFiles returns files that should appear under the "Not Assigned" node.
// A file belongs here if it has ANY unassigned content (group 0 lines), even if
// other lines are assigned to non-zero groups. This is reactive multi-group membership.
func (m BatchAssignmentTreeModel) getUnassignedFiles(batch *gompkg.CommitBatch) (files []dt.RelFilepath) {
	if m.fileBlocks != nil {
		// Have runtime block info — use it for accurate unassignment detection.
		// GetGroupIDsForFile checks both stored assignments AND unrecorded blocks.
		for path, blockInfo := range m.fileBlocks {
			groupIDs := batch.GetGroupIDsForFile(path, blockInfo.Blocks)
			for _, gid := range groupIDs {
				if gid == 0 {
					files = append(files, path)
					break
				}
			}
		}
		sort.Slice(files, func(i, j int) bool {
			return files[i] < files[j]
		})
		return files
	}

	// No runtime block info — fall back to stored assignment data.
	for _, assignment := range batch.FileAssignments {
		// Files with no blocks are fully unassigned
		if len(assignment.Blocks) == 0 {
			files = append(files, assignment.FilePath)
			continue
		}
		// Files with any block having group 0 lines
		if batch.FileHasGroupAssignment(assignment, 0) {
			files = append(files, assignment.FilePath)
		}
	}
	return files
}

// getAllFiles returns all files from the review's active batch
func (m BatchAssignmentTreeModel) getAllFiles() (files []dt.RelFilepath) {
	batch := m.review.ActiveBatch()
	if batch == nil {
		return []dt.RelFilepath{}
	}

	files = make([]dt.RelFilepath, 0, len(batch.FileAssignments))
	for _, assignment := range batch.FileAssignments {
		files = append(files, assignment.FilePath)
	}

	return files
}

// cleanupEmptyDirs removes empty directory nodes up the tree
func (m BatchAssignmentTreeModel) cleanupEmptyDirs(node *teatree.Node[BatchAssignmentNodeData]) {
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
	groupNode *teatree.Node[BatchAssignmentNodeData],
	dirPath dt.RelDirPath,
	groupID int,
) *teatree.Node[BatchAssignmentNodeData] {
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
		var existingDir *teatree.Node[BatchAssignmentNodeData]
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
		dirNode := teatree.NewNode(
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
		currentParent.InsertChildSorted(dirNode, func(a, b *teatree.Node[BatchAssignmentNodeData]) bool {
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
func (m BatchAssignmentTreeModel) FocusedNode() *teatree.Node[BatchAssignmentNodeData] {
	return m.model.FocusedNode()
}

// Tree returns the underlying tree structure
func (m BatchAssignmentTreeModel) Tree() *teatree.Tree[BatchAssignmentNodeData] {
	return m.model.Tree()
}

// SetFocusedNode sets the focused node by ID
func (m BatchAssignmentTreeModel) SetFocusedNode(nodeID string) BatchAssignmentTreeModel {
	m.model = m.model.SetFocusedNode(nodeID)
	return m
}

// FocusFile finds the first file node matching filePath in the tree and focuses it.
// Used after reorg when the old node ID no longer exists (file changed groups).
func (m BatchAssignmentTreeModel) FocusFile(filePath dt.RelFilepath) BatchAssignmentTreeModel {
	tree := m.model.Tree()
	if tree == nil {
		return m
	}

	// Walk all nodes to find the first file node matching the path
	for _, rootNode := range tree.Nodes() {
		nodeID := m.findFileNodeID(rootNode, filePath)
		if nodeID != "" {
			m.model = m.model.SetFocusedNode(nodeID)
			return m
		}
	}

	return m
}

// findFileNodeID recursively searches for a file node matching the given path.
// Returns the node ID if found, empty string otherwise.
func (m BatchAssignmentTreeModel) findFileNodeID(node *teatree.Node[BatchAssignmentNodeData], filePath dt.RelFilepath) string {
	data := node.Data()
	if data.Kind == BANodeFile && data.FilePath == filePath {
		return node.ID()
	}
	for _, child := range node.Children() {
		nodeID := m.findFileNodeID(child, filePath)
		if nodeID != "" {
			return nodeID
		}
	}
	return ""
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
func (m BatchAssignmentTreeModel) View() tea.View {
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
func (m BatchAssignmentTreeModel) captureNodeState(node *teatree.Node[BatchAssignmentNodeData], expandedNodes map[string]bool) {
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
func (m BatchAssignmentTreeModel) restoreNodeState(node *teatree.Node[BatchAssignmentNodeData], expandedNodes map[string]bool) {
	expanded, hasState := expandedNodes[node.ID()]
	if hasState {
		node.SetExpanded(expanded)
	}

	for _, child := range node.Children() {
		m.restoreNodeState(child, expandedNodes)
	}
}

// ExpandInitialLevel expands directory nodes beneath each group node until
// leaf files become visible. Call only when no saved TreeUIState exists.
func (m BatchAssignmentTreeModel) ExpandInitialLevel() BatchAssignmentTreeModel {
	tree := m.model.Tree()
	if tree == nil {
		return m
	}

	// Group nodes (CommitGroup, Unassigned) are already expanded by buildCommitFirstTree.
	// Recursively expand directory-only levels until files are visible.
	for _, groupNode := range tree.Nodes() {
		for _, child := range groupNode.Children() {
			expandUntilFilesVisible(child)
		}
	}

	return m
}

// ResetExpansion collapses all nodes then re-expands using the smart
// expand algorithm (expand directory-only levels until files are visible).
func (m BatchAssignmentTreeModel) ResetExpansion() BatchAssignmentTreeModel {
	tree := m.model.Tree()
	if tree == nil {
		return m
	}

	tree.CollapseAll()

	// Re-expand group nodes (they should always be expanded)
	for _, groupNode := range tree.Nodes() {
		groupNode.SetExpanded(true)
		for _, child := range groupNode.Children() {
			expandUntilFilesVisible(child)
		}
	}

	return m
}
