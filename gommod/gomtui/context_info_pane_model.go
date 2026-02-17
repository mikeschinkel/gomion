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

// ContextContentType indicates what type of content the context pane is showing
type ContextContentType int

const (
	ContentNone ContextContentType = iota
	ContentCommitGroup
	ContentDirectory
	ContentUnassigned
)

// FileBlockDetail provides details about a change block in a file
type FileBlockDetail struct {
	Type      string // "added" or "deleted"
	LineStart int
	LineCount int
}

// FileChangeSummary provides a summary of changes in a file
type FileChangeSummary struct {
	Path            dt.RelFilepath
	AddedLines      int
	DeletedLines    int
	Blocks          []FileBlockDetail // Individual change blocks
	DivergentGroups map[int]int       // groupID → line count assigned there (for divergence display)
}

// CommitGroupContext holds context data for a commit group node
type CommitGroupContext struct {
	GroupID      int
	GroupName    string
	Files        []FileChangeSummary
	TotalAdded   int
	TotalDeleted int
}

// CondensedBlock represents a condensed view of a change block
type CondensedBlock struct {
	Type          string   // "added" or "deleted"
	LineCount     int      // Total lines in block
	ContextBefore []string // Up to 2 lines before
	ChangedLines  []string // First few changed lines (max 5)
	ContextAfter  []string // Up to 2 lines after
	IsTruncated   bool     // True if > 5 lines
}

// FileCondensedDiff holds condensed diffs for a file
type FileCondensedDiff struct {
	Path   dt.RelFilepath
	Blocks []CondensedBlock
}

// DirectoryContext holds context data for a directory node
type DirectoryContext struct {
	DirPath     dt.RelFilepath
	Files       []FileCondensedDiff
	TotalFiles  int
	TotalBlocks int
}

// UnassignedContext holds context data for the "Not Assigned" node
type UnassignedContext struct {
	Files     []FileChangeSummary
	FileCount int
}

// ContextInfoPaneModel displays contextual information based on selected node type
type ContextInfoPaneModel struct {
	contentType ContextContentType

	// Content for each type
	groupContext      *CommitGroupContext
	directoryContext  *DirectoryContext
	unassignedContext *UnassignedContext

	// Viewport/scrolling
	scrollOffset    int
	contentLines    []string // Pre-rendered lines for scrolling
	maxContentLines int      // Estimated content lines for scroll bounds (set when context is set)

	// Focus state
	focused bool

	// Dimensions (content width, not including border/padding)
	width  int
	height int

	Logger *slog.Logger
}

// NewContextInfoPaneModel creates a new context info pane
func NewContextInfoPaneModel(width, height int, logger *slog.Logger) ContextInfoPaneModel {
	return ContextInfoPaneModel{
		contentType:  ContentNone,
		scrollOffset: 0,
		focused:      false,
		width:        width,
		height:       height,
		Logger:       logger,
	}
}

// SetSize updates the pane dimensions
func (m ContextInfoPaneModel) SetSize(width, height int) ContextInfoPaneModel {
	m.width = width
	m.height = height
	return m
}

// Focus sets the focused state
func (m ContextInfoPaneModel) Focus() ContextInfoPaneModel {
	m.focused = true
	return m
}

// Blur clears the focused state
func (m ContextInfoPaneModel) Blur() ContextInfoPaneModel {
	m.focused = false
	return m
}

// IsFocused returns true if the pane is focused
func (m ContextInfoPaneModel) IsFocused() bool {
	return m.focused
}

// SetCommitGroupContext sets the context data for a commit group
func (m ContextInfoPaneModel) SetCommitGroupContext(ctx *CommitGroupContext) ContextInfoPaneModel {
	m.contentType = ContentCommitGroup
	m.groupContext = ctx
	m.directoryContext = nil
	m.unassignedContext = nil
	m.scrollOffset = 0
	m.contentLines = nil

	// Estimate content lines for scroll bounds:
	// Base: Title(1) + empty(1) + files header(1) + separator(1) + empty(1) + total(1) = 6
	// Per file: 1 + number of blocks
	lineCount := 6
	if ctx != nil {
		for _, file := range ctx.Files {
			lineCount++ // File line
			lineCount += len(file.Blocks)
		}
	}
	m.maxContentLines = lineCount
	return m
}

