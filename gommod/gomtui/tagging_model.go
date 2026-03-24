package gomtui

import (
	"context"
	"fmt"
	"image/color"
	"log/slog"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teacrumbs"
	"github.com/mikeschinkel/go-tealeaves/teaguide"
	"github.com/mikeschinkel/go-tealeaves/teamodal"
	"github.com/mikeschinkel/go-tealeaves/teastatus"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gogit"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
	"golang.org/x/mod/semver"
)

// tagState tracks the current tagging state for this module
type tagState int

const (
	tagStateLoading tagState = iota // Data is being loaded
	tagStateReady                   // Data loaded, ready for user action
	tagStateCreated                 // Tag created locally (not yet pushed)
	tagStatePushed                  // Tag pushed to remote
	tagStateError                   // Error occurred
)

// activeModalKind tracks which choice modal was most recently opened.
// teamodal.ChoiceModel auto-closes on selection (sets IsOpen=false) before
// emitting ChoiceSelectedMsg, so we cannot rely on IsOpen() for dispatch.
type activeModalKind int

const (
	activeModalNone          activeModalKind = iota
	activeModalCreateTag                     // confirmTagModal
	activeModalUndoTag                       // confirmUndoModal
	activeModalBreaking                      // confirmBreakingModal
	activeModalBulk                          // confirmBulkModal
	activeModalVersionSelect                 // versionSelectModal
)

type tagLayoutMode int

const (
	tagLayoutSplit    tagLayoutMode = iota // metadata + separator + diff
	tagLayoutMetaOnly                      // metadata full height
	tagLayoutDiffOnly                      // diff full height
)

// TaggingModel manages the tagging workflow view.
// Left pane: tree with tags as top-level nodes ("Next Tag" first, then historical).
// Right pane: context-sensitive content based on selected node.
type TaggingModel struct {
	Keys    TaggingKeyMap
	Logger  *slog.Logger
	palette GomionPalette
	theme   teautils.Theme
	context context.Context

	// Dimensions
	terminalWidth  int
	terminalHeight int

	// UI components
	treePane         TaggingTreeModel // Left pane: tree view
	metadataContent  string           // Upper-right: rendered metadata content source
	metadataViewport viewport.Model   // Upper-right: scrollable metadata viewport
	diffViewport     viewport.Model   // Lower-right: diff content with its own viewport
	layoutMode       tagLayoutMode    // Tab cycles: split / metaOnly / diffOnly
	fullscreenDiff   bool             // l toggle: full-screen diff (no tree)
	hasDiffContent   bool             // True when diff content is available for current selection

	// Modals
	confirmTagModal       teamodal.ChoiceModel  // "Create tag v1.2.3?" confirmation
	resultModal           teamodal.ConfirmModel // Success/failure result modal
	confirmUndoModal      teamodal.ChoiceModel  // "Delete tag?" confirmation
	confirmBreakingModal  teamodal.ChoiceModel  // "Mark as breaking?" confirmation
	confirmBulkModal      teamodal.ChoiceModel  // "Apply to all commits?" bulk annotation confirmation
	versionSelectModal    teamodal.ChoiceModel  // Version selection chooser
	activeModal           activeModalKind       // Tracks which choice modal is awaiting selection
	pendingBreakingHash   string                // Hash of commit pending breaking annotation
	pendingBulkAnnotation CompatAnnotation      // Annotation to apply in bulk (set during bulk flow)

	// Data — loaded async on OnEnter
	baselineTag    string                        // Latest published semver tag
	commits        []gitutils.CommitLogEntry     // Commits since baseline tag
	tags           []string                      // Tags for this module
	versionSugg    goutils.VersionSuggestions    // Suggested next versions
	commitFindings goutils.CommitMessageFindings // Commit message analysis
	unifiedFinding goutils.FindingType           // Unified finding
	tagMessage     string                        // Auto-generated tag message (editable)

	// Module context
	repo       *gitutils.Repo
	modulePath dt.RelDirPath // Relative path from repo root ("" for root module)
	repoRoot   dt.DirPath    // Git repository root

	// Tagging state
	state           tagState
	createdTag      string // Name of the tag that was created (for undo)
	selectedVersion string // Currently selected version string

	// Diff stats (loaded with initial data)
	diffStats []gitutils.DiffStatEntry // Aggregate file stats for baseline..HEAD

	// Annotation persistence
	commitPlan *gompkg.CommitPlan // Commit plan for saving annotations

	// Diff caches (async loaded)
	commitDiffs map[string]string // Full commit diff, keyed by hash
	fileDiffs   map[string]string // Single-file diff, keyed by "hash:path"

	// Submodule dirs for path exclusion (root module only)
	subDirs []dt.PathSegments

	// Lazy loading indicator
	loadingWhat string // Status text while async loading ("Loading files...", "Loading commits...")

	// Error
	loadErr error

	// Key registry
	keyRegistry *teautils.KeyRegistry // Shared key registry for guide data derivation
}

// TaggingModelArgs contains parameters for creating a new TaggingModel
type TaggingModelArgs struct {
	Context     context.Context
	Logger      *slog.Logger
	Repo        *gitutils.Repo
	ModulePath  dt.RelDirPath
	Width       int
	Height      int
	CommitPlan  *gompkg.CommitPlan     // Commit plan for annotation persistence
	Palette     GomionPalette          // System + app color palette
	Theme       teautils.Theme         // Derived UI theme
	KeyRegistry *teautils.KeyRegistry  // Shared key registry for guide data derivation
}

// Ensure TaggingModel implements StackViewer and GuideDataProvider
var _ StackViewer = (*TaggingModel)(nil)
var _ GuideDataProvider = (*TaggingModel)(nil)

// NewTaggingModel creates a new tagging model
func NewTaggingModel(args TaggingModelArgs) (m TaggingModel) {
	var moduleLabel string
	if args.ModulePath.IsRoot() {
		moduleLabel = string(args.Repo.Root.Base())
	} else {
		moduleLabel = string(args.ModulePath)
	}
	m = TaggingModel{
		Keys:             DefaultTaggingKeyMap(),
		Logger:           args.Logger,
		palette:          args.Palette,
		theme:            args.Theme,
		context:          args.Context,
		repo:             args.Repo,
		modulePath:       args.ModulePath,
		repoRoot:         args.Repo.Root,
		terminalWidth:    args.Width,
		terminalHeight:   args.Height,
		state:            tagStateLoading,
		treePane:         NewTaggingTreeModel(args.Height-2, moduleLabel, args.Palette, args.Logger),
		metadataViewport: viewport.New(),
		diffViewport:     viewport.New(),
		commitPlan:       args.CommitPlan,
		commitDiffs:      make(map[string]string),
		fileDiffs:        make(map[string]string),
		keyRegistry:      args.KeyRegistry,
		confirmTagModal: teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
			ScreenWidth:  args.Width,
			ScreenHeight: args.Height,
			Title:        "Create Tag",
			Message:      "", // Set dynamically when opened
			Options: []teamodal.ChoiceOption{
				{Label: "Create", Hotkey: 'c', ID: "create"},
				{Label: "Cancel", Hotkey: 0, ID: "cancel"},
			},
			DefaultIndex: 0,
		}),
		resultModal: teamodal.NewOKModal("", &teamodal.ConfirmModelArgs{
			ScreenWidth:  args.Width,
			ScreenHeight: args.Height,
		}),
		confirmUndoModal: teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
			ScreenWidth:  args.Width,
			ScreenHeight: args.Height,
			Title:        "Delete Tag",
			Message:      "", // Set dynamically when opened
			Options: []teamodal.ChoiceOption{
				{Label: "Delete", Hotkey: 'd', ID: "delete"},
				{Label: "Cancel", Hotkey: 0, ID: "cancel"},
			},
			DefaultIndex: 1, // Cancel is default
		}),
		confirmBreakingModal: teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
			ScreenWidth:  args.Width,
			ScreenHeight: args.Height,
			Title:        "Mark as Breaking",
			Message:      "This will indicate a " + args.Palette.System.StatusError.Foreground().Bold(true).Render("breaking change") + " release.",
			Options: []teamodal.ChoiceOption{
				{Label: "Mark Breaking", Hotkey: 'b', ID: "breaking"},
				{Label: "Cancel", Hotkey: 0, ID: "cancel"},
			},
			DefaultIndex: 0,
		}),
	}

	m.metadataViewport.SetHorizontalStep(4)
	m.diffViewport.SetHorizontalStep(4)

	// Load saved annotations from commit plan
	m = m.loadAnnotationsFromCommitPlan()

	return m
}

// keyMeta retrieves a KeyMeta from the registry by identifier.
// Panics if the key is not registered (programming error).
func (m TaggingModel) keyMeta(id string) teautils.KeyMeta {
	meta, err := m.keyRegistry.Get(teautils.KeyIdentifier(id))
	if err != nil {
		panic(fmt.Sprintf("keyMeta: %s: %v", id, err))
	}
	return *meta
}

// Init implements tea.Model
func (m TaggingModel) Init() tea.Cmd {
	return m.loadDataCmd()
}

// loadDataCmd returns a tea.Cmd that loads all tagging data asynchronously
func (m TaggingModel) loadDataCmd() tea.Cmd {
	return func() tea.Msg {
		var baselineTag string
		var commits []gitutils.CommitLogEntry
		var tags []string
		var diffStats []gitutils.DiffStatEntry
		var versionSugg goutils.VersionSuggestions
		var commitFindings goutils.CommitMessageFindings
		var unifiedFinding goutils.FindingType
		var companions []companionData
		var subDirs []dt.PathSegments
		var err error
		var paths []string

		ctx := m.context

		// Discover submodule directories for path exclusion (needed before CommitsSinceTag)
		scope := gogit.ComputeModuleScope(m.modulePath, &gogit.FSScopeSource{
			RepoDir: m.repo.Root,
		})
		subDirs = scope.ExcludePaths

		// Find baseline tag for this module
		baselineTag, err = m.repo.FindBaselineTag(ctx, dt.PathSegments(m.modulePath))
		if err != nil {
			return taggingDataLoadedMsg{Err: err}
		}

		// Get commits since baseline tag, filtered by module path
		if !m.modulePath.IsRoot() {
			paths = []string{string(m.modulePath)}
		} else if len(subDirs) > 0 {
			// Root module: exclude submodule paths so commits that only
			// touch submodules aren't counted against the root.
			paths = []string{"."}
			for _, sd := range subDirs {
				paths = append(paths, ":!"+string(sd))
			}
		}

		if baselineTag != "" {
			commits, err = m.repo.CommitsSinceTag(ctx, baselineTag, paths)
			if err != nil {
				return taggingDataLoadedMsg{Err: err}
			}

			// Load aggregate diff stats for baseline..HEAD
			diffStats, err = m.repo.DiffStatRange(ctx, baselineTag, "HEAD", paths)
			if err != nil {
				// Non-fatal — we still have commits
				diffStats = nil
			}
		}

		// Load tags for this module
		tags, err = m.repo.Tags(ctx, m.modulePath)
		if err != nil {
			// Non-fatal — we still have commits
			tags = nil
		}

		// Analyze commit messages for signals
		commitFindings = goutils.AnalyzeCommitMessages(commits)

		// Unify findings (for now, only commit message signals available)
		unifiedFinding = goutils.UnifyFindings(commitFindings.Finding)

		// Suggest next versions based on baseline tag and findings
		if baselineTag != "" {
			isBreaking := unifiedFinding == goutils.FindingBreaking
			versionSugg, err = goutils.SuggestNextVersions(baselineTag, isBreaking)
			if err != nil {
				return taggingDataLoadedMsg{Err: err}
			}
		}

		// Discover and load companion module data
		companions = m.loadCompanionData(ctx, subDirs)

		return taggingDataLoadedMsg{
			BaselineTag:    baselineTag,
			Commits:        commits,
			Tags:           tags,
			DiffStats:      diffStats,
			VersionSugg:    versionSugg,
			CommitFindings: commitFindings,
			UnifiedFinding: unifiedFinding,
			Companions:     companions,
			SubDirs:        subDirs,
		}
	}
}

