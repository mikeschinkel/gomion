package gomtui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/go-tealeaves/teacrumbs"
	"github.com/mikeschinkel/go-tealeaves/teaguide"
	"github.com/mikeschinkel/go-tealeaves/tealayout"
	"github.com/mikeschinkel/go-tealeaves/teamodal"
	"github.com/mikeschinkel/go-tealeaves/teastatus"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gogit"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// File size constants for content loading
const (
	MaxFileContentSize = 32 * 1024  // 32KB - full load without warning
	MaxFilePreviewSize = 128 * 1024 // 128KB - max preview for large files
)

// SetIntentCallback is called when a intent changes in the UI
type SetIntentCallback func(path dt.RelFilepath, disp gomion.FileIntent) tea.Cmd

// FileIntentModel manages the file intent view UI and state.
// This view has: header, tree pane (left), content/table pane (right).
// Status bar/help is handled by AppModel.
// Implements tea.Model for BubbleTea integration.
type FileIntentModel struct {
	Keys    FileIntentKeyMap // Keyboard bindings
	Logger  *slog.Logger
	cmds    *CommandInvoker
	palette GomionPalette
	theme   teautils.Theme

	// Layout dimensions
	terminalWidth  int
	terminalHeight int

	// Layout
	layout       *tealayout.TreeContentLayout[*fileIntentTreeAdapter, *fileIntentRightAdapter]
	treeAdapter  *fileIntentTreeAdapter
	rightAdapter *fileIntentRightAdapter

	// UI components
	FolderTree    FileIntentTreeModel // Hierarchical tree view of files
	FileContent   FileContentModel    // File content display (for file selection)
	FilesTable    FilesTableModel     // Files table display (for directory selection)
	IsContentView bool                // false = showing directory table, true = showing file content

	// Modal dialogs
	confirmApplyModal  teamodal.ConfirmModel // Yes/No confirmation for applying ignore/exclude intents
	noIntentsModal     teamodal.ConfirmModel // OK alert when no intents to apply
	verifyWarningModal teamodal.ChoiceModel  // Warning modal for unverified actions

	dirMetaLoaded map[dt.RelDirPath]struct{} // Track when a directory has had its file meta loaded

	// Data sources
	commitPlan      *gompkg.CommitPlan  // Pointer to entire plan (for repo mode + timestamp updates)
	planFileset     *gompkg.PlanFileset // Pointer to specific module filespet in commitPlan.Filesets
	UserRepo        *gitutils.Repo      // User repository
	moduleDir       dt.DirPath          // Module directory path
	modulePath      dt.RelDirPath       // Relative path for module from repoRoot; "" if they are the same
	CommitScope     gomion.CommitScope  // "module" or "repo"
	syntheticPrefix string              // Synthetic root prefix added to paths for tree display (e.g., "go-dt/")

	// Note: Auto-save debouncing is handled centrally by AppModel

	// Selection tracking (to detect changes)
	lastSelectedNode *teatree.FileNode // ← ADD THIS

	// Commit group mode
	commitGroupPaths []dt.RelDirPath // All paths in the commit group (primary + companions)

	// Key registry
	keyRegistry *teautils.KeyRegistry // Shared key registry for guide data derivation

	// Module identity
	goModulePath goutils.ModulePath // Go module path from go.mod (e.g., "github.com/mikeschinkel/go-dt")

	// Non-leaf dependency warning
	hasDependencies bool // True if module has in-flux dependencies (cannot be released)

	// Verification state
	isVerified bool // True if verification passed (set via WithVerified)

	// State
	Err     error           // Any error to display
	context context.Context // Context for async operations

	// Debug: monotonic counter to track message processing order
	updateSeq *int64 // pointer so it survives value-receiver copies
}

// FileIntentModelArgs contains parameters for creating a new FileIntentModel
type FileIntentModelArgs struct {
	Context          context.Context
	Logger           *slog.Logger
	UserRepo         *gitutils.Repo
	ModulePath       dt.RelDirPath
	CommitPlan       *gompkg.CommitPlan  // Pointer to entire plan (for repo mode + timestamp updates)
	PlanFileset      *gompkg.PlanFileset // Pointer to specific module in commitPlan.Modules[modulePath]
	Width            int
	Height           int
	CommitScope      gomion.CommitScope    // "module" or "repo"
	HasDependencies  bool                  // True if module has in-flux dependencies (non-leaf)
	CommitGroupPaths []dt.RelDirPath       // All paths in the commit group (primary + companions)
	Palette          GomionPalette         // System + app color palette
	Theme            teautils.Theme        // Derived UI theme
	KeyRegistry      *teautils.KeyRegistry // Shared key registry for guide data derivation
}

// NewFileIntentModel creates a new file intent model
func NewFileIntentModel(args FileIntentModelArgs) (m FileIntentModel) {
	if args.Height == 0 || args.Width == 0 {
		panic("gomtui.NewFileIntentModel called before height or width set via tea.WindowSizeMsg")
	}

	m = FileIntentModel{
		Keys:             DefaultFileIntentKeyMap(),
		context:          args.Context,
		Logger:           args.Logger,
		cmds:             NewCommandInvoker(args.Context, args.Logger),
		palette:          args.Palette,
		theme:            args.Theme,
		terminalWidth:    args.Width,
		terminalHeight:   args.Height,
		UserRepo:         args.UserRepo,
		modulePath:       args.ModulePath,
		commitPlan:       args.CommitPlan,
		planFileset:      args.PlanFileset,
		moduleDir:        dt.DirPathJoin(args.UserRepo.Root, args.ModulePath),
		CommitScope:      gomion.ModuleScope, // Default to module scope
		commitGroupPaths: args.CommitGroupPaths,
		hasDependencies:  args.HasDependencies,
		keyRegistry:      args.KeyRegistry,
		//FileCache:      make(FileCache),
		dirMetaLoaded: make(map[dt.RelDirPath]struct{}),
		updateSeq:     new(int64),
	}

	// Load Go module path from go.mod
	goModFile := dt.FilepathJoin(m.moduleDir, "go.mod")
	mod := goutils.NewModule(goModFile)
	if err := mod.Load(); err == nil {
		m.goModulePath = mod.Path
	}

	// For root modules, track the synthetic prefix that was added to paths
	// This prefix must be stripped when loading files from disk
	if args.ModulePath.IsRoot() {
		m.syntheticPrefix = string(args.UserRepo.Root.Base()) + "/"
	}

	// Frame and header styles for the tree's self-managed border
	frameStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		PaddingLeft(1).PaddingRight(1)
	headerStyle := m.palette.System.AccentAlt.Foreground().Bold(true)

	// Create tree component
	if !args.CommitPlan.HasFiles() {
		m.FolderTree = NewEmptyFileIntentTreeModel(
			"No changed files available for commit in current module.\n\nUse 'm' to toggle between module and repository scope.",
			m.PaneHeight(),
			m.IntentFunc(),
			m.palette.App,
			args.Logger,
		)
		m.FolderTree = m.FolderTree.
			WithFrame(frameStyle).
			WithHeader("Files to Commit:", headerStyle)
		goto end
	}

	m.FolderTree = NewFileIntentTreeModel(FileIntentTreeModelArgs{
		CommitPlan:       args.CommitPlan,
		Height:           m.PaneHeight(),
		IntentFunc:       m.IntentFunc(),
		Logger:           args.Logger,
		CommitScope:      args.CommitScope,
		ModulePath:       args.ModulePath,
		CommitGroupPaths: args.CommitGroupPaths,
		Colors:           m.palette.App,
	})
	m.FolderTree = m.FolderTree.
		WithFrame(frameStyle).
		WithHeader("Files to Commit:", headerStyle)
	m.FileContent = NewFileContentModel(
		m.RightPaneWidth(),
		m.PaneInnerHeight(),
		args.Logger,
	)

	// Initialize modal dialogs
	m.confirmApplyModal = teamodal.NewYesNoModal(
		"", // Message will be set dynamically before opening
		&teamodal.ConfirmModelArgs{
			Title:      "Apply Ignore/Exclude Patterns?",
			DefaultYes: true,
		},
	).SetSize(args.Width, args.Height)

	m.noIntentsModal = teamodal.NewOKModal(
		"No ignore/exclude intents to apply",
		&teamodal.ConfirmModelArgs{
			Title: "No Changes",
		},
	).SetSize(args.Width, args.Height)

	m.verifyWarningModal = teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
		ScreenWidth:  args.Width,
		ScreenHeight: args.Height,
		Title:        "Warning",
		Message:      "Code has not been verified.\n\nRecommendations may be invalid if\nverification fails.",
		Options: []teamodal.ChoiceOption{
			{Label: "Continue anyway", Hotkey: 'c', ID: "continue"},
			{Label: "Run verification", Hotkey: 'v', ID: "verify"},
		},
		DefaultIndex: 1, // Focus "Run verification" by default
	})

	// Create layout adapter for the tree (left pane)
	m.treeAdapter = &fileIntentTreeAdapter{
		model:       m.FolderTree,
		borderColor: m.palette.System.Border,
		focusColor:  m.palette.System.FocusBorder,
	}

	// Create right-pane adapter (handles file content / table switching)
	m.rightAdapter = &fileIntentRightAdapter{
		borderColor: m.palette.System.Border,
		focusColor:  m.palette.System.FocusBorder,
	}

	// Create TreeContentLayout (Fit tree on left, Flex content on right)
	m.layout = tealayout.NewTreeContentLayout(m.treeAdapter, m.rightAdapter)
	m.layout.SetSize(m.terminalWidth, m.PaneHeight())

