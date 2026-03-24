package gomtui

import (
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// TaggingNodeKind indicates the type of node in the tagging tree
type TaggingNodeKind int

const (
	TNodeRoot        TaggingNodeKind = iota // Root wrapper node (module name)
	TNodeTag                                // Tag node (historical or "Next Tag")
	TNodeCommit                             // Individual commit
	TNodeFile                               // File changed in a commit
	TNodePlaceholder                        // Lazy-load placeholder ("Loading...")
	TNodeCompanion                          // Companion module node
)

// String returns the string representation of TaggingNodeKind
func (k TaggingNodeKind) String() string {
	switch k {
	case TNodeRoot:
		return "root"
	case TNodeTag:
		return "tag"
	case TNodeCommit:
		return "commit"
	case TNodeFile:
		return "file"
	case TNodePlaceholder:
		return "placeholder"
	case TNodeCompanion:
		return "companion"
	default:
		return "unknown"
	}
}

// CompanionState represents the state of a companion module in the tagging tree
type CompanionState int

const (
	CompanionDirty       CompanionState = iota // Has uncommitted changes, cannot be tagged
	CompanionNotReleased                       // Committed but untagged, can be tagged
	CompanionReleased                          // Already tagged
)

// CompatAnnotation represents a user's breaking-change annotation on a commit
type CompatAnnotation int

const (
	AnnotationUnknown     CompatAnnotation = iota // [-] yellow — not yet reviewed
	AnnotationBreaking                             // [B] red — breaking change
	AnnotationNonBreaking                          // [N] green — non-breaking
)

// TaggingNodeData is the payload for tree nodes in the tagging UI
type TaggingNodeData struct {
	Kind            TaggingNodeKind
	CommitHash      string                   // Set on commit and file nodes
	FilePath        string                   // Set on file nodes only
	TagName         string                   // Set on tag nodes (empty for "Next Tag")
	IsNextTag       bool                     // true for the "Next Tag" top-level node
	Signal          goutils.CommitSignalType // Auto-detected signal for commit nodes
	Annotation      CompatAnnotation         // User annotation for commit nodes (Next Tag only)
	CompanionState  CompanionState           // State of companion module (TNodeCompanion only)
	CompanionPath   string                   // Relative path for companion nodes
	VersionLabel    string                   // Version label for "Next Tag" nodes (companion-specific)
}