// loadCompanionData loads tagging state for companion modules identified by subDirs
func (m TaggingModel) loadCompanionData(ctx context.Context, subDirs []dt.PathSegments) (companions []companionData) {
	if len(subDirs) == 0 {
		return nil
	}

	companions = make([]companionData, 0, len(subDirs))
	for _, subDir := range subDirs {
		relPath := string(subDir)

		// Build full path relative to repo root for git operations
		fullPath := relPath
		if !m.modulePath.IsRoot() {
			fullPath = string(m.modulePath) + "/" + relPath
		}

		comp := companionData{RelPath: relPath}

		// Check dirty state (with sub-submodule exclusion)
		compScope := gogit.ComputeModuleScope(dt.RelDirPath(fullPath), &gogit.FSScopeSource{
			RepoDir: m.repo.Root,
		})
		counts, countErr := m.repo.StatusCounts(ctx, &gitutils.StatusArgs{
			Path:         dt.PathSegments(fullPath),
			ExcludePaths: compScope.ExcludePaths,
		})
		if countErr == nil && counts.Staged+counts.Unstaged+counts.Untracked > 0 {
			comp.State = CompanionDirty
			companions = append(companions, comp)
			continue
		}

		// Find companion's baseline tag
		compTag, tagErr := m.repo.FindBaselineTag(ctx, dt.PathSegments(fullPath))
		if tagErr != nil {
			compTag = ""
		}
		comp.Tag = compTag

		// Check for commits since tag
		if compTag != "" {
			compCommits, commitErr := m.repo.CommitsSinceTag(ctx, compTag, []string{fullPath})
			if commitErr == nil && len(compCommits) > 0 {
				comp.State = CompanionNotReleased
				comp.Commits = compCommits

				// Suggest version — strip module prefix to get clean semver
				cleanTag := compTag
				if idx := strings.LastIndex(compTag, "/v"); idx >= 0 {
					cleanTag = compTag[idx+1:]
				}
				compSugg, suggErr := goutils.SuggestNextVersions(cleanTag, false)
				if suggErr == nil && compSugg.Compatible != "" {
					comp.NextLabel = compSugg.Compatible
					if compSugg.Breaking != "" {
						comp.NextLabel += " or " + compSugg.Breaking
					}
				}
			} else {
				comp.State = CompanionReleased
			}
		} else {
			// No tag at all — treat as NOT_RELEASED if there are any commits
			compCommits, commitErr := m.repo.CommitsSinceTag(ctx, "", []string{fullPath})
			if commitErr == nil && len(compCommits) > 0 {
				comp.State = CompanionNotReleased
				comp.Commits = compCommits
				comp.NextLabel = "v0.1.0"
			} else {
				comp.State = CompanionReleased
			}
		}

		companions = append(companions, comp)
	}

	// Sort alphabetically
	sort.Slice(companions, func(i, j int) bool {
		return companions[i].RelPath < companions[j].RelPath
	})

	return companions
}

// Update implements tea.Model
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.terminalWidth = msg.Width
		m.terminalHeight = msg.Height
		m = m.updateLayout()

	case taggingDataLoadedMsg:
		m = m.handleDataLoaded(msg)

	case taggingFilesLoadedMsg:
		m = m.handleFilesLoaded(msg)

	case taggingTagCommitsLoadedMsg:
		m = m.handleTagCommitsLoaded(msg)

	case taggingCommitDiffLoadedMsg:
		m = m.handleCommitDiffLoaded(msg)

	case taggingFileDiffLoadedMsg:
		m = m.handleFileDiffLoaded(msg)

	case tagCreatedMsg:
		m = m.handleTagCreated(msg)
		if msg.Err != nil {
			m.resultModal = m.resultModal.WithMessage(fmt.Sprintf("Failed to create tag: %v", msg.Err))
		} else {
			m.resultModal = m.resultModal.WithMessage(fmt.Sprintf("Tag %s created successfully.", msg.TagName))
		}
		m.resultModal, cmd = m.resultModal.Open()
		cmds = append(cmds, cmd)

	case tagPushedMsg:
		m = m.handleTagPushed(msg)
		if msg.Err != nil {
			m.resultModal = m.resultModal.WithMessage(fmt.Sprintf("Failed to push tag: %v", msg.Err))
		} else {
			m.resultModal = m.resultModal.WithMessage(fmt.Sprintf("Tag %s pushed to remote.", msg.TagName))
		}
		m.resultModal, cmd = m.resultModal.Open()
		cmds = append(cmds, cmd)

	case tagDeletedMsg:
		m = m.handleTagDeleted(msg)

	case teamodal.ClosedMsg:
		// OK modal dismissed
		if m.resultModal.IsOpen() {
			m.resultModal, cmd = m.resultModal.Close()
			cmds = append(cmds, cmd)

			// After tag creation success result dismissed, offer to push
			if m.state == tagStateCreated {
				repoRoot := m.repo.Root
				tagVer := m.selectedVersion
				cmds = append(cmds, func() tea.Msg {
					return tagPushOfferMsg{
						repoRoot:     repoRoot,
						codeIsPushed: false, // Conservative: assume code not pushed
						tagVersion:   tagVer,
					}
				})
			}
			return m, tea.Batch(cmds...)
		}

	case teamodal.ChoiceSelectedMsg:
		m, cmd = m.handleChoiceMsg(msg)
		cmds = append(cmds, cmd)

	case teamodal.ChoiceCancelledMsg:
		m.activeModal = activeModalNone

	case tea.KeyPressMsg:
		// Delegate to modals first if open
		if m.confirmTagModal.IsOpen() {
			var updated tea.Model
			updated, cmd = m.confirmTagModal.Update(msg)
			m.confirmTagModal = updated.(teamodal.ChoiceModel)
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)
		}
		if m.resultModal.IsOpen() {
			var updated tea.Model
			updated, cmd = m.resultModal.Update(msg)
			m.resultModal = updated.(teamodal.ConfirmModel)
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)
		}
		if m.confirmUndoModal.IsOpen() {
			var updated tea.Model
			updated, cmd = m.confirmUndoModal.Update(msg)
			m.confirmUndoModal = updated.(teamodal.ChoiceModel)
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)
		}
		if m.confirmBreakingModal.IsOpen() {
			var updated tea.Model
			updated, cmd = m.confirmBreakingModal.Update(msg)
			m.confirmBreakingModal = updated.(teamodal.ChoiceModel)
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)
		}
		if m.confirmBulkModal.IsOpen() {
			var updated tea.Model
			updated, cmd = m.confirmBulkModal.Update(msg)
			m.confirmBulkModal = updated.(teamodal.ChoiceModel)
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)
		}
		if m.versionSelectModal.IsOpen() {
			var updated tea.Model
			updated, cmd = m.versionSelectModal.Update(msg)
			m.versionSelectModal = updated.(teamodal.ChoiceModel)
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)
		}

		// Annotation keys work regardless of which pane is focused
		switch {
		case key.Matches(msg, m.Keys.AnnotateBreaking):
			m, cmd = m.handleAnnotateBreaking()
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)

		case key.Matches(msg, m.Keys.AnnotateNonBreaking):
			m, cmd = m.handleAnnotateNonBreaking()
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)

		case key.Matches(msg, m.Keys.ClearAnnotation):
			m, cmd = m.handleClearAnnotation()
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)
		}

		// l toggles fullscreen diff
		if key.Matches(msg, m.Keys.ToggleLayout) {
			m = m.toggleFullscreenDiff()
			return m, nil
		}

		// Tab cycles layout: split → metaOnly → diffOnly → split
		if key.Matches(msg, m.Keys.CycleFocus) {
			m = m.cycleTabMode()
			return m, nil
		}

		// Fullscreen or right-pane-focused modes: scroll keys and esc
		if m.fullscreenDiff || m.layoutMode != tagLayoutSplit {
			m, cmd = m.handleRightPaneKey(msg)
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)
		}

		// Split mode: tree is navigable
		switch {
		case key.Matches(msg, m.Keys.Back):
			cmd = func() tea.Msg {
				return DrillUpMsg{}
			}
			return m, cmd

		case key.Matches(msg, m.Keys.CreateTag):
			m, cmd = m.initiateCreateTag()
			cmds = append(cmds, cmd)

		case key.Matches(msg, m.Keys.PushTag):
			m, cmd = m.initiatePushTag()
			cmds = append(cmds, cmd)

		case key.Matches(msg, m.Keys.ToggleHide):
			m = m.handleToggleHide()

		default:
			// Delegate to tree pane for navigation
			m.treePane, cmd = m.treePane.Update(msg)
			cmds = append(cmds, cmd)

			// Check if expansion triggered a lazy load
			lazyCmd := m.checkLazyLoads()
			if lazyCmd != nil {
				m.loadingWhat = m.lazyLoadDescription()
				cmds = append(cmds, lazyCmd)
			}

			// Check if focused node needs a diff loaded
			diffCmd := m.checkDiffLoads()
			if diffCmd != nil {
				cmds = append(cmds, diffCmd)
			}

			// Update context pane content
			m = m.updateContextContent()
		}
	}

	return m, tea.Batch(cmds...)
}

// handleDataLoaded processes the async data loading result
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleDataLoaded(msg taggingDataLoadedMsg) TaggingModel {
	if msg.Err != nil {
		m.state = tagStateError
		m.loadErr = msg.Err
		m.Logger.Error("TaggingModel: data loading failed", "error", msg.Err)
		return m
	}

	m.baselineTag = msg.BaselineTag
	m.commits = msg.Commits
	m.diffStats = msg.DiffStats
	m.subDirs = msg.SubDirs

	// Sort tags descending by semver (newest first) so findPreviousTag
	// and the tree display both work correctly.
	sort.Slice(msg.Tags, func(i, j int) bool {
		return semver.Compare(msg.Tags[i], msg.Tags[j]) > 0
	})
	m.tags = msg.Tags

	m.versionSugg = msg.VersionSugg
	m.commitFindings = msg.CommitFindings
	m.unifiedFinding = msg.UnifiedFinding
	m.state = tagStateReady

	// Select default version based on finding
	if m.unifiedFinding == goutils.FindingBreaking && m.versionSugg.Breaking != "" {
		m.selectedVersion = m.versionSugg.Breaking
	} else if m.versionSugg.Compatible != "" {
		m.selectedVersion = m.versionSugg.Compatible
	} else if m.versionSugg.Breaking != "" {
		m.selectedVersion = m.versionSugg.Breaking
	}

	// Generate tag message from commit list
	m.tagMessage = m.generateTagMessage()

	// Set data on tree pane and rebuild
	m.treePane = m.treePane.SetData(m.commits, m.tags, m.buildNextTagLabel())
	if len(msg.Companions) > 0 {
		m.treePane = m.treePane.SetCompanions(msg.Companions)
	}
	m = m.updateLayout()
	m = m.updateContextContent()

	m.Logger.Info("TaggingModel: data loaded",
		"baseline_tag", m.baselineTag,
		"commits", len(m.commits),
		"tags", len(m.tags),
		"finding", m.unifiedFinding,
		"selected_version", m.selectedVersion)

	return m
}

// handleFilesLoaded processes lazy-loaded files for a commit
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleFilesLoaded(msg taggingFilesLoadedMsg) TaggingModel {
	m.loadingWhat = ""
	if msg.Err != nil {
		m.Logger.Error("TaggingModel: files load failed", "hash", msg.CommitHash, "error", msg.Err)
		return m
	}
	m.treePane = m.treePane.SetCommitFiles(msg.CommitHash, msg.Files)
	return m
}

