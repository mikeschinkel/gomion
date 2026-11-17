package gomtui

import (
	"fmt"
	"log/slog"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/go-tealeaves/teafields"
	"github.com/mikeschinkel/go-tealeaves/teastatus"
	"github.com/mikeschinkel/go-tealeaves/teatext"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// CommitMessageEditorMode indicates the current mode of the editor
type CommitMessageEditorMode int

const (
	EditorModeReadOnly CommitMessageEditorMode = iota
	EditorModeEditType
	EditorModeEditSubject
	EditorModeEditBody
)

// String returns the string representation of CommitMessageEditorMode
func (m CommitMessageEditorMode) String() string {
	switch m {
	case EditorModeReadOnly:
		return "read-only"
	case EditorModeEditType:
		return "edit-type"
	case EditorModeEditSubject:
		return "edit-subject"
	case EditorModeEditBody:
		return "edit-body"
	default:
		return "unknown"
	}
}

// typeDropdownWidth is the fixed width of the type section in the subject box.
// "refactor" = 8 chars + " ▼ " (3 chars) + 2 padding = 13 inner + 1 border = 14 total
const typeDropdownWidth = 14

// Commit message recommended lengths and editor box widths
const (
	subjectRecommendedLen = 50
	subjectBoxWidth       = 60
	bodyRecommendedLen    = 72
	bodyBoxWidth          = 80
)

// editorState stores per-group editor state (selection, cursor position, unsaved edits)
type editorState struct {
	selection      teatext.Selection
	subjectCursor  int
	bodyCursorRow  int
	bodyCursorCol  int
	unsavedSubject string
	unsavedBody    string
	hasUnsaved     bool
	selectedType   string // conventional commit type ("feat", "fix", etc., "" = unset)
}

// CommitMessageEditor provides inline editing of commit messages
// with mode-based editing (read-only preview vs edit mode)
type CommitMessageEditor struct {
	Keys   CommitMessageEditorKeyMap
	Logger *slog.Logger

	// Theming
	palette GomionPalette
	theme   teautils.Theme

	// Text inputs for editing (both use teatext for clipboard support)
	titleInput teatext.TextSnipModel // Single-line mode (subject text)
	bodyInput  teatext.TextSnipModel // Multi-line mode

	// Conventional commit type dropdown
	typeDropdown     teafields.DropdownModel
	selectedType     string // "" = unset, "none" = explicit none, "feat"/"fix"/etc.
	typeDropdownOpen bool

	// State
	mode        CommitMessageEditorMode
	candidates  *gompkg.MessageCandidateSet
	groupID     int    // CommitGroup ID this editor is for
	groupName   string // CommitGroup name for display
	hasOverlong bool   // true when any line exceeds recommended length

	// Per-group editor state (selection, cursor, unsaved edits)
	groupStates map[int]*editorState

	// Original values for save comparison
	originalSubject string
	originalBody    string

	// Loading state
	isGenerating bool // true when AI message generation is in progress

	// Dimensions
	width  int
	height int
}

// NewCommitMessageEditor creates a new commit message editor
func NewCommitMessageEditor(logger *slog.Logger, palette GomionPalette, theme teautils.Theme) CommitMessageEditor {
	// Initialize title input (single-line with selection/clipboard support)
	titleInput := teatext.NewTextSnipModel(&teatext.TextSnipModelArgs{SingleLine: true})
	titleInput.Placeholder = "Enter commit subject (50 chars recommended)"
	titleInput.CharLimit = 0 // No hard limit; overlong lines get red styling
	titleInput.SetWidth(subjectBoxWidth)
	titleInput.ShowLineNumbers = false
	titleInput.Prompt = "" // Remove the default "> " prompt (vertical bar)
	titleStyles := titleInput.Styles()
	titleStyles.Focused.CursorLine = lipgloss.NewStyle()
	titleStyles.Blurred.CursorLine = lipgloss.NewStyle()
	titleInput.SetStyles(titleStyles)
	titleInput = titleInput.SetLogger(logger)

	// Initialize body textarea (multi-line) with selection support
	bodyInput := teatext.NewTextSnipModel(nil)
	bodyInput.Placeholder = "Enter commit body (optional, wrap at 72 chars)"
	bodyInput.CharLimit = 0 // No limit on body
	bodyInput.SetWidth(bodyBoxWidth)
	bodyInput.ShowLineNumbers = false
	bodyInput.Prompt = "" // Remove the default "> " prompt (vertical bar)
	bodyStyles := bodyInput.Styles()
	bodyStyles.Focused.CursorLine = lipgloss.NewStyle()
	bodyStyles.Blurred.CursorLine = lipgloss.NewStyle()
	bodyInput.SetStyles(bodyStyles)
	// Set logger for debugging clipboard operations
	bodyInput = bodyInput.SetLogger(logger)

	// Initialize type dropdown with conventional commit types
	typeOptions := teafields.ToOptions(gitutils.ConventionalCommitTypeNames())
	typeDropdown := teafields.NewDropdownModel(typeOptions, &teafields.DropdownModelArgs{FieldRow: 0, FieldCol: 0})

	return CommitMessageEditor{
		Keys:         DefaultCommitMessageEditorKeyMap(),
		Logger:       logger,
		palette:      palette,
		theme:        theme,
		titleInput:   titleInput.WithTheme(theme),
		bodyInput:    bodyInput.WithTheme(theme),
		typeDropdown: typeDropdown.WithTheme(theme),
		mode:         EditorModeReadOnly,
		groupStates:  make(map[int]*editorState),
	}
}

// Init implements tea.Model
func (m CommitMessageEditor) Init() tea.Cmd {
	return nil
}

// Update handles messages when the editor is active
func (m CommitMessageEditor) Update(msg tea.Msg) (CommitMessageEditor, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd
	var ddModel tea.Model

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch m.mode {
		case EditorModeReadOnly:
			// In read-only mode, only handle mode-specific keys
			switch {
			case key.Matches(msg, m.Keys.Edit):
				// Enter edit mode
				m, cmd = m.enterEditMode()
				return m, cmd

			case key.Matches(msg, m.Keys.Messages):
				// Request message selector to be opened
				cmd = func() tea.Msg { return OpenMessageSelectorMsg{} }
				return m, cmd

			case key.Matches(msg, m.Keys.Commit):
				// Request commit execution (only if message exists)
				if m.hasMessage() {
					cmd = func() tea.Msg { return ExecuteCommitMsg{GroupID: m.groupID} }
					return m, cmd
				}
			}

		case EditorModeEditType:
			if m.typeDropdownOpen {
				// Dropdown is open — delegate all keys to dropdown
				ddModel, cmd = m.typeDropdown.Update(msg)
				m.typeDropdown = ddModel.(teafields.DropdownModel)
				cmds = append(cmds, cmd)
			} else {
				// Dropdown is closed — handle type mode keys
				switch {
				case key.Matches(msg, m.Keys.Cancel):
					m = m.cancelEdit()
					return m, nil

				case key.Matches(msg, m.Keys.Save):
					m, cmd = m.saveEdit()
					return m, cmd

				case key.Matches(msg, m.Keys.NextField):
					m, cmd = m.nextField()
					return m, cmd

				case key.Matches(msg, m.Keys.PrevField):
					m, cmd = m.prevField()
					return m, cmd

				default:
					// Enter/Space/Down/Up opens dropdown
					k := msg.String()
					if k == "enter" || k == " " || k == "down" || k == "up" {
						m.typeDropdown, cmd = m.typeDropdown.Open()
						m.typeDropdownOpen = true
						cmds = append(cmds, cmd)
					}
				}
			}

		case EditorModeEditSubject, EditorModeEditBody:
			// In edit mode, handle edit-specific keys first
			switch {
			case key.Matches(msg, m.Keys.Cancel):
				// Cancel edit and restore original
				m = m.cancelEdit()
				return m, nil

			case key.Matches(msg, m.Keys.Save):
				// Save changes
				m, cmd = m.saveEdit()
				return m, cmd

			case key.Matches(msg, m.Keys.Clear):
				// Clear both fields
				m.titleInput.SetValue("")
				m.bodyInput.SetValue("")
				m.selectedType = ""
				m = m.updateLineStyling()
				return m, nil

			case key.Matches(msg, m.Keys.NextField):
				// Move to next field
				m, cmd = m.nextField()
				return m, cmd

			case key.Matches(msg, m.Keys.PrevField):
				// Move to previous field
				m, cmd = m.prevField()
				return m, cmd

			default:
				// Pass other keys to the active textarea
				if m.mode == EditorModeEditSubject {
					m.titleInput, cmd = m.titleInput.Update(msg)
					cmds = append(cmds, cmd)
				} else {
					m.bodyInput, cmd = m.bodyInput.Update(msg)
					cmds = append(cmds, cmd)
				}
			}
		}

	case teafields.OptionSelectedMsg:
		// Type was selected from dropdown
		m.selectedType = msg.Text
		m.typeDropdownOpen = false
		m.typeDropdown, _ = m.typeDropdown.Close()
		m = m.updateLineStyling()
		return m, nil

	case teafields.DropdownCancelledMsg:
		// Dropdown was cancelled — close but stay in type mode
		m.typeDropdownOpen = false
		m.typeDropdown, _ = m.typeDropdown.Close()
		return m, nil

	case setCursorPositionMsg:
		// Set cursor positions after Focus() has completed
		m.titleInput.SetCursorColumn(msg.titlePos)
		if msg.restoreState {
			// Restore body cursor to saved position
			// First go to start of document (row 0, col 0)
			m.bodyInput.SetCursorColumn(0)
			for m.bodyInput.Line() > 0 {
				m.bodyInput.CursorUp()
			}
			// Then navigate to target row
			for i := 0; i < msg.bodyRow; i++ {
				m.bodyInput.CursorDown()
			}
			m.bodyInput.SetCursorColumn(msg.bodyCol)
		} else {
			// Fresh edit - cursor at start (row 0, col 0)
			// First move cursor up until we're at row 0
			for m.bodyInput.Line() > 0 {
				m.bodyInput.CursorUp()
			}
			// Then set column to 0
			m.bodyInput.SetCursorColumn(0)
		}
		m.Logger.Debug("setCursorPositionMsg handled",
			"titlePos", msg.titlePos,
			"bodyRow", msg.bodyRow,
			"bodyCol", msg.bodyCol,
			"restoreState", msg.restoreState,
			"actualBodyRow", m.bodyInput.Line(),
		)

	default:
		// Pass other messages to textareas if in edit mode
		if m.mode != EditorModeReadOnly {
			switch m.mode {
			case EditorModeEditSubject:
				m.titleInput, cmd = m.titleInput.Update(msg)
				cmds = append(cmds, cmd)
			case EditorModeEditBody:
				m.bodyInput, cmd = m.bodyInput.Update(msg)
				cmds = append(cmds, cmd)
			default:
				// Other edit modes have no textarea to update
			}
		}
	}

	m = m.updateLineStyling()
	return m, tea.Batch(cmds...)
}

