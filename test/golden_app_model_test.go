package test_test

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/golden"
	"github.com/mikeschinkel/go-testutil"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func newTestAppModel(t *testing.T) gomtui.AppModel {
	t.Helper()
	repo := fakeRepo(t)
	return gomtui.NewAppModel(repo.Root, gomtui.AppModelArgs{
		Context:     fakeContext(),
		UserRepo:    repo,
		Logger:      testLogger(),
		Writer:      testutil.NewBufferedWriter(),
		Config:      nil,
		CommitScope: gomion.ModuleScope,
	})
}

// Before bootstrap, AppModel has no viewStack → View() returns "Initializing..."
func TestAppModel_Golden_NoViewStack_80x24(t *testing.T) {
	m := newTestAppModel(t)
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = updated.(gomtui.AppModel)
	output := ansi.Strip(m.View().Content)
	golden.RequireEqual(t, []byte(output))
}

func TestAppModel_Golden_NoViewStack_120x40(t *testing.T) {
	m := newTestAppModel(t)
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = updated.(gomtui.AppModel)
	output := ansi.Strip(m.View().Content)
	golden.RequireEqual(t, []byte(output))
}