// handleTagCommitsLoaded processes lazy-loaded commits for a tag
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleTagCommitsLoaded(msg taggingTagCommitsLoadedMsg) TaggingModel {
	m.loadingWhat = ""
	if msg.Err != nil {
		m.Logger.Error("TaggingModel: tag commits load failed", "tag", msg.TagName, "error", msg.Err)
		return m
	}
	m.treePane = m.treePane.SetTagCommits(msg.TagName, msg.Commits)
	return m
}

// handleCommitDiffLoaded processes async-loaded commit diff
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleCommitDiffLoaded(msg taggingCommitDiffLoadedMsg) TaggingModel {
	if msg.Err != nil {
		m.Logger.Error("TaggingModel: commit diff load failed", "hash", msg.CommitHash, "error", msg.Err)
		m.commitDiffs[msg.CommitHash] = "Error loading diff"
		m = m.updateContextContent()
		return m
	}
	m.commitDiffs[msg.CommitHash] = msg.Diff
	m = m.updateContextContent()
	return m
}

// handleFileDiffLoaded processes async-loaded file diff
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleFileDiffLoaded(msg taggingFileDiffLoadedMsg) TaggingModel {
	var cacheKey string

	if msg.Err != nil {
		m.Logger.Error("TaggingModel: file diff load failed", "hash", msg.CommitHash, "path", msg.FilePath, "error", msg.Err)
		cacheKey = msg.CommitHash + ":" + msg.FilePath
		m.fileDiffs[cacheKey] = "Error loading diff"
		m = m.updateContextContent()
		return m
	}
	cacheKey = msg.CommitHash + ":" + msg.FilePath
	m.fileDiffs[cacheKey] = msg.Diff
	m = m.updateContextContent()
	return m
}

// loadCommitDiffCmd returns a tea.Cmd that loads the full diff for a commit
func (m TaggingModel) loadCommitDiffCmd(hash string) tea.Cmd {
	ctx := m.context
	repo := m.repo

	return func() tea.Msg {
		diff, err := repo.CommitDiff(ctx, hash)
		return taggingCommitDiffLoadedMsg{
			CommitHash: hash,
			Diff:       diff,
			Err:        err,
		}
	}
}

// loadFileDiffCmd returns a tea.Cmd that loads the diff for a single file in a commit
func (m TaggingModel) loadFileDiffCmd(hash, path string) tea.Cmd {
	ctx := m.context
	repo := m.repo

	return func() tea.Msg {
		diff, err := repo.CommitFileDiff(ctx, hash, path)
		return taggingFileDiffLoadedMsg{
			CommitHash: hash,
			FilePath:   path,
			Diff:       diff,
			Err:        err,
		}
	}
}

// handleTagCreated processes the tag creation result
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleTagCreated(msg tagCreatedMsg) TaggingModel {
	if msg.Err != nil {
		m.state = tagStateError
		m.loadErr = msg.Err
		return m
	}
	m.state = tagStateCreated
	m.createdTag = msg.TagName
	m.Logger.Info("TaggingModel: tag created", "tag", msg.TagName)
	return m
}

// handleTagPushed processes the tag push result
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleTagPushed(msg tagPushedMsg) TaggingModel {
	if msg.Err != nil {
		m.state = tagStateError
		m.loadErr = msg.Err
		return m
	}
	m.state = tagStatePushed
	m.Logger.Info("TaggingModel: tag pushed", "tag", msg.TagName)
	return m
}

// handleTagDeleted processes the tag deletion result
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleTagDeleted(msg tagDeletedMsg) TaggingModel {
	if msg.Err != nil {
		m.state = tagStateError
		m.loadErr = msg.Err
		return m
	}
	m.state = tagStateReady
	m.createdTag = ""
	m.Logger.Info("TaggingModel: tag deleted", "tag", msg.TagName, "remote", msg.Remote)
	return m
}

// handleChoiceMsg processes modal choice selections.
// Dispatches on activeModal (not IsOpen) because teamodal.ChoiceModel
// auto-closes on selection before emitting ChoiceSelectedMsg.
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleChoiceMsg(msg teamodal.ChoiceSelectedMsg) (TaggingModel, tea.Cmd) {
	modal := m.activeModal
	m.activeModal = activeModalNone

	switch modal {
	case activeModalCreateTag:
		if msg.Index == 0 { // "Create" chosen
			return m, m.createTagCmd()
		}

	case activeModalUndoTag:
		if msg.Index == 0 { // "Delete" chosen
			return m, m.deleteTagCmd()
		}

	case activeModalBreaking:
		if msg.Index == 0 { // "Mark Breaking" chosen
			if m.pendingBreakingHash == "bulk" {
				m.pendingBreakingHash = ""
				return m.applyBulkAnnotation(AnnotationBreaking)
			}
			if m.pendingBreakingHash != "" {
				m.treePane = m.treePane.SetAnnotation(m.pendingBreakingHash, AnnotationBreaking)
				m.treePane = m.treePane.RebuildTree()
				m = m.recalculateVersions()
				m = m.updateContextContent()
				m.pendingBreakingHash = ""
				return m.requestAnnotationSave()
			}
		}
		m.pendingBreakingHash = ""

	case activeModalBulk:
		if msg.Index == 0 { // "Confirm" chosen
			if m.pendingBulkAnnotation == AnnotationBreaking {
				// Chain to breaking confirmation modal
				m.pendingBreakingHash = "bulk"
				m.activeModal = activeModalBreaking
				var cmd tea.Cmd
				m.confirmBreakingModal, cmd = m.confirmBreakingModal.Open()
				return m, cmd
			}
			return m.applyBulkAnnotation(m.pendingBulkAnnotation)
		}

	case activeModalVersionSelect:
		if msg.OptionID == "cancel" {
			return m, nil
		}
		// User picked a version — set it and chain to confirmation
		m.selectedVersion = msg.OptionID
		m.tagMessage = m.generateTagMessage()
		m.treePane = m.treePane.SetNextTagLabel(m.buildNextTagLabel())
		return m.showCreateTagConfirmation()
	}

	return m, nil
}

// handleAnnotateBreaking handles the "b" key — mark commit as breaking
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleAnnotateBreaking() (TaggingModel, tea.Cmd) {
	var cmd tea.Cmd

	node := m.treePane.FocusedNode()
	if node == nil {
		return m, nil
	}
	data := node.Data()

	// Bulk flow: focused on Next Tag node
	if data.Kind == TNodeTag && data.IsNextTag {
		return m.initiateBulkAnnotation(AnnotationBreaking)
	}

	if data.Kind != TNodeCommit {
		return m, nil
	}
	if !m.treePane.FocusedNodeUnderNextTag() {
		return m, nil
	}

	// Single commit: show confirmation dialog
	m.pendingBreakingHash = data.CommitHash
	m.activeModal = activeModalBreaking
	m.confirmBreakingModal, cmd = m.confirmBreakingModal.Open()
	return m, cmd
}

// handleAnnotateNonBreaking handles the "n" key — mark commit as non-breaking
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleAnnotateNonBreaking() (TaggingModel, tea.Cmd) {
	node := m.treePane.FocusedNode()
	if node == nil {
		return m, nil
	}
	data := node.Data()

	// Bulk flow: focused on Next Tag node
	if data.Kind == TNodeTag && data.IsNextTag {
		return m.initiateBulkAnnotation(AnnotationNonBreaking)
	}

	if data.Kind != TNodeCommit {
		return m, nil
	}
	if !m.treePane.FocusedNodeUnderNextTag() {
		return m, nil
	}

	m.treePane = m.treePane.SetAnnotation(data.CommitHash, AnnotationNonBreaking)
	m.treePane = m.treePane.RebuildTree()
	m = m.recalculateVersions()
	m = m.updateContextContent()
	return m.requestAnnotationSave()
}

// handleClearAnnotation handles the "space" key — clear annotation
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleClearAnnotation() (TaggingModel, tea.Cmd) {
	node := m.treePane.FocusedNode()
	if node == nil {
		return m, nil
	}
	data := node.Data()

	// Bulk flow: focused on Next Tag node
	if data.Kind == TNodeTag && data.IsNextTag {
		return m.initiateBulkAnnotation(AnnotationUnknown)
	}

	if data.Kind != TNodeCommit {
		return m, nil
	}
	if !m.treePane.FocusedNodeUnderNextTag() {
		return m, nil
	}

	m.treePane = m.treePane.SetAnnotation(data.CommitHash, AnnotationUnknown)
	m.treePane = m.treePane.RebuildTree()
	m = m.recalculateVersions()
	m = m.updateContextContent()
	return m.requestAnnotationSave()
}

// initiateBulkAnnotation opens a confirmation modal for bulk annotation of all commits
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) initiateBulkAnnotation(annotation CompatAnnotation) (TaggingModel, tea.Cmd) {
	var cmd tea.Cmd
	var title string
	var message string

	count := len(m.commits)

	switch annotation {
	case AnnotationBreaking:
		title = "Mark All as Breaking"
		message = fmt.Sprintf("Mark all %d commits as breaking?", count)
	case AnnotationNonBreaking:
		title = "Mark All as Non-Breaking"
		message = fmt.Sprintf("Mark all %d commits as non-breaking?", count)
	default:
		title = "Clear All Annotations"
		message = fmt.Sprintf("Clear all %d annotations?", count)
	}

	m.pendingBulkAnnotation = annotation
	m.confirmBulkModal = teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
		ScreenWidth:  m.terminalWidth,
		ScreenHeight: m.terminalHeight,
		Title:        title,
		Message:      message,
		Options: []teamodal.ChoiceOption{
			{Label: "Confirm", Hotkey: 'y', ID: "confirm"},
			{Label: "Cancel", Hotkey: 0, ID: "cancel"},
		},
		DefaultIndex: 0,
	})
	m.activeModal = activeModalBulk
	m.confirmBulkModal, cmd = m.confirmBulkModal.Open()
	return m, cmd
}

// applyBulkAnnotation sets the given annotation on all commits under Next Tag
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) applyBulkAnnotation(annotation CompatAnnotation) (TaggingModel, tea.Cmd) {
	for _, commit := range m.commits {
		m.treePane = m.treePane.SetAnnotation(commit.Hash, annotation)
	}
	m.treePane = m.treePane.RebuildTree()
	m = m.recalculateVersions()
	m = m.updateContextContent()
	return m.requestAnnotationSave()
}

// loadAnnotationsFromCommitPlan loads saved annotations from the commit plan
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) loadAnnotationsFromCommitPlan() TaggingModel {
	if m.commitPlan == nil {
		return m
	}
	if m.commitPlan.TaggingState == nil {
		return m
	}

	modKey := string(m.modulePath)
	state := m.commitPlan.TaggingState[modKey]
	if state == nil {
		return m
	}

	for hash, annotStr := range state.Annotations {
		switch annotStr {
		case "breaking":
			m.treePane = m.treePane.SetAnnotation(hash, AnnotationBreaking)
		case "non-breaking":
			m.treePane = m.treePane.SetAnnotation(hash, AnnotationNonBreaking)
		}
	}

	return m
}

// syncAnnotationsToCommitPlan writes current annotations to the commit plan
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) syncAnnotationsToCommitPlan() TaggingModel {
	if m.commitPlan == nil {
		return m
	}

	modKey := string(m.modulePath)

	// Build annotations map (only non-unknown)
	annotations := make(map[string]string)
	for _, commit := range m.commits {
		annotation := m.treePane.GetAnnotation(commit.Hash)
		switch annotation {
		case AnnotationBreaking:
			annotations[commit.Hash] = "breaking"
		case AnnotationNonBreaking:
			annotations[commit.Hash] = "non-breaking"
		}
	}

	// Initialize TaggingState map if needed
	if m.commitPlan.TaggingState == nil {
		m.commitPlan.TaggingState = make(map[string]*gomcfg.TaggingStateV1)
	}

	if len(annotations) == 0 {
		// Remove state entry if no annotations
		delete(m.commitPlan.TaggingState, modKey)
	} else {
		m.commitPlan.TaggingState[modKey] = &gomcfg.TaggingStateV1{
			ModulePath:  modKey,
			Annotations: annotations,
		}
	}

	return m
}