end:
	return m
}

// Ensure FileIntentModel implements tea.Model and StackViewer
var _ tea.Model = (*FileIntentModel)(nil)
var _ StackViewer = (*FileIntentModel)(nil)
var _ GuideDataProvider = (*FileIntentModel)(nil)
var _ VerifiedStateUpdater = (*FileIntentModel)(nil)

// keyMeta retrieves a KeyMeta from the registry by identifier.
// Panics if the key is not registered (programming error).
func (m FileIntentModel) keyMeta(id string) teautils.KeyMeta {
	meta, err := m.keyRegistry.Get(teautils.KeyIdentifier(id))
	if err != nil {
		panic(fmt.Sprintf("keyMeta: %s: %v", id, err))
	}
	return *meta
}

// Init initializes the model (implements tea.Model)
func (m FileIntentModel) Init() tea.Cmd {
	m.Logger.Info("FileIntentModel.Init()")
	// Initialize tree component
	treeCmd := m.FolderTree.Init()

	// Trigger initial load for the focused node
	initialNode := m.FolderTree.FocusedNode()
	if initialNode == nil {
		return treeCmd
	}

	m.lastSelectedNode = initialNode

	if initialNode.HasChildren() {
		// Directory - load directory view
		m.IsContentView = false
		return tea.Batch(treeCmd, m.requestDirectoryViewCmd(initialNode))
	}

	// File - load file content; the fileContentLoadedMsg handler switches
	// to the content view, since Init() cannot modify the model
	file := m.FolderTree.SelectedFile()
	if file != nil {
		// Check cache first (like handleLeftPaneFocus does)
		realPath := m.FolderTree.SelectedFilePath()
		cachedFile, cached := m.commitPlan.GetFile(realPath)
		switch {
		case cached && cachedFile.HasContent():
			// Already cached - emit message to display it (can't modify model in Init())
			return tea.Batch(treeCmd, func() tea.Msg {
				return fileContentLoadedMsg{
					path:    realPath,
					content: cachedFile.Content(),
					yOffset: 0,
				}
			})
		default:
			// Not cached - trigger load
			return tea.Batch(treeCmd, m.cmds.requestFileContentCmd(file.Path))
		}
	}
	return treeCmd
}

// requestSaveCommitPlanCmd schedules a commit plan save.
// For auto-saves (showAlert=false), uses centralized debouncing in AppModel.
// For manual saves (showAlert=true), saves immediately.
func (m FileIntentModel) requestSaveCommitPlanCmd(showAlert bool) tea.Cmd {
	if showAlert {
		// Manual save - immediate, no debouncing
		return func() tea.Msg {
			return saveCommitPlanMsg{
				modRelPath: m.modulePath,
				repoRoot:   m.UserRepo.Root,
				showAlert:  true,
			}
		}
	}
	// Auto-save - use centralized debouncing
	return func() tea.Msg {
		return requestDebouncedSaveMsg{
			repoRoot:   m.UserRepo.Root,
			modRelPath: m.modulePath,
		}
	}
}

// requestDirectoryViewCmd handles loading or reloading a directory view
// Returns a command to load/reload the directory table
func (m FileIntentModel) requestDirectoryViewCmd(node *teatree.FileNode) tea.Cmd {
	if !node.HasChildren() {
		return nil
	}

	file := m.FolderTree.SelectedFile()
	if file == nil {
		return nil
	}

	relPath := dt.RelDirPath(file.Path)
	childFiles := GetNodeChildData[teatree.File](node)

	// Check if already loaded
	if _, loaded := m.dirMetaLoaded[relPath]; loaded {
		m.Logger.Info("FileIntentModel.m.cmds.requestDirectoryViewCmd()", "path", relPath, "cached", true)
		// Already loaded - just reload the table (no I/O)
		return m.cmds.requestReloadTableCmd(relPath, childFiles)
	}

	m.Logger.Info("FileIntentModel.m.cmds.requestDirectoryViewCmd()", "path", relPath, "cached", false, "child_count", len(childFiles))
	// Not loaded yet - trigger directory view load (will do I/O)
	return m.cmds.requestDirectoryViewCmd(relPath, childFiles)
}

// refreshDirectoryCmd reloads file metadata from disk for the currently focused
// directory and triggers a table rebuild. Cursor is preserved via the
// reloadTableMsg handler's save/restore logic (same directory detection).
func (m FileIntentModel) refreshDirectoryCmd() tea.Cmd {
	node := m.FolderTree.FocusedNode()
	if node == nil || !node.HasChildren() {
		return nil
	}
	file := m.FolderTree.SelectedFile()
	if file == nil {
		return nil
	}
	relPath := dt.RelDirPath(file.Path)
	childFiles := GetNodeChildData[teatree.File](node)
	repoRoot := m.UserRepo.Root
	return func() tea.Msg {
		// Reload metadata from disk for each file
		for _, f := range childFiles {
			_ = f.LoadMeta(repoRoot)
		}
		return reloadTableMsg{
			relDirPath: relPath,
			childFiles: childFiles,
		}
	}
}

