package gomcfg_test

import (
	"encoding/json"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

func TestNewCommitReviewDataV1(t *testing.T) {
	review := gomcfg.NewCommitReviewDataV1()

	if review.ActiveBatchID != 0 {
		t.Errorf("ActiveBatchID = %d, want 0", review.ActiveBatchID)
	}
	if review.Batches == nil {
		t.Error("Batches should be initialized (not nil)")
	}
	if len(review.Batches) != 0 {
		t.Errorf("Batches should be empty, got %d items", len(review.Batches))
	}
}

func TestCommitReviewDataV1_JSONRoundTrip(t *testing.T) {
	// Create a complete review with all fields populated
	original := gomcfg.CommitReviewDataV1{
		Batches: []gomcfg.BatchV1{
			{
				ID:            1,
				Source:        "user",
				Label:         "My approach",
				ContextPrompt: "",
				CommitGroups: []gomcfg.GroupV1{
					{
						ID:   1,
						Name: "Add feature",
						Files: []gomcfg.FileAssignmentV1{
							{
								File:     "gommod/foo.go",
								Checksum: "abc123def456",
								Blocks: []gomcfg.BlockAssignmentV1{
									{
										Index:    1,
										Type:     "added",
										Checksum: "def456abc123",
										GroupID:  1,
									},
								},
							},
						},
					},
				},
				CreatedAt: "2025-01-31T10:00:00Z",
			},
			{
				ID:            2,
				Source:        "claude",
				Label:         "AI with context",
				ContextPrompt: "Group by feature area",
				CommitGroups: []gomcfg.GroupV1{
					{
						ID:    1,
						Name:  "Refactor utils",
						Files: []gomcfg.FileAssignmentV1{},
					},
				},
				CreatedAt: "2025-01-31T11:00:00Z",
			},
		},
		ActiveBatchID: 1,
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(original, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}

	// Unmarshal back
	var loaded gomcfg.CommitReviewDataV1
	err = json.Unmarshal(data, &loaded)
	if err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	// Compare
	if loaded.ActiveBatchID != original.ActiveBatchID {
		t.Errorf("ActiveBatchID = %d, want %d", loaded.ActiveBatchID, original.ActiveBatchID)
	}
	if len(loaded.Batches) != len(original.Batches) {
		t.Fatalf("Batches length = %d, want %d", len(loaded.Batches), len(original.Batches))
	}

	// Check first alternative
	if loaded.Batches[0].ID != original.Batches[0].ID {
		t.Errorf("Batch[0].ID = %d, want %d", loaded.Batches[0].ID, original.Batches[0].ID)
	}
	if loaded.Batches[0].Source != original.Batches[0].Source {
		t.Errorf("Batch[0].Source = %q, want %q", loaded.Batches[0].Source, original.Batches[0].Source)
	}
	if loaded.Batches[0].Label != original.Batches[0].Label {
		t.Errorf("Batch[0].Label = %q, want %q", loaded.Batches[0].Label, original.Batches[0].Label)
	}

	// Check commit groups
	if len(loaded.Batches[0].CommitGroups) != len(original.Batches[0].CommitGroups) {
		t.Fatalf("Batch[0].CommitGroups length = %d, want %d",
			len(loaded.Batches[0].CommitGroups), len(original.Batches[0].CommitGroups))
	}

	// Check files
	if len(loaded.Batches[0].CommitGroups[0].Files) != len(original.Batches[0].CommitGroups[0].Files) {
		t.Fatalf("Batch[0].CommitGroups[0].Files length = %d, want %d",
			len(loaded.Batches[0].CommitGroups[0].Files), len(original.Batches[0].CommitGroups[0].Files))
	}

	// Check blocks
	if len(loaded.Batches[0].CommitGroups[0].Files[0].Blocks) != len(original.Batches[0].CommitGroups[0].Files[0].Blocks) {
		t.Fatalf("Blocks length = %d, want %d",
			len(loaded.Batches[0].CommitGroups[0].Files[0].Blocks),
			len(original.Batches[0].CommitGroups[0].Files[0].Blocks))
	}

	block := loaded.Batches[0].CommitGroups[0].Files[0].Blocks[0]
	origBlock := original.Batches[0].CommitGroups[0].Files[0].Blocks[0]
	if block.Index != origBlock.Index {
		t.Errorf("Block.Index = %d, want %d", block.Index, origBlock.Index)
	}
	if block.Type != origBlock.Type {
		t.Errorf("Block.Type = %q, want %q", block.Type, origBlock.Type)
	}
	if block.Checksum != origBlock.Checksum {
		t.Errorf("Block.Checksum = %q, want %q", block.Checksum, origBlock.Checksum)
	}
	if block.GroupID != origBlock.GroupID {
		t.Errorf("Block.GroupID = %d, want %d", block.GroupID, origBlock.GroupID)
	}
}

func TestCommitReviewDataV1_EmptyReview(t *testing.T) {
	review := gomcfg.NewCommitReviewDataV1()

	// Marshal to JSON
	data, err := json.Marshal(review)
	if err != nil {
		t.Fatalf("Failed to marshal empty review: %v", err)
	}

	// Unmarshal back
	var loaded gomcfg.CommitReviewDataV1
	err = json.Unmarshal(data, &loaded)
	if err != nil {
		t.Fatalf("Failed to unmarshal empty review: %v", err)
	}

	if loaded.ActiveBatchID != 0 {
		t.Errorf("ActiveBatchID = %d, want 0", loaded.ActiveBatchID)
	}
	if loaded.Batches == nil {
		t.Error("Batches should not be nil after unmarshal")
	}
}

func TestCommitReviewDataV1_EmbeddedInCommitPlanV1(t *testing.T) {
	// Create a CommitPlanV1 with per-module CommitReviews
	review := gomcfg.CommitReviewDataV1{
		ModulePath: "gommod",
		Batches: []gomcfg.BatchV1{
			{
				ID:     1,
				Source: "user",
				Label:  "Test batch",
				CommitGroups: []gomcfg.GroupV1{
					{
						ID:    1,
						Name:  "Test group",
						Files: []gomcfg.FileAssignmentV1{},
					},
				},
				CreatedAt: "2025-01-31T10:00:00Z",
			},
		},
		ActiveBatchID: 1,
	}

	plan := gomcfg.NewCommitPlanV1("/test/repo", gomcfg.CommitPlanV1Args{})
	plan.CommitReviews = []gomcfg.CommitReviewDataV1{review}

	// Marshal to JSON
	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal plan with review: %v", err)
	}

	// Unmarshal back
	var loaded gomcfg.CommitPlanV1
	err = json.Unmarshal(data, &loaded)
	if err != nil {
		t.Fatalf("Failed to unmarshal plan with review: %v", err)
	}

	// Verify reviews are present
	if len(loaded.CommitReviews) != 1 {
		t.Fatalf("CommitReviews length = %d, want 1", len(loaded.CommitReviews))
	}
	if loaded.CommitReviews[0].ModulePath != "gommod" {
		t.Errorf("CommitReviews[0].ModulePath = %q, want %q", loaded.CommitReviews[0].ModulePath, "gommod")
	}
	if loaded.CommitReviews[0].ActiveBatchID != 1 {
		t.Errorf("CommitReviews[0].ActiveBatchID = %d, want 1", loaded.CommitReviews[0].ActiveBatchID)
	}
	if len(loaded.CommitReviews[0].Batches) != 1 {
		t.Fatalf("CommitReviews[0].Batches length = %d, want 1", len(loaded.CommitReviews[0].Batches))
	}
}

func TestCommitReviewDataV1_OmittedWhenEmpty(t *testing.T) {
	// Create a CommitPlanV1 without CommitReviews
	plan := gomcfg.NewCommitPlanV1("/test/repo", gomcfg.CommitPlanV1Args{})

	// Marshal to JSON
	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatalf("Failed to marshal plan without reviews: %v", err)
	}

	// Verify "commit_reviews" is not in the JSON
	var raw map[string]any
	err = json.Unmarshal(data, &raw)
	if err != nil {
		t.Fatalf("Failed to unmarshal to map: %v", err)
	}

	if _, exists := raw["commit_reviews"]; exists {
		t.Error("commit_reviews should not be present when empty")
	}
}

