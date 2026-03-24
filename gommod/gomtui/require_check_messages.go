package gomtui

import (
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// requireCheckStartMsg signals that a require version check should begin
type requireCheckStartMsg struct {
	moduleInfo *goutils.ModuleInfo
}

// requireCheckCompleteMsg signals that the require check has finished
type requireCheckCompleteMsg struct {
	moduleInfo *goutils.ModuleInfo
	summary    *gompkg.RequireCheckSummary
}

// requireCheckErrorMsg signals an error during the require check
type requireCheckErrorMsg struct {
	moduleInfo *goutils.ModuleInfo
	err        error
}

// requireCheckSelectedMsg signals user's selection from the require check modal.
// cancelled=true means the user wants to return to where they were (no action taken).
// selected=nil with cancelled=false means "skip" (proceed without updating).
type requireCheckSelectedMsg struct {
	selected      []gompkg.RequireCheckResult
	needsReverify bool
	cancelled     bool
}
