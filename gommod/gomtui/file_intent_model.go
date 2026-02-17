package gomtui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/gomion/gommod/bubblemodal"
	"github.com/mikeschinkel/gomion/gommod/bubblestatus"
	"github.com/mikeschinkel/gomion/gommod/bubbletree"
	"github.com/mikeschinkel/gomion/gommod/bubbleutils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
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
	Keys   FileIntentKeyMap // Keyboard bindings
	Logger *slog.Logger
	cmds   *CommandInvoker

	// Layout dimensions
	terminalWidth  int
	terminalHeight int
	leftPaneWidth  int

	// UI components
	FolderTree    FileIntentTreeModel // Hierarchical tree view of files
	FileContent   FileContentModel    // File content display (for file selection)
	FilesTable    FilesTableModel     // Files table display (for directory selection)
	IsContentView bool                // false = showing directory table, true = showing file content
	FocusPane     Pane                // Which pane has focus (left or right)

	// Modal dialogs
	confirmApplyModal  bubblemodal.ModalModel  // Yes/No confirmation for applying ignore/exclude intents
	noIntentsModal     bubblemodal.ModalModel  // OK alert when no intents to apply
	verifyWarningModal bubblemodal.ChoiceModel // Warning modal for unverified actions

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
	lastSelectedNode *bubbletree.FileNode // ← ADD THIS

	// Non-leaf dependency warning
	hasDependencies bool // True if module has in-flux dependencies (cannot be released)

	// State
	Err     error           // Any error to display
	context context.Context // Context for async operations
}

// FileIntentModelArgs contains parameters for creating a new FileIntentModel
type FileIntentModelArgs struct {
	Context         context.Context
	Logger          *slog.Logger
	UserRepo        *gitutils.Repo
	ModulePath      dt.RelDirPath
	CommitPlan      *gompkg.CommitPlan  // Pointer to entire plan (for repo mode + timestamp updates)
	PlanFileset     *gompkg.PlanFileset // Pointer to specific module in commitPlan.Modules[modulePath]
	Width           int
	Height          int
	CommitScope     gomion.CommitScope // "module" or "repo"
	HasDependencies bool               // True if module has in-flux dependencies (non-leaf)
}

// NewFileIntentModel creates a new file intent model
func NewFileIntentModel(args FileIntentModelArgs) (m FileIntentModel) {
	if args.Height == 0 || args.Width == 0 {
		panic("gomtui.NewFileIntentModel called before height or width set via tea.WindowSizeMsg")
	}

	m = FileIntentModel{
		Keys:            DefaultFileIntentKeyMap(),
		context:         args.Context,
		Logger:          args.Logger,
		cmds:            NewCommandInvoker(args.Context, args.Logger),
		terminalWidth:   args.Width,
		terminalHeight:  args.Height,
		UserRepo:        args.UserRepo,
		modulePath:      args.ModulePath,
		commitPlan:      args.CommitPlan,
		planFileset:     args.PlanFileset,
		moduleDir:       dt.DirPathJoin(args.UserRepo.Root, args.ModulePath),
		CommitScope:     gomion.ModuleScope, // Default to module scope
		FocusPane:       LeftPane,
		hasDependencies: args.HasDependencies,
		//FileCache:      make(FileCache),
		dirMetaLoaded: make(map[dt.RelDirPath]struct{}),
	}

	// For root modules, track the synthetic prefix that was added to paths
	// This prefix must be stripped when loading files from disk
	if args.ModulePath == "" {
		m.syntheticPrefix = string(args.UserRepo.Root.Base()) + "/"
	}

	// Create tree component
	if !args.CommitPlan.HasFiles() {
		m.FolderTree = NewEmptyFileIntentTreeModel(
			"No changed files available for commit in current module.\n\nUse 'm' to toggle between module and repository scope.",
			m.PaneInnerHeight(),
			m.IntentFunc(),
		)
		goto end
	}

	m.FolderTree = NewFileIntentTreeModel(FileIntentTreeModelArgs{
		CommitPlan:  args.CommitPlan,
		Height:      m.PaneInnerHeight(),
		IntentFunc:  m.IntentFunc(),
		Logger:      args.Logger,
		CommitScope: args.CommitScope,
		ModulePath:  args.ModulePath,
	})
	m.FileContent = NewFileContentModel(
		m.RightPaneInnerWidth(),
		m.PaneInnerHeight(),
		args.Logger,
	)

	// Initialize modal dialogs
	m.confirmApplyModal = bubblemodal.NewYesNoModal(
		"", // Message will be set dynamically before opening
		&bubblemodal.ModelArgs{
			Title:      "Apply Ignore/Exclude Patterns?",
			DefaultYes: true,
		},
	).SetSize(args.Width, args.Height)

	m.noIntentsModal = bubblemodal.NewOKModal(
		"No ignore/exclude intents to apply",
		&bubblemodal.ModelArgs{
			Title: "No Changes",
		},
	).SetSize(args.Width, args.Height)

	m.verifyWarningModal = bubblemodal.NewChoiceModal(&bubblemodal.ChoiceModelArgs{
		ScreenWidth:  args.Width,
		ScreenHeight: args.Height,
		Title:        "Warning",
		Message:      "Code has not been verified.\n\nRecommendations may be invalid if\nverification fails.",
		Options: []bubblemodal.ChoiceOption{
			{Label: "Continue anyway", Hotkey: 'c', ID: "continue"},
			{Label: "Run verification", Hotkey: 'v', ID: "verify"},
		},
		DefaultIndex: 1, // Focus "Run verification" by default
	})

end:
	return m
}

