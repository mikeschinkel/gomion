package gomtui

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/gomion/gommod/bubblestatus"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// CommitMessageEditorMode indicates the current mode of the editor
type CommitMessageEditorMode int

const (
	EditorModeReadOnly CommitMessageEditorMode = iota
	EditorModeEditTitle
	EditorModeEditBody
)

// String returns the string representation of CommitMessageEditorMode
func (m CommitMessageEditorMode) String() string {
	switch m {
	case EditorModeReadOnly:
		return "read-only"
	case EditorModeEditTitle:
		return "edit-title"
	case EditorModeEditBody:
		return "edit-body"
	default:
		return "unknown"
	}
}

// Commit message recommended lengths and editor box widths
const (
	titleRecommendedLen = 50
	titleBoxWidth       = 60
	bodyRecommendedLen  = 72
	bodyBoxWidth        = 80
)

// CommitMessageEditor provides inline editing of commit messages
// with mode-based editing (read-only preview vs edit mode)
type CommitMessageEditor struct {
	Keys   CommitMessageEditorKeyMap
	Logger *slog.Logger

	// Text inputs for editing
	titleInput textinput.Model
	bodyInput  textarea.Model

	// State
	mode        CommitMessageEditorMode
	candidates  *gompkg.MessageCandidateSet
	groupID     int    // CommitGroup ID this editor is for
	groupName   string // CommitGroup name for display
	hasOverlong bool   // true when any line exceeds recommended length

	// Original values for save comparison
	originalTitle string
	originalBody  string

	// Unsaved edits preserved across Esc so re-entering edit restores them
	unsavedTitle string
	unsavedBody  string
	hasUnsaved   bool

	// Dimensions
	width  int
	height int
}

// NewCommitMessageEditor creates a new commit message editor
func NewCommitMessageEditor(logger *slog.Logger) CommitMessageEditor {
	// Initialize title input (single line, scrolls horizontally)
	titleInput := textinput.New()
	titleInput.Placeholder = "Enter commit title (50 chars recommended)"
	titleInput.CharLimit = 0 // No hard limit; overlong lines get red styling
	titleInput.Width = titleBoxWidth
	titleInput.Prompt = ""

	// Initialize body textarea (multi-line)
	bodyInput := textarea.New()
	bodyInput.Placeholder = "Enter commit body (optional, wrap at 72 chars)"
	bodyInput.CharLimit = 0 // No limit on body
	bodyInput.SetWidth(bodyBoxWidth)
	bodyInput.ShowLineNumbers = false
	bodyInput.FocusedStyle.CursorLine = lipgloss.NewStyle()
	bodyInput.BlurredStyle.CursorLine = lipgloss.NewStyle()

	return CommitMessageEditor{
		Keys:       DefaultCommitMessageEditorKeyMap(),
		Logger:     logger,
		titleInput: titleInput,
		bodyInput:  bodyInput,
		mode:       EditorModeReadOnly,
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

	switch msg := msg.(type) {
	case tea.KeyMsg:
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

		case EditorModeEditTitle, EditorModeEditBody:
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
				if m.mode == EditorModeEditTitle {
					m.titleInput, cmd = m.titleInput.Update(msg)
					cmds = append(cmds, cmd)
				} else {
					m.bodyInput, cmd = m.bodyInput.Update(msg)
					cmds = append(cmds, cmd)
				}
			}
		}

	default:
		// Pass other messages to textareas if in edit mode
		if m.mode != EditorModeReadOnly {
			if m.mode == EditorModeEditTitle {
				m.titleInput, cmd = m.titleInput.Update(msg)
				cmds = append(cmds, cmd)
			} else {
				m.bodyInput, cmd = m.bodyInput.Update(msg)
				cmds = append(cmds, cmd)
			}
		}
	}

	m = m.updateLineStyling()
	return m, tea.Batch(cmds...)
}

// View renders the editor
func (m CommitMessageEditor) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	switch m.mode {
	case EditorModeReadOnly:
		return m.viewReadOnly()
	default:
		return m.viewEdit()
	}
}

