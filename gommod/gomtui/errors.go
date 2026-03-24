package gomtui

import (
	"errors"
)

var (
	// ErrGit represents git-related errors
	ErrGit = errors.New("git error")

	// ErrGitChangeSet represents ChangeSet-related errors
	ErrGitChangeSet = errors.New("git changeset error")

	// ErrGitIndex represents Git index file errors
	ErrGitIndex = errors.New("git index error")

	// ErrNoChangedFiles indicates no files have been changed
	ErrNoChangedFiles = errors.New("no changed files")

	// ErrViewStackEmpty indicates attempt to push to empty stack
	ErrViewStackEmpty = errors.New("cannot push to empty stack - use NewViewStack instead")

	// ErrViewStackUnderflow indicates attempt to pop with only one view remaining
	ErrViewStackUnderflow = errors.New("cannot pop - only one view remains")

	// ErrSyntaxHighlight represents syntax highlighting errors
	ErrSyntaxHighlight = errors.New("syntax highlight")

	// ErrLoadingHunkInfo represents errors loading hunk information (deprecated, use ErrLoadingBlockInfo)
	ErrLoadingHunkInfo = errors.New("loading hunk info")

	// ErrLoadingBlockInfo represents errors loading change block information
	ErrLoadingBlockInfo = errors.New("loading block info")

	// ErrParsingCommitReview represents errors parsing commit review data
	ErrParsingCommitReview = errors.New("parsing commit review")

	// ErrCreatingBatchAssignment represents errors creating batch assignment model
	ErrCreatingBatchAssignment = errors.New("creating batch assignment")

	// ErrNoFilesMarkedCommit indicates no files are marked for commit
	ErrNoFilesMarkedCommit = errors.New("no files marked for commit")

	// ErrVerificationRequired indicates verification must be run before proceeding
	ErrVerificationRequired = errors.New("verification required")

	// ErrVerificationFailed indicates verification failed
	ErrVerificationFailed = errors.New("verification failed")

	// ErrCommit represents commit execution errors
	ErrCommit = errors.New("commit")
)

var ErrFileMissingFromCommitPlan = errors.New("file missing from commit plan")

var (
	ErrLoadingFile = errors.New("error loading file")
)
