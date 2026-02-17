package gomtui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/gomion/gommod/bubblemodal"
	"github.com/mikeschinkel/gomion/gommod/bubbleutils"
)

// RecommendedGroup represents a suggested commit group for display
type RecommendedGroup struct {
	Name      string // Commit message theme
	FileCount int    // Number of files in this group
}

// RecommendationData holds the data for the recommendation modal
type RecommendationData struct {
	IsOneCommit bool               // True if AI recommends a single commit
	Groups      []RecommendedGroup // Suggested commit groups
	TotalFiles  int                // Number of files analyzed
	TotalLines  int                // Number of changed lines analyzed
}

// RecommendationModelArgs provides optional configuration for RecommendationModel
type RecommendationModelArgs struct {
	ScreenWidth            int
	ScreenHeight           int
	Title                  string
	HasExistingAssignments bool // Whether to show "Save current assignments" checkbox
}

// RecommendationKeyMap defines the key bindings for the recommendation modal
type RecommendationKeyMap struct {
	Accept      key.Binding
	Reject      key.Binding
	Cancel      key.Binding
	ToggleCheck key.Binding
	NextFocus   key.Binding
	PrevFocus   key.Binding
	SelectLeft  key.Binding
	SelectRight key.Binding
	ScrollUp    key.Binding
	ScrollDown  key.Binding
	Regenerate  key.Binding
}

// DefaultRecommendationKeyMap returns the default key bindings
func DefaultRecommendationKeyMap() RecommendationKeyMap {
	return RecommendationKeyMap{
		Accept: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "accept"),
		),
		Reject: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "reject"),
		),
		Cancel: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "cancel"),
		),
		ToggleCheck: key.NewBinding(
			key.WithKeys(" "),
			key.WithHelp("space", "toggle checkbox"),
		),
		NextFocus: key.NewBinding(
			key.WithKeys("tab", "down"),
			key.WithHelp("tab", "next"),
		),
		PrevFocus: key.NewBinding(
			key.WithKeys("shift+tab", "up"),
			key.WithHelp("shift+tab", "previous"),
		),
		SelectLeft: key.NewBinding(
			key.WithKeys("left"),
			key.WithHelp("←", "select Accept"),
		),
		SelectRight: key.NewBinding(
			key.WithKeys("right"),
			key.WithHelp("→", "select Reject"),
		),
		ScrollUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "scroll up"),
		),
		ScrollDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "scroll down"),
		),
		Regenerate: key.NewBinding(
			key.WithKeys("g"),
			key.WithHelp("g", "regenerate"),
		),
	}
}

// FocusElement represents which element has focus in the modal
type FocusElement int

const (
	FocusCheckbox FocusElement = iota
	FocusAccept
	FocusReject
	FocusRegenerate
)

// RecommendationModel is a Bubble Tea model for displaying AI commit recommendations
type RecommendationModel struct {
	Keys RecommendationKeyMap

	// Content
	title string
	data  *RecommendationData

	// State
	isOpen                 bool
	isPreparing            bool         // True when showing "Preparing..." dialog
	saveCheckbox           bool         // Current checkbox state
	hasExistingAssignments bool         // Whether checkbox should be shown
	focusedElement         FocusElement // Which element has focus
	showRegenerate         bool         // True when showing a cached recommendation (enables regenerate button)

	// Dimensions
	screenWidth  int
	screenHeight int
	width        int
	height       int
	lastRow      int
	lastCol      int

	// Styles
	borderStyle        lipgloss.Style
	titleStyle         lipgloss.Style
	summaryStyle       lipgloss.Style
	groupStyle         lipgloss.Style
	checkboxStyle      lipgloss.Style
	buttonStyle        lipgloss.Style
	focusedButtonStyle lipgloss.Style
}

