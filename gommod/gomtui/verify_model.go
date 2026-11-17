package gomtui

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/go-tealeaves/teamodal"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// VerifyState represents the current state of verification
type VerifyState int

const (
	IdleVerifyState VerifyState = iota
	RunningVerifyState
	CompleteVerifyState
	FailedVerifyState
	CancelledVerifyState
)

// VerifyKeyMap defines key bindings for the verification modal
type VerifyKeyMap struct {
	Cancel       key.Binding
	Background   key.Binding
	Close        key.Binding
	ToggleExpand key.Binding
	Reverify     key.Binding
	ScrollUp     key.Binding
	ScrollDown   key.Binding
	ScrollLeft   key.Binding
	ScrollRight  key.Binding
	PageUp       key.Binding
	PageDown     key.Binding
	GotoTop      key.Binding
	GotoBottom   key.Binding
}

// DefaultVerifyKeyMap returns default key bindings
func DefaultVerifyKeyMap() VerifyKeyMap {
	return VerifyKeyMap{
		Cancel: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "cancel"),
		),
		Background: key.NewBinding(
			key.WithKeys("b"),
			key.WithHelp("b", "background"),
		),
		Close: key.NewBinding(
			key.WithKeys("esc", "enter"),
			key.WithHelp("esc", "close"),
		),
		ToggleExpand: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "expand/collapse"),
		),
		Reverify: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "re-verify"),
		),
		ScrollUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("up/k", "scroll up"),
		),
		ScrollDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("down/j", "scroll down"),
		),
		ScrollLeft: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("left/h", "scroll left"),
		),
		ScrollRight: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("right/l", "scroll right"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup"),
			key.WithHelp("pgup", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown"),
			key.WithHelp("pgdn", "page down"),
		),
		GotoTop: key.NewBinding(
			key.WithKeys("cmd+up", "alt+up", "ctrl+home", "g"),
			key.WithHelp("cmd/alt+↑/g", "go to top"),
		),
		GotoBottom: key.NewBinding(
			key.WithKeys("cmd+down", "alt+down", "ctrl+end", "G"),
			key.WithHelp("cmd/alt+↓/G", "go to bottom"),
		),
	}
}

// VerifyModel is a Bubble Tea model for displaying verification progress/results
type VerifyModel struct {
	Keys   VerifyKeyMap
	Logger *slog.Logger

	// State
	state        VerifyState
	isOpen       bool
	isBackground bool // Running in background (modal closed but verification continues)
	isCached     bool // True if showing cached result (show "Re-verify" option)

	// Module being verified
	moduleInfo *goutils.ModuleInfo

	// Cancellation
	cancelCtx  context.Context
	cancelFunc context.CancelFunc

	// Results
	result       *goutils.VerifyResult
	toolResults  []goutils.ToolResult  // Accumulated during streaming
	outputBuffer *gompkg.StringBuilder // Accumulated output (pointer to avoid copy-after-write panic)

	// Streaming state
	outputLineCount   int                   // Total lines received during streaming
	isExpanded        bool                  // false=compact (counter), true=full viewport
	lastOutputLines   []string              // Preserved for re-viewing after completion
	lastResult        *goutils.VerifyResult // Preserved across modal close/reopen
	horizontalOffset  int                   // Horizontal scroll offset for wide content
	maxLineWidth      int                   // Width of the longest line in output
	modalContentWidth int                   // Cached width for modal content (set during state changes, used in View)

	// Viewport for scrolling output
	viewport viewport.Model

	// Dimensions
	screenWidth  int
	screenHeight int
	width        int
	height       int
	lastRow      int
	lastCol      int

	// Theming
	palette GomionPalette

	// Styles
	borderStyle        lipgloss.Style
	titleStyle         lipgloss.Style
	runningStyle       lipgloss.Style
	passedStyle        lipgloss.Style
	failedStyle        lipgloss.Style
	outputStyle        lipgloss.Style
	buttonStyle        lipgloss.Style
	focusedButtonStyle lipgloss.Style
}

// VerifyModelArgs provides configuration for VerificationModel
type VerifyModelArgs struct {
	ScreenWidth  int
	ScreenHeight int
	Logger       *slog.Logger
	Palette      GomionPalette
}

