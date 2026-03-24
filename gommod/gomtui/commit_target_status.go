package gomtui

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// moduleStatus represents the status of a module for display in the right pane
type moduleStatus struct {
	ModulePath         dt.RelDirPath // Relative module path ("" for root)
	RepoRoot           dt.DirPath
	IsDirty            bool   // Has uncommitted changes (primary module only)
	BaselineTag        string // Latest semver tag (empty if none)
	CommitCount        int    // Commits since baseline tag
	Finding            goutils.FindingType
	VersionSugg        goutils.VersionSuggestions
	CommitGroupMembers []gompkg.CommitGroupMemberStatus // Per-member dirty state
	CommitGroupDirty   bool                             // True if ANY member is dirty
	Loaded             bool                             // True once async load completes
	Err                error                            // Error from loading (if any)
}

// moduleStatusLoadedMsg is sent when module status data finishes loading
type moduleStatusLoadedMsg struct {
	ModulePath         dt.RelDirPath
	RepoRoot           dt.DirPath
	IsDirty            bool
	BaselineTag        string
	CommitCount        int
	Finding            goutils.FindingType
	VersionSugg        goutils.VersionSuggestions
	CommitGroupMembers []gompkg.CommitGroupMemberStatus
	CommitGroupDirty   bool
	Err                error
}

// loadModuleStatusCmd loads status data for a specific module asynchronously.
// Delegates to gompkg.ComputeModuleStatus for the business logic.
func loadModuleStatusCmd(ctx context.Context, repo *gitutils.Repo, modulePath dt.RelDirPath, companions []gompkg.CompanionDir) tea.Cmd {
	return func() tea.Msg {
		result := gompkg.ComputeModuleStatus(ctx, repo, modulePath, companions)
		return moduleStatusLoadedMsg{
			ModulePath:         result.ModulePath,
			RepoRoot:           result.RepoRoot,
			IsDirty:            result.IsDirty,
			BaselineTag:        result.BaselineTag,
			CommitCount:        result.CommitCount,
			Finding:            result.Finding,
			VersionSugg:        result.VersionSugg,
			CommitGroupMembers: result.CommitGroupMembers,
			CommitGroupDirty:   result.CommitGroupDirty,
			Err:                result.Err,
		}
	}
}
