# Stream C: Syntax Highlighting

**Status**: Independent - can start immediately
**Dependencies**: None

## Overview

Create a code display component with syntax highlighting for the diff pane. This will show file content with proper language highlighting and a gutter for commit group indicators.

---

## Context

This is part of a larger CommitReviewModel UI. See `COMMIT_REVIEW_PLAN.md` for full context.

The code pane needs to:
- Display file content with syntax highlighting
- Show a gutter with commit group indicators (1, 2, c, or space)
- Support line selection for assigning to commit groups
- Use colored reverse background for gutter indicators

---

## 1. Add Chroma Dependency

**File**: `gommod/go.mod`

Add:
```
github.com/alecthomas/chroma/v2 v2.x.x
```

Run: `cd gommod && go get github.com/alecthomas/chroma/v2`

Reference: https://github.com/mistakenelf/teacup/blob/main/code/code.go

---

## 2. Syntax Highlighter Wrapper

**File**: `gommod/gomtui/syntax_highlighter.go`

### Functions

```go
// HighlightCode returns syntax-highlighted code as ANSI-styled string
func HighlightCode(code string, language string) (string, error)

// DetectLanguage returns language name based on file extension
func DetectLanguage(filename string) string

// HighlightLines returns highlighted code split into lines
// Each line is a separate ANSI-styled string
func HighlightLines(code string, language string) ([]string, error)
```

### Implementation Notes

```go
import (
    "github.com/alecthomas/chroma/v2"
    "github.com/alecthomas/chroma/v2/lexers"
    "github.com/alecthomas/chroma/v2/styles"
    "github.com/alecthomas/chroma/v2/formatters"
)

func HighlightCode(code string, language string) (string, error) {
    lexer := lexers.Get(language)
    if lexer == nil {
        lexer = lexers.Fallback
    }
    lexer = chroma.Coalesce(lexer)

    style := styles.Get("monokai") // or make configurable
    if style == nil {
        style = styles.Fallback
    }

    formatter := formatters.Get("terminal256")
    if formatter == nil {
        formatter = formatters.Fallback
    }

    iterator, err := lexer.Tokenise(nil, code)
    if err != nil {
        return "", err
    }

    var buf bytes.Buffer
    err = formatter.Format(&buf, style, iterator)
    return buf.String(), err
}
```

---

## 3. Diff Pane Model

**File**: `gommod/gomtui/diff_pane_model.go`

### Type

```go
type DiffPaneModel struct {
    viewport    viewport.Model
    lines       []string        // Highlighted code lines
    rawLines    []string        // Raw lines for checksum/comparison

    // Gutter state
    gutterChars []rune          // '1', '2', 'c', or ' ' per line
    gutterColors []lipgloss.Color // Color per line

    // Selection state
    cursorLine   int
    selectionStart int           // -1 if no selection
    selectionEnd   int           // -1 if no selection

    // Display
    width   int
    height  int
    focused bool
}
```

### Methods

```go
// NewDiffPaneModel creates a new diff pane
func NewDiffPaneModel(width, height int) DiffPaneModel

// SetContent loads file content with syntax highlighting
func (m DiffPaneModel) SetContent(content string, filename string) DiffPaneModel

// SetGutter updates gutter indicators for all lines
// chars: slice of rune ('1', '2', 'c', ' ')
// colors: corresponding lipgloss colors
func (m DiffPaneModel) SetGutter(chars []rune, colors []lipgloss.Color) DiffPaneModel

// Selection methods
func (m DiffPaneModel) MoveCursorUp() DiffPaneModel
func (m DiffPaneModel) MoveCursorDown() DiffPaneModel
func (m DiffPaneModel) ExtendSelectionUp() DiffPaneModel
func (m DiffPaneModel) ExtendSelectionDown() DiffPaneModel
func (m DiffPaneModel) ClearSelection() DiffPaneModel
func (m DiffPaneModel) GetSelectedLines() (start, end int) // inclusive

// Focus
func (m DiffPaneModel) Focus() DiffPaneModel
func (m DiffPaneModel) Blur() DiffPaneModel

// BubbleTea interface
func (m DiffPaneModel) Init() tea.Cmd
func (m DiffPaneModel) Update(msg tea.Msg) (DiffPaneModel, tea.Cmd)
func (m DiffPaneModel) View() string
```

### View Rendering

The `View()` method should render:
1. Gutter column: single char with colored reverse background
2. Space separator
3. Syntax-highlighted code
4. Current line/selection in reverse video

```
┌─────────────────────────────────────┐
│1 func foo() {                       │  ← gutter "1" with color, then space, then code
│1     // added in commit 1           │
│2     // added in commit 2           │  ← gutter "2" with different color
│2     return nil                     │  ← cursor here: reverse video
│  }                                  │  ← gutter space (unchanged)
└─────────────────────────────────────┘
```

---

## 4. Gutter Colors

**File**: `gommod/gomtui/diff_pane_colors.go`

```go
// Commit group colors (colored reverse background)
var CommitGroupColors = []lipgloss.Color{
    lipgloss.Color("#4CAF50"), // Group 1: Green
    lipgloss.Color("#2196F3"), // Group 2: Blue
    lipgloss.Color("#FF9800"), // Group 3: Orange
    lipgloss.Color("#9C27B0"), // Group 4: Purple
    lipgloss.Color("#00BCD4"), // Group 5: Cyan
    // Add more as needed
}

// SingleCommitColor for "c" gutter
var SingleCommitColor = lipgloss.Color("#4CAF50") // Green

// UnchangedGutter - no color, just space
```

---

## 5. Unit Tests

**File**: `gommod/gomtui/diff_pane_model_test.go`

Test cases:
1. Syntax highlighting produces output (not empty)
2. Language detection from filename
3. Cursor movement within bounds
4. Selection extension
5. Gutter rendering with correct colors

---

## Files to Create

| File | Purpose |
|------|---------|
| `gommod/gomtui/syntax_highlighter.go` | Chroma wrapper |
| `gommod/gomtui/diff_pane_model.go` | Code pane component |
| `gommod/gomtui/diff_pane_colors.go` | Color definitions |
| `gommod/gomtui/diff_pane_model_test.go` | Unit tests |

---

## Verification

1. Create a simple test that highlights Go code and verifies ANSI output
2. Test cursor movement stays within bounds
3. Visually test with a sample file in isolation
4. Run: `cd gommod && go test ./gomtui/... -v`

---

## Notes for Implementation

- Use `github.com/charmbracelet/bubbles/viewport` for scrolling
- Gutter is 2 chars wide: indicator + space
- Selection uses reverse video (lipgloss `Reverse(true)`)
- When focused, show cursor line. When blurred, hide cursor highlight.
- Consider line wrapping behavior (probably disable it for code)
