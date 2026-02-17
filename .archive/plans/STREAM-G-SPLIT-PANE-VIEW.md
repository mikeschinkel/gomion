# Implementation Plan: Split Diff Pane with Synchronized Scrolling

## Conversation Summary

### Initial Problem: Scrolling in Diff Pane

**User's first request:** Fix scrolling issue in CommitReviewUI's 3rd pane (the "current" diff pane). When the user attempted to scroll past the last visible line going down or past the first visible line going up, the content did not scroll - the cursor would just stop at the viewport boundaries.

**Solution implemented:**
- Added `ensureCursorVisible()` method to `DiffPaneModel` (diff_pane_model.go:322-340)
- This method adjusts the viewport's `YOffset` to keep the cursor line visible when it moves beyond the current viewport boundaries
- Updated cursor movement methods (`MoveCursorUp`, `MoveCursorDown`, `ExtendSelectionUp`, `ExtendSelectionDown`) to call `ensureCursorVisible()` before `updateViewport()`
- Result: Scrolling now works correctly in the right pane

### Major Architectural Change Request

After seeing the scrolling fix work, the user experienced the current two-pane design and realized it would become problematic. They requested a major refactoring:

**User's vision:**
> "What I would like is for BOTH the 2nd pane and 3rd pane to be in a single container with a single border, but with a vertical separator between the panes where the border would be T's at the top and bottom."

**Key requirements:**
1. **Synchronized scrolling** - Both panes (committed/before and current/after) scroll together as a single unit
2. **Synchronized highlighting** - Cursor and selection are visible on BOTH sides simultaneously, not just one
3. **Single unified border** - Replace two separate bordered panes with one border around both + vertical separator with T-connectors (┬ at top, ┴ at bottom)
4. **Simplified width calculations** - New formula: `total = 5 + 2*content` (border=4, separator=1, content appears twice)
5. **Inverted odd-width handling** - Since split pane total is always ODD, we need tree to add padding when tree total is EVEN (opposite of current logic)

**Additional features requested:**
1. **Horizontal scrolling** - Handle files with lines wider than the pane width
   - Left/right arrow keys to scroll horizontally
   - Home/End to jump to column 0 or end of longest line
   - Uses `ansi.TruncateLeft()` and `ansi.Truncate()` for visual column awareness
2. **Line numbers** - Show line numbers in a shared column between the two panes
   - Toggle on/off with keybinding (e.g., 'n')
   - **Important:** Changes width formula to `total = 10 + 2*content` (always EVEN), which inverts the tree padding logic again

### User Decisions Made

Through AskUserQuestion tool, the user made three critical design decisions:

1. **Synchronized scrolling approach:** **Diff-aware scrolling based on hunks**
   - NOT simple synchronized YOffset (both panes always at same scroll position)
   - INSTEAD: Understand line correspondence from git diff hunks
   - When scrolling through added/removed lines, adjust offsets to keep matching lines aligned
   - Requires hunk metadata to know which lines correspond between versions
   - More complex but provides better UX for reviewing changes

2. **Focus cycling behavior:** **Single focus: Tree ↔ SplitPane**
   - Split pane acts as one logical unit for focus purposes
   - Cursor visible on both left and right sides simultaneously
   - Tab key cycles between tree and split pane only (not tree → left → right)
   - Simplest approach, minimizes changes to existing `FocusedPane` enum in CommitReviewModel

3. **Empty side behavior:** **Show both always, one can be empty**
   - Split pane always renders both left and right sides
   - If data missing for one side (e.g., new file has no "before" version), that side shows empty
   - Consistent UI, no special cases or conditional rendering

### Plan Development Process

**Entered plan mode** to design a comprehensive implementation approach that another session could execute.

**Phase 1: Exploration**
- Launched Explore agent (haiku model) to understand current architecture
- Agent explored:
  - How DiffPaneModel currently works
  - How CommitReviewModel manages two separate panes
  - Width calculation logic and odd-column handling
  - Viewport management and scrolling

**Phase 2: Design**
- Asked user clarifying questions about sync behavior, focus, and empty sides
- User added horizontal scrolling and line numbers requirements
- Created detailed implementation plan at `/Users/mikeschinkel/.claude/plans/peppy-swinging-aurora.md`

**Phase 3: Gap Identification**
When user asked "Is this plan ready for another session to pick up and implement?", I honestly assessed the plan and identified **critical gaps** that would block implementation:

1. **HunkInfo structure not defined** - The plan mentions `hunks []*HunkInfo` but doesn't show what fields HunkInfo contains or where it comes from
2. **Getting committed content unclear** - Plan shows `SetContent(committedContent, currentContent, filename)` but doesn't explain how to retrieve the committed/before version of a file from git
3. **buildLineMapping algorithm hand-wavy** - The diff-aware scrolling depends on this function but only shows comments, not actual implementation logic
4. **Border rendering not concrete** - Shows concept but doesn't provide complete working code for the custom border with T-connectors
5. **Keybinding integration incomplete** - Doesn't show which keys to add to commit_review_keymap.go or how to wire them in Update()

### Current Status

**Completed:**
- ✅ Fixed scrolling in DiffPaneModel (the original request)
- ✅ Created comprehensive architectural plan for split pane view
- ✅ Documented all user requirements and decisions
- ✅ Identified implementation gaps

**Pending:**
- ❌ Fill in missing critical details in the plan (HunkInfo, committed content retrieval, buildLineMapping algorithm, border rendering, keybindings)
- ❌ Implement the actual SplitDiffPaneModel component
- ❌ Refactor CommitReviewModel to use split pane instead of two separate panes
- ❌ Test end-to-end with real file diffs

### Technical Context

