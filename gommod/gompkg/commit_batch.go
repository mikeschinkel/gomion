package gompkg

import (
	"fmt"
	"sort"
	"time"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
)

// ParseCommitBatch converts gomcfg.BatchV1 to *CommitBatch
func ParseCommitBatch(cfg gomcfg.BatchV1) (batch *CommitBatch, err error) {
	var errs []error

	batch = &CommitBatch{
		ID:            cfg.ID,
		Source:        ParseBatchSource(cfg.Source),
		ContextPrompt: cfg.ContextPrompt,
		Label:         cfg.Label,
		ParentBatchID: cfg.ParentBatchID,
		Archived:      cfg.Archived,
	}

	batch.CreatedAt, err = time.Parse(time.RFC3339, cfg.CreatedAt)
	if err != nil {
		errs = append(errs, NewErr(ErrParsing, StringKV("field", "created_at"), StringKV("value", cfg.CreatedAt), err))
	}

	// Parse ForkedAt if present
	if cfg.ForkedAt != "" {
		batch.ForkedAt, err = time.Parse(time.RFC3339, cfg.ForkedAt)
		if err != nil {
			errs = append(errs, NewErr(ErrParsing, StringKV("field", "forked_at"), StringKV("value", cfg.ForkedAt), err))
		}
	}

	// Parse RecommendationData if present
	if cfg.RecommendationData != nil {
		batch.RecommendationMeta = &RecommendationMeta{
			RecommendationNumber: cfg.RecommendationData.RecommendationNumber,
			IsOneCommit:          cfg.RecommendationData.IsOneCommit,
			TotalFiles:           cfg.RecommendationData.TotalFiles,
			TotalLines:           cfg.RecommendationData.TotalLines,
		}
	}

	batch.Groups = make([]*CommitGroup, 0, len(cfg.CommitGroups))
	for _, cfgGroup := range cfg.CommitGroups {
		group := ParseCommitGroup(cfgGroup)
		batch.Groups = append(batch.Groups, group)
	}

	// Parse FileAssignments: new format at batch level, or migrate from old format (per-group)
	batch.FileAssignments = parseFileAssignments(cfg)

	err = CombineErrs(errs)
	return batch, err
}

// parseFileAssignments reads file assignments from BatchV1.
// New format: assignments at batch level. Old format: nested in GroupV1.Files.
// Migrates old format by extracting from groups, deduplicating by file path.
func parseFileAssignments(cfg gomcfg.BatchV1) []*FileAssignment {
	// New format: batch-level FileAssignments
	if len(cfg.FileAssignments) > 0 {
		assignments := make([]*FileAssignment, 0, len(cfg.FileAssignments))
		for _, cfgFile := range cfg.FileAssignments {
			assignments = append(assignments, ParseFileAssignment(cfgFile))
		}
		return assignments
	}

	// Old format migration: extract from GroupV1.Files
	seen := make(map[string]bool)
	var assignments []*FileAssignment
	for _, cfgGroup := range cfg.CommitGroups {
		for _, cfgFile := range cfgGroup.Files {
			if seen[cfgFile.File] {
				continue
			}
			seen[cfgFile.File] = true
			assignments = append(assignments, ParseFileAssignment(cfgFile))
		}
	}
	return assignments
}

