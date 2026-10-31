package test_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gogit"
)

func TestFindSubmoduleDirs(t *testing.T) {
	// Create a temp directory structure mimicking a multi-module repo:
	// root/
	//   go.mod          (root module)
	//   dtx/
	//     go.mod        (submodule)
	//     test/
	//       go.mod      (sub-submodule)
	//   appinfo/
	//     go.mod        (submodule)
	//     test/
	//       go.mod      (sub-submodule)
	//   test/
	//     go.mod        (submodule)
	//   src/
	//     foo.go        (no go.mod — part of root module)

	tmpDir := t.TempDir()

	dirs := []string{
		"dtx",
		"dtx/test",
		"appinfo",
		"appinfo/test",
		"test",
		"src",
	}
	for _, d := range dirs {
		err := os.MkdirAll(filepath.Join(tmpDir, d), 0755)
		if err != nil {
			t.Fatalf("MkdirAll(%q): %v", d, err)
		}
	}

	// Create go.mod files
	goModFiles := []string{
		"go.mod",
		"dtx/go.mod",
		"dtx/test/go.mod",
		"appinfo/go.mod",
		"appinfo/test/go.mod",
		"test/go.mod",
	}
	for _, f := range goModFiles {
		err := os.WriteFile(filepath.Join(tmpDir, f), []byte("module example\n"), 0644)
		if err != nil {
			t.Fatalf("WriteFile(%q): %v", f, err)
		}
	}

	// Also create a non-go.mod file in src/ (should be ignored)
	err := os.WriteFile(filepath.Join(tmpDir, "src/foo.go"), []byte("package src\n"), 0644)
	if err != nil {
		t.Fatalf("WriteFile(src/foo.go): %v", err)
	}

	// Run gogit.FindSubmoduleDirs on root
	excludes := gogit.FindSubmoduleDirs(dt.DirPath(tmpDir))

	// Convert to a set for easy lookup
	excludeSet := make(map[string]bool)
	for _, e := range excludes {
		excludeSet[string(e)] = true
	}

	// Expected submodule dirs (relative to root)
	expected := []string{"dtx", "dtx/test", "appinfo", "appinfo/test", "test"}
	for _, e := range expected {
		if !excludeSet[e] {
			t.Errorf("gogit.FindSubmoduleDirs: missing expected exclude %q; got %v", e, excludes)
		}
	}

	// Should NOT include "src" (no go.mod there)
	if excludeSet["src"] {
		t.Errorf("gogit.FindSubmoduleDirs: should not include 'src' (no go.mod); got %v", excludes)
	}

	// Should NOT include "" or "." (root module's own go.mod)
	if excludeSet[""] || excludeSet["."] {
		t.Errorf("gogit.FindSubmoduleDirs: should not include root module; got %v", excludes)
	}

	// Total count
	if len(excludes) != len(expected) {
		t.Errorf("gogit.FindSubmoduleDirs: expected %d excludes, got %d: %v", len(expected), len(excludes), excludes)
	}
}

func TestFindSubmoduleDirsForSubmodule(t *testing.T) {
	// Test finding submodule dirs from a non-root module directory.
	// Structure:
	// root/
	//   go.mod
	//   sub/
	//     go.mod        (the module we're checking)
	//     nested/
	//       go.mod      (sub-submodule — should be excluded)
	//     src/
	//       code.go     (no go.mod — part of sub module)

	tmpDir := t.TempDir()

	dirs := []string{"sub", "sub/nested", "sub/src"}
	for _, d := range dirs {
		err := os.MkdirAll(filepath.Join(tmpDir, d), 0755)
		if err != nil {
			t.Fatalf("MkdirAll(%q): %v", d, err)
		}
	}

	goModFiles := []string{"go.mod", "sub/go.mod", "sub/nested/go.mod"}
	for _, f := range goModFiles {
		err := os.WriteFile(filepath.Join(tmpDir, f), []byte("module example\n"), 0644)
		if err != nil {
			t.Fatalf("WriteFile(%q): %v", f, err)
		}
	}

	// Check from sub/ directory (as if modulePath="sub")
	subDir := filepath.Join(tmpDir, "sub")
	excludes := gogit.FindSubmoduleDirs(dt.DirPath(subDir))

	if len(excludes) != 1 {
		t.Fatalf("expected 1 exclude from sub/, got %d: %v", len(excludes), excludes)
	}
	if string(excludes[0]) != "nested" {
		t.Errorf("expected exclude 'nested', got %q", excludes[0])
	}
}

