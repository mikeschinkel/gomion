package gompkg

import (
	"errors"
	"time"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
)

// ErrInvalidCommitReview indicates the commit review data is invalid
var ErrInvalidCommitReview = errors.New("invalid commit review")

// ErrInvalidBatchSource indicates an invalid batch source value
var ErrInvalidBatchSource = errors.New("invalid batch source")

// ErrInvalidViewMode indicates an invalid view mode value
var ErrInvalidViewMode = errors.New("invalid view mode")

// ParseViewMode converts a string to ReviewViewMode
func ParseViewMode(s string) (vm ReviewViewMode, err error) {
	switch s {
	case "file_first", "":
		vm = FileFirstView
	case "commit_first":
		vm = CommitFirstView
	default:
		err = NewErr(ErrInvalidViewMode, StringKV("value", s))
	}
	return vm, err
}

// ParseCommitReview converts gomcfg.CommitReviewDataV1 (config layer) to *CommitReview (runtime layer).
// Takes the embedded data from CommitPlanV1 plus the parent plan's repo/module info.
func ParseCommitReview(cfg *gomcfg.CommitReviewDataV1, repoRoot dt.DirPath, modulePath dt.RelDirPath) (cr *CommitReview, err error) {
	var errs []error

	if cfg == nil {
		cr = NewCommitReview(repoRoot, modulePath)
		goto end
	}

	cr = &CommitReview{
		RepoRoot:      repoRoot,
		ModulePath:    modulePath,
		ActiveBatchID: cfg.ActiveBatchID,
	}

	cr.ViewMode, err = ParseViewMode(cfg.ViewMode)
	if err != nil {
		errs = append(errs, err)
	}

	cr.Batches = make([]*CommitBatch, 0, len(cfg.Batches))
	for _, cfgBatch := range cfg.Batches {
		batch, err := parseBatch(cfgBatch)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		// Remove duplicate file entries (a file should only be in one group)
		batch.RemoveDuplicateFiles()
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

// parseBatch converts gomcfg.BatchV1 to *CommitBatch
func parseBatch(cfg gomcfg.BatchV1) (batch *CommitBatch, err error) {
	var errs []error

	batch = &CommitBatch{
		ID:            cfg.ID,
		Source:        ParseBatchSource(cfg.Source),
		ContextPrompt: cfg.ContextPrompt,
		Label:         cfg.Label,
		ParentBatchID: cfg.ParentBatchID,
	}

	batch.CreatedAt, err = time.Parse(time.RFC3339, cfg.CreatedAt)
	if err != nil {
		errs = append(errs, NewErr(ErrParsing, StringKV("field", "created_at"), StringKV("value", cfg.CreatedAt), err))
	}

	// Parse ForkedAt if present
	if cfg.ForkedAt != "" {
		batch.ForkedAt, err = time.Parse(time.RFC3339, cfg.ForkedAt)
		if err != nil {
			errs = append(errs, NewErr(ErrParsing, StringKV("field", "forked_at"), StringKV("value", cfg.ForkedAt), err))
		}
	}

	// Parse RecommendationData if present
	if cfg.RecommendationData != nil {
		batch.RecommendationMeta = &RecommendationMeta{
			RecommendationNumber: cfg.RecommendationData.RecommendationNumber,
			IsOneCommit:          cfg.RecommendationData.IsOneCommit,
			TotalFiles:           cfg.RecommendationData.TotalFiles,
			TotalLines:           cfg.RecommendationData.TotalLines,
		}
	}

	batch.Groups = make([]*CommitGroup, 0, len(cfg.CommitGroups))
	for _, cfgGroup := range cfg.CommitGroups {
		group := parseGroup(cfgGroup)
		batch.Groups = append(batch.Groups, group)
	}

	err = CombineErrs(errs)
	return batch, err
}

// parseGroup converts gomcfg.GroupV1 to *CommitGroup
func parseGroup(cfg gomcfg.GroupV1) *CommitGroup {
	group := &CommitGroup{
		ID:   cfg.ID,
		Name: cfg.Name,
	}

	// Parse message candidates
	group.Candidates = parseMessageCandidates(cfg.MessageCandidates, cfg.ActiveMessageID)

	group.Assignments = make([]*FileAssignment, 0, len(cfg.Files))
	for _, cfgFile := range cfg.Files {
		assignment := parseFileAssignment(cfgFile)
		group.Assignments = append(group.Assignments, assignment)
	}

	return group
}

// parseMessageCandidates converts []gomcfg.MessageCandidateV1 to *MessageCandidateSet
func parseMessageCandidates(cfgCandidates []gomcfg.MessageCandidateV1, activeID string) *MessageCandidateSet {
	cs := NewMessageCandidateSet()
	cs.ActiveID = activeID

	for _, cfg := range cfgCandidates {
		mc := &MessageCandidate{
			ID:       cfg.ID,
			Title:    cfg.Title,
			Body:     cfg.Body,
			Source:   ParseMessageSource(cfg.Source),
			ParentID: cfg.ParentID,
			AIModel:  cfg.AIModel,
		}
		if cfg.Created != "" {
			mc.Created, _ = time.Parse(time.RFC3339, cfg.Created)
		}
		if cfg.Modified != "" {
			mc.Modified, _ = time.Parse(time.RFC3339, cfg.Modified)
		}
		cs.Candidates = append(cs.Candidates, mc)
	}

	return cs
}

// parseFileAssignment converts gomcfg.FileAssignmentV1 to *FileAssignment
func parseFileAssignment(cfg gomcfg.FileAssignmentV1) *FileAssignment {
	assignment := &FileAssignment{
		FilePath: dt.RelFilepath(cfg.File),
		Checksum: cfg.Checksum,
	}

	assignment.Blocks = make([]*BlockAssignment, 0, len(cfg.Blocks))
	for _, cfgBlock := range cfg.Blocks {
		block := &BlockAssignment{
			Index:    cfgBlock.Index,
			Type:     cfgBlock.Type,
			Checksum: cfgBlock.Checksum,
			GroupID:  cfgBlock.GroupID,
		}
		assignment.Blocks = append(assignment.Blocks, block)
	}

	return assignment
}

// ToConfigV1 converts runtime CommitReview to config layer CommitReviewDataV1.
func (cr *CommitReview) ToConfigV1() *gomcfg.CommitReviewDataV1 {
	if cr == nil {
		return nil
	}

	cfg := &gomcfg.CommitReviewDataV1{
		ActiveBatchID: cr.ActiveBatchID,
		ViewMode:      cr.ViewMode.String(),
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

// batchToConfigV1 converts *CommitBatch to gomcfg.BatchV1
func batchToConfigV1(batch *CommitBatch) gomcfg.BatchV1 {
	cfg := gomcfg.BatchV1{
		ID:            batch.ID,
		Source:        batch.Source.String(),
		ContextPrompt: batch.ContextPrompt,
		Label:         batch.Label,
		CreatedAt:     batch.CreatedAt.Format(time.RFC3339),
		ParentBatchID: batch.ParentBatchID,
	}

	// Serialize ForkedAt if set
	if !batch.ForkedAt.IsZero() {
		cfg.ForkedAt = batch.ForkedAt.Format(time.RFC3339)
	}

	// Serialize RecommendationMeta if present
	if batch.RecommendationMeta != nil {
		cfg.RecommendationData = &gomcfg.RecommendationDataV1{
			RecommendationNumber: batch.RecommendationMeta.RecommendationNumber,
			IsOneCommit:          batch.RecommendationMeta.IsOneCommit,
			TotalFiles:           batch.RecommendationMeta.TotalFiles,
			TotalLines:           batch.RecommendationMeta.TotalLines,
		}
	}

	cfg.CommitGroups = make([]gomcfg.GroupV1, 0, len(batch.Groups))
	for _, group := range batch.Groups {
		cfgGroup := groupToConfigV1(group)
		cfg.CommitGroups = append(cfg.CommitGroups, cfgGroup)
	}

	return cfg
}

// groupToConfigV1 converts *CommitGroup to gomcfg.GroupV1
func groupToConfigV1(group *CommitGroup) gomcfg.GroupV1 {
	cfg := gomcfg.GroupV1{
		ID:   group.ID,
		Name: group.Name,
	}

	// Convert message candidates
	if group.Candidates != nil {
		cfg.MessageCandidates = messageCandidatesToConfigV1(group.Candidates)
		cfg.ActiveMessageID = group.Candidates.ActiveID
	}

	cfg.Files = make([]gomcfg.FileAssignmentV1, 0, len(group.Assignments))
	for _, assignment := range group.Assignments {
		cfgFile := fileAssignmentToConfigV1(assignment)
		cfg.Files = append(cfg.Files, cfgFile)
	}

	return cfg
}

// messageCandidatesToConfigV1 converts *MessageCandidateSet to []gomcfg.MessageCandidateV1
func messageCandidatesToConfigV1(cs *MessageCandidateSet) []gomcfg.MessageCandidateV1 {
	if cs == nil || len(cs.Candidates) == 0 {
		return nil
	}

	result := make([]gomcfg.MessageCandidateV1, 0, len(cs.Candidates))
	for _, mc := range cs.Candidates {
		cfg := gomcfg.MessageCandidateV1{
			ID:       mc.ID,
			Title:    mc.Title,
			Body:     mc.Body,
			Source:   mc.Source.String(),
			ParentID: mc.ParentID,
			AIModel:  mc.AIModel,
		}
		if !mc.Created.IsZero() {
			cfg.Created = mc.Created.Format(time.RFC3339)
		}
		if !mc.Modified.IsZero() {
			cfg.Modified = mc.Modified.Format(time.RFC3339)
		}
		result = append(result, cfg)
	}

	return result
}

// fileAssignmentToConfigV1 converts *FileAssignment to gomcfg.FileAssignmentV1
func fileAssignmentToConfigV1(assignment *FileAssignment) gomcfg.FileAssignmentV1 {
	cfg := gomcfg.FileAssignmentV1{
		File:     string(assignment.FilePath),
		Checksum: assignment.Checksum,
	}

	cfg.Blocks = make([]gomcfg.BlockAssignmentV1, 0, len(assignment.Blocks))
	for _, block := range assignment.Blocks {
		cfgBlock := gomcfg.BlockAssignmentV1{
			Index:    block.Index,
			Type:     block.Type,
			Checksum: block.Checksum,
			GroupID:  block.GroupID,
		}
		cfg.Blocks = append(cfg.Blocks, cfgBlock)
	}

	return cfg
}