// Update handles messages and updates the model (implements tea.Model)
//
//goland:noinspection GoAssignmentToReceiver
func (m FileIntentModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	seq := *m.updateSeq
	*m.updateSeq++
	m.Logger.Info("FileIntentModel.Update()", "seq", seq, teaMsgAttrs(msg))

	// Let modals handle message first (if open)
	// Modal returns non-nil cmd when it handles the message
	if m.confirmApplyModal.IsOpen() {
		var modalModel tea.Model
		modalModel, cmd = m.confirmApplyModal.Update(msg)
		if cmd != nil {
			m.confirmApplyModal = modalModel.(teamodal.ConfirmModel)
			return m, cmd
		}
	}
	if m.noIntentsModal.IsOpen() {
		var modalModel tea.Model
		modalModel, cmd = m.noIntentsModal.Update(msg)
		if cmd != nil {
			m.noIntentsModal = modalModel.(teamodal.ConfirmModel)
			return m, cmd
		}
	}
	if m.verifyWarningModal.IsOpen() {
		var modalModel tea.Model
		modalModel, cmd = m.verifyWarningModal.Update(msg)
		if cmd != nil {
			m.verifyWarningModal = modalModel.(teamodal.ChoiceModel)
			return m, cmd
		}
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:

		switch {
		case key.Matches(msg, m.Keys.Back):
			// Go back to previous view (CommitTargetUI)
			cmds = appendCmd(cmds, func() tea.Msg {
				return DrillUpMsg{}
			})

		case key.Matches(msg, m.Keys.Save):
			// Manual save (Ctrl+S or Cmd+S) - immediate, no debouncing
			cmds = appendCmd(cmds, m.requestSaveCommitPlanCmd(true))

		case key.Matches(msg, m.Keys.TogglePane, m.Keys.ReversePane):
			// Handle pane navigation keys
			m = m.togglePane()

		case key.Matches(msg, m.Keys.ApplyIgnore):
			// Apply ignore/exclude intents
			cmds = appendCmd(cmds, m.requestApplyIgnoresCmd())

		case key.Matches(msg, m.Keys.Commits):
			// Check verification before allowing entry to BatchAssignmentUI
			currentHash := m.computeCurrentFilesHash()
			if !m.isVerificationValid(currentHash) {
				// Show warning modal instead of drilling down
				modulePath := string(m.modulePath)
				cmds = appendCmd(cmds, func() tea.Msg {
					return showVerificationWarningMsg{
						action:     "review",
						modulePath: modulePath,
					}
				})
				goto end
			}

			// Show loading overlay before drill down (the blocking loadDiffData
			// call in NewBatchAssignmentModel takes perceptible time)
			cmds = appendCmd(cmds, func() tea.Msg {
				return transitionLoadingMsg{message: "Loading commit batches…"}
			})

			// Send drill-down after brief delay so BubbleTea can render the
			// loading overlay before the blocking call starts
			cmds = appendCmd(cmds, func() tea.Msg {
				time.Sleep(50 * time.Millisecond)
				return DrillDownMsg{
					Selector:   BatchAssignmentUI,
					RepoRoot:   m.UserRepo.Root,
					ModulePath: string(m.modulePath),
					IsVerified: true, // Verification passed
				}
			})

		case key.Matches(msg, m.Keys.Refresh):
			if !m.IsContentView {
				cmds = appendCmd(cmds, m.refreshDirectoryCmd())
			}

		default:
			if m.treeFocused() {
				// See if key pressed for KeyMsg indicates a valid file intent to change
				// when tree has focus.
				if intent, matched := m.Keys.IntentFromKeyMsg(msg); matched {
					cmds = appendCmd(cmds, m.requestIntentChangeCmd(intent))
				}
			}

			// TODO: Should we delegate to Foldertree.Update() or other kids here?
		}

	case screenDimensionsMsg:
		m.Logger.Info("FileIntentModel.Update(screenDimensionsMsg)", "message", msg)
		// Capture the screen dimensions
		m.terminalWidth = msg.Width
		m.terminalHeight = msg.Height
		m = m.Resize()

	case setCommitPlanMsg:
		// Get a local copy of the commit plan
		m.commitPlan = msg.plan
		cmds = appendCmd(cmds, m.cmds.requestLayoutCmd())

	case requestFileIntentUIMsg:
		// TODO: ???
		cmds = appendCmd(cmds, nil)

	case refreshTreeMsg:
		// Surgically remove deleted files from tree instead of rebuilding
		// This preserves all tree state automatically (expanded nodes, cursor position)
		m.removeDeletedFilesFromTree()

	case refreshTableMsg:
		if !m.IsContentView && m.FilesTable.Ready() {
			m.FilesTable = m.FilesTable.refreshTable()
		}
		m.Logger.Info("FileIntentModel.Update() return", "seq", seq, "batch_size", len(cmds))
		return m, tea.Batch(cmds...)

	case refreshIntentLayoutMsg:
		cmds = appendCmd(cmds, tea.Batch(
			m.cmds.refreshTreeCmd(),
			m.cmds.refreshTableCmd(),
		))

	case changeIntentMsg:
		// Handle intent changes from table/tree view
		// If node is provided (directory in tree view), cascade to all descendants
		// Otherwise just update the single path (file in tree view or table view)
		m = m.changeIntent(msg)
		// Save commit plan with centralized debouncing (no need to rebuild tree - intent markers update automatically during render)
		cmds = appendCmd(cmds, m.requestSaveCommitPlanCmd(false))

	case teamodal.AnsweredYesMsg:
		// User confirmed apply - execute apply logic
		cmds = appendCmd(cmds, m.applyIgnoresCmd())

	case teamodal.AnsweredNoMsg, teamodal.ClosedMsg:
		// User cancelled or closed modal - do nothing
		cmds = appendCmd(cmds, nil)

	case openApplyConfirmModalMsg:
		// Open confirmation modal with file list
		m.confirmApplyModal = m.confirmApplyModal.WithMessage(msg.message)
		m.confirmApplyModal, cmd = m.confirmApplyModal.Open()
		cmds = appendCmd(cmds, cmd)

	case openNoIntentsModalMsg:
		// Open "no intents" alert modal
		m.noIntentsModal, cmd = m.noIntentsModal.Open()
		cmds = appendCmd(cmds, cmd)

	case showVerificationWarningMsg:
		// Open verification warning modal
		m.verifyWarningModal, cmd = m.verifyWarningModal.Open()
		cmds = appendCmd(cmds, cmd)
		m.Logger.Info("FileIntentModel: showing verification warning",
			"action", msg.action,
			"module_path", msg.modulePath)

	case teamodal.ChoiceSelectedMsg:
		// Handle verification warning modal choices
		switch msg.OptionID {
		case "continue":
			// User chose "Continue anyway" - proceed to BatchAssignmentUI without verification
			cmds = appendCmd(cmds, func() tea.Msg {
				return DrillDownMsg{
					Selector:   BatchAssignmentUI,
					RepoRoot:   m.UserRepo.Root,
					ModulePath: string(m.modulePath),
					IsVerified: false, // Entering without verification
				}
			})
		case "verify":
			// User chose "Run verification" - trigger verification, stay in FileIntentUI
			cmds = appendCmd(cmds, func() tea.Msg {
				return verifyStartMsg{moduleInfo: m.ModuleInfo()}
			})
		}

	case teamodal.ChoiceCancelledMsg:
		// User cancelled verification warning modal - stay in FileIntentUI
		m.Logger.Info("FileIntentModel: verification warning cancelled")

	case applyIgnoresCompleteMsg:
		// Apply completed successfully - update UI
		// 1. Remove applied files from commit plan
		ignoredFiles, excludedFiles := m.collectIgnoreExcludeFiles()
		m.removeAppliedFilesFromPlan(ignoredFiles, excludedFiles)

		// 2. Save updated commit plan with centralized debouncing
		cmds = appendCmd(cmds, m.requestSaveCommitPlanCmd(false))

		// 3. Trigger tree refresh
		cmds = appendCmd(cmds, m.cmds.refreshIntentLayoutCmd())

		// 4. Message will bubble up to AppModel which will show the alert
		m.Logger.Info("Apply ignores success", "message", msg.message)

	case resizeLayoutMsg:
		// Update dimensions and resize all components
		m = m.Resize()

	// ========================================================================
	// Async File Loading Handlers (handleLeftPaneFocus refactoring)
	// ========================================================================

	case loadFileContentMsg:
		//// Check cache first (fast, non-blocking)
		//cachedFile, found := m.commitPlan.GetFile(msg.path)
		//if found {
		//	// Already cached - just display it
		//	m.FileContent = m.FileContent.SetFile(cachedFile)
		//	break
		//}
		//
		//// Cache miss - trigger async load (I/O happens in background)
		cmds = appendCmd(cmds, m.cmds.loadFileContentCmd(m.UserRepo.Root, msg.path, m.palette.System.StatusError))

	case fileContentLoadedMsg:
		// File content loaded successfully - cache it and display
		m.IsContentView = true // Show file content (not directory table)
		m.commitPlan.SetFile(teatree.NewFile(msg.path, &msg.content))
		m.FileContent = m.FileContent.SetContent(msg.content, msg.yOffset)

	case reloadTableMsg:
		// Save cursor position from current table if showing same directory
		var restoreRow, restoreCol int
		var shouldRestore bool
		if m.FilesTable.Ready() && m.FilesTable.RelPath() == msg.relDirPath {
			restoreRow = m.FilesTable.HighlightedRowIndex()
			restoreCol = m.FilesTable.ColCursorColumnIndex()
			shouldRestore = true
		}

		m.FilesTable = NewFilesTableModel(FilesTableModelArgs{
			Cmds:       m.cmds,
			RelPath:    msg.relDirPath,
			Files:      msg.childFiles,
			IntentFunc: m.IntentFunc(),
			Width:      m.RightPaneWidth(),
			Height:     m.PaneHeight(),
			Colors:     m.palette.App,
			Theme:      m.theme,
		})

		// Restore cursor position if same directory (e.g., Ctrl-R refresh)
		if shouldRestore {
			m.FilesTable = m.FilesTable.WithCursorPosition(restoreRow, restoreCol)
		}

		m.dirMetaLoaded[msg.relDirPath] = struct{}{}

		// clearScreenCmd removed — was masking a message-ordering bug

		// After table created, identify small files and start sequential loading
		var smallFiles []dt.RelFilepath
		for _, file := range msg.childFiles {
			// Skip files without metadata (e.g., synthetic directory nodes)
			if !file.HasMeta() {
				continue
			}
			if file.Meta() != nil && file.Meta().Size < MaxFileContentSize {
				smallFiles = append(smallFiles, file.Path)
			}
		}

		if len(smallFiles) > 0 {
			cmd = m.cmds.requestNextFileContentCmd(smallFiles[0], smallFiles[1:])
			cmds = appendCmd(cmds, cmd)
		}
		m.Logger.Info("FileIntentModel.Update() return", "seq", seq, "batch_size", len(cmds))
		return m, tea.Batch(cmds...)

	// ========================================================================
	// Background Loading Handlers (Sequential, Event-Driven)
	// ========================================================================

	case loadFileMetaMsg:
		// Check if already loaded (user may have requested it manually)
		if !msg.file.HasMeta() {
			var err error
			// Load metadata for this one file
			err = msg.file.LoadMeta(m.UserRepo.Root)
			if err != nil {
				// Log error but continue with next file (don't break the chain)
				m.Logger.Debug("Background file metadata load failed",
					"file", msg.file.Path,
					"error", err)
			}
		}

		// Chain to next file in queue (with throttle delay)
		if len(msg.remainingFiles) > 0 {
			cmd = tea.Tick(50*time.Millisecond, func(t time.Time) tea.Msg {
				return m.cmds.requestFileMetaLoadCmd(
					msg.remainingFiles[0],
					msg.remainingFiles[1:],
				)
			})
			cmds = appendCmd(cmds, cmd)
		}

	case loadNextFileContentMsg:
		// Check if already cached (user may have requested it manually)
		if !m.commitPlan.HasFile(msg.path) {
			// Load file content
			content, yOffset, err := loadFileContent(m.UserRepo.Root, msg.path, m.palette.System.StatusError)
			if err == nil {
				// Cache it (no need to show in UI, just background caching)
				// Cache update happens synchronously in Update(), no race conditions
				file := teatree.NewFile(msg.path, &content).
					WithData(gompkg.NewFileData(gitutils.NewFileStatus())).
					WithYOffset(yOffset)
				m.commitPlan.SetFile(file)
			}
		}

		// Chain to next file in queue (with throttle delay)
		if len(msg.remainingPaths) > 0 {
			cmd = tea.Tick(1*time.Second, func(t time.Time) tea.Msg {
				return loadNextFileContentMsg{
					path:           msg.remainingPaths[0],
					remainingPaths: msg.remainingPaths[1:],
				}
			})
			cmds = appendCmd(cmds, cmd)
		}

	}
end:
	if m.CanView() {

		// Delegate to focused pane
		switch {
		case m.treeFocused():
			m, cmd = m.handleLeftPaneFocus(msg)
			cmds = appendCmd(cmds, cmd)
		case m.contentFocused():
			m, cmd = m.handleRightPaneFocus(msg)
			cmds = appendCmd(cmds, cmd)
		default:
			// Here to stop Goland from complaining
		}
	}
	m.Logger.Info("FileIntentModel.Update() return", "seq", seq, "batch_size", len(cmds))
	return m, tea.Batch(cmds...)
}