// NewVerifyModel creates a new verification modal
func NewVerifyModel(args *VerifyModelArgs) (m VerifyModel) {
	if args == nil {
		args = &VerifyModelArgs{}
	}

	sb := gompkg.NewStringBuilder()
	pal := args.Palette
	m = VerifyModel{
		Keys:               DefaultVerifyKeyMap(),
		Logger:             args.Logger,
		state:              IdleVerifyState,
		isOpen:             false,
		screenWidth:        args.ScreenWidth,
		screenHeight:       args.ScreenHeight,
		outputBuffer:       &sb,
		palette:            pal,
		borderStyle:        teamodal.DefaultBorderStyle(),
		titleStyle:         teamodal.DefaultTitleStyle(),
		runningStyle:       pal.System.StatusWarn.Foreground(),
		passedStyle:        pal.System.StatusSuccess.Foreground().Bold(true),
		failedStyle:        pal.System.StatusError.Foreground().Bold(true),
		outputStyle:        pal.System.TextSecondary.Foreground(),
		buttonStyle:        teamodal.DefaultButtonStyle(),
		focusedButtonStyle: teamodal.DefaultFocusedButtonStyle(),
	}

	// Initialize viewport with dark background for scrolling area
	viewportStyle := pal.System.TextSecondary.Foreground().
		Background(pal.System.Border)
	m.viewport = viewport.New(viewport.WithWidth(60), viewport.WithHeight(15))
	m.viewport.Style = viewportStyle

	return m
}

