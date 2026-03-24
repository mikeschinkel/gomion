package gomtui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-tealeaves/teamodal"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// Button IDs for cascade modal
const (
	cascadeButtonUpdate = "update"
	cascadeButtonSkip   = "skip"
)

// CascadeModal shows a selection dialog for updating dependent modules after tag+push.
// Thin wrapper around teamodal.MultiSelectModel[gompkg.CascadeUpdate].
type CascadeModal struct {
	multiSelect teamodal.MultiSelectModel[gompkg.CascadeUpdate]
	isActive    bool // tracks whether this modal initiated the multiselect
}

// NewCascadeModal creates a new cascade selection modal
func NewCascadeModal(_ GomionPalette) CascadeModal {
	m := teamodal.NewMultiSelectModel[gompkg.CascadeUpdate](nil, &teamodal.MultiSelectModelArgs{
		Buttons: []teamodal.MultiSelectButton{
			{Label: "Update Selected", Hotkey: 'u', ID: cascadeButtonUpdate},
			{Label: "Skip", Hotkey: 's', ID: cascadeButtonSkip},
		},
		AllChecked: true,
	})
	return CascadeModal{multiSelect: m}
}

// Open shows the modal with the list of dependents to update
func (m CascadeModal) Open(updates []gompkg.CascadeUpdate) CascadeModal {
	var title string
	if len(updates) > 0 {
		title = fmt.Sprintf("Update dependents to %s@%s?",
			updates[0].TargetPath, updates[0].NewVersion)
	} else {
		title = "Update Dependents?"
	}

	m.multiSelect = m.multiSelect.
		WithTitle(title).
		SetItems(updates)
	m.multiSelect, _ = m.multiSelect.Open()
	m.isActive = true
	return m
}

// Close closes the modal
func (m CascadeModal) Close() CascadeModal {
	m.multiSelect, _ = m.multiSelect.Close()
	m.isActive = false
	return m
}

// IsOpen returns whether the modal is open
func (m CascadeModal) IsOpen() bool {
	return m.isActive
}

// SetSize sets screen dimensions
func (m CascadeModal) SetSize(width, height int) CascadeModal {
	m.multiSelect = m.multiSelect.SetSize(width, height)
	return m
}

// Update handles key events, translating MultiSelect messages into cascade messages
func (m CascadeModal) Update(msg tea.Msg) (CascadeModal, tea.Cmd) {
	var cmd tea.Cmd

	// Translate MultiSelect result messages into cascade-specific messages
	if acceptedMsg, ok := msg.(teamodal.MultiSelectButtonPressedMsg[gompkg.CascadeUpdate]); ok {
		m.isActive = false
		cmd = m.translateAccepted(acceptedMsg)
		goto end
	}

	if _, ok := msg.(teamodal.MultiSelectCancelledMsg); ok {
		m.isActive = false
		cmd = func() tea.Msg {
			return cascadeSelectedMsg{selected: nil}
		}
		goto end
	}

	// Delegate to MultiSelectModel
	m.multiSelect, cmd = m.multiSelect.Update(msg)

end:
	return m, cmd
}

// translateAccepted converts a MultiSelectButtonPressedMsg into a cascadeSelectedMsg
func (m CascadeModal) translateAccepted(msg teamodal.MultiSelectButtonPressedMsg[gompkg.CascadeUpdate]) tea.Cmd {
	switch msg.ButtonID {
	case cascadeButtonUpdate:
		selected := msg.Selected
		return func() tea.Msg {
			return cascadeSelectedMsg{selected: selected}
		}
	case cascadeButtonSkip:
		return func() tea.Msg {
			return cascadeSelectedMsg{selected: nil}
		}
	default:
		return nil
	}
}

// View renders the modal
func (m CascadeModal) View() string {
	return m.multiSelect.View().Content
}

// OverlayModal renders the modal centered over the background
func (m CascadeModal) OverlayModal(background string) string {
	return m.multiSelect.OverlayModal(background)
}
