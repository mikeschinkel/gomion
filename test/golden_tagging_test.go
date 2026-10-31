package test_test

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/golden"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func newTestTaggingModel(t *testing.T, width, height int) gomtui.TaggingModel {
	t.Helper()
	repo := fakeRepo(t)
	return gomtui.NewTaggingModel(gomtui.TaggingModelArgs{
		Context:     fakeContext(),
		Logger:      testLogger(),
		Repo:        repo,
		ModulePath:  "",
		Width:       width,
		Height:      height,
		CommitPlan:  fakeCommitPlan(repo.Root),
		Palette:     fakePalette(),
		Theme:       fakeTheme(),
		KeyRegistry: fakeKeyRegistry(),
	})
}

func TestTaggingModel_Golden_80x24(t *testing.T) {
	m := newTestTaggingModel(t, 80, 24)
	output := ansi.Strip(m.View().Content)
	golden.RequireEqual(t, []byte(output))
}

func TestTaggingModel_Golden_120x40(t *testing.T) {
	m := newTestTaggingModel(t, 120, 40)
	output := ansi.Strip(m.View().Content)
	golden.RequireEqual(t, []byte(output))
}