// Ensure FileIntentModel implements tea.Model and UIViewer
var _ tea.Model = (*FileIntentModel)(nil)
var _ UIViewer = (*FileIntentModel)(nil)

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

	// File - load file content
	m.IsContentView = true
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
func (m FileIntentModel) requestDirectoryViewCmd(node *bubbletree.FileNode) tea.Cmd {
	if !node.HasChildren() {
		return nil
	}

	file := m.FolderTree.SelectedFile()
	if file == nil {
		return nil
	}

	relPath := dt.RelDirPath(file.Path)
	childFiles := GetNodeChildData[bubbletree.File](node)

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

// Update handles messages and updates the model (implements tea.Model)
//
//goland:noinspection GoAssignmentToReceiver
func (m FileIntentModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	m.Logger.Info("FileIntentModel.Update()", teaMsgAttrs(msg))

	// Let modals handle message first (if open)
	// Modal returns non-nil cmd when it handles the message
	if m.confirmApplyModal.IsOpen() {
		var modalModel tea.Model
		modalModel, cmd = m.confirmApplyModal.Update(msg)
		if cmd != nil {
			m.confirmApplyModal = modalModel.(bubblemodal.ModalModel)
			return m, cmd
		}
	}
	if m.noIntentsModal.IsOpen() {
		var modalModel tea.Model
		modalModel, cmd = m.noIntentsModal.Update(msg)
		if cmd != nil {
			m.noIntentsModal = modalModel.(bubblemodal.ModalModel)
			return m, cmd
		}
	}
	if m.verifyWarningModal.IsOpen() {
		var modalModel tea.Model
		modalModel, cmd = m.verifyWarningModal.Update(msg)
		if cmd != nil {
			m.verifyWarningModal = modalModel.(bubblemodal.ChoiceModel)
			return m, cmd
		}
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:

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

		case key.Matches(msg, m.Keys.ReviewCommits):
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

			// Verification valid - proceed with drill down
			cmds = appendCmd(cmds, func() tea.Msg {
				return DrillDownMsg{
					Selector:   BatchAssignmentUI,
					RepoRoot:   m.UserRepo.Root,
					ModulePath: string(m.modulePath),
					Breadcrumb: Breadcrumb{Text: "Commit Review"},
					IsVerified: true, // Verification passed
				}
			})

		default:
			if m.FocusPane == LeftPane {
				// See if key pressed for KeyMsg indicates a valid file intent to change
				// when tree has focus.
				if intent, matched := m.Keys.IntentFromKeyMsg(msg); matched {
					cmds = appendCmd(cmds, m.requestIntentChangeCmd(intent))
				}
			}

			// TODO: Should we delegate to Foldertree.Update() or other kids here?
		}

	case screenDimensionsMsg:
		// Capture the screen dimensions
		m.terminalWidth = msg.Width
		m.terminalHeight = msg.Height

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
		// Rebuild table with current files from commit plan
		// TODO: Implement table refresh if needed
		// For now, switching between tree/table views will naturally refresh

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

	case bubblemodal.AnsweredYesMsg:
		// User confirmed apply - execute apply logic
		cmds = appendCmd(cmds, m.applyIgnoresCmd())

	case bubblemodal.AnsweredNoMsg, bubblemodal.ClosedMsg:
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

	case bubblemodal.ChoiceSelectedMsg:
		// Handle verification warning modal choices
		switch msg.OptionID {
		case "continue":
			// User chose "Continue anyway" - proceed to BatchAssignmentUI without verification
			cmds = appendCmd(cmds, func() tea.Msg {
				return DrillDownMsg{
					Selector:   BatchAssignmentUI,
					RepoRoot:   m.UserRepo.Root,
					ModulePath: string(m.modulePath),
					Breadcrumb: Breadcrumb{Text: "Commit Review"},
					IsVerified: false, // Entering without verification
				}
			})
		case "verify":
			// User chose "Run verification" - trigger verification, stay in FileIntentUI
			cmds = appendCmd(cmds, func() tea.Msg {
				return verifyStartMsg{moduleInfo: m.ModuleInfo()}
			})
		}

	case bubblemodal.ChoiceCancelledMsg:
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
		cmds = appendCmd(cmds, m.cmds.loadFileContentCmd(m.UserRepo.Root, msg.path))

	case fileContentLoadedMsg:
		// File content loaded successfully - cache it and display
		m.IsContentView = true // Show file content (not directory table)
		m.commitPlan.SetFile(bubbletree.NewFile(msg.path, &msg.content))
		m.FileContent = m.FileContent.SetContent(msg.content, msg.yOffset)

	case reloadTableMsg:
		m.FilesTable = NewFilesTableModel(FilesTableModelArgs{
			Cmds:       m.cmds,
			RelPath:    msg.relDirPath,
			Files:      msg.childFiles,
			IntentFunc: m.IntentFunc(),
			Width:      m.RightPaneInnerWidth(),
			Height:     m.PaneHeight(),
		})

		m.dirMetaLoaded[msg.relDirPath] = struct{}{}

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
				// Silently ignore errors in background loading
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
			content, yOffset, err := loadFileContent(m.UserRepo.Root, msg.path)
			if err == nil {
				// Cache it (no need to show in UI, just background caching)
				// Cache update happens synchronously in Update(), no race conditions
				file := bubbletree.NewFile(msg.path, &content).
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
		switch m.FocusPane {
		case LeftPane:
			m, cmd = m.handleLeftPaneFocus(msg)
			cmds = appendCmd(cmds, cmd)
		case RightPane:
			m, cmd = m.handleRightPaneFocus(msg)
			cmds = appendCmd(cmds, cmd)
		default:
			// Here to stop Goland from complaining
		}
	}
	return m, tea.Batch(cmds...)
}

var (
	ErrLoadingFile = errors.New("error loading file")
)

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
func (m FileIntentModel) View() string {
	m.Logger.Info("FileIntentModel.View()")
	// Check for errors
	if m.Err != nil {
		if errors.Is(m.Err, ErrNoChangedFiles) {
			return "No changed files to display.\n\nPress q to quit."
		}
		return fmt.Sprintf("Error: %v\n\nPress q to quit.", m.Err)
	}

	var sb strings.Builder

	// Calculate border colors based on focus
	leftBorderColor := GrayColor
	rightBorderColor := GrayColor

	if m.FocusPane == LeftPane {
		leftBorderColor = CyanColor
	} else if m.FocusPane == RightPane {
		rightBorderColor = CyanColor
	}

	// Create styled panes
	basePaneStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		Height(m.PaneInnerHeight())

	leftPane := basePaneStyle.
		PaddingLeft(1).
		PaddingRight(1).
		BorderForeground(lipgloss.Color(leftBorderColor)).
		Render(m.FolderTree.View())

	// Render right pane based on view type
	var rightPane string
	switch {
	case m.IsContentView:
		// File content needs a pane wrapper with borders
		// basePaneStyle already has Height set to PaneInnerHeight(), don't override
		rightPane = basePaneStyle.
			Width(m.RightPaneWidth()).
			PaddingLeft(1).
			BorderForeground(lipgloss.Color(rightBorderColor)).
			Render(m.FileContent.View())
	case m.FilesTable.Ready():
		w, h := m.RightPaneInnerWidth(), m.PaneHeight()
		// Table already has its own borders - render directly
		m.FilesTable = m.FilesTable.SetBorderColor(rightBorderColor).SetSize(w, h)
		rightPane = m.FilesTable.View()
	}

	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)

	sb.WriteString(body)

	view := sb.String()

	// Overlay non-leaf dependency warning if module has dependencies
	if m.hasDependencies {
		view = m.overlayDependencyWarning(view)
	}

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

	return view
}

