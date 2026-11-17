package gomcfg

import (
	"cmp"
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

type dirPath = string
type relFilepath = string
type intentSlug = string
type fileIntentsMap = map[relFilepath]intentSlug
type intentsFileCountsMap = map[intentSlug]int
type intentsIndexMap = map[intentSlug]int

// CommitPlanV1 represents a saved commit plan with scalar types only for JSON serialization.
// This is the config layer that uses only basic types (strings, ints) that marshal cleanly to JSON.
// It is converted to gompkg.CommitPlan (runtime layer) via ParseCommitPlan for use in the application.
//
// Schema v2 (multi-module support):
// - Files: repo-level files (not in any module)
// - Modules: per-module plans (array for deterministic order)
type CommitPlanV1 struct {
	// Version is the schema version for this commit plan format (must be 2)
	Version int `json:"version"`

	RepoDir dirPath `json:"repo_dir"`

	CommitScope string `json:"commit_scope"`

	ModulePath string `json:"module_path,omitempty"`

	ModuleAtRoot bool `json:"-"` // Derived during load, not persisted

	Filesets []PlanFilesetV1 `json:"filesets"`

	// CommitReviews holds per-module commit review data (optional, not present in basic file intent mode)
	CommitReviews []CommitReviewDataV1 `json:"commit_reviews,omitempty"`

	// VerificationState tracks per-module verification results
	VerificationState map[string]*VerificationStateV1 `json:"verification_state,omitempty"`

	// TaggingState tracks per-module tagging annotations (breaking/non-breaking per commit)
	TaggingState map[string]*TaggingStateV1 `json:"tagging_state,omitempty"`
}

// TaggingStateV1 tracks tagging annotations for a module
type TaggingStateV1 struct {
	// ModulePath is the relative path to the module (empty for repo root)
	ModulePath string `json:"module_path"`

	// Annotations maps commit hash to annotation string ("breaking" or "non-breaking").
	// Commits without annotation (unknown) are omitted.
	Annotations map[string]string `json:"annotations,omitempty"`
}

// VerificationStateV1 tracks the verification state for a module
type VerificationStateV1 struct {
	// ModulePath is the relative path to the module (empty for repo root)
	ModulePath string `json:"module_path"`

	// LastVerified is when verification last ran (RFC3339 format)
	LastVerified string `json:"last_verified"`

	// Passed is true if all verification tools passed
	Passed bool `json:"passed"`

	// ToolResults contains results from each verification tool
	ToolResults []ToolResultV1 `json:"tool_results"`

	// FilesHash is a hash of the files state to detect staleness
	// If files changed since LastVerified, verification is stale
	FilesHash string `json:"files_hash,omitempty"`
}

// ToolResultV1 represents the result of a single verification tool
type ToolResultV1 struct {
	Name     string `json:"name"`
	Command  string `json:"command,omitempty"` // The exact command that was run (e.g., "go vet ./...")
	Status   string `json:"status"`            // "passed", "failed", "skipped"
	Duration string `json:"duration"`
	Output   string `json:"output,omitempty"`
	Error    string `json:"error,omitempty"`
}

//type IntentFiles struct {
//	Intent string `json:"commit_scope"`
//}

type CommitPlanV1Args struct {
	CommitScope gomion.CommitScope
	ModulePath  dt.RelDirPath
}

func NewCommitPlanV1(repoRoot dirPath, args CommitPlanV1Args) CommitPlanV1 {
	return CommitPlanV1{
		Version:     1,
		RepoDir:     repoRoot,
		CommitScope: string(args.CommitScope),
		ModulePath:  string(args.ModulePath),
		Filesets:    make([]PlanFilesetV1, 0),
	}
}

// ErrFailedToLoadCommitPlan indicates failure to Load commit plan
var ErrFailedToLoadCommitPlan = errors.New("failed to Load commit plan")

// LoadCommitPlanV1 loads commit plan from .git/info/gomion/commit-plan.json
// Returns nil plan and nil error if file doesn't exist (not an error condition).
func LoadCommitPlanV1(ctx context.Context, repoDir dirPath, args CommitPlanV1Args) (plan CommitPlanV1, err error) {
	var dp, rr dt.DirPath
	var store *gitutils.InfoStore

	dp, err = dt.DirPath(repoDir).Expand()
	if err != nil {
		goto end
	}
	rr, err = gitutils.FindRepoRoot(ctx, dp)
	if err != nil {
		goto end
	}

	store = gitutils.NewInfoStore(rr, gomion.CommitPlanFile)

	err = store.LoadJSON(&plan)
	if errors.Is(err, dt.ErrFileNotExist) {
		// If file doesn't exist, return new empty plan
		plan = NewCommitPlanV1(repoDir, args)
		err = nil
	}
	if err != nil {
		goto end
	}
	// Ensure that this is not empty and we are using the correct repo path. This can
	// happen if developer renamed directory since it was saved.
	plan.RepoDir = repoDir

	if plan.CommitScope == "" && args.CommitScope != "" {
		// args.CommitScope is the default. If plan had no commit scope use it. OTOH if
		// plan had a commit scope, such as it was loaded with one, then keep it.
		plan.CommitScope = string(args.CommitScope)
	}

	if plan.CommitScope == string(gomion.ModuleScope) && plan.ModulePath == "" {
		// If the plan's commit scope is a module, and the plan's module path is blank
		// then use the args' module path.
		plan.ModulePath = string(args.ModulePath)
	}

	// Discover all modules in repo and ensure they exist in plan
	err = plan.Load(ctx)
	if err != nil {
		goto end
	}

end:
	if err != nil {
		root, _ := dt.EntryPath(repoDir).Expand()
		err = WithErr(err, ErrFailedToLoadCommitPlan, "repo_root", root)
	}
	return plan, err
}

// Load walks the repo directory tree to find all go.mod files,
// ensuring each discovered module exists in cp.Modules.
func (cp *CommitPlanV1) Load(ctx context.Context) (err error) {
	var repoRoot dt.DirPath
	var exists bool
	var files []gitutils.File

	repoRoot, err = dt.ParseDirPath(cp.RepoDir)
	if err != nil {
		goto end
	}
	exists, err = repoRoot.Exists()
	if !exists {
		err = NewErr(dt.ErrNotExist, repoRoot.ErrKV(), err)
		goto end
	}

	repoRoot, err = repoRoot.Expand()
	if err != nil {
		goto end
	}

	repoRoot, err = gitutils.FindRepoRoot(ctx, repoRoot)
	if err != nil {
		goto end
	}

	cp.RepoDir = dirPath(repoRoot)

	err = cp.loadFilesets(ctx, repoRoot)
	if err != nil {
		goto end
	}

	files, err = cp.loadFiles(ctx, repoRoot)
	if err != nil {
		goto end
	}
	cp.assignToFileSets(files)

end:
	return err
}

// assignToFileSets assigns files passed in to their respective filesets using
// a longest-prefix matching algorithm to handle nested modules correctly.
// Complexity: O(n × m) where n=files, m=modules. Since m is typically <20, this is effectively O(n).
func (cp *CommitPlanV1) assignToFileSets(files []gitutils.File) {
	var moduleToFileset map[string]int
	var modulePaths []string
	var fssFiles [][]gitutils.File
	var filepath string
	var fsIdx int
	var modPath string
	var prefix string

	if len(cp.Filesets) == 0 {
		goto end
	}

	// Build module path to fileset index map
	// This allows O(1) lookup of which fileset a module path belongs to
	moduleToFileset = make(map[string]int, len(cp.Filesets))
	modulePaths = make([]string, 0, len(cp.Filesets))

	for i, fs := range cp.Filesets {
		moduleToFileset[fs.RelPath] = i
		modulePaths = append(modulePaths, fs.RelPath)
	}

	// Sort module paths by length descending (longest/most-specific first)
	// This ensures we match nested modules correctly (e.g., "gommod/teadep/example" before "gommod")
	// Empty path ("") will be last and acts as catch-all for files not in any module
	slices.SortFunc(modulePaths, func(a, b string) int {
		if len(a) == len(b) {
			return cmp.Compare(a, b) // Stable sort for same length
		}
		return cmp.Compare(len(b), len(a)) // Descending by length
	})

	// Initialize file lists for each fileset
	fssFiles = make([][]gitutils.File, len(cp.Filesets))
	for i := range fssFiles {
		fssFiles[i] = make([]gitutils.File, 0)
	}

	// Assign each file to the most specific (longest) matching module
	for _, file := range files {
		filepath = string(file.Filepath)
		fsIdx = -1 // Not yet assigned

		// Try to find the longest (most specific) matching module path
		for _, modPath = range modulePaths {
			if modPath == "" {
				// Empty path is catch-all, skip for now
				continue
			}

			// Check if file is within this module's directory
			prefix = modPath + string(os.PathSeparator)
			if filepath == modPath || strings.HasPrefix(filepath, prefix) {
				fsIdx = moduleToFileset[modPath]
				break // Found most specific match (due to length-sorted order)
			}
		}

		// If no specific module matched, assign to the empty-path fileset (typically index 0)
		if fsIdx == -1 {
			fsIdx = moduleToFileset[""]
		}

		fssFiles[fsIdx] = append(fssFiles[fsIdx], file)
	}

	// Reconcile files with existing intents in each fileset
	// This preserves intent assignments (commit/omit/ignore/exclude) from the saved plan
	// and assigns new files to "unspecified" intent
	for i := range cp.Filesets {
		cp.Filesets[i] = cp.reconcileFiles(cp.Filesets[i], fssFiles[i])
	}

end:
	return
}

// reconcileFiles reconciles the current state of changed files with the what
// previously saved in the commit plan.
func (cp *CommitPlanV1) reconcileFiles(fs PlanFilesetV1, modFiles []gitutils.File) (_ PlanFilesetV1) {

	// Get a map (map[relFilepath]intentSlug) of file and their intent with
	// file relPath as lookup key from the commit plan loaded from JSON file.
	fm := fs.filesMap()

	// indexLookup is map[intentSlug]int
	var indexLookup intentsIndexMap
	fs.Intents, indexLookup = newPlanIntentsV1(fs.intentFileCountsMap())
	// Now assign map[intentSlug][]relFilepath in filesMap back to the fileset
	for _, file := range modFiles {
		fp := string(file.Filepath)
		i, ok := indexLookup[fm[fp]]
		if !ok {
			for len(fs.Intents) <= i {
				fs.Intents = append(fs.Intents,
					NewPlanIntentV1(
						gomion.UnspecifiedIntent.Slug(),
						0,
					),
				)
			}
		}
		fs.Intents[i].Files = append(fs.Intents[i].Files, fp)
		fs.Intents[i].Statuses[fp] = file.Status
	}

	return fs
}

// loadFilesets loads all fileset in the repo and sorts by path
func (cp *CommitPlanV1) loadFilesets(_ context.Context, repoRoot dt.DirPath) (err error) {
	var entry dt.DirEntry
	var errs []error
	//var fileSets []PlanFilesetV1

	modsMap := dtx.ToLookupMap(cp.Filesets, func(fs PlanFilesetV1) dt.RelDirPath {
		return dt.RelDirPath(fs.RelPath)
	})

	_, ok := modsMap[""]
	if !ok {
		// Add the non-module fileset if we don't already have it
		cp.Filesets = append(cp.Filesets, NewPlanFilesetV1(""))
	}

	foundMods := make(map[relFilepath]struct{})
	// Add entry for the non-module fileset
	foundMods[""] = struct{}{}

	for entry, err = range repoRoot.Walk() {
		var modPath dt.RelDirPath

		if err != nil {
			errs = append(errs, err)
			continue
		}
		if entry.Entry == nil {
			// Check if this is a valid entry
			//TODO: can it ever not be?!?
			continue
		}

		// Currently we are only handling files and dirs
		// TODO: Handle symlink in future
		switch dt.PathSegment(entry.Entry.Name()) {
		case gitutils.DotGitPath, "node_modules":
			// TODO Add more entries to omit, and make configurable
			entry.SkipDir()
			continue
		case dt.PathSegment(goutils.GoModFile):
			// We want to record each go.mod file; carry on below the switch
		default:
			continue
		}

		// entry.Rel is the relative path from repoRoot to this file (e.g., "gommod/go.mod")
		// Get the directory part (e.g., "gommod")
		modPath = entry.Rel.Dir()

		if modPath == "." {
			// go.mod is at repo root
			modPath = ""
			cp.ModuleAtRoot = true
		}

		// Keep track of which ones we actually found (vs. the ones that were listed in
		// the JSON file.)
		foundMods[relFilepath(modPath)] = struct{}{}

		// Ensure module exists in plan
		_, exists := modsMap[modPath]
		if exists {
			continue
		}

		// Add any newly found modules
		cp.Filesets = append(cp.Filesets, NewPlanFilesetV1(string(modPath)))

	}
	err = CombineErrs(errs)
	if err != nil {
		goto end
	}

	//// Now remove any modules found in the JSON file but no longer in the file system
	//fileSets = make([]PlanFilesetV1, 0, len(cp.Filesets))
	//for _, fs := range cp.Filesets {
	//	if fs.numFiles() == 0 {
	//		continue
	//	}
	//	_, ok := foundMods[fs.RelPath]
	//	if !ok {
	//		continue
	//	}
	//	fileSets = append(fileSets, fs)
	//}
	//cp.Filesets = fileSets

end:
	return err
}

// loadFiles loads all changed files in the repo and returns slice of relative path modules
func (cp *CommitPlanV1) loadFiles(ctx context.Context, repoRoot dt.DirPath) (files []gitutils.File, err error) {
	var repo *gitutils.Repo
	var sm gitutils.FilesMap

	repo, err = gitutils.OpenRepo(ctx, repoRoot)
	if err != nil {
		goto end
	}

	sm, err = repo.FilesMap(ctx, nil)
	if err != nil {
		goto end
	}
	files = sm.Files()

end:
	return files, err
}

// Save persists commit plan using InfoStore to .git/info/gomion/commit-plan.json
func (cp *CommitPlanV1) Save(repoRoot dt.DirPath) (err error) {
	var exists bool
	var fp dt.Filepath
	var store *gitutils.InfoStore

	// Ensure .git/info/gomion directory exists
	//
	store = gitutils.NewInfoStore(repoRoot, gomion.CommitPlanFile)
	fp, err = store.GetFilepath()
	if err != nil {
		err = NewErr(gitutils.ErrFailedToGetGitInfoFilepath, repoRoot.ErrKV(), err)
		goto end
	}
	exists, err = fp.Dir().Exists()
	if err != nil {
		err = NewErr(dt.ErrDirNotExist, fp.Dir().ErrKV(), err)
		goto end
	}
	if !exists {
		err = fp.Dir().MkdirAll(0755)
		if err != nil {
			err = NewErr(dt.ErrFailedtoCreateDir, fp.Dir().ErrKV(), err)
			goto end
		}
	}

	cp.stripUnspecifiedIntents()
	cp.stripEmptyFilesets()

	err = store.SaveJSON(cp)

end:
	if err != nil {
		err = WithErr(err, ErrFailedToSaveCommitPlan, store.ErrKV())
	}
	return err
}

// stripEmptyFilesets removes any filesets with no files
func (cp *CommitPlanV1) stripEmptyFilesets() {
	fileSets := make([]PlanFilesetV1, 0, len(cp.Filesets))
	for _, fs := range cp.Filesets {
		if fs.numFiles() == 0 {
			continue
		}
		fileSets = append(fileSets, fs)
	}
	cp.Filesets = fileSets
}

// stripUnspecifiedIntents removes any intents that are unspecified
func (cp *CommitPlanV1) stripUnspecifiedIntents() {
	unspecifiedSlug := gomion.UnspecifiedIntent.Slug()
	for i, fs := range cp.Filesets {
		intents := make([]PlanIntentV1, 0, len(fs.Intents))
		for _, intent := range fs.Intents {
			if intent.Intent == unspecifiedSlug {
				continue
			}
			intents = append(intents, intent)
		}
		cp.Filesets[i].Intents = intents
	}
}

// SetVerificationState stores verification result for a module
func (cp *CommitPlanV1) SetVerificationState(modulePath string, passed bool, filesHash string, toolResults []ToolResultV1) {
	if cp.VerificationState == nil {
		cp.VerificationState = make(map[string]*VerificationStateV1)
	}
	cp.VerificationState[modulePath] = &VerificationStateV1{
		ModulePath:   modulePath,
		LastVerified: time.Now().Format(time.RFC3339),
		Passed:       passed,
		FilesHash:    filesHash,
		ToolResults:  toolResults,
	}
}

// GetVerificationState retrieves verification state for a module
func (cp *CommitPlanV1) GetVerificationState(modulePath string) *VerificationStateV1 {
	if cp.VerificationState == nil {
		return nil
	}
	return cp.VerificationState[modulePath]
}

// IsVerificationValid checks if verification passed and is not stale
func (cp *CommitPlanV1) IsVerificationValid(modulePath string, currentFilesHash string) bool {
	state := cp.GetVerificationState(modulePath)
	if state == nil {
		return false // No verification = invalid
	}
	if !state.Passed {
		return false // Verification failed = invalid
	}
	return state.FilesHash == currentFilesHash // Stale = invalid
}
