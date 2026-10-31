package gomtui_test

import (
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teadiff"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func TestHighlightCode(t *testing.T) {
	code := `package main

func main() {
	println("hello")
}`

	result, err := gomtui.HighlightCode(code, "go")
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
		got := gomtui.DetectChromaLexerName(tt.filename)
		if got != tt.want {
			t.Errorf("gomtui.DetectChromaLexerName(%q) = %q, want %q", tt.filename, got, tt.want)
		}
	}
}

func TestHighlightLines(t *testing.T) {
	code := "line 1\nline 2\nline 3"

	lines, err := gomtui.HighlightLines(code, "text")
	if err != nil {
		t.Fatalf("gomtui.HighlightLines failed: %v", err)
	}

	if len(lines) != 3 {
		t.Errorf("Expected 3 lines, got %d", len(lines))
	}
}

func TestDiffPaneModel_CursorMovement(t *testing.T) {
	model := gomtui.NewDiffPaneModel(80, 20)
	content := "line 1\nline 2\nline 3\nline 4\nline 5"

	model = model.SetContent(content, "test.txt")

	if model.GetCursorLine() != 0 {
		t.Errorf("Initial cursor should be at 0, got %d", model.GetCursorLine())
	}

	model = model.MoveCursorDown()
	if model.GetCursorLine() != 1 {
		t.Errorf("Cursor should be at 1 after MoveCursorDown, got %d", model.GetCursorLine())
	}

	model = model.MoveCursorDown()
	model = model.MoveCursorDown()
	if model.GetCursorLine() != 3 {
		t.Errorf("Cursor should be at 3, got %d", model.GetCursorLine())
	}

	model = model.MoveCursorUp()
	if model.GetCursorLine() != 2 {
		t.Errorf("Cursor should be at 2 after MoveCursorUp, got %d", model.GetCursorLine())
	}

	model.SetCursorLine(0)
	model = model.MoveCursorUp()
	if model.GetCursorLine() != 0 {
		t.Error("Cursor should not move above 0")
	}

	model.SetCursorLine(4)
	model = model.MoveCursorDown()
	if model.GetCursorLine() != 4 {
		t.Error("Cursor should not move beyond last line")
	}
}

func TestDiffPaneModel_Selection(t *testing.T) {
	model := gomtui.NewDiffPaneModel(80, 20)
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

	model.SetCursorLine(2)
	model = model.ExtendSelectionUp()
	start, end = model.GetSelectedLines()
	if start != 1 || end != 2 {
		t.Errorf("Upward selection should be 1-2, got %d-%d", start, end)
	}
}

func TestDiffPaneModel_SetGutter(t *testing.T) {
	model := gomtui.NewDiffPaneModel(80, 20)
	content := "line 1\nline 2\nline 3"

	model = model.SetContent(content, "test.txt")

	chars := []rune{'1', '2', ' '}
	colors := []color.Color{
		teadiff.CommitGroupColors[0],
		teadiff.CommitGroupColors[1],
		lipgloss.Color(""),
	}

	model = model.SetGutter(chars, colors)

	gutterChars := model.GetGutterChars()
	if len(gutterChars) != 3 {
		t.Errorf("Expected 3 gutter chars, got %d", len(gutterChars))
	}

	if gutterChars[0] != '1' {
		t.Errorf("Expected gutter char '1', got '%c'", gutterChars[0])
	}

	if gutterChars[1] != '2' {
		t.Errorf("Expected gutter char '2', got '%c'", gutterChars[1])
	}
}

func TestDiffPaneModel_FocusBlur(t *testing.T) {
	model := gomtui.NewDiffPaneModel(80, 20)

	if model.IsFocused() {
		t.Error("Model should start unfocused")
	}

	model = model.Focus()
	if !model.IsFocused() {
		t.Error("Model should be focused after Focus()")
	}

	model = model.Blur()
	if model.IsFocused() {
		t.Error("Model should be unfocused after Blur()")
	}
}

func TestDiffPaneModel_SetSize(t *testing.T) {
	model := gomtui.NewDiffPaneModel(80, 20)

	model = model.SetSize(100, 30)

	if model.GetWidth() != 100 {
		t.Errorf("Width should be 100, got %d", model.GetWidth())
	}

	if model.GetHeight() != 30 {
		t.Errorf("Height should be 30, got %d", model.GetHeight())
	}

	if model.ViewportWidth() != 100 {
		t.Errorf("Viewport width should be 100, got %d", model.ViewportWidth())
	}

	if model.ViewportHeight() != 30 {
		t.Errorf("Viewport height should be 30, got %d", model.ViewportHeight())
	}
}

func TestDiffPaneModel_ViewOutput(t *testing.T) {
	model := gomtui.NewDiffPaneModel(80, 20)
	content := "line 1\nline 2\nline 3\nline 4\nline 5"

	model = model.SetContent(content, "test.txt")
	output := ansi.Strip(model.View().Content)

	if !strings.Contains(output, "line 1") {
		t.Error("View output should contain 'line 1'")
	}
	if !strings.Contains(output, "line 5") {
		t.Error("View output should contain 'line 5'")
	}
}

func TestDiffPaneModel_ViewAfterResize(t *testing.T) {
	model := gomtui.NewDiffPaneModel(80, 20)
	content := "line 1\nline 2\nline 3"

	model = model.SetContent(content, "test.txt")
	model = model.SetSize(40, 10)

	output := ansi.Strip(model.View().Content)
	lines := strings.Split(output, "\n")

	if len(lines) > 10 {
		t.Errorf("View output should have at most 10 lines after resize, got %d", len(lines))
	}
	if !strings.Contains(output, "line 1") {
		t.Error("View output should still contain 'line 1' after resize")
	}
}

func TestDiffPaneModel_ViewWithGutter(t *testing.T) {
	model := gomtui.NewDiffPaneModel(80, 20)
	content := "line 1\nline 2\nline 3"

	model = model.SetContent(content, "test.txt")

	chars := []rune{'1', '2', ' '}
	colors := []color.Color{
		teadiff.CommitGroupColors[0],
		teadiff.CommitGroupColors[1],
		lipgloss.Color(""),
	}

	model = model.SetGutter(chars, colors)
	output := ansi.Strip(model.View().Content)

	if !strings.Contains(output, "1") {
		t.Error("View output should contain gutter char '1'")
	}
	if !strings.Contains(output, "2") {
		t.Error("View output should contain gutter char '2'")
	}
}