// overlayDependencyWarning overlays the "DEPENDENCIES IN-FLUX" warning over the bottom border of the tree view
func (m FileIntentModel) overlayDependencyWarning(mainView string) string {
	warningText := "DEPENDENCIES IN-FLUX"

	// Style the warning text with yellow background and black text for visibility
	warningStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("220")). // Yellow background
		Foreground(lipgloss.Color("0")).   // Black text
		Bold(true).
		Padding(0, 1) // Add padding on left/right

	styledWarning := warningStyle.Render(warningText)

	// Calculate position: over the bottom border of the left pane (tree)
	// The tree pane height is PaneHeight(), so the bottom border is at that row
	// We want to position it centered horizontally in the left pane
	mainLines := strings.Split(mainView, "\n")
	mainHeight := len(mainLines)

	// Position at the bottom border of the tree (last row of tree pane)
	row := m.PaneHeight() - 1
	if row < 0 {
		row = 0
	}
	if row >= mainHeight {
		row = mainHeight - 1
	}

	// Center horizontally in the left pane
	leftPaneWidth := m.LeftPaneWidth()
	warningWidth := lipgloss.Width(styledWarning)
	col := (leftPaneWidth - warningWidth) / 2
	if col < 0 {
		col = 0
	}

	return bubblemodal.OverlayModal(mainView, styledWarning, row, col)
}

