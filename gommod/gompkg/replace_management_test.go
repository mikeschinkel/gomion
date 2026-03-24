package gompkg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

func TestSaveAndRemoveExternalReplaces(t *testing.T) {
	// Create a temp directory structure simulating a repo with a module
	repoDir := t.TempDir()
	modDir := filepath.Join(repoDir, "mymod")
	err := os.MkdirAll(modDir, 0755)
	if err != nil {
		t.Fatal(err)
	}

	// Create an intra-repo directory for the intra-repo replace to point to
	internalDir := filepath.Join(repoDir, "internal", "pkg")
	err = os.MkdirAll(internalDir, 0755)
	if err != nil {
		t.Fatal(err)
	}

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

	goModPath := filepath.Join(modDir, "go.mod")
	goSumPath := filepath.Join(modDir, "go.sum")

	err = os.WriteFile(goModPath, []byte(goModContent), 0644)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(goSumPath, []byte(goSumContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	// Save and remove external replaces
	backup, err := SaveAndRemoveExternalReplaces(
		dt.DirPath(repoDir),
		dt.DirPath(modDir),
	)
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
	modifiedBytes, err := os.ReadFile(goModPath)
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
	err = RestoreGoMod(backup)
	if err != nil {
		t.Fatalf("RestoreGoMod() error = %v", err)
	}

	// Verify go.mod restored
	restoredMod, err := os.ReadFile(goModPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(restoredMod) != goModContent {
		t.Error("restored go.mod doesn't match original")
	}

	// Verify go.sum restored
	restoredSum, err := os.ReadFile(goSumPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(restoredSum) != goSumContent {
		t.Error("restored go.sum doesn't match original")
	}
}

func TestSaveAndRemoveExternalReplaces_NoExternals(t *testing.T) {
	repoDir := t.TempDir()
	modDir := filepath.Join(repoDir, "mymod")
	err := os.MkdirAll(modDir, 0755)
	if err != nil {
		t.Fatal(err)
	}

	// Create intra-repo target
	internalDir := filepath.Join(repoDir, "internal", "pkg")
	err = os.MkdirAll(internalDir, 0755)
	if err != nil {
		t.Fatal(err)
	}

	goModContent := `module example.com/mymod

go 1.22

replace example.com/internal => ../internal/pkg
`
	err = os.WriteFile(filepath.Join(modDir, "go.mod"), []byte(goModContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	backup, err := SaveAndRemoveExternalReplaces(
		dt.DirPath(repoDir),
		dt.DirPath(modDir),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if backup != nil {
		t.Error("expected nil backup when no external replaces exist")
	}
}

func TestRestoreGoMod_NilBackup(t *testing.T) {
	err := RestoreGoMod(nil)
	if err != nil {
		t.Errorf("RestoreGoMod(nil) should be no-op, got error: %v", err)
	}
}