// View renders the editor
// View implements tea.Model (FOLLOWS ClearPath)
func (m CommitMessageEditor) View() (view tea.View) {
	if m.width == 0 || m.height == 0 {
		view = tea.NewView("")
		goto end
	}

	switch m.mode {
	case EditorModeReadOnly:
		view = tea.NewView(m.viewReadOnly())
	default:
		view = tea.NewView(m.viewEdit())
	}

end:
	return view
}

// viewReadOnly renders the read-only preview
func (m CommitMessageEditor) viewReadOnly() string {
	var lines []string
	var active *gompkg.MessageCandidate

	contentWidth := m.width - 2 // Account for 1 char padding on each side

	// Commit theme header — colored and numbered to match tree view
	groupColor := m.palette.App.CommitGroupColor(m.groupID)
	themeStyle := groupColor.Foreground().Bold(true)
	themeName := m.groupName
	if themeName == "" {
		themeName = fmt.Sprintf("Group %d", m.groupID)
	}
	themeText := fmt.Sprintf("%d. %s", m.groupID, themeName)
	lines = append(lines, " "+themeStyle.Render(themeText))
	lines = append(lines, " "+strings.Repeat("─", len(themeText)))
	lines = append(lines, "")

	// If generating, show loading indicator
	if m.isGenerating {
		generatingStyle := m.palette.System.StatusWarn.Foreground().Italic(true)
		lines = append(lines, "")
		lines = append(lines, " "+generatingStyle.Render("Generating commit message..."))
		lines = append(lines, "")

		// Pad to height
		emptyLine := strings.Repeat(" ", m.width)
		for len(lines) < m.height {
			lines = append(lines, emptyLine)
		}
		if len(lines) > m.height {
			lines = lines[:m.height]
		}
		return strings.Join(lines, "\n")
	}

	// Commit message fields
	labelStyle := m.palette.System.TextMuted.Foreground().Bold(true)
	titleStyle := m.palette.System.TextPrimary.Foreground().Bold(true)
	bodyStyle := m.palette.System.TextSecondary.Foreground()
	placeholderStyle := m.palette.System.Border.Foreground().Italic(true)

	active = m.getActiveCandidate()
	if active == nil || active.IsEmpty() {
		lines = append(lines, " "+labelStyle.Render("Subject:"))
		lines = append(lines, " "+placeholderStyle.Render("No commit message yet."))
	} else {
		// Subject field
		lines = append(lines, " "+labelStyle.Render("Subject:"))
		subject := active.Subject
		if subject == "" {
			subject = "(no subject)"
		}
		lines = append(lines, " "+titleStyle.Render(subject))

		// Body field
		lines = append(lines, "")
		lines = append(lines, " "+labelStyle.Render("Body:"))
		if active.Body != "" {
			bodyLines := strings.Split(active.Body, "\n")
			for _, line := range bodyLines {
				if ansi.StringWidth(line) > contentWidth-2 {
					line = ansi.Truncate(line, contentWidth-2, "...")
				}
				lines = append(lines, " "+bodyStyle.Render(line))
			}
		} else {
			lines = append(lines, " "+placeholderStyle.Render("(none)"))
		}

		// Source indicator
		lines = append(lines, "")
		sourceStyle := m.palette.System.TextMuted.Foreground()
		sourceText := m.formatSourceIndicator(active)
		if sourceText != "" {
			lines = append(lines, " "+sourceStyle.Render(sourceText))
		}
	}

	// Pad to height
	emptyLine := strings.Repeat(" ", m.width)
	for len(lines) < m.height {
		lines = append(lines, emptyLine)
	}

	// Truncate if too many lines
	if len(lines) > m.height {
		lines = lines[:m.height]
	}

	return strings.Join(lines, "\n")
}

