package gomtui

// FilesTableModel provides a rich, interactive table view for directory file listings.
//
// This table implements a two-level selection system (row + cell) with horizontal scrolling,
// frozen columns, and custom styling. See gomtui/README.md for comprehensive documentation on:
//
// - Two-level selection system (row highlighting + cell cursor)
// - Width calculation challenges (lipgloss version mismatch)
// - Styling strategy (HSL color adjustment, reverse-video)
// - Navigation implementation (why we intercept left/right)
// - Performance considerations (row rebuilding on every change)
//
// Quick reference:
// - up/down: Row navigation (teagrid)
// - left/right: Cell navigation (we handle, not teagrid)
// - c/o/g/e: Set file intent
// - currentColumn: Tracks cell-level cursor position
// - isSelectedRow: Flag for row-level styling (bold + bright)GetAllDescendantPaths
// - isCurrentCell: Flag for cell-level styling (reverse-video)

import (
	"fmt"
	"image/color"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/lucasb-eyer/go-colorful"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/go-tealeaves/teagrid"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// Column keys for teagrid
const (
	colKeyRowNum   = "num"
	colKeyFilename = "filename"
	colKeyIntent   = "intent"
	colKeyChange   = "change"
	colKeySize     = "size"
	colKeyModified = "modified"
	colKeyPerms    = "perms"
	colKeyMode     = "mode"
	colKeyFlags    = "flags"
)

// Column indices (for cell-level highlighting)
const (
	colIndexRowNum = iota
	colIndexIntent
	colIndexFilename
	colIndexChange
	colIndexSize
	colIndexModified
	colIndexPerms
	colIndexMode
	colIndexFlags
	numColumns // Total number of columns
)

// FilesTableModel wraps teagrid for displaying directory file lists with metadata.
type FilesTableModel struct {
	cmds       *CommandInvoker
	table      teagrid.GridModel
	columns    []teagrid.Column
	relPath    dt.RelDirPath
	files      []*teatree.File
	width      int
	height     int
	intentFunc func(dt.RelFilepath) gomion.FileIntent
	colors     GomionColors
	theme      teautils.Theme
	// Note: Cell cursor column index is now tracked by teagrid internally
	// Use m.table.ColCursorColumnIndex() to retrieve it
}

type FilesTableModelArgs struct {
	Cmds       *CommandInvoker
	RelPath    dt.RelDirPath   // Path for directory being diplayed
	Files      []*teatree.File // Directory files being diplayed
	IntentFunc func(dt.RelFilepath) gomion.FileIntent
	Width      int
	Height     int
	Colors     GomionColors
	Theme      teautils.Theme
}

// NewFilesTableModel creates a new files table model from a Directory.
// The Directory contains Files with metadata and a summary.
func NewFilesTableModel(args FilesTableModelArgs) FilesTableModel {
	columns := buildTableColumns(args.Files, args.Width)

	if !args.Colors.Initialized {
		args.Colors = DefaultGomionColors()
	}

	// Build table rows from directory files
	// Initially, first row (index 0) and first column (index 0) are selected
	rows := buildTableRows(args.Files, args.IntentFunc, args.Colors, 0, 0)

	// Calculate how many rows fill the visual height
	rowsNeeded := args.Height - TableChromeLines
	rows = padRows(rows, rowsNeeded)

	// Create table with styling
	// We handle row highlighting via per-cell reverse-video styling (in buildTableRow)
	// Disable teagrid's built-in row highlighting to avoid conflicts
	noHighlightStyle := lipgloss.NewStyle()

	t := teagrid.NewGridModel(columns).
		WithTheme(args.Theme).
		WithRows(rows).
		WithDataRowCount(len(args.Files)).
		WithFocused(true).
		WithColCursorMode(true).           // Enable cell cursor mode (left/right navigate cells, not pages)
		WithFooterVisibility(false).        // Hide "1/1" pagination footer
		WithHorizontalFreezeColumnCount(1). // Freeze first column (#) when scrolling
		WithHeaderStyle(args.Theme.Grid.HeaderStyle).
		WithSelectableRows(false).                     // We don't need checkboxes, just highlighting
		WithHighlightStyle(noHighlightStyle).          // Disable built-in row highlighting - we handle it per-cell
		WithColCursorStyle(lipgloss.NewStyle()).        // Disable built-in col cursor highlighting - we handle it per-cell
		WithBorder(teagrid.BorderRounded()).
		WithBaseStyle(args.Theme.Grid.BaseStyle).
		WithSize(args.Width, args.Height) // Must be last: sets viewport, computes pageSize, clamps cursors

	return FilesTableModel{
		cmds:       args.Cmds,
		relPath:    args.RelPath,
		files:      args.Files,
		table:      t,
		columns:    columns,
		width:      args.Width,
		height:     args.Height,
		intentFunc: args.IntentFunc,
		colors:     args.Colors,
		theme:      args.Theme,
	}
}

// Init initializes the model.
func (m FilesTableModel) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model.
//
// Handles two types of interactions:
// 1. Intent keys (c/o/g/e) - We handle, emit requestIntentChangeCmd
// 2. All other keys - Delegated to teagrid (navigation, scrolling, etc.)
//
// Row rebuilding happens on EVERY change to update cell highlighting.
// This is O(n) but fast for typical directory sizes. See README.md for details.
func (m FilesTableModel) Update(msg tea.Msg) (FilesTableModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		// Handle intent change keys (c/o/g/e)
		if fd := extractIntentFromKeyMsg(msg); fd.IsValid() {
			// Emit intent change event (parent will update intentions map and batch with refreshTableCmd)
			return m, m.requestIntentChangeCmd(fd)

		}
		// Fall through to delegate to teagrid

	case refreshTableMsg:
		// Rebuild table rows (triggered after intent changes)
		//goland:noinspection GoAssignmentToReceiver
		m = m.refreshTable()
		return m, nil
	}

	// Delegate all other messages to teagrid (navigation, scrolling, etc.)
	m.table, cmd = m.table.Update(msg)

	// Always rebuild rows to update cell cursor highlighting
	// Get current selection state from teagrid
	selectedRowIdx := m.table.HighlightedRowIndex()
	selectedColIdx := m.table.ColCursorColumnIndex()

	rows := buildTableRows(m.files, m.intentFunc, m.colors, selectedRowIdx, selectedColIdx)
	rows = padRows(rows, m.height-TableChromeLines)
	m.table = m.table.WithRows(rows)

	return m, cmd
}