// NewRecommendationModel creates a new recommendation modal
func NewRecommendationModel(data *RecommendationData, args *RecommendationModelArgs) (m RecommendationModel) {
	if args == nil {
		args = &RecommendationModelArgs{}
	}

	if args.Title == "" {
		panic("gomtui.NewRecommendationModel: Title is required in RecommendationModelArgs")
	}

	m = RecommendationModel{
		Keys:                   DefaultRecommendationKeyMap(),
		title:                  args.Title,
		data:                   data,
		isOpen:                 false,
		saveCheckbox:           false,
		hasExistingAssignments: args.HasExistingAssignments,
		focusedElement:         FocusAccept, // Default focus on Accept button
		screenWidth:            args.ScreenWidth,
		screenHeight:           args.ScreenHeight,
		borderStyle:            bubblemodal.DefaultBorderStyle(),
		titleStyle:             bubblemodal.DefaultTitleStyle(),
		summaryStyle:           bubblemodal.DefaultMessageStyle(),
		groupStyle:             bubblemodal.DefaultMessageStyle(),
		checkboxStyle:          bubblemodal.DefaultMessageStyle(),
		buttonStyle:            bubblemodal.DefaultButtonStyle(),
		focusedButtonStyle:     bubblemodal.DefaultFocusedButtonStyle(),
	}

	// If there are existing assignments, focus on checkbox first
	if args.HasExistingAssignments {
		m.focusedElement = FocusCheckbox
	}

	return m
}

