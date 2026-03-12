package gompkg

import (
	"time"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
)

// ParseCommitReview converts gomcfg.CommitReviewDataV1 (config layer) to *CommitReview (runtime layer).
// Takes the embedded data from CommitPlanV1 plus the parent plan's repo/module info.
func ParseCommitReview(cfg *gomcfg.CommitReviewDataV1, repoRoot dt.DirPath, modulePath dt.RelDirPath) (cr *CommitReview, err error) {
	var errs []error

	if cfg == nil {
		cr = NewCommitReview(repoRoot, modulePath, nil)
		goto end
	}

	cr = &CommitReview{
		RepoRoot:      repoRoot,
		ModulePath:    modulePath,
		ActiveBatchID: cfg.ActiveBatchID,
	}

	cr.Batches = make([]*CommitBatch, 0, len(cfg.Batches))
	for _, cfgBatch := range cfg.Batches {
		batch, err := ParseCommitBatch(cfgBatch)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		// Deduplicate file assignments (belt-and-suspenders)
		batch.DeduplicateFileAssignments()
		cr.Batches = append(cr.Batches, batch)
	}

	// Parse TreeUIState if present
	if cfg.TreeUIState != nil {
		cr.TreeUIState = &TreeUIState{
			ExpandedNodes: cfg.TreeUIState.ExpandedNodes,
			FocusedNodeID: cfg.TreeUIState.FocusedNodeID,
		}
	}

	err = CombineErrs(errs)
end:
	if err != nil {
		err = WithErr(err, ErrInvalidCommitReview)
	}
	return cr, err
}

// CommitReview represents the runtime commit review data with domain types.
// This is converted from gomcfg.CommitReviewDataV1 (config layer) via ParseCommitReview.
type CommitReview struct {
	RepoRoot      dt.DirPath
	ModulePath    dt.RelDirPath
	Batches       []*CommitBatch
	ActiveBatchID int
	TreeUIState   *TreeUIState // UI state for tree view (expanded nodes, focus)
}

type CommitReviewArgs struct {
	Files []dt.RelFilepath
}

// NewCommitReview creates a CommitReview with an initial batch containing the given files
func NewCommitReview(repoRoot dt.DirPath, modulePath dt.RelDirPath, args *CommitReviewArgs) *CommitReview {
	var batch *CommitBatch
	var group *CommitGroup
	var file dt.RelFilepath
	var fileAssignments []*FileAssignment
	var batches []*CommitBatch
	var batchId int

	if args == nil || args.Files == nil {
		batches = make([]*CommitBatch, 0)
		goto end
	}

	// Create file assignments at batch level (blocks will be loaded and assigned later)
	fileAssignments = make([]*FileAssignment, 0, len(args.Files))
	for _, file = range args.Files {
		fileAssignments = append(fileAssignments, &FileAssignment{
			FilePath: file,
			Checksum: "", // Will be computed when diff is loaded
			Blocks:   make([]*BlockAssignment, 0),
		})
	}

	// Create single commit group (no file references — membership derived from LineGroupIDs)
	group = &CommitGroup{
		ID:         1,
		Name:       "1. All Files",
		Candidates: NewMessageCandidateSet(),
	}

	// Create initial batch with one default commit group and flat file assignments
	batch = &CommitBatch{
		ID:              1,
		Source:          UserSource,
		ContextPrompt:   "",
		Label:           "Commit Batch #1",
		Groups:          []*CommitGroup{group},
		FileAssignments: fileAssignments,
		CreatedAt:       time.Now(),
	}

	batches = []*CommitBatch{batch}
	batchId = 1
end:
	return &CommitReview{
		RepoRoot:      repoRoot,
		ModulePath:    modulePath,
		Batches:       batches,
		ActiveBatchID: batchId,
	}
}

// ActiveBatch returns the currently active batch, or nil if none
func (cr *CommitReview) ActiveBatch() *CommitBatch {
	for _, batch := range cr.Batches {
		if batch.ID == cr.ActiveBatchID {
			return batch
		}
	}
	return nil
}

// HasBatches returns true if there are any batches
func (cr *CommitReview) HasBatches() bool {
	return len(cr.Batches) > 0
}

// GetBatchByID returns the batch with the given ID, or nil if not found
func (cr *CommitReview) GetBatchByID(id int) *CommitBatch {
	for _, batch := range cr.Batches {
		if batch.ID == id {
			return batch
		}
	}
	return nil
}

// RemoveBatch removes a batch by ID
func (cr *CommitReview) RemoveBatch(id int) {
	for i, batch := range cr.Batches {
		if batch.ID == id {
			cr.Batches = append(cr.Batches[:i], cr.Batches[i+1:]...)
			return
		}
	}
}

// NextBatchID returns the next available batch ID
func (cr *CommitReview) NextBatchID() int {
	maxID := 0
	for _, batch := range cr.Batches {
		if batch.ID > maxID {
			maxID = batch.ID
		}
	}
	return maxID + 1
}

// NextRecommendationNumber returns the next available recommendation number.
// This is separate from batch ID - recommendations are numbered 1, 2, 3...
// independently of their position in the batch list.
func (cr *CommitReview) NextRecommendationNumber() int {
	maxNum := 0
	for _, batch := range cr.Batches {
		if batch.RecommendationMeta != nil && batch.RecommendationMeta.RecommendationNumber > maxNum {
			maxNum = batch.RecommendationMeta.RecommendationNumber
		}
	}
	return maxNum + 1
}

// PruneStaleFiles prunes stale file assignments from all batches.
// Auto-archives batches that have no remaining files and no groups.
// If the active batch was archived, switches to the first non-archived batch.
// Returns total number of stale assignments removed.
func (cr *CommitReview) PruneStaleFiles(validFiles map[dt.RelFilepath]*FileEntry) (removed int, err error) {
	var active *CommitBatch

	for _, batch := range cr.Batches {
		removed += batch.PruneStaleAssignments(validFiles)
		// Auto-archive: batch with no remaining files and no non-empty groups
		if !batch.Archived && len(batch.FileAssignments) == 0 && len(batch.Groups) == 0 {
			batch.Archived = true
		}
	}

	// If active batch was archived, switch to first non-archived
	active = cr.ActiveBatch()
	if active != nil && active.Archived {
		cr.ActiveBatchID = 0
		for _, batch := range cr.Batches {
			if !batch.Archived {
				cr.ActiveBatchID = batch.ID
				break
			}
		}
	}

	return removed, err
}

// ToConfigV1 converts runtime CommitReview to config layer CommitReviewDataV1.
func (cr *CommitReview) ToConfigV1() *gomcfg.CommitReviewDataV1 {
	if cr == nil {
		return nil
	}

	cfg := &gomcfg.CommitReviewDataV1{
		ActiveBatchID: cr.ActiveBatchID,
	}

	cfg.Batches = make([]gomcfg.BatchV1, 0, len(cr.Batches))
	for _, batch := range cr.Batches {
		cfgBatch := batchToConfigV1(batch)
		cfg.Batches = append(cfg.Batches, cfgBatch)
	}

	// Serialize TreeUIState if present
	if cr.TreeUIState != nil {
		cfg.TreeUIState = &gomcfg.TreeUIStateV1{
			ExpandedNodes: cr.TreeUIState.ExpandedNodes,
			FocusedNodeID: cr.TreeUIState.FocusedNodeID,
		}
	}

	return cfg
}
