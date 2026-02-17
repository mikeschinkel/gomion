package gomtui

import (
	"fmt"
	"log/slog"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/go-dt"

	"github.com/mikeschinkel/gomion/gommod/gitutils"
)

const scrollStep = 4 // Characters to scroll per horizontal key press

// SelectAction tracks Ctrl+A toggle state
type SelectAction int

const (
	SelectActionNone SelectAction = iota
	SelectActionBlock
	SelectActionAllBlocks
)

// SplitDiffPaneModel displays two diff panes side-by-side with synchronized scrolling
type SplitDiffPaneModel struct {
	// Shared state
	xOffset int // Horizontal scroll offset (shared)

	// Cursor and scroll for aligned diff mode
	cursorIndex     int // Current index in alignedLines array
	cursorScreenRow int // Desired screen row for cursor (0 = top, height-1 = bottom)

	// Selection state
	selectionStart   int          // -1 if no selection, otherwise start row index
	selectionEnd     int          // -1 if no selection, otherwise end row index (inclusive)
	lastSelectAction SelectAction // Track Ctrl+A toggle state

	// Dimensions
	splitContentWidth int // Width of content for ONE side (excluding line numbers)
	width             int // Total width (both sides + separator + borders)
	height            int

	// Line numbers
	leftLineNumWidth  int // Width of left pane line number column
	rightLineNumWidth int // Width of right pane line number column

	// Gutter state (commit group indicators)
	gutterChars  []rune           // '1'-'8' or ' ' per row in m.rows
	gutterColors []lipgloss.Color // Color per row in m.rows

	// Split pane diff mode
	rows []SplitPaneRow // Split pane rows

	// Display
	focused bool

	// Logging
	Logger *slog.Logger
}

// NewSplitDiffPaneModel creates a new split diff pane
func NewSplitDiffPaneModel(splitContentWidth, height int, logger *slog.Logger) SplitDiffPaneModel {
	return SplitDiffPaneModel{
		splitContentWidth: splitContentWidth,
		width:             5 + 2*splitContentWidth, // border(4) + separator(1) + 2*content
		height:            height,
		leftLineNumWidth:  4,  // Minimum width for line numbers
		rightLineNumWidth: 4,  // Minimum width for line numbers
		selectionStart:    -1, // No selection
		selectionEnd:      -1, // No selection
		Logger:            logger,
	}
}

// SetContent loads split pane diff using new SplitPaneRow approach
func (m SplitDiffPaneModel) SetContent(changes *gitutils.FileChanges, relPath dt.RelFilepath) SplitDiffPaneModel {
	var language string
	var maxLeftNum int
	var maxRightNum int
	var err error

	// Build split pane rows from FileChanges
	m.rows = m.buildSplitPaneDiff(changes)

	// DEBUG: Log row structure to diagnose blank space issue
	if m.Logger != nil {
		m.Logger.Info("Built split pane rows", "total", len(m.rows), "file", relPath)
		for i := 0; i < min(30, len(m.rows)); i++ {
			commitType := "TextLine"
			actualType := "TextLine"
			if _, ok := m.rows[i].CommitLine.(*BlockMarker); ok {
				commitType = "HunkRef"
			} else if _, ok := m.rows[i].CommitLine.(*PlaceholderLine); ok {
				commitType = "Placeholder"
			}
			if _, ok := m.rows[i].ActualLine.(*BlockMarker); ok {
				actualType = "HunkRef"
			} else if _, ok := m.rows[i].ActualLine.(*PlaceholderLine); ok {
				actualType = "Placeholder"
			}
			m.Logger.Info("Row",
				"idx", i,
				"commitLineNo", m.rows[i].CommitLine.LineNo(),
				"commitType", commitType,
				"actualLineNo", m.rows[i].ActualLine.LineNo(),
				"actualType", actualType,
				"blockIdx", m.rows[i].BlockIndex,
			)
		}
	}

	// Apply syntax highlighting to TextLine content
	language = DetectChromaLexerName(relPath)
	for i := range m.rows {
		// Highlight left pane
		if textLine, ok := m.rows[i].CommitLine.(*TextLine); ok {
			textLine.Text, err = HighlightCode(textLine.Text, language)
			if err != nil {
				// Keep original text on error
			}
		}
		// Highlight right pane
		if textLine, ok := m.rows[i].ActualLine.(*TextLine); ok {
			textLine.Text, err = HighlightCode(textLine.Text, language)
			if err != nil {
				// Keep original text on error
			}
		}

		// Track max line numbers (check for nil to avoid panic)
		if m.rows[i].CommitLine != nil && m.rows[i].CommitLine.LineNo() > maxLeftNum {
			maxLeftNum = m.rows[i].CommitLine.LineNo()
		}
		if m.rows[i].ActualLine != nil && m.rows[i].ActualLine.LineNo() > maxRightNum {
			maxRightNum = m.rows[i].ActualLine.LineNo()
		}
	}

	// Calculate line number widths based on max line numbers
	m.leftLineNumWidth = calculateLineNumberWidth(maxLeftNum)
	m.rightLineNumWidth = calculateLineNumberWidth(maxRightNum)

	// Reset cursor, scroll, and selection
	m.cursorIndex = 0
	m.cursorScreenRow = 0
	m.xOffset = 0
	m.selectionStart = -1
	m.selectionEnd = -1
	m.lastSelectAction = SelectActionNone

	return m
}