// SetDirectoryContext sets the context data for a directory
func (m ContextInfoPaneModel) SetDirectoryContext(ctx *DirectoryContext) ContextInfoPaneModel {
	m.contentType = ContentDirectory
	m.groupContext = nil
	m.directoryContext = ctx
	m.unassignedContext = nil
	m.scrollOffset = 0
	m.contentLines = nil

	// Estimate content lines for scroll bounds:
	// Title(1) + empty(1) + summary(1) + empty(1) + per file with blocks + scroll hint(1)
	lineCount := 5 // Base overhead
	if ctx != nil {
		for _, file := range ctx.Files {
			lineCount++ // File header
			for _, block := range file.Blocks {
				// Block header + context before(2) + changed lines(up to 5) + context after(2) + empty(1)
				lineCount += 1 + len(block.ContextBefore) + len(block.ChangedLines) + len(block.ContextAfter) + 1
				if block.IsTruncated {
					lineCount++ // "..." line
				}
			}
		}
	}
	m.maxContentLines = lineCount
	return m
}

// SetUnassignedContext sets the context data for the "Not Assigned" node
func (m ContextInfoPaneModel) SetUnassignedContext(ctx *UnassignedContext) ContextInfoPaneModel {
	m.contentType = ContentUnassigned
	m.groupContext = nil
	m.directoryContext = nil
	m.unassignedContext = ctx
	m.scrollOffset = 0
	m.contentLines = nil

	// Estimate content lines for scroll bounds:
	// Title(1) + empty(1) + summary(1) + empty(1) + help header/separator(2) + help lines(5)
	// + empty(1) + files header/separator(2) + per file(1 + blocks)
	lineCount := 14 // Base overhead
	if ctx != nil {
		for _, file := range ctx.Files {
			lineCount++ // File line
			lineCount += len(file.Blocks)
		}
	}
	m.maxContentLines = lineCount
	return m
}

// Clear clears the context pane content
func (m ContextInfoPaneModel) Clear() ContextInfoPaneModel {
	m.contentType = ContentNone
	m.groupContext = nil
	m.directoryContext = nil
	m.unassignedContext = nil
	m.scrollOffset = 0
	m.contentLines = nil
	m.maxContentLines = 0
	return m
}

// ContentType returns the current content type
func (m ContextInfoPaneModel) ContentType() ContextContentType {
	return m.contentType
}

// ScrollUp scrolls the content up
func (m ContextInfoPaneModel) ScrollUp() ContextInfoPaneModel {
	if m.scrollOffset > 0 {
		m.scrollOffset--
	}
	return m
}

// ScrollDown scrolls the content down
// Uses maxContentLines (set when context is set) to cap scroll at the last line.
func (m ContextInfoPaneModel) ScrollDown() ContextInfoPaneModel {
	if m.maxContentLines == 0 {
		// No content estimate yet, allow scrolling (will be clamped on render)
		m.scrollOffset++
		return m
	}
	maxScroll := m.maxContentLines - m.height
	if maxScroll < 0 {
		maxScroll = 0
	}
	if m.scrollOffset < maxScroll {
		m.scrollOffset++
	}
	return m
}

// CanScroll returns true if there's more content than fits in the viewport
func (m ContextInfoPaneModel) CanScroll() bool {
	return len(m.contentLines) > m.height
}

// ClampScrollOffset ensures scrollOffset is within valid bounds.
// Call this after contentLines is populated to prevent over-scrolling.
func (m ContextInfoPaneModel) ClampScrollOffset() ContextInfoPaneModel {
	if len(m.contentLines) == 0 {
		m.scrollOffset = 0
		return m
	}
	maxScroll := len(m.contentLines) - m.height
	if maxScroll < 0 {
		maxScroll = 0
	}
	if m.scrollOffset > maxScroll {
		m.scrollOffset = maxScroll
	}
	return m
}

// Init implements tea.Model
func (m ContextInfoPaneModel) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m ContextInfoPaneModel) Update(msg tea.Msg) (ContextInfoPaneModel, tea.Cmd) {
	return m, nil
}

// View renders the context info pane content (without border - parent applies border)
// View renders the context info pane content (without border - parent applies border)
func (m ContextInfoPaneModel) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	switch m.contentType {
	case ContentCommitGroup:
		return m.viewCommitGroup()
	case ContentDirectory:
		return m.viewDirectory()
	case ContentUnassigned:
		return m.viewUnassigned()
	default:
		return m.viewEmpty()
	}
}

// viewEmpty renders an empty state
func (m ContextInfoPaneModel) viewEmpty() string {
	var lines []string

	// Fill with empty lines (width includes 1 char left padding)
	emptyLine := strings.Repeat(" ", m.width)
	for i := 0; i < m.height; i++ {
		lines = append(lines, emptyLine)
	}

	return strings.Join(lines, "\n")
}