// View renders the table directly (no summary - table columns show all the info).
func (m FilesTableModel) View() tea.View {
	return m.table.View()
}

// Ready returns true after files have been loaded (even if number of files is zero)
func (m FilesTableModel) Ready() bool {
	return m.files != nil
}

// RelPath returns the relative directory path this table displays.
func (m FilesTableModel) RelPath() dt.RelDirPath { return m.relPath }

// HighlightedRowIndex returns the current row cursor index.
func (m FilesTableModel) HighlightedRowIndex() int { return m.table.HighlightedRowIndex() }

// ColCursorColumnIndex returns the current column cursor index.
func (m FilesTableModel) ColCursorColumnIndex() int { return m.table.ColCursorColumnIndex() }

// WithCursorPosition restores cursor to a saved row/col position, clamping to valid range.
func (m FilesTableModel) WithCursorPosition(row, col int) FilesTableModel {
	if row >= len(m.files) {
		row = len(m.files) - 1
	}
	if row < 0 {
		row = 0
	}
	m.table = m.table.WithHighlightedRow(row).WithColCursorColumn(col)
	// Rebuild rows to update cursor highlighting
	rows := buildTableRows(m.files, m.intentFunc, m.colors, row, col)
	rows = padRows(rows, m.height-TableChromeLines)
	m.table = m.table.WithRows(rows)
	return m
}

// SetSize updates the model dimensions.
func (m FilesTableModel) SetSize(width, height int) FilesTableModel {
	m.width = width
	m.height = height

	// Rebuild columns to fit the new width
	m.columns = buildTableColumns(m.files, width)

	// Rebuild rows with padding for new height, preserving selection
	selectedRowIdx := m.table.HighlightedRowIndex()
	selectedColIdx := m.table.ColCursorColumnIndex()
	rows := buildTableRows(m.files, m.intentFunc, m.colors, selectedRowIdx, selectedColIdx)

	// Calculate how many rows fill the visual height and pad with empty rows
	rowsNeeded := height - TableChromeLines
	rows = padRows(rows, rowsNeeded)

	// Update table dimensions and rows
	// WithSize must come last: it calls clampCursors() which needs correct rows/columns
	m.table = m.table.
		WithColumns(m.columns).
		WithRows(rows).
		WithDataRowCount(len(m.files)).
		WithSize(width, height)

	return m
}