// calculateLineNumberWidth returns the width needed for line numbers
// Format: <space(s)><digits><space>
// Examples: "  1 " (4 chars), " 10 " (4 chars), " 100 " (5 chars), " 1000 " (6 chars)
func calculateLineNumberWidth(lineCount int) int {
	var numDigits int

	if lineCount == 0 {
		return 4 // Minimum width for empty files
	}

	// Count digits in line count
	numDigits = len(fmt.Sprintf("%d", lineCount))

	// For single digit (1-9), use 2 leading spaces
	if numDigits == 1 {
		return 4 // "  1 "
	}

	// For multi-digit, use 1 leading space + digits + 1 trailing space
	return 1 + numDigits + 1
}

// SetGutter updates gutter indicators for commit group assignments
// chars and colors arrays should have one entry per row in m.rows
func (m SplitDiffPaneModel) SetGutter(chars []rune, colors []lipgloss.Color) SplitDiffPaneModel {
	if len(chars) == len(m.rows) && len(colors) == len(m.rows) {
		m.gutterChars = chars
		m.gutterColors = colors
	}
	return m
}

// MoveCursorUp moves cursor up in the aligned lines array
func (m SplitDiffPaneModel) MoveCursorUp() SplitDiffPaneModel {
	if m.cursorIndex > 0 {
		// Check if CURRENT position (before moving) is in a change block
		currentInBlock := m.cursorIndex < len(m.rows) && m.rows[m.cursorIndex].BlockIndex > 0

		m.cursorIndex--

		// If we WERE in a change block: scroll (keep cursorScreenRow fixed)
		// If we were NOT in a change block: move cursor up on screen until top
		if currentInBlock {
			// In change block: scroll (keep cursor at same screen row)
		} else {
			// Outside change block: move cursor up on screen
			if m.cursorScreenRow > 0 {
				m.cursorScreenRow--
			}
		}
	}

	return m
}

// MoveCursorDown moves cursor down in the aligned lines array
func (m SplitDiffPaneModel) MoveCursorDown() SplitDiffPaneModel {
	// Allow scrolling past end of file by m.height rows (so last line can be at top)
	if len(m.rows) == 0 {
		return m
	}

	maxCursorIndex := len(m.rows) - 1 + m.height
	if m.cursorIndex < maxCursorIndex {
		// Check if CURRENT position (before moving) is in a change block
		currentInBlock := m.cursorIndex < len(m.rows) && m.rows[m.cursorIndex].BlockIndex > 0

		m.cursorIndex++
		pastEndOfFile := m.cursorIndex >= len(m.rows)

		// If we WERE in a change block or now past EOF: scroll (keep cursorScreenRow fixed)
		// If we were NOT in a change block: move cursor down on screen until bottom
		if currentInBlock || pastEndOfFile {
			// In change block or past EOF: scroll (keep cursor at same screen row)
		} else {
			// Outside change block: move cursor down on screen
			if m.cursorScreenRow < m.height-1 {
				m.cursorScreenRow++
			}
		}
	}

	return m
}

// PageDown moves cursor down by one page
func (m SplitDiffPaneModel) PageDown() SplitDiffPaneModel {
	var pageSize int
	var targetIndex int
	var maxIndex int

	if len(m.rows) == 0 {
		return m
	}

	// Calculate page size (standard: viewport minus 1 for overlap)
	pageSize = m.height - 1
	if pageSize < 1 {
		pageSize = 1
	}

	// Calculate target position
	targetIndex = m.cursorIndex + pageSize

	// Clamp to valid range (allow scrolling past end like MoveCursorDown does)
	maxIndex = len(m.rows) - 1 + m.height
	if targetIndex > maxIndex {
		targetIndex = maxIndex
	}

	m.cursorIndex = targetIndex

	// Calculate correct cursorScreenRow for the new position
	// This ensures both panes render the cursor at the same screen row
	m = m.calculateCursorScreenRow()

	return m
}

// PageUp moves cursor up by one page
func (m SplitDiffPaneModel) PageUp() SplitDiffPaneModel {
	var pageSize int
	var targetIndex int

	if len(m.rows) == 0 {
		return m
	}

	// Calculate page size
	pageSize = m.height - 1
	if pageSize < 1 {
		pageSize = 1
	}

	// Calculate target position
	targetIndex = m.cursorIndex - pageSize
	if targetIndex < 0 {
		targetIndex = 0
	}

	m.cursorIndex = targetIndex

	// Calculate correct cursorScreenRow for the new position
	m = m.calculateCursorScreenRow()

	return m
}

