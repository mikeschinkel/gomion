package gompkg_test

import (
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

func TestBuildGroupingPrompt(t *testing.T) {
	req := gompkg.GroupingRequest{
		Files: []gompkg.GroupingFileInfo{
			{
				Path:        "foo/bar.go",
				Status:      "modified",
				BlockCount:  2,
				DiffSummary: "+5 lines in 1 blocks, -3 lines in 1 blocks",
			},
			{
				Path:       "baz/qux.go",
				Status:     "modified",
				BlockCount: 1,
			},
		},
		ContextPrompt: "",
	}

	prompt := gompkg.BuildGroupingPrompt(req)

	if !strings.Contains(prompt, "foo/bar.go") {
		t.Error("Prompt should contain file path")
	}

	if !strings.Contains(prompt, "2 change blocks") {
		t.Error("Prompt should contain block count")
	}

	if !strings.Contains(prompt, "+5 lines") {
		t.Error("Prompt should contain diff summary")
	}

	if !strings.Contains(prompt, "Respond with valid JSON") {
		t.Error("Prompt should contain JSON instruction")
	}
}

func TestBuildGroupingPromptWithContext(t *testing.T) {
	req := gompkg.GroupingRequest{
		Files: []gompkg.GroupingFileInfo{
			{
				Path:       "foo/bar.go",
				Status:     "modified",
				BlockCount: 1,
			},
		},
		ContextPrompt: "Group by feature area",
	}

	prompt := gompkg.BuildGroupingPrompt(req)

	if !strings.Contains(prompt, "Additional context from user:") {
		t.Error("Prompt should include context header")
	}

	if !strings.Contains(prompt, "Group by feature area") {
		t.Error("Prompt should include user context")
	}
}

func TestParseGroupingResponse_Valid(t *testing.T) {
	response := `Here's my suggestion:
{
  "groups": [
    {
      "name": "Add feature X",
      "rationale": "These files implement feature X",
      "files": ["foo/bar.go", "foo/baz.go"]
    },
    {
      "name": "Fix bug Y",
      "rationale": "Bug fix for issue Y",
      "files": ["qux/file.go"]
    }
  ]
}
That's my analysis.`

	take, err := gompkg.ParseGroupingResponse(response, "")
	if err != nil {
		t.Fatalf("ParseGroupingResponse failed: %v", err)
	}

	if take == nil {
		t.Fatal("Expected take, got nil")
	}

	if take.Source != gompkg.ClaudeSource {
		t.Errorf("Source = %v, want ClaudeSource", take.Source)
	}

	if take.Label != "AI suggestion" {
		t.Errorf("Label = %q, want %q", take.Label, "AI suggestion")
	}

	if len(take.Groups) != 2 {
		t.Fatalf("Groups count = %d, want 2", len(take.Groups))
	}

	if take.Groups[0].Name != "Add feature X" {
		t.Errorf("Group[0].Name = %q, want %q", take.Groups[0].Name, "Add feature X")
	}

	if take.Groups[0].ID != 1 {
		t.Errorf("Group[0].ID = %d, want 1", take.Groups[0].ID)
	}

	expectedMsg := "Add feature X"
	if take.Groups[0].ActiveMessage() != expectedMsg {
		t.Errorf("Group[0].ActiveMessage() = %q, want %q", take.Groups[0].ActiveMessage(), expectedMsg)
	}
}

func TestParseGroupingResponse_WithContext(t *testing.T) {
	response := `{
  "groups": [
    {
      "name": "Test commit",
      "rationale": "Test rationale",
      "files": ["test.go"]
    }
  ]
}`

	contextPrompt := "Group by module"

	take, err := gompkg.ParseGroupingResponse(response, contextPrompt)
	if err != nil {
		t.Fatalf("ParseGroupingResponse failed: %v", err)
	}

	if take.Source != gompkg.ClaudeSource {
		t.Errorf("Source = %v, want ClaudeSource", take.Source)
	}

	if take.ContextPrompt != contextPrompt {
		t.Errorf("ContextPrompt = %q, want %q", take.ContextPrompt, contextPrompt)
	}

	if take.Label != "AI: Group by module" {
		t.Errorf("Label = %q, want %q", take.Label, "AI: Group by module")
	}
}

func TestParseGroupingResponse_NoJSON(t *testing.T) {
	response := "I cannot provide a suggestion without more context."

	_, err := gompkg.ParseGroupingResponse(response, "")
	if err == nil {
		t.Fatal("Expected error for response without JSON")
	}

	if !strings.Contains(err.Error(), "no JSON") {
		t.Errorf("Error should mention missing JSON, got: %v", err)
	}
}

func TestParseGroupingResponse_InvalidJSON(t *testing.T) {
	response := `{
  "groups": [
    {
      "name": "Test",
      "rationale": "Test",
      "files": ["test.go"
    }
  ]
}`

	_, err := gompkg.ParseGroupingResponse(response, "")
	if err == nil {
		t.Fatal("Expected error for invalid JSON")
	}

	if !strings.Contains(err.Error(), "invalid JSON") {
		t.Errorf("Error should mention invalid JSON, got: %v", err)
	}
}

func TestParseGroupingResponse_Label(t *testing.T) {
	tests := []struct {
		name          string
		contextPrompt string
		expectedLabel string
	}{
		{
			name:          "empty context",
			contextPrompt: "",
			expectedLabel: "AI suggestion",
		},
		{
			name:          "short context",
			contextPrompt: "Group by feature",
			expectedLabel: "AI: Group by feature",
		},
		{
			name:          "long context",
			contextPrompt: "Group by feature area and separate infrastructure changes",
			expectedLabel: "AI: Group by feature area and s...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			take, err := gompkg.ParseGroupingResponse(`{"groups": []}`, tt.contextPrompt)
			if err != nil {
				t.Fatalf("ParseGroupingResponse failed: %v", err)
			}
			if take.Label != tt.expectedLabel {
				t.Errorf("ParseGroupingResponse(_, %q).Label = %q, want %q",
					tt.contextPrompt, take.Label, tt.expectedLabel)
			}
		})
	}
}

