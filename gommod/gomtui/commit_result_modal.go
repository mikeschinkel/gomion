package gomtui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/go-tealeaves/teamodal"
	"github.com/mikeschinkel/go-tealeaves/teautils"
)

// commitResultState represents the current state of the commit result modal
type commitResultState int

const (
	commitResultCommitting commitResultState = iota
	commitResultSuccess
	commitResultError
)

// CommitResultKeyMap defines key bindings for the commit result modal
type CommitResultKeyMap struct {
	Close      key.Binding
	ScrollUp   key.Binding
	ScrollDown key.Binding
	PageUp     key.Binding
	PageDown   key.Binding
}

// DefaultCommitResultKeyMap returns default key bindings
func DefaultCommitResultKeyMap() CommitResultKeyMap {
	return CommitResultKeyMap{
		Close: key.NewBinding(
			key.WithKeys("esc", "enter"),
			key.WithHelp("esc/enter", "close"),
		),
		ScrollUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("up/k", "scroll up"),
		),
		ScrollDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("down/j", "scroll down"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup"),
			key.WithHelp("pgup", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown"),
			key.WithHelp("pgdn", "page down"),
		),
	}
}

// CommitResultModal displays commit progress and results
type CommitResultModal struct {
	Keys CommitResultKeyMap

	// State
	state        commitResultState
	isOpen       bool
	title        string
	output       string
	wasSuccess   bool // Track if last commit was successful (for post-close behavior)
	viewport     viewport.Model
	screenWidth  int
	screenHeight int

	// Calculated dimensions (for overlay positioning)
	width   int
	height  int
	lastRow int
	lastCol int

	// Theming
	palette GomionPalette

	// Styles
	borderStyle   lipgloss.Style
	titleStyle    lipgloss.Style
	outputBgStyle lipgloss.Style
	successStyle  lipgloss.Style
	errorStyle    lipgloss.Style
}

// CommitResultModalArgs provides configuration for CommitResultModal
type CommitResultModalArgs struct {
	ScreenWidth  int
	ScreenHeight int
	Palette      GomionPalette
}

// NewCommitResultModal creates a new commit result modal
func NewCommitResultModal(args *CommitResultModalArgs) (m CommitResultModal) {
	if args == nil {
		args = &CommitResultModalArgs{}
	}

	pal := args.Palette
	m = CommitResultModal{
		Keys:         DefaultCommitResultKeyMap(),
		state:        commitResultCommitting,
		isOpen:       false,
		screenWidth:  args.ScreenWidth,
		screenHeight: args.ScreenHeight,
		palette:      pal,
		borderStyle:  teamodal.DefaultBorderStyle(),
		titleStyle:   teamodal.DefaultTitleStyle(),
		// Output area with distinct dark background
		outputBgStyle: pal.System.TextSecondary.Foreground().Background(pal.System.Border),
		successStyle:  pal.System.StatusSuccess.Foreground().Bold(true),
		errorStyle:    pal.System.StatusError.Foreground().Bold(true),
	}

	// Initialize viewport with dark background
	viewportStyle := pal.System.TextSecondary.Foreground().Background(pal.System.Border)
	m.viewport = viewport.New(viewport.WithWidth(60), viewport.WithHeight(10))
	m.viewport.Style = viewportStyle

	return m
}

// Init implements tea.Model
func (m CommitResultModal) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (m CommitResultModal) Update(msg tea.Msg) (CommitResultModal, tea.Cmd) {
	var cmd tea.Cmd
	var keyMsg tea.KeyPressMsg
	var ok bool

	if !m.isOpen {
		goto end
	}

	keyMsg, ok = msg.(tea.KeyPressMsg)
	if ok {
		switch {
		case key.Matches(keyMsg, m.Keys.Close):
			// Only allow closing when in result state (not while committing)
			if m.state == commitResultSuccess || m.state == commitResultError {
				m.isOpen = false
				cmd = func() tea.Msg {
					return commitResultClosedMsg{}
				}
			}
			goto end

		case key.Matches(keyMsg, m.Keys.ScrollUp):
			m.viewport.ScrollUp(1)
			goto end

		case key.Matches(keyMsg, m.Keys.ScrollDown):
			m.viewport.ScrollDown(1)
			goto end

		case key.Matches(keyMsg, m.Keys.PageUp):
			m.viewport.HalfPageUp()
			goto end

		case key.Matches(keyMsg, m.Keys.PageDown):
			m.viewport.HalfPageDown()
			goto end
		}
	}

end:
	return m, cmd
}

// View implements tea.Model
func (m CommitResultModal) View() (view tea.View) {
	var content string

	if !m.isOpen {
		goto end
	}

	content = m.renderModal()
	view = tea.NewView(content)
	return view

end:
	return tea.NewView("")
}

// Open opens the modal in Committing state
func (m CommitResultModal) Open() CommitResultModal {
	m.isOpen = true
	m.state = commitResultCommitting
	m.title = "Committing..."
	m.output = ""
	m.wasSuccess = false
	m.viewport.SetContent("")
	m = m.recalculatePosition()
	return m
}

// Complete transitions to success state with output
func (m CommitResultModal) Complete(title, output string) CommitResultModal {
	m.state = commitResultSuccess
	m.title = title
	m.output = output
	m.wasSuccess = true
	m.viewport.SetContent(output)
	m.viewport.GotoTop()
	m = m.updateViewportDimensions()
	m = m.recalculatePosition()
	return m
}