// GoToTop jumps to the beginning of the file
func (m SplitDiffPaneModel) GoToTop() SplitDiffPaneModel {
	m.cursorIndex = 0
	m.cursorScreenRow = 0
	return m
}

// GoToBottom jumps to the end of the file
func (m SplitDiffPaneModel) GoToBottom() SplitDiffPaneModel {
	if len(m.rows) == 0 {
		return m
	}

	// Go to last actual row (not past end)
	m.cursorIndex = len(m.rows) - 1

	// Position cursor at bottom of viewport
	m.cursorScreenRow = m.height - 1

	// Handle small files (fewer rows than viewport height)
	if m.cursorIndex < m.cursorScreenRow {
		m.cursorScreenRow = m.cursorIndex
	}

	return m
}

// ExtendSelectionUp extends or starts selection upward
func (m SplitDiffPaneModel) ExtendSelectionUp() SplitDiffPaneModel {
	if m.cursorIndex <= 0 {
		return m
	}

	if m.selectionStart == -1 {
		// Start new selection from current cursor
		m.selectionStart = m.cursorIndex
		m.selectionEnd = m.cursorIndex
	}

	// Extend selection upward
	m.cursorIndex--
	m.selectionStart = m.cursorIndex

	// Clear Ctrl+A toggle state when manually extending
	m.lastSelectAction = SelectActionNone

	return m
}

// ExtendSelectionDown extends or starts selection downward
func (m SplitDiffPaneModel) ExtendSelectionDown() SplitDiffPaneModel {
	if m.cursorIndex >= len(m.rows)-1 {
		return m
	}

	if m.selectionStart == -1 {
		// Start new selection from current cursor
		m.selectionStart = m.cursorIndex
		m.selectionEnd = m.cursorIndex
	}

	// Extend selection downward
	m.cursorIndex++
	m.selectionEnd = m.cursorIndex

	// Clear Ctrl+A toggle state when manually extending
	m.lastSelectAction = SelectActionNone

	return m
}

// ClearSelection clears any active selection
func (m SplitDiffPaneModel) ClearSelection() SplitDiffPaneModel {
	m.selectionStart = -1
	m.selectionEnd = -1
	m.lastSelectAction = SelectActionNone
	return m
}

// HasSelection returns true if there is an active selection
func (m SplitDiffPaneModel) HasSelection() bool {
	return m.selectionStart != -1 && m.selectionEnd != -1
}

// SelectCurrentBlock selects all rows in the current change block
func (m SplitDiffPaneModel) SelectCurrentBlock() SplitDiffPaneModel {
	start, end := m.getBlockRange(m.cursorIndex)
	if start == -1 || end == -1 {
		return m
	}

	// Check if cursor is on an unchanged line (BlockIndex == 0)
	if m.cursorIndex < len(m.rows) && m.rows[m.cursorIndex].BlockIndex == 0 {
		// Not in a change block - just select cursor line
		m.selectionStart = m.cursorIndex
		m.selectionEnd = m.cursorIndex
		return m
	}

	m.selectionStart = start
	m.selectionEnd = end
	return m
}

// SelectAllBlocks selects all change blocks in the file
func (m SplitDiffPaneModel) SelectAllBlocks() SplitDiffPaneModel {
	if len(m.rows) == 0 {
		return m
	}

	// Find first and last rows that are part of change blocks
	firstBlock := -1
	lastBlock := -1

	for i, row := range m.rows {
		if row.BlockIndex > 0 {
			if firstBlock == -1 {
				firstBlock = i
			}
			lastBlock = i
		}
	}

	if firstBlock == -1 {
		// No change blocks in file
		return m
	}

	m.selectionStart = firstBlock
	m.selectionEnd = lastBlock
	// Move cursor to start of selection so all blocks are visible/included
	m.cursorIndex = firstBlock
	m.cursorScreenRow = 0
	return m
}

// ToggleBlockSelection cycles through: current block -> all blocks -> no selection
func (m SplitDiffPaneModel) ToggleBlockSelection() SplitDiffPaneModel {
	switch m.lastSelectAction {
	case SelectActionNone:
		// First press: select current block
		m = m.SelectCurrentBlock()
		m.lastSelectAction = SelectActionBlock
	case SelectActionBlock:
		// Second press: select all blocks
		m = m.SelectAllBlocks()
		m.lastSelectAction = SelectActionAllBlocks
	case SelectActionAllBlocks:
		// Third press: clear selection
		m = m.ClearSelection()
		m.lastSelectAction = SelectActionNone
	}
	return m
}