// Init implements tea.Model
func (m RecommendationModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (m RecommendationModel) Update(msg tea.Msg) (RecommendationModel, tea.Cmd) {
	var cmd tea.Cmd
	var keyMsg tea.KeyMsg
	var ok bool
	var sizeMsg tea.WindowSizeMsg

	if !m.isOpen {
		goto end
	}

	keyMsg, ok = msg.(tea.KeyMsg)
	if ok {
		// Handle preparing state - only Esc is allowed
		if m.isPreparing {
			if key.Matches(keyMsg, m.Keys.Cancel) {
				m.isOpen = false
				m.isPreparing = false
				cmd = func() tea.Msg { return RecommendationCancelledMsg{} }
			}
			// Ignore all other keys during preparing
			goto end
		}

		// Normal recommendation modal handling
		switch {
		case key.Matches(keyMsg, m.Keys.Cancel):
			m.isOpen = false
			cmd = func() tea.Msg { return RecommendationCancelledMsg{} }
			goto end

		case key.Matches(keyMsg, m.Keys.Accept):
			// Accept the recommendation
			if m.focusedElement == FocusAccept || m.focusedElement == FocusCheckbox {
				m.isOpen = false
				cmd = func() tea.Msg {
					return RecommendationAcceptedMsg{
						SaveFirst: m.saveCheckbox,
					}
				}
				goto end
			}
			// If focused on Reject, enter triggers reject
			if m.focusedElement == FocusReject {
				m.isOpen = false
				cmd = func() tea.Msg {
					return RecommendationRejectedMsg{
						WasMultiple: !m.data.IsOneCommit,
					}
				}
				goto end
			}
			// If focused on Regenerate, enter triggers regenerate
			if m.focusedElement == FocusRegenerate && m.showRegenerate {
				m.isOpen = false
				cmd = func() tea.Msg { return RecommendationRegenerateMsg{} }
				goto end
			}

		case key.Matches(keyMsg, m.Keys.Reject):
			// Direct reject with 'r' key
			m.isOpen = false
			cmd = func() tea.Msg {
				return RecommendationRejectedMsg{
					WasMultiple: !m.data.IsOneCommit,
				}
			}
			goto end

		case key.Matches(keyMsg, m.Keys.Regenerate):
			// Direct regenerate with 'g' key (only available when cached)
			if m.showRegenerate {
				m.isOpen = false
				cmd = func() tea.Msg { return RecommendationRegenerateMsg{} }
				goto end
			}

		case key.Matches(keyMsg, m.Keys.ToggleCheck):
			if m.focusedElement == FocusCheckbox && m.hasExistingAssignments {
				m.saveCheckbox = !m.saveCheckbox
			} else if m.focusedElement == FocusAccept {
				// Space on Accept button triggers accept
				m.isOpen = false
				cmd = func() tea.Msg {
					return RecommendationAcceptedMsg{
						SaveFirst: m.saveCheckbox,
					}
				}
				goto end
			} else if m.focusedElement == FocusReject {
				// Space on Reject button triggers reject
				m.isOpen = false
				cmd = func() tea.Msg {
					return RecommendationRejectedMsg{
						WasMultiple: !m.data.IsOneCommit,
					}
				}
				goto end
			} else if m.focusedElement == FocusRegenerate && m.showRegenerate {
				// Space on Regenerate button triggers regenerate
				m.isOpen = false
				cmd = func() tea.Msg { return RecommendationRegenerateMsg{} }
				goto end
			}
			cmd = func() tea.Msg { return nil }
			goto end

		case key.Matches(keyMsg, m.Keys.NextFocus):
			m = m.nextFocus()
			cmd = func() tea.Msg { return nil }
			goto end

		case key.Matches(keyMsg, m.Keys.PrevFocus):
			m = m.prevFocus()
			cmd = func() tea.Msg { return nil }
			goto end

		case key.Matches(keyMsg, m.Keys.SelectLeft):
			// If on buttons, move left
			switch m.focusedElement {
			case FocusReject:
				m.focusedElement = FocusAccept
			case FocusRegenerate:
				m.focusedElement = FocusReject
			}
			cmd = func() tea.Msg { return nil }
			goto end

		case key.Matches(keyMsg, m.Keys.SelectRight):
			// If on buttons, move right
			switch m.focusedElement {
			case FocusAccept:
				m.focusedElement = FocusReject
			case FocusReject:
				if m.showRegenerate {
					m.focusedElement = FocusRegenerate
				}
			}
			cmd = func() tea.Msg { return nil }
			goto end
		}
	}

	sizeMsg, ok = msg.(tea.WindowSizeMsg)
	if ok {
		m.screenWidth = sizeMsg.Width
		m.screenHeight = sizeMsg.Height
		cmd = func() tea.Msg { return nil }
		goto end
	}

end:
	return m, cmd
}

// nextFocus moves focus to the next element
func (m RecommendationModel) nextFocus() RecommendationModel {
	switch m.focusedElement {
	case FocusCheckbox:
		m.focusedElement = FocusAccept
	case FocusAccept:
		m.focusedElement = FocusReject
	case FocusReject:
		if m.showRegenerate {
			m.focusedElement = FocusRegenerate
		} else if m.hasExistingAssignments {
			m.focusedElement = FocusCheckbox
		} else {
			m.focusedElement = FocusAccept
		}
	case FocusRegenerate:
		if m.hasExistingAssignments {
			m.focusedElement = FocusCheckbox
		} else {
			m.focusedElement = FocusAccept
		}
	}
	return m
}

// prevFocus moves focus to the previous element
func (m RecommendationModel) prevFocus() RecommendationModel {
	switch m.focusedElement {
	case FocusCheckbox:
		if m.showRegenerate {
			m.focusedElement = FocusRegenerate
		} else {
			m.focusedElement = FocusReject
		}
	case FocusAccept:
		if m.hasExistingAssignments {
			m.focusedElement = FocusCheckbox
		} else if m.showRegenerate {
			m.focusedElement = FocusRegenerate
		} else {
			m.focusedElement = FocusReject
		}
	case FocusReject:
		m.focusedElement = FocusAccept
	case FocusRegenerate:
		m.focusedElement = FocusReject
	}
	return m
}

// View implements tea.Model
func (m RecommendationModel) View() (view string) {
	if !m.isOpen {
		goto end
	}

	view = m.renderModal()

end:
	return view
}

// Open opens the modal and returns updated model
func (m RecommendationModel) Open() RecommendationModel {
	m.isOpen = true

	// Reset checkbox state when opening
	m.saveCheckbox = false

	// Set default focus
	if m.hasExistingAssignments {
		m.focusedElement = FocusCheckbox
	} else {
		m.focusedElement = FocusAccept
	}

	// Pre-calculate modal dimensions and position
	modalView := m.renderModal()

	// Use helper to measure and center the modal
	m.width, m.height, m.lastRow, m.lastCol = bubbleutils.CenterModal(modalView, m.screenWidth, m.screenHeight)

	return m
}

// PreparingOpen opens the modal in "Preparing..." state
func (m RecommendationModel) PreparingOpen() RecommendationModel {
	m.isOpen = true
	m.isPreparing = true
	m.data = nil // Clear any previous data

	// Pre-calculate modal dimensions and position for preparing view
	modalView := m.renderModal()

	// Use helper to measure and center the modal
	m.width, m.height, m.lastRow, m.lastCol = bubbleutils.CenterModal(modalView, m.screenWidth, m.screenHeight)

	return m
}

// Close closes the modal and returns updated model
func (m RecommendationModel) Close() RecommendationModel {
	m.isOpen = false
	m.isPreparing = false
	return m
}

// IsOpen returns whether the modal is currently open
func (m RecommendationModel) IsOpen() bool {
	return m.isOpen
}

// SetSize sets screen dimensions
func (m RecommendationModel) SetSize(width, height int) RecommendationModel {
	m.screenWidth = width
	m.screenHeight = height
	return m
}

// SetData updates the recommendation data
// If the modal was in preparing state, this transitions it to the full view
func (m RecommendationModel) SetData(data *RecommendationData) RecommendationModel {
	m.data = data

	// Transition from preparing to full view
	if m.isPreparing && data != nil {
		m.isPreparing = false

		// Reset checkbox state
		m.saveCheckbox = false

		// Set default focus
		if m.hasExistingAssignments {
			m.focusedElement = FocusCheckbox
		} else {
			m.focusedElement = FocusAccept
		}

		// Recalculate modal dimensions for the full content
		modalView := m.renderModal()

		// Use helper to measure and center the modal
		m.width, m.height, m.lastRow, m.lastCol = bubbleutils.CenterModal(modalView, m.screenWidth, m.screenHeight)
	}

	return m
}

// SetHasExistingAssignments sets whether the checkbox should be shown
func (m RecommendationModel) SetHasExistingAssignments(has bool) RecommendationModel {
	m.hasExistingAssignments = has
	return m
}

// SetShowRegenerate sets whether this is a cached recommendation (enables regenerate button)
func (m RecommendationModel) SetShowRegenerate(cached bool) RecommendationModel {
	m.showRegenerate = cached
	return m
}

// OverlayModal renders the modal centered over the background view
func (m RecommendationModel) OverlayModal(background string) (view string) {
	var modalView string
	var row, col int

	if !m.isOpen {
		view = background
		goto end
	}

	modalView = m.View()
	row = m.lastRow
	col = m.lastCol

	view = bubblemodal.OverlayModal(background, modalView, row, col)

end:
	return view
}

// renderModal creates the modal box view
func (m RecommendationModel) renderModal() (view string) {
	var content strings.Builder
	var titleLine string
	var summaryLine string
	var recommendLine string
	var groupsContent string
	var checkboxLine string
	var buttonLine string
	var maxWidth int
	var minButtonWidth int
	var contentLines []string

	// Handle preparing state
	if m.isPreparing {
		view = m.renderPreparingModal()
		goto end
	}

	if m.data == nil {
		view = "No recommendation data"
		goto end
	}

	// Build content lines first to calculate max width
	contentLines = m.buildContentLines()

	// Calculate max width from all content
	maxWidth = len([]rune(m.title))
	for _, line := range contentLines {
		lineWidth := ansi.StringWidth(line)
		if lineWidth > maxWidth {
			maxWidth = lineWidth
		}
	}

	// Ensure minimum width for buttons
	minButtonWidth = 50
	if maxWidth < minButtonWidth {
		maxWidth = minButtonWidth
	}

	// Add padding
	maxWidth += 4

	// Title
	titleLine = bubbleutils.RenderCenteredLine(m.title, m.titleStyle, maxWidth)
	content.WriteString(titleLine)
	content.WriteString("\n\n")

	// Summary line: "Based on analyzing X files with Y changed lines:"
	summaryLine = fmt.Sprintf("Based on analyzing %d files with %d changed lines:",
		m.data.TotalFiles, m.data.TotalLines)
	summaryLine = bubbleutils.RenderCenteredLine(summaryLine, m.summaryStyle, maxWidth)
	content.WriteString(summaryLine)
	content.WriteString("\n\n")

	// Recommendation line
	if m.data.IsOneCommit {
		recommendLine = bubbleutils.RenderCenteredLine("I recommend ONE commit:", m.summaryStyle.Bold(true), maxWidth)
	} else {
		recommendLine = bubbleutils.RenderCenteredLine(
			fmt.Sprintf("I recommend %d commits:", len(m.data.Groups)),
			m.summaryStyle.Bold(true), maxWidth)
	}
	content.WriteString(recommendLine)
	content.WriteString("\n\n")

	// Groups
	groupsContent = m.renderGroups(maxWidth)
	content.WriteString(groupsContent)
	content.WriteString("\n\n")

	// Checkbox (only if there are existing assignments)
	if m.hasExistingAssignments {
		checkboxLine = bubbleutils.RenderCenteredLine(m.renderCheckbox(), lipgloss.NewStyle(), maxWidth)
		content.WriteString(checkboxLine)
		content.WriteString("\n\n")
	}

	// Buttons (already styled by renderButtons, just align)
	buttonLine = bubbleutils.RenderCenteredLine(m.renderButtons(), lipgloss.NewStyle(), maxWidth)
	content.WriteString(buttonLine)

	// Apply border
	view = bubbleutils.ApplyBoxBorder(m.borderStyle, content.String())

end:
	return view
}

// renderPreparingModal renders the "Preparing..." state modal
func (m RecommendationModel) renderPreparingModal() string {
	var content strings.Builder
	var titleLine string
	var helpLine string
	var maxWidth int
	var keyStyle lipgloss.Style
	var helpStyle lipgloss.Style

	// Fixed width for preparing modal
	maxWidth = 50

	// Single-line title with "Preparing..." prefix - centered
	titleLine = bubbleutils.RenderCenteredLine("Generating "+m.title+"...", m.titleStyle, maxWidth)
	content.WriteString(titleLine)
	content.WriteString("\n\n")

	// Help text with highlighted "[esc]" key
	// Use white for readable "Press" and "to cancel" text
	keyStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(CyanColor)).
		Bold(true)
	helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))

	helpLine = helpStyle.Render("Press ") + keyStyle.Render("[esc]") + helpStyle.Render(" to cancel")
	helpLine = bubbleutils.RenderCenteredLine(helpLine, lipgloss.NewStyle(), maxWidth)
	content.WriteString(helpLine)

	// Apply border
	return bubbleutils.ApplyBoxBorder(m.borderStyle, content.String())
}

