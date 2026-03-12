package gompkg

// BlockAssignment represents a change block's assignment to a commit group.
// A change block is a contiguous section of ONLY additions or ONLY deletions,
// unlike Git hunks which can contain both. This aligns with UI row rendering.
type BlockAssignment struct {
	Index        int    // 1-based block index (matches SplitPaneRow.BlockIndex)
	Type         string // "added" or "deleted"
	Checksum     string // SHA256 of block content
	GroupID      int    // which commit group (dominant if LineGroupIDs has mixed values)
	LineGroupIDs []int  // Per-line group assignments (nil = all lines use GroupID)
}

// IsLineInGroup returns true if the line at lineOffset is assigned to groupID.
func (ba *BlockAssignment) IsLineInGroup(lineOffset int, groupID int) bool {
	if ba.LineGroupIDs != nil && lineOffset >= 0 && lineOffset < len(ba.LineGroupIDs) {
		return ba.LineGroupIDs[lineOffset] == groupID
	}
	return ba.GroupID == groupID
}

// blockAssignmentLineInGroup is nil-safe: returns false if ba is nil.
func blockAssignmentLineInGroup(ba *BlockAssignment, lineOffset int, groupID int) bool {
	if ba == nil {
		return false
	}
	return ba.IsLineInGroup(lineOffset, groupID)
}