//// GetSelectedFile returns the currently selected file.
//func (m FilesTableModel) GetSelectedFile() *teatree.File {
//	cursor := m.table.HighlightedRowIndex()
//	if cursor >= 0 && cursor < len(m.files) {
//		return m.files[cursor].File
//	}
//	return nil
//}

// SetBorderColor updates the table border color (for focus indication).
func (m FilesTableModel) SetBorderColor(c color.Color) FilesTableModel {
	m.table = m.table.WithBaseStyle(
		lipgloss.NewStyle().BorderForeground(c),
	)
	return m
}

func (m FilesTableModel) refreshTable() FilesTableModel {
	selectedRowIdx := m.table.HighlightedRowIndex()
	selectedColIdx := m.table.ColCursorColumnIndex()
	// Rebuild rows to update cell highlighting (reverse-video moves to new cell)
	rows := buildTableRows(m.files, m.intentFunc, m.colors, selectedRowIdx, selectedColIdx)
	rows = padRows(rows, m.height-TableChromeLines)
	m.table = m.table.WithRows(rows)
	return m
}

// requestIntentChangeCmd returns a changeIntentMsg for the currently selected file.
func (m FilesTableModel) requestIntentChangeCmd(fd gomion.FileIntent) (cmd tea.Cmd) {

	cursor := m.table.HighlightedRowIndex()
	if cursor < 0 {
		goto end
	}

	if cursor >= len(m.files) {
		goto end
	}

	if !fd.IsValid() {
		goto end
	}

	cmd = m.cmds.requestIntentChangeCmd(m.files[cursor].Path, fd) // Table view only handles files, not directories

end:
	return cmd
}

// buildTableColumns defines columns that fit within availableWidth.
// The filename column absorbs width pressure — it shrinks to keep the total
// within bounds rather than letting the table overflow the container.
func buildTableColumns(files []*teatree.File, availableWidth int) []teagrid.Column {
	center := lipgloss.NewStyle().Align(lipgloss.Center)
	leftAligned := lipgloss.NewStyle().Align(lipgloss.Left)

	// Fixed column widths (everything except filename and flex flags)
	const (
		colWidthRowNum   = 5
		colWidthIntent   = 8
		colWidthChange   = 11
		colWidthSize     = 12
		colWidthModified = 21
		colWidthPerms    = 11
		colWidthMode     = 6
		colWidthFlagsFlex = 1
		borderCount       = 10 // 9 columns + 1 = 10 border chars
	)

	// Account for teagrid's default paddingLeft=1 per column
	columnPadding := numColumns * 1 // teagrid.defaultPaddingLeft = 1

	fixedWidth := colWidthRowNum + colWidthIntent + colWidthChange +
		colWidthSize + colWidthModified + colWidthPerms + colWidthMode +
		colWidthFlagsFlex + borderCount + columnPadding

	// Filename gets whatever space remains, capped by longest filename
	filenameWidth := calculateMaxFilenameWidth(files)
	maxFilename := availableWidth - fixedWidth
	if maxFilename < 10 {
		maxFilename = 10
	}
	if filenameWidth > maxFilename {
		filenameWidth = maxFilename
	}

	return []teagrid.Column{
		teagrid.NewColumn(colKeyRowNum, "#", colWidthRowNum).WithStyle(center),
		teagrid.NewColumn(colKeyIntent, "Plan", colWidthIntent).WithStyle(center),
		teagrid.NewColumn(colKeyFilename, " Filename", filenameWidth),
		teagrid.NewColumn(colKeyChange, "Change", colWidthChange).WithStyle(center),
		teagrid.NewColumn(colKeySize, "Size   ", colWidthSize).WithStyle(lipgloss.NewStyle().Align(lipgloss.Right)),
		teagrid.NewColumn(colKeyModified, "Modified", colWidthModified).WithStyle(center),
		teagrid.NewColumn(colKeyPerms, "Perms", colWidthPerms).WithStyle(center),
		teagrid.NewColumn(colKeyMode, "Mode", colWidthMode).WithStyle(center),
		teagrid.NewFlexColumn(colKeyFlags, "Flags", colWidthFlagsFlex).WithStyle(leftAligned),
	}
}

