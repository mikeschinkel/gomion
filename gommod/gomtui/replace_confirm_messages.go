package gomtui

import (
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// replaceConfirmAction represents the user's choice in the replace confirmation modal
type replaceConfirmAction int

const (
	replaceActionReplace replaceConfirmAction = iota
	replaceActionAlwaysReplace
	replaceActionCancel
)

// replaceCheckMsg is sent before verification to check for external replaces
type replaceCheckMsg struct {
	moduleInfo       *goutils.ModuleInfo
	modulePath       goutils.ModulePath // Full module path from go.mod
	externalReplaces []goutils.Replace
}

// replaceConfirmedMsg is sent after user confirms replace removal
type replaceConfirmedMsg struct {
	moduleInfo *goutils.ModuleInfo
	action     replaceConfirmAction
}

// replaceRemovedMsg is sent after external replaces have been removed
type replaceRemovedMsg struct {
	moduleInfo *goutils.ModuleInfo
	backup     *gompkg.ReplaceBackup
}

// replaceRemoveErrorMsg is sent if replace removal fails
type replaceRemoveErrorMsg struct {
	moduleInfo *goutils.ModuleInfo
	err        error
}

// replaceRestoredMsg is sent after replaces have been restored
type replaceRestoredMsg struct {
	moduleInfo *goutils.ModuleInfo
}
