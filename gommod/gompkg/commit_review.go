package gompkg

import (
	"fmt"
	"time"

	"github.com/mikeschinkel/go-dt"
)

// BatchSource indicates who created a commit batch
type BatchSource string

const (
	UnspecifiedSource BatchSource = ""
	UserSource        BatchSource = "user"
	ClaudeSource      BatchSource = "claude"
	CodexSource       BatchSource = "codex"
)

// String returns the string representation of BatchSource
func (bs BatchSource) String() string {
	return string(bs)
}

// ParseBatchSource parses a string into a BatchSource
func ParseBatchSource(s string) BatchSource {
	switch s {
	case "user":
		return UserSource
	case "claude":
		return ClaudeSource
	case "codex":
		return CodexSource
	default:
		return UnspecifiedSource
	}
}

// ReviewViewMode indicates how the review UI is organized
type ReviewViewMode int

const (
	FileFirstView ReviewViewMode = iota
	CommitFirstView
)

// String returns the string representation of ReviewViewMode
func (rvm ReviewViewMode) String() string {
	switch rvm {
	case FileFirstView:
		return "file_first"
	case CommitFirstView:
		return "commit_first"
	default:
		return "file_first"
	}
}

// CommitReview represents the runtime commit review data with domain types.
// This is converted from gomcfg.CommitReviewDataV1 (config layer) via ParseCommitReview.
type CommitReview struct {
	RepoRoot      dt.DirPath
	ModulePath    dt.RelDirPath
	Batches       []*CommitBatch
	ActiveBatchID int
	ViewMode      ReviewViewMode
	TreeUIState   *TreeUIState // UI state for tree view (expanded nodes, focus)
}

// TreeUIState holds UI state for the tree view that should be persisted across sessions.
type TreeUIState struct {
	// ExpandedNodes maps node IDs to their expanded state (true = expanded)
	ExpandedNodes map[string]bool
	// FocusedNodeID is the ID of the node that had focus when state was saved
	FocusedNodeID string
}

// CommitBatch represents a single grouping perspective for commits.
type CommitBatch struct {
	ID                 int
	Source             BatchSource
	ContextPrompt      string
	Label              string
	Groups             []*CommitGroup
	CreatedAt          time.Time
	RecommendationMeta *RecommendationMeta // nil for user-created batches
	ParentBatchID      int                 // 0 if not forked
	ForkedAt           time.Time           // zero if not forked
}

// RecommendationMeta stores AI recommendation metadata at runtime.
// This preserves the AI's analysis even after the batch is edited.
type RecommendationMeta struct {
	RecommendationNumber int // Sequential number for this recommendation (1, 2, 3...)
	IsOneCommit          bool
	TotalFiles           int
	TotalLines           int
}

// IsFromRecommendation returns true if this batch originated from an AI recommendation
func (b *CommitBatch) IsFromRecommendation() bool {
	return b.RecommendationMeta != nil
}

// IsForked returns true if this batch was forked from another batch
func (b *CommitBatch) IsForked() bool {
	return b.ParentBatchID != 0
}

// GenerateLabel generates a display label based on source and creation time
func (b *CommitBatch) GenerateLabel() string {
	timestamp := b.CreatedAt.Format("2006-01-02 15:04")
	switch b.Source {
	case UserSource:
		return fmt.Sprintf("User: %s", timestamp)
	case ClaudeSource:
		return fmt.Sprintf("Claude: %s", timestamp)
	case CodexSource:
		return fmt.Sprintf("Codex: %s", timestamp)
	default:
		return fmt.Sprintf("Unknown: %s", timestamp)
	}
}

// CommitGroup represents a commit group within a take
type CommitGroup struct {
	ID          int
	Name        string
	Candidates  *MessageCandidateSet // All message candidates for this group
	Assignments []*FileAssignment
}

// ActiveMessage returns the currently active commit message.
func (cg *CommitGroup) ActiveMessage() string {
	if cg.Candidates == nil {
		return ""
	}
	if active := cg.Candidates.Active(); active != nil {
		return active.FullMessage()
	}
	return ""
}

// SetMessage sets the commit message, creating a user candidate if needed.
func (cg *CommitGroup) SetMessage(message string) {
	if cg.Candidates == nil {
		cg.Candidates = NewMessageCandidateSet()
	}

	// If we have an active candidate, update it (fork if AI)
	if active := cg.Candidates.Active(); active != nil {
		if active.IsAI() {
			// Fork AI candidate to preserve original
			forked := cg.Candidates.Fork(active.ID)
			if forked != nil {
				forked.SetMessage(message)
			}
		} else {
			// Update existing user/fork candidate
			active.SetMessage(message)
		}
		return
	}

	// No active candidate - create new user candidate
	mc := NewMessageCandidate("", "", UserMessageSource)
	mc.SetMessage(message)
	cg.Candidates.Add(mc)
}

// EnsureCandidates initializes the Candidates field if nil.
func (cg *CommitGroup) EnsureCandidates() {
	if cg.Candidates == nil {
		cg.Candidates = NewMessageCandidateSet()
	}
}

// FileAssignment represents a file's assignment to commit groups.
// Uses block-level assignments (not Git hunk-level) for proper UI alignment.
type FileAssignment struct {
	FilePath dt.RelFilepath
	Checksum string // SHA256 of file content (hex string)
	Blocks   []*BlockAssignment
}

