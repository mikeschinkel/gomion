package gompkg

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gogit"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// FileScopeFilter filters files based on commit scope and commit group membership.
// Delegates to gogit.ModuleScope/CommitGroupScope for the actual filtering logic.
type FileScopeFilter struct {
	CommitScope      gomion.CommitScope
	ModulePath       dt.RelDirPath
	CommitGroupPaths []dt.RelDirPath
	PlanFilesets     []*PlanFileset
}

// FilterFiles returns the subset of files matching this filter's scope.
func (f *FileScopeFilter) FilterFiles(files []*teatree.File) []*teatree.File {
	// Commit group mode: show files from all members (primary + companions)
	if len(f.CommitGroupPaths) > 0 {
		source := &PlanFilesetScopeSource{Filesets: f.PlanFilesets}
		group := gogit.ComputeCommitGroupScope(f.CommitGroupPaths, source)
		return group.FilterTreeFiles(files)
	}

	if f.CommitScope == gomion.RepoScope {
		return files
	}

	// Module scope: filter to just files in this module, excluding nested modules
	source := &PlanFilesetScopeSource{Filesets: f.PlanFilesets}
	scope := gogit.ComputeModuleScope(f.ModulePath, source)
	return scope.FilterTreeFiles(files)
}
