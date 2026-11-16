package gomtui_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

// TestCommitFirstTreeBuilding tests that commit-first view groups files by commit
func TestCommitFirstTreeBuilding(t *testing.T) {
	alt := &gompkg.CommitBatch{
		ID:     1,
		Source: gompkg.UserSource,
		Label:  "My approach",
		Groups: []*gompkg.CommitGroup{
			{
				ID:   1,
				Name: "Add feature X",
			},
			{
				ID:   2,
				Name: "Fix bug Y",
			},
		},
		FileAssignments: []*gompkg.FileAssignment{
			{
				FilePath: "gomtui/app_model.go",
				Blocks: []*gompkg.BlockAssignment{
					{Index: 1, Type: "added", GroupID: 1},
				},
			},
			{
				FilePath: "gomtui/commit_review_model.go",
				Blocks: []*gompkg.BlockAssignment{
					{Index: 1, Type: "added", GroupID: 1},
					{Index: 2, Type: "added", GroupID: 2},
				},
			},
			{
				FilePath: "gompkg/separator_kind.go",
				Blocks: []*gompkg.BlockAssignment{
					{Index: 1, Type: "added", GroupID: 2},
				},
			},
		},
		CreatedAt: time.Now(),
	}

	review := &gompkg.CommitReview{
		RepoRoot:      "/test/repo",
		ModulePath:    "gommod",
		Batches:       []*gompkg.CommitBatch{alt},
		ActiveBatchID: 1,
	}

	files := []dt.RelFilepath{
		"gomtui/app_model.go",
		"gomtui/commit_review_model.go",
		"gompkg/separator_kind.go",
	}

	logger := slog.Default()
	model := gomtui.NewBatchAssignmentTreeModel(review, files, 20, logger, nil, gomtui.DefaultGomionColors())

	tree := model.Tree()
	if tree == nil {
		t.Fatal("Expected tree to be created")
	}

	nodes := tree.Nodes()
	if len(nodes) != 2 {
		t.Fatalf("Expected 2 commit group nodes, got %d", len(nodes))
	}

	group1 := nodes[0]
	if group1.Data().Kind != gomtui.BANodeCommitGroup {
		t.Error("Expected first node to be commit group")
	}
	if group1.Data().GroupID != 1 {
		t.Errorf("Expected group ID 1, got %d", group1.Data().GroupID)
	}
	if len(group1.Children()) == 0 {
		t.Error("Expected group 1 to have children")
	}

	group2 := nodes[1]
	if group2.Data().Kind != gomtui.BANodeCommitGroup {
		t.Error("Expected second node to be commit group")
	}
	if group2.Data().GroupID != 2 {
		t.Errorf("Expected group ID 2, got %d", group2.Data().GroupID)
	}
	if len(group2.Children()) == 0 {
		t.Error("Expected group 2 to have children")
	}
}

// TestSplitHunksAppearSeparately tests that files with split hunks appear as separate instances
func TestSplitHunksAppearSeparately(t *testing.T) {
	alt := &gompkg.CommitBatch{
		ID:     1,
		Source: gompkg.UserSource,
		Label:  "My approach",
		Groups: []*gompkg.CommitGroup{
			{
				ID:   1,
				Name: "Group 1",
			},
			{
				ID:   2,
				Name: "Group 2",
			},
		},
		FileAssignments: []*gompkg.FileAssignment{
			{
				FilePath: "shared.go",
				Blocks: []*gompkg.BlockAssignment{
					{Index: 1, Type: "added", GroupID: 1},
					{Index: 2, Type: "added", GroupID: 2},
				},
			},
		},
		CreatedAt: time.Now(),
	}

	review := &gompkg.CommitReview{
		RepoRoot:      "/test/repo",
		ModulePath:    "gommod",
		Batches:       []*gompkg.CommitBatch{alt},
		ActiveBatchID: 1,
	}

	files := []dt.RelFilepath{"shared.go"}
	logger := slog.Default()
	model := gomtui.NewBatchAssignmentTreeModel(review, files, 20, logger, nil, gomtui.DefaultGomionColors())

	tree := model.Tree()
	nodes := tree.Nodes()

	if len(nodes) != 2 {
		t.Fatalf("Expected 2 groups, got %d", len(nodes))
	}

	group1HasShared := false
	for _, child := range nodes[0].Children() {
		if child.Data().FilePath == "shared.go" {
			group1HasShared = true
			break
		}
	}

	group2HasShared := false
	for _, child := range nodes[1].Children() {
		if child.Data().FilePath == "shared.go" {
			group2HasShared = true
			break
		}
	}

	if !group1HasShared {
		t.Error("Expected shared.go to appear in group 1")
	}
	if !group2HasShared {
		t.Error("Expected shared.go to appear in group 2")
	}
}

