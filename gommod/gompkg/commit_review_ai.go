package gompkg

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/askai"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
)

// GroupingRequest contains data to send for commit grouping suggestions
type GroupingRequest struct {
	Files         []GroupingFileInfo `json:"files"`
	ContextPrompt string             `json:"context_prompt,omitempty"`
}

// GroupingFileInfo represents file information sent for analysis
type GroupingFileInfo struct {
	Path        string `json:"path"`
	Status      string `json:"status"`
	DiffSummary string `json:"diff_summary"`
	BlockCount  int    `json:"block_count"` // Number of change blocks (additions/deletions)
}

// GroupingResponse is the expected response format for grouping
type GroupingResponse struct {
	Groups []SuggestedGroup `json:"groups"`
}

// SuggestedGroup represents a suggested commit group
type SuggestedGroup struct {
	Name  string   `json:"name"`
	Files []string `json:"files"`
}

// CommitRecommendation represents a suggestion for how to organize commits
type CommitRecommendation struct {
	IsOneCommit bool                   // True if recommending a single commit
	Groups      []RecommendedGroup     // Suggested commit groups
	TotalFiles  int                    // Number of files analyzed
	TotalLines  int                    // Number of changed lines analyzed
	FileBlocks  map[dt.RelFilepath]int // Map of file path to recommended group ID (1-based)
}

// RecommendedGroup represents a suggested commit group
type RecommendedGroup struct {
	ID        int              // 1-based group ID
	Name      string           // Commit message theme/title
	Files     []dt.RelFilepath // Files in this group
	FileCount int              // Number of files in this group
}

// RecommendationResponse is the JSON response format for commit recommendations
type RecommendationResponse struct {
	Recommendation string                    `json:"recommendation"` // "one" or "multiple"
	Groups         []RecommendationGroupJSON `json:"groups"`
}

// RecommendationGroupJSON is the JSON format for a recommended group
type RecommendationGroupJSON struct {
	Name  string   `json:"name"`  // Commit message theme
	Files []string `json:"files"` // File paths in this group
}

// BuildGroupingPrompt creates the prompt for commit grouping
func BuildGroupingPrompt(req GroupingRequest) (prompt string) {
	var sb strings.Builder

	sb.WriteString(`You are a commit organization assistant. Analyze the following file changes and suggest how to group them into logical commits.

Respond with valid JSON in this exact format:
{
  "groups": [
    {
      "name": "Short commit title",
      "files": ["path/to/file1.go", "path/to/file2.go"]
    }
  ]
}

Guidelines:
- Group related changes together (same feature, same bug fix, same refactor)
- Keep commits focused - one logical change per commit
- Order commits so dependencies come first
- Every file must appear in exactly one group

`)

	sb.WriteString("Files to analyze:\n\n")
	for _, f := range req.Files {
		sb.WriteString("- ")
		sb.WriteString(f.Path)
		sb.WriteString(" (")
		sb.WriteString(f.Status)
		sb.WriteString(", ")
		sb.WriteString(formatBlockCount(f.BlockCount))
		sb.WriteString(")\n")
		if f.DiffSummary != "" {
			sb.WriteString("  Change summary:\n")
			for _, line := range strings.Split(f.DiffSummary, "\n") {
				sb.WriteString("    ")
				sb.WriteString(line)
				sb.WriteString("\n")
			}
		}
	}

	if req.ContextPrompt != "" {
		sb.WriteString("\nAdditional context from user:\n")
		sb.WriteString(req.ContextPrompt)
		sb.WriteString("\n")
	}

	sb.WriteString("\nRespond with JSON only, no other text.")

	prompt = sb.String()
	return prompt
}

