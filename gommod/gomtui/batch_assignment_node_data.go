package gomtui

import (
	"github.com/mikeschinkel/go-dt"
)

// BatchAssignmentNodeKind indicates the type of node in the batch assignment tree
type BatchAssignmentNodeKind int

const (
	BANodeDirectory BatchAssignmentNodeKind = iota
	BANodeFile
	BANodeCommitGroup
	BANodeUnassigned // For "Not Assigned" pseudo-group
)

// String returns the string representation of BatchAssignmentNodeKind
func (k BatchAssignmentNodeKind) String() string {
	switch k {
	case BANodeDirectory:
		return "directory"
	case BANodeFile:
		return "file"
	case BANodeCommitGroup:
		return "commit_group"
	case BANodeUnassigned:
		return "unassigned"
	default:
		return "unknown"
	}
}

// BatchAssignmentNodeData is the payload for tree nodes in batch assignment UI
type BatchAssignmentNodeData struct {
	Kind              BatchAssignmentNodeKind
	FilePath          dt.RelFilepath
	GroupID           int
	GroupName         string
	DivergentGroups   []int // Groups this file has assignments to (other than tree parent)
	AssignmentVersion int   // FileAssignment.Version at tree build time
}
