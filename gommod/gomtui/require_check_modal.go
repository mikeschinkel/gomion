package gomtui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-tealeaves/teamodal"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// Option IDs for single-item ChoiceModel
const (
	requireCheckOptionUpdate = "update"
	requireCheckOptionSkip   = "skip"
	requireCheckOptionCancel = "cancel"
)

// Button IDs for multi-item MultiSelectModel
const (
	requireCheckButtonUpdate = "update"
	requireCheckButtonSkip   = "skip"
	requireCheckButtonCancel = "cancel"
)

// RequireCheckModal shows a dialog for updating stale require versions.
// Single-item: delegates to teamodal.ChoiceModel.
// Multi-item: delegates to teamodal.MultiSelectModel[gompkg.RequireCheckResult].
type RequireCheckModal struct {
	isActive bool // tracks whether this modal is open (across multiselect lifecycle)
	results  []gompkg.RequireCheckResult

	// Single-item: ChoiceModel handles everything
	choiceModel teamodal.ChoiceModel

	// Multi-item: MultiSelectModel handles everything
	multiSelect teamodal.MultiSelectModel[gompkg.RequireCheckResult]

	// Dimensions
	screenWidth  int
	screenHeight int
}

// NewRequireCheckModal creates a new require check selection modal
func NewRequireCheckModal(_ GomionPalette) RequireCheckModal {
	ms := teamodal.NewMultiSelectModel[gompkg.RequireCheckResult](nil, &teamodal.MultiSelectModelArgs{
		Buttons: []teamodal.MultiSelectButton{
			{Label: "Update Selected", Hotkey: 'u', ID: requireCheckButtonUpdate},
			{Label: "Skip", Hotkey: 's', ID: requireCheckButtonSkip},
			{Label: "Cancel", Hotkey: 'c', ID: requireCheckButtonCancel},
		},
		AllChecked: true,
	})
	return RequireCheckModal{multiSelect: ms}
}

// isSingleItem returns true when there is exactly one result (simplified UI)
func (m RequireCheckModal) isSingleItem() bool {
	return len(m.results) == 1
}

// Open shows the modal with the list of stale requires to update
func (m RequireCheckModal) Open(results []gompkg.RequireCheckResult) RequireCheckModal {
	m.isActive = true
	m.results = results

	if m.isSingleItem() {
		m = m.openSingleItem()
	} else {
		m = m.openMultiItem()
	}
	return m
}

// openSingleItem configures the embedded ChoiceModel for a single stale require
func (m RequireCheckModal) openSingleItem() RequireCheckModal {
	r := m.results[0]

	// Build message body
	var msg strings.Builder
	msg.WriteString(fmt.Sprintf("In %s/go.mod:\n\n", r.ModulePath))
	msg.WriteString(fmt.Sprintf("%s  %s  →  %s", r.RequirePath, r.CurrentVersion, r.LatestVersion))

	if r.HasReplace && r.IsIntraRepo {
		msg.WriteString("\n\n[replace active]")
	}
	if r.NeedsReverify {
		msg.WriteString("\n\nNote: Updating will require re-verification")
	}

	m.choiceModel = teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
		ScreenWidth:  m.screenWidth,
		ScreenHeight: m.screenHeight,
		Title:        "Stale Require Version Detected",
		Message:      msg.String(),
		Options: []teamodal.ChoiceOption{
			{Label: "Update", Hotkey: 'u', ID: requireCheckOptionUpdate},
			{Label: "Skip", Hotkey: 's', ID: requireCheckOptionSkip},
			{Label: "Cancel", Hotkey: 'c', ID: requireCheckOptionCancel},
		},
		DefaultIndex: 0,
		Orientation:  teamodal.Horizontal,
	})
	m.choiceModel, _ = m.choiceModel.Open()
	return m
}

// openMultiItem sets up the MultiSelectModel for multiple stale requires
func (m RequireCheckModal) openMultiItem() RequireCheckModal {
	// Build footer note
	var footer string
	for _, r := range m.results {
		if r.NeedsReverify {
			footer = "Note: Updating will require re-verification"
			break
		}
	}

	m.multiSelect = m.multiSelect.
		WithTitle("Stale Require Versions Detected").
		WithFooter(footer).
		SetItems(m.results)
	m.multiSelect = m.multiSelect.SetSize(m.screenWidth, m.screenHeight)
	m.multiSelect, _ = m.multiSelect.Open()
	return m
}