// RequestGrouping sends request and parses response into a CommitBatch
func RequestGrouping(
	ctx context.Context,
	provider askai.Provider,
	req GroupingRequest,
) (batch *CommitBatch, err error) {
	var prompt string
	var response string

	prompt = BuildGroupingPrompt(req)

	response, err = provider.Ask(ctx, prompt)
	if err != nil {
		err = NewErr(ErrRecommendationRequest, err)
		goto end
	}

	batch, err = ParseGroupingResponse(response, req.ContextPrompt)
	if err != nil {
		goto end
	}

end:
	return batch, err
}

// ParseGroupingResponse extracts JSON from response and converts to CommitBatch
func ParseGroupingResponse(response string, contextPrompt string) (batch *CommitBatch, err error) {
	var jsonStart int
	var jsonEnd int
	var jsonStr string
	var groupingResp GroupingResponse
	var source BatchSource
	var label string
	var i int
	var g SuggestedGroup

	jsonStart = strings.Index(response, "{")
	jsonEnd = strings.LastIndex(response, "}") + 1
	if jsonStart == -1 || jsonEnd <= jsonStart {
		err = NewErr(ErrNoJSON)
		goto end
	}

	jsonStr = response[jsonStart:jsonEnd]

	err = json.Unmarshal([]byte(jsonStr), &groupingResp)
	if err != nil {
		err = NewErr(ErrInvalidJSON, err)
		goto end
	}

	// Default to Claude as the source
	source = ClaudeSource

	label = generateBatchLabel(contextPrompt)

	batch = &CommitBatch{
		Source:        source,
		ContextPrompt: contextPrompt,
		Label:         label,
		CreatedAt:     time.Now(),
		Groups:        make([]*CommitGroup, len(groupingResp.Groups)),
	}

	for i, g = range groupingResp.Groups {
		candidates := NewMessageCandidateSet()
		// Use group name as initial message
		mc := NewMessageCandidate(g.Name, "", GeneratedMessageSource)
		candidates.Add(mc)
		batch.Groups[i] = &CommitGroup{
			ID:         i + 1,
			Name:       g.Name,
			Candidates: candidates,
		}
	}

end:
	return batch, err
}

// generateBatchLabel creates a human-readable label for a batch
func generateBatchLabel(contextPrompt string) (label string) {
	if contextPrompt == "" {
		label = "AI suggestion"
		goto end
	}

	if len(contextPrompt) > 30 {
		label = "AI: " + contextPrompt[:27] + "..."
		goto end
	}

	label = "AI: " + contextPrompt

end:
	return label
}

// SummarizeBlocks creates a summary of change blocks for context.
// Shows the count and type of changes (additions/deletions).
func SummarizeBlocks(blockInfo *FileBlockInfo) (summary string) {
	var addedCount int
	var deletedCount int
	var addedLines int
	var deletedLines int
	var parts []string
	var block *ChangeBlockInfo

	for _, block = range blockInfo.Blocks {
		switch block.Type {
		case gitutils.LinesAdded:
			addedCount++
			addedLines += block.ActualRange.Count
		case gitutils.LinesDeleted:
			deletedCount++
			deletedLines += block.CommitRange.Count
		}
	}

	parts = make([]string, 0, 2)
	if addedCount > 0 {
		parts = append(parts, "+"+strconv.Itoa(addedLines)+" lines in "+strconv.Itoa(addedCount)+" blocks")
	}
	if deletedCount > 0 {
		parts = append(parts, "-"+strconv.Itoa(deletedLines)+" lines in "+strconv.Itoa(deletedCount)+" blocks")
	}

	summary = strings.Join(parts, ", ")

	return summary
}

// formatBlockCount formats block count for display
func formatBlockCount(count int) (formatted string) {
	if count == 1 {
		formatted = "1 change block"
		goto end
	}

	formatted = strconv.Itoa(count) + " change blocks"

end:
	return formatted
}