// requestAnnotationSave syncs annotations to the commit plan and returns
// a tea.Cmd that triggers a debounced save via AppModel
func (m TaggingModel) requestAnnotationSave() (TaggingModel, tea.Cmd) {
	m = m.syncAnnotationsToCommitPlan()
	if m.commitPlan == nil {
		return m, nil
	}
	return m, func() tea.Msg {
		return requestDebouncedSaveMsg{
			repoRoot:   m.repoRoot,
			modRelPath: m.modulePath,
		}
	}
}

// handleToggleHide handles the "h/s" key — toggle hide annotated and non-taggable companions
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleToggleHide() TaggingModel {
	m.treePane = m.treePane.ToggleHideAnnotated()
	m.treePane = m.treePane.ToggleHideNonTaggable()
	m = m.updateContextContent()
	return m
}

// effectiveLayout returns the effective layout mode.
// When no diff content is available, forces tagLayoutMetaOnly
// (both split and diffOnly are pointless with an empty diff pane).
func (m TaggingModel) effectiveLayout() tagLayoutMode {
	if !m.hasDiffContent {
		return tagLayoutMetaOnly
	}
	return m.layoutMode
}

// cycleTabMode cycles layoutMode: split → metaOnly → diffOnly → split.
// Skips diffOnly when no diff content. Also exits fullscreen if active.
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) cycleTabMode() TaggingModel {
	m.fullscreenDiff = false

	switch m.layoutMode {
	case tagLayoutSplit:
		m.layoutMode = tagLayoutMetaOnly
	case tagLayoutMetaOnly:
		if m.hasDiffContent {
			m.layoutMode = tagLayoutDiffOnly
		} else {
			m.layoutMode = tagLayoutSplit
		}
	default:
		m.layoutMode = tagLayoutSplit
	}

	m = m.updateLayout()
	return m
}

// toggleFullscreenDiff toggles between the current tab view and full-screen diff.
// Only activates when diff content is available.
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) toggleFullscreenDiff() TaggingModel {
	if m.fullscreenDiff {
		m.fullscreenDiff = false
	} else if m.hasDiffContent {
		m.fullscreenDiff = true
	}
	m = m.updateLayout()
	return m
}

// activeViewport returns the viewport that should receive scroll keys
// based on current layout mode and fullscreen state.
func (m TaggingModel) activeViewportIsMeta() bool {
	return !m.fullscreenDiff && m.layoutMode == tagLayoutMetaOnly
}

// handleRightPaneKey handles key messages when in a scrollable mode
// (metaOnly, diffOnly, or fullscreen diff).
// Esc returns to split mode. Scroll keys delegate to the active viewport.
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) handleRightPaneKey(msg tea.KeyPressMsg) (TaggingModel, tea.Cmd) {
	var cmd tea.Cmd

	switch {
	case key.Matches(msg, m.Keys.Back):
		// Esc returns to split mode (tree navigable)
		m.fullscreenDiff = false
		m.layoutMode = tagLayoutSplit
		m = m.updateLayout()

	case key.Matches(msg, m.Keys.Home):
		if m.activeViewportIsMeta() {
			m.metadataViewport.GotoTop()
			m.metadataViewport.SetXOffset(0)
		} else {
			m.diffViewport.GotoTop()
			m.diffViewport.SetXOffset(0)
		}

	case key.Matches(msg, m.Keys.End):
		if m.activeViewportIsMeta() {
			m.metadataViewport.GotoBottom()
		} else {
			m.diffViewport.GotoBottom()
		}

	default:
		// Delegate scroll keys to the active viewport
		if m.activeViewportIsMeta() {
			m.metadataViewport, cmd = m.metadataViewport.Update(msg)
		} else {
			m.diffViewport, cmd = m.diffViewport.Update(msg)
		}
	}

	return m, cmd
}

// recalculateVersions recalculates version suggestions based on annotations
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) recalculateVersions() TaggingModel {
	// Compute unified finding from annotations + auto finding
	m.unifiedFinding = m.treePane.ComputeUnifiedFinding(m.commitFindings.Finding)

	// Recalculate version suggestions
	if m.baselineTag != "" {
		isBreaking := m.unifiedFinding == goutils.FindingBreaking
		versionSugg, err := goutils.SuggestNextVersions(m.baselineTag, isBreaking)
		if err == nil {
			m.versionSugg = versionSugg
		}
	}

	// Update selected version
	if m.unifiedFinding == goutils.FindingBreaking && m.versionSugg.Breaking != "" {
		m.selectedVersion = m.versionSugg.Breaking
	} else if m.versionSugg.Compatible != "" {
		m.selectedVersion = m.versionSugg.Compatible
	} else if m.versionSugg.Breaking != "" {
		m.selectedVersion = m.versionSugg.Breaking
	}

	// Update the "Next Tag" label to reflect the new version state
	m.treePane = m.treePane.SetNextTagLabel(m.buildNextTagLabel())

	return m
}

// buildNextTagLabel constructs the label for the "Next Tag" node based on version state.
// Shows both versions when undetermined, or the finalized version once determined.
func (m TaggingModel) buildNextTagLabel() string {
	hasCompatible := m.versionSugg.Compatible != ""
	hasBreaking := m.versionSugg.Breaking != ""

	// Both versions available — check if finalized
	if hasCompatible && hasBreaking {
		switch m.unifiedFinding {
		case goutils.FindingBreaking:
			return m.versionSugg.Breaking
		case goutils.FindingUserReviewedNonBreaking:
			return m.versionSugg.Compatible
		default:
			return m.versionSugg.Compatible + " or " + m.versionSugg.Breaking
		}
	}

	// Only one version available
	if hasCompatible {
		return m.versionSugg.Compatible
	}
	if hasBreaking {
		return m.versionSugg.Breaking
	}

	return ""
}

// buildVersionChoices builds the version selection options for non-breaking releases.
// Breaking releases skip version selection entirely (version is predetermined),
// so this is only called when all commits are classified non-breaking.
//
// When a baseline tag exists, patch is the floor with upward overrides offered.
// When no baseline tag exists (first-ever release), offers v0.0.1, v0.1.0, v1.0.0.
func (m TaggingModel) buildVersionChoices() []teamodal.ChoiceOption {
	var options []teamodal.ChoiceOption

	if m.baselineTag == "" {
		// First-ever release — hardcoded options
		options = []teamodal.ChoiceOption{
			{Label: "v0.0.1", ID: "v0.0.1"},
			{Label: "v0.1.0", ID: "v0.1.0"},
			{Label: "v1.0.0", ID: "v1.0.0"},
			{Label: "Cancel", ID: "cancel"},
		}
		goto end
	}

	// All non-breaking — patch is floor, offer upward overrides
	if m.versionSugg.Compatible != "" {
		options = append(options, teamodal.ChoiceOption{
			Label: m.versionSugg.Compatible + " (patch)",
			ID:    m.versionSugg.Compatible,
		})
	}
	if m.versionSugg.Breaking != "" {
		label := m.versionSugg.Breaking
		if semver.Major(m.baselineTag) == "v0" {
			label += " (minor)"
		} else {
			label += " (major)"
		}
		options = append(options, teamodal.ChoiceOption{
			Label: label,
			ID:    m.versionSugg.Breaking,
		})
	}
	// If v0.x and breaking != v1.0.0, offer v1.0.0 as additional option
	if semver.Major(m.baselineTag) == "v0" && m.versionSugg.Breaking != "v1.0.0" {
		options = append(options, teamodal.ChoiceOption{
			Label: "v1.0.0 (major)",
			ID:    "v1.0.0",
		})
	}

	options = append(options, teamodal.ChoiceOption{
		Label: "Cancel",
		ID:    "cancel",
	})

end:
	return options
}

// checkLazyLoads checks if the current focused node needs lazy loading
func (m TaggingModel) checkLazyLoads() tea.Cmd {
	// Check files for commit node
	hash, needed := m.treePane.NeedsFilesLoad()
	if needed {
		return m.loadFilesCmd(hash)
	}

	// Check commits for historical tag node
	tagName, needed := m.treePane.NeedsTagCommitsLoad()
	if needed {
		return m.loadTagCommitsCmd(tagName)
	}

	return nil
}

// lazyLoadDescription returns a status bar description for the current lazy load need
func (m TaggingModel) lazyLoadDescription() string {
	_, filesNeeded := m.treePane.NeedsFilesLoad()
	if filesNeeded {
		return "Loading files..."
	}
	_, tagNeeded := m.treePane.NeedsTagCommitsLoad()
	if tagNeeded {
		return "Loading commits..."
	}
	return ""
}

// checkDiffLoads checks if the focused node needs a diff loaded asynchronously
func (m TaggingModel) checkDiffLoads() tea.Cmd {
	node := m.treePane.FocusedNode()
	if node == nil {
		return nil
	}
	data := node.Data()

	switch data.Kind {
	case TNodeCommit:
		if data.CommitHash == "" {
			return nil
		}
		_, loaded := m.commitDiffs[data.CommitHash]
		if !loaded {
			return m.loadCommitDiffCmd(data.CommitHash)
		}
	case TNodeFile:
		if data.CommitHash == "" || data.FilePath == "" {
			return nil
		}
		cacheKey := data.CommitHash + ":" + data.FilePath
		_, loaded := m.fileDiffs[cacheKey]
		if !loaded {
			return m.loadFileDiffCmd(data.CommitHash, data.FilePath)
		}
	}

	return nil
}

// loadFilesCmd returns a tea.Cmd that loads files changed in a commit
func (m TaggingModel) loadFilesCmd(hash string) tea.Cmd {
	ctx := m.context
	repo := m.repo
	var paths []string
	if !m.modulePath.IsRoot() {
		paths = []string{string(m.modulePath)}
	} else if len(m.subDirs) > 0 {
		paths = []string{"."}
		for _, sd := range m.subDirs {
			paths = append(paths, ":!"+string(sd))
		}
	}

	return func() tea.Msg {
		files, err := repo.FilesChanged(ctx, gitutils.FilesChangedArgs{
			CommitHash: hash,
			Paths:      paths,
		})
		return taggingFilesLoadedMsg{
			CommitHash: hash,
			Files:      files,
			Err:        err,
		}
	}
}

// loadTagCommitsCmd returns a tea.Cmd that loads commits for a tag range
func (m TaggingModel) loadTagCommitsCmd(tagName string) tea.Cmd {
	ctx := m.context
	repo := m.repo
	tags := m.tags
	var paths []string
	if !m.modulePath.IsRoot() {
		paths = []string{string(m.modulePath)}
	} else if len(m.subDirs) > 0 {
		paths = []string{"."}
		for _, sd := range m.subDirs {
			paths = append(paths, ":!"+string(sd))
		}
	}

	return func() tea.Msg {
		// Find the previous tag to build the range
		prevTag := findPreviousTag(tags, tagName)
		if prevTag == "" {
			// First tag — no previous, return empty
			return taggingTagCommitsLoadedMsg{
				TagName: tagName,
				Commits: nil,
			}
		}

		commits, err := repo.CommitsBetweenTags(ctx, prevTag, tagName, paths)
		return taggingTagCommitsLoadedMsg{
			TagName: tagName,
			Commits: commits,
			Err:     err,
		}
	}
}