// effectiveSubjectRecommendedLen returns the recommended subject length accounting
// for the selected conventional commit type prefix.
func (m CommitMessageEditor) effectiveSubjectRecommendedLen() int {
	prefixLen := gitutils.ConventionalCommitPrefixLen(m.selectedType)
	result := subjectRecommendedLen - prefixLen
	if result < 20 {
		result = 20
	}
	return result
}

// typeDisplayText returns the text to show in the type badge area.
func (m CommitMessageEditor) typeDisplayText() string {
	if m.selectedType == "" {
		return " \u25bc "
	}
	return " " + m.selectedType + " \u25bc "
}

// viewEdit renders the edit mode view
func (m CommitMessageEditor) viewEdit() string {
	var lines []string
	var subjectBoxRow int

	contentWidth := m.width - 2
	availW := max(20, contentWidth-4)
	subjectW := min(subjectBoxWidth, availW)
	bodyW := min(bodyBoxWidth, availW)

	// Header
	headerStyle := m.palette.System.StatusWarn.Foreground().Bold(true)
	lines = append(lines, " "+headerStyle.Render("Editing Commit Message"))
	lines = append(lines, " "+strings.Repeat("─", bodyW+2))

	// Subject label
	subjectLabelStyle := lipgloss.NewStyle().Bold(true)
	if m.mode == EditorModeEditType || m.mode == EditorModeEditSubject {
		subjectLabelStyle = m.palette.System.FocusBorder.Foreground().Bold(true)
	}
	lines = append(lines, " "+subjectLabelStyle.Render("Subject:"))

	// Build the combined type+subject bordered box
	subjectBorderColor := m.palette.System.Border
	if m.mode == EditorModeEditType || m.mode == EditorModeEditSubject {
		subjectBorderColor = m.palette.System.FocusBorder
	}
	effectiveLen := m.effectiveSubjectRecommendedLen()
	if ansi.StringWidth(m.titleInput.Value()) > effectiveLen {
		subjectBorderColor = m.palette.System.StatusError
	}

	// Type badge
	typeBadge := m.typeDisplayText()
	typeStyle := lipgloss.NewStyle().Bold(true)
	if m.mode == EditorModeEditType {
		typeStyle = m.palette.System.FocusBorder.Foreground().Bold(true)
	}
	typeRendered := typeStyle.Render(typeBadge)

	// Subject input content
	subjectContent := m.titleInput.View().Content

	// Calculate widths for divider layout
	// Total inner width = subjectW (what lipgloss Width() would be)
	// Type section: typeDropdownWidth chars
	// Divider: 1 char (│)
	// Subject section: remaining
	innerWidth := subjectW
	subjectInputWidth := innerWidth - typeDropdownWidth - 1 // -1 for divider
	if subjectInputWidth < 10 {
		subjectInputWidth = 10
	}

	// Build the bordered box manually with a vertical divider
	borderStyle := subjectBorderColor.Foreground()

	// Pad type badge to fixed width
	typePadded := typeRendered
	actualTypeWidth := ansi.StringWidth(typeBadge)
	if actualTypeWidth < typeDropdownWidth {
		typePadded = typeRendered + strings.Repeat(" ", typeDropdownWidth-actualTypeWidth)
	}

	// Truncate/pad subject input to fill remaining width
	subjectLines := strings.Split(subjectContent, "\n")
	subjectLine := ""
	if len(subjectLines) > 0 {
		subjectLine = subjectLines[0]
	}
	subjectVisW := ansi.StringWidth(subjectLine)
	if subjectVisW < subjectInputWidth {
		subjectLine = subjectLine + strings.Repeat(" ", subjectInputWidth-subjectVisW)
	} else if subjectVisW > subjectInputWidth {
		subjectLine = ansi.Truncate(subjectLine, subjectInputWidth, "")
	}

	// Build the three lines of the bordered box
	topLine := borderStyle.Render("╭") +
		borderStyle.Render(strings.Repeat("─", typeDropdownWidth)) +
		borderStyle.Render("┬") +
		borderStyle.Render(strings.Repeat("─", subjectInputWidth)) +
		borderStyle.Render("╮")

	midLine := borderStyle.Render("│") +
		typePadded +
		borderStyle.Render("│") +
		subjectLine +
		borderStyle.Render("│")

	botLine := borderStyle.Render("╰") +
		borderStyle.Render(strings.Repeat("─", typeDropdownWidth)) +
		borderStyle.Render("┴") +
		borderStyle.Render(strings.Repeat("─", subjectInputWidth)) +
		borderStyle.Render("╯")

	subjectBoxRow = len(lines) // Row where the bordered box starts (for dropdown overlay)
	lines = append(lines, " "+topLine)
	lines = append(lines, " "+midLine)
	lines = append(lines, " "+botLine)

	// Body field
	bodyLabelStyle := lipgloss.NewStyle().Bold(true)
	if m.mode == EditorModeEditBody {
		bodyLabelStyle = m.palette.System.FocusBorder.Foreground().Bold(true)
	}
	lines = append(lines, " "+bodyLabelStyle.Render("Body:"))

	// Calculate remaining height for body
	usedHeight := len(lines) + 3 // +2 body border, +1 help line
	bodyHeight := m.height - usedHeight
	if bodyHeight < 3 {
		bodyHeight = 3
	}
	m.bodyInput.SetHeight(bodyHeight)

	// Body input area — border turns red when any line exceeds recommended length
	bodyBorderColor := m.palette.System.Border
	if m.mode == EditorModeEditBody {
		bodyBorderColor = m.palette.System.FocusBorder
	}
	bodyVal := m.bodyInput.Value()
	if bodyVal != "" {
		for _, line := range strings.Split(bodyVal, "\n") {
			if ansi.StringWidth(line) > bodyRecommendedLen {
				bodyBorderColor = m.palette.System.StatusError
				break
			}
		}
	}
	bodyBoxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(bodyBorderColor).
		Width(bodyW).
		Height(bodyHeight)
	bodyBox := bodyBoxStyle.Render(m.bodyInput.View().Content)
	for _, line := range strings.Split(bodyBox, "\n") {
		lines = append(lines, " "+line)
	}

	// Key help line — uses shared status bar styling for consistent key highlighting
	helpItems := []teastatus.MenuItem{
		teastatus.NewMenuItem(m.Keys.NextField, &teastatus.MenuItemOpts{Label: "Switch"}),
		teastatus.NewMenuItem(m.Keys.Save, &teastatus.MenuItemOpts{Label: "Save"}),
		teastatus.NewMenuItem(m.Keys.Clear, &teastatus.MenuItemOpts{Label: "Clear"}),
		teastatus.NewMenuItem(m.Keys.Cancel, &teastatus.MenuItemOpts{Label: "Cancel"}),
	}
	lines = append(lines, " "+teastatus.RenderMenuLine(helpItems, teastatus.DefaultStyles()))

	// Pad to height
	emptyLine := strings.Repeat(" ", m.width)
	for len(lines) < m.height {
		lines = append(lines, emptyLine)
	}

	// Truncate if too many lines
	if len(lines) > m.height {
		lines = lines[:m.height]
	}

	baseView := strings.Join(lines, "\n")

	// Overlay dropdown if open
	if m.typeDropdownOpen {
		ddView := m.typeDropdown.View().Content
		// Position dropdown below the type section of the bordered box
		// subjectBoxRow is the top border line; dropdown appears at subjectBoxRow+2 (below the mid line)
		dropdownRow := subjectBoxRow + 2
		dropdownCol := 2 // 1 for leading space + 1 for left border
		baseView = teafields.OverlayDropdown(baseView, ddView, dropdownRow, dropdownCol)
	}

	return baseView
}