**Key files involved:**
- `gommod/gomtui/diff_pane_model.go` - Existing component that displays a single diff pane with syntax highlighting, gutter, cursor, selection
- `gommod/gomtui/commit_review_model.go` - Main model for commit review UI; currently has `committedPane` and `currentPane` as separate DiffPaneModel instances
- `gommod/gomtui/split_diff_pane_model.go` - **NEW FILE TO CREATE** - Will wrap two DiffPaneModel instances with synchronized behavior
- `gommod/gomtui/commit_review_keymap.go` - May need updates for horizontal scrolling and line number toggle keys
- `gommod/gomtui/commit_review_node_provider.go` - Provides tree node rendering (already reviewed, no changes needed)
- `gommod/gomtui/commit_review_tree_model.go` - Tree model for file navigation (already reviewed, no changes needed)

**Key technologies:**
- Bubble Tea (charmbracelet/bubbletea) - TUI framework with tea.Model/tea.Cmd/tea.Msg pattern
- lipgloss (charmbracelet/lipgloss) - Terminal styling with borders, padding, colors
- Viewport (charmbracelet/bubbles/viewport) - Scrollable content windows
- ANSI utilities (charmbracelet/x/ansi) - Visual width calculations that respect ANSI escape codes

**Important patterns:**
- All model methods return updated copies (immutable struct pattern)
- Width calculations must account for lipgloss adding borders/padding internally
- Use `goto` pattern for error handling cleanup
- Trust lipgloss for layout - don't manually subtract border/padding widths

### What Another Session Needs

This section provides all the detailed answers to implementation questions.

---

#### 1. HunkInfo Structure and Location

**File:** `gommod/gompkg/file_hunk_info.go`

```go
// HunkInfo provides parsed hunk data with validation state and group assignment
type HunkInfo struct {
    Header       string // Raw @@ header line
    Checksum     string // SHA256 of hunk's changed content
    OldStart     int    // Line number in old file
    OldCount     int    // Number of lines in old version
    NewStart     int    // Line number in new file
    NewCount     int    // Number of lines in new version
    Lines        []gitutils.DiffLine
    IsValid      bool // Checksum matches saved state
    SavedGroupID int  // From saved assignment (0 if new/unassigned)
}

// FileHunkInfo provides parsed hunk data for a file with validation state
type FileHunkInfo struct {
    FilePath     dt.RelFilepath
    FileChecksum string
    Hunks        []*HunkInfo
}
```

**DiffLine type (from gitutils/diff_parser.go):**
```go
type DiffLineType int
const (
    DiffContext DiffLineType = iota // " " prefix - unchanged
    DiffAdded                       // "+" prefix - new line
    DiffRemoved                     // "-" prefix - deleted line
)

type DiffLine struct {
    Type    DiffLineType
    Content string // Line content (without +/- prefix)
    OldLine int    // Line number in old file (0 if added)
    NewLine int    // Line number in new file (0 if removed)
}
```

**How to load hunk info:**
```go
// In CommitReviewModel, hunks are already loaded and cached in m.fileHunks map
hunkInfo, exists := m.fileHunks[path]  // type: *gompkg.FileHunkInfo
```

---

#### 2. Getting Committed/HEAD Version of a File

**Current bug:** In `commit_review_model.go:430-448`, `selectFile()` loads the SAME content into both panes. It should load:
- Left pane (committed): `git show HEAD:path`
- Right pane (current): Working directory content (read from disk)

**Pattern to follow:** See `gommod/gitutils/staged.go:128-142` for similar implementation:

```go
// gitShowStaged uses `git show :path` to get the staged version of a file
func (r *Repo) gitShowStaged(ctx context.Context, relPath string) (content []byte, err error) {
    var cmd = fmt.Sprintf(":%s", relPath)  // Note: ":" prefix means staged/index
    var out string
    out, err = r.runGit(ctx, r.Root, "show", cmd)
    if err != nil {
        goto end
    }
    content = []byte(out)
end:
    return content, err
}
```

**New function needed in gitutils/diff.go or repo.go:**

```go
// GetFileAtHEAD retrieves the committed version of a file from HEAD
// This is used for the left side of a diff view (the "before" state)
func (r *Repo) GetFileAtHEAD(ctx context.Context, relPath dt.RelFilepath) (content []byte, err error) {
    var cmd = fmt.Sprintf("HEAD:%s", relPath)
    var out string

    out, err = r.runGit(ctx, r.Root, "show", cmd)
    if err != nil {
        // File may not exist in HEAD (new file) - return empty content
        // Check if error is "does not exist" type
        if strings.Contains(err.Error(), "does not exist") ||
           strings.Contains(err.Error(), "fatal: path") {
            err = nil
            content = nil
            goto end
        }
        goto end
    }
    content = []byte(out)

end:
    return content, err
}
```

**Updated selectFile() should be:**
```go
func (m CommitReviewModel) selectFile(path dt.RelFilepath) (m2 CommitReviewModel) {
    var currentContent []byte  // Working directory version
    var committedContent []byte // HEAD version
    var hunkInfo *gompkg.FileHunkInfo
    var err error
    var exists bool

    m2 = m
    m2.selectedFile = path

    // Read current working directory content (right pane)
    currentContent, err = dt.FilepathJoin(m.repo.Root, path).ReadFile()
    if err != nil {
        m2.Logger.Error("Failed to read current file", "path", path, "error", err)
        goto end
    }

    // Read committed/HEAD content (left pane)
    // Use context.Background() or pass context through model
    committedContent, err = m.repo.GetFileAtHEAD(context.Background(), path)
    if err != nil {
        m2.Logger.Error("Failed to read committed file", "path", path, "error", err)
        // Fall back to empty content for new files
        committedContent = nil
    }

    // Load content into split pane (new)
    m2.splitPane = m2.splitPane.SetContent(
        string(committedContent),  // Left: before/HEAD
        string(currentContent),    // Right: after/current
        string(path),
    )

    // Load hunk info if available
    hunkInfo, exists = m2.fileHunks[path]
    if !exists {
        goto end
    }

    // Update gutter based on assignments
    m2 = m2.updateGutterFromHunks(hunkInfo)

end:
    return m2
}
```