// initiateCreateTag starts the tag creation flow with a classification gate
// and version selection step before the final confirmation.
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) initiateCreateTag() (TaggingModel, tea.Cmd) {
	var cmd tea.Cmd
	var options []teamodal.ChoiceOption

	if m.state != tagStateReady {
		return m, nil
	}

	// Classification gate: block if unclassified commits remain AND no breaking
	// annotation exists. Once any commit is marked Breaking, the version floor
	// is determined — remaining unclassified commits cannot change the outcome.
	if !m.treePane.AllCommitsClassified() && !m.treePane.HasBreakingAnnotation() {
		m.resultModal = m.resultModal.WithTitle("Cannot Create Tag")
		m.resultModal = m.resultModal.WithMessage(
			"All commits must be classified as Breaking [B] or Non-Breaking [N] before creating a tag,\nunless at least one commit is already marked Breaking.",
		)
		m.resultModal, cmd = m.resultModal.Open()
		return m, cmd
	}

	// Breaking is predetermined — skip version selection, go straight to confirmation
	if m.treePane.HasBreakingAnnotation() {
		m.selectedVersion = m.versionSugg.Breaking
		m.tagMessage = m.generateTagMessage()
		m.treePane = m.treePane.SetNextTagLabel(m.buildNextTagLabel())
		return m.showCreateTagConfirmation()
	}

	// All non-breaking — offer version selection (patch floor, can override upward)
	options = m.buildVersionChoices()

	m.versionSelectModal = teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
		ScreenWidth:  m.terminalWidth,
		ScreenHeight: m.terminalHeight,
		Title:        "Select Version",
		Message:      fmt.Sprintf("Choose version for %s:", m.moduleDisplayName()),
		Options:      options,
		DefaultIndex: 0,
		Orientation:  teamodal.Vertical,
	})
	m.activeModal = activeModalVersionSelect
	m.versionSelectModal, cmd = m.versionSelectModal.Open()
	return m, cmd
}

// showCreateTagConfirmation opens the final "Create tag vX.Y.Z?" confirmation dialog.
// Called after version selection.
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) showCreateTagConfirmation() (TaggingModel, tea.Cmd) {
	var cmd tea.Cmd

	tagName := m.buildTagName()
	message := fmt.Sprintf("Create tag %s for %s?", tagName, m.moduleDisplayName())
	m.confirmTagModal = teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
		ScreenWidth:  m.terminalWidth,
		ScreenHeight: m.terminalHeight,
		Title:        "Create Tag",
		Message:      message,
		Options: []teamodal.ChoiceOption{
			{Label: "Create", Hotkey: 'c', ID: "create"},
			{Label: "Cancel", Hotkey: 0, ID: "cancel"},
		},
		DefaultIndex: 0,
	})
	m.activeModal = activeModalCreateTag
	m.confirmTagModal, cmd = m.confirmTagModal.Open()
	return m, cmd
}

// initiatePushTag starts the tag push flow
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) initiatePushTag() (TaggingModel, tea.Cmd) {
	if m.state != tagStateCreated {
		return m, nil
	}
	if m.createdTag == "" {
		return m, nil
	}

	return m, m.pushTagCmd()
}

// createTagCmd returns a tea.Cmd that creates the tag
func (m TaggingModel) createTagCmd() tea.Cmd {
	tagName := m.buildTagName()
	message := m.tagMessage
	ctx := m.context
	repo := m.repo

	return func() tea.Msg {
		err := repo.CreateTag(ctx, gitutils.CreateTagArgs{
			TagName: tagName,
			Message: message,
		})
		return tagCreatedMsg{
			TagName: tagName,
			Err:     err,
		}
	}
}

// pushTagCmd returns a tea.Cmd that pushes the tag
func (m TaggingModel) pushTagCmd() tea.Cmd {
	tagName := m.createdTag
	ctx := m.context
	repo := m.repo

	return func() tea.Msg {
		err := repo.PushTag(ctx, tagName)
		return tagPushedMsg{
			TagName: tagName,
			Err:     err,
		}
	}
}

// deleteTagCmd returns a tea.Cmd that deletes the created tag
func (m TaggingModel) deleteTagCmd() tea.Cmd {
	tagName := m.createdTag
	wasPushed := m.state == tagStatePushed
	ctx := m.context
	repo := m.repo

	return func() tea.Msg {
		// Delete local tag
		err := repo.DeleteTag(ctx, tagName)
		if err != nil {
			return tagDeletedMsg{TagName: tagName, Err: err}
		}

		// Delete remote tag if it was pushed
		if wasPushed {
			err = repo.DeleteRemoteTag(ctx, tagName)
			return tagDeletedMsg{TagName: tagName, Remote: true, Err: err}
		}

		return tagDeletedMsg{TagName: tagName}
	}
}

// View implements tea.Model
// View implements tea.Model (FOLLOWS ClearPath)
func (m TaggingModel) View() (result tea.View) {
	var body string
	var contentHeight int
	var view string

	contentHeight = m.terminalHeight - 2 // 1 for breadcrumbs, 1 for status bar

	body = m.viewBody(contentHeight)
	if body == "" {
		result = tea.NewView("Terminal too narrow")
		goto end
	}

	// Overlay modals if open
	view = body
	if m.confirmTagModal.IsOpen() {
		view = m.confirmTagModal.OverlayModal(view)
	}
	if m.resultModal.IsOpen() {
		view = m.resultModal.OverlayModal(view)
	}
	if m.confirmUndoModal.IsOpen() {
		view = m.confirmUndoModal.OverlayModal(view)
	}
	if m.confirmBreakingModal.IsOpen() {
		view = m.confirmBreakingModal.OverlayModal(view)
	}
	if m.confirmBulkModal.IsOpen() {
		view = m.confirmBulkModal.OverlayModal(view)
	}
	if m.versionSelectModal.IsOpen() {
		view = m.versionSelectModal.OverlayModal(view)
	}

	result = tea.NewView(view)

end:
	return result
}

// viewBody renders the main body content (fullscreen diff or split panes).
// Returns empty string if terminal is too narrow.
func (m TaggingModel) viewBody(contentHeight int) (body string) {
	var leftPane string
	var rightPane string
	var leftWidth int
	var rightWidth int

	if m.fullscreenDiff {
		body = m.renderFullscreenDiff(m.terminalWidth, contentHeight)
		goto end
	}

	// Left pane: auto-sized by tree content, with minimum width
	leftWidth = m.treePane.LayoutWidth() + 4 // +4 for border(2) + padding(2)
	if leftWidth < 30 {
		leftWidth = 30
	}
	if leftWidth > m.terminalWidth*3/5 {
		leftWidth = m.terminalWidth * 3 / 5
	}
	rightWidth = m.terminalWidth - leftWidth

	if rightWidth < 10 {
		goto end
	}

	// Left pane: tree view
	leftPane = m.renderLeftPane(leftWidth, contentHeight)

	// Right pane: context-sensitive content
	rightPane = m.renderRightPane(rightWidth, contentHeight)

	body = lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)

end:
	return body
}

// renderLeftPane renders the left pane with the tree view
func (m TaggingModel) renderLeftPane(width, height int) string {
	var content string
	var borderColor color.Color

	promptStyle := m.palette.System.AccentAlt.Foreground().Bold(true)

	borderColor = m.palette.System.Border
	if m.layoutMode == tagLayoutSplit {
		borderColor = m.palette.System.FocusBorder
	}

	style := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(width).
		Height(height).
		Padding(0, 1)

	if m.state == tagStateLoading {
		return style.Render("Loading...")
	}

	content = promptStyle.Render("Assign Release Tag:") + "\n" + m.treePane.View().Content
	return style.Render(content)
}

// renderRightPane renders the right pane based on effective layout mode.
// Split mode uses a connected separator (├──┤) between metadata and diff.
func (m TaggingModel) renderRightPane(width, height int) string {
	if m.state == tagStateLoading {
		style := lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(m.palette.System.Border).
			Width(width).
			Height(height).
			Padding(0, 1)
		return style.Render("Loading...")
	}

	switch m.effectiveLayout() {
	case tagLayoutMetaOnly:
		return m.renderRightPaneMetaOnly(width, height)
	case tagLayoutDiffOnly:
		return m.renderRightPaneDiffOnly(width, height)
	default:
		return m.renderRightPaneSplit(width, height)
	}
}

// renderRightPaneMetaOnly renders metadata at full height with a rounded border.
// Cyan border only when the user explicitly chose metaOnly (Tab);
// gray when forced by effectiveLayout() because there is no diff content.
func (m TaggingModel) renderRightPaneMetaOnly(width, height int) string {
	var borderColor color.Color

	borderColor = m.palette.System.Border
	if m.layoutMode == tagLayoutMetaOnly {
		borderColor = m.palette.System.FocusBorder
	}

	style := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(width).
		Height(height).
		MaxHeight(height).
		Padding(0, 1)
	return style.Render(m.metadataViewport.View())
}

// renderRightPaneDiffOnly renders diff at full height with a rounded border.
// Cyan border: this mode means the diff pane is the active scrollable pane.
func (m TaggingModel) renderRightPaneDiffOnly(width, height int) string {
	borderColor := m.palette.System.FocusBorder

	style := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(width).
		Height(height).
		MaxHeight(height).
		Padding(0, 1)
	return style.Render(m.diffViewport.View())
}

// renderRightPaneSplit renders metadata (top) + connected separator + diff (bottom).
// Both boxes are rendered with full RoundedBorder, then the metadata bottom border
// and diff top border are stripped and replaced with a connected ├──┤ separator.
func (m TaggingModel) renderRightPaneSplit(width, height int) string {
	var metaRendered string
	var diffRendered string
	var separator string
	var metaBorderColor color.Color
	var diffBorderColor color.Color
	var metaHeight int
	var diffHeight int
	var metaLines []string
	var diffLines []string

	// Each full box has 2 border lines; we strip one from each and add 1 separator.
	// Net: metaHeight + diffHeight - 1 = height → diffHeight = height - metaHeight + 1
	metaLineCount := strings.Count(m.metadataContent, "\n") + 1
	metaHeight = metaLineCount + 2 // +2 for top+bottom border
	maxMetaHeight := height * 2 / 5
	if metaHeight > maxMetaHeight {
		metaHeight = maxMetaHeight
	}
	if metaHeight < 3 {
		metaHeight = 3
	}
	diffHeight = height - metaHeight + 1
	if diffHeight < 3 {
		diffHeight = 3
		metaHeight = height - diffHeight + 1
	}

	// Render metadata with full rounded border (gray: tree is active in split mode)
	metaBorderColor = m.palette.System.Border
	metaStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(metaBorderColor).
		Width(width).
		Height(metaHeight).
		Padding(0, 1)
	metaRendered = metaStyle.Render(m.metadataViewport.View())

	// Render diff with full rounded border (gray: tree is active in split mode)
	diffBorderColor = m.palette.System.Border
	diffStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(diffBorderColor).
		Width(width).
		Height(diffHeight).
		Padding(0, 1)
	diffRendered = diffStyle.Render(m.diffViewport.View())

	// Strip metadata bottom border (last line) and diff top border (first line)
	metaLines = strings.Split(metaRendered, "\n")
	diffLines = strings.Split(diffRendered, "\n")
	metaLines = metaLines[:len(metaLines)-1]
	diffLines = diffLines[1:]

	// Insert connected separator (always gray)
	sepStyle := m.palette.System.Border.Foreground()
	separator = sepStyle.Render("├" + strings.Repeat("─", width-2) + "┤")

	return strings.Join(metaLines, "\n") + "\n" + separator + "\n" + strings.Join(diffLines, "\n")
}

// renderFullscreenDiff renders the diff viewport full-screen (no tree, no metadata).
func (m TaggingModel) renderFullscreenDiff(width, height int) string {
	style := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(m.palette.System.FocusBorder).
		Width(width).
		Height(height).
		MaxHeight(height).
		Padding(0, 1)
	return style.Render(m.diffViewport.View())
}