// viewCommitGroup renders the commit group context
func (m *ContextInfoPaneModel) viewCommitGroup() string {
	var lines []string

	if m.groupContext == nil {
		return m.viewEmpty()
	}

	ctx := m.groupContext
	// Content width is m.width minus 1 char left padding
	contentWidth := m.width - 1

	// Title - use same color as tree view for this commit group
	groupColor := CommitGroupColor(ctx.GroupID)
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(groupColor))
	title := fmt.Sprintf("%d. %s", ctx.GroupID, ctx.GroupName)
	lines = append(lines, " "+titleStyle.Render(title))
	lines = append(lines, "")

	// Files section
	filesHeader := lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("Files (%d):", len(ctx.Files)))
	lines = append(lines, " "+filesHeader)
	lines = append(lines, " "+strings.Repeat("─", min(35, contentWidth)))

	// Style for block details
	blockDetailStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	addedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("34"))   // Green
	deletedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("160")) // Red

	divergentFileCount := 0
	for _, file := range ctx.Files {
		// File name with change summary (singular/plural)
		var changes string
		if file.AddedLines > 0 && file.DeletedLines > 0 {
			addedWord := "lines"
			if file.AddedLines == 1 {
				addedWord = "line"
			}
			deletedWord := "lines"
			if file.DeletedLines == 1 {
				deletedWord = "line"
			}
			changes = addedStyle.Render(fmt.Sprintf("+%d %s", file.AddedLines, addedWord)) + ", " +
				deletedStyle.Render(fmt.Sprintf("-%d %s", file.DeletedLines, deletedWord))
		} else if file.AddedLines > 0 {
			addedWord := "lines"
			if file.AddedLines == 1 {
				addedWord = "line"
			}
			changes = addedStyle.Render(fmt.Sprintf("+%d %s", file.AddedLines, addedWord))
		} else if file.DeletedLines > 0 {
			deletedWord := "lines"
			if file.DeletedLines == 1 {
				deletedWord = "line"
			}
			changes = deletedStyle.Render(fmt.Sprintf("-%d %s", file.DeletedLines, deletedWord))
		}

		// Build divergence suffix if file has content assigned to other groups
		var divergenceSuffix string
		if len(file.DivergentGroups) > 0 {
			divergentFileCount++
			var parts []string
			for gid, lineCount := range file.DivergentGroups {
				color := CommitGroupColor(gid)
				colorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
				lineWord := "lines"
				if lineCount == 1 {
					lineWord = "line"
				}
				parts = append(parts, colorStyle.Render(fmt.Sprintf("%d %s in #%d", lineCount, lineWord, gid)))
			}
			divergenceSuffix = "  ⟶ " + strings.Join(parts, ", ")
		}

		fileLine := fmt.Sprintf(" • %s", file.Path.Base())
		if changes != "" {
			fileLine = fileLine + "  " + changes
		}
		if divergenceSuffix != "" {
			fileLine = fileLine + divergenceSuffix
		}
		lines = append(lines, fileLine)

		// Indented block details with [+] / [-] prefix
		for _, block := range file.Blocks {
			var blockInfo string
			if block.Type == "added" {
				blockInfo = addedStyle.Render(fmt.Sprintf("    [+] lines %d-%d", block.LineStart, block.LineStart+block.LineCount-1))
			} else {
				blockInfo = deletedStyle.Render(fmt.Sprintf("    [-] lines %d-%d", block.LineStart, block.LineStart+block.LineCount-1))
			}
			lines = append(lines, blockDetailStyle.Render(blockInfo))
		}
	}

	lines = append(lines, "")

	// Total summary with styled numbers
	textStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	numStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("46")) // Bright green

	totalLine := " " + textStyle.Render("Total: ") +
		numStyle.Render(fmt.Sprintf("%d", len(ctx.Files))) +
		textStyle.Render(" files, ") +
		numStyle.Render(fmt.Sprintf("+%d", ctx.TotalAdded)) +
		textStyle.Render(" lines, ") +
		numStyle.Render(fmt.Sprintf("-%d", ctx.TotalDeleted)) +
		textStyle.Render(" lines")
	lines = append(lines, totalLine)

	// Show warning if there are divergent files
	if divergentFileCount > 0 {
		lines = append(lines, "")
		warningStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208")) // Orange
		keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(CyanColor)).Bold(true)
		fileWord := "files have"
		if divergentFileCount == 1 {
			fileWord = "file has"
		}
		warningLine := " " + warningStyle.Render(fmt.Sprintf("⚠ %d %s reassigned content. Press ", divergentFileCount, fileWord)) +
			keyStyle.Render("[r]") +
			warningStyle.Render(" to reorganize.")
		lines = append(lines, warningLine)
	}

	// Store content lines for scrolling and clamp offset to valid range
	m.contentLines = lines
	m.maxContentLines = len(lines) // Update to actual count for accurate scroll bounds
	*m = m.ClampScrollOffset()

	// Apply scrolling and get visible lines
	visibleLines := m.getVisibleLines(lines)

	// Pad each line to full width and pad to height
	return m.padLinesToSize(visibleLines)
}

