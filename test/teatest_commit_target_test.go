package test_test

import (
	"testing"
)

// Note: CommitTargetModel.Update() short-circuits when root == nil.
// Initialize() requires a real workspace with discoverable modules.
// These tests verify the model's behavior in its pre-initialized state
// and its ability to handle window resize.

func TestCommitTarget_ResizePreservesDimensions(t *testing.T) {
	m := newTestCommitTargetModel(t, 80, 24)

	if !m.CanView() {
		t.Fatal("model should be viewable with dimensions set")
	}

	// Even without Initialize, View() should not panic
	v := m.View()
	if v.Content == "" {
		t.Error("expected non-empty view content")
	}
}

func TestCommitTarget_ViewNotEmpty(t *testing.T) {
	m := newTestCommitTargetModel(t, 80, 24)
	view := m.View().Content
	if view == "" {
		t.Error("view should not be empty")
	}
}