// BuildGroupingRequest creates a grouping request from file block data
func BuildGroupingRequest(fileBlocks map[dt.RelFilepath]*FileBlockInfo, contextPrompt string) (req GroupingRequest) {
	var files []GroupingFileInfo
	var path dt.RelFilepath
	var blockInfo *FileBlockInfo
	var summary string

	files = make([]GroupingFileInfo, 0, len(fileBlocks))

	for path, blockInfo = range fileBlocks {
		summary = SummarizeBlocks(blockInfo)

		files = append(files, GroupingFileInfo{
			Path:        string(path),
			Status:      "modified",
			BlockCount:  len(blockInfo.Blocks),
			DiffSummary: summary,
		})
	}

	req = GroupingRequest{
		Files:         files,
		ContextPrompt: contextPrompt,
	}

	return req
}

// BuildCommitRecommendationPrompt creates the prompt for commit recommendations
func BuildCommitRecommendationPrompt(fileBlocks map[dt.RelFilepath]*FileBlockInfo) (prompt string, totalFiles int, totalLines int) {
	var sb strings.Builder
	var path dt.RelFilepath
	var blockInfo *FileBlockInfo
	var summary string

	totalFiles = len(fileBlocks)

	sb.WriteString(`You are a commit organization assistant. Analyze the following file changes and determine whether they should be committed as ONE commit or MULTIPLE commits.

Respond with valid JSON in this exact format:
{
  "recommendation": "one" | "multiple",
  "groups": [
    {
      "name": "Short commit title (imperative mood, e.g., 'Add feature' not 'Added feature')",
      "files": ["path/to/file1.go", "path/to/file2.go"]
    }
  ]
}

Guidelines for ONE commit:
- All changes relate to a single feature, bug fix, or refactor
- Changes are tightly coupled and would be confusing to separate
- Changes form a logical, atomic unit of work

Guidelines for MULTIPLE commits:
- Changes span unrelated features or fixes
- Changes can be logically separated without breaking anything
- Separating would make the commit history clearer
- Order commits so dependencies come first

Important:
- Every file must appear in exactly one group
- Maximum 8 groups allowed - consolidate if you have more
- Group names should be concise commit message titles (under 72 chars)
- Use imperative mood in group names ("Add X" not "Added X")

`)

	sb.WriteString("Files to analyze:\n\n")
	for path, blockInfo = range fileBlocks {
		summary = SummarizeBlocks(blockInfo)
		// Count lines
		for _, block := range blockInfo.Blocks {
			totalLines += block.LineCount()
		}

		sb.WriteString("- ")
		sb.WriteString(string(path))
		sb.WriteString(" (")
		sb.WriteString(formatBlockCount(len(blockInfo.Blocks)))
		sb.WriteString(")\n")
		if summary != "" {
			sb.WriteString("  Changes: ")
			sb.WriteString(summary)
			sb.WriteString("\n")
		}
	}

	sb.WriteString("\nRespond with JSON only, no other text.")

	prompt = sb.String()
	return prompt, totalFiles, totalLines
}

// RequestCommitRecommendation sends request and parses response into CommitRecommendation
func RequestCommitRecommendation(
	ctx context.Context,
	provider askai.Provider,
	fileBlocks map[dt.RelFilepath]*FileBlockInfo,
) (rec *CommitRecommendation, err error) {
	var prompt string
	var response string
	var totalFiles int
	var totalLines int

	prompt, totalFiles, totalLines = BuildCommitRecommendationPrompt(fileBlocks)

	response, err = provider.Ask(ctx, prompt)
	if err != nil {
		err = NewErr(ErrRecommendationRequest, err)
		goto end
	}

	rec, err = ParseRecommendationResponse(response, fileBlocks, totalFiles, totalLines)
	if err != nil {
		goto end
	}

end:
	return rec, err
}

