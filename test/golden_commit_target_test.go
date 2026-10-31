package test_test

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/golden"
	"github.com/mikeschinkel/go-testutil"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func newTestCommitTargetModel(t *testing.T, width, height int) gomtui.CommitTargetModel {
	t.Helper()
	repo := fakeRepo(t)
	pal := fakePalette()

	// CommitTargetModel constructor reads Logger, context, UserRepo from AppModel
	app := gomtui.NewAppModel(repo.Root, gomtui.AppModelArgs{
		Context:     fakeContext(),
		UserRepo:    repo,
		Logger:      testLogger(),
		Writer:      testutil.NewBufferedWriter(),
		Config:      nil,
		CommitScope: gomion.ModuleScope,
	})

	return gomtui.NewCommitTargetModel(gomtui.CommitTargetModelArgs{
		AppModel: &app,
		Width:    width,
		Height:   height,
		ScanDirs: []string{string(repo.Root)},
		Palette:  pal,
		Theme:    fakeTheme(),
	})
}

// Without Initialize(), CommitTargetModel has no layout (nil),
// so CanView() returns true (width > 0 && height > 0) but View()
// renders with a nil layout. This tests the dimension-only state.
func TestCommitTargetModel_Golden_80x24(t *testing.T) {
	m := newTestCommitTargetModel(t, 80, 24)
	output := ansi.Strip(m.View().Content)
	golden.RequireEqual(t, []byte(output))
}

func TestCommitTargetModel_Golden_120x40(t *testing.T) {
	m := newTestCommitTargetModel(t, 120, 40)
	output := ansi.Strip(m.View().Content)
	golden.RequireEqual(t, []byte(output))
}
