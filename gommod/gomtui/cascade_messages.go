package gomtui

import (
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// cascadeCheckMsg is sent after tag+push to check for dependents
type cascadeCheckMsg struct {
	modulePath goutils.ModulePath
	newVersion string // The newly created tag version
}

// cascadeFoundMsg is sent when dependents are found
type cascadeFoundMsg struct {
	updates []gompkg.CascadeUpdate
}

// cascadeSelectedMsg is sent when user selects which dependents to update
type cascadeSelectedMsg struct {
	selected []gompkg.CascadeUpdate
}

// cascadeCompleteMsg is sent after all selected dependents have been updated
type cascadeCompleteMsg struct {
	updated int
}

// cascadeErrorMsg is sent when cascade update fails
type cascadeErrorMsg struct {
	err error
}
