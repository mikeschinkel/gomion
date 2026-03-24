package goutils

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// Importability represents whether a Go module can be imported by other modules.
type Importability int

const (
	// ImportabilityUnknown means we couldn't determine importability.
	ImportabilityUnknown Importability = iota
	// Importable means the module exports a Go package (library).
	Importable
	// NonImportable means the module is a binary or test/example module.
	NonImportable
)

// ImportabilitySource indicates which detection layer determined the result.
type ImportabilitySource int

const (
	// SourceNone means no detection was performed or all layers were inconclusive.
	SourceNone ImportabilitySource = iota
	// SourceAST means content analysis determined the result.
	SourceAST
	// SourceDIR means directory name convention determined the result.
	SourceDIR
)

// ImportabilityResult holds the result of importability detection.
type ImportabilityResult struct {
	Result Importability
	Source ImportabilitySource
}

// nonImportableDirNames are directory names that conventionally contain non-importable modules.
var nonImportableDirNames = map[string]bool{
	"test":     true,
	"tests":    true,
	"cmd":      true,
	"examples": true,
	"example":  true,
	"demo":     true,
}

// DetectImportability determines whether a Go module is importable.
// Checks AST first (all .go files in root declare package main → non-importable),
// then falls back to directory name convention.
func DetectImportability(moduleDir dt.DirPath) (result ImportabilityResult) {
	// AST layer: check if all .go files in module root declare package main
	astResult := detectByAST(moduleDir)
	if astResult != ImportabilityUnknown {
		result.Result = astResult
		result.Source = SourceAST
		goto end
	}

	// DIR layer: check directory name convention
	result.Result = detectByDirName(moduleDir)
	if result.Result != ImportabilityUnknown {
		result.Source = SourceDIR
		goto end
	}

	// Default: assume importable (libraries are the common case)
	result.Result = Importable
	result.Source = SourceNone

end:
	return result
}

// detectByAST checks if all .go files in the module root directory declare package main.
// Returns NonImportable if ALL non-test .go files declare package main.
// Returns Importable if ANY non-test .go file declares a non-main package.
// Returns ImportabilityUnknown if no .go files found or on error.
func detectByAST(moduleDir dt.DirPath) Importability {
	var fset *token.FileSet
	var pkgs map[string]*ast.Package
	var err error
	var hasGoFiles bool

	fset = token.NewFileSet()
	pkgs, err = parser.ParseDir(fset, string(moduleDir), func(fi fs.FileInfo) bool {
		name := fi.Name()
		// Skip test files
		return !strings.HasSuffix(name, "_test.go")
	}, parser.PackageClauseOnly)
	if err != nil {
		return ImportabilityUnknown
	}

	if len(pkgs) == 0 {
		return ImportabilityUnknown
	}

	// Check if all packages are "main"
	for pkgName, pkg := range pkgs {
		if len(pkg.Files) > 0 {
			hasGoFiles = true
		}
		if pkgName != "main" {
			return Importable
		}
	}

	if !hasGoFiles {
		return ImportabilityUnknown
	}

	return NonImportable
}

// detectByDirName checks if the module directory name matches non-importable conventions.
func detectByDirName(moduleDir dt.DirPath) Importability {
	dirName := filepath.Base(string(moduleDir))
	if nonImportableDirNames[dirName] {
		return NonImportable
	}
	return ImportabilityUnknown
}