---

#### 3. Concrete buildLineMapping Algorithm

The line mapping creates correspondence between cursor positions and actual line numbers in both files.

```go
// LineMapping tracks correspondence between left (old) and right (new) file positions
type LineMapping struct {
    LeftLine  int           // Line number in committed version (-1 if not present)
    RightLine int           // Line number in current version (-1 if not present)
    DiffType  DiffLineType  // context, added, or removed
}

// buildLineMapping creates the line correspondence map from hunk data
// This enables diff-aware scrolling where added/removed lines are properly aligned
func buildLineMapping(hunks []*gompkg.HunkInfo, leftLineCount, rightLineCount int) []LineMapping {
    var mappings []LineMapping

    // Start with context lines at the beginning (before first hunk)
    leftLine := 1
    rightLine := 1

    for _, hunk := range hunks {
        // Add context lines before this hunk
        for leftLine < hunk.OldStart && rightLine < hunk.NewStart {
            mappings = append(mappings, LineMapping{
                LeftLine:  leftLine,
                RightLine: rightLine,
                DiffType:  gitutils.DiffContext,
            })
            leftLine++
            rightLine++
        }

        // Process hunk lines
        for _, diffLine := range hunk.Lines {
            switch diffLine.Type {
            case gitutils.DiffContext:
                // Context line: present in both
                mappings = append(mappings, LineMapping{
                    LeftLine:  diffLine.OldLine,
                    RightLine: diffLine.NewLine,
                    DiffType:  gitutils.DiffContext,
                })
                leftLine = diffLine.OldLine + 1
                rightLine = diffLine.NewLine + 1

            case gitutils.DiffRemoved:
                // Removed: only in left (old)
                mappings = append(mappings, LineMapping{
                    LeftLine:  diffLine.OldLine,
                    RightLine: -1,  // Not present in right
                    DiffType:  gitutils.DiffRemoved,
                })
                leftLine = diffLine.OldLine + 1

            case gitutils.DiffAdded:
                // Added: only in right (new)
                mappings = append(mappings, LineMapping{
                    LeftLine:  -1,  // Not present in left
                    RightLine: diffLine.NewLine,
                    DiffType:  gitutils.DiffAdded,
                })
                rightLine = diffLine.NewLine + 1
            }
        }
    }

    // Add remaining context lines after last hunk
    for leftLine <= leftLineCount && rightLine <= rightLineCount {
        mappings = append(mappings, LineMapping{
            LeftLine:  leftLine,
            RightLine: rightLine,
            DiffType:  gitutils.DiffContext,
        })
        leftLine++
        rightLine++
    }

    // Handle case where one file is longer than the other
    for leftLine <= leftLineCount {
        mappings = append(mappings, LineMapping{
            LeftLine:  leftLine,
            RightLine: -1,
            DiffType:  gitutils.DiffRemoved,
        })
        leftLine++
    }
    for rightLine <= rightLineCount {
        mappings = append(mappings, LineMapping{
            LeftLine:  -1,
            RightLine: rightLine,
            DiffType:  gitutils.DiffAdded,
        })
        rightLine++
    }

    return mappings
}
```

**Using the mapping for synchronized scrolling:**
```go
func (m SplitDiffPaneModel) syncScrollPosition() SplitDiffPaneModel {
    cursorPos := m.sharedCursor  // Index into lineMap

    if cursorPos >= len(m.lineMap) || cursorPos < 0 {
        return m
    }

    mapping := m.lineMap[cursorPos]

    // Calculate YOffset to keep the cursor line visible
    // Both panes should scroll to show their respective lines at the same viewport position
    viewportMidpoint := m.height / 2

    // For left pane
    if mapping.LeftLine > 0 {
        leftOffset := mapping.LeftLine - viewportMidpoint
        if leftOffset < 0 {
            leftOffset = 0
        }
        m.leftPane = m.leftPane.SetYOffset(leftOffset)
    }

    // For right pane
    if mapping.RightLine > 0 {
        rightOffset := mapping.RightLine - viewportMidpoint
        if rightOffset < 0 {
            rightOffset = 0
        }
        m.rightPane = m.rightPane.SetYOffset(rightOffset)
    }

    return m
}
```

---

#### 4. Complete Border Rendering Implementation

