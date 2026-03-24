package gomtui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// verifyStartMsg signals that verification should start for a module
type verifyStartMsg struct {
	moduleInfo *goutils.ModuleInfo
}

// verifyProgressMsg provides streaming updates during verification
type verifyProgressMsg struct {
	toolResult goutils.ToolResult
}

// verifyOutputLineMsg delivers a single line of tool output during streaming
type verifyOutputLineMsg struct {
	toolName string
	line     string
}

// verifyToolDoneMsg signals one tool finished (used for streaming progress)
type verifyToolDoneMsg struct {
	toolResult goutils.ToolResult
}

// verifyChannelMsg carries the channel to listen for streaming messages
type verifyChannelMsg struct {
	ch <-chan tea.Msg
}

// verifyCompleteMsg signals that verification has finished
type verifyCompleteMsg struct {
	moduleInfo *goutils.ModuleInfo
	result     *goutils.VerifyResult
}

// verifyErrorMsg signals an error during verification
type verifyErrorMsg struct {
	moduleInfo *goutils.ModuleInfo
	err        error
}

// verifyCancelMsg signals that verification was cancelled
type verifyCancelMsg struct {
	moduleInfo *goutils.ModuleInfo
}

// verifyContinueToReviewMsg signals user wants to continue to review after verification passed
type verifyContinueToReviewMsg struct {
	moduleInfo *goutils.ModuleInfo
}

// showVerificationWarningMsg is sent when verification is required before an action
type showVerificationWarningMsg struct {
	action     string // "review" for entering BatchAssignmentUI
	modulePath string // Module path that needs verification
}

// verifyCachedMsg signals that cached verification results should be shown
type verifyCachedMsg struct {
	moduleInfo *goutils.ModuleInfo
	result     *goutils.VerifyResult
	isFresh    bool // true if files haven't changed since verification
}

// verifyRerunMsg signals user wants to re-run verification (ignore cache)
type verifyRerunMsg struct {
	moduleInfo *goutils.ModuleInfo
}

// verifyStartDirectMsg starts verification directly (bypasses replace check).
// Used after replaces have already been handled or when no external replaces exist.
type verifyStartDirectMsg struct {
	moduleInfo *goutils.ModuleInfo
}