//goland:noinspection GoAssignmentToReceiver
func (m FileIntentModel) changeIntent(msg changeIntentMsg) FileIntentModel {
	var nodeType string
	switch {
	case msg.Node != nil:
		// Directory — cascade to all descendants
		for _, path := range GetAllDescendantPaths(msg.Node) {
			m = m.SetFileIntent(path, msg.Intent)
		}
		nodeType = "directory"
	default:
		// File — just update the single path
		m = m.SetFileIntent(msg.Path, msg.Intent)
		nodeType = "file"
	}
	m.Logger.Info("FileIntentModel.changeIntent()", teaMsgAttrs(msg), "node_type", nodeType)
	return m
}

// View renders the model (implements tea.Model)
// View implements tea.Model (FOLLOWS ClearPath)
//
//goland:noinspection GoAssignmentToReceiver
func (m FileIntentModel) View() (result tea.View) {
	var rendered string
	var view string
	var err error
	var contentHeight int

	m.Logger.Info("FileIntentModel.View()")

	// Check for errors
	if m.Err != nil && errors.Is(m.Err, ErrNoChangedFiles) {
		result = tea.NewView("No changed files to display.\n\nPress q to quit.")
		goto end
	}
	if m.Err != nil {
		result = tea.NewView(fmt.Sprintf("Error: %v\n\nPress q to quit.", m.Err))
		goto end
	}

	if m.layout == nil {
		result = tea.NewView("Initializing...")
		goto end
	}

	// Sync adapters with current model state (value-copy safety)
	m.treeAdapter.model = m.FolderTree

	// Set right-pane render function based on current content mode
	m.rightAdapter.renderFunc = func(width, height int, focused bool) string {
		return m.renderRightPane(width, height, focused)
	}

	// Set layout dimensions
	contentHeight = m.PaneHeight()
	m.layout.SetSize(m.terminalWidth, contentHeight)
	m.layout.MarkDirty()

	rendered, err = m.layout.Render()
	if err != nil {
		result = tea.NewView(fmt.Sprintf("Layout error: %v", err))
		goto end
	}

	view = rendered

	// Overlay modals if open (modals handle their own rendering and positioning)
	if m.confirmApplyModal.IsOpen() {
		view = m.confirmApplyModal.OverlayModal(view)
	}
	if m.noIntentsModal.IsOpen() {
		view = m.noIntentsModal.OverlayModal(view)
	}
	if m.verifyWarningModal.IsOpen() {
		view = m.verifyWarningModal.OverlayModal(view)
	}

	result = tea.NewView(view)

end:
	return result
}

// renderRightPane renders the right pane content based on current mode.
// Called by the fileIntentRightAdapter's ContentFunc.
func (m FileIntentModel) renderRightPane(width, height int, focused bool) string {
	switch {
	case m.IsContentView:
		// File content mode: render content inside a styled border
		m.FileContent = m.FileContent.SetSize(width-3, height-PaneBorderLines)
		return m.rightAdapter.renderFileContent(m.FileContent.View().Content)
	case m.FilesTable.Ready():
		// Table mode: table is self-framed, render without extra border
		borderColor := m.rightAdapter.currentBorderColor()
		m.FilesTable = m.FilesTable.SetBorderColor(borderColor).SetSize(width, height)
		return m.rightAdapter.renderTable(m.FilesTable.View().Content)
	default:
		return ""
	}
}

// CanView implements StackViewer - returns true if model is initialized and ready
// Ready  returns true if this model is ready to accept update messages
func (m FileIntentModel) CanView() bool {
	return m.Logger != nil &&
		m.HasDimensions() &&
		m.commitPlan != nil &&
		m.FolderTree.HasTree()
}

// GetKeyBindings implements StackViewer - returns view-specific key bindings
func (m FileIntentModel) GetKeyBindings() []teautils.KeyMeta {
	return []teautils.KeyMeta{
		{
			ID:             teautils.MustParseKeyIdentifier("file-intent.tab"),
			Binding:        m.Keys.TogglePane,
			StatusBar:      true,
			StatusBarLabel: "Switch pane",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Switch between tree and content panes",
		},
		{
			ID:             teautils.MustParseKeyIdentifier("file-intent.back"),
			Binding:        m.Keys.Back,
			StatusBar:      true,
			StatusBarLabel: "Back",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Return to commit targets view",
		},
		{
			ID:             teautils.MustParseKeyIdentifier("file-intent.commits"),
			Binding:        m.Keys.Commits,
			StatusBar:      true,
			StatusBarLabel: "Commits",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Drill down to organize changes into commits",
		},
		{
			ID:        teautils.MustParseKeyIdentifier("file-intent.commit"),
			Binding:   m.Keys.Commit,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Mark file for inclusion in next commit",
		},
		{
			ID:        teautils.MustParseKeyIdentifier("file-intent.omit"),
			Binding:   m.Keys.Omit,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Omit file from commit (no action)",
		},
		{
			ID:        teautils.MustParseKeyIdentifier("file-intent.ignore"),
			Binding:   m.Keys.Ignore,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Add file pattern to .gitignore",
		},
		{
			ID:        teautils.MustParseKeyIdentifier("file-intent.exclude"),
			Binding:   m.Keys.Exclude,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Add file pattern to .git/info/exclude",
		},
		{
			ID:        teautils.MustParseKeyIdentifier("file-intent.save"),
			Binding:   m.Keys.Save,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Manually save commit plan to disk",
		},
		{
			ID:        teautils.MustParseKeyIdentifier("file-intent.verify"),
			Binding:   m.Keys.Verify,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Run verification (vet, test, lint)",
		},
	}
}

// StatusIndicators implements StackViewer - returns right-side status indicators.
func (m FileIntentModel) StatusIndicators() (indicators []teastatus.StatusIndicator) {
	if m.hasDependencies {
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "DEPS IN-FLUX",
			Style: m.palette.System.StatusWarn.Foreground(),
		})
	}
	return indicators
}

// HasDimensions returns true if terminal height and width are set, IOW if the
// constructor NewFileIntentModel() as called to instantiate it.
func (m FileIntentModel) HasDimensions() bool {
	return m.terminalWidth > 0 && m.terminalHeight > 0
}

// Resize updates the sizes of the layout's components
func (m FileIntentModel) Resize() FileIntentModel {
	m.Logger.Info("FileIntentModel.Resize()")
	m.FolderTree = m.FolderTree.SetSize(m.LeftPaneWidth(), m.PaneHeight())
	m.FileContent = m.FileContent.SetSize(m.RightPaneWidth(), m.PaneInnerHeight())
	if !m.IsContentView {
		m.FilesTable = m.FilesTable.SetSize(m.RightPaneWidth(), m.PaneHeight())
	}
	// Resize modals
	m.confirmApplyModal = m.confirmApplyModal.SetSize(m.terminalWidth, m.terminalHeight)
	m.noIntentsModal = m.noIntentsModal.SetSize(m.terminalWidth, m.terminalHeight)
	m.verifyWarningModal = m.verifyWarningModal.SetSize(m.terminalWidth, m.terminalHeight)
	return m
}

// LeftPaneWidth returns the total width for the left tree pane (including frame chrome).
func (m FileIntentModel) LeftPaneWidth() int {
	return m.FolderTree.RequiredWidth()
}