```go
// View renders the split diff pane with synchronized content
func (m SplitDiffPaneModel) View() string {
    if m.width == 0 || m.height == 0 {
        return ""
    }

    // Calculate content widths
    // Formula: total = border(2) + leftContent + separator(1) + rightContent + border(2)
    // So: total = 5 + leftContent + rightContent
    // If line numbers: total = 5 + leftContent + separator(1) + lineNum(4) + separator(1) + rightContent
    //                = 11 + leftContent + rightContent
    contentWidth := m.splitContentWidth

    // Get rendered content from both viewports (already handles syntax highlighting)
    leftContent := m.leftPane.View()
    rightContent := m.rightPane.View()

    // Split into lines
    leftLines := strings.Split(leftContent, "\n")
    rightLines := strings.Split(rightContent, "\n")

    // Determine max lines for rendering
    maxLines := m.height - 2  // Subtract 2 for top/bottom border
    if maxLines < 0 {
        maxLines = 0
    }

    // Build content lines with vertical separator
    var contentLines []string
    for i := 0; i < maxLines; i++ {
        left := m.getLineOrPadded(leftLines, i, contentWidth)
        right := m.getLineOrPadded(rightLines, i, contentWidth)

        if m.showLineNumbers {
            lineNum := m.formatLineNumber(i)
            contentLines = append(contentLines, left+"│"+lineNum+"│"+right)
        } else {
            contentLines = append(contentLines, left+"│"+right)
        }
    }

    // Build the complete bordered output with T-connectors
    var result strings.Builder

    // Top border with T-connector
    if m.showLineNumbers {
        result.WriteString("╭" + strings.Repeat("─", contentWidth) + "┬" +
            strings.Repeat("─", m.lineNumWidth) + "┬" +
            strings.Repeat("─", contentWidth) + "╮\n")
    } else {
        result.WriteString("╭" + strings.Repeat("─", contentWidth) + "┬" +
            strings.Repeat("─", contentWidth) + "╮\n")
    }

    // Content lines with left/right borders
    for _, line := range contentLines {
        result.WriteString("│" + line + "│\n")
    }

    // Bottom border with T-connector
    if m.showLineNumbers {
        result.WriteString("╰" + strings.Repeat("─", contentWidth) + "┴" +
            strings.Repeat("─", m.lineNumWidth) + "┴" +
            strings.Repeat("─", contentWidth) + "╯")
    } else {
        result.WriteString("╰" + strings.Repeat("─", contentWidth) + "┴" +
            strings.Repeat("─", contentWidth) + "╯")
    }

    return result.String()
}

// getLineOrPadded returns a line padded/truncated to exact width
func (m SplitDiffPaneModel) getLineOrPadded(lines []string, index, width int) string {
    var line string
    if index < len(lines) {
        line = lines[index]
    }

    // Apply horizontal scroll offset
    if m.xOffset > 0 {
        line = ansi.TruncateLeft(line, m.xOffset, "")
    }

    // Truncate to width (preserving ANSI codes)
    line = ansi.Truncate(line, width, "")

    // Get visual width after truncation
    visualWidth := ansi.StringWidth(line)

    // Pad if needed
    if visualWidth < width {
        line = line + strings.Repeat(" ", width-visualWidth)
    }

    return line
}

// formatLineNumber returns the line number string for the shared column
func (m SplitDiffPaneModel) formatLineNumber(cursorIndex int) string {
    if cursorIndex >= len(m.lineMap) {
        return strings.Repeat(" ", m.lineNumWidth)
    }

    mapping := m.lineMap[cursorIndex]

    // Show the right (new) line number, or left if right is -1
    var num int
    if mapping.RightLine > 0 {
        num = mapping.RightLine
    } else if mapping.LeftLine > 0 {
        num = mapping.LeftLine
    } else {
        return strings.Repeat(" ", m.lineNumWidth)
    }

    numStr := fmt.Sprintf("%*d", m.lineNumWidth, num)
    style := lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))
    return style.Render(numStr)
}
```

---

#### 5. Keybinding Integration Details

**Add to commit_review_keymap.go:**

```go
// In CommitReviewKeyMap struct, add:
type CommitReviewKeyMap struct {
    // ... existing fields ...

    // Horizontal scrolling (when split pane is focused)
    ScrollLeft  key.Binding
    ScrollRight key.Binding
    ScrollHome  key.Binding
    ScrollEnd   key.Binding

    // Line numbers toggle
    ToggleLineNumbers key.Binding
}

// In NewCommitReviewKeyMap(), add:
func NewCommitReviewKeyMap() CommitReviewKeyMap {
    return CommitReviewKeyMap{
        // ... existing bindings ...

        ScrollLeft: key.NewBinding(
            key.WithKeys("left"),
            key.WithHelp("←", "scroll left"),
        ),
        ScrollRight: key.NewBinding(
            key.WithKeys("right"),
            key.WithHelp("→", "scroll right"),
        ),
        ScrollHome: key.NewBinding(
            key.WithKeys("home"),
            key.WithHelp("home", "start of line"),
        ),
        ScrollEnd: key.NewBinding(
            key.WithKeys("end"),
            key.WithHelp("end", "end of line"),
        ),
        ToggleLineNumbers: key.NewBinding(
            key.WithKeys("n"),
            key.WithHelp("n", "toggle line numbers"),
        ),
    }
}
```

**Wire in Update() in commit_review_model.go:**

```go
// In handleCodePaneFocus() or equivalent:
func (m CommitReviewModel) handleCodePaneFocus(msg tea.KeyMsg) (CommitReviewModel, tea.Cmd) {
    switch {
    // ... existing cases ...

    case key.Matches(msg, m.Keys.ScrollLeft):
        m.splitPane = m.splitPane.ScrollLeft()
        return m, nil

    case key.Matches(msg, m.Keys.ScrollRight):
        m.splitPane = m.splitPane.ScrollRight()
        return m, nil

    case key.Matches(msg, m.Keys.ScrollHome):
        m.splitPane = m.splitPane.ScrollToColumn(0)
        return m, nil

    case key.Matches(msg, m.Keys.ScrollEnd):
        m.splitPane = m.splitPane.ScrollToEnd()
        return m, nil

    case key.Matches(msg, m.Keys.ToggleLineNumbers):
        m.splitPane = m.splitPane.ToggleLineNumbers()
        return m, nil
    }

    return m, nil
}
```

**SplitDiffPaneModel methods for keybindings:**

