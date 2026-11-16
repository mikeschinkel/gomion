package gompkg_test

import (
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-fsfix"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

func TestSaveAndRemoveExternalReplaces(t *testing.T) {
	goModContent := `module example.com/mymod

go 1.22

require (
	example.com/external v1.0.0
	example.com/internal v0.1.0
)

replace example.com/external => /tmp/other-repo/external

replace example.com/internal => ../internal/pkg
`
	goSumContent := "example.com/external v1.0.0 h1:abc123=\n"

	// A repo holding a module, plus an intra-repo directory for the
	// intra-repo replace to point to
	repoDir, modDir := newReplaceRepo(t, goModContent, goSumContent)
	goModPath := dt.FilepathJoin(modDir, "go.mod")
	goSumPath := dt.FilepathJoin(modDir, "go.sum")

	// Save and remove external replaces
	backup, err := gompkg.SaveAndRemoveExternalReplaces(repoDir, modDir)
	if err != nil {
		t.Fatalf("SaveAndRemoveExternalReplaces() error = %v", err)
	}
	if backup == nil {
		t.Fatal("expected non-nil backup")
	}

	// Verify backup captured original content
	if string(backup.GoModBytes) != goModContent {
		t.Error("backup GoModBytes doesn't match original")
	}
	if string(backup.GoSumBytes) != goSumContent {
		t.Error("backup GoSumBytes doesn't match original")
	}
	if !backup.HasGoSum {
		t.Error("expected HasGoSum to be true")
	}
	if len(backup.RemovedReplaces) != 1 {
		t.Errorf("expected 1 removed replace, got %d", len(backup.RemovedReplaces))
	}
	if string(backup.RemovedReplaces[0].Old.Path) != "example.com/external" {
		t.Errorf("expected removed replace for example.com/external, got %s", backup.RemovedReplaces[0].Old.Path)
	}

	// Verify the modified go.mod on disk
	modifiedBytes, err := goModPath.ReadFile()
	if err != nil {
		t.Fatal(err)
	}
	modified := string(modifiedBytes)

	// Should NOT contain the external replace
	if strings.Contains(modified, "/tmp/other-repo") {
		t.Error("modified go.mod still contains external replace")
	}
	// Should still contain the intra-repo replace
	if !strings.Contains(modified, "../internal/pkg") {
		t.Error("modified go.mod is missing intra-repo replace")
	}

	// Now restore
	err = gompkg.RestoreGoMod(backup)
	if err != nil {
		t.Fatalf("RestoreGoMod() error = %v", err)
	}

	// Verify go.mod restored
	restoredMod, err := goModPath.ReadFile()
	if err != nil {
		t.Fatal(err)
	}
	if string(restoredMod) != goModContent {
		t.Error("restored go.mod doesn't match original")
	}

	// Verify go.sum restored
	restoredSum, err := goSumPath.ReadFile()
	if err != nil {
		t.Fatal(err)
	}
	if string(restoredSum) != goSumContent {
		t.Error("restored go.sum doesn't match original")
	}
}

func TestSaveAndRemoveExternalReplaces_NoExternals(t *testing.T) {
	goModContent := `module example.com/mymod

go 1.22

replace example.com/internal => ../internal/pkg
`
	repoDir, modDir := newReplaceRepo(t, goModContent, "")

	backup, err := gompkg.SaveAndRemoveExternalReplaces(repoDir, modDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if backup != nil {
		t.Error("expected nil backup when no external replaces exist")
	}
}

func TestRestoreGoMod_NilBackup(t *testing.T) {
	err := gompkg.RestoreGoMod(nil)
	if err != nil {
		t.Errorf("RestoreGoMod(nil) should be no-op, got error: %v", err)
	}
}

// newReplaceRepo lays out a repo directory holding module mymod (its go.mod,
// and its go.sum when goSum is not empty) and an internal/pkg directory for
// an intra-repo replace to point to. It returns the repo and module dirs.
func newReplaceRepo(t *testing.T, goMod, goSum string) (repoDir, modDir dt.DirPath) {
	t.Helper()
	root := fsfix.NewRootFixture("gompkg-replace")
	mod := root.AddDirFixture(t, "mymod", nil)
	mod.AddFileFixture(t, "go.mod", &fsfix.FileFixtureArgs{Content: goMod})
	if goSum != "" {
		mod.AddFileFixture(t, "go.sum", &fsfix.FileFixtureArgs{Content: goSum})
	}
	root.AddDirFixture(t, "internal/pkg", nil)
	root.Create(t)
	t.Cleanup(root.Cleanup)
	return root.Dir(), mod.Dir()
}