// IsRowSelected returns true if the given row index is within the selection range
func (m SplitDiffPaneModel) IsRowSelected(rowIdx int) bool {
	if m.selectionStart == -1 || m.selectionEnd == -1 {
		return false
	}
	return rowIdx >= m.selectionStart && rowIdx <= m.selectionEnd
}

// ScrollLeft scrolls horizontally to the left
func (m SplitDiffPaneModel) ScrollLeft() SplitDiffPaneModel {
	m.xOffset -= scrollStep
	if m.xOffset < 0 {
		m.xOffset = 0
	}
	return m
}

// ScrollRight scrolls horizontally to the right
func (m SplitDiffPaneModel) ScrollRight() SplitDiffPaneModel {
	m.xOffset += scrollStep
	return m
}

// ScrollToColumn scrolls to a specific column
func (m SplitDiffPaneModel) ScrollToColumn(col int) SplitDiffPaneModel {
	m.xOffset = col
	if m.xOffset < 0 {
		m.xOffset = 0
	}
	return m
}

// ScrollToEnd scrolls to show the end of the longest line
func (m SplitDiffPaneModel) ScrollToEnd() SplitDiffPaneModel {
	var maxWidth int
	var w int

	// Find longest line in both sides of rows
	for _, row := range m.rows {
		if textLine, ok := row.CommitLine.(*TextLine); ok {
			w = ansi.StringWidth(textLine.Text)
			if w > maxWidth {
				maxWidth = w
			}
		}
		if textLine, ok := row.ActualLine.(*TextLine); ok {
			w = ansi.StringWidth(textLine.Text)
			if w > maxWidth {
				maxWidth = w
			}
		}
	}

	// Set offset to show end of lines
	if maxWidth > m.splitContentWidth {
		m.xOffset = maxWidth - m.splitContentWidth
	}

	return m
}

// SetSize updates dimensions
func (m SplitDiffPaneModel) SetSize(splitContentWidth, height int) SplitDiffPaneModel {
	m.splitContentWidth = splitContentWidth
	m.width = 5 + 2*splitContentWidth
	m.height = height
	return m
}

// Focus sets the model to focused state
func (m SplitDiffPaneModel) Focus() SplitDiffPaneModel {
	m.focused = true
	return m
}

// Blur sets the model to unfocused state
func (m SplitDiffPaneModel) Blur() SplitDiffPaneModel {
	m.focused = false
	return m
}

// Init initializes the model
func (m SplitDiffPaneModel) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m SplitDiffPaneModel) Update(msg tea.Msg) (SplitDiffPaneModel, tea.Cmd) {
	// No message handling needed for now
	return m, nil
}

// View renders the split diff pane content (without border - parent applies border)
func (m SplitDiffPaneModel) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	if len(m.rows) == 0 {
		return "No diff to display"
	}

	return m.viewSplitPane()
}

// calculateCursorScreenRow calculates the correct screen row for the cursor
// after PageUp/PageDown operations. It must account for both panes having
// different numbers of visible lines above the cursor position.
func (m SplitDiffPaneModel) calculateCursorScreenRow() SplitDiffPaneModel {
	if m.cursorIndex >= len(m.rows) {
		// Past end of file - keep current screen row but clamp
		if m.cursorScreenRow > m.height-1 {
			m.cursorScreenRow = m.height - 1
		}
		return m
	}

	// Count visible lines from row 0 to cursor position for each pane
	leftVisible := m.countVisibleLinesUpTo(m.cursorIndex, true)
	rightVisible := m.countVisibleLinesUpTo(m.cursorIndex, false)

	// The limiting pane determines max cursor screen row
	// (we can't put cursor at screen row 15 if one pane only has 10 visible lines above)
	maxScreenRow := leftVisible
	if rightVisible < maxScreenRow {
		maxScreenRow = rightVisible
	}

	// Clamp cursorScreenRow to what both panes can actually render
	if m.cursorScreenRow > maxScreenRow {
		m.cursorScreenRow = maxScreenRow
	}
	if m.cursorScreenRow > m.height-1 {
		m.cursorScreenRow = m.height - 1
	}
	if m.cursorScreenRow < 0 {
		m.cursorScreenRow = 0
	}

	return m
}

// countVisibleLinesUpTo counts non-placeholder lines from row 0 up to (but not including) targetIdx
func (m SplitDiffPaneModel) countVisibleLinesUpTo(targetIdx int, isLeftPane bool) int {
	count := 0
	for i := 0; i < targetIdx && i < len(m.rows); i++ {
		row := m.rows[i]
		if isLeftPane {
			if _, isPlaceholder := row.CommitLine.(*PlaceholderLine); !isPlaceholder {
				count++
			}
		} else {
			if _, isPlaceholder := row.ActualLine.(*PlaceholderLine); !isPlaceholder {
				count++
			}
		}
	}
	return count
}