// viewReadOnly renders the read-only preview
func (m CommitMessageEditor) viewReadOnly() string {
	var lines []string
	var active *gompkg.MessageCandidate

	contentWidth := m.width - 2 // Account for 1 char padding on each side

	// Commit theme header — colored and numbered to match tree view
	groupColor := CommitGroupColor(m.groupID)
	themeStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(groupColor))
	themeName := m.groupName
	if themeName == "" {
		themeName = fmt.Sprintf("Group %d", m.groupID)
	}
	themeText := fmt.Sprintf("%d. %s", m.groupID, themeName)
	lines = append(lines, " "+themeStyle.Render(themeText))
	lines = append(lines, " "+strings.Repeat("─", len(themeText)))
	lines = append(lines, "")

	// Commit message fields
	labelStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("244"))
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("255"))
	bodyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	placeholderStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Italic(true)

	active = m.getActiveCandidate()
	if active == nil || active.IsEmpty() {
		lines = append(lines, " "+labelStyle.Render("Title:"))
		lines = append(lines, " "+placeholderStyle.Render("No commit message yet."))
	} else {
		// Title field
		lines = append(lines, " "+labelStyle.Render("Title:"))
		title := active.Title
		if title == "" {
			title = "(no title)"
		}
		lines = append(lines, " "+titleStyle.Render(title))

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
		sourceStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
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

// viewEdit renders the edit mode view
func (m CommitMessageEditor) viewEdit() string {
	var lines []string
	contentWidth := m.width - 2
	availW := max(20, contentWidth-4)
	titleW := min(titleBoxWidth, availW)
	bodyW := min(bodyBoxWidth, availW)

	// Header
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("220"))
	lines = append(lines, " "+headerStyle.Render("Editing Commit Message"))
	lines = append(lines, " "+strings.Repeat("─", bodyW+2))

	// Title field
	titleLabelStyle := lipgloss.NewStyle().Bold(true)
	if m.mode == EditorModeEditTitle {
		titleLabelStyle = titleLabelStyle.Foreground(lipgloss.Color(CyanColor))
	}
	lines = append(lines, " "+titleLabelStyle.Render("Title:"))

	// Title input area — border turns red when title exceeds recommended length
	titleBorderColor := lipgloss.Color("240")
	if m.mode == EditorModeEditTitle {
		titleBorderColor = lipgloss.Color(CyanColor)
	}
	if ansi.StringWidth(m.titleInput.Value()) > titleRecommendedLen {
		titleBorderColor = lipgloss.Color(RedColor)
	}
	titleBoxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(titleBorderColor).
		Width(titleW)
	titleBox := titleBoxStyle.Render(m.titleInput.View())
	for _, line := range strings.Split(titleBox, "\n") {
		lines = append(lines, " "+line)
	}

	// Body field
	bodyLabelStyle := lipgloss.NewStyle().Bold(true)
	if m.mode == EditorModeEditBody {
		bodyLabelStyle = bodyLabelStyle.Foreground(lipgloss.Color(CyanColor))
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
	bodyBorderColor := lipgloss.Color("240")
	if m.mode == EditorModeEditBody {
		bodyBorderColor = lipgloss.Color(CyanColor)
	}
	bodyVal := m.bodyInput.Value()
	if bodyVal != "" {
		for _, line := range strings.Split(bodyVal, "\n") {
			if ansi.StringWidth(line) > bodyRecommendedLen {
				bodyBorderColor = lipgloss.Color(RedColor)
				break
			}
		}
	}
	bodyBoxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(bodyBorderColor).
		Width(bodyW).
		Height(bodyHeight)
	bodyBox := bodyBoxStyle.Render(m.bodyInput.View())
	for _, line := range strings.Split(bodyBox, "\n") {
		lines = append(lines, " "+line)
	}

	// Key help line — uses shared status bar styling for consistent key highlighting
	helpItems := []bubblestatus.MenuItem{
		bubblestatus.NewMenuItemFromBinding(m.Keys.NextField, "Switch"),
		bubblestatus.NewMenuItemFromBinding(m.Keys.Save, "Save"),
		bubblestatus.NewMenuItemFromBinding(m.Keys.Clear, "Clear"),
		bubblestatus.NewMenuItemFromBinding(m.Keys.Cancel, "Cancel"),
	}
	lines = append(lines, " "+bubblestatus.RenderMenuLine(helpItems, bubblestatus.DefaultStyles()))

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
	active := m.getActiveCandidate()

	// Store original values for save comparison
	if active != nil {
		m.originalTitle = active.Title
		m.originalBody = active.Body
	}
	if active == nil {
		m.originalTitle = ""
		m.originalBody = ""
	}

	// Restore unsaved edits if available, otherwise use active candidate
	titleVal := m.originalTitle
	bodyVal := m.originalBody
	if m.hasUnsaved {
		titleVal = m.unsavedTitle
		bodyVal = m.unsavedBody
	}
	m.titleInput.SetValue(titleVal)
	m.bodyInput.SetValue(bodyVal)

	m.mode = EditorModeEditTitle
	cmd := m.titleInput.Focus()
	m.bodyInput.Blur()
	m = m.updateLineStyling()

	return m, cmd
}

// cancelEdit exits edit mode, preserving unsaved edits for re-entry
func (m CommitMessageEditor) cancelEdit() CommitMessageEditor {
	m.unsavedTitle = m.titleInput.Value()
	m.unsavedBody = m.bodyInput.Value()
	m.hasUnsaved = true
	m.mode = EditorModeReadOnly
	m.titleInput.Blur()
	m.bodyInput.Blur()
	return m
}

// saveEdit saves changes and exits edit mode
func (m CommitMessageEditor) saveEdit() (CommitMessageEditor, tea.Cmd) {
	newTitle := strings.TrimSpace(m.titleInput.Value())
	newBody := strings.TrimSpace(m.bodyInput.Value())

	// Clear unsaved state on save
	m.hasUnsaved = false
	m.unsavedTitle = ""
	m.unsavedBody = ""

	// Check if anything changed
	if newTitle == m.originalTitle && newBody == m.originalBody {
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
		mc := gompkg.NewMessageCandidate(newTitle, newBody, gompkg.UserMessageSource)
		m.candidates.Add(mc)
	} else if active.IsAI() {
		// Editing AI candidate - fork it to preserve original
		forked := m.candidates.Fork(active.ID)
		if forked != nil {
			forked.Title = newTitle
			forked.Body = newBody
		}
	} else {
		// Update existing user/fork candidate
		active.Title = newTitle
		active.Body = newBody
	}

	m.mode = EditorModeReadOnly
	m.titleInput.Blur()
	m.bodyInput.Blur()

	// Send message indicating save completed
	cmd := func() tea.Msg {
		return CommitMessageSavedMsg{
			GroupID: m.groupID,
			Title:   newTitle,
			Body:    newBody,
		}
	}

	return m, cmd
}

// nextField moves focus to the next field (wraps around)
func (m CommitMessageEditor) nextField() (CommitMessageEditor, tea.Cmd) {
	var cmd tea.Cmd
	switch m.mode {
	case EditorModeEditTitle:
		m.mode = EditorModeEditBody
		m.titleInput.Blur()
		cmd = m.bodyInput.Focus()
	case EditorModeEditBody:
		m.mode = EditorModeEditTitle
		m.bodyInput.Blur()
		cmd = m.titleInput.Focus()
	}
	m = m.updateLineStyling()
	return m, cmd
}

// prevField moves focus to the previous field (wraps around)
func (m CommitMessageEditor) prevField() (CommitMessageEditor, tea.Cmd) {
	var cmd tea.Cmd
	switch m.mode {
	case EditorModeEditBody:
		m.mode = EditorModeEditTitle
		m.bodyInput.Blur()
		cmd = m.titleInput.Focus()
	case EditorModeEditTitle:
		m.mode = EditorModeEditBody
		m.titleInput.Blur()
		cmd = m.bodyInput.Focus()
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
	m.hasUnsaved = false
	m.unsavedTitle = ""
	m.unsavedBody = ""
	return m
}

// SetGroup sets the group ID and name for this editor
func (m CommitMessageEditor) SetGroup(id int, name string) CommitMessageEditor {
	if id != m.groupID {
		m.hasUnsaved = false
		m.unsavedTitle = ""
		m.unsavedBody = ""
	}
	m.groupID = id
	m.groupName = name
	return m
}

// SetSize sets the editor dimensions
func (m CommitMessageEditor) SetSize(width, height int) CommitMessageEditor {
	m.width = width
	m.height = height

	// Update textarea widths (fixed to commit message conventions)
	contentWidth := max(20, width-6) // Account for borders and padding
	m.titleInput.Width = min(titleBoxWidth, contentWidth)
	m.bodyInput.SetWidth(min(bodyBoxWidth, contentWidth))

	return m
}

// updateLineStyling updates cursor line styling based on line length and tracks overlong state
func (m CommitMessageEditor) updateLineStyling() CommitMessageEditor {
	if m.mode == EditorModeReadOnly {
		m.hasOverlong = false
		return m
	}

	normalStyle := lipgloss.NewStyle()
	overlongStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(RedColor))

	m.hasOverlong = false

	// Check title length
	titleLen := ansi.StringWidth(m.titleInput.Value())
	titleOverlong := titleLen > titleRecommendedLen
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
	m.titleInput.TextStyle = normalStyle
	if titleOverlong {
		m.titleInput.TextStyle = overlongStyle
	}

	// Update cursor line style for body field
	if m.mode == EditorModeEditBody {
		m.bodyInput.FocusedStyle.CursorLine = normalStyle
		bodyLines := strings.Split(bodyValue, "\n")
		currentLine := m.bodyInput.Line()
		if currentLine >= 0 && currentLine < len(bodyLines) {
			if ansi.StringWidth(bodyLines[currentLine]) > bodyRecommendedLen {
				m.bodyInput.FocusedStyle.CursorLine = overlongStyle
			}
		}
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

// FullMessage returns the full commit message (title + body)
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
	Title   string
	Body    string
}