// TestSetFileBlocksRebuildsTree tests that SetFileBlocks triggers tree rebuild
func TestSetFileBlocksRebuildsTree(t *testing.T) {
	alt := &gompkg.CommitBatch{
		ID:     1,
		Source: gompkg.UserSource,
		Label:  "My approach",
		Groups: []*gompkg.CommitGroup{
			{
				ID:   1,
				Name: "Group 1",
			},
		},
		FileAssignments: []*gompkg.FileAssignment{
			{
				FilePath: "file.go",
				Blocks: []*gompkg.BlockAssignment{
					{Index: 1, Type: "added", GroupID: 1},
				},
			},
		},
		CreatedAt: time.Now(),
	}

	review := &gompkg.CommitReview{
		RepoRoot:      "/test/repo",
		ModulePath:    "gommod",
		Batches:       []*gompkg.CommitBatch{alt},
		ActiveBatchID: 1,
	}

	files := []dt.RelFilepath{"file.go"}
	logger := slog.Default()
	model := gomtui.NewBatchAssignmentTreeModel(review, files, 20, logger, nil, gomtui.DefaultGomionColors())

	initialNodes := model.Tree().Nodes()
	if len(initialNodes) == 0 {
		t.Fatal("Expected initial nodes")
	}

	// Call SetFileBlocks to trigger rebuild
	model = model.SetFileBlocks(nil)

	rebuildNodes := model.Tree().Nodes()
	if len(rebuildNodes) == 0 {
		t.Fatal("Expected rebuild nodes")
	}

	// After rebuild, should still have commit groups
	if rebuildNodes[0].Data().Kind != gomtui.BANodeCommitGroup {
		t.Error("Expected commit group node after rebuild")
	}
}

// TestSelectedFile tests that SelectedFile returns the correct path
func TestSelectedFile(t *testing.T) {
	alt := &gompkg.CommitBatch{
		ID:     1,
		Source: gompkg.UserSource,
		Label:  "My approach",
		Groups: []*gompkg.CommitGroup{
			{
				ID:   1,
				Name: "Group 1",
			},
		},
		FileAssignments: []*gompkg.FileAssignment{
			{
				FilePath: "file.go",
				Blocks: []*gompkg.BlockAssignment{
					{Index: 1, Type: "added", GroupID: 1},
				},
			},
		},
		CreatedAt: time.Now(),
	}

	review := &gompkg.CommitReview{
		RepoRoot:      "/test/repo",
		ModulePath:    "gommod",
		Batches:       []*gompkg.CommitBatch{alt},
		ActiveBatchID: 1,
	}

	files := []dt.RelFilepath{"file.go"}
	logger := slog.Default()
	model := gomtui.NewBatchAssignmentTreeModel(review, files, 20, logger, nil, gomtui.DefaultGomionColors())

	tree := model.Tree()
	nodes := tree.Nodes()
	if len(nodes) == 0 {
		t.Fatal("Expected nodes")
	}

	// In commit-first view, first node is a commit group
	groupNode := nodes[0]
	if groupNode.Data().Kind != gomtui.BANodeCommitGroup {
		t.Fatal("Expected first node to be commit group")
	}

	// Find file node within the group
	children := groupNode.Children()
	if len(children) == 0 {
		t.Fatal("Expected commit group to have children")
	}

	fileNode := children[0]
	if fileNode.Data().Kind != gomtui.BANodeFile {
		t.Fatal("Expected child to be file")
	}

	model = model.SetFocusedNode(fileNode.ID())

	selectedFile, ok := model.SelectedFile()
	if !ok {
		t.Error("Expected file to be selected")
	}

	if selectedFile != "file.go" {
		t.Errorf("Expected selected file to be 'file.go', got %s", selectedFile)
	}
}

// TestCommitFirstTreeHasCorrectNodeTypes tests commit-first view node types
func TestCommitFirstTreeHasCorrectNodeTypes(t *testing.T) {
	alt := &gompkg.CommitBatch{
		ID:     1,
		Source: gompkg.UserSource,
		Label:  "Test batch",
		Groups: []*gompkg.CommitGroup{
			{
				ID:   1,
				Name: "Test group",
			},
		},
		FileAssignments: []*gompkg.FileAssignment{
			{
				FilePath: "gomtui/app_model.go",
				Blocks: []*gompkg.BlockAssignment{
					{Index: 1, Type: "added", GroupID: 1},
				},
			},
			{
				FilePath: "gompkg/separator_kind.go",
				Blocks: []*gompkg.BlockAssignment{
					{Index: 1, Type: "added", GroupID: 1},
				},
			},
		},
		CreatedAt: time.Now(),
	}

	review := &gompkg.CommitReview{
		RepoRoot:      "/test/repo",
		ModulePath:    "gommod",
		Batches:       []*gompkg.CommitBatch{alt},
		ActiveBatchID: 1,
	}

	files := []dt.RelFilepath{
		"gomtui/app_model.go",
		"gompkg/separator_kind.go",
	}

	logger := slog.Default()
	model := gomtui.NewBatchAssignmentTreeModel(review, files, 20, logger, nil, gomtui.DefaultGomionColors())

	tree := model.Tree()
	if tree == nil {
		t.Fatal("Expected tree to be created")
	}

	nodes := tree.Nodes()
	if len(nodes) != 1 {
		t.Fatalf("Expected 1 commit group node, got %d", len(nodes))
	}

	// Root should be commit group
	groupNode := nodes[0]
	if groupNode.Data().Kind != gomtui.BANodeCommitGroup {
		t.Errorf("Expected commit group node, got %v", groupNode.Data().Kind)
	}

	// Children should be directories or files
	children := groupNode.Children()
	for _, child := range children {
		kind := child.Data().Kind
		if kind != gomtui.BANodeDirectory && kind != gomtui.BANodeFile {
			t.Errorf("Expected directory or file node, got %v", kind)
		}
	}
}
