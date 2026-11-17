package goutils_test

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-fsfix"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// newGoFilesDir creates a temp directory holding the given files, keyed by
// name, removed when the test ends, and returns the directory.
func newGoFilesDir(t *testing.T, files map[dt.RelFilepath]string) dt.DirPath {
	t.Helper()
	root := fsfix.NewRootFixture("goutils-test")
	for name, content := range files {
		root.AddFileFixture(t, name, &fsfix.FileFixtureArgs{Content: content})
	}
	root.Create(t)
	t.Cleanup(root.Cleanup)
	return root.Dir()
}

func TestScanProductionImports_FindsOSSpecificImport(t *testing.T) {
	dir := newGoFilesDir(t, map[dt.RelFilepath]string{
		"go.mod":         "module example.com/lib\n\ngo 1.25\n",
		"lib.go":         "package lib\n\nimport \"strings\"\n\nvar _ = strings.ToUpper\n",
		"lib_windows.go": "package lib\n\nimport \"golang.org/x/sys/windows\"\n\nvar _ = windows.Handle(0)\n",
		"lib_test.go":    "package lib\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n",
		"gen.go":         "//go:build ignore\n\npackage main\n\nimport \"example.com/ignored\"\n",
	})

	pi, err := goutils.ScanProductionImports(dir)
	if err != nil {
		t.Fatalf("ScanProductionImports() error = %v", err)
	}

	for _, want := range []string{"strings", "golang.org/x/sys/windows"} {
		if _, ok := pi.Paths[want]; !ok {
			t.Errorf("ScanProductionImports() missing import %q; got %v", want, pi.Paths)
		}
	}
	for _, unwanted := range []string{"testing", "example.com/ignored"} {
		if _, ok := pi.Paths[unwanted]; ok {
			t.Errorf("ScanProductionImports() included import %q; got %v", unwanted, pi.Paths)
		}
	}
}

func TestDetectImportability_IgnoresExcludedFiles(t *testing.T) {
	dir := newGoFilesDir(t, map[dt.RelFilepath]string{
		"go.mod":  "module example.com/tool\n\ngo 1.25\n",
		"main.go": "package main\n\nfunc main() {}\n",
		"gen.go":  "//go:build ignore\n\npackage gen\n",
	})

	got := goutils.DetectImportability(dir)
	if got.Result != goutils.NonImportable || got.Source != goutils.SourceAST {
		t.Errorf("DetectImportability() = %+v, want NonImportable from SourceAST", got)
	}
}