// buildContentLines builds the content lines for width calculation
func (m RecommendationModel) buildContentLines() []string {
	var lines []string

	if m.data == nil {
		return lines
	}

	// Summary
	lines = append(lines, fmt.Sprintf("Based on analyzing %d files with %d changed lines:",
		m.data.TotalFiles, m.data.TotalLines))

	// Recommendation
	if m.data.IsOneCommit {
		lines = append(lines, "I recommend ONE commit:")
	} else {
		lines = append(lines, fmt.Sprintf("I recommend %d commits:", len(m.data.Groups)))
	}

	// Groups (estimate width - actual rendering handles alignment)
	for i, group := range m.data.Groups {
		var line string
		var fileSuffix string
		if group.FileCount == 1 {
			fileSuffix = "(1 file)"
		} else {
			fileSuffix = fmt.Sprintf("(%d files)", group.FileCount)
		}
		if m.data.IsOneCommit {
			line = fmt.Sprintf("• %s %s", group.Name, fileSuffix)
		} else {
			line = fmt.Sprintf("%d. %s %s", i+1, group.Name, fileSuffix)
		}
		lines = append(lines, line)
	}

	// Checkbox
	if m.hasExistingAssignments {
		lines = append(lines, "[ ] Save current assignments as new batch")
	}

	// Buttons (include regenerate if cached)
	if m.showRegenerate {
		lines = append(lines, "[ Accept ]    [ Reject ]    [ reGenerate ]")
	} else {
		lines = append(lines, "[ Accept ]    [ Reject ]")
	}

	return lines
}

