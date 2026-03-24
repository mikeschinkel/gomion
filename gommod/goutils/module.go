package goutils

import (
	"fmt"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/mod/modfile"
)

type ModulePath string

// IsRoot returns true if this module path represents a repo-root module.
func (mp ModulePath) IsRoot() bool {
	return mp == ""
}

func (mp ModulePath) LooksPublishable() bool {
	// TODO Improve this logic
	first, _, _ := strings.Cut(string(mp), "/")
	return strings.Contains(first, ".")
}
func (mp ModulePath) maybeLocalPath() (looksLocal bool) {
	var dp dt.DirPath
	if mp == "" {
		goto end
	}
	looksLocal = true
	dp = dt.DirPath(mp)
	switch {
	case dp.IsTidlePath():
	case dp.IsAbs():
	default:
		looksLocal = false
	}
end:
	return looksLocal
}

type Module struct {
	// Core fields
	Path     ModulePath  // Module path from go.mod
	Filepath dt.Filepath // Path to go.mod file
	Requires []Require   // Required dependencies
	Replaces []Replace   // Replace directives

	// Parsed structure
	modfile *modfile.File // Parsed go.mod structure
	loaded  bool          // Whether Load() has been called

	// Production imports cache (lazy-loaded)
	productionImports       *ProductionImports
	productionImportsErr    error
	productionImportsLoaded bool
}

func NewModule(goModPath dt.Filepath) *Module {
	return &Module{
		Filepath: goModPath,
		Requires: make([]Require, 0),
		Replaces: make([]Replace, 0),
		loaded:   false,
	}
}

func (m *Module) LooksPublishable() bool {
	return m.Path.LooksPublishable()
}

func (m *Module) Load() (err error) {
	var content []byte
	var parsed *modfile.File

	content, err = m.Filepath.ReadFile()
	if err != nil {
		goto end
	}

	// Parse (syntax-only validation - intentional for local dev)
	parsed, err = modfile.ParseLax(string(m.Filepath), content, nil)
	if err != nil {
		goto end
	}

	if parsed.Module == nil {
		err = fmt.Errorf("missing module directive")
		goto end
	}

	// Store parsed structure
	m.modfile = parsed

	// Extract module path
	m.Path = ModulePath(parsed.Module.Mod.Path)

	// Extract requires
	m.Requires = make([]Require, 0, len(parsed.Require))
	for _, req := range parsed.Require {
		m.Requires = append(m.Requires, NewRequire(
			NewPathVersion(ModulePath(req.Mod.Path), dt.Version(req.Mod.Version)),
			req.Indirect,
		))
	}

	// Extract replaces
	m.Replaces = make([]Replace, 0, len(parsed.Replace))
	for _, rep := range parsed.Replace {
		m.Replaces = append(m.Replaces, NewReplace(
			NewPathVersion(ModulePath(rep.Old.Path), dt.Version(rep.Old.Version)),
			NewPathVersion(ModulePath(rep.New.Path), dt.Version(rep.New.Version)),
		))
	}

	m.loaded = true

end:
	return err
}

// Dir returns the directory containing the go.mod file
func (m *Module) Dir() dt.DirPath {
	m.chkLoaded("Dir")
	return m.Filepath.Dir()
}

// Key returns a unique key for this module (module path)
func (m *Module) Key() ModuleKey {
	m.chkLoaded("Key")
	return ModuleKey(m.Path)
}

// RequiredModulePaths returns paths of all direct dependencies
func (m *Module) RequiredModulePaths() []ModulePath {
	m.chkLoaded("RequiredModulePaths")
	paths := make([]ModulePath, 0, len(m.Requires))
	for _, req := range m.Requires {
		if !req.Indirect {
			paths = append(paths, req.Path)
		}
	}
	return paths
}

// HasReplaceDirectives returns true if module has any replace directives
func (m *Module) HasReplaceDirectives() bool {
	m.chkLoaded("HasReplaceDirectives")
	return len(m.Replaces) > 0
}

// chkLoaded panics if Load() hasn't been called yet
func (m *Module) chkLoaded(funcName string) {
	if !m.loaded {
		panic(fmt.Sprintf("%s() called before Load()", funcName))
	}
}

// ProductionImports returns the cached production imports for this module.
// Scans non-test .go files on first call and caches the result.
func (m *Module) ProductionImports() (pi *ProductionImports, err error) {
	m.chkLoaded("ProductionImports")
	if !m.productionImportsLoaded {
		m.productionImports, m.productionImportsErr = ScanProductionImports(m.Dir())
		m.productionImportsLoaded = true
	}
	pi = m.productionImports
	err = m.productionImportsErr
	return pi, err
}

// IsProductionRequire returns true if the given require is imported by
// non-test source code. Returns true (conservative) if the import scan failed.
func (m *Module) IsProductionRequire(req Require) (isProd bool) {
	var pi *ProductionImports
	var err error

	pi, err = m.ProductionImports()
	if err != nil {
		// Conservative fallback: treat as production if scan failed
		isProd = true
		goto end
	}
	isProd = pi.RequiresModule(req.Path)
end:
	return isProd
}

