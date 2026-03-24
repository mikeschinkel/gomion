package gogit

// ModuleState captures the multi-dimensional state of a module.
// Each dimension is orthogonal; composable predicates combine them.
type ModuleState struct {
	HasDirtyFiles        bool
	HasUntaggedCommits   bool
	HasNoTags            bool
	HasReplaceDirectives bool
	HasInFluxDeps        bool
	DirtyReason          string
	BaselineTag          string
	CommitCount          int
}

// NeedsCommit returns true if the module has uncommitted work or has never been tagged.
// This is the tree visibility predicate for the commit target view.
func (ms *ModuleState) NeedsCommit() bool {
	return ms.HasDirtyFiles || ms.HasUntaggedCommits || ms.HasNoTags
}

// NeedsRelease returns true if the module needs a release, including in-flux dependencies.
func (ms *ModuleState) NeedsRelease() bool {
	return ms.NeedsCommit() || ms.HasInFluxDeps
}

// IsInFlux returns true for the broadest predicate, including replace directives.
func (ms *ModuleState) IsInFlux() bool {
	return ms.NeedsRelease() || ms.HasReplaceDirectives
}
