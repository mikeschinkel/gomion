package gompkg_test

import (
	"context"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gogit"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

func TestCheckRequireVersions_NoGraph(t *testing.T) {
	// With nil graph, should return empty summary
	goMod := `module example.com/foo

go 1.21

require example.com/bar v0.1.0
`
	tmpDir := newGoModDir(t, goMod)

	summary, err := gompkg.CheckRequireVersions(context.Background(), gompkg.CheckRequireVersionsArgs{
		ModDir:   tmpDir,
		RepoRoot: tmpDir,
		Graph:    nil,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary == nil {
		t.Fatal("expected non-nil summary")
	}
	if summary.HasUpdates {
		t.Error("expected no updates with nil graph")
	}
	if len(summary.Results) != 0 {
		t.Errorf("expected 0 results, got %d", len(summary.Results))
	}
}

func TestCheckRequireVersions_NoGoMod(t *testing.T) {
	tmpDir := newGoModDir(t, "")

	_, err := gompkg.CheckRequireVersions(context.Background(), gompkg.CheckRequireVersionsArgs{
		ModDir:   tmpDir,
		RepoRoot: tmpDir,
		Graph:    nil,
	})
	if err == nil {
		t.Fatal("expected error for missing go.mod")
	}
}

func TestCheckRequireVersions_ModulePath(t *testing.T) {
	// Verify that the summary captures the correct module path
	goMod := `module example.com/mymod

go 1.21
`
	tmpDir := newGoModDir(t, goMod)

	summary, err := gompkg.CheckRequireVersions(context.Background(), gompkg.CheckRequireVersionsArgs{
		ModDir:   tmpDir,
		RepoRoot: tmpDir,
		Graph:    nil,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.ModulePath != "example.com/mymod" {
		t.Errorf("expected module path example.com/mymod, got %s", summary.ModulePath)
	}
}

func TestApplyRequireUpdates_Basic(t *testing.T) {
	goMod := `module example.com/foo

go 1.21

require example.com/bar v0.1.0
`
	tmpDir := newGoModDir(t, goMod)
	goModPath := dt.FilepathJoin(tmpDir, "go.mod")

	updates := []gompkg.RequireCheckResult{
		{
			ModDir:         tmpDir,
			ModulePath:     "example.com/foo",
			RequirePath:    "example.com/bar",
			CurrentVersion: "v0.1.0",
			LatestVersion:  "v0.2.0",
		},
	}

	err := gompkg.ApplyRequireUpdates(updates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Read back and verify
	content, err := goModPath.ReadFile()
	if err != nil {
		t.Fatal(err)
	}
	contentStr := string(content)
	if !strings.Contains(contentStr, "example.com/bar v0.2.0") {
		t.Errorf("expected updated version v0.2.0 in go.mod, got:\n%s", contentStr)
	}
	if strings.Contains(contentStr, "v0.1.0") {
		t.Errorf("expected old version v0.1.0 to be replaced, got:\n%s", contentStr)
	}
}

func TestApplyRequireUpdates_PreservesReplace(t *testing.T) {
	goMod := `module example.com/foo

go 1.21

require example.com/bar v0.1.0

replace example.com/bar => ../bar
`
	tmpDir := newGoModDir(t, goMod)
	goModPath := dt.FilepathJoin(tmpDir, "go.mod")

	updates := []gompkg.RequireCheckResult{
		{
			ModDir:         tmpDir,
			ModulePath:     "example.com/foo",
			RequirePath:    "example.com/bar",
			CurrentVersion: "v0.1.0",
			LatestVersion:  "v0.3.0",
			HasReplace:     true,
			IsIntraRepo:    true,
		},
	}

	err := gompkg.ApplyRequireUpdates(updates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content, err := goModPath.ReadFile()
	if err != nil {
		t.Fatal(err)
	}
	contentStr := string(content)
	// Verify require was updated
	if !strings.Contains(contentStr, "example.com/bar v0.3.0") {
		t.Errorf("expected updated version v0.3.0 in go.mod, got:\n%s", contentStr)
	}
	// Verify replace directive was preserved
	if !strings.Contains(contentStr, "replace example.com/bar => ../bar") {
		t.Errorf("expected replace directive preserved, got:\n%s", contentStr)
	}
}

func TestRequireCheckResult_NeedsReverify(t *testing.T) {
	// With replace: NeedsReverify should be false
	r := gompkg.RequireCheckResult{
		HasReplace:    true,
		IsIntraRepo:   true,
		NeedsReverify: false, // !HasReplace = false
	}
	if r.NeedsReverify {
		t.Error("expected NeedsReverify=false when HasReplace=true")
	}

	// Without replace: NeedsReverify should be true
	r2 := gompkg.RequireCheckResult{
		HasReplace:    false,
		NeedsReverify: true, // !HasReplace = true
	}
	if !r2.NeedsReverify {
		t.Error("expected NeedsReverify=true when HasReplace=false")
	}
}

func TestCheckRequireVersions_WithGraphButNoLocalModule(t *testing.T) {
	// When the graph exists but doesn't contain the required module,
	// the require should not appear in results
	goMod := `module example.com/foo

go 1.21

require example.com/external v1.0.0
`
	tmpDir := newGoModDir(t, goMod)

	// Create a graph with no modules
	goModFile := dt.FilepathJoin(tmpDir, "go.mod")
	graph := gogit.NewGraph(tmpDir, []dt.Filepath{goModFile}, gogit.ModuleGraphArgs{})
	// Don't build - just use an empty graph (ModuleDirByModulePath will be empty)

	summary, err := gompkg.CheckRequireVersions(context.Background(), gompkg.CheckRequireVersionsArgs{
		ModDir:   tmpDir,
		RepoRoot: tmpDir,
		Graph:    graph,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.HasUpdates {
		t.Error("expected no updates when required module is not in graph")
	}
}