// viewDirectory renders the directory context with condensed diffs
func (m *ContextInfoPaneModel) viewDirectory() string {
	var lines []string

	if m.directoryContext == nil {
		return m.viewEmpty()
	}

	ctx := m.directoryContext
	contentWidth := m.width - 1

	// Title
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(CyanColor))
	title := fmt.Sprintf("Directory: %s", ctx.DirPath)
	lines = append(lines, " "+titleStyle.Render(title))
	lines = append(lines, "")

	// Summary with styled numbers
	textStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	numStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	summary := " " + numStyle.Render(fmt.Sprintf("%d", ctx.TotalFiles)) +
		textStyle.Render(" files, ") +
		numStyle.Render(fmt.Sprintf("%d", ctx.TotalBlocks)) +
		textStyle.Render(" change blocks")
	lines = append(lines, summary)
	lines = append(lines, "")

	// File diffs
	for _, fileDiff := range ctx.Files {
		// File header
		fileHeader := fmt.Sprintf("─── %s ", fileDiff.Path.Base())
		fileHeader = fileHeader + strings.Repeat("─", max(0, contentWidth-ansi.StringWidth(fileHeader)))
		lines = append(lines, " "+lipgloss.NewStyle().Foreground(lipgloss.Color("244")).Render(fileHeader))

		// Blocks
		for _, block := range fileDiff.Blocks {
			// Block header
			var blockHeader string
			if block.Type == "added" {
				blockHeader = fmt.Sprintf("@@ +%d lines @@", block.LineCount)
			} else {
				blockHeader = fmt.Sprintf("@@ -%d lines @@", block.LineCount)
			}
			lines = append(lines, " "+lipgloss.NewStyle().Foreground(lipgloss.Color("135")).Render(blockHeader))

			// Context before
			for _, line := range block.ContextBefore {
				contextLine := m.truncateLine("    "+line, contentWidth)
				lines = append(lines, " "+lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(contextLine))
			}

			// Changed lines
			changeStyle := lipgloss.NewStyle()
			if block.Type == "added" {
				changeStyle = changeStyle.Foreground(lipgloss.Color("34"))
			} else {
				changeStyle = changeStyle.Foreground(lipgloss.Color("160"))
			}

			prefix := " +"
			if block.Type == "deleted" {
				prefix = " -"
			}

			for _, line := range block.ChangedLines {
				changeLine := m.truncateLine(prefix+"  "+line, contentWidth)
				lines = append(lines, " "+changeStyle.Render(changeLine))
			}

			if block.IsTruncated {
				lines = append(lines, " "+lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Italic(true).Render("    ..."))
			}

			// Context after
			for _, line := range block.ContextAfter {
				contextLine := m.truncateLine("    "+line, contentWidth)
				lines = append(lines, " "+lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(contextLine))
			}

			lines = append(lines, "")
		}
	}

	// Scroll hint if scrollable
	if len(lines) > m.height {
		scrollHint := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("[↑↓] scroll")
		lines = append(lines, " "+scrollHint)
	}

	// Store content lines for scrolling and clamp offset to valid range
	m.contentLines = lines
	m.maxContentLines = len(lines) // Update to actual count for accurate scroll bounds
	*m = m.ClampScrollOffset()

	// Apply scrolling and get visible lines
	visibleLines := m.getVisibleLines(lines)

	return m.padLinesToSize(visibleLines)
}