```go
const scrollStep = 4  // Characters to scroll per key press

func (m SplitDiffPaneModel) ScrollLeft() SplitDiffPaneModel {
    m.xOffset -= scrollStep
    if m.xOffset < 0 {
        m.xOffset = 0
    }
    return m
}

func (m SplitDiffPaneModel) ScrollRight() SplitDiffPaneModel {
    m.xOffset += scrollStep
    // Optional: cap at max line width
    return m
}

func (m SplitDiffPaneModel) ScrollToColumn(col int) SplitDiffPaneModel {
    m.xOffset = col
    if m.xOffset < 0 {
        m.xOffset = 0
    }
    return m
}

func (m SplitDiffPaneModel) ScrollToEnd() SplitDiffPaneModel {
    // Find the longest line in both panes
    // NOTE: DiffPaneModel.rawLines is private, so add a getter:
    //   func (m DiffPaneModel) RawLines() []string { return m.rawLines }
    maxWidth := 0
    for _, line := range m.leftPane.RawLines() {
        w := ansi.StringWidth(line)
        if w > maxWidth {
            maxWidth = w
        }
    }
    for _, line := range m.rightPane.RawLines() {
        w := ansi.StringWidth(line)
        if w > maxWidth {
            maxWidth = w
        }
    }

    // Set offset to show the end of lines
    if maxWidth > m.splitContentWidth {
        m.xOffset = maxWidth - m.splitContentWidth
    }
    return m
}

// Add to DiffPaneModel (diff_pane_model.go):
func (m DiffPaneModel) RawLines() []string {
    return m.rawLines
}

func (m SplitDiffPaneModel) ToggleLineNumbers() SplitDiffPaneModel {
    m.showLineNumbers = !m.showLineNumbers
    // Note: This changes the width calculations!
    // The parent CommitReviewModel should call recalculateLayout() after this
    return m
}
```

---

---

#### 6. Required Imports

**For split_diff_pane_model.go:**
```go
import (
    "fmt"
    "strings"

    "github.com/charmbracelet/bubbles/viewport"
    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"
    "github.com/charmbracelet/x/ansi"
    "github.com/mikeschinkel/gomion/gommod/gitutils"
    "github.com/mikeschinkel/gomion/gommod/gompkg"
)
```

**For gitutils additions (GetFileAtHEAD):**
```go
import (
    "context"
    "strings"

    "github.com/mikeschinkel/go-dt"
)
```

---

#### 7. Verification and Testing

**Manual testing checklist:**
1. Run `gomion commit` from the repo root
2. Navigate to a file in the tree
3. Verify left pane shows HEAD version, right shows working version
4. Press up/down arrows - both sides should scroll in sync
5. Press left/right arrows - horizontal scroll works
6. Press 'n' key - line numbers toggle on/off
7. Select lines with shift+up/down - selection visible on both sides
8. Resize terminal - layout recalculates correctly
9. Test with a new file (no HEAD version) - left pane should be empty
10. Test with a deleted file - verify graceful handling

**Build verification:**
```bash
cd /Users/mikeschinkel/Projects/gomion/gommod
go build -o /dev/null ./gomtui/...
go build -o /dev/null ./gitutils/...
```

---

These sections provide all the concrete implementation details that were previously missing from the plan. Another session can now execute the implementation without needing to ask clarifying questions about these specific aspects.

---

## Overview

Replace the two separate diff panes (committed and current) with a single `SplitDiffPaneModel` that displays both sides in a unified view with synchronized scrolling, highlighting, and a clean single-border design.

## Requirements

From user request:
1. **Synchronized scrolling** - Both sides scroll together
2. **Synchronized highlighting** - Cursor/selection visible on both sides
3. **Single unified border** - Replace two borders with one border + vertical separator with T-connectors
4. **Simplified width calculations** - New formula: `width = 3 + 2 * contentWidth` (always odd)
5. **Inverted odd-handling** - Add tree right padding when tree is naturally EVEN (opposite of current)

## Architecture

### New Component: SplitDiffPaneModel

```
SplitDiffPaneModel
├── leftPane  DiffPaneModel  (committed/before state)
├── rightPane DiffPaneModel  (current/after state)
├── focusedSide enum         (FocusLeft or FocusRight)
└── sharedCursor int         (cursor line shared between both)
```

**Key behaviors:**
- Both panes render the same file at the same scroll position
- Cursor movements affect both panes
- Only the focused side responds to input
- Border renders once around both, vertical separator between
- **CRITICAL: Content must NOT word-wrap** - lines extend beyond visible width for horizontal scrolling

## Implementation Steps

### Step 0: Update DiffPaneModel to support horizontal scrolling

**File:** `gommod/gomtui/diff_pane_model.go`

**CRITICAL CHANGE NEEDED:** DiffPaneModel currently may word-wrap content. It needs to support horizontal scrolling without wrapping.

**Add to DiffPaneModel:**
```go
type DiffPaneModel struct {
    // ... existing fields ...
    xOffset int  // Horizontal scroll offset
}

// Add methods:
func (m DiffPaneModel) SetXOffset(xOffset int) DiffPaneModel
func (m DiffPaneModel) GetXOffset() int
```

**Update renderLine() method:**
- Apply horizontal truncation based on `xOffset` and viewport width
- Use `ansi.TruncateLeft(line, m.xOffset, "")` to skip first xOffset columns
- Use `ansi.Truncate(result, contentWidth, "")` to limit to visible width
- This prevents word-wrap by explicitly controlling what's visible

### Step 1: Create split_diff_pane_model.go

**File:** `gommod/gomtui/split_diff_pane_model.go`

