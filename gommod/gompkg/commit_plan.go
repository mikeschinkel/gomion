package gompkg

import (
	"errors"
	"slices"
	"sort"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// CommitPlan represents the runtime commit plan with domain types.
// This is converted from gomcfg.CommitPlanV1 (config layer) via ParseCommitPlan.
type CommitPlan struct {
	RepoRoot     dt.DirPath
	CommitScope  gomion.CommitScope
	ModulePath   dt.RelDirPath
	ModuleAtRoot bool // True if go.mod exists at repo root (set during load)

	// Single source of truth - all files indexed by path
	Files map[dt.RelFilepath]*FileEntry

	// Fileset metadata only (no file lists)
	Filesets []*PlanFileset

	// CommitReviews holds per-module commit batch/review data, keyed by module path
	CommitReviews map[string]*CommitReview

	// VerificationState holds verification results indexed by module path
	VerificationState map[string]*gomcfg.VerificationStateV1

	// TaggingState holds per-module tagging annotations indexed by module path
	TaggingState map[string]*gomcfg.TaggingStateV1
}

// FileEntry represents a file in the commit plan with its intent and fileset assignment
type FileEntry struct {
	File    *teatree.File
	Intent  gomion.FileIntent
	Fileset *PlanFileset // Which fileset this belongs to
}

func (cp *CommitPlan) FindPlanFileset(relPath dt.RelDirPath) (fs *PlanFileset, err error) {
	for _, fileset := range cp.Filesets {
		if fileset.RelPath != relPath {
			continue
		}
		fs = fileset
		goto end
	}
	err = NewErr(ErrModuleNotInRepo, relPath.ErrKV(),
		"modules_in_repo", strings.Join(dtx.ConvertStringSlice[string](cp.ModulePaths()), ","),
	)
end:
	return fs, err
}

// HasFiles returns true if this commit plan has any files
func (cp *CommitPlan) HasFiles() bool {
	return len(cp.Files) > 0
}

// GetFile returns a teatree.File for the specified dt.RelFilepath and a bool
// set to true indicating found.
func (cp *CommitPlan) GetFile(fp dt.RelFilepath) (f *teatree.File, found bool) {
	if entry, ok := cp.Files[fp]; ok {
		return entry.File, true
	}
	return nil, false
}

// HasFile returns true if specified dt.RelFilepath is in the commit plan
func (cp *CommitPlan) HasFile(fp dt.RelFilepath) bool {
	_, found := cp.Files[fp]
	return found
}

// SetFile sets a teatree.File in the commit plan
func (cp *CommitPlan) SetFile(f *teatree.File) {
	if entry, ok := cp.Files[f.Path]; ok {
		entry.File = f
	} else {
		// Create new entry if file doesn't exist
		cp.Files[f.Path] = &FileEntry{
			File:   f,
			Intent: gomion.UnspecifiedIntent,
		}
	}
}

func (cp *CommitPlan) ModulePaths() (paths []dt.RelDirPath) {
	paths = make([]dt.RelDirPath, len(cp.Filesets))
	for i, f := range cp.Filesets {
		paths[i] = f.RelPath
	}
	return paths
}

// FilesSlice returns a slice of teatree.File for each file in the CommitPlan
func (cp *CommitPlan) FilesSlice() []*teatree.File {
	files := make([]*teatree.File, 0, len(cp.Files))
	for _, entry := range cp.Files {
		files = append(files, entry.File)
	}
	return files
}

func (cp *CommitPlan) ParseModulePath(modPath string) (mp dt.RelDirPath, err error) {
	if modPath == "" {
		_, err = cp.FindPlanFileset(mp)
		//err = dt.ErrEmpty
		goto end
	}
	mp, err = dt.ParseRelDirPath(modPath)
	if err != nil {
		err = NewErr(dt.ErrInvalidRelDirPath, dt.RelDirPath(modPath).ErrKV(), err)
		goto end
	}
	// Ensure this module path is a valid module
	_, err = cp.FindPlanFileset(mp)
end:
	if err != nil {
		err = WithErr(err, ErrFailedToParseModulePath, "module_path", modPath)
	}
	return mp, err
}

var ErrModuleNotInRepo = errors.New("module is not in repo")

func (cp *CommitPlan) NumFiles() int {
	return len(cp.Files)
}

// GetCommitReview returns the CommitReview for a specific module, or nil if none exists.
func (cp *CommitPlan) GetCommitReview(modulePath dt.RelDirPath) *CommitReview {
	if cp.CommitReviews == nil {
		return nil
	}
	return cp.CommitReviews[string(modulePath)]
}

// SetCommitReview stores a CommitReview for a specific module.
func (cp *CommitPlan) SetCommitReview(modulePath dt.RelDirPath, review *CommitReview) {
	if cp.CommitReviews == nil {
		cp.CommitReviews = make(map[string]*CommitReview)
	}
	cp.CommitReviews[string(modulePath)] = review
}

// GetFileIntent gets intent for repo-level file
func (cp *CommitPlan) GetFileIntent(fp dt.RelFilepath) gomion.FileIntent {
	if entry, ok := cp.Files[fp]; ok {
		return entry.Intent
	}
	return gomion.UnspecifiedIntent
}

// SetFileIntent sets intent for repo-level file.
func (cp *CommitPlan) SetFileIntent(fp dt.RelFilepath, intent gomion.FileIntent) {
	if entry, ok := cp.Files[fp]; ok {
		entry.Intent = intent
	}
}

// GetFilesWithIntent returns all files that have the specified intent
func (cp *CommitPlan) GetFilesWithIntent(intent gomion.FileIntent) (files []dt.RelFilepath) {
	var fp dt.RelFilepath
	var entry *FileEntry

	files = make([]dt.RelFilepath, 0)
	for fp, entry = range cp.Files {
		if entry.Intent == intent {
			files = append(files, fp)
		}
	}
	return files
}

// NewCommitPlan creates an empty commit plan
func NewCommitPlan(repoRoot dt.DirPath, filesCap int) *CommitPlan {
	return &CommitPlan{
		RepoRoot: repoRoot,
		Files:    make(map[dt.RelFilepath]*FileEntry, filesCap),
		Filesets: make([]*PlanFileset, 0, filesCap),
	}
}

// ParseCommitPlan converts gomcfg.CommitPlanV1 (scalar types) to gompkg.CommitPlan (domain types).
// Validates and converts:
// - timestamp string → time.Time
// - filesIntentMap map[string]string → FilesIntentMap (repo-level files)
// - Modules []ModulePlanV1 → map[dt.RelDirPath]*PlanModule

func fieldKV(field string) ErrKV {
	return kv{k: "field", v: field}
}

// ParsePlanIntents converts config layer intents to FileEntry map
func ParsePlanIntents(cfg []gomcfg.PlanIntentV1, fileset *PlanFileset) (entries map[dt.RelFilepath]*FileEntry, err error) {
	entries = make(map[dt.RelFilepath]*FileEntry)
	for _, intent := range cfg {
		if len(intent.Files) == 0 {
			continue
		}
		fi, err := gomion.ParseFileIntent(intent.Intent)
		if err != nil {
			// Ignore this error. It is not consequential enough to report Users will just
			// see unspecified. If it is a bug, users will see it not working correctly. If
			// it is an invalid value from the user editing the JSON fp, the invalid value
			// will be replaced upon save.
			fi = gomion.UnspecifiedIntent
		}
		for _, fp := range intent.Files {
			relFp := dt.RelFilepath(fp)
			file := teatree.NewFile(relFp, nil).
				WithData(NewFileData(intent.Statuses[fp]))
			entries[relFp] = &FileEntry{
				File:    file,
				Intent:  fi,
				Fileset: fileset,
			}
		}
	}
	return entries, err
}

func ParseCommitPlan(cfg gomcfg.CommitPlanV1) (plan *CommitPlan, err error) {
	var commitScope gomion.CommitScope
	var errs []error

	// Validate version
	if cfg.Version != gomion.CommitPlanVersion {
		err = NewErr(ErrInvalidCommitPlan, fieldKV("version"), IntKV("expected", gomion.CommitPlanVersion), IntKV("actual", cfg.Version))
		errs = append(errs, err)
	}

	commitScope, err = gomion.ParseCommitScope(cfg.CommitScope)
	errs = AppendErr(errs, err)

	plan = NewCommitPlan(dt.DirPath(cfg.RepoDir), len(cfg.Filesets))

	plan.CommitScope = commitScope
	plan.ModuleAtRoot = cfg.ModuleAtRoot

	// Parse filesets and build the Files map
	for _, cfgFileSet := range cfg.Filesets {
		fileSet := NewPlanFileset(plan, dt.RelDirPath(cfgFileSet.RelPath))

		// Parse intents and add entries to plan.Files map
		entries, err := ParsePlanIntents(cfgFileSet.Intents, fileSet)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if len(entries) == 0 {
			continue
		}

		// Add all entries to the plan's Files map
		for fp, entry := range entries {
			plan.Files[fp] = entry
		}

		plan.Filesets = append(plan.Filesets, fileSet)
	}

	if plan.CommitScope == gomion.ModuleScope {
		// Ensure that module path is a valid module path given modules in plan.Modules
		plan.ModulePath, err = plan.ParseModulePath(cfg.ModulePath)
		if err != nil && errors.Is(err, ErrModuleNotInRepo) {
			// Module has no files (clean work tree) — create empty fileset
			plan.ModulePath = dt.RelDirPath(cfg.ModulePath)
			fs := NewPlanFileset(plan, plan.ModulePath)
			plan.Filesets = append(plan.Filesets, fs)
			err = nil
		}
		errs = AppendErr(errs, err)
	}
	err = CombineErrs(errs)

	// Parse CommitReviews (per-module)
	plan.CommitReviews = make(map[string]*CommitReview)
	for _, cfgReview := range cfg.CommitReviews {
		modPath := dt.RelDirPath(cfgReview.ModulePath)
		review, parseErr := ParseCommitReview(&cfgReview, plan.RepoRoot, modPath)
		if parseErr != nil {
			errs = append(errs, parseErr)
			continue
		}
		_, pruneErr := review.PruneStaleFiles(plan.Files)
		if pruneErr != nil {
			errs = append(errs, pruneErr)
			continue
		}
		plan.CommitReviews[string(modPath)] = review
	}

	// Preserve verification state from config
	if cfg.VerificationState != nil {
		plan.VerificationState = cfg.VerificationState
	}

	// Preserve tagging state from config
	if cfg.TaggingState != nil {
		plan.TaggingState = cfg.TaggingState
	}

	// Load file metadata
	errs = AppendErr(errs, plan.loadFilesMeta())
	err = CombineErrs(errs)

	if err != nil {
		err = WithErr(err, ErrFailedToParseCommitPlan)
	}
	return plan, err
}

// loadFilesMeta eagerly loads file metadata for all files in the commit plan
func (cp *CommitPlan) loadFilesMeta() (err error) {
	var errs []error
	for _, entry := range cp.Files {
		err = entry.File.LoadMeta(cp.RepoRoot)
		if err != nil {
			// Collect errors but continue - file might have been deleted
			errs = append(errs, err)
			continue
		}
	}

	err = CombineErrs(errs)
	return err
}

// ToConfigV1 converts runtime CommitPlan to config layer CommitPlanV1 (scalar types only).
func (cp *CommitPlan) ToConfigV1() *gomcfg.CommitPlanV1 {
	// Build map of fileset -> intent -> files
	filesetMap := make(map[*PlanFileset]map[gomion.FileIntent][]dt.RelFilepath)

	// Track which files we've assigned to filesets
	remainingFiles := make(map[dt.RelFilepath]*FileEntry)
	for fp, entry := range cp.Files {
		remainingFiles[fp] = entry
	}

	// Group files by their assigned fileset
	for fp, entry := range cp.Files {
		if entry.Fileset == nil {
			// This file will be in remainingFiles
			continue
		}

		if filesetMap[entry.Fileset] == nil {
			filesetMap[entry.Fileset] = make(map[gomion.FileIntent][]dt.RelFilepath)
		}

		filesetMap[entry.Fileset][entry.Intent] = append(
			filesetMap[entry.Fileset][entry.Intent],
			fp,
		)
		delete(remainingFiles, fp)
	}

	// Build config filesets in order
	cfgFilesets := []gomcfg.PlanFilesetV1{
		gomcfg.NewPlanFilesetV1(""), // Start with non-module fileset for remaining files
	}

	for _, fs := range cp.Filesets {
		if !cp.ModuleAtRoot && fs.RelPath == "" {
			// Skip non-module fileset (catch-all for repos without root module)
			continue
		}

		intentMap := filesetMap[fs]
		if len(intentMap) == 0 {
			continue
		}

		cfgFileset := gomcfg.NewPlanFilesetV1(string(fs.RelPath))

		// Build intents for this fileset
		for intent, files := range intentMap {
			if len(files) == 0 {
				continue
			}

			// Sort files for deterministic output
			slices.Sort(files)

			cfgIntent := gomcfg.PlanIntentV1{
				Intent: intent.Slug(),
				Files:  make([]string, len(files)),
			}

			for i, fp := range files {
				cfgIntent.Files[i] = string(fp)
			}

			cfgFileset.Intents = append(cfgFileset.Intents, cfgIntent)
		}

		cfgFilesets = append(cfgFilesets, cfgFileset)
	}

	// Add remaining files to the first (unspecified) fileset
	if len(remainingFiles) > 0 {
		intentMap := make(map[gomion.FileIntent][]dt.RelFilepath)
		for fp, entry := range remainingFiles {
			intentMap[entry.Intent] = append(intentMap[entry.Intent], fp)
		}

		for intent, files := range intentMap {
			if len(files) == 0 {
				continue
			}

			// Sort files for deterministic output
			slices.Sort(files)

			cfgIntent := gomcfg.PlanIntentV1{
				Intent: intent.Slug(),
				Files:  make([]string, len(files)),
			}

			for i, fp := range files {
				cfgIntent.Files[i] = string(fp)
			}

			cfgFilesets[0].Intents = append(cfgFilesets[0].Intents, cfgIntent)
		}
	}

	cfg := &gomcfg.CommitPlanV1{
		Version:     gomion.CommitPlanVersion,
		RepoDir:     string(cp.RepoRoot),
		CommitScope: string(cp.CommitScope),
		ModulePath:  string(cp.ModulePath),
		Filesets:    cfgFilesets,
	}

	// Include CommitReviews if present
	if len(cp.CommitReviews) > 0 {
		cfg.CommitReviews = make([]gomcfg.CommitReviewDataV1, 0, len(cp.CommitReviews))
		// Sort keys for deterministic order
		keys := make([]string, 0, len(cp.CommitReviews))
		for k := range cp.CommitReviews {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			review := cp.CommitReviews[k]
			cfgReview := review.ToConfigV1()
			cfgReview.ModulePath = k
			cfg.CommitReviews = append(cfg.CommitReviews, *cfgReview)
		}
	}

	// Include VerificationState if present
	if cp.VerificationState != nil {
		cfg.VerificationState = cp.VerificationState
	}

	// Include TaggingState if present
	if cp.TaggingState != nil {
		cfg.TaggingState = cp.TaggingState
	}

	return cfg
}
