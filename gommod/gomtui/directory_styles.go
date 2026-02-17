package gomtui

import (
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// StatusChangeTypeRGBColor returns the RGBColor for a given StatusChangeType.
// Maps gitutils.StatusChangeType to gomtui.RGBColor.
func StatusChangeTypeRGBColor(ct gitutils.StatusChangeType) RGBColor {
	switch ct {
	case gitutils.ModifiedChangeType:
		return YellowColor // Yellow - modified
	case gitutils.AddedChangeType:
		return GreenColor // Green - added
	case gitutils.DeletedChangeType:
		return RedColor // Red - deleted
	case gitutils.RenamedChangeType:
		return CyanColor // Cyan - renamed
	case gitutils.CopiedChangeType:
		return CyanColor // Cyan - copied
	case gitutils.UntrackedChangeType:
		return SilverColor // Silver - untracked/new
	default:
		return GrayColor // Gray - unknown
	}
}

// StatusChangeTypeColor returns the color string for a given StatusChangeType.
// Convenience wrapper around StatusChangeTypeRGBColor.
func StatusChangeTypeColor(ct gitutils.StatusChangeType) string {
	return string(StatusChangeTypeRGBColor(ct))
}

// StagingRGBColor returns the RGBColor for a given Staging state.
// Maps gitutils.Staging to gomtui.RGBColor.
func StagingRGBColor(s gitutils.Staging) RGBColor {
	switch s {
	case gitutils.IndexStaging:
		return GreenColor // Staged - ready to commit
	case gitutils.WorktreeStaging:
		return YellowColor // Unstaged - modified but not added
	case gitutils.BothStaging:
		return CyanColor // Both - staged and then modified again
	case gitutils.NoneStaging:
		return GrayColor // None - no changes
	default:
		return WhiteColor // Unknown
	}
}

// StagingColor returns the color string for a given Staging state.
// Convenience wrapper around StagingRGBColor.
func StagingColor(s gitutils.Staging) string {
	return string(StagingRGBColor(s))
}

// renderEnumValue renders a text value with a color using the existing renderRGBColor helper.
// Helper function for rendering colored enum values in tables.
func renderEnumValue(text string, color RGBColor) string {
	return renderRGBColor(text, color)
}

// renderStatusChangeType renders a StatusChangeType with its associated color.
func renderStatusChangeType(ct gitutils.StatusChangeType) string {
	return renderEnumValue(ct.Label(), StatusChangeTypeRGBColor(ct))
}

// renderStaging renders a Staging state with its associated color.
func renderStaging(s gitutils.Staging) string {
	return renderEnumValue(s.Label(), StagingRGBColor(s))
}

// renderIntent renders a FileIntent with its associated color.
func renderIntent(disp gomion.FileIntent) string {
	return renderEnumValue(disp.Key(), IntentColor(disp))
}

// IntentColor returns the lipgloss color for the intent as an RGBColor value
func IntentColor(d gomion.FileIntent) RGBColor {
	switch d {
	case gomion.CommitIntent:
		return GreenColor // Green
	case gomion.OmitIntent:
		return GrayColor // Gray
	case gomion.GitIgnoreIntent:
		return RedColor // Red
	case gomion.GitExcludeIntent:
		return OrangeColor // Orange
	case gomion.MixedIntent:
		return YellowColor // Yellow
	case gomion.UnspecifiedIntent:
		fallthrough
	default:
		return WhiteColor // White
	}
}