**Structure:**
```go
type SplitSide int
const (
    SplitLeft SplitSide = iota
    SplitRight
)

type SplitDiffPaneModel struct {
    leftPane    DiffPaneModel
    rightPane   DiffPaneModel
    focusedSide SplitSide
    width       int  // Total width (for both panes + separator)
    height      int
}

// NewSplitDiffPaneModel(width, height int) SplitDiffPaneModel
// SetContent(leftContent, rightContent, filename string) SplitDiffPaneModel
// SetGutter(chars []rune, colors []lipgloss.Color) SplitDiffPaneModel // Only on right
// MoveCursorUp/Down() SplitDiffPaneModel
// ExtendSelectionUp/Down() SplitDiffPaneModel
// CycleFocus() SplitDiffPaneModel
// SetSize(width, height int) SplitDiffPaneModel
// Init() tea.Cmd
// Update(tea.Msg) (SplitDiffPaneModel, tea.Cmd)
// View() string
```

**Key methods:**

**SetContent()** - Load content into both panes:
```go
m.leftPane = m.leftPane.SetContent(leftContent, filename)
m.rightPane = m.rightPane.SetContent(rightContent, filename)
// Ensure synchronized scroll position
m = m.syncScrollPosition()
```

**MoveCursorUp/Down()** - Synchronized movement:
```go
// Move cursor on BOTH panes
m.leftPane = m.leftPane.MoveCursorUp()
m.rightPane = m.rightPane.MoveCursorUp()
// Sync scroll to keep both in view
m = m.syncScrollPosition()
```

**syncScrollPosition()** - Keep viewports in sync:
```go
// Get the scroll position from the focused pane
yOffset := m.getFocusedPane().YOffset()
// Apply to both
m.leftPane = m.leftPane.SetYOffset(yOffset)
m.rightPane = m.rightPane.SetYOffset(yOffset)
```

**View()** - Custom rendering with single border and vertical separator:
```go
// Get rendered content from both viewports
leftView := m.leftPane.View()
rightView := m.rightPane.View()

// Split into lines
leftLines := strings.Split(leftView, "\n")
rightLines := strings.Split(rightView, "\n")

// Join each line with separator: "leftLine│rightLine"
var joined []string
for i := 0; i < max(len(leftLines), len(rightLines)); i++ {
    left := getLineOrEmpty(leftLines, i)
    right := getLineOrEmpty(rightLines, i)
    joined = append(joined, left + "│" + right)
}

// Wrap with single border (custom border with T-connectors)
border := lipgloss.Border{
    Top:    "─", Bottom: "─", Left: "│", Right: "│",
    TopLeft: "╭", TopRight: "╮",
    BottomLeft: "╰", BottomRight: "╯",
    // Key: custom middle connectors for the vertical separator
    MiddleLeft: "├", MiddleRight: "┤", // T-connectors
    // Note: lipgloss doesn't directly support this - we may need manual rendering
}

// Render with border
style := lipgloss.NewStyle().
    Border(border).
    BorderForeground(m.borderColor())

return style.Render(strings.Join(joined, "\n"))
```

**Border rendering strategy:**
Since lipgloss doesn't support T-connectors mid-pane, we'll manually construct:
```go
topBorder := "╭" + strings.Repeat("─", leftWidth) + "┬" + strings.Repeat("─", rightWidth) + "╮"
bottomBorder := "╰" + strings.Repeat("─", leftWidth) + "┴" + strings.Repeat("─", rightWidth) + "╯"

var rendered []string
rendered = append(rendered, topBorder)
for _, line := range contentLines {
    rendered = append(rendered, "│" + line + "│")
}
rendered = append(rendered, bottomBorder)
```

### Step 2: Update CommitReviewModel

**File:** `gommod/gomtui/commit_review_model.go`

**Changes to struct:**
```go
type CommitReviewModel struct {
    // ... existing fields ...

    // REMOVE:
    // committedPane DiffPaneModel
    // currentPane   DiffPaneModel
    // pane2ContentWidth int
    // pane2TotalWidth   int
    // pane3ContentWidth int
    // pane3TotalWidth   int

    // ADD:
    splitPane         SplitDiffPaneModel
    splitContentWidth int  // Content width for ONE side
    splitTotalWidth   int  // Total width for BOTH sides + separator + border
}
```

**Update calculateLayout():**

OLD logic:
```go
// Both panes get halfTotal each
halfTotal = remainingWidth / 2
m.pane2TotalWidth = halfTotal + 3
m.pane3TotalWidth = halfTotal + 3
```

NEW logic:
```go
// Single split pane gets all remaining width
m.splitTotalWidth = remainingWidth

// Content width for each side
// Formula: total = border(4) + leftContent + separator(1) + rightContent
// So: total = 4 + content + 1 + content = 5 + 2*content
// Therefore: content = (total - 5) / 2
m.splitContentWidth = (m.splitTotalWidth - 5) / 2
```

**Update odd-width handling:**

OLD logic:
```go
// If remaining odd, add padding to tree
if potentialRemaining % 2 == 1 {
    m.treeRightPadding = 2
}
```

NEW logic:
```go
// Split pane formula: 5 + 2*content
// This is always ODD (5 is odd, 2*content is even)
// So we need remaining to be ODD
// Therefore: add padding when tree total is EVEN (to make remaining odd)

normalTreeTotal := treeContentWidth + 1 + 1 + 4  // padding + border
if normalTreeTotal % 2 == 0 {  // EVEN tree → make it ODD
    m.treeRightPadding = 2
}
```

**Update View():**
```go
// REMOVE pane2 and pane3 rendering

// ADD single split pane:
if m.showPane2 && m.showPane3 {
    splitStyle := lipgloss.NewStyle().
        Width(m.splitTotalWidth).
        Height(paneHeight).
        // No border here - SplitDiffPaneModel handles it

    panes = append(panes, m.splitPane.View())
}

// Handle single pane visibility (if one pane hidden, fall back to single DiffPaneModel?)
// Or: always show split, just render empty on hidden side
```