// BlockAssignment represents a change block's assignment to a commit group.
// A change block is a contiguous section of ONLY additions or ONLY deletions,
// unlike Git hunks which can contain both. This aligns with UI row rendering.
type BlockAssignment struct {
	Index    int    // 1-based block index (matches SplitPaneRow.BlockIndex)
	Type     string // "added" or "deleted"
	Checksum string // SHA256 of block content
	GroupID  int    // which commit group
}

// NewCommitReview creates an empty CommitReview with the given repo root and module path
func NewCommitReview(repoRoot dt.DirPath, modulePath dt.RelDirPath) *CommitReview {
	return &CommitReview{
		RepoRoot:      repoRoot,
		ModulePath:    modulePath,
		Batches:       make([]*CommitBatch, 0),
		ActiveBatchID: 0,
		ViewMode:      CommitFirstView, // Default to commit-first view
	}
}

// NewCommitReviewWithFiles creates a CommitReview with an initial batch containing the given files
func NewCommitReviewWithFiles(repoRoot dt.DirPath, modulePath dt.RelDirPath, files []dt.RelFilepath) *CommitReview {
	var batch *CommitBatch
	var group *CommitGroup
	var file dt.RelFilepath

	// Create initial batch with one default commit group
	batch = &CommitBatch{
		ID:            1,
		Source:        UserSource,
		ContextPrompt: "",
		Label:         "Commit Batch #1",
		Groups:        make([]*CommitGroup, 0, 1),
		CreatedAt:     time.Now(),
	}

	// Create single commit group with all files
	group = &CommitGroup{
		ID:          1,
		Name:        "1. All Files",
		Candidates:  NewMessageCandidateSet(),
		Assignments: make([]*FileAssignment, 0, len(files)),
	}

	// Add all files to the group (blocks will be loaded and assigned later)
	for _, file = range files {
		group.Assignments = append(group.Assignments, &FileAssignment{
			FilePath: file,
			Checksum: "", // Will be computed when diff is loaded
			Blocks:   make([]*BlockAssignment, 0),
		})
	}

	batch.Groups = append(batch.Groups, group)

	return &CommitReview{
		RepoRoot:      repoRoot,
		ModulePath:    modulePath,
		Batches:       []*CommitBatch{batch},
		ActiveBatchID: 1,
		ViewMode:      CommitFirstView, // Default to commit-first view
	}
}

// ActiveBatch returns the currently active batch, or nil if none
func (cr *CommitReview) ActiveBatch() *CommitBatch {
	for _, batch := range cr.Batches {
		if batch.ID == cr.ActiveBatchID {
			return batch
		}
	}
	return nil
}

// HasBatches returns true if there are any batches
func (cr *CommitReview) HasBatches() bool {
	return len(cr.Batches) > 0
}

// GetBatchByID returns the batch with the given ID, or nil if not found
func (cr *CommitReview) GetBatchByID(id int) *CommitBatch {
	for _, batch := range cr.Batches {
		if batch.ID == id {
			return batch
		}
	}
	return nil
}

// RemoveBatch removes a batch by ID
func (cr *CommitReview) RemoveBatch(id int) {
	for i, batch := range cr.Batches {
		if batch.ID == id {
			cr.Batches = append(cr.Batches[:i], cr.Batches[i+1:]...)
			return
		}
	}
}

// NextBatchID returns the next available batch ID
func (cr *CommitReview) NextBatchID() int {
	maxID := 0
	for _, batch := range cr.Batches {
		if batch.ID > maxID {
			maxID = batch.ID
		}
	}
	return maxID + 1
}

// NextRecommendationNumber returns the next available recommendation number.
// This is separate from batch ID - recommendations are numbered 1, 2, 3...
// independently of their position in the batch list.
func (cr *CommitReview) NextRecommendationNumber() int {
	maxNum := 0
	for _, batch := range cr.Batches {
		if batch.RecommendationMeta != nil && batch.RecommendationMeta.RecommendationNumber > maxNum {
			maxNum = batch.RecommendationMeta.RecommendationNumber
		}
	}
	return maxNum + 1
}

// RemoveDuplicateFiles removes duplicate file entries across groups in a batch.
// A file should only appear in ONE group's Assignments list.
// If a file appears in multiple groups, it is kept only in the first group encountered.
// Returns the number of duplicates removed.
func (b *CommitBatch) RemoveDuplicateFiles() int {
	seenFiles := make(map[dt.RelFilepath]int) // file -> group ID where first seen
	duplicatesRemoved := 0

	for _, group := range b.Groups {
		// Filter assignments, keeping only files not yet seen
		filtered := make([]*FileAssignment, 0, len(group.Assignments))
		for _, assignment := range group.Assignments {
			if existingGroupID, seen := seenFiles[assignment.FilePath]; seen {
				// Duplicate - skip this one
				duplicatesRemoved++
				_ = existingGroupID // could log which group has the original
				continue
			}
			seenFiles[assignment.FilePath] = group.ID
			filtered = append(filtered, assignment)
		}
		group.Assignments = filtered
	}

	return duplicatesRemoved
}
