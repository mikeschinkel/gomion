package gompkg

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
)

// ChangeBlockInfo provides parsed change block data with validation state.
// This replaces HunkInfo for UI purposes - each ChangeBlock is ONLY additions or ONLY deletions,
// unlike Git hunks which can contain both.
//
// Assignment data (per-line group IDs) lives in CommitBatch's BlockAssignment,
// NOT here. ChangeBlockInfo is purely runtime diff state.
type ChangeBlockInfo struct {
	Index       int                      // 1-based index (matches SplitPaneRow.BlockIndex)
	Type        gitutils.BlockChangeType // LinesAdded or LinesDeleted
	CommitRange gitutils.LineRange       // Range in commit version
	ActualRange gitutils.LineRange       // Range in actual version
	Checksum    string                   // SHA256 of block content (hex string)
	IsValid     bool                     // Checksum matches saved state
}

// LineCount returns the number of lines in this block
func (cbi *ChangeBlockInfo) LineCount() int {
	if cbi.Type == gitutils.LinesAdded {
		return cbi.ActualRange.Count
	}
	return cbi.CommitRange.Count
}

// StagingAction indicates how a file should be staged for a particular commit group.
type StagingAction int

const (
	StageSkip    StagingAction = iota // No blocks assigned to this group
	StageWhole                        // All blocks assigned to this group
	StagePartial                      // Mixed: some assigned to this group, some not
)

// FileBlockInfo provides parsed change block data for a file with validation state.
// This replaces FileHunkInfo for UI purposes.
type FileBlockInfo struct {
	FilePath     dt.RelFilepath
	FileChecksum string
	Blocks       []*ChangeBlockInfo
}

// GetBlockByIndex returns the ChangeBlockInfo for the given 1-based block index.
// Returns nil if index is out of range or 0 (unchanged line).
func (fbi *FileBlockInfo) GetBlockByIndex(blockIndex int) *ChangeBlockInfo {
	if blockIndex <= 0 || blockIndex > len(fbi.Blocks) {
		return nil
	}
	return fbi.Blocks[blockIndex-1]
}

// StagingActionForBatch returns how this file should be staged for the given groupID.
// Reads assignment data from the CommitBatch (single source of truth).
// Counts individual lines (not blocks) to handle per-line group assignments correctly.
// Returns StageSkip if no lines are assigned to groupID.
// Returns StageWhole if every line is assigned to groupID.
// Returns StagePartial if some lines are assigned to groupID and some are not.
func (fbi *FileBlockInfo) StagingActionForBatch(batch *CommitBatch, groupID int) StagingAction {
	var totalLines int
	var assignedLines int

	if len(fbi.Blocks) == 0 {
		return StageSkip
	}

	for _, block := range fbi.Blocks {
		var ba *BlockAssignment
		var lineCount int

		ba = batch.FindBlockAssignment(fbi.FilePath, block.Checksum)
		lineCount = block.LineCount()
		totalLines += lineCount

		if ba == nil {
			continue
		}

		if ba.LineGroupIDs != nil {
			for _, lgid := range ba.LineGroupIDs {
				if lgid == groupID {
					assignedLines++
				}
			}
		} else if ba.GroupID == groupID {
			assignedLines += lineCount
		}
	}

	if assignedLines == 0 {
		return StageSkip
	}
	if assignedLines == totalLines {
		return StageWhole
	}
	return StagePartial
}

// BuildStagedContent constructs the file content to stage for a partial commit.
// It walks through the HEAD content (commitLines) using changeBlocks as markers,
// including or excluding changes based on whether each block is assigned to groupID.
// Assignment data is read from the CommitBatch (single source of truth).
//
// For LinesAdded blocks assigned to groupID: include the added lines from actualLines.
// For LinesAdded blocks NOT assigned: skip (don't include the additions).
// For LinesDeleted blocks assigned to groupID: skip HEAD lines (delete them).
// For LinesDeleted blocks NOT assigned: keep HEAD lines (don't delete).
//
// For new files (empty commitLines): only include LinesAdded blocks assigned to groupID.
func BuildStagedContent(
	commitLines []string,
	actualLines []string,
	changeBlocks []gitutils.ChangeBlock,
	blockInfos []*ChangeBlockInfo,
	batch *CommitBatch,
	filePath dt.RelFilepath,
	groupID int,
) []string {
	var result []string
	var commitIdx int // 0-based position in commitLines

	// New file: commitLines is empty, just collect assigned additions per-line
	if len(commitLines) == 0 {
		for i, block := range changeBlocks {
			var ba *BlockAssignment

			if block.Type != gitutils.LinesAdded {
				continue
			}
			if i >= len(blockInfos) {
				continue
			}
			ba = batch.FindBlockAssignment(filePath, blockInfos[i].Checksum)
			start := block.ActualRange.Start - 1 // Convert to 0-based
			count := block.ActualRange.Count
			for j := 0; j < count; j++ {
				idx := start + j
				if idx >= 0 && idx < len(actualLines) && blockAssignmentLineInGroup(ba, j, groupID) {
					result = append(result, actualLines[idx])
				}
			}
		}
		return result
	}

	// Modified file: walk commitLines, applying/skipping blocks per-line
	for i, block := range changeBlocks {
		var ba *BlockAssignment

		if i < len(blockInfos) {
			ba = batch.FindBlockAssignment(filePath, blockInfos[i].Checksum)
		}

		switch block.Type {
		case gitutils.LinesAdded:
			// Added lines appear at a position in the actual file.
			// In the commit (HEAD) version, they don't exist.
			// The CommitRange.Start tells us where in the HEAD these lines would be inserted.
			// Copy unchanged HEAD lines up to the insertion point.
			insertAt := block.CommitRange.Start - 1 // 0-based position in HEAD
			for commitIdx < insertAt && commitIdx < len(commitLines) {
				result = append(result, commitLines[commitIdx])
				commitIdx++
			}
			// Include only lines assigned to groupID
			start := block.ActualRange.Start - 1
			count := block.ActualRange.Count
			for j := 0; j < count; j++ {
				idx := start + j
				if idx >= 0 && idx < len(actualLines) && blockAssignmentLineInGroup(ba, j, groupID) {
					result = append(result, actualLines[idx])
				}
			}

		case gitutils.LinesDeleted:
			// Deleted lines exist in HEAD but not in actual.
			// Copy unchanged HEAD lines up to the deletion point.
			deleteAt := block.CommitRange.Start - 1 // 0-based position in HEAD
			for commitIdx < deleteAt && commitIdx < len(commitLines) {
				result = append(result, commitLines[commitIdx])
				commitIdx++
			}
			// Delete only lines assigned to groupID; keep others
			count := block.CommitRange.Count
			for j := 0; j < count; j++ {
				if blockAssignmentLineInGroup(ba, j, groupID) {
					commitIdx++ // skip (delete) this line
				} else {
					if commitIdx < len(commitLines) {
						result = append(result, commitLines[commitIdx])
					}
					commitIdx++
				}
			}
		}
	}

	// Copy remaining unchanged lines after all blocks
	for commitIdx < len(commitLines) {
		result = append(result, commitLines[commitIdx])
		commitIdx++
	}

	return result
}