// RightPaneWidth returns the width for the right pane.
//
// Calculation: terminalWidth - leftPaneWidth (which includes frame chrome)
func (m FileIntentModel) RightPaneWidth() int {
	return m.terminalWidth - m.LeftPaneWidth()
}

// PaneHeight returns the full pane height (outer, including borders).
// Used by: table (direct render), basePaneStyle wrapper
// Calculation: See layout_constants.go for chrome dimensions
func (m FileIntentModel) PaneHeight() int {
	if m.IsContentView {
		return m.terminalHeight - PaneHeightForFileView
	}
	return m.terminalHeight - PaneHeightForDirectoryView
}

// PaneInnerHeight returns the viewport height inside a pane (inner, excluding pane borders).
// Used by: tree viewport, file content viewport
// Calculation: See layout_constants.go for chrome dimensions
func (m FileIntentModel) PaneInnerHeight() int {
	// Always subtract border lines since lipgloss adds borders on top of inner height
	return m.PaneHeight() - PaneBorderLines
}

// findPlanFileset determines which module (if any) a file belongs to
// Returns the module plan if file path starts with a module's RelPath, nil otherwise
func (m FileIntentModel) findPlanFileset(filePath dt.RelFilepath) (fs *gompkg.PlanFileset) {
	for i := 1; i < len(m.commitPlan.Filesets); i++ {
		fs = m.commitPlan.Filesets[i]
		// Check if file path starts with module path
		// Handle both "module/file.go" and module at repo root (empty RelPath)
		if !filePath.HasPrefix(fs.RelPath + "/") {
			continue
		}
		goto end
	}
	// File not in any module (repo-level)
	// Default to the non-moodule fileset
	fs = m.commitPlan.Filesets[0]
end:
	return fs
}

// GetFileIntent gets the intent for a file path
// Respects CommitScope:
// - Multi-companion mode: uses CommitPlan directly (files span multiple filesets)
// - ModuleScope: uses current planFileset only
// - RepoScope: finds which module the file belongs to, or uses repo-level Files if not in any module
func (m FileIntentModel) GetFileIntent(path dt.RelFilepath) (fi gomion.FileIntent) {
	if len(m.commitGroupPaths) > 0 {
		fi = m.commitPlan.GetFileIntent(path)
		goto end
	}
	if m.commitPlan.CommitScope == gomion.ModuleScope {
		fi = m.planFileset.GetFileIntent(path)
		goto end
	}
	fi = m.commitPlan.GetFileIntent(path)
end:
	return fi
}

// SetFileIntent updates the intent for a file path (mutates map in-place).
// Respects CommitScope:
// - Multi-companion mode: uses CommitPlan directly (files span multiple filesets)
// - ModuleScope: updates current planFileset only
// - RepoScope: finds which module the file belongs to, or uses repo-level Files if not in any module
// The map is accessed via pointer, so changes are visible to all callbacks.
// For recursive updates (directories), handle at call site.
func (m FileIntentModel) SetFileIntent(path dt.RelFilepath, fi gomion.FileIntent) FileIntentModel {
	if len(m.commitGroupPaths) > 0 {
		m.commitPlan.SetFileIntent(path, fi)
		goto end
	}
	if m.commitPlan.CommitScope == gomion.ModuleScope {
		m.planFileset.SetFileIntent(path, fi)
		goto end
	}
	m.commitPlan.SetFileIntent(path, fi)
end:
	return m
}

// filterFilesByScope filters a list of file paths using ModuleScope/CommitGroupScope.
// In commit group mode, filters to files belonging to any group member.
// Otherwise returns all files unchanged.
func (m FileIntentModel) filterFilesByScope(files []dt.RelFilepath) (filtered []dt.RelFilepath) {
	if len(m.commitGroupPaths) == 0 {
		filtered = files
		goto end
	}

	filtered = func() []dt.RelFilepath {
		source := &gompkg.PlanFilesetScopeSource{Filesets: m.commitPlan.Filesets}
		group := gogit.ComputeCommitGroupScope(m.commitGroupPaths, source)
		return group.FilterFiles(files)
	}()

end:
	return filtered
}

func (m FileIntentModel) Context() context.Context {
	if m.context == nil {
		panic("FileIntentModel requires a context be set in NewFileIntentModel()'s FileIntentModelArgs.")
	}
	return m.context
}

type IntentFunc func(path dt.RelFilepath) gomion.FileIntent

// IntentFunc returns a func that provides the intent for a file path.
func (m FileIntentModel) IntentFunc() IntentFunc {
	return m.GetFileIntent
}

// togglePane switches focus between left and right panes
func (m FileIntentModel) togglePane() FileIntentModel {
	if m.layout != nil {
		m.layout.ToggleFocus()
	}
	return m
}

// treeFocused returns true if the tree (left) pane has focus.
func (m FileIntentModel) treeFocused() bool {
	if m.layout == nil {
		return true
	}
	return m.layout.TreeFocused()
}

// contentFocused returns true if the content (right) pane has focus.
func (m FileIntentModel) contentFocused() bool {
	if m.layout == nil {
		return false
	}
	return m.layout.ContentFocused()
}

// WithUpdatedYOffset updates the cached scroll position for a file
func (m FileIntentModel) WithUpdatedYOffset(path dt.RelFilepath, yOffset int) (_ FileIntentModel, err error) {

	m.Logger.Info("FileIntentModel.WithUpdatedYOffset(): updating file YOffset in commit plan", "filepath", path, "y_offset", yOffset)

	file, ok := m.commitPlan.GetFile(path)
	if !ok {
		m.Logger.Error("FileIntentModel.WithUpdatedYOffset(): file missing from commit plan", "filepath", path.ErrKV())
		err = NewErr(ErrFileMissingFromCommitPlan, path.ErrKV())
		goto end
	}

	// Update file YOffset, then update commit plan
	m.commitPlan.SetFile(file.WithYOffset(yOffset))
end:
	return m, err
}

// handleLeftPaneFocus handles updates when left pane (tree) has focus
// Refactored to use async message-driven loading (no blocking I/O in hot path)
//
//goland:noinspection GoAssignmentToReceiver
func (m FileIntentModel) handleLeftPaneFocus(msg tea.Msg) (_ FileIntentModel, cmd tea.Cmd) {
	m.Logger.Info("FileIntentModel.handleLeftPaneFocus()", teaMsgAttrs(msg))

	// Remember previous selection BEFORE delegating to tree
	previousNode := m.FolderTree.FocusedNode()

	m.Logger.Info("teatree.handleLeftPaneFocus()", teaMsgAttrs(msg))
	// Delegate message to tree (may change selection)
	m.FolderTree, cmd = m.FolderTree.Update(msg)

	// Get current selection AFTER tree processing
	currentNode := m.FolderTree.FocusedNode()

	// Only proceed if selection ACTUALLY CHANGED
	// This prevents the message feedback loop: loadDirectoryViewMsg won't trigger another loadDirectoryViewMsg
	if currentNode == previousNode {
		m.Logger.Info("FileIntentModel.handleLeftPaneFocus()", "node_status", "unchanged")
		if !m.FilesTable.Ready() {
			cmd = tea.Batch(cmd, m.requestDirectoryViewCmd(currentNode))
		}
		return m, cmd // Selection unchanged, no need to check/load
	}
	m.Logger.Info("FileIntentModel.handleLeftPaneFocus()", "node_status", "changed")

	// Selection changed - update tracking
	m.lastSelectedNode = currentNode

	// Check what's now selected and trigger loads (no I/O here)
	selectedFile := m.FolderTree.SelectedFile()
	if selectedFile == nil {
		m.Logger.Info("FileIntentModel.handleLeftPaneFocus()", "node_status", "nil")
		return m, cmd
	}

	selectedNode := currentNode
	if !selectedNode.HasChildren() {
		m.Logger.Info("FileIntentModel.handleLeftPaneFocus()", "node_type", "file")
		// File selected - load file content (non-blocking)
		m.IsContentView = true

		// Use real path from node's text field (node.Text() returns unprefixed path)
		realPath := m.FolderTree.SelectedFilePath()

		cachedFile, cached := m.commitPlan.GetFile(realPath)
		switch {
		case cached && cachedFile.HasContent():
			// Already cached - just display it
			m.FileContent = m.FileContent.SetFile(cachedFile)
		default:
			// Only emit load command if not already cached
			cmd = tea.Batch(cmd, m.cmds.requestFileContentCmd(realPath))
		}
		goto end
	}
	m.Logger.Info("FileIntentModel.handleLeftPaneFocus()", "node_type", "directory")

	// Directory selected - load/reload directory view
	m.IsContentView = false
	cmd = tea.Batch(cmd, m.requestDirectoryViewCmd(selectedNode))

end:
	return m, cmd
}

