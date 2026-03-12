package gomcfg

// CommitReviewDataV1 represents commit review data embedded in CommitPlanV1.
// This is the config layer that uses only basic types (strings, ints) that marshal cleanly to JSON.
// Storage: .git/info/gomion/commit-plan.json (embedded in CommitPlanV1, NOT a separate file)
type CommitReviewDataV1 struct {
	// ModulePath identifies which module this review belongs to
	ModulePath string `json:"module_path"`

	// Batches holds multiple grouping perspectives (user and AI generated)
	// JSON key is "batches"
	Batches []BatchV1 `json:"batches"`

	// ActiveBatchID is the ID of the currently active batch
	ActiveBatchID int `json:"active_batch_id"`

	// TreeUIState holds the expanded/collapsed state of tree nodes (optional, for UI restoration)
	TreeUIState *TreeUIStateV1 `json:"tree_ui_state,omitempty"`
}

// TreeUIStateV1 holds UI state for the tree view that should be persisted across sessions.
type TreeUIStateV1 struct {
	// ExpandedNodes maps node IDs to their expanded state (true = expanded, false = collapsed)
	// Stores state for all parent nodes to properly restore user's layout
	ExpandedNodes map[string]bool `json:"expanded_nodes,omitempty"`

	// FocusedNodeID is the ID of the node that had focus when state was saved
	FocusedNodeID string `json:"focused_node_id,omitempty"`
}

// BatchV1 represents a single grouping perspective for commits.
type BatchV1 struct {
	// ID is the unique identifier for this batch
	ID int `json:"id"`

	// Source indicates who created this batch: "user", "claude", "codex"
	Source string `json:"source"`

	// ContextPrompt is the prompt used when Source is "claude" or "codex"
	ContextPrompt string `json:"context_prompt,omitempty"`

	// Label is a human-readable name for this batch
	Label string `json:"label"`

	// CommitGroups holds the commit groups within this batch
	CommitGroups []GroupV1 `json:"commit_groups"`

	// FileAssignments holds all file assignments (flat, not nested in groups).
	// Group membership is derived from BlockAssignment.LineGroupIDs.
	FileAssignments []FileAssignmentV1 `json:"file_assignments,omitempty"`

	// CreatedAt is the RFC3339 formatted timestamp when this batch was created
	CreatedAt string `json:"created_at"`

	// RecommendationData holds AI recommendation metadata (nil for user-created batches)
	RecommendationData *RecommendationDataV1 `json:"recommendation_data,omitempty"`

	// ParentBatchID is set when this batch was forked from another (0 if not forked)
	ParentBatchID int `json:"parent_batch_id,omitempty"`

	// ForkedAt is the RFC3339 formatted timestamp when this batch was forked (empty if not forked)
	ForkedAt string `json:"forked_at,omitempty"`

	// Archived is true when all files from this batch have been committed
	Archived bool `json:"archived,omitempty"`
}

// RecommendationDataV1 stores AI recommendation metadata for persistence.
// This preserves the AI's analysis even after the batch is edited.
type RecommendationDataV1 struct {
	// RecommendationNumber is the sequential number for this recommendation (1, 2, 3...)
	RecommendationNumber int `json:"recommendation_number"`

	// IsOneCommit indicates if AI recommended a single commit
	IsOneCommit bool `json:"is_one_commit"`

	// TotalFiles is the number of files that were analyzed
	TotalFiles int `json:"total_files"`

	// TotalLines is the number of changed lines that were analyzed
	TotalLines int `json:"total_lines"`
}

// GroupV1 represents a commit group within a take
type GroupV1 struct {
	// ID is the unique identifier for this group within the take
	ID int `json:"id"`

	// Name is a short descriptive name for the commit
	Name string `json:"name"`

	// Files is LEGACY: only used for reading old-format data.
	// New data stores file assignments at the batch level in BatchV1.FileAssignments.
	Files []FileAssignmentV1 `json:"files,omitempty"`

	// MessageCandidates holds all commit message candidates for this group
	MessageCandidates []MessageCandidateV1 `json:"message_candidates,omitempty"`

	// ActiveMessageID is the ID of the currently active message candidate
	ActiveMessageID string `json:"active_message_id,omitempty"`
}

// MessageCandidateV1 represents a commit message candidate for persistence
type MessageCandidateV1 struct {
	// ID is the unique identifier (UUID)
	ID string `json:"id"`

	// Subject is the first line (subject) of the commit message
	Subject string `json:"subject"`

	// Body is the rest of the commit message
	Body string `json:"body"`

	// Source indicates who created this candidate: "ai", "user", "fork"
	Source string `json:"source"`

	// ParentID is the ID of the original candidate if this was forked
	ParentID string `json:"parent_id,omitempty"`

	// AIModel is the AI model used to generate this candidate (e.g., "claude-sonnet-4")
	AIModel string `json:"ai_model,omitempty"`

	// Created is the RFC3339 formatted timestamp when this candidate was created
	Created string `json:"created,omitempty"`

	// Modified is the RFC3339 formatted timestamp when this candidate was last modified
	Modified string `json:"modified,omitempty"`
}

// FileAssignmentV1 represents a file's assignment to commit groups.
// Uses block-level assignments (not Git hunk-level) for proper UI alignment.
type FileAssignmentV1 struct {
	// File is the relative path to the file from repo root
	File string `json:"file"`

	// Checksum is the SHA256 hash of file content (hex string, no prefix)
	Checksum string `json:"checksum"`

	// Blocks holds the block-level assignments for this file
	// Each block is a contiguous section of ONLY additions or ONLY deletions
	Blocks []BlockAssignmentV1 `json:"blocks"`
}

// BlockAssignmentV1 represents a change block's assignment to a commit group.
// A change block is a contiguous section of ONLY additions or ONLY deletions,
// unlike Git hunks which can contain both. This aligns with UI row rendering.
type BlockAssignmentV1 struct {
	// Index is the 1-based block index (matches SplitPaneRow.BlockIndex)
	Index int `json:"index"`

	// Type is "added" or "deleted"
	Type string `json:"type"`

	// Checksum is the SHA256 hash of block content (hex string, no prefix)
	Checksum string `json:"checksum"`

	// GroupID is the ID of the commit group this block is assigned to
	GroupID int `json:"group_id"`

	// LineGroupIDs holds per-line group assignments (nil = all lines use GroupID)
	LineGroupIDs []int `json:"line_group_ids,omitempty"`
}

// NewCommitReviewDataV1 creates an empty CommitReviewDataV1 with sensible defaults.
func NewCommitReviewDataV1() CommitReviewDataV1 {
	return CommitReviewDataV1{
		Batches:       []BatchV1{},
		ActiveBatchID: 0,
	}
}
