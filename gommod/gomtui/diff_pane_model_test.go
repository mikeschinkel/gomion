package gomtui

import (
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teadiffview"
)

func TestHighlightCode(t *testing.T) {
	code := `package main

func main() {
	println("hello")
}`

	result, err := HighlightCode(code, "go")
	if err != nil {
		t.Fatalf("HighlightCode failed: %v", err)
	}

	if result == "" {
		t.Error("Expected non-empty highlighted code")
	}

	if result == code {
		t.Error("Expected highlighted code to differ from input")
	}

	if !strings.Contains(result, "\033[") {
		t.Error("Expected ANSI escape codes in highlighted output")
	}
}

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		filename dt.RelFilepath
		want     string
	}{
		{"main.go", "go"},
		{"script.py", "python"},
		{"style.css", "css"},
		{"index.html", "html"},
		{"app.js", "js"},
		{"no_extension", "text"},
		{"", "text"},
	}

	for _, tt := range tests {
		got := DetectChromaLexerName(tt.filename)
		if got != tt.want {
			t.Errorf("DetectChromaLexerName(%q) = %q, want %q", tt.filename, got, tt.want)
		}
	}
}

func TestHighlightLines(t *testing.T) {
	code := "line 1\nline 2\nline 3"

	lines, err := HighlightLines(code, "text")
	if err != nil {
		t.Fatalf("HighlightLines failed: %v", err)
	}

	if len(lines) != 3 {
		t.Errorf("Expected 3 lines, got %d", len(lines))
	}
}

func TestDiffPaneModel_CursorMovement(t *testing.T) {
	model := NewDiffPaneModel(80, 20)
	content := "line 1\nline 2\nline 3\nline 4\nline 5"

	model = model.SetContent(content, "test.txt")

	if model.cursorLine != 0 {
		t.Errorf("Initial cursor should be at 0, got %d", model.cursorLine)
	}

	model = model.MoveCursorDown()
	if model.cursorLine != 1 {
		t.Errorf("Cursor should be at 1 after MoveCursorDown, got %d", model.cursorLine)
	}

	model = model.MoveCursorDown()
	model = model.MoveCursorDown()
	if model.cursorLine != 3 {
		t.Errorf("Cursor should be at 3, got %d", model.cursorLine)
	}

	model = model.MoveCursorUp()
	if model.cursorLine != 2 {
		t.Errorf("Cursor should be at 2 after MoveCursorUp, got %d", model.cursorLine)
	}

	model.cursorLine = 0
	model = model.MoveCursorUp()
	if model.cursorLine != 0 {
		t.Error("Cursor should not move above 0")
	}

	model.cursorLine = 4
	model = model.MoveCursorDown()
	if model.cursorLine != 4 {
		t.Error("Cursor should not move beyond last line")
	}
}

func TestDiffPaneModel_Selection(t *testing.T) {
	model := NewDiffPaneModel(80, 20)
	content := "line 1\nline 2\nline 3\nline 4\nline 5"

	model = model.SetContent(content, "test.txt")

	start, end := model.GetSelectedLines()
	if start != -1 || end != -1 {
		t.Error("Initial selection should be empty")
	}

	model = model.ExtendSelectionDown()
	start, end = model.GetSelectedLines()
	if start != 0 || end != 1 {
		t.Errorf("Selection should be 0-1, got %d-%d", start, end)
	}

	model = model.ExtendSelectionDown()
	start, end = model.GetSelectedLines()
	if start != 0 || end != 2 {
		t.Errorf("Selection should be 0-2, got %d-%d", start, end)
	}

	model = model.ClearSelection()
	start, end = model.GetSelectedLines()
	if start != -1 || end != -1 {
		t.Error("Selection should be cleared")
	}

	model.cursorLine = 2
	model = model.ExtendSelectionUp()
	start, end = model.GetSelectedLines()
	if start != 1 || end != 2 {
		t.Errorf("Upward selection should be 1-2, got %d-%d", start, end)
	}
}

func TestDiffPaneModel_SetGutter(t *testing.T) {
	model := NewDiffPaneModel(80, 20)
	content := "line 1\nline 2\nline 3"

	model = model.SetContent(content, "test.txt")

	chars := []rune{'1', '2', ' '}
	colors := []color.Color{
		teadiffview.CommitGroupColors[0],
		teadiffview.CommitGroupColors[1],
		lipgloss.Color(""),
	}

	model = model.SetGutter(chars, colors)

	if len(model.gutterChars) != 3 {
		t.Errorf("Expected 3 gutter chars, got %d", len(model.gutterChars))
	}

	if model.gutterChars[0] != '1' {
		t.Errorf("Expected gutter char '1', got '%c'", model.gutterChars[0])
	}

	if model.gutterChars[1] != '2' {
		t.Errorf("Expected gutter char '2', got '%c'", model.gutterChars[1])
	}
}

func TestDiffPaneModel_FocusBlur(t *testing.T) {
	model := NewDiffPaneModel(80, 20)

	if model.focused {
		t.Error("Model should start unfocused")
	}

	model = model.Focus()
	if !model.focused {
		t.Error("Model should be focused after Focus()")
	}

	model = model.Blur()
	if model.focused {
		t.Error("Model should be unfocused after Blur()")
	}
}

func TestDiffPaneModel_SetSize(t *testing.T) {
	model := NewDiffPaneModel(80, 20)

	model = model.SetSize(100, 30)

	if model.width != 100 {
		t.Errorf("Width should be 100, got %d", model.width)
	}

	if model.height != 30 {
		t.Errorf("Height should be 30, got %d", model.height)
	}

	if model.viewport.Width() != 100 {
		t.Errorf("Viewport width should be 100, got %d", model.viewport.Width())
	}

	if model.viewport.Height() != 30 {
		t.Errorf("Viewport height should be 30, got %d", model.viewport.Height())
	}
}
