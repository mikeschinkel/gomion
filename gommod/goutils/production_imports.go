package goutils

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// ProductionImports holds import paths collected from non-test .go source files.
type ProductionImports struct {
	Paths map[string]struct{}
}

// RequiresModule returns true if any production import path starts with the
// given module path (exact match or sub-package via "/" separator).
func (pi *ProductionImports) RequiresModule(modulePath ModulePath) (required bool) {
	var mp string

	mp = string(modulePath)
	for importPath := range pi.Paths {
		if importPath == mp {
			required = true
			goto end
		}
		if strings.HasPrefix(importPath, mp+"/") {
			required = true
			goto end
		}
	}
end:
	return required
}

// ScanProductionImports walks moduleDir recursively, parsing non-test .go files
// with ImportsOnly mode, and collects all import paths into a ProductionImports.
// Skips vendor/, testdata/, .git/, node_modules/, and sub-module boundaries
// (directories containing their own go.mod).
func ScanProductionImports(moduleDir dt.DirPath) (pi *ProductionImports, err error) {
	var fset *token.FileSet
	var dirs map[string][]string // dir -> list of non-test .go filenames

	pi = &ProductionImports{
		Paths: make(map[string]struct{}),
	}
	fset = token.NewFileSet()
	dirs = make(map[string][]string)

	err = filepath.WalkDir(string(moduleDir), func(path string, d fs.DirEntry, walkErr error) (result error) {
		var dirName string
		var dir string
		var goModExists bool

		if walkErr != nil {
			result = walkErr
			goto end
		}

		if !d.IsDir() {
			// Collect non-test .go files grouped by directory
			if strings.HasSuffix(d.Name(), ".go") && !strings.HasSuffix(d.Name(), "_test.go") {
				dir = filepath.Dir(path)
				dirs[dir] = append(dirs[dir], d.Name())
			}
			goto end
		}

		// Skip the module root itself — we process it
		if path == string(moduleDir) {
			goto end
		}

		dirName = d.Name()
		switch dirName {
		case "vendor", "testdata", ".git", "node_modules":
			result = filepath.SkipDir
			goto end
		}

		// Skip sub-module boundaries (dirs with own go.mod)
		goModExists, result = dt.Filepath(filepath.Join(path, "go.mod")).Exists()
		if result != nil {
			goto end
		}
		if goModExists {
			result = filepath.SkipDir
			goto end
		}

	end:
		return result
	})
	if err != nil {
		goto end
	}

	// Parse each directory's non-test .go files for imports
	for dir, files := range dirs {
		err = collectImportsFromDir(fset, dir, files, pi.Paths)
		if err != nil {
			goto end
		}
	}

end:
	return pi, err
}

// collectImportsFromDir parses the given .go files in dir and adds their
// import paths to the imports map.
func collectImportsFromDir(fset *token.FileSet, dir string, filenames []string, imports map[string]struct{}) (err error) {
	var filter func(fs.FileInfo) bool

	// Build a filter that only accepts our specific filenames
	nameSet := make(map[string]struct{}, len(filenames))
	for _, name := range filenames {
		nameSet[name] = struct{}{}
	}
	filter = func(fi fs.FileInfo) bool {
		_, ok := nameSet[fi.Name()]
		return ok
	}

	pkgs, parseErr := parser.ParseDir(fset, dir, filter, parser.ImportsOnly)
	if parseErr != nil {
		err = NewErr(ErrImportScan, "dir", dir, parseErr)
		goto end
	}

	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, imp := range file.Imports {
				// imp.Path.Value is quoted, e.g. `"fmt"` — trim quotes
				importPath := strings.Trim(imp.Path.Value, `"`)
				imports[importPath] = struct{}{}
			}
		}
	}

end:
	return err
}