// Init implements tea.Model
func (m VerifyModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (m VerifyModel) Update(msg tea.Msg) (VerifyModel, tea.Cmd) {
	var cmd tea.Cmd
	var keyMsg tea.KeyPressMsg
	var ok bool
	var vpCmd tea.Cmd

	if !m.isOpen {
		goto end
	}

	keyMsg, ok = msg.(tea.KeyPressMsg)
	if ok {
		switch {
		case keyMsg.String() == "esc":
			// ESC: Cancel if running, otherwise just close (stay in current view)
			switch m.state {
			case RunningVerifyState:
				// Cancel verification
				if m.cancelFunc != nil {
					m.cancelFunc()
				}
				m.state = CancelledVerifyState
				m.isOpen = false
				moduleInfo := m.moduleInfo
				cmd = func() tea.Msg {
					return verifyCancelMsg{moduleInfo: moduleInfo}
				}
			case CompleteVerifyState, FailedVerifyState:
				// Close modal and stay
				m.isOpen = false
			default:
				// Nothing to cancel or close
			}
			goto end

		case keyMsg.String() == "enter":
			// Enter: Continue to review if passed, close if failed
			switch m.state {
			case CompleteVerifyState:
				// Verification passed - continue to review
				m.isOpen = false
				moduleInfo := m.moduleInfo
				cmd = func() tea.Msg {
					return verifyContinueToReviewMsg{moduleInfo: moduleInfo}
				}
			case FailedVerifyState:
				// Verification failed - just close
				m.isOpen = false
			default:
				// Still running; Enter does nothing yet
			}
			goto end

		case key.Matches(keyMsg, m.Keys.ToggleExpand):
			// Allow expand/collapse during running OR when complete/failed (with output)
			if m.state == RunningVerifyState || m.state == CompleteVerifyState || m.state == FailedVerifyState {
				m.isExpanded = !m.isExpanded
				if !m.isExpanded {
					m.horizontalOffset = 0 // Reset horizontal scroll when collapsing
				}
				m = m.updateViewportDimensions()
				// Recalculate modal position after size change
				m = m.recalculatePosition()
			}
			goto end

		case key.Matches(keyMsg, m.Keys.Reverify):
			// Re-verify: close modal and trigger fresh verification
			if m.isCached && (m.state == CompleteVerifyState || m.state == FailedVerifyState) {
				m.isOpen = false
				m.isCached = false
				moduleInfo := m.moduleInfo
				cmd = func() tea.Msg {
					return verifyRerunMsg{moduleInfo: moduleInfo}
				}
			}
			goto end

		case key.Matches(keyMsg, m.Keys.Background):
			if m.state == RunningVerifyState {
				// Push to background
				m.isBackground = true
				m.isOpen = false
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

		case key.Matches(keyMsg, m.Keys.ScrollLeft):
			if m.isExpanded && m.horizontalOffset > 0 {
				m.horizontalOffset -= 10
				if m.horizontalOffset < 0 {
					m.horizontalOffset = 0
				}
			}
			goto end

		case key.Matches(keyMsg, m.Keys.ScrollRight):
			if m.isExpanded {
				m.horizontalOffset += 10
			}
			goto end

		case key.Matches(keyMsg, m.Keys.GotoTop):
			m.viewport.GotoTop()
			goto end

		case key.Matches(keyMsg, m.Keys.GotoBottom):
			m.viewport.GotoBottom()
			goto end
		}
	}

	// Update viewport
	m.viewport, vpCmd = m.viewport.Update(msg)
	cmd = vpCmd

end:
	return m, cmd
}

// View implements tea.Model
func (m VerifyModel) View() (view tea.View) {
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

// Start opens the modal and begins verification
func (m VerifyModel) Start(ctx context.Context, moduleInfo *goutils.ModuleInfo) VerifyModel {
	m.isOpen = true
	m.isBackground = false
	m.isCached = false // Fresh verification, not cached
	m.state = RunningVerifyState
	m.moduleInfo = moduleInfo
	m.toolResults = nil
	m.result = nil
	m.outputBuffer.Reset()
	m.outputLineCount = 0
	m.isExpanded = false
	m.lastOutputLines = nil
	m.horizontalOffset = 0
	m.maxLineWidth = 0

	// Create cancellation context
	m.cancelCtx, m.cancelFunc = context.WithCancel(ctx)

	// Reset viewport and ensure height is constrained
	m.viewport.SetContent("")
	m.viewport.GotoTop()
	m = m.updateViewportDimensions()

	// Calculate modal dimensions and position
	m = m.recalculatePosition()

	return m
}

// AddOutputLine adds a single line of streaming output from a tool
func (m VerifyModel) AddOutputLine(toolName, line string) VerifyModel {
	m.outputLineCount++

	formatted := fmt.Sprintf("[%s] %s", toolName, line)
	m.lastOutputLines = append(m.lastOutputLines, formatted)

	m.outputBuffer.WriteString(formatted)
	m.outputBuffer.WriteString("\n")

	// Update viewport content and scroll to bottom
	m.viewport.SetContent(m.outputBuffer.String())
	m.viewport.GotoBottom()

	return m
}

// AddToolResult adds a streaming tool result
func (m VerifyModel) AddToolResult(tr goutils.ToolResult) VerifyModel {
	m.toolResults = append(m.toolResults, tr)

	// Append to output buffer
	m.outputBuffer.WriteStringf("$ %s\n", tr.Command)
	if tr.Output != "" {
		m.outputBuffer.WriteString(tr.Output)
		if !strings.HasSuffix(tr.Output, "\n") {
			m.outputBuffer.WriteString("\n")
		}
	}
	m.outputBuffer.WriteString("\n")

	// Update viewport content
	m.viewport.SetContent(m.outputBuffer.String())
	m.viewport.GotoBottom()

	return m
}

// Complete marks verification as complete
func (m VerifyModel) Complete(result *goutils.VerifyResult) VerifyModel {
	m.result = result
	m.lastResult = result
	if result.AllPassed {
		m.state = CompleteVerifyState
	} else {
		m.state = FailedVerifyState
	}

	// If in background, mark for notification
	if m.isBackground {
		m.isOpen = true // Reopen to show results
		m.isBackground = false
	}

	// Go to top of output when verification completes
	// (during streaming we scroll to bottom, but once done show from start)
	m.viewport.GotoTop()

	// Recalculate modal dimensions
	m = m.recalculatePosition()

	return m
}

// Close closes the modal
func (m VerifyModel) Close() VerifyModel {
	m.isOpen = false
	return m
}

// IsOpen returns whether the modal is open
func (m VerifyModel) IsOpen() bool {
	return m.isOpen
}

// IsRunning returns whether verification is currently running
func (m VerifyModel) IsRunning() bool {
	return m.state == RunningVerifyState
}

// IsBackground returns whether verification is running in background
func (m VerifyModel) IsBackground() bool {
	return m.isBackground && m.state == RunningVerifyState
}

// State returns the current verification state
func (m VerifyModel) State() VerifyState {
	return m.state
}

// Result returns the verification result (may be nil)
func (m VerifyModel) Result() *goutils.VerifyResult {
	return m.result
}

// CancelContext returns the cancellation context
func (m VerifyModel) CancelContext() context.Context {
	if m.cancelCtx == nil {
		return context.Background()
	}
	return m.cancelCtx
}

// OutputLineCount returns the total number of output lines received during streaming
func (m VerifyModel) OutputLineCount() int {
	return m.outputLineCount
}

// HasLastResult returns true if a previous verification result is available for re-viewing
func (m VerifyModel) HasLastResult() bool {
	return m.lastResult != nil
}

// ShowCachedResult shows a cached verification result with option to re-verify
func (m VerifyModel) ShowCachedResult(moduleInfo *goutils.ModuleInfo, result *goutils.VerifyResult) VerifyModel {
	m.isOpen = true
	m.isBackground = false
	m.moduleInfo = moduleInfo
	m.result = result
	m.lastResult = result
	m.isCached = true // Flag to show "Re-verify" option
	m.isExpanded = false
	m.horizontalOffset = 0

	if result != nil && result.AllPassed {
		m.state = CompleteVerifyState
	} else {
		m.state = FailedVerifyState
	}

	// Build output from cached tool results
	m.outputBuffer.Reset()
	for _, tr := range result.Tools {
		m.outputBuffer.WriteStringf("$ %s\n", tr.Command)
		if tr.Output != "" {
			m.outputBuffer.WriteString(tr.Output)
			if !strings.HasSuffix(tr.Output, "\n") {
				m.outputBuffer.WriteString("\n")
			}
		}
		m.outputBuffer.WriteString("\n")
	}
	m.viewport.SetContent(m.outputBuffer.String())
	m.viewport.GotoTop()

	m = m.updateViewportDimensions()

	// Calculate modal dimensions
	m = m.recalculatePosition()

	return m
}

// ShowLastOutput reopens the modal with the stored last verification output
func (m VerifyModel) ShowLastOutput() VerifyModel {
	m.isOpen = true
	m.isExpanded = true
	m.horizontalOffset = 0
	m.result = m.lastResult

	if m.lastResult.AllPassed {
		m.state = CompleteVerifyState
	} else {
		m.state = FailedVerifyState
	}

	// Rebuild viewport content from saved lines
	m.outputBuffer.Reset()
	for _, line := range m.lastOutputLines {
		m.outputBuffer.WriteString(line)
		m.outputBuffer.WriteString("\n")
	}
	m.viewport.SetContent(m.outputBuffer.String())
	m.viewport.GotoTop()

	// Recalculate modal dimensions
	m = m.recalculatePosition()

	return m
}

// SetSize sets screen dimensions and recalculates viewport dimensions
func (m VerifyModel) SetSize(width, height int) VerifyModel {
	m.screenWidth = width
	m.screenHeight = height

	// Recalculate all viewport dimensions based on new screen size
	m = m.updateViewportDimensions()

	return m
}

// calculateMaxLineWidth returns the visual width of the longest line in the output
func (m VerifyModel) calculateMaxLineWidth() int {
	var maxWidth int
	var lines []string

	if m.outputBuffer == nil || m.outputBuffer.Len() == 0 {
		return 0
	}

	lines = strings.Split(m.outputBuffer.String(), "\n")
	for _, line := range lines {
		w := ansi.StringWidth(line)
		if w > maxWidth {
			maxWidth = w
		}
	}
	return maxWidth
}

// applyHorizontalScroll truncates lines based on horizontal offset
func (m VerifyModel) applyHorizontalScroll(content string, viewWidth int) string {
	var result strings.Builder
	var lines []string

	if m.horizontalOffset == 0 {
		return content
	}

	lines = strings.Split(content, "\n")
	for i, line := range lines {
		if i > 0 {
			result.WriteString("\n")
		}
		// Skip horizontalOffset columns from the left
		scrolled := ansi.TruncateLeft(line, m.horizontalOffset, "")
		// Then truncate to viewWidth
		if viewWidth > 0 {
			scrolled = ansi.Truncate(scrolled, viewWidth, "")
		}
		result.WriteString(scrolled)
	}
	return result.String()
}

// updateViewportDimensions sets viewport width and height based on expanded state and screen size.
// This should be called during state changes (toggle expand, window resize), not during View().
func (m VerifyModel) updateViewportDimensions() VerifyModel {
	// Expanded mode layout (minimal chrome, maximize viewport):
	//   [border top]        = 1 row
	//   [title line]        = 1 row  "Verification Log for <module> - SUCCEEDED (0s)"
	//   [viewport]          = vpHeight rows
	//   [scroll indicator]  = 1 row
	//   [help line]         = 1 row
	//   [border bottom]     = 1 row
	// Total = vpHeight + 5 rows
	//
	// Compact mode layout (with visual spacing):
	//   [border top]
	//   [padding top]       = 1 row
	//   [title + blank]     = 2 rows
	//   [status + blank]    = 2 rows
	//   [results + blank]   = 2 rows (if result available)
	//   [duration + blank]  = 2 rows (if result available)
	//   [help]              = 1 row
	//   [padding bottom]    = 1 row
	//   [border bottom]

	const (
		minExpandedHeight = 10
		minCompactHeight  = 5
		maxCompactHeight  = 15
	)

	if m.isExpanded {
		// Expanded mode: minimal chrome
		// Non-viewport rows: border(2) + title(1) + help(1) = 4
		// (scroll indicator is now on the title line, not its own row)
		const expandedChrome = 4
		const bottomStatusBar = 1 // Leave 1 row for app status bar

		vpHeight := m.screenHeight - expandedChrome - bottomStatusBar
		if vpHeight < minExpandedHeight {
			vpHeight = minExpandedHeight
		}
		m.viewport.SetHeight(vpHeight)

		// Width calculation for expanded mode:
		// Total screen width = border(2) + leftPadding(1) + content + rightPadding(1)
		// So content width = screenWidth - 4
		const borderWidth = 2
		const paddingWidth = 2 // 1 left + 1 right
		vpWidth := m.screenWidth - borderWidth - paddingWidth
		if vpWidth < 40 {
			vpWidth = 40
		}
		m.viewport.SetWidth(vpWidth)
		m.modalContentWidth = m.screenWidth - borderWidth // Total content area inside border

		// DEBUG logging (uses slog which goes to log file, not TUI)
		if m.Logger != nil {
			m.Logger.Debug("EXPANDED dimensions",
				"screenW", m.screenWidth,
				"screenH", m.screenHeight,
				"vpW", vpWidth,
				"vpH", vpHeight,
				"chrome", expandedChrome,
				"bottomBar", bottomStatusBar,
				"expectedModalH", vpHeight+expandedChrome)
		}
	} else {
		// Compact mode: with visual spacing
		const (
			borderLines     = 2
			paddingLines    = 2
			compactTitle    = 2
			compactStatus   = 2
			compactResults  = 2
			compactDuration = 2
			helpLine        = 1
		)
		reservedLines := borderLines + paddingLines + compactTitle + compactStatus + helpLine
		if m.result != nil {
			reservedLines += compactResults + compactDuration
		}

		vpHeight := m.screenHeight - reservedLines
		if vpHeight < minCompactHeight {
			vpHeight = minCompactHeight
		}
		if vpHeight > maxCompactHeight {
			vpHeight = maxCompactHeight
		}
		m.viewport.SetHeight(vpHeight)

		// Compact mode width calculation
		m.modalContentWidth = m.calculateModalContentWidth()
		const viewportMargin = 4
		vpWidth := m.modalContentWidth - viewportMargin
		if vpWidth < 40 {
			vpWidth = 40
		}
		m.viewport.SetWidth(vpWidth)
	}

	return m
}

// recalculatePosition calculates modal position based on expanded/compact state.
// For expanded mode: fills screen HEIGHT (row 1 to near-bottom), but only needed WIDTH (centered)
// For compact mode: centered on screen
func (m VerifyModel) recalculatePosition() VerifyModel {
	modalView := m.renderModal()
	m.width, m.height = teautils.MeasureRenderedView(modalView)

	if m.isExpanded {
		// Expanded mode: fill screen vertically, center horizontally
		// Start at row 0 (top of screen) - the overlay will handle any header offset
		m.lastRow = 0
		// Center horizontally based on modal width
		m.lastCol = (m.screenWidth - m.width) / 2
		if m.lastCol < 0 {
			m.lastCol = 0
		}
	} else {
		// Compact mode: center on screen (CenterModal also shifts up 1 row for visual balance)
		_, _, m.lastRow, m.lastCol = teautils.CenterModal(modalView, m.screenWidth, m.screenHeight)
	}

	return m
}

// calculateModalContentWidth determines the modal content width based on state
func (m VerifyModel) calculateModalContentWidth() int {
	const (
		titlePadding          = 4  // 2 chars padding on each side of title
		minModalWidth         = 62 // Must fit help line: "[enter] Continue  [r] Re-verify  [e] Expand  [esc] Return"
		totalHorizontalChrome = 10 // margin(2) + border(1) + padding(2) per side
	)

	// Start with title width
	moduleName := "(unknown)"
	if m.moduleInfo != nil && m.moduleInfo.Name != "" {
		moduleName = m.moduleInfo.Name
	}
	titleLine := fmt.Sprintf("Verification: %s", moduleName)
	maxWidth := len(titleLine) + titlePadding
	if maxWidth < minModalWidth {
		maxWidth = minModalWidth
	}

	// In expanded mode, grow to fit content
	if m.isExpanded {
		contentWidth := m.calculateMaxLineWidth()
		maxScreenWidth := m.screenWidth - totalHorizontalChrome
		if maxScreenWidth < minModalWidth {
			maxScreenWidth = minModalWidth
		}
		if contentWidth > maxWidth {
			maxWidth = contentWidth
		}
		if maxWidth > maxScreenWidth {
			maxWidth = maxScreenWidth
		}
	}

	return maxWidth
}

// OverlayModal renders the modal centered over the background view
func (m VerifyModel) OverlayModal(background string) (view string) {
	var modalView string
	var row, col int

	if !m.isOpen {
		view = background
		goto end
	}

	modalView = m.View().Content
	row = m.lastRow
	col = m.lastCol

	view = teamodal.OverlayModal(background, modalView, row, col)

end:
	return view
}

// renderModal creates the modal view
func (m VerifyModel) renderModal() (view string) {
	var moduleName string

	// Determine module display name
	if m.moduleInfo != nil && m.moduleInfo.Name != "" {
		moduleName = m.moduleInfo.Name
	} else {
		moduleName = "(unknown)"
	}

	if m.isExpanded {
		// EXPANDED MODE: minimal chrome, maximize viewport
		// Layout: title(1) + viewport(n) + scroll(1) + help(1) = n+3 content rows
		// Border adds 2 more rows (top + bottom) = n+5 total
		view = m.renderExpandedModal(moduleName)
		return view
	}

	// COMPACT MODE: with visual spacing
	view = m.renderCompactModal(moduleName)
	return view
}

// renderExpandedModal renders the full-screen expanded verification log view
func (m VerifyModel) renderExpandedModal(moduleName string) string {
	var content strings.Builder
	// modalContentWidth = screenWidth - borderWidth (total content area inside border)
	// We want 1 space padding on each side, so usable width = modalContentWidth - 2
	contentWidth := m.modalContentWidth - 2 // Account for 1 column padding on each side
	if contentWidth < 40 {
		contentWidth = 40
	}

	// Build scroll indicator for top-right: "<current>/<total>"
	totalLines := m.viewport.TotalLineCount()
	var scrollInfo string
	if totalLines > 0 {
		endLine := m.viewport.YOffset() + m.viewport.Height()
		if endLine > totalLines {
			endLine = totalLines
		}
		scrollInfo = fmt.Sprintf("%d/%d", endLine, totalLines)
	}

	// Title line: centered "Verification Log for <module>" with scroll indicator right-aligned
	// Layout: [1 pad] [left spaces] [title] [right spaces] [scroll indicator] [1 pad]
	// Total width inside border = modalContentWidth
	titleText := fmt.Sprintf("Verification Log for %s", moduleName)
	titleRendered := m.titleStyle.Render(titleText)
	titleWidth := ansi.StringWidth(titleRendered)
	scrollInfoWidth := ansi.StringWidth(scrollInfo)

	// Calculate centering: center title in the space not used by scroll indicator
	// Available = contentWidth - scrollInfoWidth
	availableForTitle := contentWidth - scrollInfoWidth
	leftPadding := (availableForTitle - titleWidth) / 2
	if leftPadding < 0 {
		leftPadding = 0
	}
	rightPadding := availableForTitle - titleWidth - leftPadding
	if rightPadding < 0 {
		rightPadding = 0
	}

	// Build title line: [1 pad] + [leftPadding] + [title] + [rightPadding] + [scrollInfo] + [1 pad]
	content.WriteString(" ") // Left padding (1)
	content.WriteString(strings.Repeat(" ", leftPadding))
	content.WriteString(titleRendered)
	content.WriteString(strings.Repeat(" ", rightPadding))
	content.WriteString(m.outputStyle.Render(scrollInfo))
	content.WriteString(" ") // Right padding (1)
	content.WriteString("\n")

	// Viewport with output (add 1 space padding on left)
	if m.outputBuffer.Len() > 0 {
		vpView := m.viewport.View()
		if m.horizontalOffset > 0 {
			vpView = m.applyHorizontalScroll(vpView, m.viewport.Width())
		}
		// Add 1 space padding to each line of viewport
		vpLines := strings.Split(vpView, "\n")
		for i, line := range vpLines {
			if i > 0 {
				content.WriteString("\n")
			}
			content.WriteString(" ") // Left padding
			content.WriteString(line)
		}
		content.WriteString("\n")
	}

	// Help line (with padding)
	keyStyle := m.palette.System.Accent.Foreground()
	collapseKey := keyStyle.Render("[e]") + " Collapse"
	scrollKeys := ""
	if m.calculateMaxLineWidth() > contentWidth {
		scrollKeys = "  " + keyStyle.Render("[←→]") + " Scroll"
	}
	var helpLine string
	switch m.state {
	case RunningVerifyState:
		helpLine = collapseKey + scrollKeys + "  " + keyStyle.Render("[b]") + " Background  " + keyStyle.Render("[esc]") + " Cancel"
	case CompleteVerifyState:
		if m.isCached {
			helpLine = keyStyle.Render("[enter]") + " Continue  " + keyStyle.Render("[r]") + " Re-verify  " + collapseKey + scrollKeys + "  " + keyStyle.Render("[esc]") + " Return"
		} else {
			helpLine = keyStyle.Render("[enter]") + " Continue  " + collapseKey + scrollKeys + "  " + keyStyle.Render("[esc]") + " Return"
		}
	case FailedVerifyState:
		if m.isCached {
			helpLine = keyStyle.Render("[r]") + " Re-verify  " + collapseKey + scrollKeys + "  " + keyStyle.Render("[esc]") + " Close"
		} else {
			helpLine = collapseKey + scrollKeys + "  " + keyStyle.Render("[esc]") + " Close"
		}
	default:
		helpLine = keyStyle.Render("[esc]") + " Close"
	}
	helpLine = teautils.RenderCenteredLine(helpLine, lipgloss.NewStyle(), contentWidth)
	content.WriteString(" ") // Left padding for help line
	content.WriteString(helpLine)

	// Apply border with NO padding (content flush to border)
	view := m.borderStyle.Padding(0).Render(content.String())

	// DEBUG: measure actual rendered view (uses slog which goes to log file, not TUI)
	if m.Logger != nil {
		actualW, actualH := teautils.MeasureRenderedView(view)
		expectedH := m.viewport.Height() + 4 // title + viewport + help + 2 borders
		m.Logger.Debug("RENDER expanded modal",
			"actualW", actualW,
			"actualH", actualH,
			"expectedH", expectedH,
			"vpH", m.viewport.Height(),
			"contentW", contentWidth)
	}

	return view
}

// renderCompactModal renders the centered compact verification summary view
func (m VerifyModel) renderCompactModal(moduleName string) string {
	var content strings.Builder

	maxWidth := m.modalContentWidth
	if maxWidth == 0 {
		maxWidth = m.calculateModalContentWidth()
	}

	// Title
	titleLine := fmt.Sprintf("Verification: %s", moduleName)
	titleLine = teautils.RenderCenteredLine(titleLine, m.titleStyle, maxWidth)
	content.WriteString(titleLine)
	content.WriteString("\n\n")

	// Status line
	var statusLine string
	switch m.state {
	case RunningVerifyState:
		statusLine = m.runningStyle.Render("Running verification...")
	case CompleteVerifyState:
		if m.isCached {
			statusLine = m.passedStyle.Render("SUCCEEDED (cached)")
		} else {
			statusLine = m.passedStyle.Render("SUCCEEDED")
		}
	case FailedVerifyState:
		if m.isCached {
			statusLine = m.failedStyle.Render("FAILED (cached)")
		} else {
			statusLine = m.failedStyle.Render("FAILED")
		}
	case CancelledVerifyState:
		statusLine = m.runningStyle.Render("Cancelled")
	default:
		statusLine = "Idle"
	}
	statusLine = teautils.RenderCenteredLine(statusLine, lipgloss.NewStyle(), maxWidth)
	content.WriteString(statusLine)
	content.WriteString("\n\n")

	// Tool results summary (if available)
	if m.result != nil {
		var summaryParts []string
		for _, tr := range m.result.Tools {
			var symbol string
			var style lipgloss.Style
			switch tr.Status {
			case goutils.StatusPassed:
				symbol = goutils.StatusPassed.Symbol()
				style = m.passedStyle
			case goutils.StatusFailed:
				symbol = goutils.StatusFailed.Symbol()
				style = m.failedStyle
			case goutils.StatusSkipped:
				symbol = goutils.StatusSkipped.Symbol()
				style = m.runningStyle
			default:
				symbol = "?"
				style = m.outputStyle
			}
			summaryParts = append(summaryParts, style.Render(fmt.Sprintf("%s %s", symbol, tr.Name)))
		}
		summaryLine := strings.Join(summaryParts, "  ")
		summaryLine = teautils.RenderCenteredLine(summaryLine, lipgloss.NewStyle(), maxWidth)
		content.WriteString(summaryLine)
		content.WriteString("\n\n")

		// Duration
		durationLine := fmt.Sprintf("Duration: %s", m.result.Duration.Round(time.Millisecond))
		durationLine = teautils.RenderCenteredLine(durationLine, m.outputStyle, maxWidth)
		content.WriteString(durationLine)
		content.WriteString("\n\n")
	} else if m.state == RunningVerifyState {
		// Running state: show line counter
		counterLine := fmt.Sprintf("Processing... (%d lines)", m.outputLineCount)
		counterLine = teautils.RenderCenteredLine(counterLine, m.outputStyle, maxWidth)
		content.WriteString(counterLine)
		content.WriteString("\n")
	}

	// Help line
	keyStyle := m.palette.System.Accent.Foreground()
	expandKey := keyStyle.Render("[e]") + " Expand"
	reverifyKey := keyStyle.Render("[r]") + " Re-verify"
	var helpLine string
	switch m.state {
	case RunningVerifyState:
		helpLine = expandKey + "  " + keyStyle.Render("[b]") + " Background  " + keyStyle.Render("[esc]") + " Cancel"
	case CompleteVerifyState:
		if m.isCached {
			helpLine = keyStyle.Render("[enter]") + " Continue  " + reverifyKey + "  " + expandKey + "  " + keyStyle.Render("[esc]") + " Return"
		} else {
			helpLine = keyStyle.Render("[enter]") + " Continue  " + expandKey + "  " + keyStyle.Render("[esc]") + " Return"
		}
	case FailedVerifyState:
		if m.isCached {
			helpLine = reverifyKey + "  " + expandKey + "  " + keyStyle.Render("[esc]") + " Close"
		} else {
			helpLine = expandKey + "  " + keyStyle.Render("[esc]") + " Close"
		}
	default:
		helpLine = keyStyle.Render("[esc]") + " Close"
	}
	helpLine = teautils.RenderCenteredLine(helpLine, lipgloss.NewStyle(), maxWidth)
	content.WriteString(helpLine)

	// Apply border with standard padding
	return teautils.ApplyBoxBorder(m.borderStyle, content.String())
}