// renderGroups renders the commit group list
// Lines are left-aligned within a centered bounding box
// File counts are right-aligned so closing parens line up
func (m RecommendationModel) renderGroups(maxWidth int) string {
	var sb strings.Builder
	var prefixes []string
	var suffixes []string
	var maxPrefixWidth int
	var maxSuffixWidth int
	var prefix string
	var suffix string
	var prefixWidth int
	var suffixWidth int
	var padding int
	var line string
	var blockWidth int
	var i int
	var group RecommendedGroup
	var block string

	// Build prefixes and suffixes separately
	for i, group = range m.data.Groups {
		// Prefix: "N. Theme Name" (no quotes)
		if m.data.IsOneCommit {
			prefix = fmt.Sprintf("• %s", group.Name)
		} else {
			prefix = fmt.Sprintf("%d. %s", i+1, group.Name)
		}
		prefixes = append(prefixes, prefix)

		prefixWidth = ansi.StringWidth(prefix)
		if prefixWidth > maxPrefixWidth {
			maxPrefixWidth = prefixWidth
		}

		// Suffix: "(N file)" or "(N files)"
		if group.FileCount == 1 {
			suffix = "(1 file)"
		} else {
			suffix = fmt.Sprintf("(%d files)", group.FileCount)
		}
		suffixes = append(suffixes, suffix)

		suffixWidth = ansi.StringWidth(suffix)
		if suffixWidth > maxSuffixWidth {
			maxSuffixWidth = suffixWidth
		}
	}

	// Total block width: maxPrefix + 1 space + maxSuffix
	blockWidth = maxPrefixWidth + 1 + maxSuffixWidth

	// Build lines with right-aligned suffixes
	for i = range m.data.Groups {
		prefix = prefixes[i]
		suffix = suffixes[i]
		prefixWidth = ansi.StringWidth(prefix)
		suffixWidth = ansi.StringWidth(suffix)

		// Calculate padding to right-align suffix
		// Total line width should be blockWidth
		// prefix + padding + suffix = blockWidth
		padding = blockWidth - prefixWidth - suffixWidth

		line = prefix + strings.Repeat(" ", padding) + suffix
		line = m.groupStyle.Render(line)

		if i > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(line)
	}

	// Center the entire block within maxWidth
	block = sb.String()
	block = lipgloss.NewStyle().
		Width(maxWidth).
		AlignHorizontal(lipgloss.Center).
		Render(block)

	return block
}

