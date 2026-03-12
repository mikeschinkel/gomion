package gomtui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mikeschinkel/go-dt"
)

// DiffPaneModel displays code with syntax highlighting and gutter indicators
type DiffPaneModel struct {
	viewport viewport.Model
	lines    []string // Highlighted code lines
	rawLines []string // Raw lines for checksum/comparison

	// Gutter state
	gutterChars  []rune           // '1', '2', 'c', or ' ' per line
	gutterColors []color.Color // Color per line

	// Selection state
	cursorLine     int
	selectionStart int // -1 if no selection
	selectionEnd   int // -1 if no selection

	// Display
	width   int
	height  int
	focused bool
}

// NewDiffPaneModel creates a new diff pane
func NewDiffPaneModel(width, height int) DiffPaneModel {
	var vp viewport.Model

	vp = viewport.New(viewport.WithWidth(width), viewport.WithHeight(height))

	return DiffPaneModel{
		viewport:       vp,
		lines:          []string{},
		rawLines:       []string{},
		gutterChars:    []rune{},
		gutterColors:   []color.Color{},
		cursorLine:     0,
		selectionStart: -1,
		selectionEnd:   -1,
		width:          width,
		height:         height,
		focused:        false,
	}
}

// SetContent loads file content with syntax highlighting
func (m DiffPaneModel) SetContent(content string, filename dt.RelFilepath) DiffPaneModel {
	var lexName string
	var lines []string
	var err error

	m.rawLines = strings.Split(content, "\n")

	lexName = DetectChromaLexerName(filename)
	lines, err = HighlightLines(content, lexName)
	if err != nil {
		lines = m.rawLines
	}

	m.lines = lines
	m.gutterChars = make([]rune, len(m.lines))
	m.gutterColors = make([]color.Color, len(m.lines))

	for i := range m.gutterChars {
		m.gutterChars[i] = ' '
	}

	m.cursorLine = 0
	m.selectionStart = -1
	m.selectionEnd = -1

	m = m.updateViewport()

	return m
}

// SetGutter updates gutter indicators for all lines
func (m DiffPaneModel) SetGutter(chars []rune, colors []color.Color) DiffPaneModel {
	if len(chars) == len(m.lines) && len(colors) == len(m.lines) {
		m.gutterChars = chars
		m.gutterColors = colors
		m = m.updateViewport()
	}

	return m
}

// MoveCursorUp moves cursor up one line
func (m DiffPaneModel) MoveCursorUp() DiffPaneModel {
	if m.cursorLine > 0 {
		m.cursorLine--
		m.selectionStart = -1
		m.selectionEnd = -1
		m = m.ensureCursorVisible()
		m = m.updateViewport()
	}

	return m
}

// MoveCursorDown moves cursor down one line
func (m DiffPaneModel) MoveCursorDown() DiffPaneModel {
	if m.cursorLine < len(m.lines)-1 {
		m.cursorLine++
		m.selectionStart = -1
		m.selectionEnd = -1
		m = m.ensureCursorVisible()
		m = m.updateViewport()
	}

	return m
}

// PageUp moves cursor up by one page
func (m DiffPaneModel) PageUp() DiffPaneModel {
	pageSize := m.height - 1
	if pageSize < 1 {
		pageSize = 1
	}

	newCursorLine := m.cursorLine - pageSize
	if newCursorLine < 0 {
		newCursorLine = 0
	}

	m.cursorLine = newCursorLine
	m.selectionStart = -1
	m.selectionEnd = -1
	m = m.ensureCursorVisible()
	m = m.updateViewport()

	return m
}

// PageDown moves cursor down by one page
func (m DiffPaneModel) PageDown() DiffPaneModel {
	pageSize := m.height - 1
	if pageSize < 1 {
		pageSize = 1
	}

	newCursorLine := m.cursorLine + pageSize
	if newCursorLine >= len(m.lines) {
		newCursorLine = len(m.lines) - 1
	}

	m.cursorLine = newCursorLine
	m.selectionStart = -1
	m.selectionEnd = -1
	m = m.ensureCursorVisible()
	m = m.updateViewport()

	return m
}

// GoToTop jumps to the beginning of the file
func (m DiffPaneModel) GoToTop() DiffPaneModel {
	m.cursorLine = 0
	m.selectionStart = -1
	m.selectionEnd = -1
	m = m.ensureCursorVisible()
	m = m.updateViewport()

	return m
}

// GoToBottom jumps to the end of the file
func (m DiffPaneModel) GoToBottom() DiffPaneModel {
	if len(m.lines) > 0 {
		m.cursorLine = len(m.lines) - 1
	}
	m.selectionStart = -1
	m.selectionEnd = -1
	m = m.ensureCursorVisible()
	m = m.updateViewport()

	return m
}

// ExtendSelectionUp extends selection upward
func (m DiffPaneModel) ExtendSelectionUp() DiffPaneModel {
	if m.selectionStart == -1 {
		m.selectionStart = m.cursorLine
		m.selectionEnd = m.cursorLine
	}

	if m.cursorLine > 0 {
		m.cursorLine--
		m.selectionStart = m.cursorLine
		m = m.ensureCursorVisible()
		m = m.updateViewport()
	}

	return m
}

// ExtendSelectionDown extends selection downward
func (m DiffPaneModel) ExtendSelectionDown() DiffPaneModel {
	if m.selectionStart == -1 {
		m.selectionStart = m.cursorLine
		m.selectionEnd = m.cursorLine
	}

	if m.cursorLine < len(m.lines)-1 {
		m.cursorLine++
		m.selectionEnd = m.cursorLine
		m = m.ensureCursorVisible()
		m = m.updateViewport()
	}

	return m
}