**Update selectFile():**
```go
// REMOVE separate SetContent calls
// m.committedPane = m.committedPane.SetContent(...)
// m.currentPane = m.currentPane.SetContent(...)

// ADD single split SetContent:
m.splitPane = m.splitPane.SetContent(
    string(committedContent),  // Left side
    string(currentContent),    // Right side
    string(path),
)

// Gutter only on right side
m = m.updateGutterFromHunks(hunkInfo)
```

**Update updateGutterFromHunks():**
```go
// REMOVE: m.currentPane = m.currentPane.SetGutter(...)
// ADD: m.splitPane = m.splitPane.SetGutter(...)
```

**Update handleCodePaneFocus():**
```go
// REMOVE separate handling of m.currentPane

// ADD split pane handling:
case key.Matches(msg, m.Keys.CodeUp):
    m.splitPane = m.splitPane.MoveCursorUp()
case key.Matches(msg, m.Keys.CodeDown):
    m.splitPane = m.splitPane.MoveCursorDown()
// etc.
```

### Step 3: Update FocusedPane enum

**File:** `gommod/gomtui/commit_review_model.go`

**Consider renaming or extending:**
```go
// Option 1: Keep existing, code pane is now split
const (
    FocusTree FocusedPane = iota
    FocusCode  // Now means "split pane"
)
// Split pane internally tracks which side (left/right)

// Option 2: Expand enum
const (
    FocusTree FocusedPane = iota
    FocusSplitLeft
    FocusSplitRight
)
```

**Recommendation:** Keep existing enum, split pane tracks internal focus. This minimizes changes to CommitReviewModel.

### Step 4: Update recalculateLayout()

**File:** `gommod/gomtui/commit_review_model.go`

```go
func (m CommitReviewModel) recalculateLayout() CommitReviewModel {
    m = m.calculateLayout()
    paneHeight := m.calculatePaneHeight()

    // Tree stays the same
    m.treePane = m.treePane.SetSize(m.treeContentWidth, paneHeight)

    // REMOVE separate pane SetSize calls
    // m.committedPane = m.committedPane.SetSize(...)
    // m.currentPane = m.currentPane.SetSize(...)

    // ADD split pane SetSize:
    m.splitPane = m.splitPane.SetSize(m.splitContentWidth, paneHeight)

    return m
}
```

### Step 5: Test and Verify

**Manual testing:**
1. Run gomion commit command
2. Navigate to CommitReview view
3. Select a file
4. **Verify synchronized scrolling:**
   - Press down arrow repeatedly
   - Both sides should scroll together
   - Cursor should be visible on both sides
5. **Verify highlighting:**
   - Current line should highlight on both left and right
   - Selection (shift+up/down) should show on both sides
6. **Verify border:**
   - Single border around both panes
   - Vertical separator down the middle
   - T-connectors at top and bottom
7. **Verify width calculations:**
   - Split pane should fill available space
   - Both sides should be equal width
   - Tree right padding should handle odd columns correctly (opposite logic)

**Edge cases:**
- Files with different line counts (one longer than other)
- Empty files
- Very wide files (horizontal scrolling?)
- Terminal resize

## Files to Modify

1. **NEW:** `gommod/gomtui/split_diff_pane_model.go` - New component
2. **MODIFY:** `gommod/gomtui/commit_review_model.go` - Replace two panes with split pane
3. **POSSIBLY MODIFY:** `gommod/gomtui/commit_review_keymap.go` - If we add left/right focus cycle keys

## Diff-Aware Scrolling Implementation

Since user chose diff-aware scrolling, we need to implement line correspondence tracking:

### Approach

**Data Structure:** Line mapping
```go
type LineMapping struct {
    leftLine  int  // Line number in left (committed) version
    rightLine int  // Line number in right (current) version
    hunked    bool // Is this line part of a diff hunk?
}

type SplitDiffPaneModel struct {
    // ... existing fields ...
    lineMap []LineMapping  // Maps cursor position to both sides
}
```

**Building the line map:**
When `SetContent()` is called with hunk metadata:
```go
func (m SplitDiffPaneModel) SetContent(leftContent, rightContent, filename string, hunks []*HunkInfo) SplitDiffPaneModel {
    // Parse both contents into lines
    leftLines := strings.Split(leftContent, "\n")
    rightLines := strings.Split(rightContent, "\n")

    // Build line correspondence from hunk metadata
    m.lineMap = buildLineMapping(leftLines, rightLines, hunks)

    // Set content on both panes
    m.leftPane = m.leftPane.SetContent(leftContent, filename)
    m.rightPane = m.rightPane.SetContent(rightContent, filename)

    return m
}

func buildLineMapping(leftLines, rightLines []string, hunks []*HunkInfo) []LineMapping {
    // For each line position (cursor position):
    // - Determine which lines are visible on left vs right
    // - Handle added lines (only on right)
    // - Handle removed lines (only on left)
    // - Handle unchanged lines (on both)

    // This requires parsing the hunk metadata to know:
    // - Which lines are additions (only in right)
    // - Which lines are deletions (only in left)
    // - Which lines are context (in both)
}
```

**Using the line map for synchronized scrolling:**
```go
func (m SplitDiffPaneModel) syncScrollPosition() SplitDiffPaneModel {
    cursorPos := m.getCursorPosition()  // Shared cursor position

    if cursorPos >= len(m.lineMap) {
        return m
    }

    mapping := m.lineMap[cursorPos]

    // Set each pane to show its corresponding line
    if mapping.leftLine >= 0 {
        m.leftPane = m.leftPane.ensureCursorVisible()
    }
    if mapping.rightLine >= 0 {
        m.rightPane = m.rightPane.ensureCursorVisible()
    }

    return m
}
```