// viewUnassigned renders the "Not Assigned" context
func (m *ContextInfoPaneModel) viewUnassigned() string {
	var lines []string

	if m.unassignedContext == nil {
		return m.viewEmpty()
	}

	ctx := m.unassignedContext
	contentWidth := m.width - 1

	// Title
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("208")) // Orange
	lines = append(lines, " "+titleStyle.Render("Not Assigned"))
	lines = append(lines, "")

	// Summary with styled number
	textStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	numStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	var fileWord string
	if ctx.FileCount == 1 {
		fileWord = " file has"
	} else {
		fileWord = " files have"
	}
	summary := " " + numStyle.Render(fmt.Sprintf("%d", ctx.FileCount)) +
		textStyle.Render(fileWord+" not been assigned to any commit")
	lines = append(lines, summary)
	lines = append(lines, "")

	// Help section
	helpHeader := lipgloss.NewStyle().Bold(true).Render("How to assign:")
	lines = append(lines, " "+helpHeader)
	lines = append(lines, " "+strings.Repeat("─", min(35, contentWidth)))

	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(CyanColor)).Bold(true)

	lines = append(lines, " "+helpStyle.Render("• Navigate to a file and press ")+keyStyle.Render("Tab")+helpStyle.Render(" to focus"))
	lines = append(lines, "   "+helpStyle.Render("the diff pane"))
	lines = append(lines, " "+helpStyle.Render("• Use ")+keyStyle.Render("1-8")+helpStyle.Render(" keys to assign lines to groups"))
	lines = append(lines, " "+helpStyle.Render("• Use ")+keyStyle.Render("Alt+1-8")+helpStyle.Render(" to assign entire blocks"))
	lines = append(lines, " "+helpStyle.Render("• Press ")+keyStyle.Render("r")+helpStyle.Render(" to get AI recommendations"))
	lines = append(lines, "")

	// Unassigned files section
	filesHeader := lipgloss.NewStyle().Bold(true).Render("Unassigned Files:")
	lines = append(lines, " "+filesHeader)
	lines = append(lines, " "+strings.Repeat("─", min(35, contentWidth)))

	addedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("34"))
	deletedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("160"))

	for _, file := range ctx.Files {
		// File name with change summary (singular/plural)
		var changes string
		if file.AddedLines > 0 && file.DeletedLines > 0 {
			addedWord := "lines"
			if file.AddedLines == 1 {
				addedWord = "line"
			}
			deletedWord := "lines"
			if file.DeletedLines == 1 {
				deletedWord = "line"
			}
			changes = addedStyle.Render(fmt.Sprintf("+%d %s", file.AddedLines, addedWord)) +
				textStyle.Render(", ") +
				deletedStyle.Render(fmt.Sprintf("-%d %s", file.DeletedLines, deletedWord))
		} else if file.AddedLines > 0 {
			addedWord := "lines"
			if file.AddedLines == 1 {
				addedWord = "line"
			}
			changes = addedStyle.Render(fmt.Sprintf("+%d %s", file.AddedLines, addedWord))
		} else if file.DeletedLines > 0 {
			deletedWord := "lines"
			if file.DeletedLines == 1 {
				deletedWord = "line"
			}
			changes = deletedStyle.Render(fmt.Sprintf("-%d %s", file.DeletedLines, deletedWord))
		}

		fileLine := fmt.Sprintf(" • %s", file.Path.Base())
		if changes != "" {
			fileLine = fileLine + "  " + changes
		}
		lines = append(lines, fileLine)

		// Block details with [+] / [-] prefix
		for _, block := range file.Blocks {
			var blockInfo string
			if block.Type == "added" {
				blockInfo = addedStyle.Render(fmt.Sprintf("    [+] lines %d-%d", block.LineStart, block.LineStart+block.LineCount-1))
			} else {
				blockInfo = deletedStyle.Render(fmt.Sprintf("    [-] lines %d-%d", block.LineStart, block.LineStart+block.LineCount-1))
			}
			lines = append(lines, textStyle.Render(blockInfo))
		}
	}

	// Store content lines for scrolling and clamp offset to valid range
	m.contentLines = lines
	m.maxContentLines = len(lines) // Update to actual count for accurate scroll bounds
	*m = m.ClampScrollOffset()

	// Apply scrolling and get visible lines
	visibleLines := m.getVisibleLines(lines)

	return m.padLinesToSize(visibleLines)
}

// getVisibleLines returns the lines visible in the current scroll position
func (m ContextInfoPaneModel) getVisibleLines(lines []string) []string {
	if len(lines) == 0 {
		return lines
	}

	start := m.scrollOffset
	if start >= len(lines) {
		start = len(lines) - 1
	}
	if start < 0 {
		start = 0
	}

	end := start + m.height
	if end > len(lines) {
		end = len(lines)
	}

	return lines[start:end]
}