// formatSourceIndicator returns a formatted source indicator string
func (m CommitMessageEditor) formatSourceIndicator(mc *gompkg.MessageCandidate) string {
	if mc == nil {
		return ""
	}

	switch mc.Source {
	case gompkg.GeneratedMessageSource:
		if mc.AIModel != "" {
			return fmt.Sprintf("%s %s", strings.TrimSpace(sourcePrefixAuto), mc.AIModel)
		}
		return strings.TrimSpace(sourcePrefixAuto)
	case gompkg.UserMessageSource:
		return strings.TrimSpace(sourcePrefixUser)
	case gompkg.ForkMessageSource:
		return strings.TrimSpace(sourcePrefixFork)
	default:
		return ""
	}
}

// enterEditMode transitions to edit mode
func (m CommitMessageEditor) enterEditMode() (CommitMessageEditor, tea.Cmd) {
	var typeName string
	var remainder string
	var focusCmd tea.Cmd
	var cursorMsg setCursorPositionMsg

	active := m.getActiveCandidate()

	// Store original values for save comparison
	if active != nil {
		m.originalSubject = active.Subject
		m.originalBody = active.Body
	}
	if active == nil {
		m.originalSubject = ""
		m.originalBody = ""
	}

	// Restore unsaved edits if available, otherwise use active candidate
	subjectVal := m.originalSubject
	bodyVal := m.originalBody
	state := m.getGroupState()
	restoreState := state != nil && state.hasUnsaved
	if restoreState {
		subjectVal = state.unsavedSubject
		bodyVal = state.unsavedBody
		m.selectedType = state.selectedType
	} else {
		// Parse conventional commit type from subject
		typeName, remainder = gitutils.ParseConventionalCommitType(subjectVal)
		m.selectedType = typeName
		subjectVal = remainder
	}

	// Ensure body has a trailing newline for proper Shift+Down selection
	if bodyVal != "" && !strings.HasSuffix(bodyVal, "\n") {
		bodyVal += "\n"
	}

	m.titleInput.SetValue(subjectVal)
	m.bodyInput.SetValue(bodyVal)

	// Restore selection from saved state (cursor will be set via message)
	if restoreState {
		m.bodyInput = m.bodyInput.SetSelection(state.selection)
	} else {
		m.bodyInput = m.bodyInput.ClearSelection()
	}

	// Determine initial mode based on type state
	if m.selectedType == "" {
		// Type is unset — focus type field first
		m.mode = EditorModeEditType
		m.titleInput.Blur()
		m.bodyInput.Blur()
		// If subject is also empty, open dropdown immediately
		if subjectVal == "" {
			m.typeDropdown, focusCmd = m.typeDropdown.Open()
			m.typeDropdownOpen = true
		}
	} else {
		// Type is set — focus subject field
		m.mode = EditorModeEditSubject
		focusCmd = m.titleInput.Focus()
		m.bodyInput.Blur()
	}

	m = m.updateLineStyling()

	// Send a message to set cursor position AFTER Focus() completes
	if restoreState {
		cursorMsg = setCursorPositionMsg{
			titlePos:     state.subjectCursor,
			bodyRow:      state.bodyCursorRow,
			bodyCol:      state.bodyCursorCol,
			restoreState: true,
		}
	} else {
		cursorMsg = setCursorPositionMsg{
			titlePos:     0,
			bodyRow:      0,
			bodyCol:      0,
			restoreState: false,
		}
	}

	return m, tea.Batch(focusCmd, func() tea.Msg { return cursorMsg })
}