**Simplified approach (for initial implementation):**

If hunk metadata is not readily available, start with **simple synchronized scrolling** and add diff-awareness later:
1. Both panes always scroll together (same YOffset)
2. Empty space appears where lines don't match
3. Add TODO for diff-aware enhancement

This allows iterative development without blocking the main feature.

## Risks and Considerations

1. **Complexity of custom border rendering** - lipgloss doesn't natively support T-connectors mid-pane; we'll need manual construction
2. **Diff-aware scrolling complexity** - Requires hunk metadata and line correspondence mapping; may be complex to implement correctly
3. **Hunk metadata availability** - Need to ensure HunkInfo is available when loading file content
4. **Performance** - Rendering two viewports + joining lines + line mapping; should be fine but monitor
5. **Backward compatibility** - Completely changes the pane structure; no migration path needed (internal component)

## User Decisions

1. **Synchronized scrolling:** ✅ **Diff-aware scrolling based on hunks**
   - Understand line correspondence from git diffs
   - When scrolling through added/removed lines, adjust offsets to keep matching lines aligned
   - Requires hunk metadata to know which lines correspond

2. **Focus cycling:** ✅ **Single focus: Tree ↔ SplitPane**
   - Split pane acts as one unit
   - Cursor visible on both sides simultaneously
   - Tab cycles between tree and split pane only
   - Simplest approach

3. **Empty side behavior:** ✅ **Show both always, one can be empty**
   - Split pane always shows both sides
   - If data missing for one side, shows empty
   - Consistent UI, no special cases

## Additional Features

### 1. Horizontal Scrolling

**Requirement:** Handle files with lines wider than the pane width.

**CRITICAL:** Content must NOT word-wrap. Lines should extend beyond the visible width and be scrollable horizontally.

**Disabling word-wrap:**
- DiffPaneModel's viewport must NOT have any width-based truncation or wrapping enabled
- When rendering lines, do NOT let lipgloss or viewport auto-wrap
- Instead, manually truncate lines based on `xOffset` and visible width using ANSI-aware functions

**Implementation:**
```go
type SplitDiffPaneModel struct {
    // ... existing fields ...
    xOffset int  // Horizontal scroll position (shared between both panes)
}

// Add methods:
// ScrollLeft() SplitDiffPaneModel
// ScrollRight() SplitDiffPaneModel
```

**Keybindings:**
- Left arrow: Scroll left
- Right arrow: Scroll right
- Home: Jump to column 0
- End: Jump to end of longest line

**Rendering with horizontal offset:**
```go
func renderLineWithOffset(line string, xOffset, width int) string {
    // Use ansi.TruncateLeft() to skip first xOffset visual columns
    // Then ansi.Truncate() to limit to width columns
    visible := ansi.TruncateLeft(line, xOffset, "")
    return ansi.Truncate(visible, width, "")
}
```

**Viewport configuration to prevent wrapping:**
```go
// In DiffPaneModel or SplitDiffPaneModel
vp := viewport.New(width, height)
// Ensure viewport doesn't wrap - it should show content as-is
// The viewport.Model doesn't have a SetWrap() method, so we control this
// by ensuring the content we set via SetContent() is already truncated
// to the visible width (accounting for xOffset)
```

**Key insight:** The viewport itself doesn't wrap - it just displays whatever string content we give it. We control wrapping by how we prepare the content string in `updateViewport()`. By using `ansi.Truncate()` on each line, we ensure lines are cut off at the visible width instead of wrapping.

### 2. Line Numbers

**Requirement:** Show line numbers in a shared column between the two panes.

**Layout with line numbers:**
```
╭────────────────┬───┬────────────────┬────────────────╮
│ Tree           │ # │ Left (Before)  │ Right (After)  │
│                │ 1 │ line 1         │ line 1         │
│                │ 2 │ line 2         │ line 2 (edit)  │
│                │ 3 │                │ line 3 (added) │
│                │ 4 │ line 3         │ line 4         │
╰────────────────┴───┴────────────────┴────────────────╯
```

**Implementation:**
```go
type SplitDiffPaneModel struct {
    // ... existing fields ...
    showLineNumbers bool
    lineNumWidth    int  // Width of line number column (e.g., 4 chars for "999 ")
}

// Rendering:
func (m SplitDiffPaneModel) renderLineWithNumbers(lineNum int, leftLine, rightLine string) string {
    numStr := fmt.Sprintf("%*d ", m.lineNumWidth-1, lineNum)
    numStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))

    return leftLine + "│" + numStyle.Render(numStr) + "│" + rightLine
}
```

**Width calculations with line numbers:**
```go
// Total width formula becomes:
// total = border(4) + leftContent + separator(1) + lineNums(4) + separator(1) + rightContent
// total = 10 + 2*content
// Always EVEN now (10 is even, 2*content is even)
```

**Note:** This changes the odd/even logic for tree padding again!

**Toggle keybinding:**
- Add key to toggle line numbers on/off (e.g., 'n')

## Success Criteria

- ✅ Single split pane replaces two separate panes
- ✅ Synchronized scrolling works in both directions (vertical)
- ✅ Cursor/selection highlights on both sides simultaneously
- ✅ Single border with vertical separator and T-connectors
- ✅ Width calculations simplified and correct
- ✅ Tree odd-width handling inverted (add padding when tree EVEN)
- ✅ Horizontal scrolling works for wide lines
- ✅ Line numbers display in shared column between panes
- ✅ Line numbers toggle on/off
- ✅ No visual glitches or rendering artifacts
- ✅ All existing functionality preserved (file navigation, gutter, etc.)