// Fail transitions to error state with output
func (m CommitResultModal) Fail(output string) CommitResultModal {
	m.state = commitResultError
	m.title = "Commit Failed"
	m.output = output
	m.wasSuccess = false
	m.viewport.SetContent(output)
	m.viewport.GotoTop()
	m = m.updateViewportDimensions()
	m = m.recalculatePosition()
	return m
}

// Close closes the modal
func (m CommitResultModal) Close() CommitResultModal {
	m.isOpen = false
	return m
}

// IsOpen returns whether the modal is open
func (m CommitResultModal) IsOpen() bool {
	return m.isOpen
}

// WasSuccess returns whether the last commit was successful
func (m CommitResultModal) WasSuccess() bool {
	return m.wasSuccess
}

// SetSize sets screen dimensions
func (m CommitResultModal) SetSize(width, height int) CommitResultModal {
	m.screenWidth = width
	m.screenHeight = height
	m = m.updateViewportDimensions()
	return m
}

// OverlayModal renders the modal centered over the background view
func (m CommitResultModal) OverlayModal(background string) (view string) {
	var modalView string

	if !m.isOpen {
		view = background
		goto end
	}

	modalView = m.View().Content
	view = teamodal.OverlayModal(background, modalView, m.lastRow, m.lastCol)

end:
	return view
}

// renderModal creates the modal view
func (m CommitResultModal) renderModal() (view string) {
	if m.state == commitResultCommitting {
		view = m.renderCommittingModal()
		return view
	}

	view = m.renderResultModal()
	return view
}

// renderCommittingModal renders the simple "Committing..." state
func (m CommitResultModal) renderCommittingModal() string {
	var content strings.Builder

	// Centered "Committing..." text
	titleLine := teautils.RenderCenteredLine("Committing...", m.titleStyle, 30)
	content.WriteString(titleLine)

	return teautils.ApplyBoxBorder(m.borderStyle, content.String())
}

// renderResultModal renders the success/error result state
func (m CommitResultModal) renderResultModal() string {
	var content strings.Builder

	// Calculate content width
	contentWidth := m.calculateContentWidth()

	// Title with success/error styling
	var titleStyle lipgloss.Style
	switch m.state {
	case commitResultSuccess:
		titleStyle = m.successStyle
	case commitResultError:
		titleStyle = m.errorStyle
	default:
		titleStyle = m.titleStyle
	}
	titleLine := teautils.RenderCenteredLine(m.title, titleStyle, contentWidth)
	content.WriteString(titleLine)
	content.WriteString("\n\n")

	// Output viewport with styled background
	if m.output != "" {
		vpView := m.viewport.View()
		// Add padding to each line
		vpLines := strings.Split(vpView, "\n")
		for i, line := range vpLines {
			if i > 0 {
				content.WriteString("\n")
			}
			content.WriteString(" ")
			content.WriteString(line)
		}
		content.WriteString("\n\n")
	}

	// Help line
	keyStyle := m.palette.System.Accent.Foreground()
	helpLine := keyStyle.Render("[enter/esc]") + " Close"
	if m.viewport.TotalLineCount() > m.viewport.Height() {
		helpLine = keyStyle.Render("[↑↓]") + " Scroll  " + helpLine
	}
	helpLine = teautils.RenderCenteredLine(helpLine, lipgloss.NewStyle(), contentWidth)
	content.WriteString(helpLine)

	return teautils.ApplyBoxBorder(m.borderStyle, content.String())
}

// calculateContentWidth determines the modal content width
func (m CommitResultModal) calculateContentWidth() int {
	const (
		minWidth = 50
		maxWidth = 80
	)

	// Calculate based on output width
	contentWidth := minWidth
	if m.output != "" {
		lines := strings.Split(m.output, "\n")
		for _, line := range lines {
			w := ansi.StringWidth(line)
			if w > contentWidth {
				contentWidth = w
			}
		}
	}

	// Clamp to reasonable bounds
	if contentWidth < minWidth {
		contentWidth = minWidth
	}
	if contentWidth > maxWidth {
		contentWidth = maxWidth
	}

	// Don't exceed screen width
	maxScreenWidth := m.screenWidth - 10
	if contentWidth > maxScreenWidth {
		contentWidth = maxScreenWidth
	}

	return contentWidth
}

// updateViewportDimensions sets viewport size based on output and screen
func (m CommitResultModal) updateViewportDimensions() CommitResultModal {
	const (
		minHeight = 5
		maxHeight = 15
	)

	// Calculate viewport height based on output
	vpHeight := minHeight
	if m.output != "" {
		lineCount := strings.Count(m.output, "\n") + 1
		vpHeight = lineCount
	}

	// Clamp to bounds
	if vpHeight < minHeight {
		vpHeight = minHeight
	}
	if vpHeight > maxHeight {
		vpHeight = maxHeight
	}

	// Don't exceed screen height (with room for chrome)
	maxScreenHeight := m.screenHeight - 10
	if vpHeight > maxScreenHeight {
		vpHeight = maxScreenHeight
	}

	m.viewport.SetHeight(vpHeight)
	m.viewport.SetWidth(m.calculateContentWidth() - 2) // Account for padding

	return m
}

// recalculatePosition calculates modal position for centering
func (m CommitResultModal) recalculatePosition() CommitResultModal {
	modalView := m.renderModal()
	m.width, m.height, m.lastRow, m.lastCol = teautils.CenterModal(modalView, m.screenWidth, m.screenHeight)
	return m
}