func TestParseCommitReview_NilInput(t *testing.T) {
	err := dt.EnsureUserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	repoRoot := dt.DirPath("/test/repo")
	modulePath := dt.RelDirPath("gommod")

	review, err := gompkg.ParseCommitReview(nil, repoRoot, modulePath)
	if err != nil {
		t.Fatalf("ParseCommitReview(nil) returned error: %v", err)
	}
	if review == nil {
		t.Fatal("ParseCommitReview(nil) should return non-nil review")
	}
	if review.RepoRoot != repoRoot {
		t.Errorf("RepoRoot = %q, want %q", review.RepoRoot, repoRoot)
	}
	if review.ModulePath != modulePath {
		t.Errorf("ModulePath = %q, want %q", review.ModulePath, modulePath)
	}
	if len(review.Batches) != 0 {
		t.Errorf("Batches length = %d, want 0", len(review.Batches))
	}
}

func TestParseCommitReview_RoundTrip(t *testing.T) {
	err := dt.EnsureUserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	// Create config layer data
	cfg := &gomcfg.CommitReviewDataV1{
		Batches: []gomcfg.BatchV1{
			{
				ID:     1,
				Source: "user",
				Label:  "My approach",
				CommitGroups: []gomcfg.GroupV1{
					{
						ID:   1,
						Name: "Feature",
						Files: []gomcfg.FileAssignmentV1{
							{
								File:     "foo.go",
								Checksum: "abc123",
								Blocks: []gomcfg.BlockAssignmentV1{
									{
										Index:    1,
										Type:     "added",
										Checksum: "def456",
										GroupID:  1,
									},
								},
							},
						},
					},
				},
				CreatedAt: "2025-01-31T10:00:00Z",
			},
		},
		ActiveBatchID: 1,
	}

	repoRoot := dt.DirPath("/test/repo")
	modulePath := dt.RelDirPath("gommod")

	// Parse config → runtime
	review, err := gompkg.ParseCommitReview(cfg, repoRoot, modulePath)
	if err != nil {
		t.Fatalf("ParseCommitReview failed: %v", err)
	}

	// Convert runtime → config
	backToCfg := review.ToConfigV1()

	// Verify round-trip preserved data
	if backToCfg.ActiveBatchID != cfg.ActiveBatchID {
		t.Errorf("ActiveBatchID = %d, want %d", backToCfg.ActiveBatchID, cfg.ActiveBatchID)
	}
	if len(backToCfg.Batches) != len(cfg.Batches) {
		t.Fatalf("Batches length = %d, want %d", len(backToCfg.Batches), len(cfg.Batches))
	}

	// Check alternative details
	alt := backToCfg.Batches[0]
	origAlt := cfg.Batches[0]
	if alt.ID != origAlt.ID {
		t.Errorf("Alternative.ID = %d, want %d", alt.ID, origAlt.ID)
	}
	if alt.Source != origAlt.Source {
		t.Errorf("Alternative.Source = %q, want %q", alt.Source, origAlt.Source)
	}
	if alt.Label != origAlt.Label {
		t.Errorf("Alternative.Label = %q, want %q", alt.Label, origAlt.Label)
	}

	// Check block details (round-trip migrates group-level Files to batch-level FileAssignments)
	if len(alt.FileAssignments) == 0 {
		t.Fatal("FileAssignments should not be empty after round-trip")
	}
	if len(alt.FileAssignments[0].Blocks) == 0 {
		t.Fatal("FileAssignments[0].Blocks should not be empty after round-trip")
	}
	block := alt.FileAssignments[0].Blocks[0]
	origBlock := origAlt.CommitGroups[0].Files[0].Blocks[0]
	if block.Index != origBlock.Index {
		t.Errorf("Block.Index = %d, want %d", block.Index, origBlock.Index)
	}
	if block.Type != origBlock.Type {
		t.Errorf("Block.Type = %q, want %q", block.Type, origBlock.Type)
	}
	if block.GroupID != origBlock.GroupID {
		t.Errorf("Block.GroupID = %d, want %d", block.GroupID, origBlock.GroupID)
	}
}

func TestParseBatchSource(t *testing.T) {
	tests := []struct {
		input      string
		wantSource string
	}{
		{"user", "user"},
		{"claude", "claude"},
		{"codex", "codex"},
		{"invalid", ""},        // Unknown maps to empty (UnspecifiedSource)
		{"ai", ""},             // Old name, no longer valid
		{"ai_context", ""},     // Old name, no longer valid
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			source := gompkg.ParseBatchSource(tt.input)
			if source.String() != tt.wantSource {
				t.Errorf("ParseBatchSource(%q) = %q, want %q", tt.input, source.String(), tt.wantSource)
			}
		})
	}
}
