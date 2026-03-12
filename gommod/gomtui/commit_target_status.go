package gomtui

import (
	"context"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// commitGroupMemberStatus represents the dirty state of one member in a commit group.
type commitGroupMemberStatus struct {
	RelPath     string // Relative to primary module dir ("" for primary itself)
	IsDirty     bool
	IsCompanion bool // True for non-importable companions
}

// moduleStatus represents the status of a module for display in the right pane
type moduleStatus struct {
	ModulePath         string // Relative module path ("" for root)
	RepoRoot           dt.DirPath
	IsDirty            bool   // Has uncommitted changes (primary module only)
	BaselineTag        string // Latest semver tag (empty if none)
	CommitCount        int    // Commits since baseline tag
	Finding            goutils.FindingType
	VersionSugg        goutils.VersionSuggestions
	CommitGroupMembers []commitGroupMemberStatus // Per-member dirty state
	CommitGroupDirty   bool                      // True if ANY member is dirty
	Loaded             bool                      // True once async load completes
	Err                error                     // Error from loading (if any)
}

// moduleStatusLoadedMsg is sent when module status data finishes loading
type moduleStatusLoadedMsg struct {
	ModulePath         string
	RepoRoot           dt.DirPath
	IsDirty            bool
	BaselineTag        string
	CommitCount        int
	Finding            goutils.FindingType
	VersionSugg        goutils.VersionSuggestions
	CommitGroupMembers []commitGroupMemberStatus
	CommitGroupDirty   bool
	Err                error
}

// findSubmoduleDirs discovers directories beneath moduleDir that contain their own
// go.mod files. Returns paths relative to moduleDir (for use as exclude paths).
func findSubmoduleDirs(moduleDir string) (excludes []dt.PathSegments) {
	_ = filepath.WalkDir(moduleDir, func(path string, d os.DirEntry, walkErr error) error {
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
		if dir == moduleDir {
			// This is the module's own go.mod, skip
			return nil
		}
		rel, relErr := filepath.Rel(moduleDir, dir)
		if relErr != nil {
			return nil
		}
		excludes = append(excludes, dt.PathSegments(rel))
		return nil
	})
	return excludes
}

// loadModuleStatusCmd loads status data for a specific module asynchronously.
// Uses CompanionDirs from the node data to compute unified commit group status.
func loadModuleStatusCmd(ctx context.Context, repo *gitutils.Repo, modulePath string, companions []gompkg.CompanionDir) tea.Cmd {
	return func() tea.Msg {
		var isDirty bool
		var baselineTag string
		var commits []gitutils.CommitLogEntry
		var commitFindings goutils.CommitMessageFindings
		var finding goutils.FindingType
		var versionSugg goutils.VersionSuggestions
		var paths []string
		var counts gitutils.StatusCounts
		var submoduleDirs []dt.PathSegments
		var members []commitGroupMemberStatus
		var commitGroupDirty bool
		var err error

		relPath := dt.PathSegments(modulePath)

		// Discover submodule directories to exclude from the dirty check.
		// Without exclusion, a module would include changes from all
		// submodules beneath it (e.g. dtx/, appinfo/test/, test/ under go-dt).
		moduleDir := string(repo.Root)
		if modulePath != "" {
			moduleDir = filepath.Join(moduleDir, modulePath)
		}
		submoduleDirs = findSubmoduleDirs(moduleDir)

		// Check dirty state scoped to this module only (excluding submodules)
		counts, err = repo.StatusCounts(ctx, &gitutils.StatusArgs{
			Path:         relPath,
			ExcludePaths: submoduleDirs,
		})
		if err != nil {
			return moduleStatusLoadedMsg{
				ModulePath: modulePath,
				RepoRoot:   repo.Root,
				Err:        err,
			}
		}
		isDirty = counts.Staged+counts.Unstaged+counts.Untracked > 0

		// Build commit group members list, starting with the primary module
		members = make([]commitGroupMemberStatus, 0, 1+len(companions))
		members = append(members, commitGroupMemberStatus{
			RelPath:     "",
			IsDirty:     isDirty,
			IsCompanion: false,
		})

		// Check dirty state for each companion
		for _, companion := range companions {
			companionRelPath := string(companion.RelPath)
			if modulePath != "" {
				companionRelPath = filepath.Join(modulePath, companionRelPath)
			}

			// Discover sub-submodules within this companion to exclude
			companionAbsDir := filepath.Join(moduleDir, string(companion.RelPath))
			subSubDirs := findSubmoduleDirs(companionAbsDir)

			companionCounts, countErr := repo.StatusCounts(ctx, &gitutils.StatusArgs{
				Path:         dt.PathSegments(companionRelPath),
				ExcludePaths: subSubDirs,
			})
			companionDirty := false
			if countErr == nil {
				companionDirty = companionCounts.Staged+companionCounts.Unstaged+companionCounts.Untracked > 0
			}

			members = append(members, commitGroupMemberStatus{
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

		// Find baseline tag
		baselineTag, err = repo.FindBaselineTag(ctx, relPath)
		if err != nil {
			// Not fatal — module may have no tags yet
			baselineTag = ""
			err = nil
		}

		// Get commits since tag
		if baselineTag != "" {
			if modulePath != "" {
				paths = []string{modulePath}
			}
			commits, err = repo.CommitsSinceTag(ctx, baselineTag, paths)
			if err != nil {
				return moduleStatusLoadedMsg{
					ModulePath:         modulePath,
					RepoRoot:           repo.Root,
					IsDirty:            isDirty,
					BaselineTag:        baselineTag,
					CommitGroupMembers: members,
					CommitGroupDirty:   commitGroupDirty,
					Err:                err,
				}
			}
		}

		// Analyze commit messages
		commitFindings = goutils.AnalyzeCommitMessages(commits)
		finding = goutils.UnifyFindings(commitFindings.Finding)

		// Suggest versions
		if baselineTag != "" {
			isBreaking := finding == goutils.FindingBreaking
			versionSugg, _ = goutils.SuggestNextVersions(baselineTag, isBreaking)
		}

		return moduleStatusLoadedMsg{
			ModulePath:         modulePath,
			RepoRoot:           repo.Root,
			IsDirty:            isDirty,
			BaselineTag:        baselineTag,
			CommitCount:        len(commits),
			Finding:            finding,
			VersionSugg:        versionSugg,
			CommitGroupMembers: members,
			CommitGroupDirty:   commitGroupDirty,
		}
	}
}