// Ready  returns true if this model is ready to accept update messages
// CanView implements UIViewer - returns true if model is initialized and ready
func (m FileIntentModel) CanView() bool {
	return m.Logger != nil &&
		m.HasDimensions() &&
		m.commitPlan != nil &&
		m.FolderTree.HasTree()
}

// GetKeyBindings implements UIViewer - returns view-specific key bindings
func (m FileIntentModel) GetKeyBindings() []bubbleutils.KeyMeta {
	return []bubbleutils.KeyMeta{
		{
			ID:             bubbleutils.MustParseKeyIdentifier("file-intent.tab"),
			Binding:        m.Keys.TogglePane,
			StatusBar:      true,
			StatusBarLabel: "Switch pane",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Switch between tree and content panes",
		},
		{
			ID:             bubbleutils.MustParseKeyIdentifier("file-intent.back"),
			Binding:        m.Keys.Back,
			StatusBar:      true,
			StatusBarLabel: "Back",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Return to commit targets view",
		},
		{
			ID:             bubbleutils.MustParseKeyIdentifier("file-intent.review-commits"),
			Binding:        m.Keys.ReviewCommits,
			StatusBar:      true,
			StatusBarLabel: "Review",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Enter commit review mode to organize changes into commits",
		},
		{
			ID:        bubbleutils.MustParseKeyIdentifier("file-intent.commit"),
			Binding:   m.Keys.Commit,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Mark file for inclusion in next commit",
		},
		{
			ID:        bubbleutils.MustParseKeyIdentifier("file-intent.omit"),
			Binding:   m.Keys.Omit,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Omit file from commit (no action)",
		},
		{
			ID:        bubbleutils.MustParseKeyIdentifier("file-intent.ignore"),
			Binding:   m.Keys.Ignore,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Add file pattern to .gitignore",
		},
		{
			ID:        bubbleutils.MustParseKeyIdentifier("file-intent.exclude"),
			Binding:   m.Keys.Exclude,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Add file pattern to .git/info/exclude",
		},
		{
			ID:        bubbleutils.MustParseKeyIdentifier("file-intent.save"),
			Binding:   m.Keys.Save,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Manually save commit plan to disk",
		},
		{
			ID:             bubbleutils.MustParseKeyIdentifier("file-intent.verify"),
			Binding:        m.Keys.Verify,
			StatusBar:      true,
			StatusBarLabel: "Verify",
			HelpModal:      true,
			Category:       "Actions",
			HelpText:       "Run verification (vet, test, lint)",
		},
	}
}

