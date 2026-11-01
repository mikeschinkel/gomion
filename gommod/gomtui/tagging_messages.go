package gomtui

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// taggingDataLoadedMsg is sent when async data loading completes on OnEnter
type taggingDataLoadedMsg struct {
	BaselineTag    string                        // Latest semver tag for this module
	Commits        []gitutils.CommitLogEntry     // Commits since baseline tag
	Tags           []string                      // All tags for this module
	DiffStats      []gitutils.DiffStatEntry      // Aggregate file stats for baseline..HEAD
	VersionSugg    goutils.VersionSuggestions    // Suggested next versions
	CommitFindings goutils.CommitMessageFindings // Findings from commit message analysis
	UnifiedFinding goutils.FindingType           // Unified finding across all signals
	Companions     []companionData               // Companion module data (tags, commits, dirty)
	SubDirs        []dt.PathSegments             // Submodule dirs for path exclusion
	Err            error                         // Error from data loading (if any)
}

// tagCreatedMsg is sent after a tag is successfully created
type tagCreatedMsg struct {
	TagName string
	Err     error
}

// tagPushedMsg is sent after a tag push completes
type tagPushedMsg struct {
	TagName string
	Err     error
}

// tagDeletedMsg is sent after a tag deletion completes
type tagDeletedMsg struct {
	TagName string
	Remote  bool // true if remote tag was also deleted
	Err     error
}

// taggingFilesLoadedMsg is sent when files for a commit are lazy-loaded
type taggingFilesLoadedMsg struct {
	CommitHash string
	Files      []string
	Err        error
}

// taggingTagCommitsLoadedMsg is sent when commits for a tag range are lazy-loaded
type taggingTagCommitsLoadedMsg struct {
	TagName string
	Commits []gitutils.CommitLogEntry
	Err     error
}

// taggingCommitDiffLoadedMsg is sent when a commit diff is loaded asynchronously
type taggingCommitDiffLoadedMsg struct {
	CommitHash string
	Diff       string
	Err        error
}

// taggingFileDiffLoadedMsg is sent when a single-file diff is loaded asynchronously
type taggingFileDiffLoadedMsg struct {
	CommitHash string
	FilePath   string
	Diff       string
	Err        error
}
