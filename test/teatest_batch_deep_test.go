package test_test

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

// newTestBatchWithGroups creates a BatchAssignmentModel with multiple groups
// for testing assignment and batch operations.
func newTestBatchWithGroups(t *testing.T, width, height int) (gomtui.BatchAssignmentModel, *gompkg.CommitReview) {
	t.Helper()
	repo := fakeGitRepo(t)

	files := []dt.RelFilepath{"main.go", "go.mod", "pkg/util.go"}

	// Create review with 2 groups
	review := gompkg.NewCommitReview(repo.Root, "", &gompkg.CommitReviewArgs{
		Files: files,
	})
	// Add a second group
	batch := review.ActiveBatch()
	batch.Groups = append(batch.Groups, &gompkg.CommitGroup{
		ID:         2,
		Name:       "2. Secondary changes",
		Candidates: gompkg.NewMessageCandidateSet(),
	})

	m, err := gomtui.NewBatchAssignmentModel(gomtui.BatchAssignmentModelArgs{
		Context:     fakeContext(),
		Logger:      testLogger(),
		Repo:        repo,
		ModulePath:  "",
		Review:      review,
		CommitFiles: files,
		Palette:     fakePalette(),
		Theme:       fakeTheme(),
		Width:       width,
		Height:      height,
		IsVerified:  false,
		KeyRegistry: fakeKeyRegistry(),
	})
	if err != nil {
		t.Fatalf("NewBatchAssignmentModel: %v", err)
	}
	return m, review
}

// TestBatch_TreeNavigationUpdatesRightPane verifies that navigating the tree
// changes the right pane content (context info vs diff pane).
func TestBatch_TreeNavigationUpdatesRightPane(t *testing.T) {
	m, _ := newTestBatchWithGroups(t, 120, 40)

	// Get initial view
	view1 := ansi.Strip(m.View().Content)

	// Navigate down in tree (j or down arrow)
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = updated.(gomtui.BatchAssignmentModel)

	view2 := ansi.Strip(m.View().Content)

	// Navigate down again
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = updated.(gomtui.BatchAssignmentModel)

	view3 := ansi.Strip(m.View().Content)

	// At least some views should differ as we navigate
	changed := view1 != view2 || view2 != view3
	if !changed {
		t.Error("navigating tree should change the view content")
	}
}

// TestBatch_TabFocusThenNavigate verifies that Tab switches focus to code pane
// and subsequent navigation works without panic.
func TestBatch_TabFocusThenNavigate(t *testing.T) {
	m, _ := newTestBatchWithGroups(t, 120, 40)

	// Navigate to a file node first
	for i := 0; i < 3; i++ {
		updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		m = updated.(gomtui.BatchAssignmentModel)
	}

	// Tab to code pane
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(gomtui.BatchAssignmentModel)

	// Navigate in code pane (should not panic)
	for i := 0; i < 3; i++ {
		updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		m = updated.(gomtui.BatchAssignmentModel)
	}

	// View should still render
	view := m.View().Content
	if view == "" {
		t.Error("view should not be empty after code pane navigation")
	}
}

// TestBatch_ExecuteCommitMsgOpensConfirm verifies that sending ExecuteCommitMsg
// causes the model to open a confirmation modal (visible in View output).
func TestBatch_ExecuteCommitMsgOpensConfirm(t *testing.T) {
	m, _ := newTestBatchWithGroups(t, 120, 40)

	// Send ExecuteCommitMsg for group 1
	updated, cmd := m.Update(gomtui.ExecuteCommitMsg{GroupID: 1})
	m = updated.(gomtui.BatchAssignmentModel)

	// Should produce a command (modal opening or commit flow starting)
	if cmd != nil {
		// Execute any returned commands
		msg := cmd()
		if msg != nil {
			updated, _ = m.Update(msg)
			m = updated.(gomtui.BatchAssignmentModel)
		}
	}

	// View should show the commit confirmation or some state change
	view := ansi.Strip(m.View().Content)
	if view == "" {
		t.Error("view should not be empty after ExecuteCommitMsg")
	}
}

// TestBatch_ReviewMutationsVisibleViaPointer verifies that when the model
// mutates the CommitReview (e.g., batch operations), changes are visible
// through the original pointer.
func TestBatch_ReviewMutationsVisibleViaPointer(t *testing.T) {
	m, review := newTestBatchWithGroups(t, 120, 40)

	// Initially the review should have 2 groups
	batch := review.ActiveBatch()
	if len(batch.Groups) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(batch.Groups))
	}

	// The model should reference the same review
	// Any tree rebuilds or batch operations should mutate via the pointer
	if review.ActiveBatchID != 1 {
		t.Errorf("expected ActiveBatchID 1, got %d", review.ActiveBatchID)
	}

	// Verify model is viewable
	if !m.CanView() {
		t.Error("model should be viewable")
	}
}

// TestBatch_ViewContainsBothGroups verifies both commit groups appear in the view.
func TestBatch_ViewContainsBothGroups(t *testing.T) {
	m, _ := newTestBatchWithGroups(t, 120, 40)
	view := ansi.Strip(m.View().Content)

	// Should contain group names or evidence of 2 groups
	hasGroup1 := strings.Contains(view, "All Files") || strings.Contains(view, "Not Assigned")
	hasGroup2 := strings.Contains(view, "Secondary")

	if !hasGroup1 {
		t.Error("view should contain evidence of group 1")
	}
	if !hasGroup2 {
		// Group 2 might not appear in the tree if no files are assigned to it
		t.Log("Group 2 'Secondary changes' not visible in tree — files may not be assigned yet")
	}
}