// CommitBatch represents a single grouping perspective for commits.
type CommitBatch struct {
	ID                 int
	Source             BatchSource
	ContextPrompt      string
	Label              string
	Groups             []*CommitGroup
	FileAssignments    []*FileAssignment // Flat list of all file assignments (not nested in groups)
	CreatedAt          time.Time
	RecommendationMeta *RecommendationMeta // nil for user-created batches
	ParentBatchID      int                 // 0 if not forked
	ForkedAt           time.Time           // zero if not forked
	Archived           bool                // true when all files have been committed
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

// DeduplicateFileAssignments removes duplicate file entries from FileAssignments.
// Keeps the first occurrence of each file path.
// Returns the number of duplicates removed.
func (b *CommitBatch) DeduplicateFileAssignments() int {
	seen := make(map[dt.RelFilepath]bool)
	duplicatesRemoved := 0
	filtered := make([]*FileAssignment, 0, len(b.FileAssignments))
	for _, assignment := range b.FileAssignments {
		if seen[assignment.FilePath] {
			duplicatesRemoved++
			continue
		}
		seen[assignment.FilePath] = true
		filtered = append(filtered, assignment)
	}
	b.FileAssignments = filtered
	return duplicatesRemoved
}

// PruneStaleAssignments removes file assignments that are not in the valid files set.
// This handles files that were committed since the plan was last saved.
// Also removes empty groups that have no file references and no commit message.
// Returns the number of stale assignments removed.
func (b *CommitBatch) PruneStaleAssignments(validFiles map[dt.RelFilepath]*FileEntry) (removed int) {
	filtered := make([]*FileAssignment, 0, len(b.FileAssignments))
	for _, assignment := range b.FileAssignments {
		if _, ok := validFiles[assignment.FilePath]; !ok {
			removed++
			continue
		}
		filtered = append(filtered, assignment)
	}
	b.FileAssignments = filtered

	removed += b.PruneStaleGroupReferences()

	// Prune empty groups that have no file references and no message
	b.pruneEmptyGroups()

	return removed
}

// PruneStaleGroupReferences clears LineGroupIDs entries that reference
// groups not in this batch. Returns count of stale line assignments cleared.
func (b *CommitBatch) PruneStaleGroupReferences() (removed int) {
	validGroupIDs := make(map[int]bool, len(b.Groups))
	for _, g := range b.Groups {
		validGroupIDs[g.ID] = true
	}

	for _, assignment := range b.FileAssignments {
		for _, block := range assignment.Blocks {
			if block.LineGroupIDs != nil {
				for i, gid := range block.LineGroupIDs {
					if gid != 0 && !validGroupIDs[gid] {
						block.LineGroupIDs[i] = 0
						removed++
					}
				}
			}
			if block.GroupID != 0 && !validGroupIDs[block.GroupID] {
				block.GroupID = 0
				removed++
			}
		}
	}

	return removed
}

// pruneEmptyGroups removes groups that have no file references and no commit message.
// A group "has file references" if any file assignment has lines assigned to that group.
func (b *CommitBatch) pruneEmptyGroups() {
	groupHasFiles := make(map[int]bool)
	for _, assignment := range b.FileAssignments {
		for _, block := range assignment.Blocks {
			if block.LineGroupIDs != nil {
				for _, gid := range block.LineGroupIDs {
					if gid != 0 {
						groupHasFiles[gid] = true
					}
				}
			} else if block.GroupID != 0 {
				groupHasFiles[block.GroupID] = true
			}
		}
	}

	var prunedGroups []*CommitGroup
	for _, g := range b.Groups {
		if groupHasFiles[g.ID] || g.HasNonEmptyMessage() {
			prunedGroups = append(prunedGroups, g)
		}
	}
	b.Groups = prunedGroups
}

// RemoveFiles removes the specified file paths from FileAssignments.
// Returns count of file assignments removed.
func (b *CommitBatch) RemoveFiles(paths map[dt.RelFilepath]bool) (removed int) {
	filtered := make([]*FileAssignment, 0, len(b.FileAssignments))
	for _, assignment := range b.FileAssignments {
		if paths[assignment.FilePath] {
			removed++
			continue
		}
		filtered = append(filtered, assignment)
	}
	b.FileAssignments = filtered
	return removed
}

// AssignBlockToGroup assigns a specific block (identified by checksum) in a file
// to the target group. All lines in the block are set to groupID.
// Creates a new FileAssignment in b.FileAssignments if the file is not found.
func (b *CommitBatch) AssignBlockToGroup(filePath dt.RelFilepath, blockChecksum string, groupID int, lineCount int) {
	var assignment *FileAssignment

	// Ensure the target group exists (skip for unassigned/group 0)
	if groupID != 0 {
		b.findOrCreateGroup(groupID)
	}

	assignment = b.findFileAssignment(filePath)

	// File NOT found — create new FileAssignment
	if assignment == nil {
		assignment = &FileAssignment{
			FilePath: filePath,
			Checksum: "",
			Blocks:   make([]*BlockAssignment, 0, 1),
		}
		b.FileAssignments = append(b.FileAssignments, assignment)
	}

	// Build LineGroupIDs: all lines set to groupID
	lineGroupIDs := make([]int, lineCount)
	for i := range lineGroupIDs {
		lineGroupIDs[i] = groupID
	}

	// Find existing BlockAssignment by checksum, or append new one
	for _, block := range assignment.Blocks {
		if block.Checksum != blockChecksum {
			continue
		}
		block.GroupID = groupID
		block.LineGroupIDs = lineGroupIDs
		assignment.Version++
		return
	}

	// Block not found — append new BlockAssignment
	assignment.Blocks = append(assignment.Blocks, &BlockAssignment{
		Checksum:     blockChecksum,
		GroupID:      groupID,
		LineGroupIDs: lineGroupIDs,
	})
	assignment.Version++
}

// FindBlockAssignment returns the BlockAssignment for a given file+checksum, or nil.
func (b *CommitBatch) FindBlockAssignment(filePath dt.RelFilepath, blockChecksum string) *BlockAssignment {
	assignment := b.findFileAssignment(filePath)
	if assignment == nil {
		return nil
	}
	for _, block := range assignment.Blocks {
		if block.Checksum == blockChecksum {
			return block
		}
	}
	return nil
}

// findFileAssignment returns the FileAssignment for the given path, or nil.
func (b *CommitBatch) findFileAssignment(filePath dt.RelFilepath) *FileAssignment {
	for _, assignment := range b.FileAssignments {
		if assignment.FilePath == filePath {
			return assignment
		}
	}
	return nil
}

// FileAssignmentVersion returns the session-local version counter for a file's
// assignments. Returns 0 if no assignment exists for the file.
func (b *CommitBatch) FileAssignmentVersion(filePath dt.RelFilepath) int {
	assignment := b.findFileAssignment(filePath)
	if assignment == nil {
		return 0
	}
	return assignment.Version
}

// GetLineGroupID returns the group ID for a specific line within a block.
// Returns 0 if not found or unassigned.
func (b *CommitBatch) GetLineGroupID(filePath dt.RelFilepath, blockChecksum string, lineOffset int) int {
	ba := b.FindBlockAssignment(filePath, blockChecksum)
	if ba == nil {
		return 0
	}
	if ba.LineGroupIDs != nil && lineOffset >= 0 && lineOffset < len(ba.LineGroupIDs) {
		return ba.LineGroupIDs[lineOffset]
	}
	return ba.GroupID
}

// IsBlockAssigned returns true if the block has any non-zero group assignment.
func (b *CommitBatch) IsBlockAssigned(filePath dt.RelFilepath, blockChecksum string) bool {
	ba := b.FindBlockAssignment(filePath, blockChecksum)
	if ba == nil {
		return false
	}
	if ba.LineGroupIDs != nil {
		for _, gid := range ba.LineGroupIDs {
			if gid != 0 {
				return true
			}
		}
		return false
	}
	return ba.GroupID != 0
}

// GetAllGroupIDsForFile returns all distinct non-zero group IDs across all blocks for a file.
func (b *CommitBatch) GetAllGroupIDsForFile(filePath dt.RelFilepath) []int {
	assignment := b.findFileAssignment(filePath)
	if assignment == nil {
		return nil
	}
	seen := make(map[int]bool)
	for _, block := range assignment.Blocks {
		if block.LineGroupIDs != nil {
			for _, gid := range block.LineGroupIDs {
				if gid != 0 {
					seen[gid] = true
				}
			}
		} else if block.GroupID != 0 {
			seen[block.GroupID] = true
		}
	}
	result := make([]int, 0, len(seen))
	for gid := range seen {
		result = append(result, gid)
	}
	sort.Ints(result)
	return result
}

// GetGroupIDsForFile returns ALL group IDs this file has lines in (including 0 for unassigned).
// Scans blocks and their LineGroupIDs. Lines with no BlockAssignment count as group 0.
// Returns sorted, deduplicated.
func (b *CommitBatch) GetGroupIDsForFile(filePath dt.RelFilepath, blocks []*ChangeBlockInfo) []int {
	seen := make(map[int]bool)
	assignment := b.findFileAssignment(filePath)

	for _, blockInfo := range blocks {
		var ba *BlockAssignment
		if assignment != nil {
			for _, block := range assignment.Blocks {
				if block.Checksum == blockInfo.Checksum {
					ba = block
					break
				}
			}
		}
		if ba == nil {
			seen[0] = true
			continue
		}
		if ba.LineGroupIDs != nil {
			for _, gid := range ba.LineGroupIDs {
				seen[gid] = true
			}
		} else {
			seen[ba.GroupID] = true
		}
	}

	result := make([]int, 0, len(seen))
	for gid := range seen {
		result = append(result, gid)
	}
	sort.Ints(result)
	return result
}

// FilePathsForGroup returns all file paths that have at least one line assigned to the given group.
func (b *CommitBatch) FilePathsForGroup(groupID int) []dt.RelFilepath {
	var paths []dt.RelFilepath
	for _, assignment := range b.FileAssignments {
		if b.FileHasGroupAssignment(assignment, groupID) {
			paths = append(paths, assignment.FilePath)
		}
	}
	return paths
}

// FileHasGroupAssignment returns true if any block in the file has lines assigned to groupID.
func (b *CommitBatch) FileHasGroupAssignment(assignment *FileAssignment, groupID int) bool {
	for _, block := range assignment.Blocks {
		if block.LineGroupIDs != nil {
			for _, gid := range block.LineGroupIDs {
				if gid == groupID {
					return true
				}
			}
		} else if block.GroupID == groupID {
			return true
		}
	}
	return false
}

// IsFileFullyUnassigned returns true if no block in this file has any assignment.
// Checks runtime block checksums against saved BlockAssignments.
func (b *CommitBatch) IsFileFullyUnassigned(filePath dt.RelFilepath, blocks []*ChangeBlockInfo) bool {
	for _, block := range blocks {
		if b.IsBlockAssigned(filePath, block.Checksum) {
			return false
		}
	}
	return true
}

// SetLineGroupID sets the group ID for a specific line within a block.
// Finds or creates BlockAssignment, ensures LineGroupIDs is initialized.
func (b *CommitBatch) SetLineGroupID(filePath dt.RelFilepath, blockChecksum string, lineOffset int, groupID int, lineCount int) {
	var assignment *FileAssignment
	var ba *BlockAssignment

	// Ensure the target group exists (skip for unassigned/group 0)
	if groupID != 0 {
		b.findOrCreateGroup(groupID)
	}

	// Find the file's assignment
	assignment = b.findFileAssignment(filePath)

	// File not found — create new FileAssignment
	if assignment == nil {
		assignment = &FileAssignment{
			FilePath: filePath,
			Checksum: "",
			Blocks:   make([]*BlockAssignment, 0, 1),
		}
		b.FileAssignments = append(b.FileAssignments, assignment)
	}

	// Find existing BlockAssignment by checksum
	for _, block := range assignment.Blocks {
		if block.Checksum == blockChecksum {
			ba = block
			break
		}
	}

	// Block not found — create new BlockAssignment
	if ba == nil {
		ba = &BlockAssignment{
			Checksum: blockChecksum,
			GroupID:  0,
		}
		assignment.Blocks = append(assignment.Blocks, ba)
	}

	// Ensure LineGroupIDs is initialized
	if ba.LineGroupIDs == nil {
		ba.LineGroupIDs = make([]int, lineCount)
		// Initialize with current GroupID if non-zero
		if ba.GroupID != 0 {
			for i := range ba.LineGroupIDs {
				ba.LineGroupIDs[i] = ba.GroupID
			}
		}
	}

	// Set the specific line (increment version only when value actually changes)
	if lineOffset >= 0 && lineOffset < len(ba.LineGroupIDs) {
		if ba.LineGroupIDs[lineOffset] != groupID {
			ba.LineGroupIDs[lineOffset] = groupID
			assignment.Version++
		}
	}
}

// EnsureBlockAssignments synchronizes stored BlockAssignment entries with runtime blocks.
// For each runtime block, if no stored assignment matches its checksum, creates an explicit
// entry with GroupID=0 (unassigned). Removes stale stored entries whose checksums don't
// match any runtime block. This ensures GetGroupIDsForFile never encounters unmatched
// blocks that would be implicitly treated as group 0.
func (b *CommitBatch) EnsureBlockAssignments(filePath dt.RelFilepath, blocks []*ChangeBlockInfo) {
	var assignment *FileAssignment

	assignment = b.findFileAssignment(filePath)
	if assignment == nil {
		assignment = &FileAssignment{
			FilePath: filePath,
			Blocks:   make([]*BlockAssignment, 0, len(blocks)),
		}
		b.FileAssignments = append(b.FileAssignments, assignment)
	}

	// Build lookup of stored blocks by checksum
	storedByChecksum := make(map[string]*BlockAssignment, len(assignment.Blocks))
	for _, ba := range assignment.Blocks {
		storedByChecksum[ba.Checksum] = ba
	}

	// Build new block list: keep matching stored entries, add missing ones
	synced := make([]*BlockAssignment, 0, len(blocks))
	for _, block := range blocks {
		ba := storedByChecksum[block.Checksum]
		if ba != nil {
			synced = append(synced, ba)
			continue
		}
		// Runtime block has no stored assignment — create explicit unassigned entry
		lineCount := block.LineCount()
		synced = append(synced, &BlockAssignment{
			Index:        block.Index,
			Type:         block.Type.String(),
			Checksum:     block.Checksum,
			GroupID:      0,
			LineGroupIDs: make([]int, lineCount),
		})
	}
	assignment.Blocks = synced
}

// ClearFileAssignments removes the FileAssignment for the given file.
// The file returns to "Not Assigned".
func (b *CommitBatch) ClearFileAssignments(filePath dt.RelFilepath) {
	filtered := make([]*FileAssignment, 0, len(b.FileAssignments))
	for _, assignment := range b.FileAssignments {
		if assignment.FilePath == filePath {
			continue
		}
		filtered = append(filtered, assignment)
	}
	b.FileAssignments = filtered
}

// RemoveGroup removes a group by ID, clears line assignments referencing that group,
// and returns the file paths that had lines assigned to it.
func (b *CommitBatch) RemoveGroup(groupID int) (removedFilePaths map[dt.RelFilepath]bool) {
	var newGroups []*CommitGroup

	removedFilePaths = make(map[dt.RelFilepath]bool)

	// Collect files that have lines assigned to this group
	for _, assignment := range b.FileAssignments {
		if b.FileHasGroupAssignment(assignment, groupID) {
			removedFilePaths[assignment.FilePath] = true
		}
	}

	// Remove the group
	for _, g := range b.Groups {
		if g.ID == groupID {
			continue
		}
		newGroups = append(newGroups, g)
	}
	b.Groups = newGroups

	// Remove committed files from FileAssignments
	b.RemoveFiles(removedFilePaths)

	// Prune stale group references (the removed group ID)
	b.PruneStaleGroupReferences()

	return removedFilePaths
}

// ApplyRecommendation applies an AI recommendation to the batch.
// Clears existing file assignments and rebuilds from recommendation.
func (b *CommitBatch) ApplyRecommendation(rec *CommitRecommendation, fileBlocks map[dt.RelFilepath]*FileBlockInfo) {
	var path dt.RelFilepath
	var groupID int
	var blockInfo *FileBlockInfo

	if rec == nil {
		return
	}

	// Clear existing file assignments so recommendation starts fresh
	b.FileAssignments = make([]*FileAssignment, 0)

	// Ensure groups exist
	for path, groupID = range rec.FileBlocks {
		b.findOrCreateGroup(groupID)
		_ = path
	}

	// Apply the file→group mapping from the recommendation
	for path, groupID = range rec.FileBlocks {
		blockInfo = fileBlocks[path]
		if blockInfo == nil {
			continue
		}

		// Build BlockAssignment entries from runtime blocks
		blocks := make([]*BlockAssignment, 0, len(blockInfo.Blocks))
		for _, block := range blockInfo.Blocks {
			lineCount := block.LineCount()
			lineGroupIDs := make([]int, lineCount)
			for li := range lineGroupIDs {
				lineGroupIDs[li] = groupID
			}
			blocks = append(blocks, &BlockAssignment{
				Index:        block.Index,
				Type:         block.Type.String(),
				Checksum:     block.Checksum,
				GroupID:      groupID,
				LineGroupIDs: lineGroupIDs,
			})
		}

		b.FileAssignments = append(b.FileAssignments, &FileAssignment{
			FilePath: path,
			Checksum: blockInfo.FileChecksum,
			Blocks:   blocks,
		})
	}
}

// findOrCreateGroup returns the group with the given ID, creating it if it doesn't exist.
func (b *CommitBatch) findOrCreateGroup(groupID int) (group *CommitGroup) {
	for _, group = range b.Groups {
		if group.ID == groupID {
			return group
		}
	}

	group = &CommitGroup{
		ID:         groupID,
		Name:       fmt.Sprintf("Commit #%d", groupID),
		Candidates: NewMessageCandidateSet(),
	}
	b.Groups = append(b.Groups, group)
	return group
}

// batchToConfigV1 converts *CommitBatch to gomcfg.BatchV1
// TODO: This feels like is should be a METHOD of CommitBatch.
//   Is ToConfigV1() for that method the right convention?
//    - Pros
//   		1. Would provide a consistent name
//    - Cons
//   		1. Each result type will be different

func batchToConfigV1(batch *CommitBatch) gomcfg.BatchV1 {
	cfg := gomcfg.BatchV1{
		ID:            batch.ID,
		Source:        batch.Source.String(),
		ContextPrompt: batch.ContextPrompt,
		Label:         batch.Label,
		CreatedAt:     batch.CreatedAt.Format(time.RFC3339),
		ParentBatchID: batch.ParentBatchID,
		Archived:      batch.Archived,
	}

	// Serialize ForkedAt if set
	if !batch.ForkedAt.IsZero() {
		cfg.ForkedAt = batch.ForkedAt.Format(time.RFC3339)
	}

	// Serialize RecommendationMeta if present
	if batch.RecommendationMeta != nil {
		cfg.RecommendationData = &gomcfg.RecommendationDataV1{
			RecommendationNumber: batch.RecommendationMeta.RecommendationNumber,
			IsOneCommit:          batch.RecommendationMeta.IsOneCommit,
			TotalFiles:           batch.RecommendationMeta.TotalFiles,
			TotalLines:           batch.RecommendationMeta.TotalLines,
		}
	}

	cfg.CommitGroups = make([]gomcfg.GroupV1, 0, len(batch.Groups))
	for _, group := range batch.Groups {
		cfgGroup := groupToConfigV1(group)
		cfg.CommitGroups = append(cfg.CommitGroups, cfgGroup)
	}

	// Serialize FileAssignments at batch level
	cfg.FileAssignments = make([]gomcfg.FileAssignmentV1, 0, len(batch.FileAssignments))
	for _, assignment := range batch.FileAssignments {
		cfg.FileAssignments = append(cfg.FileAssignments, fileAssignmentToConfigV1(assignment))
	}

	return cfg
}
