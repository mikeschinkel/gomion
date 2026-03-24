package gogit

import (
	"os"
	"path/filepath"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
)

// ModuleScope defines which file paths belong to a single Go module,
// accounting for nested submodule exclusions. This is the single source
// of truth for "does path P belong to module M?"
type ModuleScope struct {
	ModulePath   dt.RelDirPath     // Module dir relative to repo root ("" for root)
	ExcludePaths []dt.PathSegments // Nested submodule dirs to exclude
}

// ContainsFile returns true if the given file path belongs to this module.
func (s *ModuleScope) ContainsFile(fp dt.RelFilepath) bool {
	// Check module prefix
	if !s.ModulePath.IsRoot() {
		prefix := dt.PathSegments(s.ModulePath) + "/"
		if !fp.HasPrefix(prefix) {
			return false
		}
	}

	// Check exclusions
	for _, ep := range s.ExcludePaths {
		var excPrefix dt.PathSegments
		if !s.ModulePath.IsRoot() {
			excPrefix = dt.PathSegments(s.ModulePath) + "/" + ep + "/"
		} else {
			excPrefix = ep + "/"
		}
		if fp.HasPrefix(excPrefix) {
			return false
		}
	}

	return true
}

// FilterFiles returns only files belonging to this module scope.
func (s *ModuleScope) FilterFiles(files []dt.RelFilepath) (filtered []dt.RelFilepath) {
	filtered = make([]dt.RelFilepath, 0, len(files))
	for _, fp := range files {
		if s.ContainsFile(fp) {
			filtered = append(filtered, fp)
		}
	}
	return filtered
}

// FilterTreeFiles returns only teatree.File entries belonging to this module scope.
func (s *ModuleScope) FilterTreeFiles(files []*teatree.File) (filtered []*teatree.File) {
	filtered = make([]*teatree.File, 0, len(files))
	for _, f := range files {
		if s.ContainsFile(f.Path) {
			filtered = append(filtered, f)
		}
	}
	return filtered
}

// CommitGroupScope combines multiple ModuleScopes for a commit group
// (primary module + companion modules). A file belongs to the group
// if it belongs to ANY member scope.
type CommitGroupScope struct {
	Members []*ModuleScope
}

// ContainsFile returns true if the file belongs to any member scope.
func (g *CommitGroupScope) ContainsFile(fp dt.RelFilepath) bool {
	for _, m := range g.Members {
		if m.ContainsFile(fp) {
			return true
		}
	}
	return false
}

// FilterFiles returns files belonging to any member scope.
func (g *CommitGroupScope) FilterFiles(files []dt.RelFilepath) (filtered []dt.RelFilepath) {
	filtered = make([]dt.RelFilepath, 0, len(files))
	for _, fp := range files {
		if g.ContainsFile(fp) {
			filtered = append(filtered, fp)
		}
	}
	return filtered
}

// FilterTreeFiles returns teatree.File entries belonging to any member scope.
func (g *CommitGroupScope) FilterTreeFiles(files []*teatree.File) (filtered []*teatree.File) {
	filtered = make([]*teatree.File, 0, len(files))
	for _, f := range files {
		if g.ContainsFile(f.Path) {
			filtered = append(filtered, f)
		}
	}
	return filtered
}

// ScopeSource abstracts the two discovery mechanisms for finding nested
// submodule paths within a module.
type ScopeSource interface {
	NestedModulePaths(modulePath dt.RelDirPath) []dt.PathSegments
}

// GraphScopeSource discovers nested modules from a ModuleGraph.
type GraphScopeSource struct {
	Graph   *ModuleGraph
	RepoDir dt.DirPath
}

// NestedModulePaths returns paths of nested modules relative to modulePath.
func (g *GraphScopeSource) NestedModulePaths(modulePath dt.RelDirPath) (excludes []dt.PathSegments) {
	if g.Graph == nil {
		return nil
	}

	repoModules, ok := g.Graph.ModulesMapByModulePathByRepoDir[g.RepoDir]
	if !ok {
		return nil
	}

	// Compute the absolute dir for this module
	moduleDir := g.RepoDir
	if !modulePath.IsRoot() {
		moduleDir = dt.DirPathJoin(g.RepoDir, modulePath)
	}

	for otherMod := range repoModules.Values() {
		// Skip ourselves
		if otherMod.Dir() == moduleDir {
			continue
		}

		// Check if this other module is a subdirectory of our module
		relPath, relErr := otherMod.Dir().Rel(moduleDir)
		if relErr != nil {
			continue
		}

		excludes = append(excludes, relPath)
	}

	return excludes
}

// FSScopeSource discovers nested modules by walking the filesystem.
type FSScopeSource struct {
	RepoDir dt.DirPath
}

// NestedModulePaths returns paths of nested modules relative to modulePath.
func (f *FSScopeSource) NestedModulePaths(modulePath dt.RelDirPath) (excludes []dt.PathSegments) {
	moduleDir := f.RepoDir
	if !modulePath.IsRoot() {
		moduleDir = dt.DirPathJoin(moduleDir, modulePath)
	}
	return FindSubmoduleDirsWalk(moduleDir)
}

// FindSubmoduleDirsWalk discovers directories beneath moduleDir that contain
// their own go.mod files. Returns paths relative to moduleDir.
func FindSubmoduleDirsWalk(moduleDir dt.DirPath) (excludes []dt.PathSegments) {
	_ = filepath.WalkDir(string(moduleDir), func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if d.Name() != "go.mod" {
			return nil
		}
		dir := filepath.Dir(path)
		if dir == string(moduleDir) {
			// This is the module's own go.mod, skip
			return nil
		}
		rel, relErr := filepath.Rel(string(moduleDir), dir)
		if relErr != nil {
			return nil
		}
		excludes = append(excludes, dt.PathSegments(rel))
		return nil
	})
	return excludes
}

// ComputeModuleScope creates a ModuleScope for a module, discovering
// nested submodules from the provided ScopeSource.
func ComputeModuleScope(modulePath dt.RelDirPath, source ScopeSource) *ModuleScope {
	return &ModuleScope{
		ModulePath:   modulePath,
		ExcludePaths: source.NestedModulePaths(modulePath),
	}
}

// ComputeCommitGroupScope builds a CommitGroupScope for a set of commit
// group paths using the provided ScopeSource.
func ComputeCommitGroupScope(paths []dt.RelDirPath, source ScopeSource) *CommitGroupScope {
	members := make([]*ModuleScope, 0, len(paths))
	for _, p := range paths {
		members = append(members, ComputeModuleScope(p, source))
	}
	return &CommitGroupScope{Members: members}
}

// FindSubmoduleDirs discovers directories beneath moduleDir that contain their own
// go.mod files. Returns paths relative to moduleDir (for use as exclude paths).
// This is a convenience wrapper around FindSubmoduleDirsWalk.
func FindSubmoduleDirs(moduleDir dt.DirPath) []dt.PathSegments {
	return FindSubmoduleDirsWalk(moduleDir)
}

// Ensure GraphScopeSource and FSScopeSource implement ScopeSource
var _ ScopeSource = (*GraphScopeSource)(nil)
var _ ScopeSource = (*FSScopeSource)(nil)
