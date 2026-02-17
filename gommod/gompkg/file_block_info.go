package gompkg

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
)

// ChangeBlockInfo provides parsed change block data with validation state and group assignment.
// This replaces HunkInfo for UI purposes - each ChangeBlock is ONLY additions or ONLY deletions,
// unlike Git hunks which can contain both.
//
// Assignment model:
// - LineGroupIDs stores per-line assignments (index 0 = first line of block)
// - If LineGroupIDs is nil/empty, block is unassigned
// - First assignment to unassigned block sets all lines
// - Subsequent assignments only change the targeted line
type ChangeBlockInfo struct {
	Index        int                      // 1-based index (matches SplitPaneRow.BlockIndex)
	Type         gitutils.BlockChangeType // LinesAdded or LinesDeleted
	CommitRange  gitutils.LineRange       // Range in commit version
	ActualRange  gitutils.LineRange       // Range in actual version
	Checksum     string                   // SHA256 of block content (hex string)
	IsValid      bool                     // Checksum matches saved state
	LineGroupIDs []int                    // Per-line group assignments (nil = unassigned)
}

// LineCount returns the number of lines in this block
func (cbi *ChangeBlockInfo) LineCount() int {
	if cbi.Type == gitutils.LinesAdded {
		return cbi.ActualRange.Count
	}
	return cbi.CommitRange.Count
}

// IsAssigned returns true if the block has any line assignments
func (cbi *ChangeBlockInfo) IsAssigned() bool {
	if cbi.LineGroupIDs == nil {
		return false
	}
	for _, gid := range cbi.LineGroupIDs {
		if gid != 0 {
			return true
		}
	}
	return false
}

// GetLineGroupID returns the group ID for a specific line within the block.
// lineOffset is 0-based (0 = first line of block).
// Returns 0 if unassigned or out of range.
func (cbi *ChangeBlockInfo) GetLineGroupID(lineOffset int) int {
	if cbi.LineGroupIDs == nil || lineOffset < 0 || lineOffset >= len(cbi.LineGroupIDs) {
		return 0
	}
	return cbi.LineGroupIDs[lineOffset]
}

// SetLineGroupID sets the group ID for a specific line within the block.
// lineOffset is 0-based (0 = first line of block).
// Initializes LineGroupIDs array if needed.
func (cbi *ChangeBlockInfo) SetLineGroupID(lineOffset int, groupID int) {
	lineCount := cbi.LineCount()
	if lineOffset < 0 || lineOffset >= lineCount {
		return
	}

	// Initialize array if needed
	if cbi.LineGroupIDs == nil {
		cbi.LineGroupIDs = make([]int, lineCount)
	}

	cbi.LineGroupIDs[lineOffset] = groupID
}

// SetAllLineGroupIDs sets all lines in the block to the same group ID.
func (cbi *ChangeBlockInfo) SetAllLineGroupIDs(groupID int) {
	lineCount := cbi.LineCount()
	cbi.LineGroupIDs = make([]int, lineCount)
	for i := range cbi.LineGroupIDs {
		cbi.LineGroupIDs[i] = groupID
	}
}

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

// GetAllGroupIDs returns all distinct non-zero group IDs that have assignments
// across all blocks in this file. Useful for detecting divergent assignments.
func (fbi *FileBlockInfo) GetAllGroupIDs() []int {
	seen := make(map[int]bool)
	for _, block := range fbi.Blocks {
		for _, gid := range block.GetAllGroupIDs() {
			seen[gid] = true
		}
	}

	result := make([]int, 0, len(seen))
	for gid := range seen {
		result = append(result, gid)
	}
	return result
}

