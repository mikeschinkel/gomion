package gompkg

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gogit"
)

// PlanFilesetScopeSource discovers nested modules from PlanFilesets.
// This finds modules known to the commit plan, which is the original
// discovery mechanism used by FileScopeFilter.
// Kept in gompkg because it references the Gomion-specific PlanFileset type.
type PlanFilesetScopeSource struct {
	Filesets []*PlanFileset
}

// Ensure PlanFilesetScopeSource implements gogit.ScopeSource
var _ gogit.ScopeSource = (*PlanFilesetScopeSource)(nil)

// NestedModulePaths returns fileset paths that are nested under modulePath.
// Returned paths are relative to modulePath (matching the convention of
// GraphScopeSource and FSScopeSource).
func (p *PlanFilesetScopeSource) NestedModulePaths(modulePath dt.RelDirPath) (excludes []dt.PathSegments) {
	for _, fs := range p.Filesets {
		// Skip if this IS the module itself
		if fs.RelPath == modulePath {
			continue
		}
		// Check if this fileset is nested within modulePath
		if modulePath.IsRoot() {
			// Root module: any non-empty RelPath is a nested module
			// For root, repo-relative = module-relative
			if fs.RelPath != "" {
				excludes = append(excludes, dt.PathSegments(fs.RelPath))
			}
		} else {
			expectedPrefix := modulePath + "/"
			if fs.RelPath.HasPrefix(expectedPrefix) {
				// Strip the module path prefix to get module-relative path
				rel := fs.RelPath[len(expectedPrefix):]
				excludes = append(excludes, dt.PathSegments(rel))
			}
		}
	}
	return excludes
}