// updateContextContent updates the right pane based on the focused node.
// Sets both metadataContent (upper-right) and diffViewport (lower-right).
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) updateContextContent() TaggingModel {
	var metadata string
	var diff string

	node := m.treePane.FocusedNode()
	if node == nil {
		metadata, diff = m.renderModuleInfoContent()
	} else {
		data := node.Data()
		switch data.Kind {
		case TNodeRoot:
			metadata, diff = m.renderModuleInfoContent()
		case TNodeTag:
			if data.IsNextTag {
				metadata, diff = m.renderNextTagContent()
			} else {
				metadata, diff = m.renderTagNodeContent(data)
			}
		case TNodeCommit:
			metadata, diff = m.renderCommitContent(data, node)
		case TNodeFile:
			metadata, diff = m.renderFileContent(data)
		default:
			metadata, diff = m.renderModuleInfoContent()
		}
	}

	m.metadataContent = metadata
	m.hasDiffContent = diff != ""
	m.metadataViewport.SetContent(metadata)
	m.metadataViewport.GotoTop()
	m.metadataViewport.SetXOffset(0)
	m.diffViewport.SetContent(strings.ReplaceAll(diff, "\t", "    "))
	m.diffViewport.GotoTop()
	m.diffViewport.SetXOffset(0)

	// Reset to split if current mode shows a pane with no content
	if !m.hasDiffContent && m.layoutMode == tagLayoutDiffOnly {
		m.layoutMode = tagLayoutSplit
	}
	if !m.hasDiffContent && m.fullscreenDiff {
		m.fullscreenDiff = false
	}

	m = m.updateLayout()
	return m
}

// renderModuleInfoContent renders the default module info summary (shown for "Next Tag").
// Returns (metadata, diff) where diff is always empty for module info.
func (m TaggingModel) renderModuleInfoContent() (string, string) {
	var sb strings.Builder

	titleStyle := m.palette.System.AccentAlt.Foreground().Bold(true)
	labelStyle := m.palette.System.TextMuted.Foreground()
	valueStyle := m.palette.System.Accent.Foreground()
	selectedStyle := m.palette.System.Accent.Foreground().Bold(true)

	// Module
	sb.WriteString(titleStyle.Render("Module"))
	sb.WriteString("\n")
	sb.WriteString(labelStyle.Render("  " + m.moduleDisplayName()))
	sb.WriteString("\n\n")

	// Latest Tag
	sb.WriteString(titleStyle.Render("Latest Tag"))
	sb.WriteString("\n")
	if m.baselineTag == "" {
		sb.WriteString(labelStyle.Render("  (no tags)"))
	} else {
		sb.WriteString("  ")
		sb.WriteString(valueStyle.Render(m.baselineTag))
	}
	sb.WriteString("\n")
	sb.WriteString(labelStyle.Render(fmt.Sprintf("  %d commits since tag", len(m.commits))))
	sb.WriteString("\n\n")

	// Status
	sb.WriteString(titleStyle.Render("Status"))
	sb.WriteString("\n  ")
	m.renderFindingIndicator(&sb)
	sb.WriteString("\n\n")

	// Version
	sb.WriteString(titleStyle.Render("Version"))
	sb.WriteString("\n")
	if m.selectedVersion != "" {
		sb.WriteString("  ")
		sb.WriteString(selectedStyle.Render(m.selectedVersion))
		sb.WriteString("\n")
	}
	if m.versionSugg.Compatible != "" && m.versionSugg.Compatible != m.selectedVersion {
		sb.WriteString(labelStyle.Render(fmt.Sprintf("  Compatible: %s", m.versionSugg.Compatible)))
		sb.WriteString("\n")
	}
	if m.versionSugg.Breaking != "" && m.versionSugg.Breaking != m.selectedVersion {
		sb.WriteString(labelStyle.Render(fmt.Sprintf("  Breaking:   %s", m.versionSugg.Breaking)))
		sb.WriteString("\n")
	}
	sb.WriteString("\n")

	// Actions
	m.renderActionsContent(&sb)

	return sb.String(), ""
}

// renderNextTagContent renders the "Next Tag" summary content.
// Shows version info, change stats, signals, commit list, and file stats.
// Returns (metadata, "") — no diff for this node.
func (m TaggingModel) renderNextTagContent() (string, string) {
	var sb strings.Builder
	var totalIns int
	var totalDel int
	var annotatedCount int
	var otherCount int

	titleStyle := m.palette.System.AccentAlt.Foreground().Bold(true)
	labelStyle := m.palette.System.TextMuted.Foreground()
	valueStyle := m.palette.System.Accent.Foreground()
	selectedStyle := m.palette.System.Accent.Foreground().Bold(true)
	hashStyle := m.palette.System.StatusWarn.Foreground()

	// Header — "Next Tag" with version(s)
	sb.WriteString(titleStyle.Render("Next Tag"))
	if m.selectedVersion != "" {
		sb.WriteString(" — ")
		sb.WriteString(selectedStyle.Render(m.buildNextTagLabel()))
	}
	sb.WriteString("\n")

	// Baseline
	sb.WriteString(labelStyle.Render("Baseline:  "))
	if m.baselineTag == "" {
		sb.WriteString(labelStyle.Render("(no tags)"))
	} else {
		sb.WriteString(valueStyle.Render(m.baselineTag))
	}
	sb.WriteString("\n")

	// Status
	sb.WriteString(labelStyle.Render("Status:    "))
	m.renderFindingIndicator(&sb)
	sb.WriteString("\n\n")

	// Changes section
	sb.WriteString(titleStyle.Render("Changes"))
	sb.WriteString("\n")
	for _, ds := range m.diffStats {
		totalIns += ds.Insertions
		totalDel += ds.Deletions
	}
	sb.WriteString(fmt.Sprintf("  %d commits, %d files changed\n",
		len(m.commits), len(m.diffStats)))
	if len(m.diffStats) > 0 {
		addStyle := m.palette.System.Accent.Foreground()
		delStyle := m.palette.System.StatusError.Foreground()
		sb.WriteString("  ")
		sb.WriteString(addStyle.Render(fmt.Sprintf("+%d", totalIns)))
		sb.WriteString(" ")
		sb.WriteString(delStyle.Render(fmt.Sprintf("-%d", totalDel)))
		sb.WriteString(" lines\n")
	}
	sb.WriteString("\n")

	// Signals section
	sb.WriteString(titleStyle.Render("Signals"))
	sb.WriteString("\n")
	otherCount = m.commitFindings.TotalCommits -
		m.commitFindings.FeatCount -
		m.commitFindings.FixCount -
		m.commitFindings.BreakingCount
	sb.WriteString(fmt.Sprintf("  %d feat · %d fix · %d breaking · %d other\n",
		m.commitFindings.FeatCount,
		m.commitFindings.FixCount,
		m.commitFindings.BreakingCount,
		otherCount))

	// Review progress
	for _, commit := range m.commits {
		annotation := m.treePane.GetAnnotation(commit.Hash)
		if annotation != AnnotationUnknown {
			annotatedCount++
		}
	}
	sb.WriteString(fmt.Sprintf("  Reviewed: %d of %d\n", annotatedCount, len(m.commits)))
	sb.WriteString("\n")

	// Commits section
	sb.WriteString(titleStyle.Render("Commits"))
	sb.WriteString("\n")
	for _, commit := range m.commits {
		shortHash := commit.Hash
		if len(shortHash) > 7 {
			shortHash = shortHash[:7]
		}
		annotation := m.treePane.GetAnnotation(commit.Hash)
		prefix := annotationPrefix(m.palette.System, annotation)
		signal := goutils.ClassifyCommitSubject(commit.Subject)
		subjectStyle := commitSignalStyle(m.palette.System, signal)

		sb.WriteString("  ")
		sb.WriteString(prefix)
		sb.WriteString(" ")
		sb.WriteString(hashStyle.Render(shortHash))
		sb.WriteString(" ")
		sb.WriteString(subjectStyle.Render(commit.Subject))
		sb.WriteString("\n")
	}
	sb.WriteString("\n")

	// Files section — three columns: +ins (right-aligned), -del (right-aligned), path
	if len(m.diffStats) > 0 {
		var maxInsWidth int
		var maxDelWidth int

		addStyle := m.palette.System.Accent.Foreground()
		delStyle := m.palette.System.StatusError.Foreground()

		// Compute column widths from longest formatted number
		for _, ds := range m.diffStats {
			insStr := fmt.Sprintf("+%d", ds.Insertions)
			delStr := fmt.Sprintf("-%d", ds.Deletions)
			if len(insStr) > maxInsWidth {
				maxInsWidth = len(insStr)
			}
			if len(delStr) > maxDelWidth {
				maxDelWidth = len(delStr)
			}
		}

		sb.WriteString(titleStyle.Render("Files"))
		sb.WriteString("\n")
		for _, ds := range m.diffStats {
			insStr := fmt.Sprintf("+%d", ds.Insertions)
			delStr := fmt.Sprintf("-%d", ds.Deletions)
			sb.WriteString("  ")
			sb.WriteString(addStyle.Render(fmt.Sprintf("%*s", maxInsWidth, insStr)))
			sb.WriteString(" ")
			sb.WriteString(delStyle.Render(fmt.Sprintf("%*s", maxDelWidth, delStr)))
			sb.WriteString("  ")
			sb.WriteString(labelStyle.Render(ds.Path))
			sb.WriteString("\n")
		}
	}

	return sb.String(), ""
}

// renderFindingIndicator renders the finding indicator text
func (m TaggingModel) renderFindingIndicator(sb *strings.Builder) {
	switch m.unifiedFinding {
	case goutils.FindingBreaking:
		style := m.palette.System.StatusError.Foreground().Bold(true)
		sb.WriteString(style.Render("Breaking changes found"))
	case goutils.FindingUserReviewedNonBreaking:
		style := m.palette.System.Accent.Foreground().Bold(true)
		sb.WriteString(style.Render("No breaking changes"))
	case goutils.FindingNoChanges:
		sb.WriteString(m.palette.System.TextMuted.Render("No changes"))
	case goutils.FindingLikelyCompatible, goutils.FindingMaybeCompatible, goutils.FindingUnknown:
		sb.WriteString(m.palette.System.StatusWarn.Render("Backward compatibility uncertain"))
	default:
		sb.WriteString("—")
	}
}

// renderActionsContent renders the actions section
func (m TaggingModel) renderActionsContent(sb *strings.Builder) {
	titleStyle := m.palette.System.AccentAlt.Foreground().Bold(true)
	hintStyle := m.palette.System.TextMuted.Foreground()

	sb.WriteString(titleStyle.Render("Actions"))
	sb.WriteString("\n")

	switch m.state {
	case tagStateReady:
		if m.selectedVersion != "" {
			sb.WriteString(hintStyle.Render("  [t] Create tag"))
			sb.WriteString("\n")
		}
	case tagStateCreated:
		sb.WriteString(hintStyle.Render("  [p] Push tag to remote"))
		sb.WriteString("\n")
		sb.WriteString(hintStyle.Render("  [u] Undo tag"))
		sb.WriteString("\n")
	case tagStatePushed:
		sb.WriteString(hintStyle.Render("  Tag pushed!"))
		sb.WriteString("\n")
	}
}

