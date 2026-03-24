package gomtui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teamodal"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// PushModal shows a confirmation dialog for pushing code or tags after commit/tag.
// Wraps teamodal.ChoiceModel.
type PushModal struct {
	choice     teamodal.ChoiceModel
	moduleInfo *goutils.ModuleInfo
	repoRoot   dt.DirPath
	mode       pushModalMode

	modulePath goutils.ModulePath
	tagVersion string

	screenWidth  int
	screenHeight int
	palette      GomionPalette
}

type pushModalMode int

const (
	pushModalCodeMode pushModalMode = iota // Push code after commit
	pushModalTagsMode                      // Push tags after tagging
	pushModalAllMode                       // Push code + tags
)

// NewPushModal creates a new push confirmation modal
func NewPushModal(palette GomionPalette) PushModal {
	return PushModal{
		palette: palette,
	}
}

// OpenForCode opens the modal for pushing code after commit
func (m PushModal) OpenForCode(moduleInfo *goutils.ModuleInfo, repoRoot dt.DirPath) PushModal {
	m.moduleInfo = moduleInfo
	m.repoRoot = repoRoot
	m.mode = pushModalCodeMode
	m.choice = m.newChoiceModel(
		"Push to Remote?",
		"Push committed changes to the remote repository.",
		[]teamodal.ChoiceOption{
			{Label: "Push", Hotkey: 'p', ID: "push"},
			{Label: "Always Push", Hotkey: 'a', ID: "always"},
		},
	)
	m.choice, _ = m.choice.Open()
	return m
}

// OpenForTags opens the modal for pushing tags
func (m PushModal) OpenForTags(moduleInfo *goutils.ModuleInfo, repoRoot dt.DirPath, codeIsPushed bool, modulePath goutils.ModulePath, tagVersion string) PushModal {
	m.moduleInfo = moduleInfo
	m.repoRoot = repoRoot
	m.modulePath = modulePath
	m.tagVersion = tagVersion

	var title, message string
	var options []teamodal.ChoiceOption

	if codeIsPushed {
		m.mode = pushModalTagsMode
		title = "Push Tags to Remote?"
		message = "Push tags to the remote repository."
		options = []teamodal.ChoiceOption{
			{Label: "Push Tags", Hotkey: 'p', ID: "push"},
			{Label: "Always Push", Hotkey: 'a', ID: "always"},
		}
	} else {
		m.mode = pushModalAllMode
		title = "Push Code and Tags?"
		message = "Push both code and tags to the remote repository."
		options = []teamodal.ChoiceOption{
			{Label: "Push All", Hotkey: 'p', ID: "push"},
			{Label: "Always Push", Hotkey: 'a', ID: "always"},
		}
	}

	m.choice = m.newChoiceModel(title, message, options)
	m.choice, _ = m.choice.Open()
	return m
}

// Close closes the modal
func (m PushModal) Close() PushModal {
	m.choice, _ = m.choice.Close()
	return m
}

// IsOpen returns whether the modal is open
func (m PushModal) IsOpen() bool {
	return m.choice.IsOpen()
}

// SetSize sets screen dimensions
func (m PushModal) SetSize(width, height int) PushModal {
	m.screenWidth = width
	m.screenHeight = height
	m.choice = m.choice.SetSize(width, height)
	return m
}

// Update handles key events (FOLLOWS ClearPath)
func (m PushModal) Update(msg tea.Msg) (PushModal, tea.Cmd) {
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

// View renders the modal
func (m PushModal) View() string {
	return m.choice.View().Content
}

// OverlayModal renders the modal centered over the background
func (m PushModal) OverlayModal(background string) string {
	return m.choice.OverlayModal(background)
}

func (m PushModal) newChoiceModel(title, message string, options []teamodal.ChoiceOption) teamodal.ChoiceModel {
	return teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
		ScreenWidth:  m.screenWidth,
		ScreenHeight: m.screenHeight,
		Title:        title,
		Message:      message,
		Options:      options,
	})
}

// translateCmd wraps ChoiceModel commands to produce domain-specific messages
func (m PushModal) translateCmd(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	originalCmd := cmd
	pm := m
	return func() tea.Msg {
		result := originalCmd()
		if result == nil {
			return nil
		}
		switch r := result.(type) {
		case teamodal.ChoiceSelectedMsg:
			var action pushAction
			switch r.OptionID {
			case "push":
				action = pushActionPush
			case "always":
				action = pushActionAlwaysPush
			}
			return pm.makeConfirmMsg(action)
		case teamodal.ChoiceCancelledMsg:
			return pm.makeConfirmMsg(pushActionNotNow)
		}
		return result
	}
}

// makeConfirmMsg creates the appropriate confirmed message based on mode
func (m PushModal) makeConfirmMsg(action pushAction) tea.Msg {
	switch m.mode {
	case pushModalCodeMode:
		return pushConfirmedMsg{
			moduleInfo: m.moduleInfo,
			repoRoot:   m.repoRoot,
			action:     action,
		}
	case pushModalTagsMode:
		return tagPushConfirmedMsg{
			moduleInfo:  m.moduleInfo,
			repoRoot:    m.repoRoot,
			action:      action,
			pushCodeToo: false,
			modulePath:  m.modulePath,
			tagVersion:  m.tagVersion,
		}
	case pushModalAllMode:
		return tagPushConfirmedMsg{
			moduleInfo:  m.moduleInfo,
			repoRoot:    m.repoRoot,
			action:      action,
			pushCodeToo: true,
			modulePath:  m.modulePath,
			tagVersion:  m.tagVersion,
		}
	default:
		return nil
	}
}
