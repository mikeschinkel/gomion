package gompkg_test

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-fsfix"
)

// newGoModDir creates a temp directory holding a go.mod with the given
// content, removed when the test ends, and returns the directory.
func newGoModDir(t *testing.T, goMod string) dt.DirPath {
	t.Helper()
	root := fsfix.NewRootFixture("gompkg-test")
	if goMod != "" {
		root.AddFileFixture(t, "go.mod", &fsfix.FileFixtureArgs{Content: goMod})
	}
	root.Create(t)
	t.Cleanup(root.Cleanup)
	return root.Dir()
}