func TestFindSubmoduleDirsNoSubmodules(t *testing.T) {
	// Single-module repo — no submodule dirs to exclude
	tmpDir := t.TempDir()
	err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module example\n"), 0644)
	if err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	excludes := gogit.FindSubmoduleDirs(dt.DirPath(tmpDir))
	if len(excludes) != 0 {
		t.Errorf("expected 0 excludes for single-module repo, got %d: %v", len(excludes), excludes)
	}
}

func TestFindSubmoduleDirsOnRealGoDT(t *testing.T) {
	// Smoke test against the actual go-dt repo if it exists
	goDTDir := "/Users/mikeschinkel/Projects/go-pkgs/go-dt"
	if _, err := os.Stat(filepath.Join(goDTDir, "go.mod")); err != nil {
		t.Skip("go-dt repo not found at expected path")
	}

	excludes := gogit.FindSubmoduleDirs(dt.DirPath(goDTDir))

	// Convert to set for checking
	excludeSet := make(map[string]bool)
	for _, e := range excludes {
		excludeSet[string(e)] = true
	}

	// go-dt has submodules: dtx, dtx/test, appinfo, appinfo/test, test, dtglob, dtglob/test, examples/basic_usage
	knownSubmodules := []string{"dtx", "appinfo", "test"}
	for _, sub := range knownSubmodules {
		if !excludeSet[sub] {
			t.Errorf("expected go-dt submodule %q in excludes; got %v", sub, excludes)
		}
	}

	t.Logf("go-dt submodule dirs found: %v", excludes)
}

func TestModuleDirtyCheckWithGitStatus(t *testing.T) {
	// Integration test: use StatusCounts with ExcludePaths on the actual go-dt
	// repo to verify that the root module is correctly reported as clean when
	// only submodule files are dirty.
	goDTDir := dt.DirPath("/Users/mikeschinkel/Projects/go-pkgs/go-dt")
	if _, err := os.Stat(filepath.Join(string(goDTDir), "go.mod")); err != nil {
		t.Skip("go-dt repo not found at expected path")
	}

	repo, err := gitutils.OpenRepo(context.Background(), goDTDir)
	if err != nil {
		t.Fatalf("OpenRepo: %v", err)
	}

	// First, get raw status to see what we're working with
	rawStatus, err := repo.Status(context.Background(), nil)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	t.Logf("Raw git status output:\n%s", rawStatus)

	// Parse each line manually to verify counts
	// TrimRight (not TrimSpace): leading chars are meaningful git status codes
	lines := strings.Split(strings.TrimRight(rawStatus, "\n\r"), "\n")
	for i, line := range lines {
		if line == "" || len(line) < 3 {
			continue
		}
		x := line[0]
		y := line[1]
		fp := strings.TrimSpace(line[3:])
		isStaged := x != ' ' && x != '?'
		isUnstaged := y != ' ' && y != '?'
		isUntracked := x == '?' && y == '?'
		t.Logf("  line[%d]: x=%q y=%q path=%q staged=%v unstaged=%v untracked=%v",
			i, string(x), string(y), fp, isStaged, isUnstaged, isUntracked)
	}

	// Discover submodule dirs (same logic as loadModuleStatusCmd)
	submoduleDirs := gogit.FindSubmoduleDirs(repo.Root)
	t.Logf("repo.Root: %s", repo.Root)
	t.Logf("submoduleDirs: %v", submoduleDirs)

	ctx := context.Background()

	// Get counts excluding submodule dirs
	counts, err := repo.StatusCounts(ctx, &gitutils.StatusArgs{
		ExcludePaths: submoduleDirs,
	})
	if err != nil {
		t.Fatalf("StatusCounts with excludes: %v", err)
	}

	isDirty := counts.Staged+counts.Unstaged+counts.Untracked > 0
	t.Logf("StatusCounts: staged=%d unstaged=%d untracked=%d isDirty=%v",
		counts.Staged, counts.Unstaged, counts.Untracked, isDirty)

	// For comparison, also check without exclusion
	countsAll, err := repo.StatusCounts(ctx, nil)
	if err != nil {
		t.Fatalf("StatusCounts without excludes: %v", err)
	}
	isDirtyAll := countsAll.Staged+countsAll.Unstaged+countsAll.Untracked > 0
	t.Logf("Without exclusion: staged=%d unstaged=%d untracked=%d isDirty=%v",
		countsAll.Staged, countsAll.Unstaged, countsAll.Untracked, isDirtyAll)

	if isDirtyAll && !isDirty {
		t.Logf("SUCCESS: Repo is dirty overall but root module is clean after excluding submodules")
	}
	if isDirty {
		t.Logf("Root module IS dirty — there are non-submodule dirty files")
	}
}