// cancelEdit exits edit mode, discarding any unsaved changes
func (m CommitMessageEditor) cancelEdit() CommitMessageEditor {
	// Clear any saved state for this group (discard unsaved edits)
	if m.groupStates != nil {
		delete(m.groupStates, m.groupID)
	}

	m.mode = EditorModeReadOnly
	m.typeDropdownOpen = false
	m.typeDropdown, _ = m.typeDropdown.Close()
	m.titleInput.Blur()
	m.bodyInput.Blur()
	return m
}

// saveEdit saves changes and exits edit mode
func (m CommitMessageEditor) saveEdit() (CommitMessageEditor, tea.Cmd) {
	// Recompose subject with conventional commit type prefix
	newSubject := gitutils.ComposeConventionalCommitSubject(
		m.selectedType,
		strings.TrimSpace(m.titleInput.Value()),
	)
	newBody := strings.TrimSpace(m.bodyInput.Value())

	// Ensure body has a trailing newline (git convention)
	if newBody != "" && !strings.HasSuffix(newBody, "\n") {
		newBody += "\n"
	}

	// Clear unsaved state for this group on save
	if m.groupStates != nil {
		delete(m.groupStates, m.groupID)
	}

	// Check if anything changed
	if newSubject == m.originalSubject && newBody == m.originalBody {
		// No changes - just exit edit mode
		m.mode = EditorModeReadOnly
		m.titleInput.Blur()
		m.bodyInput.Blur()
		return m, nil
	}

	// Ensure candidates exist
	if m.candidates == nil {
		m.candidates = gompkg.NewMessageCandidateSet()
	}

	active := m.candidates.Active()
	if active == nil {
		// No active candidate - create new user candidate
		mc := gompkg.NewMessageCandidate(newSubject, newBody, gompkg.UserMessageSource)
		m.candidates.Add(mc)
	} else if active.IsAI() {
		// Editing AI candidate - fork it to preserve original
		forked := m.candidates.Fork(active.ID)
		if forked != nil {
			forked.Subject = newSubject
			forked.Body = newBody
		}
	} else {
		// Update existing user/fork candidate
		active.Subject = newSubject
		active.Body = newBody
	}

	m.mode = EditorModeReadOnly
	m.titleInput.Blur()
	m.bodyInput.Blur()

	// Send message indicating save completed
	cmd := func() tea.Msg {
		return CommitMessageSavedMsg{
			GroupID: m.groupID,
			Subject: newSubject,
			Body:    newBody,
		}
	}

	return m, cmd
}