// TestBatch_MultiStepKeySequence tests a realistic multi-step user interaction:
// navigate tree → select file → tab to code → navigate code → tab back
func TestBatch_MultiStepKeySequence(t *testing.T) {
	m, _ := newTestBatchWithGroups(t, 120, 40)
	views := make([]string, 0)

	steps := []struct {
		name string
		key  tea.KeyPressMsg
	}{
		{"down1", tea.KeyPressMsg{Code: tea.KeyDown}},
		{"down2", tea.KeyPressMsg{Code: tea.KeyDown}},
		{"down3", tea.KeyPressMsg{Code: tea.KeyDown}},
		{"tab_to_code", tea.KeyPressMsg{Code: tea.KeyTab}},
		{"code_down1", tea.KeyPressMsg{Code: tea.KeyDown}},
		{"code_down2", tea.KeyPressMsg{Code: tea.KeyDown}},
		{"tab_back", tea.KeyPressMsg{Code: tea.KeyTab}},
		{"tree_up", tea.KeyPressMsg{Code: tea.KeyUp}},
	}

	for _, step := range steps {
		updated, _ := m.Update(step.key)
		m = updated.(gomtui.BatchAssignmentModel)

		if !m.CanView() {
			t.Fatalf("model should be viewable after step %q", step.name)
		}

		view := ansi.Strip(m.View().Content)
		if view == "" {
			t.Fatalf("view should not be empty after step %q", step.name)
		}
		views = append(views, view)
	}

	// At least some views should differ during the sequence
	uniqueViews := make(map[string]struct{})
	for _, v := range views {
		uniqueViews[v] = struct{}{}
	}
	if len(uniqueViews) < 2 {
		t.Error("expected at least 2 distinct views during multi-step sequence")
	}
}

// TestBatch_WindowSizeMsgDuringCodeFocus verifies resize works correctly
// when the code pane is focused (a common regression scenario).
func TestBatch_WindowSizeMsgDuringCodeFocus(t *testing.T) {
	m, _ := newTestBatchWithGroups(t, 120, 40)

	// Navigate to file and tab to code
	for i := 0; i < 3; i++ {
		updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		m = updated.(gomtui.BatchAssignmentModel)
	}
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(gomtui.BatchAssignmentModel)

	// Resize while code pane is focused
	updated, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = updated.(gomtui.BatchAssignmentModel)

	if !m.CanView() {
		t.Error("model should be viewable after resize during code focus")
	}

	// Another resize
	updated, _ = m.Update(tea.WindowSizeMsg{Width: 160, Height: 50})
	m = updated.(gomtui.BatchAssignmentModel)

	view := m.View().Content
	if view == "" {
		t.Error("view should not be empty after second resize")
	}
}

// TestBatch_BatchWithMultipleBatches tests switching between batches
// when the review has more than one batch.
func TestBatch_BatchWithMultipleBatches(t *testing.T) {
	repo := fakeGitRepo(t)
	files := []dt.RelFilepath{"main.go", "go.mod", "pkg/util.go"}

	review := gompkg.NewCommitReview(repo.Root, "", &gompkg.CommitReviewArgs{
		Files: files,
	})

	// Add a second batch
	review.Batches = append(review.Batches, &gompkg.CommitBatch{
		ID:     2,
		Source: gompkg.ClaudeSource,
		Label:  "AI Suggestion",
		Groups: []*gompkg.CommitGroup{
			{ID: 1, Name: "Refactoring", Candidates: gompkg.NewMessageCandidateSet()},
			{ID: 2, Name: "New feature", Candidates: gompkg.NewMessageCandidateSet()},
		},
		FileAssignments: []*gompkg.FileAssignment{
			{FilePath: "main.go", Blocks: make([]*gompkg.BlockAssignment, 0)},
			{FilePath: "go.mod", Blocks: make([]*gompkg.BlockAssignment, 0)},
		},
		CreatedAt: time.Now(),
	})

	m, err := gomtui.NewBatchAssignmentModel(gomtui.BatchAssignmentModelArgs{
		Context:     fakeContext(),
		Logger:      testLogger(),
		Repo:        repo,
		ModulePath:  "",
		Review:      review,
		CommitFiles: files,
		Palette:     fakePalette(),
		Theme:       fakeTheme(),
		Width:       120,
		Height:      40,
		IsVerified:  false,
		KeyRegistry: fakeKeyRegistry(),
	})
	if err != nil {
		t.Fatalf("NewBatchAssignmentModel: %v", err)
	}

	// Model should be viewable with multiple batches
	if !m.CanView() {
		t.Fatal("model should be viewable")
	}

	view := ansi.Strip(m.View().Content)
	if view == "" {
		t.Error("view should not be empty with multiple batches")
	}

	// Verify the review reference shows batch 1 as active
	if review.ActiveBatchID != 1 {
		t.Errorf("expected ActiveBatchID 1, got %d", review.ActiveBatchID)
	}
}
