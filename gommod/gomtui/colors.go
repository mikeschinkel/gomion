package gomtui

import (
	"charm.land/lipgloss/v2"
	"github.com/mikeschinkel/go-tealeaves/teacolor"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// GomionPalette combines system UI chrome colors with Gomion's domain colors.
type GomionPalette = teautils.Palette[GomionColors]

// GomionColors holds domain-specific colors for the Gomion TUI.
type GomionColors struct {
	// Git change status

	GitModified  teacolor.SemanticColor
	GitAdded     teacolor.SemanticColor
	GitDeleted   teacolor.SemanticColor
	GitUntracked teacolor.SemanticColor
	GitRenamed   teacolor.SemanticColor
	GitCopied    teacolor.SemanticColor

	// File intent

	IntentCommit      teacolor.SemanticColor
	IntentOmit        teacolor.SemanticColor
	IntentIgnore      teacolor.SemanticColor
	IntentExclude     teacolor.SemanticColor
	IntentMixed       teacolor.SemanticColor
	IntentUnspecified teacolor.SemanticColor

	// Staging state

	StagingIndex    teacolor.SemanticColor
	StagingWorktree teacolor.SemanticColor
	StagingBoth     teacolor.SemanticColor
	StagingNone     teacolor.SemanticColor

	// Commit group cycling palette (8 colors)
	CommitGroupColors []teacolor.SemanticColor

	// Breadcrumb navigation

	BreadcrumbParent    teacolor.SemanticColor
	BreadcrumbCurrent   teacolor.SemanticColor
	BreadcrumbSeparator teacolor.SemanticColor
	BreadcrumbHover     teacolor.SemanticColor

	// Batch assignment nodes

	DirectoryNode teacolor.SemanticColor
	FileNode      teacolor.SemanticColor

	// Cell backgrounds

	CellDarkBg teacolor.SemanticColor

	Initialized bool
}

// DefaultGomionColors returns colors matching the current hardcoded values.
func DefaultGomionColors() GomionColors {
	sc := teacolor.NewSemanticColor
	return GomionColors{
		// Git change status

		GitModified:  sc(teacolor.TrueYellow),
		GitAdded:     sc(teacolor.TrueGreen),
		GitDeleted:   sc(teacolor.TrueRed),
		GitUntracked: sc(teacolor.Silver),
		GitRenamed:   sc(teacolor.TrueCyan),
		GitCopied:    sc(teacolor.TrueCyan),

		// File intent

		IntentCommit:      sc(teacolor.TrueGreen),
		IntentOmit:        sc(lipgloss.Color("#808080")), // Mid gray (not ANSI gray)
		IntentIgnore:      sc(teacolor.TrueRed),
		IntentExclude:     sc(lipgloss.Color("#FF8800")), // Orange-yellow
		IntentMixed:       sc(teacolor.TrueYellow),
		IntentUnspecified: sc(teacolor.TrueWhite),

		// Staging state

		StagingIndex:    sc(teacolor.TrueGreen),
		StagingWorktree: sc(teacolor.TrueYellow),
		StagingBoth:     sc(teacolor.TrueCyan),
		StagingNone:     sc(lipgloss.Color("#808080")), // Mid gray

		// Commit group cycling palette

		CommitGroupColors: []teacolor.SemanticColor{
			sc(teacolor.Coral),
			sc(teacolor.SkyBlue),
			sc(lipgloss.Color("#90EE90")), // Light green
			sc(teacolor.Peach),
			sc(teacolor.Plum),
			sc(lipgloss.Color("#FFFF66")), // Light yellow
			sc(teacolor.PaleTurquoise),
			sc(teacolor.LightPink),
		},

		// Breadcrumb navigation (ANSI 256 indices matching system palette tones)

		BreadcrumbParent:    sc(teacolor.Color34), // Dim green
		BreadcrumbCurrent:   sc(teacolor.Color46), // Bright green
		BreadcrumbSeparator: sc(teacolor.Color51), // Bright cyan
		BreadcrumbHover:     sc(teacolor.Color51), // Bright cyan, underlined (applied in style)

		// Batch assignment nodes

		DirectoryNode: sc(teacolor.SkyBlue),
		FileNode:      sc(teacolor.SpringGreen),

		// Cell backgrounds

		CellDarkBg: sc(lipgloss.Color("#1a1a1a")),

		Initialized: true,
	}
}

// IntentColor returns the SemanticColor for a file intent.
func (c GomionColors) IntentColor(d gomion.FileIntent) teacolor.SemanticColor {
	switch d {
	case gomion.CommitIntent:
		return c.IntentCommit
	case gomion.OmitIntent:
		return c.IntentOmit
	case gomion.GitIgnoreIntent:
		return c.IntentIgnore
	case gomion.GitExcludeIntent:
		return c.IntentExclude
	case gomion.MixedIntent:
		return c.IntentMixed
	case gomion.UnspecifiedIntent:
		fallthrough
	default:
		return c.IntentUnspecified
	}
}

// StatusChangeColor returns the SemanticColor for a git status change type.
func (c GomionColors) StatusChangeColor(ct gitutils.StatusChangeType) teacolor.SemanticColor {
	switch ct {
	case gitutils.ModifiedChangeType:
		return c.GitModified
	case gitutils.AddedChangeType:
		return c.GitAdded
	case gitutils.DeletedChangeType:
		return c.GitDeleted
	case gitutils.RenamedChangeType:
		return c.GitRenamed
	case gitutils.CopiedChangeType:
		return c.GitCopied
	case gitutils.UntrackedChangeType:
		return c.GitUntracked
	default:
		return c.StagingNone // Gray for unknown
	}
}

// StagingColor returns the SemanticColor for a staging state.
func (c GomionColors) StagingColor(s gitutils.Staging) teacolor.SemanticColor {
	switch s {
	case gitutils.IndexStaging:
		return c.StagingIndex
	case gitutils.WorktreeStaging:
		return c.StagingWorktree
	case gitutils.BothStaging:
		return c.StagingBoth
	case gitutils.NoneStaging:
		return c.StagingNone
	default:
		return c.IntentUnspecified // White for unknown
	}
}

// CommitGroupColor returns a cycling SemanticColor for commit group ID.
func (c GomionColors) CommitGroupColor(groupID int) teacolor.SemanticColor {
	return c.CommitGroupColors[groupID%len(c.CommitGroupColors)]
}