func TestBuildGroupingPrompt_BlockCount(t *testing.T) {
	tests := []struct {
		count    int
		expected string
	}{
		{0, "0 change blocks"},
		{1, "1 change block"},
		{2, "2 change blocks"},
		{10, "10 change blocks"},
		{42, "42 change blocks"},
	}

	for _, tt := range tests {
		prompt := gompkg.BuildGroupingPrompt(gompkg.GroupingRequest{
			Files: []gompkg.GroupingFileInfo{
				{Path: "foo.go", Status: "modified", BlockCount: tt.count},
			},
		})
		want := "- foo.go (modified, " + tt.expected + ")\n"
		if !strings.Contains(prompt, want) {
			t.Errorf("BuildGroupingPrompt with BlockCount %d: prompt lacks %q", tt.count, want)
		}
	}
}

func TestSummarizeBlocks(t *testing.T) {
	blockInfo := &gompkg.FileBlockInfo{
		FilePath: dt.RelFilepath("test.go"),
		Blocks: []*gompkg.ChangeBlockInfo{
			{
				Index:       1,
				Type:        gitutils.LinesAdded,
				ActualRange: gitutils.LineRange{Start: 10, Count: 5},
			},
			{
				Index:       2,
				Type:        gitutils.LinesDeleted,
				CommitRange: gitutils.LineRange{Start: 20, Count: 3},
			},
			{
				Index:       3,
				Type:        gitutils.LinesAdded,
				ActualRange: gitutils.LineRange{Start: 25, Count: 2},
			},
		},
	}

	summary := gompkg.SummarizeBlocks(blockInfo)

	if !strings.Contains(summary, "+7 lines") {
		t.Errorf("Summary should contain added lines count, got: %q", summary)
	}

	if !strings.Contains(summary, "2 blocks") {
		t.Errorf("Summary should contain added blocks count, got: %q", summary)
	}

	if !strings.Contains(summary, "-3 lines") {
		t.Errorf("Summary should contain deleted lines count, got: %q", summary)
	}

	if !strings.Contains(summary, "1 blocks") {
		t.Errorf("Summary should contain deleted blocks count, got: %q", summary)
	}
}

func TestSummarizeBlocks_OnlyAdditions(t *testing.T) {
	blockInfo := &gompkg.FileBlockInfo{
		FilePath: dt.RelFilepath("test.go"),
		Blocks: []*gompkg.ChangeBlockInfo{
			{
				Index:       1,
				Type:        gitutils.LinesAdded,
				ActualRange: gitutils.LineRange{Start: 10, Count: 5},
			},
		},
	}

	summary := gompkg.SummarizeBlocks(blockInfo)

	if summary != "+5 lines in 1 blocks" {
		t.Errorf("Summary = %q, want %q", summary, "+5 lines in 1 blocks")
	}
}

func TestBuildGroupingRequest(t *testing.T) {
	fileBlocks := map[dt.RelFilepath]*gompkg.FileBlockInfo{
		"foo/bar.go": {
			FilePath: dt.RelFilepath("foo/bar.go"),
			Blocks: []*gompkg.ChangeBlockInfo{
				{
					Index:       1,
					Type:        gitutils.LinesAdded,
					ActualRange: gitutils.LineRange{Start: 10, Count: 3},
				},
				{
					Index:       2,
					Type:        gitutils.LinesDeleted,
					CommitRange: gitutils.LineRange{Start: 20, Count: 2},
				},
			},
		},
		"baz/qux.go": {
			FilePath: dt.RelFilepath("baz/qux.go"),
			Blocks: []*gompkg.ChangeBlockInfo{
				{
					Index:       1,
					Type:        gitutils.LinesAdded,
					ActualRange: gitutils.LineRange{Start: 5, Count: 1},
				},
			},
		},
	}

	contextPrompt := "Test context"
	req := gompkg.BuildGroupingRequest(fileBlocks, contextPrompt)

	if req.ContextPrompt != contextPrompt {
		t.Errorf("ContextPrompt = %q, want %q", req.ContextPrompt, contextPrompt)
	}

	if len(req.Files) != 2 {
		t.Fatalf("Files count = %d, want 2", len(req.Files))
	}

	foundBar := false
	foundQux := false
	for _, f := range req.Files {
		if f.Path == "foo/bar.go" {
			foundBar = true
			if f.BlockCount != 2 {
				t.Errorf("foo/bar.go BlockCount = %d, want 2", f.BlockCount)
			}
			if f.Status != "modified" {
				t.Errorf("foo/bar.go Status = %q, want %q", f.Status, "modified")
			}
		}
		if f.Path == "baz/qux.go" {
			foundQux = true
			if f.BlockCount != 1 {
				t.Errorf("baz/qux.go BlockCount = %d, want 1", f.BlockCount)
			}
		}
	}

	if !foundBar {
		t.Error("Missing foo/bar.go in request")
	}
	if !foundQux {
		t.Error("Missing baz/qux.go in request")
	}
}
