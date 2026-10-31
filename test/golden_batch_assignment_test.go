package test_test

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/golden"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func newTestBatchAssignmentModel(t *testing.T, width, height int) gomtui.BatchAssignmentModel {
	t.Helper()
	repo := fakeGitRepo(t)
	review := fakeCommitReview(repo.Root)
	files := []dt.RelFilepath{"main.go", "go.mod", "pkg/util.go"}

	m, err := gomtui.NewBatchAssignmentModel(gomtui.BatchAssignmentModelArgs{
		Context:     fakeContext(),
		Logger:      testLogger(),
		Repo:        repo,
		ModulePath:  "",
		Review:      review,
		CommitFiles: files,
		Palette:     fakePalette(),
		Theme:       fakeTheme(),
		Width:       width,
		Height:      height,
		IsVerified:  false,
		KeyRegistry: fakeKeyRegistry(),
	})
	if err != nil {
		t.Fatalf("NewBatchAssignmentModel: %v", err)
	}
	return m
}

func TestBatchAssignmentModel_Golden_80x24(t *testing.T) {
	m := newTestBatchAssignmentModel(t, 80, 24)
	output := ansi.Strip(m.View().Content)
	golden.RequireEqual(t, []byte(output))
}

func TestBatchAssignmentModel_Golden_120x40(t *testing.T) {
	m := newTestBatchAssignmentModel(t, 120, 40)
	output := ansi.Strip(m.View().Content)
	golden.RequireEqual(t, []byte(output))
}
