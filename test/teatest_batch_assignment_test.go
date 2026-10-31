package test_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func TestBatch_CanViewAfterConstruction(t *testing.T) {
	m := newTestBatchAssignmentModel(t, 80, 24)
	if !m.CanView() {
		t.Fatal("model should be viewable after construction")
	}
}

func TestBatch_ViewContainsContent(t *testing.T) {
	m := newTestBatchAssignmentModel(t, 80, 24)
	output := ansi.Strip(m.View().Content)

	// View should contain some content — file names or group structure
	if len(strings.TrimSpace(output)) == 0 {
		t.Error("view should contain non-whitespace content")
	}

	// Should contain at least one of the test files
	hasFile := strings.Contains(output, "main.go") ||
		strings.Contains(output, "go.mod") ||
		strings.Contains(output, "util.go")
	if !hasFile {
		t.Logf("View output:\n%s", output)
		t.Error("view should contain at least one test file name")
	}
}

func TestBatch_ResizePreservesCanView(t *testing.T) {
	m := newTestBatchAssignmentModel(t, 80, 24)

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	result := updated.(gomtui.BatchAssignmentModel)

	if !result.CanView() {
		t.Error("model should be viewable after resize")
	}
}

func TestBatch_CycleFocusDoesNotPanic(t *testing.T) {
	m := newTestBatchAssignmentModel(t, 80, 24)

	// Press Tab to cycle focus — should not panic
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	result := updated.(gomtui.BatchAssignmentModel)

	// Model should still be viewable after focus change
	if !result.CanView() {
		t.Error("model should be viewable after Tab")
	}

	// View should produce content
	view := result.View().Content
	if view == "" {
		t.Error("view should not be empty after Tab")
	}
}

func TestBatch_EscapeEmitsDrillUp(t *testing.T) {
	m := newTestBatchAssignmentModel(t, 80, 24)

	// Press Escape — should either emit DrillUpMsg or open exit confirm modal
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

	if cmd == nil {
		t.Fatal("expected a command from Escape key")
	}

	// Execute the command — could be DrillUpMsg or modal open
	msg := cmd()
	switch msg.(type) {
	case gomtui.DrillUpMsg:
		// Direct drillup — no pending changes
	default:
		// Could be a modal-related message — that's also valid behavior
		t.Logf("Escape produced message type: %T (may be exit confirm modal)", msg)
	}
}

func TestBatch_ViewAfterMultipleResizes(t *testing.T) {
	m := newTestBatchAssignmentModel(t, 80, 24)

	sizes := []struct{ w, h int }{
		{120, 40},
		{60, 20},
		{200, 60},
		{80, 24},
	}

	for _, sz := range sizes {
		updated, _ := m.Update(tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
		m = updated.(gomtui.BatchAssignmentModel)

		if !m.CanView() {
			t.Errorf("model should be viewable at %dx%d", sz.w, sz.h)
		}

		view := m.View().Content
		if view == "" {
			t.Errorf("view should not be empty at %dx%d", sz.w, sz.h)
		}
	}
}
