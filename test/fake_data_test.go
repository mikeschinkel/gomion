package test_test

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func TestMain(m *testing.M) {
	dt.EnsureUserHomeDir()
	os.Exit(m.Run())
}

func testLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func fakeRepo(t *testing.T) *gitutils.Repo {
	t.Helper()
	return &gitutils.Repo{
		Root:   dt.DirPath(t.TempDir()),
		Branch: "main",
		Remote: gitutils.GitRemote{Name: "origin", Branch: "main"},
	}
}

// fakeGitRepo creates a real git repo with an initial commit and staged files.
// Use this when the model constructor runs git commands (e.g., BatchAssignmentModel).
func fakeGitRepo(t *testing.T) *gitutils.Repo {
	t.Helper()
	dir := t.TempDir()

	cmds := [][]string{
		{"git", "init", "--initial-branch=main"},
		{"git", "config", "user.email", "test@test.com"},
		{"git", "config", "user.name", "Test"},
	}
	// Create files and commit
	type fileSpec struct {
		name    string
		content string
	}
	files := []fileSpec{
		{"go.mod", "module example.com/test\n\ngo 1.25\n"},
		{"main.go", "package main\n\nfunc main() {}\n"},
		{"pkg/util.go", "package pkg\n\nfunc Util() {}\n"},
	}
	for _, f := range files {
		name := f.name
		content := f.content
		fp := dt.FilepathJoin(dt.DirPath(dir), name)
		fp.Dir().MkdirAll(0755)
		fp.WriteFile([]byte(content), 0644)
	}
	cmds = append(cmds,
		[]string{"git", "add", "."},
		[]string{"git", "commit", "-m", "initial"},
	)

	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git command %v failed: %v\n%s", args, err, out)
		}
	}

	return &gitutils.Repo{
		Root:   dt.DirPath(dir),
		Branch: "main",
		Remote: gitutils.GitRemote{Name: "origin", Branch: "main"},
	}
}

func fakePalette() gomtui.GomionPalette {
	return teautils.Palette[gomtui.GomionColors]{
		System: teautils.AdaptiveSystemPalette(nil),
		App:    gomtui.DefaultGomionColors(),
	}
}

func fakeTheme() teautils.Theme {
	return teautils.NewTheme(fakePalette().System)
}

func fakeKeyRegistry() *teautils.KeyRegistry {
	return teautils.NewKeyRegistry()
}

// fakeCommitPlan creates a CommitPlan with synthetic files for testing.
func fakeCommitPlan(repoRoot dt.DirPath) *gompkg.CommitPlan {
	cp := gompkg.NewCommitPlan(repoRoot, 3)

	files := []dt.RelFilepath{"main.go", "go.mod", "pkg/util.go"}
	for _, fp := range files {
		cp.SetFile(teatree.NewFile(fp, nil))
		cp.SetFileIntent(fp, gomion.CommitIntent)
	}

	fs := gompkg.NewPlanFileset(cp, "")
	cp.Filesets = append(cp.Filesets, fs)

	return cp
}

// fakeCommitReview creates a CommitReview with one batch, two groups, and three files.
func fakeCommitReview(repoRoot dt.DirPath) *gompkg.CommitReview {
	files := []dt.RelFilepath{"main.go", "go.mod", "pkg/util.go"}
	return gompkg.NewCommitReview(repoRoot, "", &gompkg.CommitReviewArgs{
		Files: files,
	})
}

// fakeContext returns a background context for testing.
func fakeContext() context.Context {
	return context.Background()
}

// fakeModuleNode creates a minimal dependency tree root node for testing.
func fakeModuleNode(repoRoot dt.DirPath) *teatree.Node[gompkg.GomionNodeData] {
	return gompkg.NewModuleNode(
		"example.com/test",
		repoRoot,
		repoRoot,
		"test-module",
	)
}