// ClearSelection clears the current selection
func (m DiffPaneModel) ClearSelection() DiffPaneModel {
	m.selectionStart = -1
	m.selectionEnd = -1
	m = m.updateViewport()

	return m
}

// GetSelectedLines returns the selected line range (inclusive)
func (m DiffPaneModel) GetSelectedLines() (start, end int) {
	if m.selectionStart == -1 || m.selectionEnd == -1 {
		start = -1
		end = -1
		goto done
	}

	start = m.selectionStart
	end = m.selectionEnd

	if start > end {
		start, end = end, start
	}

done:
	return start, end
}

// RawLines returns the raw line content without syntax highlighting
// This is used by teadiffview.SplitDiffModel for horizontal scrolling calculations
func (m DiffPaneModel) RawLines() []string {
	return m.rawLines
}

// Focus sets the model to focused state
func (m DiffPaneModel) Focus() DiffPaneModel {
	m.focused = true
	m = m.updateViewport()

	return m
}

// Blur sets the model to unfocused state
func (m DiffPaneModel) Blur() DiffPaneModel {
	m.focused = false
	m = m.updateViewport()

	return m
}

// Init initializes the model
func (m DiffPaneModel) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model
func (m DiffPaneModel) Update(msg tea.Msg) (DiffPaneModel, tea.Cmd) {
	var cmd tea.Cmd

	m.viewport, cmd = m.viewport.Update(msg)

	return m, cmd
}

// View renders the diff pane
func (m DiffPaneModel) View() tea.View {
	return tea.NewView(m.viewport.View())
}

// SetSize updates the model dimensions
func (m DiffPaneModel) SetSize(width, height int) DiffPaneModel {
	m.width = width
	m.height = height
	m.viewport.SetWidth(width)
	m.viewport.SetHeight(height)
	m = m.updateViewport()

	return m
}

// updateViewport regenerates the viewport content
func (m DiffPaneModel) updateViewport() DiffPaneModel {
	var rendered []string
	var line string
	var start int
	var end int
	var isSelected bool
	var isCursor bool

	start, end = m.GetSelectedLines()

	rendered = make([]string, len(m.lines))
	for i := range m.lines {
		isSelected = (start != -1 && end != -1 && i >= start && i <= end)
		isCursor = (i == m.cursorLine && start == -1) // Only highlight cursor if no selection
		line = m.renderLine(i, isSelected, isCursor)
		rendered[i] = line
	}

	m.viewport.SetContent(strings.Join(rendered, "\n"))

	return m
}

// renderLine renders a single line with gutter and highlighting
func (m DiffPaneModel) renderLine(lineNum int, selected bool, isCursor bool) (result string) {
	const gutterWidth = 2 // Gutter char + space
	var gutterChar rune
	var gutterColor color.Color
	var gutterStyle lipgloss.Style
	var gutter string
	var code string
	var lineStyle lipgloss.Style

	if lineNum >= len(m.lines) {
		result = ""
		goto end
	}

	gutterChar = ' '
	if lineNum < len(m.gutterChars) {
		gutterChar = m.gutterChars[lineNum]
	}

	// Highlight selected lines or cursor line when focused
	if m.focused && (selected || isCursor) {
		// Use plain text (no syntax highlighting) for reverse video lines
		// This avoids ANSI code conflicts and is simpler
		if lineNum < len(m.rawLines) {
			code = m.rawLines[lineNum]
		} else {
			code = ""
		}

		// Simple gutter without styling for highlighted lines
		gutter = string(gutterChar) + " "

		// Pad to viewport width (already includes empirical adjustments) and apply reverse video
		paddedLine := fmt.Sprintf("%-*s", m.width, gutter+code)
		lineStyle = lipgloss.NewStyle().Reverse(true)
		result = lineStyle.Render(paddedLine)
		goto end
	}

	// Normal rendering with syntax highlighting
	gutterStyle = lipgloss.NewStyle()
	if lineNum < len(m.gutterColors) && gutterChar != ' ' {
		gutterColor = m.gutterColors[lineNum]
		gutterStyle = gutterStyle.Background(gutterColor).Reverse(true)
	}

	gutter = gutterStyle.Render(string(gutterChar)) + " "
	code = m.lines[lineNum] // Syntax highlighted
	result = gutter + code

end:
	return result
}

// YOffset returns the current viewport scroll position
func (m DiffPaneModel) YOffset() int {
	return m.viewport.YOffset()
}

// SetYOffset sets the viewport scroll position
func (m DiffPaneModel) SetYOffset(yOffset int) DiffPaneModel {
	m.viewport.SetYOffset(yOffset)

	return m
}

// ensureCursorVisible scrolls the viewport to keep the cursor visible
func (m DiffPaneModel) ensureCursorVisible() DiffPaneModel {
	var viewportTop int
	var viewportBottom int

	viewportTop = m.viewport.YOffset()
	viewportBottom = m.viewport.YOffset() + m.viewport.Height() - 1

	// Cursor above visible area - scroll up
	if m.cursorLine < viewportTop {
		m.viewport.SetYOffset(m.cursorLine)
	}

	// Cursor below visible area - scroll down
	if m.cursorLine > viewportBottom {
		m.viewport.SetYOffset(m.cursorLine - m.viewport.Height() + 1)
	}

	return m
}