// handleRightPaneFocus handles updates when right pane (content/table) has focus
//
//goland:noinspection GoAssignmentToReceiver
func (m FileIntentModel) handleRightPaneFocus(msg tea.Msg) (FileIntentModel, tea.Cmd) {
	var cmd tea.Cmd

	m.Logger.Info("FileIntentModel.handleRightPaneFocus()", teaMsgAttrs(msg))

	// Right pane has focus - delegate to either file content or directory table
	switch {
	case m.IsContentView:
		m.Logger.Info("FileIntentModel.handleLeftPaneFocus()", "node_type", "file")
		// File content has focus - handle scrolling
		m.FileContent, cmd = m.FileContent.Update(msg)

		// Update cache with current scroll position
		file := m.FolderTree.SelectedFile()
		if file != nil {
			var err error
			m.Logger.Info("FileIntentModel.handleLeftPaneFocus()", "selected_file", "found")
			m, err = m.WithUpdatedYOffset(file.Path, m.FileContent.YOffset())
			if err != nil {
				//goland:noinspection GoDfaErrorMayBeNotNil
				cmd = m.cmds.onInternalErrorCmd(fmt.Sprintf("Updating YOffset for %s", file.Path), err)
			}
		}

	default:
		m.Logger.Info("FileIntentModel.handleLeftPaneFocus()", "node_type", "directory")
		// Directory table has focus - handle navigation and intent changes
		m.FilesTable, cmd = m.FilesTable.Update(msg)
	}

	return m, cmd
}

// requestIntentChangeCmd inspects a key message to so it the kep-press matches
// the key associated with a FileIntent, and if yet it changes the
// intent for that file or all descendent files in a directory.
func (m FileIntentModel) requestIntentChangeCmd(fd gomion.FileIntent) (cmd tea.Cmd) {

	var node *teatree.Node[teatree.File]
	method := "FileIntentModel.requestIntentChangeCmd()"

	m.Logger.Info(method, "file_intent", fd)

	node = m.FolderTree.FocusedNode()
	if node == nil {
		m.Logger.Info(method, "focused_node", "nil")
		// No node selected, nothing to do
		goto end
	}

	// If this is a directory (has children), pass the node for cascading
	// If this is a file, just pass the path
	m.Logger.Info(method, "has_children", node.HasChildren())
	switch {
	case node.HasChildren():
		cmd = m.cmds.requestIntentChangeCmd(node, fd)
	default:
		cmd = m.cmds.requestIntentChangeCmd(node.Data().Path, fd)
	}
end:
	return cmd
}

func extractIntentFromKeyMsg(msg tea.Msg) (fd gomion.FileIntent) {
	// Handle intent change keys (c/o/g/e)
	keyMsg := keyMsgString(msg)
	if len(keyMsg) != 1 {
		goto end
	}
	fd = gomion.FileIntent(keyMsg[0])
end:
	return fd
}

func keyMsgString(msg tea.Msg) (key string) {
	// Handle intent change keys (c/o/g/e)
	keyMsg, err := dtx.AssertType[tea.KeyPressMsg](msg)
	if err != nil {
		goto end
	}
	key = keyMsg.String()
end:
	return key
}

// OnEnter implements StackViewer - called when view becomes active
func (m FileIntentModel) OnEnter() tea.Cmd {
	if m.FolderTree.HasTree() {
		// Re-entering from cache — just refresh table row styling
		// (intents may have changed in BatchAssignment).
		// refreshTable() reads cursor position from the existing grid,
		// so row and column position are preserved automatically.
		return m.cmds.refreshTableCmd()
	}
	return m.Init()
}

// OnExit implements StackViewer - called when view becomes inactive
// SetSize implements tealayout.StackView.
func (m *FileIntentModel) SetSize(width, height int) {
	m.terminalWidth = width
	m.terminalHeight = height
}

func (m FileIntentModel) OnExit() tea.Cmd {
	// Trigger immediate save to ensure all pending intent changes are persisted.
	// Without this, debounced saves (3s timer) may not fire if the user exits quickly.
	return func() tea.Msg {
		return saveCommitPlanMsg{
			repoRoot:   m.UserRepo.Root,
			modRelPath: m.modulePath,
			showAlert:  false,
		}
	}
}

// Breadcrumb implements StackViewer.
func (m FileIntentModel) Breadcrumb() teacrumbs.Crumb {
	text := string(m.goModulePath)
	if text == "" {
		// Fallback if go.mod wasn't readable
		text = string(m.modulePath)
		if text == "" {
			text = string(m.UserRepo.Root.Base())
		}
	}
	// Short: use last path segment of the module path
	short := text
	idx := strings.LastIndex(text, "/")
	if idx >= 0 {
		short = text[idx+1:]
	}
	return teacrumbs.NewCrumb(text, &teacrumbs.CrumbArgs{Short: short})
}

// CanDrillDown implements StackViewer - FileIntentModel can drill down to BatchAssignmentUI
func (m FileIntentModel) CanDrillDown() bool {
	return true
}

// CanDrillUp implements StackViewer - can always go back
func (m FileIntentModel) CanDrillUp() bool {
	return true
}

// HandleDrillDown implements StackViewer - creates BatchAssignmentModel for batch assignment
func (m FileIntentModel) HandleDrillDown(msg DrillDownMsg, args DrillDownArgs) (viewer StackViewer, err error) {
	var review *gompkg.CommitReview
	var reviewModel BatchAssignmentModel
	var cfgPlan *gomcfg.CommitPlanV1
	var commitFiles []dt.RelFilepath

	switch msg.Selector {
	case BatchAssignmentUI:
		// Use CommitReview from runtime CommitPlan for this module (may be nil if not loaded yet)
		review = m.commitPlan.GetCommitReview(m.modulePath)

		// If existing review, reconcile against current files
		if review != nil {
			// Prune files that were committed or removed
			_, err = review.PruneStaleFiles(m.commitPlan.Files)
			if err != nil {
				goto end
			}
		}

		// If no existing review, check config layer or create new
		if review == nil {
			// Convert to config layer to check for persisted CommitReview for this module
			cfgPlan = m.commitPlan.ToConfigV1()

			// Look up this module's review in the config layer
			var cfgReview *gomcfg.CommitReviewDataV1
			for i := range cfgPlan.CommitReviews {
				if cfgPlan.CommitReviews[i].ModulePath == string(m.modulePath) {
					cfgReview = &cfgPlan.CommitReviews[i]
					break
				}
			}

			switch cfgReview {
			case nil:
				commitFiles = m.commitPlan.GetFilesWithIntent(gomion.CommitIntent)
				commitFiles = m.filterFilesByScope(commitFiles)
				if len(commitFiles) == 0 {
					err = NewErr(ErrNoFilesMarkedCommit, "no files marked for commit")
					goto end
				}
				review = gompkg.NewCommitReview(m.UserRepo.Root, m.modulePath, &gompkg.CommitReviewArgs{
					Files: commitFiles,
				})
			default:
				review, err = gompkg.ParseCommitReview(cfgReview, m.UserRepo.Root, m.modulePath)
				if err != nil {
					err = NewErr(ErrParsingCommitReview, err)
					goto end
				}
				_, err = review.PruneStaleFiles(m.commitPlan.Files)
				if err != nil {
					goto end
				}
			}

			// Store review in CommitPlan so it gets saved
			m.commitPlan.SetCommitReview(m.modulePath, review)
			args.Logger.Info("HandleDrillDown: set commitPlan.CommitReview",
				"repo_root", m.UserRepo.Root,
				"module_path", m.modulePath,
				"num_batches", len(review.Batches))
		}

		// Get current commit-intent files for loading into fileBlocks
		// (files not in any group will appear under "Not Assigned")
		commitFiles = m.commitPlan.GetFilesWithIntent(gomion.CommitIntent)
		commitFiles = m.filterFilesByScope(commitFiles)

		// Prune review's file assignments to only contain in-scope files.
		// Without this, files from out-of-scope modules (e.g., appinfo/test, dtx/test)
		// leak into the BatchAssignment UI via review.ActiveBatch().FileAssignments.
		if len(m.commitGroupPaths) > 0 {
			scopedFiles := make(map[dt.RelFilepath]*gompkg.FileEntry, len(commitFiles))
			for _, fp := range commitFiles {
				if entry, ok := m.commitPlan.Files[fp]; ok {
					scopedFiles[fp] = entry
				}
			}
			_, err = review.PruneStaleFiles(scopedFiles)
			if err != nil {
				err = NewErr(ErrCreatingBatchAssignment, err)
				goto end
			}
		}

		// Create BatchAssignmentModel
		reviewModel, err = NewBatchAssignmentModel(BatchAssignmentModelArgs{
			Context:     args.Context,
			Logger:      args.Logger,
			Repo:        m.UserRepo,
			ModulePath:  m.modulePath,
			Review:      review,
			CommitFiles: commitFiles,
			Palette:     args.Palette,
			Theme:       args.Theme,
			Width:       args.Width,
			Height:      args.Height,
			IsVerified:  msg.IsVerified, // Pass through verification state
			KeyRegistry: args.KeyRegistry,
		})
		if err != nil {
			err = NewErr(ErrCreatingBatchAssignment, err)
			goto end
		}

		viewer = &reviewModel

	default:
		err = fmt.Errorf("unsupported drill-down selector: %s", msg.Selector)
	}

end:
	return viewer, err
}