// renderCheckbox renders the save checkbox
func (m RecommendationModel) renderCheckbox() string {
	var checkbox string
	var label string
	var style lipgloss.Style

	if m.saveCheckbox {
		checkbox = "[✓]"
	} else {
		checkbox = "[ ]"
	}

	label = " Save current assignments as new batch"

	// Highlight if focused
	if m.focusedElement == FocusCheckbox {
		style = lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230"))
	} else {
		style = m.checkboxStyle
	}

	return style.Render(checkbox + label)
}

// renderButtons renders the Accept, Reject, and optionally Regenerate buttons
func (m RecommendationModel) renderButtons() string {
	var acceptBtn string
	var rejectBtn string
	var regenBtn string
	var result string

	// Accept button
	if m.focusedElement == FocusAccept {
		acceptBtn = m.focusedButtonStyle.Render("[ Accept ]")
	} else {
		acceptBtn = m.buttonStyle.Render("[ Accept ]")
	}

	// Reject button
	if m.focusedElement == FocusReject {
		rejectBtn = m.focusedButtonStyle.Render("[ Reject ]")
	} else {
		rejectBtn = m.buttonStyle.Render("[ Reject ]")
	}

	result = acceptBtn + "    " + rejectBtn

	// Regenerate button (only shown when cached)
	if m.showRegenerate {
		if m.focusedElement == FocusRegenerate {
			regenBtn = m.focusedButtonStyle.Render("[ reGenerate ]")
		} else {
			regenBtn = m.buttonStyle.Render("[ reGenerate ]")
		}
		result = result + "    " + regenBtn
	}

	return result
}

// =============================================================================
// Style Withers
// =============================================================================

// WithBorderStyle returns a copy with the specified border style
func (m RecommendationModel) WithBorderStyle(style lipgloss.Style) RecommendationModel {
	m.borderStyle = style
	return m
}

// WithTitleStyle returns a copy with the specified title style
func (m RecommendationModel) WithTitleStyle(style lipgloss.Style) RecommendationModel {
	m.titleStyle = style
	return m
}

// =============================================================================
// Getters
// =============================================================================

// Data returns the recommendation data
func (m RecommendationModel) Data() *RecommendationData {
	return m.data
}

// SaveCheckboxChecked returns whether the save checkbox is checked
func (m RecommendationModel) SaveCheckboxChecked() bool {
	return m.saveCheckbox
}

// =============================================================================
// Helper Functions
// =============================================================================

// FormatFilesPlural returns "file" or "files" based on count
func FormatFilesPlural(count int) string {
	if count == 1 {
		return "file"
	}
	return "files"
}

// FormatLinesPlural returns "line" or "lines" based on count
func FormatLinesPlural(count int) string {
	if count == 1 {
		return "line"
	}
	return "lines"
}

// FormatCommitPlural returns "commit" or "commits" based on count
func FormatCommitPlural(count int) string {
	if count == 1 {
		return "commit"
	}
	return "commits"
}

// FormatNumber formats a number with commas for thousands
func FormatNumber(n int) string {
	return strconv.Itoa(n)
}