// LoadFileBlockInfo parses diff and validates against saved assignments.
//
// This function:
// 1. Gets the current diff for the file
// 2. Parses it into structured ChangeBlocks (not Git hunks)
// 3. Validates each block against saved assignments (if provided)
// 4. Marks blocks as valid/invalid based on checksum matches
//
// If savedAssignment is nil, all blocks are marked as valid (unassigned).
// If savedAssignment is provided, blocks are validated against saved checksums.
// Assignment data (LineGroupIDs) is stored in CommitBatch, not in ChangeBlockInfo.
func LoadFileBlockInfo(
	ctx context.Context,
	repo *gitutils.Repo,
	path dt.RelFilepath,
	savedAssignment *FileBlockAssignment,
) (info *FileBlockInfo, err error) {
	var fileChanges *gitutils.FileChanges
	var fileContent []byte
	var savedBlocks map[string]*BlockAssignment

	// Get file changes with ChangeBlocks
	fileChanges, err = repo.GetFileChanges(ctx, path)
	if err != nil {
		err = NewErr(ErrParsing, err)
		goto end
	}

	// Read file content for checksum
	fileContent, err = dt.FilepathJoin(repo.Root, path).ReadFile()
	if err != nil {
		err = NewErr(ErrFileOperation, err)
		goto end
	}

	info = &FileBlockInfo{
		FilePath:     path,
		FileChecksum: gitutils.ComputeFileChecksum(fileContent),
		Blocks:       make([]*ChangeBlockInfo, 0, len(fileChanges.ChangeBlocks)),
	}

	// Build map of saved blocks by checksum for fast lookup
	savedBlocks = make(map[string]*BlockAssignment)
	if savedAssignment != nil {
		for _, savedBlock := range savedAssignment.Blocks {
			savedBlocks[savedBlock.Checksum] = savedBlock
		}
	}

	// Convert gitutils.ChangeBlock to ChangeBlockInfo with validation
	for i, block := range fileChanges.ChangeBlocks {
		var blockChecksum string
		var savedBlock *BlockAssignment
		var isValid bool

		blockChecksum = ComputeBlockChecksum(block, fileChanges)

		// Try to find saved block by checksum
		savedBlock = savedBlocks[blockChecksum]
		if savedBlock != nil {
			isValid = true
		} else if savedAssignment == nil {
			// No saved assignment - treat as valid and unassigned
			isValid = true
		} else {
			// Have saved assignment but this block's checksum doesn't match
			// File has changed since last save
			isValid = false
		}

		blockInfo := &ChangeBlockInfo{
			Index:       i + 1, // 1-based to match SplitPaneRow.BlockIndex
			Type:        block.Type,
			CommitRange: block.CommitRange,
			ActualRange: block.ActualRange,
			Checksum:    blockChecksum,
			IsValid:     isValid,
		}
		info.Blocks = append(info.Blocks, blockInfo)
	}

end:
	if err != nil {
		err = WithErr(err, "path", path)
	}
	return info, err
}

// ComputeBlockChecksum returns SHA256 of the block's content.
// For added lines, uses content from ActualLines.
// For deleted lines, uses content from CommitLines.
func ComputeBlockChecksum(block gitutils.ChangeBlock, changes *gitutils.FileChanges) string {
	var sb strings.Builder
	var lines []string
	var start int
	var count int

	switch block.Type {
	case gitutils.LinesAdded:
		lines = changes.ActualLines
		start = block.ActualRange.Start - 1 // Convert to 0-based
		count = block.ActualRange.Count
	case gitutils.LinesDeleted:
		lines = changes.CommitLines
		start = block.CommitRange.Start - 1 // Convert to 0-based
		count = block.CommitRange.Count
	default:
		return ""
	}

	// Collect content from the block
	for i := 0; i < count; i++ {
		idx := start + i
		if idx >= 0 && idx < len(lines) {
			sb.WriteString(lines[idx])
			sb.WriteString("\n")
		}
	}

	hash := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(hash[:])
}

// FileBlockAssignment is an alias for FileAssignment for clarity in LoadFileBlockInfo.
// Both represent file block-level assignments to commit groups.
type FileBlockAssignment = FileAssignment