// nextField moves focus to the next field (type → subject → body → type)
func (m CommitMessageEditor) nextField() (CommitMessageEditor, tea.Cmd) {
	var cmd tea.Cmd
	switch m.mode {
	case EditorModeEditType:
		m.mode = EditorModeEditSubject
		cmd = m.titleInput.Focus()
		m.bodyInput.Blur()
	case EditorModeEditSubject:
		m.mode = EditorModeEditBody
		m.titleInput.Blur()
		cmd = m.bodyInput.Focus()
	case EditorModeEditBody:
		m.mode = EditorModeEditType
		m.titleInput.Blur()
		m.bodyInput.Blur()
	}
	m = m.updateLineStyling()
	return m, cmd
}

// prevField moves focus to the previous field (body → subject → type → body)
func (m CommitMessageEditor) prevField() (CommitMessageEditor, tea.Cmd) {
	var cmd tea.Cmd
	switch m.mode {
	case EditorModeEditType:
		m.mode = EditorModeEditBody
		cmd = m.bodyInput.Focus()
		m.titleInput.Blur()
	case EditorModeEditSubject:
		m.mode = EditorModeEditType
		m.titleInput.Blur()
		m.bodyInput.Blur()
	case EditorModeEditBody:
		m.mode = EditorModeEditSubject
		m.bodyInput.Blur()
		cmd = m.titleInput.Focus()
	}
	m = m.updateLineStyling()
	return m, cmd
}