// renderCommitContent renders detail for a commit node.
// Returns (metadata, diff) as separate strings.
func (m TaggingModel) renderCommitContent(data *TaggingNodeData, node *TaggingNode) (string, string) {
	var sb strings.Builder
	var diffStr string

	labelStyle := m.palette.System.TextMuted.Foreground()
	subjectStyle := m.palette.System.StatusWarn.Foreground().Bold(true)
	valueStyle := m.palette.System.TextSecondary.Foreground()
	whiteStyle := m.palette.System.TextPrimary.Foreground()

	sb.WriteString(labelStyle.Render("Commit"))
	sb.WriteString("\n\n")

	// Find the commit entry for full details
	for _, commit := range m.commits {
		if commit.Hash != data.CommitHash {
			continue
		}

		// Subject — featured field, orange
		sb.WriteString("  ")
		sb.WriteString(subjectStyle.Render(commit.Subject))
		sb.WriteString("\n\n")

		// Date — formatted nicely
		if commit.AuthorDate != "" {
			sb.WriteString(labelStyle.Render("  Date: "))
			sb.WriteString(valueStyle.Render(formatCommitDate(commit.AuthorDate)))
			sb.WriteString("\n")
		}

		// Hash — below Date, white text
		sb.WriteString(labelStyle.Render("  Hash: "))
		sb.WriteString(whiteStyle.Render(data.CommitHash))
		sb.WriteString("\n")

		// Signal — grouped with Status, separated from Hash by blank line
		if data.Signal != goutils.CommitSignalNone {
			sb.WriteString("\n")
			sb.WriteString(labelStyle.Render("  Signal: "))
			signalStyle := commitSignalStyle(m.palette.System, data.Signal)
			sb.WriteString(signalStyle.Render(string(data.Signal)))
			sb.WriteString("\n")
		}

		// Status (annotation) — grouped with Signal, same color as Signal value
		if isUnderNextTag(node) {
			if data.Signal == goutils.CommitSignalNone {
				sb.WriteString("\n")
			}
			sb.WriteString(labelStyle.Render("  Status: "))
			sb.WriteString(annotationDescription(m.palette.System, data.Annotation, data.Signal))
			sb.WriteString("\n")
		}

		// Body
		if commit.Body != "" {
			sb.WriteString("\n")
			sb.WriteString(labelStyle.Render("  Body:"))
			sb.WriteString("\n")
			bodyLines := strings.Split(commit.Body, "\n")
			for _, line := range bodyLines {
				sb.WriteString(valueStyle.Render("    " + line))
				sb.WriteString("\n")
			}
		}

		break
	}

	// Diff — separate string for lower-right pane
	diff, loaded := m.commitDiffs[data.CommitHash]
	if !loaded {
		diffStr = labelStyle.Render("Loading diff...")
	} else if diff != "" {
		diffStr = m.renderColoredDiff(diff)
	}

	return sb.String(), diffStr
}

// formatCommitDate parses an ISO 8601 date and formats it as "Feb 24, 2026 — 7:05pm"
func formatCommitDate(isoDate string) string {
	t, err := time.Parse(time.RFC3339, isoDate)
	if err != nil {
		return isoDate
	}
	return t.Format("Jan 2, 2006 — 3:04pm")
}

// annotationDescription returns descriptive text for a commit annotation.
// Uses the commit's signal type to determine the text color.
func annotationDescription(sp teautils.SystemPalette, annotation CompatAnnotation, signal goutils.CommitSignalType) string {
	style := commitSignalStyle(sp, signal)
	switch annotation {
	case AnnotationBreaking:
		return style.Render("Breaking changes found") + " " + annotationPrefix(sp, AnnotationBreaking)
	case AnnotationNonBreaking:
		return style.Render("No breaking changes") + " " + annotationPrefix(sp, AnnotationNonBreaking)
	default:
		return style.Render("Breaking changes uncertain") + " " + annotationPrefix(sp, AnnotationUnknown)
	}
}

// renderColoredDiff renders a unified diff with basic syntax coloring.
// No Width or Background is applied so lines stay their natural length
// and horizontal scrolling via TruncateLeft works correctly.
// Background is applied by the right pane container style instead.
func (m TaggingModel) renderColoredDiff(diff string) string {
	addStyle := m.palette.System.Accent.Foreground()
	delStyle := m.palette.System.StatusError.Foreground()
	hunkStyle := m.palette.System.TextMuted.Foreground()
	headerStyle := m.palette.System.AccentAlt.Foreground().Bold(true)

	var sb strings.Builder
	for _, line := range strings.Split(diff, "\n") {
		switch {
		case strings.HasPrefix(line, "+++ ") || strings.HasPrefix(line, "--- "):
			sb.WriteString(headerStyle.Render(line))
		case strings.HasPrefix(line, "@@"):
			sb.WriteString(hunkStyle.Render(line))
		case strings.HasPrefix(line, "+"):
			sb.WriteString(addStyle.Render(line))
		case strings.HasPrefix(line, "-"):
			sb.WriteString(delStyle.Render(line))
		case strings.HasPrefix(line, "diff --git"):
			sb.WriteString(headerStyle.Render(line))
		case strings.HasPrefix(line, "index "):
			sb.WriteString(hunkStyle.Render(line))
		default:
			sb.WriteString(line)
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// renderFileContent renders detail for a file node.
// Returns (metadata, diff) as separate strings.
func (m TaggingModel) renderFileContent(data *TaggingNodeData) (string, string) {
	var sb strings.Builder
	var diffStr string

	titleStyle := m.palette.System.AccentAlt.Foreground().Bold(true)
	labelStyle := m.palette.System.TextMuted.Foreground()
	valueStyle := m.palette.System.TextSecondary.Foreground()
	hashStyle := m.palette.System.StatusWarn.Foreground()

	sb.WriteString(titleStyle.Render("File"))
	sb.WriteString("\n\n")

	sb.WriteString(labelStyle.Render("  Path: "))
	sb.WriteString(valueStyle.Render(data.FilePath))
	sb.WriteString("\n")

	if data.CommitHash != "" {
		shortHash := data.CommitHash
		if len(shortHash) > 7 {
			shortHash = shortHash[:7]
		}
		sb.WriteString(labelStyle.Render("  Commit: "))
		sb.WriteString(hashStyle.Render(shortHash))
		sb.WriteString(labelStyle.Render(" ("))
		sb.WriteString(hashStyle.Render(data.CommitHash))
		sb.WriteString(labelStyle.Render(")"))
		sb.WriteString("\n")
	}

	// File diff — separate string for lower-right pane
	if data.CommitHash != "" && data.FilePath != "" {
		cacheKey := data.CommitHash + ":" + data.FilePath
		diff, loaded := m.fileDiffs[cacheKey]
		if !loaded {
			diffStr = labelStyle.Render("Loading diff...")
		} else if diff != "" {
			diffStr = m.renderColoredDiff(diff)
		}
	}

	return sb.String(), diffStr
}

// renderTagNodeContent renders detail for a historical tag node.
// Shows tag name, previous tag, and commit list (if loaded).
// Returns (metadata, diff) where diff is always empty for tag nodes.
func (m TaggingModel) renderTagNodeContent(data *TaggingNodeData) (string, string) {
	var sb strings.Builder

	titleStyle := m.palette.System.AccentAlt.Foreground().Bold(true)
	labelStyle := m.palette.System.TextMuted.Foreground()
	valueStyle := m.palette.System.Accent.Foreground()
	hashStyle := m.palette.System.StatusWarn.Foreground()

	sb.WriteString(titleStyle.Render("Tag"))
	sb.WriteString(" — ")
	sb.WriteString(valueStyle.Render(data.TagName))
	sb.WriteString("\n")

	// Previous tag
	prevTag := findPreviousTag(m.tags, data.TagName)
	sb.WriteString(labelStyle.Render("Previous:  "))
	if prevTag == "" {
		sb.WriteString(labelStyle.Render("(first tag)"))
	} else {
		sb.WriteString(valueStyle.Render(prevTag))
	}
	sb.WriteString("\n")

	// Commit list (only after tag is expanded and commits are loaded)
	commits, loaded := m.treePane.tagCommits[data.TagName]
	if loaded && len(commits) > 0 {
		sb.WriteString("\n")
		sb.WriteString(titleStyle.Render("Commits"))
		sb.WriteString("\n")
		for _, commit := range commits {
			shortHash := commit.Hash
			if len(shortHash) > 7 {
				shortHash = shortHash[:7]
			}
			signal := goutils.ClassifyCommitSubject(commit.Subject)
			subjectStyle := commitSignalStyle(m.palette.System, signal)

			sb.WriteString("  ")
			sb.WriteString(hashStyle.Render(shortHash))
			sb.WriteString(" ")
			sb.WriteString(subjectStyle.Render(commit.Subject))
			sb.WriteString("\n")
		}
	}

	return sb.String(), ""
}

// updateLayout adjusts layout dimensions based on terminal size and effective layout mode.
// Sets both metadataViewport and diffViewport dimensions.
//
//goland:noinspection GoAssignmentToReceiver
func (m TaggingModel) updateLayout() TaggingModel {
	var metaHeight int
	var diffHeight int
	var vpWidth int

	contentHeight := m.terminalHeight - 2 // breadcrumbs + status bar

	// Tree pane height: -2 for border, -1 for "Assign Release Tag:" prompt line
	treeHeight := contentHeight - 3
	if treeHeight < 1 {
		treeHeight = 1
	}
	m.treePane = m.treePane.SetSize(0, treeHeight)

	// Fullscreen diff: viewport takes full terminal width
	if m.fullscreenDiff {
		vpWidth = m.terminalWidth - 4 // -2 border -2 padding
		if vpWidth < 1 {
			vpWidth = 1
		}
		diffHeight = contentHeight - 2 // -2 for border
		if diffHeight < 1 {
			diffHeight = 1
		}
		m.metadataViewport.SetWidth(vpWidth)
		m.metadataViewport.SetHeight(1)
		m.diffViewport.SetWidth(vpWidth)
		m.diffViewport.SetHeight(diffHeight)
		return m
	}

	// Normal modes: viewport width based on right pane
	leftWidth := m.treePane.LayoutWidth() + 4
	if leftWidth < 30 {
		leftWidth = 30
	}
	if leftWidth > m.terminalWidth*3/5 {
		leftWidth = m.terminalWidth * 3 / 5
	}
	rightWidth := m.terminalWidth - leftWidth
	vpWidth = rightWidth - 4 // -2 border -2 padding
	if vpWidth < 1 {
		vpWidth = 1
	}

	layout := m.effectiveLayout()

	switch layout {
	case tagLayoutMetaOnly:
		metaHeight = contentHeight - 2 // -2 for border
		if metaHeight < 1 {
			metaHeight = 1
		}
		m.metadataViewport.SetWidth(vpWidth)
		m.metadataViewport.SetHeight(metaHeight)
		m.diffViewport.SetWidth(vpWidth)
		m.diffViewport.SetHeight(1)

	case tagLayoutDiffOnly:
		diffHeight = contentHeight - 2 // -2 for border
		if diffHeight < 1 {
			diffHeight = 1
		}
		m.metadataViewport.SetWidth(vpWidth)
		m.metadataViewport.SetHeight(1)
		m.diffViewport.SetWidth(vpWidth)
		m.diffViewport.SetHeight(diffHeight)

	default: // tagLayoutSplit
		// Each full box has 2 border lines; we strip one from each and add 1 separator.
		// Net: metaHeight + diffHeight - 1 = contentHeight
		metaLineCount := strings.Count(m.metadataContent, "\n") + 1
		metaHeight = metaLineCount + 2 // +2 for top+bottom border
		maxMetaHeight := contentHeight * 2 / 5
		if metaHeight > maxMetaHeight {
			metaHeight = maxMetaHeight
		}
		if metaHeight < 3 {
			metaHeight = 3
		}
		diffHeight = contentHeight - metaHeight + 1
		if diffHeight < 3 {
			diffHeight = 3
			metaHeight = contentHeight - diffHeight + 1
		}

		m.metadataViewport.SetWidth(vpWidth)
		m.metadataViewport.SetHeight(metaHeight - 2) // -2 for border
		m.diffViewport.SetWidth(vpWidth)
		m.diffViewport.SetHeight(diffHeight - 2) // -2 for border
	}

	return m
}

// generateTagMessage creates a default tag message from the commit list
func (m TaggingModel) generateTagMessage() string {
	var sb strings.Builder

	tagName := m.buildTagName()
	sb.WriteString(fmt.Sprintf("Release %s\n\n", tagName))

	if len(m.commits) == 0 {
		sb.WriteString("No changes since last tag.\n")
		return sb.String()
	}

	sb.WriteString("Changes:\n")
	for _, commit := range m.commits {
		sb.WriteString(fmt.Sprintf("- %s\n", commit.Subject))
	}

	return sb.String()
}

// buildTagName constructs the full tag name with optional module prefix
func (m TaggingModel) buildTagName() string {
	if m.modulePath.IsRoot() {
		return m.selectedVersion
	}
	return string(m.modulePath) + "/" + m.selectedVersion
}

// moduleDisplayName returns a human-readable module name
func (m TaggingModel) moduleDisplayName() string {
	if m.modulePath.IsRoot() {
		return string(m.repoRoot.Base())
	}
	return string(m.modulePath)
}

// Breadcrumb implements StackViewer — returns a breadcrumb with custom renderer for multi-styled text.
func (m TaggingModel) Breadcrumb() teacrumbs.Crumb {
	return teacrumbs.NewCrumb("Tag Release", &teacrumbs.CrumbArgs{
		Renderer: teacrumbs.RendererFunc(func(index int, model teacrumbs.BreadcrumbsModel) string {
			isCurrent := index == model.Len()-1
			prefix := "Tag Release for "
			modName := m.moduleDisplayName()
			if isCurrent {
				prefixStyle := m.palette.App.BreadcrumbCurrent.Foreground().Bold(true)
				modStyle := m.palette.System.StatusWarn.Foreground().Bold(true)
				return prefixStyle.Render(prefix) + modStyle.Render(modName)
			}
			return model.Styles.ParentStyle.Render(prefix + modName)
		}),
	})
}

// OnEnter implements StackViewer
func (m TaggingModel) OnEnter() tea.Cmd {
	return m.Init()
}

// OnExit implements StackViewer
func (m TaggingModel) OnExit() tea.Cmd {
	if m.commitPlan == nil {
		return nil
	}
	// Trigger immediate save to ensure annotations are persisted.
	m = m.syncAnnotationsToCommitPlan()
	return func() tea.Msg {
		return saveCommitPlanMsg{
			repoRoot:   m.repoRoot,
			modRelPath: m.modulePath,
			showAlert:  false,
		}
	}
}

// CanDrillDown implements StackViewer
func (m TaggingModel) CanDrillDown() bool {
	return false
}

// CanDrillUp implements StackViewer
func (m TaggingModel) CanDrillUp() bool {
	return true
}

// HandleDrillDown implements StackViewer
func (m TaggingModel) HandleDrillDown(_ DrillDownMsg, _ DrillDownArgs) (StackViewer, error) {
	return nil, fmt.Errorf("TaggingModel does not support drill-down")
}

// CanView implements StackViewer
func (m TaggingModel) CanView() (canView bool) {
	if m.Logger == nil {
		goto end
	}
	if m.terminalWidth == 0 {
		goto end
	}
	if m.terminalHeight == 0 {
		goto end
	}
	canView = true
end:
	return canView
}

// GetKeyBindings implements StackViewer - returns view-specific key bindings
func (m TaggingModel) GetKeyBindings() []teautils.KeyMeta {
	bindings := []teautils.KeyMeta{
		{
			ID:             teautils.MustParseKeyIdentifier("tagging.back"),
			Binding:        m.Keys.Back,
			StatusBar:      true,
			StatusBarLabel: "Back",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Go back to commit targets",
		},
		{
			ID:             teautils.MustParseKeyIdentifier("tagging.cycle-focus"),
			Binding:        m.Keys.CycleFocus,
			StatusBar:      false,
			StatusBarLabel: "Switch Pane",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Switch focus between tree and content panes",
		},
		{
			ID:             teautils.MustParseKeyIdentifier("tagging.toggle-layout"),
			Binding:        m.Keys.ToggleLayout,
			StatusBar:      true,
			StatusBarLabel: "Layout",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Cycle right pane layout: split, metadata only, diff only",
		},
	}

	if m.state == tagStateReady && m.selectedVersion != "" {
		bindings = append(bindings, teautils.KeyMeta{
			ID:        teautils.MustParseKeyIdentifier("tagging.create-tag"),
			Binding:   m.Keys.CreateTag,
			StatusBar: true, StatusBarLabel: "Tag",
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Create a version tag",
		})
	}

	if m.state == tagStateCreated {
		bindings = append(bindings, teautils.KeyMeta{
			ID:        teautils.MustParseKeyIdentifier("tagging.push-tag"),
			Binding:   m.Keys.PushTag,
			StatusBar: true, StatusBarLabel: "Push",
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Push tag to remote",
		})
	}

	bindings = append(bindings,
		teautils.KeyMeta{
			ID:             teautils.MustParseKeyIdentifier("tagging.annotate-breaking"),
			Binding:        m.Keys.AnnotateBreaking,
			StatusBar:      true,
			StatusBarLabel: "Breaking",
			HelpModal:      true,
			Category:       "Annotations",
			HelpText:       "Mark commit as breaking change",
		},
		teautils.KeyMeta{
			ID:             teautils.MustParseKeyIdentifier("tagging.annotate-non-breaking"),
			Binding:        m.Keys.AnnotateNonBreaking,
			StatusBar:      true,
			StatusBarLabel: "Non-Breaking",
			HelpModal:      true,
			Category:       "Annotations",
			HelpText:       "Mark commit as non-breaking",
		},
		teautils.KeyMeta{
			ID:             teautils.MustParseKeyIdentifier("tagging.clear-annotation"),
			Binding:        m.Keys.ClearAnnotation,
			StatusBar:      true,
			StatusBarLabel: "Unspecified",
			HelpModal:      true,
			Category:       "Annotations",
			HelpText:       "Clear annotation (back to unknown)",
		},
		teautils.KeyMeta{
			ID:             teautils.MustParseKeyIdentifier("tagging.toggle-hide"),
			Binding:        m.Keys.ToggleHide,
			StatusBar:      true,
			StatusBarLabel: "Hide",
			HelpModal:      true,
			Category:       "Annotations",
			HelpText:       "Toggle hide annotated commits",
		},
	)

	return bindings
}

// isAnnotationContext returns true when the focused node supports annotation keys
// (commits under Next Tag, or the Next Tag node itself)
func (m TaggingModel) isAnnotationContext() bool {
	node := m.treePane.FocusedNode()
	if node == nil {
		return false
	}
	data := node.Data()
	// Next Tag node itself
	if data.Kind == TNodeTag && data.IsNextTag {
		return true
	}
	// Commit under Next Tag
	if data.Kind == TNodeCommit && isUnderNextTag(node) {
		return true
	}
	return false
}

// StatusIndicators implements StackViewer - returns right-side status indicators.
func (m TaggingModel) StatusIndicators() []teastatus.StatusIndicator {
	var indicators []teastatus.StatusIndicator

	// Lazy loading indicator
	if m.loadingWhat != "" {
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  m.loadingWhat,
			Style: m.palette.System.TextMuted.Foreground().Italic(true),
		})
	}

	switch m.state {
	case tagStateLoading:
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "Loading",
			Style: m.palette.System.TextMuted.Foreground(),
		})
	case tagStateCreated:
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "Tag: " + m.createdTag,
			Style: m.palette.System.Accent.Foreground(),
		})
	case tagStatePushed:
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "Pushed: " + m.createdTag,
			Style: m.palette.System.AccentAlt.Foreground(),
		})
	case tagStateError:
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "Error",
			Style: m.palette.System.StatusError.Foreground(),
		})
	}

	if m.unifiedFinding == goutils.FindingBreaking {
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "Breaking",
			Style: m.palette.System.StatusError.Foreground().Bold(true),
		})
	}

	// Hide-annotated indicator
	if m.treePane.HideAnnotated() {
		count := m.treePane.AnnotatedCount()
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  fmt.Sprintf("Hiding %d", count),
			Style: m.palette.System.StatusWarn.Foreground(),
		})
	}

	return indicators
}

