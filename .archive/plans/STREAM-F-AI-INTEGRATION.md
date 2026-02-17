# Stream F: AI Integration

**Status**: Depends on Stream A (Data Model)
**Dependencies**: Stream A must complete first (needs `Take`, `CommitGroup` types)

## Overview

Create AI integration to analyze file changes and suggest how to group them into commits. Users can request AI suggestions and optionally provide context to guide the AI.

---

## Context

This is part of a larger CommitReviewModel UI. See `COMMIT_REVIEW_PLAN.md` for full context.

Key concepts:
- User can have multiple "takes" (grouping approaches)
- AI generates a take with suggested commit groups
- User can ask AI with additional context: "try again but consider X"
- AI responses are JSON structured for reliable parsing

---

## 1. AI Request/Response Types

**File**: `gommod/gompkg/commit_review_ai.go`

### Request Structure

```go
// AIGroupingRequest contains data to send to AI
type AIGroupingRequest struct {
    Files         []AIFileInfo `json:"files"`
    ContextPrompt string       `json:"context_prompt,omitempty"`
}

type AIFileInfo struct {
    Path        string `json:"path"`
    Status      string `json:"status"`       // "added", "modified", "deleted"
    DiffSummary string `json:"diff_summary"` // Truncated diff or summary
    HunkCount   int    `json:"hunk_count"`
}
```

### Response Structure

```go
// AIGroupingResponse is the expected AI response format
type AIGroupingResponse struct {
    Groups []AIGroup `json:"groups"`
}

type AIGroup struct {
    Name      string   `json:"name"`
    Rationale string   `json:"rationale"`
    Files     []string `json:"files"`
    // Future: could add hunk-level assignments
}
```

---

## 2. Prompt Building

**File**: `gommod/gompkg/commit_review_ai.go`

```go
func BuildGroupingPrompt(req AIGroupingRequest) string {
    // System instructions
    prompt := `You are a commit organization assistant. Analyze the following file changes and suggest how to group them into logical commits.

Respond with valid JSON in this exact format:
{
  "groups": [
    {
      "name": "Short commit title",
      "rationale": "Why these files belong together",
      "files": ["path/to/file1.go", "path/to/file2.go"]
    }
  ]
}

Guidelines:
- Group related changes together (same feature, same bug fix, same refactor)
- Keep commits focused - one logical change per commit
- Order commits so dependencies come first
- Every file must appear in exactly one group

`

    // Add file list
    prompt += "Files to analyze:\n\n"
    for _, f := range req.Files {
        prompt += fmt.Sprintf("- %s (%s, %d hunks)\n", f.Path, f.Status, f.HunkCount)
        if f.DiffSummary != "" {
            prompt += fmt.Sprintf("  Diff summary: %s\n", f.DiffSummary)
        }
    }

    // Add user context if provided
    if req.ContextPrompt != "" {
        prompt += fmt.Sprintf("\nAdditional context from user:\n%s\n", req.ContextPrompt)
    }

    prompt += "\nRespond with JSON only, no other text."

    return prompt
}
```

---

## 3. AI Invocation

**File**: `gommod/gompkg/commit_review_ai.go`

