package gompkg_test

import (
	"context"
	"os"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

func TestMain(m *testing.M) {
	_ = dt.EnsureUserHomeDir()
	os.Exit(m.Run())
}

// TestBuildDependencyTree_GomionOnly profiles tree building for just the gomion repo.
// Use GoLand's "Profile" option to run this test for CPU profiling.
func TestBuildDependencyTree_GomionOnly(t *testing.T) {
	startRepoPath := dt.DirPath("/Users/mikeschinkel/Projects/gomion")

	root, err := gompkg.BuildDependencyTree(context.Background(), startRepoPath, nil)
	if err != nil {
		t.Fatalf("BuildDependencyTree failed: %v", err)
	}
	if root == nil {
		t.Fatal("BuildDependencyTree returned nil root")
	}
	t.Logf("Tree root: %s, children: %d", root.Name(), len(root.Children()))
}

// TestBuildDependencyTree_FullScan profiles tree building with all scan directories.
// WARNING: This is very slow (30+ seconds) due to subprocess overhead.
// Use GoLand's "Profile" option to run this test for CPU profiling.
func TestBuildDependencyTree_FullScan(t *testing.T) {
	startRepoPath := dt.DirPath("/Users/mikeschinkel/Projects/gomion")

	root, err := gompkg.BuildDependencyTree(context.Background(), startRepoPath, &gompkg.BuildDependencyTreeArgs{
		RepoDirs: []dt.DirPath{
			"/Users/mikeschinkel/Projects/go-pkgs",
			"/Users/mikeschinkel/Projects/xmlui",
		},
	})
	if err != nil {
		t.Fatalf("BuildDependencyTree failed: %v", err)
	}
	if root == nil {
		t.Fatal("BuildDependencyTree returned nil root")
	}
	t.Logf("Tree root: %s, children: %d", root.Name(), len(root.Children()))
}