// Close closes the modal
func (m RequireCheckModal) Close() RequireCheckModal {
	m.isActive = false
	if m.isSingleItem() {
		m.choiceModel, _ = m.choiceModel.Close()
	} else {
		m.multiSelect, _ = m.multiSelect.Close()
	}
	return m
}

// IsOpen returns whether the modal is open
func (m RequireCheckModal) IsOpen() bool {
	return m.isActive
}

// SetSize sets screen dimensions
func (m RequireCheckModal) SetSize(width, height int) RequireCheckModal {
	m.screenWidth = width
	m.screenHeight = height
	if m.isSingleItem() {
		m.choiceModel = m.choiceModel.SetSize(width, height)
	} else {
		m.multiSelect = m.multiSelect.SetSize(width, height)
	}
	return m
}

// Update handles key events
func (m RequireCheckModal) Update(msg tea.Msg) (RequireCheckModal, tea.Cmd) {
	var cmd tea.Cmd

	if !m.isActive {
		goto end
	}

	if m.isSingleItem() {
		m, cmd = m.updateSingleItem(msg)
		goto end
	}

	m, cmd = m.updateMultiItem(msg)

end:
	return m, cmd
}

// updateSingleItem delegates to the embedded ChoiceModel
func (m RequireCheckModal) updateSingleItem(msg tea.Msg) (RequireCheckModal, tea.Cmd) {
	var cmd tea.Cmd
	var result tea.Model

	result, cmd = m.choiceModel.Update(msg)
	m.choiceModel = result.(teamodal.ChoiceModel)

	return m, cmd
}

// updateMultiItem handles events for the multi-item path
func (m RequireCheckModal) updateMultiItem(msg tea.Msg) (RequireCheckModal, tea.Cmd) {
	var cmd tea.Cmd

	// Translate MultiSelect result messages into require-check-specific messages
	if acceptedMsg, ok := msg.(teamodal.MultiSelectButtonPressedMsg[gompkg.RequireCheckResult]); ok {
		m.isActive = false
		cmd = m.translateMultiAccepted(acceptedMsg)
		goto end
	}

	if _, ok := msg.(teamodal.MultiSelectCancelledMsg); ok {
		m.isActive = false
		cmd = func() tea.Msg {
			return requireCheckSelectedMsg{selected: nil, cancelled: true}
		}
		goto end
	}

	// Delegate to MultiSelectModel
	m.multiSelect, cmd = m.multiSelect.Update(msg)

end:
	return m, cmd
}

// translateMultiAccepted converts a MultiSelectButtonPressedMsg into a requireCheckSelectedMsg
func (m RequireCheckModal) translateMultiAccepted(msg teamodal.MultiSelectButtonPressedMsg[gompkg.RequireCheckResult]) tea.Cmd {
	switch msg.ButtonID {
	case requireCheckButtonUpdate:
		selected := msg.Selected
		var needsReverify bool
		for _, r := range selected {
			if r.NeedsReverify {
				needsReverify = true
				break
			}
		}
		return func() tea.Msg {
			return requireCheckSelectedMsg{
				selected:      selected,
				needsReverify: needsReverify,
			}
		}
	case requireCheckButtonSkip:
		return func() tea.Msg {
			return requireCheckSelectedMsg{selected: nil}
		}
	case requireCheckButtonCancel:
		return func() tea.Msg {
			return requireCheckSelectedMsg{selected: nil, cancelled: true}
		}
	default:
		return nil
	}
}

// View renders the modal
func (m RequireCheckModal) View() string {
	if !m.isActive {
		return ""
	}

	if m.isSingleItem() {
		return m.choiceModel.View().Content
	}
	return m.multiSelect.View().Content
}

// OverlayModal renders the modal centered over the background
func (m RequireCheckModal) OverlayModal(background string) string {
	if !m.isActive {
		return background
	}

	if m.isSingleItem() {
		return m.choiceModel.OverlayModal(background)
	}

	return m.multiSelect.OverlayModal(background)
}