// GetDivergentGroups returns group IDs that have assignments for this file
// other than the specified treeGroupID. This detects when a file's blocks
// are assigned to groups different from where the file appears in the tree.
func (fbi *FileBlockInfo) GetDivergentGroups(treeGroupID int) []int {
	var result []int
	for _, gid := range fbi.GetAllGroupIDs() {
		if gid != treeGroupID {
			result = append(result, gid)
		}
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
// 5. Initializes LineGroupIDs from the saved assignment (if any)
//
// If savedAssignment is nil, all blocks are marked as valid with LineGroupIDs=nil (unassigned).
// If savedAssignment is provided, blocks are validated against saved checksums.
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
		var groupID int

		blockChecksum = ComputeBlockChecksum(block, fileChanges)

		// Try to find saved block by checksum
		savedBlock = savedBlocks[blockChecksum]
		if savedBlock != nil {
			isValid = true
			groupID = savedBlock.GroupID
		} else if savedAssignment == nil {
			// No saved assignment - treat as valid and unassigned
			isValid = true
			groupID = 0
		} else {
			// Have saved assignment but this block's checksum doesn't match
			// File has changed since last save
			isValid = false
			groupID = 0
		}

		blockInfo := &ChangeBlockInfo{
			Index:       i + 1, // 1-based to match SplitPaneRow.BlockIndex
			Type:        block.Type,
			CommitRange: block.CommitRange,
			ActualRange: block.ActualRange,
			Checksum:    blockChecksum,
			IsValid:     isValid,
		}
		// If we have a saved group ID, initialize all lines to that group
		if groupID != 0 {
			blockInfo.SetAllLineGroupIDs(groupID)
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

// ExtractBlockAssignments converts runtime fileBlocks back to alternative structure.
// This is the reverse of LoadFileBlockInfo - it extracts the current assignments
// from the UI state and converts them back to the data model format.
func ExtractBlockAssignments(fileBlocks map[dt.RelFilepath]*FileBlockInfo) []*FileAssignment {
	var assignments []*FileAssignment
	var path dt.RelFilepath
	var blockInfo *FileBlockInfo
	var block *ChangeBlockInfo
	var fileAssign *FileAssignment
	var dominantGroupID int

	assignments = make([]*FileAssignment, 0, len(fileBlocks))

	for path, blockInfo = range fileBlocks {
		fileAssign = &FileAssignment{
			FilePath: path,
			Checksum: blockInfo.FileChecksum,
			Blocks:   make([]*BlockAssignment, 0, len(blockInfo.Blocks)),
		}

		for _, block = range blockInfo.Blocks {
			// Get the dominant (most common) group ID for this block
			dominantGroupID = block.GetDominantGroupID()
			if dominantGroupID == 0 {
				continue // Unassigned block, skip
			}

			fileAssign.Blocks = append(fileAssign.Blocks, &BlockAssignment{
				Index:    block.Index,
				Type:     block.Type.String(),
				Checksum: block.Checksum,
				GroupID:  dominantGroupID,
			})
		}

		if len(fileAssign.Blocks) > 0 {
			assignments = append(assignments, fileAssign)
		}
	}

	return assignments
}

// GetAllGroupIDs returns all distinct non-zero group IDs that have assignments in this block.
// This is useful for detecting when a file's blocks are assigned to different groups.
func (cbi *ChangeBlockInfo) GetAllGroupIDs() []int {
	if cbi.LineGroupIDs == nil || len(cbi.LineGroupIDs) == 0 {
		return nil
	}

	seen := make(map[int]bool)
	for _, gid := range cbi.LineGroupIDs {
		if gid != 0 {
			seen[gid] = true
		}
	}

	result := make([]int, 0, len(seen))
	for gid := range seen {
		result = append(result, gid)
	}
	return result
}

// GetDominantGroupID returns the most common group ID in the block's LineGroupIDs.
// Returns 0 if the block is unassigned or empty.
func (cbi *ChangeBlockInfo) GetDominantGroupID() int {
	var counts map[int]int
	var gid int
	var maxGID int
	var maxCount int

	if cbi.LineGroupIDs == nil || len(cbi.LineGroupIDs) == 0 {
		return 0
	}

	counts = make(map[int]int)
	for _, gid = range cbi.LineGroupIDs {
		if gid == 0 {
			continue // Skip unassigned
		}
		counts[gid]++
	}

	if len(counts) == 0 {
		return 0
	}

	// Find the group ID with the highest count
	maxGID = 0
	maxCount = 0
	for gid, count := range counts {
		if count > maxCount {
			maxGID = gid
			maxCount = count
		}
	}

	return maxGID
}