// padLinesToSize pads each line to full width and pads to full height
func (m ContextInfoPaneModel) padLinesToSize(lines []string) string {
	var result []string

	for _, line := range lines {
		visualWidth := ansi.StringWidth(line)
		if visualWidth < m.width {
			line = line + strings.Repeat(" ", m.width-visualWidth)
		}
		result = append(result, line)
	}

	// Pad to full height with empty lines
	emptyLine := strings.Repeat(" ", m.width)
	for len(result) < m.height {
		result = append(result, emptyLine)
	}

	return strings.Join(result, "\n")
}

// truncateLine truncates a line to the specified width
func (m ContextInfoPaneModel) truncateLine(line string, width int) string {
	line = strings.ReplaceAll(line, "\t", "  ")

	if ansi.StringWidth(line) <= width {
		return line
	}
	return ansi.Truncate(line, width, "")
}

// wrapTextToWidth wraps text to the specified width
func wrapTextToWidth(text string, width int) []string {
	var lines []string
	var currentLine strings.Builder
	var currentWidth int

	words := strings.Fields(text)

	for _, word := range words {
		wordWidth := len(word)

		if currentWidth == 0 {
			currentLine.WriteString(word)
			currentWidth = wordWidth
		} else if currentWidth+1+wordWidth <= width {
			currentLine.WriteString(" ")
			currentLine.WriteString(word)
			currentWidth += 1 + wordWidth
		} else {
			lines = append(lines, currentLine.String())
			currentLine.Reset()
			currentLine.WriteString(word)
			currentWidth = wordWidth
		}
	}

	if currentLine.Len() > 0 {
		lines = append(lines, currentLine.String())
	}

	return lines
}

// =============================================================================
// Helper functions for building context data
// =============================================================================

// BuildFileSummary creates a FileChangeSummary from file changes
func BuildFileSummary(changes *gitutils.FileChanges) FileChangeSummary {
	summary := FileChangeSummary{
		Path:   changes.Path,
		Blocks: make([]FileBlockDetail, 0, len(changes.ChangeBlocks)),
	}

	for _, block := range changes.ChangeBlocks {
		detail := FileBlockDetail{
			Type: block.Type.String(),
		}

		switch block.Type {
		case gitutils.LinesAdded:
			summary.AddedLines += block.ActualRange.Count
			detail.LineStart = block.ActualRange.Start
			detail.LineCount = block.ActualRange.Count
		case gitutils.LinesDeleted:
			summary.DeletedLines += block.CommitRange.Count
			detail.LineStart = block.CommitRange.Start
			detail.LineCount = block.CommitRange.Count
		}

		summary.Blocks = append(summary.Blocks, detail)
	}

	return summary
}

// BuildCondensedDiff creates a FileCondensedDiff from file changes
func BuildCondensedDiff(changes *gitutils.FileChanges) FileCondensedDiff {
	result := FileCondensedDiff{
		Path:   changes.Path,
		Blocks: make([]CondensedBlock, 0, len(changes.ChangeBlocks)),
	}

	for _, block := range changes.ChangeBlocks {
		condensed := CondensedBlock{
			Type: block.Type.String(),
		}

		var lines []string
		var startLine int
		if block.Type == gitutils.LinesAdded {
			lines = changes.ActualLines
			startLine = block.ActualRange.Start - 1
			condensed.LineCount = block.ActualRange.Count
		} else {
			lines = changes.CommitLines
			startLine = block.CommitRange.Start - 1
			condensed.LineCount = block.CommitRange.Count
		}

		// Context before (2 lines)
		for i := max(0, startLine-2); i < startLine && i < len(lines); i++ {
			condensed.ContextBefore = append(condensed.ContextBefore, lines[i])
		}

		// Changed lines (up to 5, or indicate truncated)
		endLine := startLine + condensed.LineCount
		if condensed.LineCount <= 5 {
			for i := startLine; i < endLine && i < len(lines); i++ {
				condensed.ChangedLines = append(condensed.ChangedLines, lines[i])
			}
		} else {
			for i := startLine; i < startLine+3 && i < len(lines); i++ {
				condensed.ChangedLines = append(condensed.ChangedLines, lines[i])
			}
			condensed.IsTruncated = true
		}

		// Context after (2 lines)
		for i := endLine; i < min(endLine+2, len(lines)); i++ {
			condensed.ContextAfter = append(condensed.ContextAfter, lines[i])
		}

		result.Blocks = append(result.Blocks, condensed)
	}

	return result
}
