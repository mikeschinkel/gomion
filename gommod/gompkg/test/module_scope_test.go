package gompkg_test

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gogit"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

func TestPlanFilesetScopeSource(t *testing.T) {
	filesets := []*gompkg.PlanFileset{
		{RelPath: ""},
		{RelPath: "gommod"},
		{RelPath: "gommod/gompkg"},
		{RelPath: "cmd/gomion"},
		{RelPath: "test"},
	}
	source := &gompkg.PlanFilesetScopeSource{Filesets: filesets}

	// From root: should exclude all non-root modules
	rootExcludes := source.NestedModulePaths("")
	if len(rootExcludes) != 4 {
		t.Errorf("root NestedModulePaths: got %d, want 4: %v", len(rootExcludes), rootExcludes)
	}

	// From gommod: should exclude gompkg (module-relative)
	gommodExcludes := source.NestedModulePaths("gommod")
	if len(gommodExcludes) != 1 {
		t.Errorf("gommod NestedModulePaths: got %d, want 1: %v", len(gommodExcludes), gommodExcludes)
	}
	if len(gommodExcludes) > 0 && string(gommodExcludes[0]) != "gompkg" {
		t.Errorf("gommod NestedModulePaths[0] = %q, want %q", gommodExcludes[0], "gompkg")
	}

	// From cmd/gomion: should exclude nothing
	cmdExcludes := source.NestedModulePaths("cmd/gomion")
	if len(cmdExcludes) != 0 {
		t.Errorf("cmd/gomion NestedModulePaths: got %d, want 0: %v", len(cmdExcludes), cmdExcludes)
	}
}

func TestComputeModuleScope(t *testing.T) {
	filesets := []*gompkg.PlanFileset{
		{RelPath: ""},
		{RelPath: "lib"},
		{RelPath: "lib/test"},
	}
	source := &gompkg.PlanFilesetScopeSource{Filesets: filesets}

	scope := gogit.ComputeModuleScope("lib", source)

	if scope.ModulePath != "lib" {
		t.Errorf("ModulePath = %q, want %q", scope.ModulePath, "lib")
	}
	if len(scope.ExcludePaths) != 1 {
		t.Fatalf("ExcludePaths: got %d, want 1", len(scope.ExcludePaths))
	}
	if string(scope.ExcludePaths[0]) != "test" {
		t.Errorf("ExcludePaths[0] = %q, want %q", scope.ExcludePaths[0], "test")
	}

	// Verify filtering works
	if !scope.ContainsFile("lib/foo.go") {
		t.Error("expected lib/foo.go to be contained")
	}
	if scope.ContainsFile("lib/test/bar.go") {
		t.Error("expected lib/test/bar.go to be excluded")
	}
}

func TestComputeCommitGroupScope(t *testing.T) {
	filesets := []*gompkg.PlanFileset{
		{RelPath: ""},
		{RelPath: "lib"},
		{RelPath: "lib/test"},
		{RelPath: "cmd"},
	}
	source := &gompkg.PlanFilesetScopeSource{Filesets: filesets}

	group := gogit.ComputeCommitGroupScope(
		[]dt.RelDirPath{"lib", "cmd"},
		source,
	)

	if len(group.Members) != 2 {
		t.Fatalf("Members: got %d, want 2", len(group.Members))
	}

	// lib/foo.go → yes
	if !group.ContainsFile("lib/foo.go") {
		t.Error("expected lib/foo.go in group")
	}
	// lib/test/bar.go → no (excluded submodule)
	if group.ContainsFile("lib/test/bar.go") {
		t.Error("expected lib/test/bar.go excluded")
	}
	// cmd/main.go → yes
	if !group.ContainsFile("cmd/main.go") {
		t.Error("expected cmd/main.go in group")
	}
	// other/nope.go → no
	if group.ContainsFile("other/nope.go") {
		t.Error("expected other/nope.go excluded")
	}
}