// getBlockRange returns the start and end indices of the change block containing cursorRow
func (m SplitDiffPaneModel) getBlockRange(cursorRow int) (start, end int) {
	if cursorRow < 0 || cursorRow >= len(m.rows) {
		return -1, -1
	}

	blockID := m.rows[cursorRow].BlockIndex
	if blockID == 0 {
		return cursorRow, cursorRow // Not in a change block
	}

	// Find start of block
	start = cursorRow
	for start > 0 && m.rows[start-1].BlockIndex == blockID {
		start--
	}

	// Find end of block
	end = cursorRow
	for end < len(m.rows)-1 && m.rows[end+1].BlockIndex == blockID {
		end++
	}

	return start, end
}

// calculatePaneStartIdx counts backwards from cursor, skipping PlaceholderLines,
// to find the start index for a specific pane so cursor appears at target screen row
func (m SplitDiffPaneModel) calculatePaneStartIdx(cursorIdx, targetScreenRow int, isLeftPane bool) int {
	// Find effective cursor index: if cursor is on a placeholder, use the previous visible row.
	// This ensures that moving the cursor to a placeholder doesn't scroll that pane,
	// since placeholders don't occupy screen rows.
	effectiveCursorIdx := cursorIdx
	if effectiveCursorIdx < len(m.rows) {
		for effectiveCursorIdx > 0 {
			row := m.rows[effectiveCursorIdx]
			var isPlaceholder bool
			if isLeftPane {
				_, isPlaceholder = row.CommitLine.(*PlaceholderLine)
			} else {
				_, isPlaceholder = row.ActualLine.(*PlaceholderLine)
			}
			if !isPlaceholder {
				break
			}
			effectiveCursorIdx--
		}
	}

	if targetScreenRow == 0 {
		if effectiveCursorIdx >= len(m.rows) {
			return len(m.rows) - 1
		}
		return effectiveCursorIdx
	}

	// If past end of file, we need to show fewer real content lines
	// (more blank lines below)
	linesToCount := targetScreenRow
	if cursorIdx >= len(m.rows) {
		// How many rows past the end?
		rowsPastEnd := cursorIdx - (len(m.rows) - 1)
		// Count backwards fewer lines (so startIdx increases)
		linesToCount = targetScreenRow - rowsPastEnd
		if linesToCount < 0 {
			linesToCount = 0
		}
	}

	// Count backwards from effective cursor position
	countFromIdx := effectiveCursorIdx
	if countFromIdx >= len(m.rows) {
		countFromIdx = len(m.rows) - 1
	}

	if linesToCount == 0 {
		return countFromIdx
	}

	visibleCount := 0
	idx := countFromIdx - 1

	// Count backwards linesToCount visible lines
	for idx >= 0 && visibleCount < linesToCount {
		row := m.rows[idx]
		if isLeftPane {
			if _, isPlaceholder := row.CommitLine.(*PlaceholderLine); !isPlaceholder {
				visibleCount++
				if visibleCount == linesToCount {
					return idx
				}
			}
		} else {
			if _, isPlaceholder := row.ActualLine.(*PlaceholderLine); !isPlaceholder {
				visibleCount++
				if visibleCount == linesToCount {
					return idx
				}
			}
		}
		idx--
	}

	return 0
}