// StatusMenuItems implements UIViewer - returns dynamic status bar menu items.
func (m FileIntentModel) StatusMenuItems() []bubblestatus.MenuItem {
	return []bubblestatus.MenuItem{
		bubblestatus.NewMenuItemFromBinding(m.Keys.TogglePane, "Switch pane"),
		bubblestatus.NewMenuItemFromBinding(m.Keys.Back, "Back"),
		bubblestatus.NewMenuItemFromBinding(m.Keys.ReviewCommits, "Review"),
		bubblestatus.NewMenuItemFromBinding(m.Keys.Verify, "Verify"),
	}
}

// StatusIndicators implements UIViewer - returns right-side status indicators.
func (m FileIntentModel) StatusIndicators() (indicators []bubblestatus.StatusIndicator) {
	if m.hasDependencies {
		indicators = append(indicators, bubblestatus.StatusIndicator{
			Text:  "DEPS IN-FLUX",
			Style: lipgloss.NewStyle().Foreground(lipgloss.Color("220")), // Yellow
		})
	}
	return indicators
}

// HasDimensions returns true if terminal height and width are set, IOW if the
// constructor NewFileIntentModel() as called to instantiate it.
func (m FileIntentModel) HasDimensions() bool {
	return m.terminalWidth > 0 && m.terminalHeight > 0
}

// Resize updates the sizes of the layout'a components
func (m FileIntentModel) Resize() FileIntentModel {
	m.Logger.Info("FileIntentModel.Resize()")
	m.FolderTree = m.FolderTree.SetSize(m.LeftPaneWidth(), m.PaneInnerHeight())
	m.FileContent = m.FileContent.SetSize(m.RightPaneInnerWidth(), m.PaneInnerHeight())
	if !m.IsContentView {
		m.FilesTable = m.FilesTable.SetSize(m.RightPaneInnerWidth(), m.PaneHeight())
	}
	// Resize modals
	m.confirmApplyModal = m.confirmApplyModal.SetSize(m.terminalWidth, m.terminalHeight)
	m.noIntentsModal = m.noIntentsModal.SetSize(m.terminalWidth, m.terminalHeight)
	m.verifyWarningModal = m.verifyWarningModal.SetSize(m.terminalWidth, m.terminalHeight)
	return m
}

// LeftPaneWidth returns the width for the left tree pane.
func (m FileIntentModel) LeftPaneWidth() int {
	return m.FolderTree.LayoutWidth()
}

// RightPaneWidth returns the total width for the right pane including chrome.
// Used when rendering file content (which needs explicit width for pane wrapper).
//
// Calculation: terminalWidth - leftPaneWidth - LeftPaneChromeWidth
func (m FileIntentModel) RightPaneWidth() int {
	return m.terminalWidth - m.LeftPaneWidth() - LeftPaneChromeWidth
}