// calculateMaxFilenameWidth returns the width needed for the filename column
// based on the longest filename in the file list, with minimum padding.
func calculateMaxFilenameWidth(files []*teatree.File) int {
	const minWidth = 8 // Minimum width for "Filename" header
	const padding = 2  // 1 char left + 1 char right

	maxLen := minWidth
	for _, file := range files {
		nameLen := len(file.Path.Base())
		if nameLen > maxLen {
			maxLen = nameLen
		}
	}

	return maxLen + padding
}

// buildTableRows converts Files with metadata into table rows with styled cells.
// selectedRowIndex is the 0-based index of the selected row (-1 for none).
// selectedColumnIndex is the 0-based index of the selected column.
func buildTableRows(files []*teatree.File, intentionFn func(dt.RelFilepath) gomion.FileIntent, colors GomionColors, selectedRowIndex, selectedColumnIndex int) []teagrid.Row {
	rows := make([]teagrid.Row, 0, len(files))

	for i, file := range files {
		row := buildTableRow(i+1, file, intentionFn, colors, i, selectedRowIndex, selectedColumnIndex)
		rows = append(rows, row)
	}

	return rows
}

// buildTableRow creates a single table row from a File with per-cell styling.
// rowIndex is 0-based row index, selectedRowIndex indicates selected row, selectedColumnIndex indicates selected column.
func buildTableRow(rowNum int, file *teatree.File, intentionFn func(dt.RelFilepath) gomion.FileIntent, colors GomionColors, rowIndex, selectedRowIndex, selectedColumnIndex int) teagrid.Row {
	var size, modified, perms, mode, flags string

	// Default values for missing metadata
	size = "N/A"
	modified = "N/A"
	perms = "N/A"
	mode = "N/A"
	flags = ""

	// Populate from metadata if available
	if file.HasMeta() {
		meta := file.Meta()
		// Size - human readable
		size = formatFileSize(meta.Size)

		// Modified time - YYYY-MM-DD HH:MM:SS
		modified = meta.ModTime.Format("2006-01-02 15:04:05")

		// Permissions - symbolic (rwxr-xr-x)
		perms = formatPermissions(meta.Permissions)

		// Mode - numeric (755, 644, etc.)
		mode = fmt.Sprintf("%04o", meta.Permissions&0777)

		// Flags - x for executable, l for symlink
		flags = formatFlags(meta.EntryStatus, meta.Permissions)
	}

	intent := intentionFn(file.Path)

	// Check if this is the selected row (for ▶ indicator)
	isSelectedRow := rowIndex == selectedRowIndex

	// Combine indicator and row number in a single cell
	// Selected single digit: "▶ 1" (3 chars)
	// Selected double digit: "▶10" (3 chars)
	// Unselected single digit: "  1" (3 chars - two spaces)
	// Unselected double digit: " 10" (3 chars - one space)
	var rowNumStr string
	if isSelectedRow {
		if rowNum < 10 {
			rowNumStr = fmt.Sprintf("▶ %d", rowNum)
		} else {
			rowNumStr = fmt.Sprintf("▶%d", rowNum)
		}
	} else {
		if rowNum < 10 {
			rowNumStr = fmt.Sprintf("  %d", rowNum)
		} else {
			rowNumStr = fmt.Sprintf(" %d", rowNum)
		}
	}

	// Create styled cells
	// - Entire selected row gets: bold + brighter colors (isSelectedRow)
	// - Current cell (selected row AND current column) also gets: reverse-video
	whiteColor := colors.IntentUnspecified
	rowNumCell := styledMetadataCell(rowNumStr, whiteColor, colors, isSelectedRow, isSelectedRow && selectedColumnIndex == colIndexRowNum)
	intentCell := styledIntentCell(intent, colors, isSelectedRow, isSelectedRow && selectedColumnIndex == colIndexIntent)
	changeCell := styledChangeCell(file, colors, isSelectedRow, isSelectedRow && selectedColumnIndex == colIndexChange)

	// Create styled cells for metadata
	// Prefix space instead of PaddingLeft(1) so selected (reverse-video) and unselected rows render identically
	filenameCell := styledMetadataCell(" "+string(file.Path.Base()), whiteColor, colors, isSelectedRow, isSelectedRow && selectedColumnIndex == colIndexFilename)
	sizeCell := styledMetadataCell(size, whiteColor, colors, isSelectedRow, isSelectedRow && selectedColumnIndex == colIndexSize)
	modifiedCell := styledMetadataCell(modified, whiteColor, colors, isSelectedRow, isSelectedRow && selectedColumnIndex == colIndexModified)
	permsCell := styledMetadataCell(perms, whiteColor, colors, isSelectedRow, isSelectedRow && selectedColumnIndex == colIndexPerms)
	modeCell := styledMetadataCell(mode, whiteColor, colors, isSelectedRow, isSelectedRow && selectedColumnIndex == colIndexMode)
	flagsCell := styledMetadataCell(flags, whiteColor, colors, isSelectedRow, isSelectedRow && selectedColumnIndex == colIndexFlags)

	return teagrid.NewRow(teagrid.RowData{
		colKeyRowNum:   rowNumCell,
		colKeyIntent:   intentCell,
		colKeyFilename: filenameCell,
		colKeyChange:   changeCell,
		colKeySize:     sizeCell,
		colKeyModified: modifiedCell,
		colKeyPerms:    permsCell,
		colKeyMode:     modeCell,
		colKeyFlags:    flagsCell,
	})
}

