package gompkg

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// DiscoveredModule represents a module found during scanning, with importability info.
type DiscoveredModule struct {
	ModulePath goutils.ModulePath
	ModuleDir  dt.DirPath
	RepoRoot   dt.DirPath
	Importable bool
}

// BuildCommitGroups assigns non-importable modules as companions to their nearest
// ancestor go.mod boundary. Returns a map from each anchor module path to its companions.
//
// Algorithm:
//  1. Sort all modules by directory depth (shallowest first)
//  2. For each non-importable module, walk up the directory tree to find the nearest
//     ancestor that has its own go.mod — that ancestor anchors the commit group
//  3. Return map: anchor module path → list of CompanionDir
func BuildCommitGroups(modules []DiscoveredModule, repoRoot dt.DirPath) (groups map[goutils.ModulePath][]CompanionDir) {
	var dirToModule map[string]*DiscoveredModule
	var sortedModules []DiscoveredModule
	var repoRootStr string

	groups = make(map[goutils.ModulePath][]CompanionDir)

	// Build directory → module index for quick ancestor lookups
	dirToModule = make(map[string]*DiscoveredModule, len(modules))
	for i := range modules {
		dirToModule[string(modules[i].ModuleDir)] = &modules[i]
	}

	// Sort by directory depth (shallowest first) to process ancestors before descendants
	sortedModules = make([]DiscoveredModule, len(modules))
	copy(sortedModules, modules)
	sort.Slice(sortedModules, func(i, j int) bool {
		return strings.Count(string(sortedModules[i].ModuleDir), string(filepath.Separator)) <
			strings.Count(string(sortedModules[j].ModuleDir), string(filepath.Separator))
	})

	// Ensure every importable module has an entry in the groups map (even if empty)
	for _, mod := range sortedModules {
		if mod.Importable {
			if _, exists := groups[mod.ModulePath]; !exists {
				groups[mod.ModulePath] = nil
			}
		}
	}

	repoRootStr = string(repoRoot)

	// Assign non-importable modules to their nearest ancestor go.mod
	for _, mod := range sortedModules {
		if mod.Importable {
			continue
		}

		// Walk up from this module's parent directory to find nearest ancestor with go.mod
		ancestor := findNearestAncestorModule(string(mod.ModuleDir), repoRootStr, dirToModule)
		if ancestor == nil {
			// No ancestor found — this is a standalone non-importable module at repo root
			// or outside any importable module. Skip for now (deferred question per plan).
			continue
		}

		// Compute relative path from ancestor to companion
		relPath, err := filepath.Rel(string(ancestor.ModuleDir), string(mod.ModuleDir))
		if err != nil {
			continue
		}

		groups[ancestor.ModulePath] = append(groups[ancestor.ModulePath], CompanionDir{
			RelPath:    dt.RelDirPath(relPath),
			ModulePath: mod.ModulePath,
		})
	}

	return groups
}

// findNearestAncestorModule walks up from the parent of moduleDir to find the nearest
// directory that contains a go.mod (has an entry in dirToModule). Stops at repoRoot.
func findNearestAncestorModule(moduleDir string, repoRoot string, dirToModule map[string]*DiscoveredModule) (ancestor *DiscoveredModule) {
	current := filepath.Dir(moduleDir) // Start from parent
	for {
		mod, exists := dirToModule[current]
		if exists {
			ancestor = mod
			goto end
		}
		// Stop if we've reached or passed the repo root
		if current == repoRoot || current == "." || current == "/" {
			goto end
		}
		current = filepath.Dir(current)
	}
end:
	return ancestor
}