// ParseRecommendationResponse extracts JSON from response and converts to CommitRecommendation
func ParseRecommendationResponse(
	response string,
	fileBlocks map[dt.RelFilepath]*FileBlockInfo,
	totalFiles int,
	totalLines int,
) (rec *CommitRecommendation, err error) {
	var jsonStart int
	var jsonEnd int
	var jsonStr string
	var recResp RecommendationResponse
	var groups []RecommendedGroup
	var fileBlocksMap map[dt.RelFilepath]int
	var i int
	var g RecommendationGroupJSON
	var filePath string

	jsonStart = strings.Index(response, "{")
	jsonEnd = strings.LastIndex(response, "}") + 1
	if jsonStart == -1 || jsonEnd <= jsonStart {
		err = NewErr(ErrNoJSON)
		goto end
	}

	jsonStr = response[jsonStart:jsonEnd]

	err = json.Unmarshal([]byte(jsonStr), &recResp)
	if err != nil {
		err = NewErr(ErrInvalidJSON, err)
		goto end
	}

	// Convert to CommitRecommendation
	groups = make([]RecommendedGroup, len(recResp.Groups))
	fileBlocksMap = make(map[dt.RelFilepath]int)

	for i, g = range recResp.Groups {
		groupFiles := make([]dt.RelFilepath, 0, len(g.Files))
		for _, filePath = range g.Files {
			relPath := dt.RelFilepath(filePath)
			groupFiles = append(groupFiles, relPath)
			fileBlocksMap[relPath] = i + 1 // 1-based group ID
		}
		groups[i] = RecommendedGroup{
			ID:        i + 1,
			Name:      g.Name,
			Files:     groupFiles,
			FileCount: len(groupFiles),
		}
	}

	rec = &CommitRecommendation{
		IsOneCommit: recResp.Recommendation == "one" || len(recResp.Groups) == 1,
		Groups:      groups,
		TotalFiles:  totalFiles,
		TotalLines:  totalLines,
		FileBlocks:  fileBlocksMap,
	}

end:
	return rec, err
}

// RecommendationToBatch converts a CommitRecommendation to a CommitBatch for archiving.
// This allows recommendations to be archived using the same mechanism as user-created batches.
// The RecommendationMeta is populated to preserve the AI's analysis for later viewing.
// batchID is the unique batch identifier, recNumber is the sequential recommendation number (1, 2, 3...).
func RecommendationToBatch(rec *CommitRecommendation, batchID int, recNumber int) *CommitBatch {
	var groups []*CommitGroup
	var fileAssignments []*FileAssignment
	var i int
	var g RecommendedGroup
	var label string

	if rec == nil {
		return nil
	}

	// Build flat file assignments and groups separately.
	// Each file's block LineGroupIDs will assign it to its group when blocks are loaded.
	fileAssignments = make([]*FileAssignment, 0)
	groups = make([]*CommitGroup, len(rec.Groups))
	for i, g = range rec.Groups {
		// Create file assignments at batch level (not nested in group)
		for _, filePath := range g.Files {
			fileAssignments = append(fileAssignments, &FileAssignment{
				FilePath: filePath,
				Blocks:   make([]*BlockAssignment, 0),
			})
		}

		candidates := NewMessageCandidateSet()
		// Use group name as initial AI-generated message
		mc := NewMessageCandidate(g.Name, "", GeneratedMessageSource)
		candidates.Add(mc)
		groups[i] = &CommitGroup{
			ID:         g.ID,
			Name:       g.Name,
			Candidates: candidates,
		}
	}

	// Store a simple label - display formatting is handled by BatchListItem.Label()
	label = fmt.Sprintf("Recommendation #%d", recNumber)

	return &CommitBatch{
		ID:              batchID,
		Source:          ClaudeSource,
		ContextPrompt:   "",
		Label:           label,
		Groups:          groups,
		FileAssignments: fileAssignments,
		CreatedAt:       time.Now(),
		RecommendationMeta: &RecommendationMeta{
			RecommendationNumber: recNumber,
			IsOneCommit:          rec.IsOneCommit,
			TotalFiles:           rec.TotalFiles,
			TotalLines:           rec.TotalLines,
		},
	}
}
