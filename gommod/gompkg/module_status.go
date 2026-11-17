package gompkg

import (
	"context"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gogit"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// CommitGroupMemberStatus represents the dirty state of one member in a commit group.
type CommitGroupMemberStatus struct {
	RelPath     string // Relative to primary module dir ("" for primary itself)
	IsDirty     bool
	IsCompanion bool // True for non-importable companions
}

// ModuleStatusResult holds the computed status of a module for display.
type ModuleStatusResult struct {
	ModulePath         dt.RelDirPath
	RepoRoot           dt.DirPath
	IsDirty            bool
	BaselineTag        string
	CommitCount        int
	Finding            goutils.FindingType
	VersionSugg        goutils.VersionSuggestions
	CommitGroupMembers []CommitGroupMemberStatus
	CommitGroupDirty   bool
	Err                error
}

// FindSubmoduleDirs discovers directories beneath moduleDir that contain their own
// go.mod files. Returns paths relative to moduleDir (for use as exclude paths).
// This is a convenience wrapper for backward compatibility.
func FindSubmoduleDirs(moduleDir dt.DirPath) []dt.PathSegments {
	return gogit.FindSubmoduleDirsWalk(moduleDir)
}

// ComputeModuleStatus computes the full status for a module including
// commit group member dirty states, baseline tags, and version suggestions.
func ComputeModuleStatus(ctx context.Context, repo *gitutils.Repo, modulePath dt.RelDirPath, companions []CompanionDir) (result *ModuleStatusResult) {
	var isDirty bool
	var baselineTag string
	var commits []gitutils.CommitLogEntry
	var commitFindings goutils.CommitMessageFindings
	var finding goutils.FindingType
	var versionSugg goutils.VersionSuggestions
	var paths []string
	var counts gitutils.StatusCounts
	var scope *gogit.ModuleScope
	var members []CommitGroupMemberStatus
	var commitGroupDirty bool
	var err error

	result = &ModuleStatusResult{
		ModulePath: modulePath,
		RepoRoot:   repo.Root,
	}

	relPath := dt.PathSegments(modulePath)

	// Compute module scope using filesystem-based discovery
	source := &gogit.FSScopeSource{RepoDir: repo.Root}
	scope = gogit.ComputeModuleScope(modulePath, source)

	// Check dirty state scoped to this module only (excluding submodules)
	counts, err = repo.StatusCounts(ctx, &gitutils.StatusArgs{
		Path:         relPath,
		ExcludePaths: scope.ExcludePaths,
	})
	if err != nil {
		result.Err = err
		return result
	}
	isDirty = counts.Staged+counts.Unstaged+counts.Untracked > 0
	result.IsDirty = isDirty

	// Build commit group members list, starting with the primary module
	members = make([]CommitGroupMemberStatus, 0, 1+len(companions))
	members = append(members, CommitGroupMemberStatus{
		RelPath:     "",
		IsDirty:     isDirty,
		IsCompanion: false,
	})

	// Check dirty state for each companion
	for _, companion := range companions {
		companionRelPath := companion.RelPath
		if !modulePath.IsRoot() {
			companionRelPath = dt.RelDirPath(dt.DirPathJoin(modulePath, companionRelPath))
		}

		// Compute scope for this companion using filesystem discovery
		companionScope := gogit.ComputeModuleScope(companionRelPath, source)

		companionCounts, countErr := repo.StatusCounts(ctx, &gitutils.StatusArgs{
			Path:         dt.PathSegments(companionRelPath),
			ExcludePaths: companionScope.ExcludePaths,
		})
		companionDirty := false
		if countErr == nil {
			companionDirty = companionCounts.Staged+companionCounts.Unstaged+companionCounts.Untracked > 0
		}

		members = append(members, CommitGroupMemberStatus{
			RelPath:     string(companion.RelPath),
			IsDirty:     companionDirty,
			IsCompanion: true,
		})
	}

	// Compute unified commit group dirty flag
	for _, m := range members {
		if m.IsDirty {
			commitGroupDirty = true
			break
		}
	}
	result.CommitGroupMembers = members
	result.CommitGroupDirty = commitGroupDirty

	// Find baseline tag
	baselineTag, err = repo.FindBaselineTag(ctx, relPath)
	if err != nil {
		// Not fatal — module may have no tags yet
		baselineTag = ""
		err = nil //nolint:ineffassign // a module with no tags has no baseline
	}
	result.BaselineTag = baselineTag

	// Get commits since tag
	if baselineTag != "" {
		if !modulePath.IsRoot() {
			paths = []string{string(modulePath)}
			// Add exclusions for nested submodules within this module
			for _, sd := range scope.ExcludePaths {
				paths = append(paths, ":!"+string(modulePath)+"/"+string(sd))
			}
		} else if len(scope.ExcludePaths) > 0 {
			// Root module: exclude submodule paths so commits that only
			// touch submodules aren't counted against the root.
			paths = []string{"."}
			for _, sd := range scope.ExcludePaths {
				paths = append(paths, ":!"+string(sd))
			}
		}
		commits, err = repo.CommitsSinceTag(ctx, baselineTag, paths)
		if err != nil {
			result.Err = err
			return result
		}
	}
	result.CommitCount = len(commits)

	// Analyze commit messages
	commitFindings = goutils.AnalyzeCommitMessages(commits)
	finding = goutils.UnifyFindings(commitFindings.Finding)
	result.Finding = finding

	// Suggest versions
	if baselineTag != "" {
		isBreaking := finding == goutils.FindingBreaking
		versionSugg, _ = goutils.SuggestNextVersions(baselineTag, isBreaking)
	}
	result.VersionSugg = versionSugg

	return result
}