// ContentHeight implements StackViewer
func (m TaggingModel) ContentHeight() int {
	return m.terminalHeight
}

// ContentWidth implements StackViewer
func (m TaggingModel) ContentWidth() int {
	return m.terminalWidth
}

// BuildGuideData returns context-aware workflow guidance for the tagging view.
func (m TaggingModel) BuildGuideData() (data teaguide.GuideData) {
	var recommended []teaguide.GuideItem
	var available []teaguide.GuideItem
	var blocked []teaguide.GuideItem

	data.Title = "What's Next?"

	switch m.state {
	case tagStateLoading:
		recommended = append(recommended, teaguide.GuideItem{
			KeyDisplay: "",
			Label:      "Loading...",
			Prose:      "Commit history and tag data are being loaded.",
		})

	case tagStateReady:
		recommended = append(recommended, teaguide.GuideItem{
			ActionKey:  "t",
			KeyDisplay: "[T]",
			Label:      "Create Tag",
			Prose:      "Create a version tag for this module. Review commits and annotations first if needed.",
		})
		blocked = append(blocked, teaguide.GuideItem{
			Label:       "Push tag",
			BlockReason: "tag not created yet",
		})

	case tagStateCreated:
		recommended = append(recommended, teaguide.GuideItem{
			ActionKey:  "p",
			KeyDisplay: "[P]",
			Label:      "Push Tag",
			Prose:      fmt.Sprintf("Tag %s created locally. Push to remote to publish.", m.createdTag),
		})

	case tagStatePushed:
		recommended = append(recommended, teaguide.GuideItem{
			KeyDisplay: "",
			Label:      "Tag pushed successfully",
			Prose:      "The tag has been pushed. Dependent modules can now be updated. Press [Esc] to go back.",
		})

	case tagStateError:
		recommended = append(recommended, teaguide.GuideItem{
			KeyDisplay: "",
			Label:      "Error occurred",
			Prose:      "Review the error and try again, or press [Esc] to go back.",
		})
	}

	// Available actions (context-dependent, derived from key registry where possible)
	if m.state == tagStateReady || m.state == tagStateCreated {
		available = append(available,
			teaguide.NewGuideItem(m.keyMeta("tagging.annotate-breaking"), &teaguide.GuideItemOpts{Label: "Mark Breaking"}),
			teaguide.NewGuideItem(m.keyMeta("tagging.annotate-non-breaking"), &teaguide.GuideItemOpts{Label: "Mark Non-Breaking"}),
			teaguide.GuideItem{ActionKey: "e", KeyDisplay: "[E]", Label: "Edit Tag Message"},
		)
	}
	available = append(available,
		teaguide.NewGuideItem(m.keyMeta("tagging.cycle-focus"), nil),
		teaguide.NewGuideItem(m.keyMeta("tagging.toggle-layout"), &teaguide.GuideItemOpts{Label: "Cycle Layout"}),
		teaguide.NewGuideItem(m.keyMeta("tagging.back"), nil),
		teaguide.NewGuideItem(m.keyMeta("app.help"), nil),
	)

	// Build sections
	data.Sections = append(data.Sections, teaguide.GuideSection{
		Priority: teaguide.PriorityRecommended,
		Heading:  "Recommended",
		Items:    recommended,
	})
	data.Sections = append(data.Sections, teaguide.GuideSection{
		Priority: teaguide.PriorityAvailable,
		Heading:  "Also Available",
		Items:    available,
	})
	if len(blocked) > 0 {
		data.Sections = append(data.Sections, teaguide.GuideSection{
			Priority: teaguide.PriorityBlocked,
			Heading:  "Not Yet Available",
			Items:    blocked,
		})
	}

	return data
}
