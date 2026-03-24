package gomtui

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// pushAction represents the user's choice in the push modal
type pushAction int

const (
	pushActionPush pushAction = iota
	pushActionAlwaysPush
	pushActionNotNow
)

// pushOfferMsg is sent after a successful commit to offer pushing
type pushOfferMsg struct {
	moduleInfo *goutils.ModuleInfo
	repoRoot   dt.DirPath
	modulePath dt.RelDirPath // Module path relative to repo root (used to construct moduleInfo if nil)
}

// pushConfirmedMsg is sent when user confirms a push action
type pushConfirmedMsg struct {
	moduleInfo *goutils.ModuleInfo
	repoRoot   dt.DirPath
	action     pushAction
}

// pushCompleteMsg is sent after a successful push
type pushCompleteMsg struct {
	moduleInfo *goutils.ModuleInfo
	output     string
}

// pushErrorMsg is sent when push fails
type pushErrorMsg struct {
	moduleInfo *goutils.ModuleInfo
	err        error
}

// tagPushOfferMsg is sent after tag creation to offer pushing tags
type tagPushOfferMsg struct {
	moduleInfo   *goutils.ModuleInfo
	repoRoot     dt.DirPath
	codeIsPushed bool               // whether code has been pushed since last commit
	modulePath   goutils.ModulePath // Go module path (for cascade after push)
	tagVersion   string             // Tag version (for cascade after push)
}

// tagPushConfirmedMsg is sent when user confirms tag push
type tagPushConfirmedMsg struct {
	moduleInfo   *goutils.ModuleInfo
	repoRoot     dt.DirPath
	action       pushAction
	pushCodeToo  bool               // whether to push code along with tags
	modulePath   goutils.ModulePath // Go module path (for cascade after push)
	tagVersion   string             // Tag version (for cascade after push)
}

// tagPushCompleteMsg is sent after a successful tag push
type tagPushCompleteMsg struct {
	moduleInfo *goutils.ModuleInfo
	output     string
	modulePath goutils.ModulePath // Go module path (for cascade lookup)
	tagVersion string             // Tag version that was pushed (for cascade)
}

// tagPushErrorMsg is sent when tag push fails
type tagPushErrorMsg struct {
	moduleInfo *goutils.ModuleInfo
	err        error
}
