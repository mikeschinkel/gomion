package test_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func TestApp_ViewBeforeBootstrap(t *testing.T) {
	m := newTestAppModel(t)
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	app := updated.(gomtui.AppModel)

	output := ansi.Strip(app.View().Content)
	if !strings.Contains(output, "Initializing") {
		t.Errorf("expected 'Initializing' in view before bootstrap, got: %s", output)
	}
}

func TestApp_ResizePropagates(t *testing.T) {
	m := newTestAppModel(t)

	// First resize
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	app := updated.(gomtui.AppModel)
	view80 := ansi.Strip(app.View().Content)

	// Second resize
	updated, _ = app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = updated.(gomtui.AppModel)
	view120 := ansi.Strip(app.View().Content)

	// Both should produce content (Initializing... at different sizes)
	if view80 == "" || view120 == "" {
		t.Error("views should not be empty after resize")
	}
}

func TestApp_MultipleResizesDoNotPanic(t *testing.T) {
	m := newTestAppModel(t)

	sizes := []struct{ w, h int }{
		{80, 24},
		{120, 40},
		{60, 20},
		{200, 60},
		{40, 10},
		{80, 24},
	}

	var app gomtui.AppModel
	for _, sz := range sizes {
		updated, _ := m.Update(tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
		app = updated.(gomtui.AppModel)
		m = app

		// View should not panic
		view := app.View().Content
		if view == "" {
			t.Errorf("view should not be empty at %dx%d", sz.w, sz.h)
		}
	}
}