// Message types for modal operations
type openApplyConfirmModalMsg struct {
	message string
}

type openNoIntentsModalMsg struct{}

// requestApplyIgnoresCmd checks for ignore/exclude intents and returns a command
// that sends a message to open the appropriate modal.
func (m FileIntentModel) requestApplyIgnoresCmd() (cmd tea.Cmd) {
	var ignoredFiles, excludedFiles []dt.RelFilepath
	var message string

	// Collect files with ignore/exclude intents
	ignoredFiles, excludedFiles = m.collectIgnoreExcludeFiles()

	// If no intents found, return command to show "no intents" modal
	if len(ignoredFiles) == 0 && len(excludedFiles) == 0 {
		cmd = func() tea.Msg {
			return openNoIntentsModalMsg{}
		}
		goto end
	}

	// Build detailed confirmation message
	message = m.buildConfirmMessage(ignoredFiles, excludedFiles)

	// Return command to open confirm modal with message
	cmd = func() tea.Msg {
		return openApplyConfirmModalMsg{message: message}
	}

end:
	return cmd
}

// collectIgnoreExcludeFiles scans commit plan and returns files with ignore/exclude intents.
func (m FileIntentModel) collectIgnoreExcludeFiles() (ignoredFiles, excludedFiles []dt.RelFilepath) {
	ignoredFiles = make([]dt.RelFilepath, 0)
	excludedFiles = make([]dt.RelFilepath, 0)

	for fp, entry := range m.commitPlan.Files {
		switch entry.Intent {
		case gomion.GitIgnoreIntent:
			ignoredFiles = append(ignoredFiles, fp)
		case gomion.GitExcludeIntent:
			excludedFiles = append(excludedFiles, fp)
		}
	}

	return ignoredFiles, excludedFiles
}

// buildConfirmMessage builds the detailed confirmation message showing which files will be written.
func (m FileIntentModel) buildConfirmMessage(ignoredFiles, excludedFiles []dt.RelFilepath) (message string) {
	var sb = gompkg.NewStringBuilder()

	// .gitignore section
	if len(ignoredFiles) > 0 {
		sb.WriteString(".gitignore (repo-wide):\n")
		maxShow := 5
		for i, file := range ignoredFiles {
			if i >= maxShow {
				remaining := len(ignoredFiles) - maxShow
				sb.WriteStringf("  [Plus %d more files]\n", remaining)
				break
			}
			sb.WriteStringf("  • %s\n", file)
		}
		sb.WriteString("\n")
	}

	// .git/info/exclude section
	if len(excludedFiles) > 0 {
		sb.WriteString(".git/info/exclude (local only):\n")
		maxShow := 5
		for i, file := range excludedFiles {
			if i >= maxShow {
				remaining := len(excludedFiles) - maxShow
				sb.WriteStringf("  [Plus %d more files]\n", remaining)
				break
			}
			sb.WriteStringf("  • %s\n", file)
		}
	}

	message = sb.String()
	return message
}

// Message type for apply ignores completion
// This bubbles up to AppModel which shows the alert
type applyIgnoresCompleteMsg struct {
	message string
}

// applyIgnoresCmd executes the apply logic: write patterns to files, remove from tree, show success.
// This is called after user confirms in the modal.
// Returns a command that sends applyIgnoresCompleteMsg when done.
func (m FileIntentModel) applyIgnoresCmd() (cmd tea.Cmd) {
	var result gompkg.ApplyIgnoreIntentsResult
	var err error

	// Apply ignore/exclude intents to git files (writes to .gitignore/.git/info/exclude and unstages files)
	result, err = gompkg.ApplyIgnoreIntents(m.Context(), m.commitPlan, m.UserRepo.Root)
	if err != nil {
		m.Logger.Error("Failed to apply ignore/exclude intents", "error", err)
		cmd = m.cmds.onErrorCmd("Failed to apply ignore/exclude patterns", err)
		goto end
	}

	m.Logger.Info("Applied ignore/exclude intents",
		"ignored_count", result.IgnoredCount,
		"excluded_count", result.ExcludedCount,
	)

	// Format success message and return command to complete the apply process
	cmd = func() tea.Msg {
		successMsg := m.formatSuccessMessage(result.IgnoredCount, result.ExcludedCount)
		return applyIgnoresCompleteMsg{
			message: successMsg,
		}
	}

end:
	return cmd
}

// formatSuccessMessage formats the success message based on counts (FOLLOWS ClearPath).
// Returns messages like: "Ignored one (1) file", "Excluded three (3) files", "Ignored/excluded four (4) files"
func (m FileIntentModel) formatSuccessMessage(ignoredCount, excludedCount int) (message string) {
	var fileTypes string

	count := ignoredCount + excludedCount

	switch {
	case ignoredCount != 0 && excludedCount == 0:
		count = ignoredCount
		fileTypes = "ignored"

	case excludedCount != 0 && ignoredCount == 0:
		count = ignoredCount
		fileTypes = "excluded"

	default:
		fileTypes = "ignored or excluded"
	}
	switch count {
	case 1:
		message = "One (1) file excluded"
	default:
		message = fmt.Sprintf("%s (%d) files %s", toWords(count), count, fileTypes)
	}
	return message
}

// removeAppliedFilesFromPlan removes files with applied ignore/exclude intents from commit plan.
func (m FileIntentModel) removeAppliedFilesFromPlan(ignoredFiles, excludedFiles []dt.RelFilepath) {
	// Remove ignored files from plan
	for _, fp := range ignoredFiles {
		delete(m.commitPlan.Files, fp)
	}

	// Remove excluded files from plan
	for _, fp := range excludedFiles {
		delete(m.commitPlan.Files, fp)
	}
}

// collectExpandedNodeIDs recursively collects IDs of all expanded nodes in the tree
func (m FileIntentModel) collectExpandedNodeIDs() map[string]bool {
	expandedIDs := make(map[string]bool)

	// Get the tree from the model
	tree := m.FolderTree.Tree()
	if tree == nil {
		return expandedIDs
	}

	// Walk all root nodes
	for _, root := range tree.Nodes() {
		m.collectExpandedFromNode(root, expandedIDs)
	}

	return expandedIDs
}

// collectExpandedFromNode recursively walks a node and its children, collecting expanded node IDs
func (m FileIntentModel) collectExpandedFromNode(node *teatree.FileNode, expandedIDs map[string]bool) {
	if node == nil {
		return
	}

	// If this node is expanded, record its ID
	if node.IsExpanded() {
		expandedIDs[node.ID()] = true
	}

	// Recursively check all children (regardless of expansion state)
	for _, child := range node.Children() {
		m.collectExpandedFromNode(child, expandedIDs)
	}
}

// restoreTreeState restores expansion state and focus to the rebuilt tree
func (m FileIntentModel) restoreTreeState(expandedNodeIDs map[string]bool, focusedNodeID string) {
	tree := m.FolderTree.Tree()
	if tree == nil {
		return
	}

	// Restore expanded state for all nodes that still exist
	for _, root := range tree.Nodes() {
		m.restoreExpandedState(root, expandedNodeIDs)
	}

	// Restore focused node if it still exists
	if focusedNodeID != "" {
		m.FolderTree.SetFocusedNode(focusedNodeID)
	}
}

// restoreExpandedState recursively walks a node and restores expansion state from the saved IDs
func (m FileIntentModel) restoreExpandedState(node *teatree.FileNode, expandedNodeIDs map[string]bool) {
	if node == nil {
		return
	}

	// If this node was expanded in the old tree, expand it in the new tree
	if expandedNodeIDs[node.ID()] {
		node.SetExpanded(true)
	}

	// Recursively restore state for all children
	for _, child := range node.Children() {
		m.restoreExpandedState(child, expandedNodeIDs)
	}
}