// adjustColorForSelection returns a brighter or dimmed version of a color based on selection state.
//
// Uses HSL color space to adjust brightness while preserving hue and saturation.
// This keeps semantic colors recognizable (green=COMMIT, yellow=OMIT, etc.) while
// providing clear visual distinction between selected and unselected rows.
//
// - Selected rows: Lightness +40% (capped at 0.8)
// - Unselected rows: Lightness reduced to 60% (floored at 0.2)
//
// Example: Green #00FF00 → Selected: #66FF66, Unselected: #009900
// See README.md "Styling Strategy" for detailed explanation.
func adjustColorForSelection(clr color.Color, isSelected bool) color.Color {
	// Convert color.Color to colorful.Color for HSL manipulation
	c, ok := colorful.MakeColor(clr)
	if !ok {
		// If conversion fails, return original color unchanged
		return clr
	}

	// Convert to HSL to preserve hue and saturation, only adjust lightness
	// HSL: Hue (color), Saturation (intensity), Lightness (brightness)
	h, s, l := c.Hsl()

	if isSelected {
		// Make selected rows brighter (increase lightness)
		// Formula: l = l + (1.0 - l) * 0.4
		// This brightens by 40% of remaining headroom to white
		// Example: l=0.5 → l=0.7 (50% + 40% of 50% remaining)
		l = l + (1.0-l)*0.4
		// Cap at 0.8 to avoid washing out to near-white
		if l > 0.8 {
			l = 0.8
		}
	} else {
		// Make non-selected rows dimmer (decrease lightness)
		// Reduce lightness to 60% of original value
		// Example: l=0.5 → l=0.3 (60% of original brightness)
		l = l * 0.6
		// Floor at 0.2 to maintain readability (not too dark)
		if l < 0.2 {
			l = 0.2
		}
	}

	// Convert back to RGB and return as colorful.Color (implements color.Color)
	return colorful.Hsl(h, s, l)
}

// styledMetadataCell returns a styled cell for metadata columns (filename, size, permissions, etc.).
//
// Implements two-level highlighting:
// - isSelectedRow: Bold + brighter color (entire row)
// - isCurrentCell: Also reverse-video (one cell in selected row)
//
// Only ONE cell in the entire table has reverse-video at a time (the "cursor").
// See README.md "Two-Level Selection System" for details.
func styledMetadataCell(text string, baseColor color.Color, colors GomionColors, isSelectedRow bool, isCurrentCell bool) teagrid.CellValue {
	// Adjust color brightness based on selection
	adjusted := adjustColorForSelection(baseColor, isSelectedRow)

	// Create style: colored text with explicit dark background, bold if selected row
	// Background must be set explicitly for Reverse to work visibly
	style := lipgloss.NewStyle().
		Foreground(adjusted).
		Background(colors.CellDarkBg).
		Bold(isSelectedRow)

	// Add reverse-video if this is the current cell (cell-level cursor)
	// Reverse swaps foreground and background colors
	if isCurrentCell {
		style = style.Reverse(true)
	}

	return teagrid.NewCellValue(text, style)
}

