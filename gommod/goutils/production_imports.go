package goutils

import (
	"encoding/json"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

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
// A file counts when its build constraints match any GOOS/GOARCH pair the go
// toolchain supports, so an import found only in an OS- or arch-specific file
// is still collected.
// Skips vendor/, testdata/, .git/, node_modules/, and sub-module boundaries
// (directories containing their own go.mod).
func ScanProductionImports(moduleDir dt.DirPath) (pi *ProductionImports, err error) {
	var fset *token.FileSet
	var dirs map[string][]string // dir -> list of non-test .go filenames
	var ctxs []build.Context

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

	ctxs, err = platformBuildContexts()
	if err != nil {
		goto end
	}

	// Parse each directory's non-test .go files for imports
	for dir, files := range dirs {
		err = collectImportsFromDir(fset, ctxs, dir, files, pi.Paths)
		if err != nil {
			goto end
		}
	}

end:
	return pi, err
}

// collectImportsFromDir parses each of the given .go files in dir whose build
// constraints match at least one of ctxs and adds its import paths to the
// imports map.
func collectImportsFromDir(fset *token.FileSet, ctxs []build.Context, dir string, filenames []string, imports map[string]struct{}) (err error) {
	for _, name := range filenames {
		var match bool
		var file *ast.File

		match, err = matchesAnyContext(ctxs, dir, name)
		if err != nil {
			err = NewErr(ErrImportScan, "dir", dir, "file", name, err)
			goto end
		}
		if !match {
			continue
		}

		file, err = parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ImportsOnly)
		if err != nil {
			err = NewErr(ErrImportScan, "dir", dir, "file", name, err)
			goto end
		}
		for _, imp := range file.Imports {
			// imp.Path.Value is quoted, e.g. `"fmt"` — trim quotes
			importPath := strings.Trim(imp.Path.Value, `"`)
			imports[importPath] = struct{}{}
		}
	}

end:
	return err
}

// matchesAnyContext reports whether the file name in dir would be built under
// at least one of ctxs.
func matchesAnyContext(ctxs []build.Context, dir, name string) (match bool, err error) {
	for _, ctx := range ctxs {
		match, err = ctx.MatchFile(dir, name)
		if err != nil || match {
			goto end
		}
	}
end:
	return match, err
}

// platformBuildContexts returns a build.Context for every GOOS/GOARCH pair
// that `go tool dist list` prints, with cgo enabled where the pair supports it.
// The list is read once per process.
var platformBuildContexts = sync.OnceValues(func() (ctxs []build.Context, err error) {
	var out []byte
	var platforms []struct {
		GOOS         string
		GOARCH       string
		CgoSupported bool
	}

	out, err = exec.Command("go", "tool", "dist", "list", "-json").Output()
	if err != nil {
		err = NewErr(ErrImportScan, "operation", "go_tool_dist_list", err)
		goto end
	}
	err = json.Unmarshal(out, &platforms)
	if err != nil {
		err = NewErr(ErrImportScan, "operation", "parse_go_tool_dist_list", err)
		goto end
	}
	ctxs = make([]build.Context, len(platforms))
	for i, p := range platforms {
		ctxs[i] = build.Default
		ctxs[i].GOOS = p.GOOS
		ctxs[i].GOARCH = p.GOARCH
		ctxs[i].CgoEnabled = p.CgoSupported
	}

end:
	return ctxs, err
})