// viewSplitPane renders from rows with collapsed change blocks using new SplitPaneRow approach
func (m SplitDiffPaneModel) viewSplitPane() string {
	if len(m.rows) == 0 {
		return "No diff to display"
	}

	// Always use calculatePaneStartIdx for both panes to account for PlaceholderLines
	// This ensures cursor appears at exactly cursorScreenRow on both sides
	leftIdx := m.calculatePaneStartIdx(m.cursorIndex, m.cursorScreenRow, true)
	rightIdx := m.calculatePaneStartIdx(m.cursorIndex, m.cursorScreenRow, false)

	var leftSide []string
	var rightSide []string

	// Render left side - continue until we have m.height lines OR run out of data
	for len(leftSide) < m.height && leftIdx < len(m.rows) {
		row := m.rows[leftIdx]
		rowIdx := leftIdx
		// Show cursor on left side (including when it's on a PlaceholderLine in a change block)
		isCursor := m.focused && rowIdx == m.cursorIndex
		isSelected := m.focused && m.IsRowSelected(rowIdx) && !isCursor // Selection but not cursor
		isBlockRow := row.BlockIndex > 0

		// Skip PlaceholderLines on left (don't render them at all)
		if _, isPlaceholder := row.CommitLine.(*PlaceholderLine); !isPlaceholder {
			// For BlockMarkers, highlight if cursor is anywhere in the same block
			shouldHighlight := isCursor
			if !shouldHighlight && m.focused && isBlockRow {
				if _, isBlockMarker := row.CommitLine.(*BlockMarker); isBlockMarker {
					// Check if cursor is in this block
					if m.cursorIndex >= 0 && m.cursorIndex < len(m.rows) {
						cursorRow := m.rows[m.cursorIndex]
						shouldHighlight = (cursorRow.BlockIndex == row.BlockIndex)
					}
				}
			}
			leftSide = append(leftSide, m.renderPaneLine(row.CommitLine, rowIdx, shouldHighlight, isSelected, isBlockRow, true))
		}
		leftIdx++
	}

	// Render right side - continue until we have m.height lines OR run out of data
	for len(rightSide) < m.height && rightIdx < len(m.rows) {
		row := m.rows[rightIdx]
		rowIdx := rightIdx
		isCursor := m.focused && rowIdx == m.cursorIndex
		isSelected := m.focused && m.IsRowSelected(rowIdx) && !isCursor // Selection but not cursor
		isBlockRow := row.BlockIndex > 0

		// Skip PlaceholderLines on right
		if _, isPlaceholder := row.ActualLine.(*PlaceholderLine); !isPlaceholder {
			// For BlockMarkers, highlight if cursor is anywhere in the same block
			shouldHighlight := isCursor
			if !shouldHighlight && m.focused && isBlockRow {
				if _, isBlockMarker := row.ActualLine.(*BlockMarker); isBlockMarker {
					// Check if cursor is in this block
					if m.cursorIndex >= 0 && m.cursorIndex < len(m.rows) {
						cursorRow := m.rows[m.cursorIndex]
						shouldHighlight = (cursorRow.BlockIndex == row.BlockIndex)
					}
				}
			}
			rightSide = append(rightSide, m.renderPaneLine(row.ActualLine, rowIdx, shouldHighlight, isSelected, isBlockRow, false))
		}
		rightIdx++
	}

	// If we ran out of data, pad with blank lines to fill viewport
	// Check if cursor is past end of file and should be highlighted in padding
	// Total width per pane: lineNumWidth + splitContentWidth (gutter borrows 2 chars from content)
	cursorPastEnd := m.cursorIndex >= len(m.rows)

	for len(leftSide) < m.height {
		// Check if this screen row should show the cursor (when past end of file)
		screenRow := len(leftSide)
		shouldHighlight := cursorPastEnd && m.focused && screenRow == m.cursorScreenRow
		totalWidth := m.leftLineNumWidth + m.splitContentWidth

		if shouldHighlight {
			// Render highlighted blank line
			blank := strings.Repeat(" ", totalWidth)
			leftSide = append(leftSide, lipgloss.NewStyle().Reverse(true).Render(blank))
		} else {
			// Regular blank line
			leftSide = append(leftSide, strings.Repeat(" ", totalWidth))
		}
	}

	for len(rightSide) < m.height {
		// Check if this screen row should show the cursor (when past end of file)
		screenRow := len(rightSide)
		shouldHighlight := cursorPastEnd && m.focused && screenRow == m.cursorScreenRow
		totalWidth := m.rightLineNumWidth + m.splitContentWidth

		if shouldHighlight {
			// Render highlighted blank line
			blank := strings.Repeat(" ", totalWidth)
			rightSide = append(rightSide, lipgloss.NewStyle().Reverse(true).Render(blank))
		} else {
			// Regular blank line
			rightSide = append(rightSide, strings.Repeat(" ", totalWidth))
		}
	}

	// Join sides with separator
	var result strings.Builder
	for i := 0; i < len(leftSide); i++ {
		if i > 0 {
			result.WriteString("\n")
		}
		result.WriteString(leftSide[i])
		result.WriteString("│")
		result.WriteString(rightSide[i])
	}

	return result.String()
}

// getLineOrPadded returns a line padded/truncated to exact width with horizontal scrolling applied
// Now includes line numbers prepended to the content
// In diff mode, handles blank lines with reverse video and no line number
// formatLineNumber formats a line number to a fixed width
// Examples: "  1 ", " 10 ", " 100 ", " 1000 "
func formatLineNumber(lineNum, width int) string {
	var numStr string
	var numDigits int
	var leadingSpaces int

	numStr = fmt.Sprintf("%d", lineNum)
	numDigits = len(numStr)

	// Calculate leading spaces
	// width = leadingSpaces + numDigits + 1 (trailing space)
	leadingSpaces = width - numDigits - 1

	if leadingSpaces < 1 {
		leadingSpaces = 1
	}

	return strings.Repeat(" ", leadingSpaces) + numStr + " "
}

// GetSelectedLines returns the selected line range (start, end inclusive)
// Returns (-1, -1) if no selection is active
func (m SplitDiffPaneModel) GetSelectedLines() (start, end int) {
	return m.selectionStart, m.selectionEnd
}

// LineCount returns the number of rows in the diff
func (m SplitDiffPaneModel) LineCount() int {
	return len(m.rows)
}

// RowCount returns the number of rows in the diff (alias for LineCount)
func (m SplitDiffPaneModel) RowCount() int {
	return len(m.rows)
}

// Rows returns the split pane rows for gutter assignment iteration
func (m SplitDiffPaneModel) Rows() []SplitPaneRow {
	return m.rows
}

