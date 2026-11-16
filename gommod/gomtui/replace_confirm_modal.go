package gomtui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-tealeaves/teamodal"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// ReplaceConfirmModal shows a confirmation dialog for removing external replace
// directives before verification. Wraps teamodal.ChoiceModel.
type ReplaceConfirmModal struct {
	choice     teamodal.ChoiceModel
	moduleInfo *goutils.ModuleInfo
	modulePath goutils.ModulePath
	replaces   []goutils.Replace

	screenWidth  int
	screenHeight int
	palette      GomionPalette
}

// NewReplaceConfirmModal creates a new replace confirmation modal
func NewReplaceConfirmModal(palette GomionPalette) ReplaceConfirmModal {
	return ReplaceConfirmModal{
		palette: palette,
	}
}

// Open shows the modal with the list of external replaces to remove
func (m ReplaceConfirmModal) Open(moduleInfo *goutils.ModuleInfo, modulePath goutils.ModulePath, replaces []goutils.Replace) ReplaceConfirmModal {
	m.moduleInfo = moduleInfo
	m.modulePath = modulePath
	m.replaces = replaces

	msg := gompkg.NewStringBuilder()
	msg.WriteString("External replace directives will be removed for\n")
	msg.WriteString("verification and commit. This validates that\n")
	msg.WriteString("dependencies are published. Intra-repo replaces are kept.")
	if modulePath != "" {
		msg.WriteStringf("\n\nModule: %s", modulePath)
	}
	msg.WriteString("\n\nReplaces to remove:")
	for _, rep := range replaces {
		msg.WriteStringf("\n  %s => %s", rep.Old.Path, rep.New.Path)
	}

	m.choice = teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
		ScreenWidth:  m.screenWidth,
		ScreenHeight: m.screenHeight,
		Title:        "Remove External Replace Directives",
		Message:      msg.String(),
		Options: []teamodal.ChoiceOption{
			{Label: "Replace", Hotkey: 'r', ID: "replace"},
			{Label: "Always Replace", Hotkey: 'a', ID: "always"},
		},
	})
	m.choice, _ = m.choice.Open()

	return m
}

// Close closes the modal
func (m ReplaceConfirmModal) Close() ReplaceConfirmModal {
	m.choice, _ = m.choice.Close()
	return m
}

// IsOpen returns whether the modal is open
func (m ReplaceConfirmModal) IsOpen() bool {
	return m.choice.IsOpen()
}

// SetSize sets screen dimensions
func (m ReplaceConfirmModal) SetSize(width, height int) ReplaceConfirmModal {
	m.screenWidth = width
	m.screenHeight = height
	m.choice = m.choice.SetSize(width, height)
	return m
}

// Update handles key events (FOLLOWS ClearPath)
func (m ReplaceConfirmModal) Update(msg tea.Msg) (ReplaceConfirmModal, tea.Cmd) {
	var cmd tea.Cmd
	var model tea.Model

	if !m.choice.IsOpen() {
		goto end
	}

	model, cmd = m.choice.Update(msg)
	m.choice = model.(teamodal.ChoiceModel)
	cmd = m.translateCmd(cmd)

end:
	return m, cmd
}

// translateCmd wraps ChoiceModel commands to produce domain-specific messages
func (m ReplaceConfirmModal) translateCmd(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	originalCmd := cmd
	moduleInfo := m.moduleInfo
	return func() tea.Msg {
		result := originalCmd()
		if result == nil {
			return nil
		}
		switch r := result.(type) {
		case teamodal.ChoiceSelectedMsg:
			var action replaceConfirmAction
			switch r.OptionID {
			case "replace":
				action = replaceActionReplace
			case "always":
				action = replaceActionAlwaysReplace
			}
			return replaceConfirmedMsg{
				moduleInfo: moduleInfo,
				action:     action,
			}
		case teamodal.ChoiceCancelledMsg:
			return replaceConfirmedMsg{
				moduleInfo: moduleInfo,
				action:     replaceActionCancel,
			}
		}
		return result
	}
}

// View renders the modal
func (m ReplaceConfirmModal) View() string {
	return m.choice.View().Content
}

// OverlayModal renders the modal centered over the background
func (m ReplaceConfirmModal) OverlayModal(background string) string {
	return m.choice.OverlayModal(background)
}
