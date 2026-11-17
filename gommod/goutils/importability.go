package goutils

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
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
// It considers only the non-test .go files whose build constraints match
// build.Default, so a file excluded by a tag such as `ignore` does not count.
// Returns NonImportable if ALL such files declare package main.
// Returns Importable if ANY such file declares a non-main package.
// Returns ImportabilityUnknown if no .go files found or on error.
func detectByAST(moduleDir dt.DirPath) (result Importability) {
	var fset *token.FileSet
	var entries []os.DirEntry
	var err error
	var hasGoFiles bool

	result = ImportabilityUnknown
	entries, err = os.ReadDir(string(moduleDir))
	if err != nil {
		goto end
	}

	fset = token.NewFileSet()
	for _, entry := range entries {
		var match bool
		var file *ast.File

		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		match, err = build.Default.MatchFile(string(moduleDir), name)
		if err != nil {
			result = ImportabilityUnknown
			goto end
		}
		if !match {
			continue
		}
		file, err = parser.ParseFile(fset, filepath.Join(string(moduleDir), name), nil, parser.PackageClauseOnly)
		if err != nil {
			result = ImportabilityUnknown
			goto end
		}
		hasGoFiles = true
		if file.Name.Name != "main" {
			result = Importable
			goto end
		}
	}

	if hasGoFiles {
		result = NonImportable
	}

end:
	return result
}

// detectByDirName checks if the module directory name matches non-importable conventions.
func detectByDirName(moduleDir dt.DirPath) Importability {
	dirName := filepath.Base(string(moduleDir))
	if nonImportableDirNames[dirName] {
		return NonImportable
	}
	return ImportabilityUnknown
}