// CursorIndex returns the current cursor row index
func (m SplitDiffPaneModel) CursorIndex() int {
	return m.cursorIndex
}

// GetBlockRange returns the start and end row indices of the change block containing the cursor.
// If cursor is not in a change block, returns the cursor position for both start and end.
// Returns -1, -1 if cursor is out of bounds.
func (m SplitDiffPaneModel) GetBlockRange() (start, end int) {
	return m.getBlockRange(m.cursorIndex)
}

// GetBlockIndexAtCursor returns the BlockIndex (1-based) of the row at cursor position.
// Returns 0 if cursor is on an unchanged line or out of bounds.
func (m SplitDiffPaneModel) GetBlockIndexAtCursor() int {
	if m.cursorIndex < 0 || m.cursorIndex >= len(m.rows) {
		return 0
	}
	return m.rows[m.cursorIndex].BlockIndex
}

// CenterOnFirstChangeBlock positions the view to show the first change block optimally.
//
// Behavior:
//   - If the first change block fits in the viewport, center it vertically
//     so the user sees context above and below
//   - If the block is larger than the viewport, start 2 lines above the first
//     change line (for context) with the first change line selected
//   - If the first change starts on line 1 or 2, start at line 1 or 2 respectively
//   - If no change blocks exist, do nothing (stay at top)
func (m SplitDiffPaneModel) CenterOnFirstChangeBlock() SplitDiffPaneModel {
	if len(m.rows) == 0 {
		return m
	}

	// Find the first change block
	firstChangeIdx := -1
	for i, row := range m.rows {
		if row.BlockIndex > 0 {
			firstChangeIdx = i
			break
		}
	}

	// No change blocks found - stay at top
	if firstChangeIdx == -1 {
		return m
	}

	// Find the end of the first change block
	firstBlockID := m.rows[firstChangeIdx].BlockIndex
	lastChangeIdx := firstChangeIdx
	for i := firstChangeIdx + 1; i < len(m.rows); i++ {
		if m.rows[i].BlockIndex == firstBlockID {
			lastChangeIdx = i
		} else {
			break
		}
	}

	// Calculate block size
	blockSize := lastChangeIdx - firstChangeIdx + 1

	// Case 1: First change starts on line 1 or 2 (row 0 or 1)
	// Just position cursor at the first change, with appropriate screen row
	if firstChangeIdx <= 1 {
		m.cursorIndex = firstChangeIdx
		m.cursorScreenRow = firstChangeIdx // 0 or 1
		return m
	}

	// Case 2: Block fits in viewport - center it
	if blockSize <= m.height {
		// Calculate how much context we can show above
		// We want the block centered, so: (height - blockSize) / 2 lines above
		contextAbove := (m.height - blockSize) / 2

		// But we can't show more context than exists (firstChangeIdx rows above)
		if contextAbove > firstChangeIdx {
			contextAbove = firstChangeIdx
		}

		// Position cursor at the first change line
		m.cursorIndex = firstChangeIdx
		// The cursor should appear at screen row = contextAbove
		m.cursorScreenRow = contextAbove
		return m
	}

	// Case 3: Block is larger than viewport - show first change with 2 lines of context
	const contextLines = 2

	// Position cursor at first change line
	m.cursorIndex = firstChangeIdx

	// We want 2 lines of context above if available
	if firstChangeIdx >= contextLines {
		m.cursorScreenRow = contextLines
	} else {
		// Not enough context above - show what we can
		m.cursorScreenRow = firstChangeIdx
	}

	return m
}