// removeDeletedFilesFromTree surgically removes nodes for files that are no longer in CommitPlan.Files
// This preserves tree state (expansion, focus) much better than rebuilding
func (m FileIntentModel) removeDeletedFilesFromTree() {
	tree := m.FolderTree.Tree()
	if tree == nil {
		return
	}

	// Build set of file paths still in the plan
	existingFiles := make(map[dt.RelFilepath]bool, len(m.commitPlan.Files))
	for fp := range m.commitPlan.Files {
		existingFiles[fp] = true
	}

	// Walk tree and collect nodes to remove
	var nodesToRemove []*teatree.FileNode
	for _, root := range tree.Nodes() {
		m.collectNodesToRemove(root, existingFiles, &nodesToRemove)
	}

	// Check if focused node will be removed - if so, find a safe fallback
	focusedNode := tree.FocusedNode()
	var newFocusNode *teatree.FileNode
	if focusedNode != nil && m.nodeWillBeRemoved(focusedNode, nodesToRemove) {
		// Try to find a sibling, parent, or any other valid node
		newFocusNode = m.findSafeFocusNode(focusedNode, nodesToRemove)
	}

	// Remove collected nodes
	for _, node := range nodesToRemove {
		m.removeNode(node)
	}

	// Restore focus if it was lost
	if newFocusNode != nil {
		tree.SetFocusedNode(newFocusNode.ID())
	} else if tree.FocusedNode() == nil {
		// If focus is completely lost, set to first visible node
		visible := tree.VisibleNodes()
		if len(visible) > 0 {
			tree.SetFocusedNode(visible[0].ID())
		}
	}
}

// collectNodesToRemove recursively finds file nodes that should be removed
func (m FileIntentModel) collectNodesToRemove(node *teatree.FileNode, existingFiles map[dt.RelFilepath]bool, toRemove *[]*teatree.FileNode) {
	if node == nil {
		return
	}

	// Check children first (depth-first)
	for _, child := range node.Children() {
		m.collectNodesToRemove(child, existingFiles, toRemove)
	}

	// If this is a file node (has metadata) and it's not in the plan, mark for removal
	file := node.Data()
	if file != nil && file.HasMeta() {
		if !existingFiles[file.Path] {
			*toRemove = append(*toRemove, node)
		}
	}
}

// removeNode removes a node from its parent and cleans up empty directories
func (m FileIntentModel) removeNode(node *teatree.FileNode) {
	if node == nil || node.IsRoot() {
		return
	}

	parent := node.Parent()
	if parent == nil {
		return
	}

	// Remove from parent by ID
	parent.RemoveChild(node.ID())

	// If parent is now empty (and is a directory), remove it too
	if !parent.HasChildren() && !parent.IsRoot() {
		m.removeNode(parent)
	}
}

// nodeWillBeRemoved checks if a node is in the removal list
func (m FileIntentModel) nodeWillBeRemoved(node *teatree.FileNode, nodesToRemove []*teatree.FileNode) bool {
	for _, n := range nodesToRemove {
		if n.ID() == node.ID() {
			return true
		}
	}
	return false
}

// findSafeFocusNode finds an appropriate node to focus when current node is being removed
// Priority: next sibling, prev sibling, parent, any visible node not being removed
func (m FileIntentModel) findSafeFocusNode(currentNode *teatree.FileNode, nodesToRemove []*teatree.FileNode) *teatree.FileNode {
	parent := currentNode.Parent()
	if parent == nil {
		return nil
	}

	siblings := parent.Children()
	currentIndex := -1

	// Find current node's position among siblings
	for i, sibling := range siblings {
		if sibling.ID() == currentNode.ID() {
			currentIndex = i
			break
		}
	}

	if currentIndex == -1 {
		return nil
	}

	// Try next sibling (not being removed)
	for i := currentIndex + 1; i < len(siblings); i++ {
		if !m.nodeWillBeRemoved(siblings[i], nodesToRemove) {
			return siblings[i]
		}
	}

	// Try previous sibling (not being removed)
	for i := currentIndex - 1; i >= 0; i-- {
		if !m.nodeWillBeRemoved(siblings[i], nodesToRemove) {
			return siblings[i]
		}
	}

	// Try parent (if not being removed and not root)
	if !parent.IsRoot() && !m.nodeWillBeRemoved(parent, nodesToRemove) {
		return parent
	}

	// Last resort: find any visible node not being removed
	tree := m.FolderTree.Tree()
	if tree != nil {
		for _, visible := range tree.VisibleNodes() {
			if !m.nodeWillBeRemoved(visible, nodesToRemove) {
				return visible
			}
		}
	}

	return nil
}

// =============================================================================
// ModuleInfoProvider implementation
// =============================================================================

// Ensure FileIntentModel implements ModuleInfoProvider
var _ ModuleInfoProvider = (*FileIntentModel)(nil)

// ModuleInfo returns information about the module being viewed
func (m FileIntentModel) ModuleInfo() *goutils.ModuleInfo {
	var repoRoot dt.DirPath
	if m.UserRepo != nil {
		repoRoot = m.UserRepo.Root
	}
	return goutils.NewModuleInfo(m.moduleDir, m.modulePath, repoRoot, "")
}

// =============================================================================
// Verification Gating
// =============================================================================

// isVerificationValid checks if verification passed and is not stale
func (m FileIntentModel) isVerificationValid(currentHash string) bool {
	if m.commitPlan == nil {
		m.Logger.Info("isVerificationValid: commitPlan is nil")
		return false
	}
	configPlan := m.commitPlan.ToConfigV1()
	valid := configPlan.IsVerificationValid(string(m.modulePath), currentHash)
	m.Logger.Info("isVerificationValid",
		"modulePath", m.modulePath,
		"currentHash", currentHash,
		"valid", valid,
		"hasVerificationState", m.commitPlan.VerificationState != nil)
	return valid
}

// computeCurrentFilesHash computes hash of files marked for commit
func (m FileIntentModel) computeCurrentFilesHash() string {
	if m.commitPlan == nil {
		return ""
	}
	// Get all files marked for commit
	commitFiles := m.commitPlan.GetFilesWithIntent(gomion.CommitIntent)
	return gompkg.ComputeStagingHash(commitFiles)
}

// =============================================================================
// VerifiedStateUpdater implementation
// =============================================================================

// WithVerified updates the verification state on this view.
func (m FileIntentModel) WithVerified(verified bool) StackViewer {
	m.isVerified = verified
	return &m
}

// =============================================================================
// GuideDataProvider implementation
// =============================================================================

// BuildGuideData returns context-aware workflow guidance for the file intent view.
func (m FileIntentModel) BuildGuideData() (data teaguide.GuideData) {
	var recommended []teaguide.GuideItem
	var available []teaguide.GuideItem
	var blocked []teaguide.GuideItem
	var hasCommitFiles bool

	data.Title = "What's Next?"

	// Check if any files are marked for commit
	if m.commitPlan != nil {
		commitFiles := m.commitPlan.GetFilesWithIntent(gomion.CommitIntent)
		hasCommitFiles = len(commitFiles) > 0
	}

	switch {
	case !hasCommitFiles:
		// No files marked for commit — recommend assigning intents
		recommended = append(recommended, teaguide.GuideItem{
			KeyDisplay: "[C/I/O/X]",
			Label:      "Assign File Intents",
			Prose:      "Select files in the tree and mark them: [C]ommit, [I]gnore, [O]mit, or e[X]clude. Files marked Commit will be included in the next commit.",
		})
		blocked = append(blocked, teaguide.GuideItem{
			Label:       "Run verification",
			BlockReason: "no files marked for commit",
		})
		blocked = append(blocked, teaguide.GuideItem{
			Label:       "Review commits",
			BlockReason: "no files marked for commit",
		})

	case !m.isVerified:
		// Files marked but not verified
		recommended = append(recommended, teaguide.GuideItem{
			ActionKey:  "v",
			KeyDisplay: "[V]",
			Label:      "Verify",
			Prose:      "Run verification (go mod tidy, vet, test, lint) before reviewing commits.",
		})
		// Review is possible but warned
		available = append(available, teaguide.GuideItem{
			ActionKey:  "enter",
			KeyDisplay: "[Enter]",
			Label:      "Review Commits (unverified)",
		})

	default:
		// Verified — recommend reviewing commits
		recommended = append(recommended, teaguide.GuideItem{
			ActionKey:  "enter",
			KeyDisplay: "[Enter]",
			Label:      "Review Commits",
			Prose:      "Verification passed. Enter to assign files to commit groups, generate messages, and commit.",
		})
	}

	// Always-available actions (derived from key registry)
	available = append(available,
		teaguide.NewGuideItem(m.keyMeta("file-intent.tab"), nil),
		teaguide.NewGuideItem(m.keyMeta("file-intent.back"), nil),
		teaguide.NewGuideItem(m.keyMeta("app.refresh"), nil),
		teaguide.NewGuideItem(m.keyMeta("app.help"), nil),
	)

	// Build sections
	data.Sections = append(data.Sections, teaguide.GuideSection{
		Priority: teaguide.PriorityRecommended,
		Heading:  "Recommended",
		Items:    recommended,
	})
	if len(available) > 0 {
		data.Sections = append(data.Sections, teaguide.GuideSection{
			Priority: teaguide.PriorityAvailable,
			Heading:  "Also Available",
			Items:    available,
		})
	}
	if len(blocked) > 0 {
		data.Sections = append(data.Sections, teaguide.GuideSection{
			Priority: teaguide.PriorityBlocked,
			Heading:  "Not Yet Available",
			Items:    blocked,
		})
	}

	return data
}
