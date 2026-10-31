package test_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func TestFileIntent_CanViewAfterConstruction(t *testing.T) {
	m := newTestFileIntentModel(t, 80, 24)
	if !m.CanView() {
		t.Fatal("model should be viewable after construction")
	}
}

func TestFileIntent_ViewContainsFiles(t *testing.T) {
	m := newTestFileIntentModel(t, 80, 24)
	output := ansi.Strip(m.View().Content)

	if len(strings.TrimSpace(output)) == 0 {
		t.Error("view should contain non-whitespace content")
	}

	// Should show at least one file from the commit plan
	hasFile := strings.Contains(output, "main.go") ||
		strings.Contains(output, "go.mod") ||
		strings.Contains(output, "util.go")
	if !hasFile {
		t.Logf("View output:\n%s", output)
		t.Error("view should contain at least one test file name")
	}
}

func TestFileIntent_ResizePreservesCanView(t *testing.T) {
	m := newTestFileIntentModel(t, 80, 24)

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	result := updated.(gomtui.FileIntentModel)

	if !result.CanView() {
		t.Error("model should be viewable after resize")
	}
}

func TestFileIntent_EscapeProducesCommand(t *testing.T) {
	m := newTestFileIntentModel(t, 80, 24)

	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if cmd == nil {
		t.Fatal("expected a command from Escape key")
	}

	// FileIntentModel may batch DrillUpMsg with other messages (e.g., save plan)
	// Verify the command executes without panic
	msg := cmd()
	if msg == nil {
		t.Error("expected a non-nil message from Escape command")
	}
}

func TestFileIntent_TabDoesNotPanic(t *testing.T) {
	m := newTestFileIntentModel(t, 80, 24)

	// Tab should switch between tree and content panes
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	result := updated.(gomtui.FileIntentModel)

	if !result.CanView() {
		t.Error("model should be viewable after Tab")
	}

	view := result.View().Content
	if view == "" {
		t.Error("view should not be empty after Tab")
	}
}

func TestFileIntent_ViewAfterMultipleResizes(t *testing.T) {
	m := newTestFileIntentModel(t, 80, 24)

	sizes := []struct{ w, h int }{
		{120, 40},
		{60, 20},
		{200, 60},
		{80, 24},
	}

	for _, sz := range sizes {
		updated, _ := m.Update(tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
		m = updated.(gomtui.FileIntentModel)

		if !m.CanView() {
			t.Errorf("model should be viewable at %dx%d", sz.w, sz.h)
		}

		view := m.View().Content
		if view == "" {
			t.Errorf("view should not be empty at %dx%d", sz.w, sz.h)
		}
	}
}
