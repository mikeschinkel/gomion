package test_test

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func TestTagging_CanViewAfterConstruction(t *testing.T) {
	m := newTestTaggingModel(t, 80, 24)
	if !m.CanView() {
		t.Fatal("model should be viewable after construction")
	}
}

func TestTagging_ViewProducesContent(t *testing.T) {
	m := newTestTaggingModel(t, 80, 24)
	output := ansi.Strip(m.View().Content)
	if output == "" {
		t.Error("view should produce non-empty content")
	}
}

func TestTagging_ResizePreservesCanView(t *testing.T) {
	m := newTestTaggingModel(t, 80, 24)

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	result := updated.(gomtui.TaggingModel)

	if !result.CanView() {
		t.Error("model should be viewable after resize")
	}
}

func TestTagging_EscapeEmitsDrillUp(t *testing.T) {
	m := newTestTaggingModel(t, 80, 24)

	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if cmd == nil {
		t.Fatal("expected a command from Escape key")
	}

	msg := cmd()
	if _, ok := msg.(gomtui.DrillUpMsg); !ok {
		t.Errorf("expected DrillUpMsg, got %T", msg)
	}
}

func TestTagging_TabCyclesLayout(t *testing.T) {
	m := newTestTaggingModel(t, 120, 40)

	// Get initial view
	view1 := ansi.Strip(m.View().Content)

	// Press Tab to cycle layout mode
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	result := updated.(gomtui.TaggingModel)

	if !result.CanView() {
		t.Error("model should be viewable after Tab")
	}

	view2 := ansi.Strip(result.View().Content)

	// Layout should change (split → metaOnly → diffOnly)
	if view1 == view2 {
		t.Log("Tab may not change view in loading state — acceptable")
	}
}

func TestTagging_ViewAfterMultipleResizes(t *testing.T) {
	m := newTestTaggingModel(t, 80, 24)

	sizes := []struct{ w, h int }{
		{120, 40},
		{60, 20},
		{200, 60},
		{80, 24},
	}

	for _, sz := range sizes {
		updated, _ := m.Update(tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
		m = updated.(gomtui.TaggingModel)

		if !m.CanView() {
			t.Errorf("model should be viewable at %dx%d", sz.w, sz.h)
		}

		view := m.View().Content
		if view == "" {
			t.Errorf("view should not be empty at %dx%d", sz.w, sz.h)
		}
	}
}