// renderPaneLine renders one PaneLine (TextLine, BlockMarker, or PlaceholderLine)
// rowIdx is the index into m.rows for gutter lookup
// Gutter is only shown for TextLine (content side), not for BlockMarker/PlaceholderLine (blank side)
// isSelected indicates the row is part of a multi-line selection (but not the cursor row)
func (m SplitDiffPaneModel) renderPaneLine(pl PaneLine, rowIdx int, isCursor bool, isSelected bool, isBlockRow bool, isLeft bool) string {
	const gutterWidth = 2 // Gutter char + space
	var lineNumStr string
	var content string
	var lineNumWidth int
	var gutterStr string
	var gutterChar rune
	var gutterColor lipgloss.Color
	var totalWidth int
	var isContentSide bool

	// Determine line number width based on which pane
	if isLeft {
		lineNumWidth = m.leftLineNumWidth
	} else {
		lineNumWidth = m.rightLineNumWidth
	}

	// Calculate total width for this pane
	totalWidth = gutterWidth + lineNumWidth + (m.splitContentWidth - gutterWidth)

	// Check if this is a PlaceholderLine or BlockMarker (blank side - no gutter)
	_, isPlaceholder := pl.(*PlaceholderLine)
	_, isBlockMarker := pl.(*BlockMarker)
	isContentSide = !isPlaceholder && !isBlockMarker

	// Get gutter char and color for this row (only used for content side)
	gutterChar = ' '
	if isContentSide && rowIdx >= 0 && rowIdx < len(m.gutterChars) {
		gutterChar = m.gutterChars[rowIdx]
	}
	if rowIdx >= 0 && rowIdx < len(m.gutterColors) {
		gutterColor = m.gutterColors[rowIdx]
	}

	// Handle PlaceholderLine - blank content, full-width cyan if in block, no gutter number
	if isPlaceholder {
		blankSpace := strings.Repeat(" ", totalWidth)
		if isCursor {
			// Cursor on placeholder: full-width reverse video
			return lipgloss.NewStyle().Reverse(true).Render(blankSpace)
		}
		if isSelected {
			// Selected placeholder: light gray background
			return lipgloss.NewStyle().Background(lipgloss.Color(SelectionBgColor)).Render(blankSpace)
		}
		if isBlockRow {
			// Block row: full-width dim cyan
			return lipgloss.NewStyle().Background(lipgloss.Color(ChangeBlockBgColor)).Render(blankSpace)
		}
		return blankSpace
	}

	// Handle BlockMarker - blank side showing insertion/deletion point, no gutter number
	if isBlockMarker {
		blankSpace := strings.Repeat(" ", totalWidth)
		if isCursor {
			// Cursor on block marker: full-width reverse video
			return lipgloss.NewStyle().Reverse(true).Render(blankSpace)
		}
		if isSelected {
			// Selected block marker: light gray background
			return lipgloss.NewStyle().Background(lipgloss.Color(SelectionBgColor)).Render(blankSpace)
		}
		// Block row: full-width dim cyan
		return lipgloss.NewStyle().Background(lipgloss.Color(ChangeBlockBgColor)).Render(blankSpace)
	}

	// TextLine - actual content with line number and gutter
	textLine := pl.(*TextLine)
	if textLine.LineNo() > 0 {
		lineNumStr = formatLineNumber(textLine.LineNo(), lineNumWidth)
		content = textLine.Text
	} else {
		// Invalid line number - render as blank
		lineNumStr = strings.Repeat(" ", lineNumWidth)
		content = ""
	}

	// Replace tabs with spaces (2-space tabs) BEFORE any other processing
	content = strings.ReplaceAll(content, "\t", "  ")

	// Build gutter string (2 chars: char + space)
	// Gutter always shows commit group color when assigned, even when selected
	// Gutter does NOT show selection highlight - only content area does
	if isCursor {
		// For cursor line, plain gutter (reverse video applied to entire line including gutter)
		gutterStr = string(gutterChar) + " "
	} else if gutterChar != ' ' {
		// Apply colored indicator for assigned lines (even when selected)
		gutterStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("16")).Background(gutterColor)
		gutterStr = gutterStyle.Render(string(gutterChar)) + " "
	} else {
		// Empty gutter (no selection highlight in gutter area)
		gutterStr = "  "
	}

	// Apply horizontal scroll offset to content (not line numbers or gutter)
	if m.xOffset > 0 && content != "" {
		content = ansi.TruncateLeft(content, m.xOffset, "")
	}

	// Truncate content to width (reduced by gutter width)
	contentWidth := m.splitContentWidth - gutterWidth
	if contentWidth < 0 {
		contentWidth = 0
	}
	content = ansi.Truncate(content, contentWidth, "")

	// Pad content to exact width
	visualWidth := ansi.StringWidth(content)
	if visualWidth < contentWidth {
		content = content + strings.Repeat(" ", contentWidth-visualWidth)
	}

	// For cursor row: strip ANSI and render entire line in reverse video
	if isCursor {
		content = ansi.Strip(content)
		fullLine := gutterStr + lineNumStr + content
		return lipgloss.NewStyle().Reverse(true).Render(fullLine)
	}

	// For selected rows (non-cursor): selection background, preserve syntax highlighting
	if isSelected {
		// Preserve syntax highlighting but add selection background
		// Replace ANSI reset with reset+selection-bg to maintain background
		content = strings.ReplaceAll(content, ANSIReset, ANSIReset+SelectionBgANSI)
		// Start with selection background
		styledContent := SelectionBgANSI + lineNumStr + content + ANSIReset
		return gutterStr + styledContent
	}

	// For block rows (non-cursor, non-selected): apply change block background to full width
	if isBlockRow {
		// Preserve syntax highlighting but add block background
		// Replace ANSI reset with reset+block-bg to maintain background
		content = strings.ReplaceAll(content, ANSIReset, ANSIReset+ChangeBlockBgANSI)
		// Start with block background
		styledContent := ChangeBlockBgANSI + lineNumStr + content + ANSIReset
		return gutterStr + styledContent
	}

	// Normal line (not in block, not cursor)
	return gutterStr + lineNumStr + content
}