```go
// RequestAIGrouping sends request to AI and parses response
func RequestAIGrouping(
    ctx context.Context,
    provider askai.Provider,
    req AIGroupingRequest,
) (*Take, error) {
    prompt := BuildGroupingPrompt(req)

    response, err := provider.Ask(ctx, prompt)
    if err != nil {
        return nil, err
    }

    return ParseAIResponse(response, req.ContextPrompt)
}

// ParseAIResponse extracts JSON from AI response and converts to Take
func ParseAIResponse(response string, contextPrompt string) (*Take, error) {
    // Extract JSON (AI might include extra text)
    jsonStart := strings.Index(response, "{")
    jsonEnd := strings.LastIndex(response, "}") + 1
    if jsonStart == -1 || jsonEnd <= jsonStart {
        return nil, errors.New("no JSON found in AI response")
    }
    jsonStr := response[jsonStart:jsonEnd]

    var aiResp AIGroupingResponse
    if err := json.Unmarshal([]byte(jsonStr), &aiResp); err != nil {
        return nil, fmt.Errorf("failed to parse AI response: %w", err)
    }

    // Convert to Take
    take := &Take{
        Source:        TakeSourceAI,
        ContextPrompt: contextPrompt,
        Label:         generateTakeLabel(contextPrompt),
        CreatedAt:     time.Now(),
        Groups:        make([]*CommitGroup, len(aiResp.Groups)),
    }

    for i, g := range aiResp.Groups {
        take.Groups[i] = &CommitGroup{
            ID:      i + 1,
            Name:    g.Name,
            Message: g.Name + "\n\n" + g.Rationale,
            // Assignments will be populated by caller based on Files
        }
    }

    return take, nil
}

func generateTakeLabel(contextPrompt string) string {
    if contextPrompt == "" {
        return "AI suggestion"
    }
    // Truncate context for label
    if len(contextPrompt) > 30 {
        return "AI: " + contextPrompt[:27] + "..."
    }
    return "AI: " + contextPrompt
}
```

---

## 4. Async Command Pattern

For use in BubbleTea:

**File**: `gommod/gomtui/commit_review_messages.go`

```go
// Messages for AI interaction
type requestAIGroupingMsg struct {
    contextPrompt string
}

type aiGroupingCompleteMsg struct {
    take *gompkg.Take
}

type aiGroupingErrorMsg struct {
    err error
}

type aiGroupingProgressMsg struct {
    status string
}
```

**In CommitReviewModel:**

```go
func (m CommitReviewModel) requestAIGrouping(contextPrompt string) tea.Cmd {
    return func() tea.Msg {
        // Build request from current files
        req := m.buildAIRequest(contextPrompt)

        // Get provider (from config or default)
        provider := askai.NewClaudeCLIProvider()

        // Make request
        take, err := gompkg.RequestAIGrouping(m.context, provider, req)
        if err != nil {
            return aiGroupingErrorMsg{err: err}
        }

        return aiGroupingCompleteMsg{take: take}
    }
}

func (m CommitReviewModel) buildAIRequest(contextPrompt string) gompkg.AIGroupingRequest {
    var files []gompkg.AIFileInfo
    for path, hunkInfo := range m.fileHunks {
        files = append(files, gompkg.AIFileInfo{
            Path:      string(path),
            Status:    "modified", // TODO: get from git status
            HunkCount: len(hunkInfo.Hunks),
            // DiffSummary: first N lines of diff
        })
    }
    return gompkg.AIGroupingRequest{
        Files:         files,
        ContextPrompt: contextPrompt,
    }
}
```

---

## 5. Context Prompt Modal (Optional)

If user presses 'A' with Shift, show a modal for entering context.

**File**: `gommod/gomtui/context_prompt_modal.go`

```go
type ContextPromptModal struct {
    textInput textinput.Model
    visible   bool
}

func NewContextPromptModal() ContextPromptModal
func (m ContextPromptModal) Update(msg tea.Msg) (ContextPromptModal, tea.Cmd)
func (m ContextPromptModal) View() string
func (m ContextPromptModal) Show() ContextPromptModal
func (m ContextPromptModal) Hide() ContextPromptModal
func (m ContextPromptModal) Value() string
```

---

## Files to Create

| File | Purpose |
|------|---------|
| `gommod/gompkg/commit_review_ai.go` | AI request/response, prompt building |
| `gommod/gomtui/commit_review_messages.go` | BubbleTea messages |
| `gommod/gomtui/context_prompt_modal.go` | Optional context input modal |

---

## Verification

1. Unit test: Build prompt from sample files, verify format
2. Unit test: Parse sample AI response, verify Take structure
3. Integration test: Mock provider, verify end-to-end flow
4. Manual test: Press 'A', wait for response, verify take appears

---

## Notes for Implementation

- Use existing `askai.Provider` interface
- Default to `ClaudeCLIProvider` (uses `claude` CLI)
- Consider rate limiting / cooldown between requests
- Show loading indicator while AI is processing
- Handle timeout gracefully
- Consider caching AI responses (already have checksum infrastructure)
- Diff summary should be truncated to avoid token limits
