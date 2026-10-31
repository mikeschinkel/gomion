package gomtui

import (
	"github.com/mikeschinkel/go-tealeaves/teacolor"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// renderThemedEnumValue renders a text value with a teacolor.SemanticColor.
func renderThemedEnumValue(text string, c teacolor.SemanticColor) string {
	return c.Render(text)
}

// renderThemedStatusChangeType renders a StatusChangeType with its palette color.
func renderThemedStatusChangeType(ct gitutils.StatusChangeType, colors GomionColors) string {
	return renderThemedEnumValue(ct.Label(), colors.StatusChangeColor(ct))
}

// renderThemedStaging renders a Staging state with its palette color.
func renderThemedStaging(s gitutils.Staging, colors GomionColors) string {
	return renderThemedEnumValue(s.Label(), colors.StagingColor(s))
}

// renderThemedIntent renders a FileIntent with its palette color.
func renderThemedIntent(disp gomion.FileIntent, colors GomionColors) string {
	return renderThemedEnumValue(disp.Key(), colors.IntentColor(disp))
}