// getActiveCandidate returns the active message candidate
func (m CommitMessageEditor) getActiveCandidate() *gompkg.MessageCandidate {
	if m.candidates == nil {
		return nil
	}
	return m.candidates.Active()
}

// hasMessage returns true if there's a non-empty active message
func (m CommitMessageEditor) hasMessage() bool {
	active := m.getActiveCandidate()
	return active != nil && !active.IsEmpty()
}

// SetCandidates sets the message candidates for this editor
func (m CommitMessageEditor) SetCandidates(cs *gompkg.MessageCandidateSet) CommitMessageEditor {
	m.candidates = cs
	// Don't clear state here - SetGroup handles per-group state
	return m
}

// SetGroup sets the group ID and name for this editor
func (m CommitMessageEditor) SetGroup(id int, name string) CommitMessageEditor {
	if id != m.groupID && m.groupID > 0 {
		// Save current state for old group
		m = m.saveCurrentState()
	}

	m.groupID = id
	m.groupName = name

	// Reset styling state when switching groups
	m.hasOverlong = false

	if id > 0 {
		// Restore state for new group (or initialize if none exists)
		m = m.restoreState(id)
	}

	return m
}

// saveCurrentState saves the current editor state for the current group
func (m CommitMessageEditor) saveCurrentState() CommitMessageEditor {
	if m.groupID <= 0 {
		return m
	}

	if m.groupStates == nil {
		m.groupStates = make(map[int]*editorState)
	}

	// Get cursor position from body textarea
	bodyCursorRow := m.bodyInput.Line()
	bodyCursorCol := m.bodyInput.LineInfo().CharOffset

	m.groupStates[m.groupID] = &editorState{
		selection:      m.bodyInput.Selection(),
		subjectCursor:  m.titleInput.LineInfo().CharOffset,
		bodyCursorRow:  bodyCursorRow,
		bodyCursorCol:  bodyCursorCol,
		unsavedSubject: m.titleInput.Value(),
		unsavedBody:    m.bodyInput.Value(),
		hasUnsaved:     m.mode != EditorModeReadOnly,
		selectedType:   m.selectedType,
	}

	return m
}

// restoreState restores the editor state for the given group
func (m CommitMessageEditor) restoreState(groupID int) CommitMessageEditor {
	state, exists := m.groupStates[groupID]
	if !exists || state == nil {
		// No saved state - clear selection and use defaults
		m.bodyInput = m.bodyInput.ClearSelection()
		return m
	}

	// Restore selection
	m.bodyInput = m.bodyInput.SetSelection(state.selection)

	// Note: Cursor positions are restored in enterEditMode when values are set

	return m
}

// getGroupState returns the saved state for the current group, or nil if none
func (m CommitMessageEditor) getGroupState() *editorState {
	if m.groupStates == nil {
		return nil
	}
	return m.groupStates[m.groupID]
}

// RemoveGroupState removes cached editor state for the given group ID.
func (m CommitMessageEditor) RemoveGroupState(groupID int) CommitMessageEditor {
	if m.groupStates != nil {
		delete(m.groupStates, groupID)
	}
	return m
}

