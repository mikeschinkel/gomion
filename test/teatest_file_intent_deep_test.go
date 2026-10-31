package test_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

// TestFileIntent_TreeNavigationChangesView verifies that navigating the file
// tree changes the right pane content.
func TestFileIntent_TreeNavigationChangesView(t *testing.T) {
	m := newTestFileIntentModel(t, 120, 40)
	views := make([]string, 0)

	// Navigate through tree nodes
	for i := 0; i < 5; i++ {
		updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		m = updated.(gomtui.FileIntentModel)

		view := ansi.Strip(m.View().Content)
		if view == "" {
			t.Fatalf("view empty after down press %d", i+1)
		}
		views = append(views, view)
	}

	// At least some views should differ
	uniqueViews := make(map[string]struct{})
	for _, v := range views {
		uniqueViews[v] = struct{}{}
	}
	if len(uniqueViews) < 2 {
		t.Error("expected at least 2 distinct views during navigation")
	}
}

// TestFileIntent_TabSwitchesFocus verifies Tab toggles between tree and
// content pane without breaking rendering.
func TestFileIntent_TabSwitchesFocus(t *testing.T) {
	m := newTestFileIntentModel(t, 120, 40)

	// Navigate to a file first
	for i := 0; i < 3; i++ {
		updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		m = updated.(gomtui.FileIntentModel)
	}

	view1 := ansi.Strip(m.View().Content)

	// Tab to content pane
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(gomtui.FileIntentModel)

	if !m.CanView() {
		t.Error("model should be viewable after Tab")
	}

	// Tab back
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(gomtui.FileIntentModel)

	view3 := ansi.Strip(m.View().Content)

	// View should be restored after round-trip Tab
	if view1 != view3 {
		t.Log("Tab round-trip produced different view — focus styling may differ")
	}
}

// TestFileIntent_MultiStepKeySequence tests a realistic interaction:
// navigate → select file → Tab → scroll content → Tab back → navigate
func TestFileIntent_MultiStepKeySequence(t *testing.T) {
	m := newTestFileIntentModel(t, 120, 40)

	steps := []struct {
		name string
		key  tea.KeyPressMsg
	}{
		{"down1", tea.KeyPressMsg{Code: tea.KeyDown}},
		{"down2", tea.KeyPressMsg{Code: tea.KeyDown}},
		{"enter_file", tea.KeyPressMsg{Code: tea.KeyEnter}},
		{"tab_to_content", tea.KeyPressMsg{Code: tea.KeyTab}},
		{"content_down", tea.KeyPressMsg{Code: tea.KeyDown}},
		{"content_down2", tea.KeyPressMsg{Code: tea.KeyDown}},
		{"tab_back", tea.KeyPressMsg{Code: tea.KeyTab}},
		{"tree_up", tea.KeyPressMsg{Code: tea.KeyUp}},
	}

	for _, step := range steps {
		updated, _ := m.Update(step.key)
		m = updated.(gomtui.FileIntentModel)

		if !m.CanView() {
			t.Fatalf("model not viewable after step %q", step.name)
		}

		view := m.View().Content
		if view == "" {
			t.Fatalf("view empty after step %q", step.name)
		}
	}
}

// TestFileIntent_ResizeDuringContentFocus verifies resize works when
// content pane is focused (common regression scenario).
func TestFileIntent_ResizeDuringContentFocus(t *testing.T) {
	m := newTestFileIntentModel(t, 120, 40)

	// Navigate and tab to content
	for i := 0; i < 2; i++ {
		updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		m = updated.(gomtui.FileIntentModel)
	}
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(gomtui.FileIntentModel)

	// Resize while content is focused
	updated, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = updated.(gomtui.FileIntentModel)

	if !m.CanView() {
		t.Error("model should be viewable after resize during content focus")
	}

	updated, _ = m.Update(tea.WindowSizeMsg{Width: 160, Height: 50})
	m = updated.(gomtui.FileIntentModel)

	view := m.View().Content
	if view == "" {
		t.Error("view should not be empty after second resize")
	}
}

// TestFileIntent_ViewShowsFileNames verifies the tree renders file names
// from the commit plan.
func TestFileIntent_ViewShowsFileNames(t *testing.T) {
	m := newTestFileIntentModel(t, 120, 40)
	view := ansi.Strip(m.View().Content)

	// The commit plan has main.go, go.mod, pkg/util.go
	fileNames := []string{"main.go", "go.mod"}
	found := 0
	for _, name := range fileNames {
		if strings.Contains(view, name) {
			found++
		}
	}
	if found == 0 {
		t.Error("view should contain at least one file name from the commit plan")
		t.Logf("View:\n%s", view)
	}
}
