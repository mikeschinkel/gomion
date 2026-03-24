package gogit

import (
	"context"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// ModuleWithState wraps goutils.Module with graph context and computed state.
// This replaces the former gompkg.ModuleExt type.
type ModuleWithState struct {
	*goutils.Module
	graph *ModuleGraph
	repo  *Repo
}

// NewModuleWithState creates a new ModuleWithState wrapping a goutils.Module
func NewModuleWithState(modFile dt.Filepath) *ModuleWithState {
	return &ModuleWithState{
		Module: goutils.NewModule(modFile),
	}
}

// SetGraph sets the ModuleGraph for this module
func (m *ModuleWithState) SetGraph(graph *ModuleGraph) (err error) {
	var ok bool
	m.repo, ok = graph.ReposByModuleDir[m.Filepath.Dir()]
	if !ok {
		err = NewErr(ErrNoRepoFoundForGoModule,
			"module_file", m.Filepath,
		)
	}
	m.graph = graph
	return err
}

// Repo returns the gogit Repo
func (m *ModuleWithState) Repo() *Repo {
	m.chkSetGraph("Repo")
	return m.repo
}

func (m *ModuleWithState) chkSetGraph(funcName string) {
	if m.repo == nil {
		panic("ERROR: Must call ModuleWithState.SetGraph() before calling ModuleWithState." + funcName + "()")
	}
}

// ComputeModuleState captures each dimension of module state separately
// instead of short-circuiting like the old IsInFlux.
func (m *ModuleWithState) ComputeModuleState(ctx context.Context) (ms *ModuleState, err error) {
	var status goutils.Status
	var repo *gitutils.Repo
	var modRelPath dt.PathSegments
	var scope *ModuleScope
	var counts gitutils.StatusCounts
	var baselineTag string
	var commits []gitutils.CommitLogEntry
	var paths []string

	ms = &ModuleState{}

	// Check dependency status via goutils
	status = m.Module.AnalyzeStatus()
	ms.HasInFluxDeps = status.InFlux

	// Check for replace directives (always, regardless of git state)
	ms.HasReplaceDirectives = m.HasReplaceDirectives()

	// Open git repo — if not a git repo, skip git-related checks
	repo, err = gitutils.OpenRepo(ctx, m.Repo().DirPath)
	if err != nil {
		err = nil
		goto end
	}

	// Get module path relative to repo
	modRelPath, err = m.Dir().Rel(m.Repo().DirPath)
	if err != nil {
		goto end
	}

	// Use filesystem-based discovery for dirty checks — the graph only
	// sees modules reachable via dependency edges, but we need ALL physical
	// go.mod files on disk to correctly exclude nested submodules.
	scope = ComputeModuleScope(modRelPath, &FSScopeSource{
		RepoDir: m.Repo().DirPath,
	})

	// Check dirty state for this module only, excluding submodules
	counts, err = repo.StatusCounts(ctx, &gitutils.StatusArgs{
		Path:         modRelPath,
		ExcludePaths: scope.ExcludePaths,
	})
	if err != nil {
		goto end
	}
	if counts.Staged > 0 || counts.Unstaged > 0 || counts.Untracked > 0 {
		ms.HasDirtyFiles = true
		ms.DirtyReason = "dirty working tree"
	}

	// Check for untagged commits (commits since latest semver tag)
	baselineTag, err = repo.FindBaselineTag(ctx, modRelPath)
	if err != nil {
		// No tag found — module has never been tagged
		err = nil
		ms.HasNoTags = true
		goto end
	}
	ms.BaselineTag = baselineTag

	if string(modRelPath) != "" && string(modRelPath) != "." {
		paths = []string{string(modRelPath)}
		// Add exclusions for nested submodules within this module
		if len(scope.ExcludePaths) > 0 {
			for _, ep := range scope.ExcludePaths {
				paths = append(paths, ":!"+string(dt.PathSegments(modRelPath)+"/"+ep))
			}
		}
	} else if len(scope.ExcludePaths) > 0 {
		// Root module: exclude submodule directories from commit log
		// so commits only touching submodule files don't make the root appear in-flux
		paths = []string{"."}
		for _, ep := range scope.ExcludePaths {
			paths = append(paths, ":!"+string(ep))
		}
	}
	commits, err = repo.CommitsSinceTag(ctx, baselineTag, paths)
	if err != nil {
		err = nil // Not fatal
	}
	ms.CommitCount = len(commits)
	if len(commits) > 0 {
		ms.HasUntaggedCommits = true
	}

end:
	return ms, err
}

// IsInFlux checks if this module is in-flux (not ready for release).
// Delegates to ComputeModuleState for the actual computation.
func (m *ModuleWithState) IsInFlux(ctx context.Context) (inFlux bool, reason string, err error) {
	var ms *ModuleState

	ms, err = m.ComputeModuleState(ctx)
	if err != nil {
		goto end
	}

	inFlux = ms.IsInFlux()
	switch {
	case ms.HasInFluxDeps:
		reason = "has in-flux dependencies"
	case ms.HasDirtyFiles:
		reason = "dirty working tree"
	case ms.HasNoTags:
		reason = "has no semver tags"
	case ms.HasUntaggedCommits:
		reason = "has untagged commits"
	case ms.HasReplaceDirectives:
		reason = "has replace directives"
	}

end:
	return inFlux, reason, err
}