// RightPaneInnerWidth returns the width for the right content/table pane.
//
// Calculation: terminalWidth - leftPaneWidth - LeftPaneChromeWidth + empiricalOffset
// - empiricalOffset (+2): lipgloss version mismatch between v1.1.0 and v0.5.0
//
// IMPORTANT: The +2 offset is empirically determined due to lipgloss version mismatch:
// - Project uses lipgloss v1.1.0
// - bubble-table uses lipgloss v0.5.0
// - Border/padding calculations differ between versions
//
// When bubble-table is updated to lipgloss v2, this may need adjustment.
func (m FileIntentModel) RightPaneInnerWidth() int {
	const empiricalOffset = 2 // lipgloss version mismatch compensation
	return m.terminalWidth - m.LeftPaneWidth() - LeftPaneChromeWidth + empiricalOffset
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
// - ModuleScope: uses current planFileset only
// - RepoScope: finds which module the file belongs to, or uses repo-level Files if not in any module
func (m FileIntentModel) GetFileIntent(path dt.RelFilepath) (fi gomion.FileIntent) {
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
// - ModuleScope: updates current planFileset only
// - RepoScope: finds which module the file belongs to, or uses repo-level Files if not in any module
// The map is accessed via pointer, so changes are visible to all callbacks.
// For recursive updates (directories), handle at call site.
func (m FileIntentModel) SetFileIntent(path dt.RelFilepath, fi gomion.FileIntent) FileIntentModel {
	if m.commitPlan.CommitScope == gomion.ModuleScope {
		m.planFileset.SetFileIntent(path, fi)
		goto end
	}
	m.commitPlan.SetFileIntent(path, fi)
end:
	return m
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
	m.Logger.Info("FileIntentModel.togglePane()", "old_pane", m.FocusPane.String())
	switch m.FocusPane {
	case LeftPane:
		m.FocusPane = RightPane
	default:
		m.FocusPane = LeftPane
	}
	m.Logger.Info("FileIntentModel.togglePane()", "new_pane", m.FocusPane.String())
	return m
}

var ErrFileMissingFromCommitPlan = errors.New("file missing from commit plan")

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

	m.Logger.Info("bubbletree.Update()", teaMsgAttrs(msg))
	// Delegate message to tree (may change selection)
	m.FolderTree, cmd = m.FolderTree.Update(msg)

	// Get current selection AFTER tree processing
	currentNode := m.FolderTree.FocusedNode()

	// Only proceed if selection ACTUALLY CHANGED
	// This prevents the message feedback loop: loadDirectoryViewMsg won't trigger another loadDirectoryViewMsg
	if currentNode == previousNode {
		m.Logger.Info("FileIntentModel.handleLeftPaneFocus()", "node_status", "unchanged")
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

	var node *bubbletree.Node[bubbletree.File]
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
	keyMsg, err := dtx.AssertType[tea.KeyMsg](msg)
	if err != nil {
		goto end
	}
	key = keyMsg.String()
end:
	return key
}

// OnEnter implements UIViewer - called when view becomes active
func (m FileIntentModel) OnEnter() tea.Cmd {
	return m.Init()
}

// OnExit implements UIViewer - called when view becomes inactive
func (m FileIntentModel) OnExit() tea.Cmd {
	return nil
}

// CanDrillDown implements UIViewer - FileIntentModel can drill down to BatchAssignmentUI
func (m FileIntentModel) CanDrillDown() bool {
	return true
}

// CanDrillUp implements UIViewer - can always go back
func (m FileIntentModel) CanDrillUp() bool {
	return true
}

// HandleDrillDown implements UIViewer - creates BatchAssignmentModel for batch assignment
func (m FileIntentModel) HandleDrillDown(msg DrillDownMsg, ctx AppDrillDownContext) (viewer UIViewer, err error) {
	var review *gompkg.CommitReview
	var reviewModel BatchAssignmentModel
	var cfgPlan *gomcfg.CommitPlanV1

	switch msg.Selector {
	case BatchAssignmentUI:
		// Use CommitReview from runtime CommitPlan (may be nil if not loaded yet)
		review = m.commitPlan.CommitReview

		// If no existing review, check config layer or create new
		if review == nil {
			// Convert to config layer to check for persisted CommitReview
			cfgPlan = m.commitPlan.ToConfigV1()

			if cfgPlan.CommitReview == nil {
				// Get files marked for commit
				commitFiles := m.commitPlan.GetFilesWithIntent(gomion.CommitIntent)
				if len(commitFiles) == 0 {
					err = NewErr(ErrNoFilesMarkedCommit, "no files marked for commit")
					goto end
				}
				// Create new commit review with initial take containing commit files
				review = gompkg.NewCommitReviewWithFiles(m.UserRepo.Root, m.modulePath, commitFiles)
			} else {
				// Parse existing commit review from config
				review, err = gompkg.ParseCommitReview(cfgPlan.CommitReview, m.UserRepo.Root, m.modulePath)
				if err != nil {
					err = NewErr(ErrParsingCommitReview, err)
					goto end
				}
			}

			// Store review in CommitPlan so it gets saved
			m.commitPlan.CommitReview = review
			ctx.Logger.Info("HandleDrillDown: set commitPlan.CommitReview",
				"repo_root", m.UserRepo.Root,
				"num_batches", len(review.Batches))
		}

		// Create BatchAssignmentModel
		reviewModel, err = NewBatchAssignmentModel(BatchAssignmentModelArgs{
			Context:    ctx.Context,
			Logger:     ctx.Logger,
			Repo:       m.UserRepo,
			ModulePath: m.modulePath,
			Review:     review,
			Width:      ctx.Width,
			Height:     ctx.Height,
			IsVerified: msg.IsVerified, // Pass through verification state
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

// ContentHeight implements UIViewer - returns height needed for content
func (m FileIntentModel) ContentHeight() int {
	return m.terminalHeight
}

// ContentWidth implements UIViewer - returns width needed for content
func (m FileIntentModel) ContentWidth() int {
	return m.terminalWidth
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
	var sb strings.Builder

	// .gitignore section
	if len(ignoredFiles) > 0 {
		sb.WriteString(".gitignore (repo-wide):\n")
		maxShow := 5
		for i, file := range ignoredFiles {
			if i >= maxShow {
				remaining := len(ignoredFiles) - maxShow
				sb.WriteString(fmt.Sprintf("  [Plus %d more files]\n", remaining))
				break
			}
			sb.WriteString(fmt.Sprintf("  • %s\n", file))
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
				sb.WriteString(fmt.Sprintf("  [Plus %d more files]\n", remaining))
				break
			}
			sb.WriteString(fmt.Sprintf("  • %s\n", file))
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
func (m FileIntentModel) collectExpandedFromNode(node *bubbletree.FileNode, expandedIDs map[string]bool) {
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
func (m FileIntentModel) restoreExpandedState(node *bubbletree.FileNode, expandedNodeIDs map[string]bool) {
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
	var nodesToRemove []*bubbletree.FileNode
	for _, root := range tree.Nodes() {
		m.collectNodesToRemove(root, existingFiles, &nodesToRemove)
	}

	// Check if focused node will be removed - if so, find a safe fallback
	focusedNode := tree.FocusedNode()
	var newFocusNode *bubbletree.FileNode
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
func (m FileIntentModel) collectNodesToRemove(node *bubbletree.FileNode, existingFiles map[dt.RelFilepath]bool, toRemove *[]*bubbletree.FileNode) {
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
func (m FileIntentModel) removeNode(node *bubbletree.FileNode) {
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
func (m FileIntentModel) nodeWillBeRemoved(node *bubbletree.FileNode, nodesToRemove []*bubbletree.FileNode) bool {
	for _, n := range nodesToRemove {
		if n.ID() == node.ID() {
			return true
		}
	}
	return false
}

// findSafeFocusNode finds an appropriate node to focus when current node is being removed
// Priority: next sibling, prev sibling, parent, any visible node not being removed
func (m FileIntentModel) findSafeFocusNode(currentNode *bubbletree.FileNode, nodesToRemove []*bubbletree.FileNode) *bubbletree.FileNode {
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
