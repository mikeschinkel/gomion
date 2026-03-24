package gogit_test

import (
	"os"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gogit"
)

func TestModuleScopeContainsFile_RootModule(t *testing.T) {
	scope := &gogit.ModuleScope{
		ModulePath:   "",
		ExcludePaths: []dt.PathSegments{"sub", "sub/nested"},
	}

	tests := []struct {
		path string
		want bool
	}{
		{"main.go", true},
		{"pkg/util.go", true},
		{"sub/foo.go", false},
		{"sub/nested/bar.go", false},
		{"submarine/ok.go", true}, // "submarine" does not start with "sub/"
	}

	for _, tt := range tests {
		got := scope.ContainsFile(dt.RelFilepath(tt.path))
		if got != tt.want {
			t.Errorf("ContainsFile(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestModuleScopeContainsFile_NestedModule(t *testing.T) {
	scope := &gogit.ModuleScope{
		ModulePath:   "gommod",
		ExcludePaths: []dt.PathSegments{"gompkg/sub"},
	}

	tests := []struct {
		path string
		want bool
	}{
		{"gommod/main.go", true},
		{"gommod/gompkg/foo.go", true},
		{"gommod/gompkg/sub/bar.go", false},
		{"other/main.go", false},
		{"main.go", false},
	}

	for _, tt := range tests {
		got := scope.ContainsFile(dt.RelFilepath(tt.path))
		if got != tt.want {
			t.Errorf("ContainsFile(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestModuleScopeContainsFile_NoExclusions(t *testing.T) {
	scope := &gogit.ModuleScope{
		ModulePath:   "lib",
		ExcludePaths: nil,
	}

	tests := []struct {
		path string
		want bool
	}{
		{"lib/foo.go", true},
		{"lib/sub/bar.go", true},
		{"other/foo.go", false},
	}

	for _, tt := range tests {
		got := scope.ContainsFile(dt.RelFilepath(tt.path))
		if got != tt.want {
			t.Errorf("ContainsFile(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestModuleScopeFilterFiles(t *testing.T) {
	scope := &gogit.ModuleScope{
		ModulePath:   "gommod",
		ExcludePaths: []dt.PathSegments{"sub"},
	}

	files := []dt.RelFilepath{
		"gommod/main.go",
		"gommod/sub/nested.go",
		"other/file.go",
		"gommod/pkg/util.go",
	}

	got := scope.FilterFiles(files)
	want := []dt.RelFilepath{"gommod/main.go", "gommod/pkg/util.go"}

	if len(got) != len(want) {
		t.Fatalf("FilterFiles: got %d files, want %d", len(got), len(want))
	}
	for i, f := range got {
		if f != want[i] {
			t.Errorf("FilterFiles[%d] = %q, want %q", i, f, want[i])
		}
	}
}

func TestModuleScopeFilterTreeFiles(t *testing.T) {
	scope := &gogit.ModuleScope{
		ModulePath:   "",
		ExcludePaths: []dt.PathSegments{"vendor"},
	}

	files := []*teatree.File{
		teatree.NewFile("main.go", nil),
		teatree.NewFile("vendor/lib.go", nil),
		teatree.NewFile("pkg/util.go", nil),
	}

	got := scope.FilterTreeFiles(files)
	if len(got) != 2 {
		t.Fatalf("FilterTreeFiles: got %d files, want 2", len(got))
	}
	if got[0].Path != "main.go" {
		t.Errorf("FilterTreeFiles[0] = %q, want %q", got[0].Path, "main.go")
	}
	if got[1].Path != "pkg/util.go" {
		t.Errorf("FilterTreeFiles[1] = %q, want %q", got[1].Path, "pkg/util.go")
	}
}

func TestCommitGroupScopeFilterFiles(t *testing.T) {
	group := &gogit.CommitGroupScope{
		Members: []*gogit.ModuleScope{
			{ModulePath: "gommod", ExcludePaths: []dt.PathSegments{"gompkg"}},
			{ModulePath: "gommod/gompkg", ExcludePaths: nil},
		},
	}

	files := []dt.RelFilepath{
		"gommod/main.go",
		"gommod/gompkg/engine.go",
		"gommod/gompkg/plan.go",
		"other/file.go",
		"main.go",
	}

	got := group.FilterFiles(files)
	want := []dt.RelFilepath{
		"gommod/main.go",
		"gommod/gompkg/engine.go",
		"gommod/gompkg/plan.go",
	}

	if len(got) != len(want) {
		t.Fatalf("CommitGroupScope.FilterFiles: got %d files, want %d", len(got), len(want))
	}
	for i, f := range got {
		if f != want[i] {
			t.Errorf("CommitGroupScope.FilterFiles[%d] = %q, want %q", i, f, want[i])
		}
	}
}

func TestCommitGroupScopeContainsFile(t *testing.T) {
	group := &gogit.CommitGroupScope{
		Members: []*gogit.ModuleScope{
			{ModulePath: "lib", ExcludePaths: []dt.PathSegments{"test"}},
			{ModulePath: "cmd", ExcludePaths: nil},
		},
	}

	tests := []struct {
		path string
		want bool
	}{
		{"lib/foo.go", true},
		{"lib/test/bar.go", false},
		{"cmd/main.go", true},
		{"cmd/sub/util.go", true},
		{"other/nope.go", false},
	}

	for _, tt := range tests {
		got := group.ContainsFile(dt.RelFilepath(tt.path))
		if got != tt.want {
			t.Errorf("CommitGroupScope.ContainsFile(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestFSScopeSource(t *testing.T) {
	// Use a temp directory with known structure
	tmpDir := t.TempDir()

	// Create: root/go.mod, root/sub/go.mod, root/sub/nested/go.mod
	dirs := []string{"", "sub", "sub/nested"}
	for _, d := range dirs {
		var dir string
		if d == "" {
			dir = tmpDir
		} else {
			dir = tmpDir + "/" + d
			if mkErr := os.MkdirAll(dir, 0755); mkErr != nil {
				t.Fatalf("mkdir %q: %v", dir, mkErr)
			}
		}
		if writeErr := os.WriteFile(dir+"/go.mod", []byte("module example\n"), 0644); writeErr != nil {
			t.Fatalf("write go.mod in %q: %v", dir, writeErr)
		}
	}

	source := &gogit.FSScopeSource{RepoDir: dt.DirPath(tmpDir)}

	// From root: should find sub and sub/nested
	rootExcludes := source.NestedModulePaths("")
	if len(rootExcludes) != 2 {
		t.Fatalf("root NestedModulePaths: got %d, want 2: %v", len(rootExcludes), rootExcludes)
	}

	// From sub: should find nested
	subExcludes := source.NestedModulePaths("sub")
	if len(subExcludes) != 1 {
		t.Fatalf("sub NestedModulePaths: got %d, want 1: %v", len(subExcludes), subExcludes)
	}
	if string(subExcludes[0]) != "nested" {
		t.Errorf("sub NestedModulePaths[0] = %q, want %q", subExcludes[0], "nested")
	}
}