// styledIntentCell returns a styled cell for intent column with semantic colors.
//
// Intent colors: COMMIT=green, OMIT=yellow, IGNORE/EXCLUDE=red
// Applies same two-level highlighting as styledMetadataCell, using intent's
// semantic color as the base.
//
// Special case: EXCLUDE label gets leading space for alignment.
// See README.md "Two-Level Selection System" for details.
func styledIntentCell(disp gomion.FileIntent, colors GomionColors, isSelectedRow bool, isCurrentCell bool) teagrid.CellValue {
	// Get intent's semantic color and adjust for selection
	adjusted := adjustColorForSelection(colors.IntentColor(disp), isSelectedRow)

	// Create style: colored text with explicit dark background, bold if selected row
	// Background must be set explicitly for Reverse to work visibly
	style := lipgloss.NewStyle().
		Foreground(adjusted).
		Background(colors.CellDarkBg).
		Bold(isSelectedRow)

	// Add reverse-video if this is the current cell
	// Reverse swaps foreground and background colors
	if isCurrentCell {
		style = style.Reverse(true)
	}

	// Get intent label and add padding if needed
	label := disp.Label()
	if label == gomion.GitExcludeIntent.Label() {
		label = " " + label // Add leading space for alignment
	}

	return teagrid.NewCellValue(label, style)
}

//
//// styledStatusCell returns a styled cell for git staging status with color.
//func styledStatusCell(metadata *FileMeta) teagrid.CellValue {
//	if metadata == nil {
//		return teagrid.NewCellValue("---", lipgloss.NewStyle())
//	}
//	color := StagingRGBColor(metadata.Staging)
//	style := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
//	return teagrid.NewCellValue(metadata.Staging.Label(), style)
//}

// styledChangeCell returns a styled cell for change type with color.
// isSelectedRow: entire row gets bold + brighter colors
// isCurrentCell: this specific cell also gets reverse-video
func styledChangeCell(file *teatree.File, colors GomionColors, isSelectedRow bool, isCurrentCell bool) teagrid.CellValue {
	//meta := file.Meta()

	if !file.HasData() {
		return teagrid.NewCellValue("---", lipgloss.NewStyle())
	}

	fileData, err := dtx.AssertType[*gompkg.FileData](file.Data())
	if err != nil {
		panic(err.Error())
	}

	status := fileData.FileStatus
	//status := file.Status

	// Use unstaged change if available, otherwise staged
	changeType := status.UnstagedChange
	if changeType == 0 {
		changeType = status.StagedChange
	}

	adjusted := adjustColorForSelection(colors.StatusChangeColor(changeType), isSelectedRow)
	style := lipgloss.NewStyle().Foreground(adjusted).Bold(isSelectedRow)

	if isCurrentCell {
		style = style.Reverse(true)
	}

	return teagrid.NewCellValue(changeType.String(), style)
}

// formatFileSize converts bytes to human-readable format.
func formatFileSize(bytes int64) (size string) {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B   ", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB ", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// formatPermissions converts os.FileMode to symbolic notation (rwxr-xr-x).
func formatPermissions(mode os.FileMode) string {
	var b [9]byte
	w := 0
	for i := 0; i < 3; i++ {
		shift := uint(6 - i*3)
		if mode&(1<<(shift+2)) != 0 {
			b[w] = 'r'
		} else {
			b[w] = '-'
		}
		w++
		if mode&(1<<(shift+1)) != 0 {
			b[w] = 'w'
		} else {
			b[w] = '-'
		}
		w++
		if mode&(1<<shift) != 0 {
			b[w] = 'x'
		} else {
			b[w] = '-'
		}
		w++
	}
	return string(b[:])
}

// padRows appends empty rows until len(rows) >= targetCount, so the table
// border extends to fill the full pane height even with few data rows.
func padRows(rows []teagrid.Row, targetCount int) []teagrid.Row {
	for len(rows) < targetCount {
		rows = append(rows, emptyTableRow())
	}
	return rows
}

// emptyTableRow returns a teagrid row with empty cells for all columns.
func emptyTableRow() teagrid.Row {
	empty := teagrid.NewCellValue("", lipgloss.NewStyle())
	return teagrid.NewRow(teagrid.RowData{
		colKeyRowNum:   empty,
		colKeyIntent:   empty,
		colKeyFilename: empty,
		colKeyChange:   empty,
		colKeySize:     empty,
		colKeyModified: empty,
		colKeyPerms:    empty,
		colKeyMode:     empty,
		colKeyFlags:    empty,
	})
}

// formatFlags returns symbolic flags (x for executable, l for symlink).
func formatFlags(status dt.EntryStatus, mode os.FileMode) (flags string) {
	if status == dt.IsSymlinkEntry {
		flags += "l"
	}
	if mode&0111 != 0 {
		flags += "x"
	}

	return flags
}
