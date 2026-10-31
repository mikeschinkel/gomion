package test_test

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/golden"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func newTestFileIntentModel(t *testing.T, width, height int) gomtui.FileIntentModel {
	t.Helper()
	repo := fakeGitRepo(t)
	cp := fakeCommitPlan(repo.Root)

	// Ensure at least one fileset exists
	var fs *gompkg.PlanFileset
	if len(cp.Filesets) > 0 {
		fs = cp.Filesets[0]
	} else {
		fs = gompkg.NewPlanFileset(cp, "")
		cp.Filesets = append(cp.Filesets, fs)
	}

	return gomtui.NewFileIntentModel(gomtui.FileIntentModelArgs{
		Context:          fakeContext(),
		Logger:           testLogger(),
		UserRepo:         repo,
		ModulePath:       "",
		CommitPlan:       cp,
		PlanFileset:      fs,
		Width:            width,
		Height:           height,
		CommitScope:      gomion.ModuleScope,
		HasDependencies:  false,
		CommitGroupPaths: []dt.RelDirPath{""},
		Palette:          fakePalette(),
		Theme:            fakeTheme(),
		KeyRegistry:      fakeKeyRegistry(),
	})
}

func TestFileIntentModel_Golden_80x24(t *testing.T) {
	m := newTestFileIntentModel(t, 80, 24)
	output := ansi.Strip(m.View().Content)
	golden.RequireEqual(t, []byte(output))
}

func TestFileIntentModel_Golden_120x40(t *testing.T) {
	m := newTestFileIntentModel(t, 120, 40)
	output := ansi.Strip(m.View().Content)
	golden.RequireEqual(t, []byte(output))
}