// RemoveStaleGroupStates removes cached editor states for group IDs not in validGroupIDs.
func (m CommitMessageEditor) RemoveStaleGroupStates(validGroupIDs map[int]bool) CommitMessageEditor {
	if m.groupStates == nil {
		return m
	}
	for gid := range m.groupStates {
		if !validGroupIDs[gid] {
			delete(m.groupStates, gid)
		}
	}
	return m
}

// SetSize sets the editor dimensions
func (m CommitMessageEditor) SetSize(width, height int) CommitMessageEditor {
	m.width = width
	m.height = height

	// Update textarea widths (fixed to commit message conventions)
	contentWidth := max(20, width-6) // Account for borders and padding
	m.titleInput.SetWidth(min(subjectBoxWidth, contentWidth))
	m.bodyInput.SetWidth(min(bodyBoxWidth, contentWidth))

	// Update dropdown screen size
	m.typeDropdown = m.typeDropdown.WithScreenSize(width, height)

	return m
}

// SetGenerating sets the generating state (shows loading indicator in View)
func (m CommitMessageEditor) SetGenerating(generating bool) CommitMessageEditor {
	m.isGenerating = generating
	return m
}

// IsGenerating returns true if message generation is in progress
func (m CommitMessageEditor) IsGenerating() bool {
	return m.isGenerating
}

// updateLineStyling updates cursor line styling based on line length and tracks overlong state
func (m CommitMessageEditor) updateLineStyling() CommitMessageEditor {
	if m.mode == EditorModeReadOnly {
		m.hasOverlong = false
		return m
	}

	normalStyle := lipgloss.NewStyle()
	overlongStyle := m.palette.System.StatusError.Foreground()

	m.hasOverlong = false

	// Check subject length (accounting for type prefix)
	titleLen := ansi.StringWidth(m.titleInput.Value())
	titleOverlong := titleLen > m.effectiveSubjectRecommendedLen()
	if titleOverlong {
		m.hasOverlong = true
	}

	// Check body lines
	bodyValue := m.bodyInput.Value()
	if bodyValue != "" {
		for _, line := range strings.Split(bodyValue, "\n") {
			if ansi.StringWidth(line) > bodyRecommendedLen {
				m.hasOverlong = true
				break
			}
		}
	}

	// Update title text style (textinput — always visible, focused or blurred)
	// Update title text style (for overlong indication)
	ts := m.titleInput.Styles()
	ts.Focused.Text = normalStyle
	ts.Blurred.Text = normalStyle
	if titleOverlong {
		ts.Focused.Text = overlongStyle
		ts.Blurred.Text = overlongStyle
	}
	m.titleInput.SetStyles(ts)

	// Update cursor line style for body field
	if m.mode == EditorModeEditBody {
		bs := m.bodyInput.Styles()
		bs.Focused.CursorLine = normalStyle
		bodyLines := strings.Split(bodyValue, "\n")
		currentLine := m.bodyInput.Line()
		if currentLine >= 0 && currentLine < len(bodyLines) {
			if ansi.StringWidth(bodyLines[currentLine]) > bodyRecommendedLen {
				bs.Focused.CursorLine = overlongStyle
			}
		}
		m.bodyInput.SetStyles(bs)
	}

	return m
}

// HasOverlongLine returns true when any line exceeds the recommended length
func (m CommitMessageEditor) HasOverlongLine() bool {
	return m.hasOverlong
}

// IsEditing returns true if the editor is in edit mode
func (m CommitMessageEditor) IsEditing() bool {
	return m.mode != EditorModeReadOnly
}

// Mode returns the current editor mode
func (m CommitMessageEditor) Mode() CommitMessageEditorMode {
	return m.mode
}

// Candidates returns the current candidates set
func (m CommitMessageEditor) Candidates() *gompkg.MessageCandidateSet {
	return m.candidates
}

// FullMessage returns the full commit message (subject + body)
func (m CommitMessageEditor) FullMessage() string {
	active := m.getActiveCandidate()
	if active == nil {
		return ""
	}
	return active.FullMessage()
}

// =============================================================================
// Messages
// =============================================================================

// OpenMessageSelectorMsg requests the parent to open the message selector modal
type OpenMessageSelectorMsg struct{}

// ExecuteCommitMsg requests the parent to execute a git commit
type ExecuteCommitMsg struct {
	GroupID int
}

// CommitMessageSavedMsg indicates a commit message was saved
type CommitMessageSavedMsg struct {
	GroupID int
	Subject string
	Body    string
}

// setCursorPositionMsg is sent after Focus() to ensure cursor is at correct position
type setCursorPositionMsg struct {
	titlePos     int
	bodyRow      int
	bodyCol      int
	restoreState bool // true if restoring saved state, false for fresh edit
}
