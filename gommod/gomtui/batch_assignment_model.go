package gomtui

import (
	"context"
	"fmt"
	"image/color"
	"log/slog"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teacrumbs"
	"github.com/mikeschinkel/go-tealeaves/teadiffview"
	"github.com/mikeschinkel/go-tealeaves/teaguide"
	"github.com/mikeschinkel/go-tealeaves/teamodal"
	"github.com/mikeschinkel/go-tealeaves/teastatus"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/askai"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"golang.design/x/clipboard"
)

// FocusedPane indicates which pane has focus
type FocusedPane int

const (
	FocusTree FocusedPane = iota
	FocusCode
)

// String returns the string representation of FocusedPane
func (fp FocusedPane) String() string {
	switch fp {
	case FocusTree:
		return "tree"
	case FocusCode:
		return "code"
	default:
		return "unknown"
	}
}

// commitFlowState tracks the current state of the commit execution flow
type commitFlowState int

const (
	commitFlowIdle    commitFlowState = iota // No commit flow active
	commitFlowConfirm                        // Confirmation ChoiceModel is open
	commitFlowCommit                         // CommitResultModal is open (committing or showing result)
)

// BatchListItem adapts CommitBatch for use with teamodal.ListModel
type BatchListItem struct {
	batch    *gompkg.CommitBatch
	isActive bool
}

// ID implements teamodal.ListItem
func (b BatchListItem) ID() string {
	return fmt.Sprintf("%d", b.batch.ID)
}

// recommendationLabelWidth is the fixed content width for recommendation labels.
// This allows consistent internal padding between left and right parts.
// "Recommendation #99" = 18 chars, "(99 commits)" = 12 chars, need space between.
const recommendationLabelWidth = 32

// treeHeading is the heading rendered above the tree pane content.
const treeHeading = "Assign to Commits:"

// Label implements teamodal.ListItem
// Shows source prefixes: [Auto] AI recommendation, [Fork] Forked, [User] User-created
func (b BatchListItem) Label() string {
	var prefix string
	var label string
	batch := b.batch

	switch {
	case batch.IsForked():
		prefix = sourcePrefixFork
		label = batch.Label
	case batch.IsFromRecommendation():
		prefix = sourcePrefixAuto
		// Build recommendation label with internal right-alignment for commit count
		label = b.buildRecommendationLabel()
	default:
		prefix = sourcePrefixUser
		label = batch.Label
	}

	return prefix + label
}

// buildRecommendationLabel creates a formatted label for recommendation batches:
// "Recommendation #<n>    (<count> commits)" with internal padding
func (b BatchListItem) buildRecommendationLabel() string {
	batch := b.batch

	// Get recommendation number from metadata, fallback to batch ID for legacy data
	recNumber := batch.ID
	if batch.RecommendationMeta != nil && batch.RecommendationMeta.RecommendationNumber > 0 {
		recNumber = batch.RecommendationMeta.RecommendationNumber
	}

	// Left part: "Recommendation #<n>"
	leftPart := fmt.Sprintf("Recommendation #%d", recNumber)

	// Right part: "(<n> commits)" or "(1 commit)"
	commitCount := len(batch.Groups)
	var rightPart string
	if commitCount == 1 {
		rightPart = "(1 commit)"
	} else {
		rightPart = fmt.Sprintf("(%d commits)", commitCount)
	}

	// Calculate padding needed between left and right parts
	totalLen := len(leftPart) + len(rightPart)
	paddingNeeded := recommendationLabelWidth - totalLen
	if paddingNeeded < 1 {
		paddingNeeded = 1 // At least one space
	}

	return leftPart + strings.Repeat(" ", paddingNeeded) + rightPart
}

// IsActive implements teamodal.ListItem
func (b BatchListItem) IsActive() bool {
	return b.isActive
}

// BatchAssignmentModel manages the commit review UI with three panes
type BatchAssignmentModel struct {
	// Dependencies
	Keys    BatchAssignmentKeyMap
	Logger  *slog.Logger
	context context.Context

	// Theming
	palette GomionPalette
	theme   teautils.Theme

	// Dimensions
	terminalWidth  int
	terminalHeight int

	// Pane visibility
	showPane1 bool // Tree
	showPane2 bool // Committed state
	showPane3 bool // Current state

	// Focus
	focusedPane FocusedPane

	// Layout cache - calculated widths
	treeContentWidth  int // Tree viewport content width
	treeTotalWidth    int // Tree total width (content + padding + border)
	treeRightPadding  int // Tree right padding (1 or 2, to consume odd columns)
	splitContentWidth int // Split pane content width for ONE side
	splitTotalWidth   int // Split pane total width (both sides + separator + border)

	// Child models
	treePane            BatchAssignmentTreeModel
	splitPane           teadiffview.SplitDiffModel // Replaces committedPane and currentPane
	contextPane         ContextInfoPaneModel       // Context info for non-file nodes
	batchSelector       teamodal.ListModel[BatchListItem]
	recommendationModal RecommendationModel  // AI recommendation dialog
	exitConfirmModal    teamodal.ChoiceModel // Exit confirmation when divergent assignments exist

	// Context pane state
	showContextPane bool // true when non-file node selected in commit-first view

	// Commit message editing
	messageEditor     CommitMessageEditor
	messageSelector   teamodal.ListModel[MessageListItem]
	generatingModal   teamodal.ProgressModal // Modal for "Generating Commit Message..." with cancel/background options
	selectedGroupID   int                    // Currently selected commit group (for message editing)
	showMessageEditor bool                   // true when CommitGroup selected (vs context pane)

	// Data
	review     *gompkg.CommitReview
	repo       *gitutils.Repo
	modulePath dt.RelDirPath
	fileBlocks map[dt.RelFilepath]*gompkg.FileBlockInfo

	// Current selection
	selectedFile dt.RelFilepath

	// Recommendation state
	recommendationInProgress  bool                         // Prevents multiple concurrent requests
	lastRecommendation        *gompkg.CommitRecommendation // Cached recommendation for modal display
	lastRecommendationBatchID int                          // Batch ID created from last recommendation

	// Double-tap state for block assignment
	// First Alt+n assigns block, second Alt+n (same n) assigns all blocks in file
	lastBlockAssignGroup int  // -1 means no pending double-tap, 0-8 means waiting for potential double-tap
	blockAssignPending   bool // True if we just did a block assignment and are waiting for potential double-tap

	// Verification state
	isVerified bool // True if verification passed before entering

	// Message generation state
	messageGenerationInProgress bool // Prevents multiple concurrent message generation requests
	messageGeneratingGroupID    int  // Group ID for which message is being generated

	// Commit execution state
	commitConfirmModal teamodal.ChoiceModel // Confirmation dialog (Commit / Cancel)
	commitResultModal  CommitResultModal    // Result modal (Committing... -> Result)
	commitFlowState    commitFlowState      // Current state of commit flow
	commitGroupID      int                  // Group ID being committed

	// All-committed modal (shown when last group in batch is committed)
	allCommittedModal teamodal.ConfirmModel

	// Pending push state (deferred until after allCommittedModal dismissal)
	pendingPush         bool
	pendingPushRepoRoot dt.DirPath

	// Key registry
	keyRegistry *teautils.KeyRegistry // Shared key registry for guide data derivation
}

// BatchAssignmentModelArgs contains parameters for creating a new BatchAssignmentModel
// BatchAssignmentModelArgs provides arguments for creating a BatchAssignmentModel.
type BatchAssignmentModelArgs struct {
	Context     context.Context
	Logger      *slog.Logger
	Repo        *gitutils.Repo
	ModulePath  dt.RelDirPath
	Review      *gompkg.CommitReview
	CommitFiles []dt.RelFilepath       // All commit-intent files (may include unassigned)
	Palette     GomionPalette
	Theme       teautils.Theme
	Width       int
	Height      int
	IsVerified  bool                   // True if verification passed before entering
	KeyRegistry *teautils.KeyRegistry  // Shared key registry for guide data derivation
}

// Ensure BatchAssignmentModel implements StackViewer and GuideDataProvider
var _ StackViewer = (*BatchAssignmentModel)(nil)
var _ GuideDataProvider = (*BatchAssignmentModel)(nil)

// Breadcrumb implements StackViewer.
func (m BatchAssignmentModel) Breadcrumb() teacrumbs.Crumb {
	text := "Batch Assignment"
	if batch := m.review.ActiveBatch(); batch != nil {
		text = batch.Label
	}
	return teacrumbs.NewCrumb(text, nil)
}

// NewBatchAssignmentModel creates a new commit review model
func NewBatchAssignmentModel(args BatchAssignmentModelArgs) (m BatchAssignmentModel, err error) {
	var commitFiles []dt.RelFilepath
	var allFiles []dt.RelFilepath
	var treeHeight int

	if args.Height == 0 || args.Width == 0 {
		panic("gomtui.NewBatchAssignmentModel called before height or width set via tea.WindowSizeMsg")
	}

	m = BatchAssignmentModel{
		Keys:                 DefaultBatchAssignmentKeyMap(),
		Logger:               args.Logger,
		context:              args.Context,
		palette:              args.Palette,
		theme:                args.Theme,
		terminalWidth:        args.Width,
		terminalHeight:       args.Height,
		showPane1:            true,
		showPane2:            true,
		showPane3:            true,
		focusedPane:          FocusTree,
		repo:                 args.Repo,
		modulePath:           args.ModulePath,
		review:               args.Review,
		fileBlocks:           make(map[dt.RelFilepath]*gompkg.FileBlockInfo),
		lastBlockAssignGroup: -1, // No pending double-tap
		isVerified:           args.IsVerified,
		keyRegistry:          args.KeyRegistry,
	}

	// Get list of files from active take
	commitFiles = m.getCommitFiles()

	// Calculate initial pane sizes
	treeHeight = m.calculateTreeHeight()

	// Initialize tree pane (temporary size, will be recalculated)
	m.treePane = NewBatchAssignmentTreeModel(args.Review, commitFiles, treeHeight, args.Logger, m.fileBlocks, m.palette.App)

	// Calculate all layout dimensions
	m = m.calculateLayout()

	// Initialize split diff pane with calculated dimensions
	m.splitPane = teadiffview.NewSplitDiffModel(&teadiffview.SplitDiffModelArgs{Width: m.splitContentWidth, Height: m.calculatePaneInnerHeight(), Logger: m.Logger, HighlightFunc: func(text, language string) string { result, _ := HighlightCode(text, language); return result }})

	// Initialize context info pane with full width (spans both sides of what would be split pane)
	// Width = leftLineNumWidth + splitContentWidth + separator(1) + rightLineNumWidth + splitContentWidth
	contextWidth := m.splitPane.LeftLineNumWidth() + m.splitContentWidth + 1 + m.splitPane.RightLineNumWidth() + m.splitContentWidth
	m.contextPane = NewContextInfoPaneModel(contextWidth, m.calculatePaneInnerHeight(), m.palette, m.Logger)

	// Initialize batch selector modal (empty initially, populated when opened)
	m.batchSelector = teamodal.NewListModel[BatchListItem](nil, &teamodal.ListModelArgs{
		ScreenWidth:  args.Width,
		ScreenHeight: args.Height,
		Title:        "Switch Commit Batch",
		MaxVisible:   8,
	}).WithLogger(args.Logger)

	// Initialize recommendation modal (empty initially, populated when AI responds)
	m.recommendationModal = NewRecommendationModel(nil, &RecommendationModelArgs{
		ScreenWidth:  args.Width,
		ScreenHeight: args.Height,
		Title:        "Assignment Recommendations",
		Palette:      m.palette,
	})

	// Initialize exit confirmation modal
	m.exitConfirmModal = teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
		ScreenWidth:  args.Width,
		ScreenHeight: args.Height,
		Title:        "Exit with Pending Changes",
		Message:      "Some files have been reassigned:",
		Options: []teamodal.ChoiceOption{
			{Label: "Reorg & exit", Hotkey: 'r', ID: "reorganize"},
			{Label: "Save & exit", Hotkey: 's', ID: "save"},
			{Label: "Cancel", Hotkey: 0, ID: "cancel"},
		},
		DefaultIndex: 2, // Cancel is default
	})

	// Initialize commit message editor and selector
	m.messageEditor = NewCommitMessageEditor(args.Logger, m.palette, m.theme)
	m.messageEditor = m.messageEditor.SetSize(contextWidth, m.calculatePaneInnerHeight())
	m.messageSelector = teamodal.NewListModel[MessageListItem](nil, &teamodal.ListModelArgs{
		ScreenWidth:  args.Width,
		ScreenHeight: args.Height,
		Title:        "Select Commit Message",
	})
	m.messageSelector.Keys.Edit.SetEnabled(false)

	// Initialize generating modal (used for AI message generation)
	m.generatingModal = teamodal.NewProgressModal(&teamodal.ProgressModalArgs{
		ScreenWidth:       args.Width,
		ScreenHeight:      args.Height,
		Title:             "Commit Message",
		BackgroundEnabled: true,
	})

	// Initialize commit confirmation modal
	m.commitConfirmModal = teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
		ScreenWidth:  args.Width,
		ScreenHeight: args.Height,
		Title:        "Commit Changes",
		Message:      "", // Will be set when opened
		Options: []teamodal.ChoiceOption{
			{Label: "Commit", Hotkey: 'c', ID: "commit"},
			{Label: "Cancel", Hotkey: 0, ID: "cancel"},
		},
		DefaultIndex: 0, // Commit is default
	})

	// Initialize commit result modal
	m.commitResultModal = NewCommitResultModal(&CommitResultModalArgs{
		ScreenWidth:  args.Width,
		ScreenHeight: args.Height,
		Palette:      m.palette,
	})

	// Initialize all-committed modal (shown when last group is committed)
	m.allCommittedModal = teamodal.NewOKModal(
		"", // Message set dynamically when opened
		&teamodal.ConfirmModelArgs{
			Title:        "All Changes Committed",
			ScreenWidth:  args.Width,
			ScreenHeight: args.Height,
		},
	)

	// Load diff data for all commit-intent files (union of group files + unassigned)
	// Files in args.CommitFiles but not in any group will appear under "Not Assigned"
	allFiles = unionFileLists(commitFiles, args.CommitFiles)
	err = m.loadDiffData(allFiles)
	if err != nil {
		goto end
	}

	// Rebuild tree now that fileBlocks is populated.
	// Initial tree was built with empty fileBlocks, so getUnassignedFiles() found
	// nothing. Rebuilding lets unassigned files appear under "Not Assigned" node.
	m.treePane = m.treePane.rebuildTree(allFiles)

	// Update tree divergence indicators now that fileBlocks is populated
	m.treePane = m.treePane.UpdateDivergenceIndicators()

	// Restore tree UI state (expanded/collapsed nodes, focus) from saved state
	if args.Review.TreeUIState != nil {
		m.treePane = m.treePane.RestoreTreeState(args.Review.TreeUIState)
	} else {
		// First visit: expand one level below group nodes so files are visible
		m.treePane = m.treePane.ExpandInitialLevel()
	}
	// Recalculate layout since expanded tree may need more width
	m.treeContentWidth = 0 // Reset to force recalculation
	m = m.recalculateLayout()

	// Load initial content based on the initially focused node
	m = m.loadInitialContent()

end:
	return m, err
}

// keyMeta retrieves a KeyMeta from the registry by identifier.
// Panics if the key is not registered (programming error).
func (m BatchAssignmentModel) keyMeta(id string) teautils.KeyMeta {
	meta, err := m.keyRegistry.Get(teautils.KeyIdentifier(id))
	if err != nil {
		panic(fmt.Sprintf("keyMeta: %s: %v", id, err))
	}
	return *meta
}

// loadInitialContent loads the appropriate content for the initially focused node.
// This handles both file nodes (show split diff) and non-file nodes (show context pane).
func (m BatchAssignmentModel) loadInitialContent() BatchAssignmentModel {
	var node *teatree.Node[BatchAssignmentNodeData]
	var data *BatchAssignmentNodeData

	node = m.treePane.FocusedNode()
	if node == nil {
		return m
	}

	data = node.Data()
	if data == nil {
		return m
	}

	switch data.Kind {
	case BANodeFile:
		// File selected - show split diff pane
		m.showContextPane = false
		m.showMessageEditor = false
		m.selectedGroupID = 0
		if selectedFile, ok := m.treePane.SelectedFile(); ok {
			m = m.selectFile(selectedFile)
		}

	case BANodeCommitGroup:
		// Commit group selected - show message editor instead of context pane
		m.showContextPane = false
		m.showMessageEditor = true
		m.selectedGroupID = data.GroupID
		m = m.loadMessageEditor(data.GroupID)

	case BANodeDirectory:
		// Directory selected - show context pane with condensed diffs
		m.showContextPane = true
		m.showMessageEditor = false
		m.selectedGroupID = 0
		m = m.loadDirectoryContext(data.FilePath, data.GroupID)

	case BANodeUnassigned:
		// "Not Assigned" selected - show context pane with help
		m.showContextPane = true
		m.showMessageEditor = false
		m.selectedGroupID = 0
		m = m.loadUnassignedContext()
	}

	return m
}

// Init implements tea.Model
func (m BatchAssignmentModel) Init() tea.Cmd {
	var cmd tea.Cmd

	m.Logger.Info("BatchAssignmentModel.Init()")
	cmd = m.treePane.Init()

	return cmd
}

// Update implements tea.Model
func (m BatchAssignmentModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	m.Logger.Info("BatchAssignmentModel.Update()", teaMsgAttrs(msg))

	// Handle modal result messages FIRST - before checking if modal is open
	// This is important because the modal sends these messages but doesn't close itself
	// for New/Edit/Delete actions, so we need to handle them before delegating back to modal
	switch msg := msg.(type) {
	case teamodal.ItemSelectedMsg[BatchListItem]:
		// User preview-selected a batch (Space key) - switch to it but keep modal open
		m, cmd = m.switchToBatch(msg.Item.batch.ID)
		cmds = appendCmd(cmds, cmd)
		// Update the list items to show new active state
		m = m.refreshBatchListItems()
		return m, tea.Batch(cmds...)

	case teamodal.ListAcceptedMsg[BatchListItem]:
		// User pressed Enter to accept current selection and close
		// Modal already closed itself, just switch to the batch
		m, cmd = m.switchToBatch(msg.Item.batch.ID)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)

	case teamodal.NewItemRequestedMsg:
		// Disambiguate: which list modal sent this?
		if m.messageSelector.IsOpen() {
			m.messageSelector = m.messageSelector.Close()
			m, cmd = m.handleNewMessage(m.selectedGroupID)
			cmds = appendCmd(cmds, cmd)
		} else {
			m.batchSelector = m.batchSelector.Close()
			m, cmd = m.createNewBatch()
			cmds = appendCmd(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	case teamodal.EditCompletedMsg[BatchListItem]:
		// User completed inline editing of a batch's label
		m.Logger.Info("Edit batch completed", "batch_id", msg.Item.batch.ID, "new_label", msg.NewLabel)
		m = m.updateBatchLabel(msg.Item.batch.ID, msg.NewLabel)
		return m, nil

	case teamodal.DeleteItemRequestedMsg[BatchListItem]:
		// User requested deletion of a batch
		m, cmd = m.deleteBatch(msg.Item.batch.ID)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)

	case teamodal.ListCancelledMsg:
		// Modal was cancelled without selection - nothing to do
		return m, nil

	case teamodal.ChoiceSelectedMsg:
		// Disambiguate based on commit flow state
		if m.commitFlowState == commitFlowConfirm {
			// Commit confirmation modal
			switch msg.OptionID {
			case "commit":
				m, cmd = m.startCommitExecution(m.commitGroupID)
				cmds = appendCmd(cmds, cmd)
			case "cancel":
				m.commitConfirmModal, _ = m.commitConfirmModal.Close()
				m.commitFlowState = commitFlowIdle
				m.commitGroupID = 0
			}
			return m, tea.Batch(cmds...)
		}

		// Exit confirmation modal - user selected an option
		switch msg.OptionID {
		case "reorganize":
			// Reorganize tree, save, then exit
			m = m.reorganizeTree()
			saveCmd := m.requestSaveCmd()
			exitCmd := func() tea.Msg { return DrillUpMsg{} }
			cmd = tea.Batch(saveCmd, exitCmd)
			cmds = appendCmd(cmds, cmd)
		case "save":
			// Save current state (preserving divergent indicators), then exit
			saveCmd := m.requestSaveCmd()
			exitCmd := func() tea.Msg { return DrillUpMsg{} }
			cmd = tea.Batch(saveCmd, exitCmd)
			cmds = appendCmd(cmds, cmd)
		case "cancel":
			// Stay in UI - do nothing
		}
		return m, tea.Batch(cmds...)

	case teamodal.ChoiceCancelledMsg:
		// Disambiguate based on commit flow state
		if m.commitFlowState == commitFlowConfirm {
			// Commit confirmation modal was cancelled
			m.commitConfirmModal, _ = m.commitConfirmModal.Close()
			m.commitFlowState = commitFlowIdle
			m.commitGroupID = 0
			return m, nil
		}
		// Exit confirmation modal was cancelled (Esc) - stay in UI
		return m, nil

	case RecommendationAcceptedMsg:
		// User accepted the AI recommendation
		m.Logger.Info("AI recommendation accepted", "save_first", msg.SaveFirst)
		m, cmd = m.handleRecommendationAccepted(msg.SaveFirst)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)

	case RecommendationRejectedMsg:
		// User rejected the AI recommendation
		m.Logger.Info("AI recommendation rejected", "was_multiple", msg.WasMultiple)
		m, cmd = m.handleRecommendationRejected(msg.WasMultiple)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)

	case RecommendationCancelledMsg:
		// User cancelled the recommendation modal
		m.Logger.Info("AI recommendation cancelled")
		// Reset the in-progress flag so user can make a new request
		m.recommendationInProgress = false
		return m, nil

	// Commit message editor/selector messages
	case OpenMessageSelectorMsg:
		// Open the message selector modal
		m = m.openMessageSelector()
		return m, nil

	case teamodal.ItemSelectedMsg[MessageListItem]:
		// User space-selected a message candidate (preview without closing)
		m = m.handleMessageSelected(m.selectedGroupID, msg.Item.candidate)
		return m, m.requestSaveCmd()

	case teamodal.ListAcceptedMsg[MessageListItem]:
		// User pressed Enter to accept and close message selector
		m = m.handleMessageSelected(m.selectedGroupID, msg.Item.candidate)
		return m, m.requestSaveCmd()

	case teamodal.DeleteItemRequestedMsg[MessageListItem]:
		// User requested deletion of a message candidate
		m = m.handleMessageDelete(m.selectedGroupID, msg.Item.candidate.ID)
		return m, m.requestSaveCmd()

	case CommitMessageSavedMsg:
		// Commit message was saved - sync to batch
		m.Logger.Info("Commit message saved", "group_id", msg.GroupID, "subject", msg.Subject)
		m = m.syncMessageToBatch(msg.GroupID)
		return m, m.requestSaveCmd()

	case ExecuteCommitMsg:
		// User requested to execute a commit
		m.Logger.Info("Execute commit requested", "group_id", msg.GroupID)
		m, cmd = m.showCommitConfirmation(msg.GroupID)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)

	case RecommendationRegenerateMsg:
		// User requested regeneration - archive current and regenerate
		m.Logger.Info("AI recommendation regenerate requested")
		m, cmd = m.handleRecommendationRegenerate()
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)

	case recommendationCompleteMsg:
		// AI recommendation analysis completed
		// If user cancelled during request, ignore the result
		if !m.recommendationInProgress {
			m.Logger.Info("AI recommendation arrived but was cancelled, ignoring")
			return m, nil
		}
		m.recommendationInProgress = false
		m.lastRecommendation = msg.recommendation

		// Immediately create a batch from the recommendation
		// User "paid" for this recommendation, so preserve it as a switchable batch
		batchID := m.review.NextBatchID()
		recNumber := m.review.NextRecommendationNumber()
		batch := gompkg.RecommendationToBatch(msg.recommendation, batchID, recNumber)
		if batch != nil {
			m.review.Batches = append(m.review.Batches, batch)
			m.lastRecommendationBatchID = batch.ID
			m.Logger.Info("Created batch from recommendation",
				"batch_id", batch.ID,
				"rec_number", recNumber,
				"label", batch.Label,
				"groups", len(batch.Groups),
			)
		}

		m = m.showRecommendationModal(msg.recommendation)

		// Save immediately to persist the new batch
		cmd = m.requestSaveCmd()
		return m, cmd

	case recommendationErrorMsg:
		// AI recommendation failed
		// If user cancelled during request, ignore the error
		if !m.recommendationInProgress {
			m.Logger.Info("AI recommendation error arrived but was cancelled, ignoring")
			return m, nil
		}
		m.recommendationInProgress = false
		// Close the preparing modal
		m.recommendationModal = m.recommendationModal.Close()
		m.Logger.Error("AI recommendation failed", "error", msg.err)
		// Return command to display error via AppModel's alert system
		cmd = func() tea.Msg {
			return onErrorMsg{
				msg: "AI recommendation failed",
				err: msg.err,
			}
		}
		return m, cmd

	case generateMessageCompleteMsg:
		// AI message generation completed
		if !m.messageGenerationInProgress || m.messageGeneratingGroupID != msg.groupID {
			m.Logger.Info("Message generation arrived but was cancelled or for different group, ignoring")
			return m, nil
		}
		m.messageGenerationInProgress = false
		m.messageGeneratingGroupID = 0
		m.generatingModal = m.generatingModal.Close()
		m = m.handleMessageGenerationComplete(msg.groupID, msg.candidate)
		return m, m.requestSaveCmd()

	case generateMessageErrorMsg:
		// AI message generation failed
		if !m.messageGenerationInProgress || m.messageGeneratingGroupID != msg.groupID {
			m.Logger.Info("Message generation error arrived but was cancelled or for different group, ignoring")
			return m, nil
		}
		m.messageGenerationInProgress = false
		m.messageGeneratingGroupID = 0
		m.generatingModal = m.generatingModal.Close()
		m.Logger.Error("Message generation failed", "group_id", msg.groupID, "error", msg.err)
		cmd = func() tea.Msg {
			return onErrorMsg{
				msg: "Message generation failed",
				err: msg.err,
			}
		}
		return m, cmd

	case GenerateMessageRequestMsg:
		// Message selector modal requested generation
		m.messageSelector = m.messageSelector.Close()
		m, cmd = m.handleGenerateMessage(msg.GroupID)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)

	case teamodal.ProgressCancelledMsg:
		// User cancelled message generation via modal Esc
		m.messageGenerationInProgress = false
		m.messageGeneratingGroupID = 0
		m.generatingModal = m.generatingModal.Close()
		m.Logger.Info("Message generation cancelled by user")
		return m, nil

	case teamodal.ProgressBackgroundMsg:
		// User chose to run message generation in background
		m.generatingModal = m.generatingModal.Close()
		m.Logger.Info("Message generation sent to background", "group_id", m.messageGeneratingGroupID)
		// The generation continues - we just close the modal and let the user continue working
		// The completion message will still be handled when it arrives
		return m, nil

	case commitCompleteMsg:
		// Git commit completed successfully
		m.Logger.Info("Commit completed",
			"group_id", msg.groupID,
			"hash", msg.commitHash,
			"files", msg.fileCount,
		)
		// Transition result modal to success state
		successTitle := fmt.Sprintf("Commit Successful: %s", msg.commitHash)
		m.commitResultModal = m.commitResultModal.Complete(successTitle, msg.output)
		return m, nil

	case commitErrorMsg:
		// Git commit failed
		m.Logger.Error("Commit failed",
			"group_id", msg.groupID,
			"error", msg.err,
		)
		// Transition result modal to error state
		m.commitResultModal = m.commitResultModal.Fail(msg.output)
		return m, nil

	case commitResultClosedMsg:
		// User dismissed the commit result modal
		wasSuccess := m.commitResultModal.WasSuccess()
		committedGroupID := m.commitGroupID

		// Close modal and reset state
		m.commitResultModal = m.commitResultModal.Close()
		m.commitFlowState = commitFlowIdle
		m.commitGroupID = 0

		// If commit was successful, remove the group and save
		if wasSuccess {
			m = m.removeCommittedGroup(committedGroupID)
			cmd = m.requestSaveCmd()
			cmds = appendCmd(cmds, cmd)

			repoRoot := m.repo.Root

			// Check if all groups have been committed
			batch := m.review.ActiveBatch()
			if batch != nil && len(batch.Groups) == 0 {
				// All committed — show modal first, defer push until dismissal
				moduleName := string(m.modulePath)
				if moduleName == "" {
					moduleName = "root module"
				}
				message := fmt.Sprintf("All changes in %s committed.", moduleName)
				m.allCommittedModal = m.allCommittedModal.WithMessage(message)
				m.allCommittedModal, cmd = m.allCommittedModal.Open()
				cmds = appendCmd(cmds, cmd)
				m.pendingPush = true
				m.pendingPushRepoRoot = repoRoot
			} else {
				// More groups remain — offer push immediately
				modulePath := m.modulePath
				cmds = appendCmd(cmds, func() tea.Msg {
					return pushOfferMsg{
						repoRoot:   repoRoot,
						modulePath: modulePath,
					}
				})
			}
		}
		return m, tea.Batch(cmds...)

	case teamodal.ClosedMsg:
		// OK modal was dismissed
		if m.allCommittedModal.IsOpen() {
			// All-committed modal dismissed — navigate back to CommitTargetUI
			m.allCommittedModal, cmd = m.allCommittedModal.Close()
			cmds = appendCmd(cmds, cmd)

			// Emit deferred push offer if pending
			if m.pendingPush {
				repoRoot := m.pendingPushRepoRoot
				modulePath := m.modulePath
				m.pendingPush = false
				m.pendingPushRepoRoot = ""
				cmds = appendCmd(cmds, func() tea.Msg {
					return pushOfferMsg{
						repoRoot:   repoRoot,
						modulePath: modulePath,
					}
				})
			}

			cmds = appendCmd(cmds, func() tea.Msg {
				return DrillUpMsg{}
			})
			return m, tea.Batch(cmds...)
		}

	}

	// If recommendation modal is open, delegate to it
	if m.recommendationModal.IsOpen() {
		m, cmd = m.handleRecommendationModalUpdate(msg)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)
	}

	// If batch selector modal is open, delegate to it
	if m.batchSelector.IsOpen() {
		m, cmd = m.handleBatchSelectorUpdate(msg)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)
	}

	// If commit result modal is open, delegate to it
	if m.commitResultModal.IsOpen() {
		m.commitResultModal, cmd = m.commitResultModal.Update(msg)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)
	}

	// If commit confirmation modal is open, delegate to it
	if m.commitConfirmModal.IsOpen() {
		var modalModel tea.Model
		modalModel, cmd = m.commitConfirmModal.Update(msg)
		m.commitConfirmModal = modalModel.(teamodal.ChoiceModel)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)
	}

	// If all-committed modal is open, delegate to it
	if m.allCommittedModal.IsOpen() {
		var modalModel tea.Model
		modalModel, cmd = m.allCommittedModal.Update(msg)
		m.allCommittedModal = modalModel.(teamodal.ConfirmModel)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)
	}

	// If exit confirmation modal is open, delegate to it
	if m.exitConfirmModal.IsOpen() {
		var modalModel tea.Model
		modalModel, cmd = m.exitConfirmModal.Update(msg)
		m.exitConfirmModal = modalModel.(teamodal.ChoiceModel)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)
	}

	// If generating modal is open, delegate to it (handles Esc to cancel)
	if m.generatingModal.IsOpen() {
		m.generatingModal, cmd = m.generatingModal.Update(msg)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)
	}

	// If message selector modal is open, delegate to it (with 'g' and 'e' key intercepts)
	if m.messageSelector.IsOpen() {
		if keyMsg, ok := msg.(tea.KeyPressMsg); ok {
			switch keyMsg.String() {
			case "g":
				// Close modal and trigger generation
				m.messageSelector = m.messageSelector.Close()
				m, cmd = m.handleGenerateMessage(m.selectedGroupID)
				cmds = appendCmd(cmds, cmd)
				return m, tea.Batch(cmds...)
			case "e":
				// Close modal and start editing the active message
				m.messageSelector = m.messageSelector.Close()
				m.messageEditor, cmd = m.messageEditor.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
				cmds = appendCmd(cmds, cmd)
				return m, tea.Batch(cmds...)
			}
		}
		m.messageSelector, cmd = m.messageSelector.Update(msg)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)
	}

	// If message editor is in edit mode, delegate to it
	if m.messageEditor.IsEditing() {
		m.messageEditor, cmd = m.messageEditor.Update(msg)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.terminalWidth = msg.Width
		m.terminalHeight = msg.Height
		m = m.recalculateLayout()
		m.batchSelector = m.batchSelector.SetSize(msg.Width, msg.Height)
		m.exitConfirmModal = m.exitConfirmModal.SetSize(msg.Width, msg.Height)
		m.messageSelector = m.messageSelector.SetSize(msg.Width, msg.Height)
		m.generatingModal = m.generatingModal.SetSize(msg.Width, msg.Height)
		m.commitConfirmModal = m.commitConfirmModal.SetSize(msg.Width, msg.Height)
		m.commitResultModal = m.commitResultModal.SetSize(msg.Width, msg.Height)
		// Update message editor size based on context pane width
		contextWidth := m.splitPane.LeftLineNumWidth() + m.splitContentWidth + 1 + m.splitPane.RightLineNumWidth() + m.splitContentWidth
		m.messageEditor = m.messageEditor.SetSize(contextWidth, m.calculatePaneInnerHeight())

	case groupingCompleteMsg:
		// Add AI-generated batch to review
		m.review.Batches = append(m.review.Batches, msg.batch)
		m.review.ActiveBatchID = msg.batch.ID
		// Rebuild tree for new batch
		m.treePane = m.treePane.RebuildTree()
		m.Logger.Info("AI grouping completed", "batch_id", msg.batch.ID, "groups", len(msg.batch.Groups))
		// TODO: Show success message to user

	case groupingErrorMsg:
		// Log error and notify user
		m.Logger.Error("AI grouping failed", "error", msg.err)
		// TODO: Display error to user (status bar or modal)

	case groupingProgressMsg:
		// Optional: update status bar with progress
		m.Logger.Debug("AI grouping progress", "status", msg.status)

	case tea.KeyPressMsg:
		// Debug: log all key presses
		m.Logger.Info("BatchAssignmentModel key pressed",
			"key", msg.String(),
			"text", msg.Text,
		)

		switch {
		case key.Matches(msg, m.Keys.Exit):
			if m.hasDivergentAssignments() {
				// Show confirmation modal
				m.exitConfirmModal = m.exitConfirmModal.SetSize(m.terminalWidth, m.terminalHeight)
				m.exitConfirmModal, _ = m.exitConfirmModal.Open()
				// Don't exit yet - wait for modal response
			} else {
				// No divergent assignments - exit immediately
				cmd = func() tea.Msg {
					return DrillUpMsg{}
				}
				cmds = appendCmd(cmds, cmd)
			}

		case key.Matches(msg, m.Keys.ToggleLayout):
			m = m.toggleLayout()

		case key.Matches(msg, m.Keys.CycleFocus):
			m = m.cycleFocus()

		case key.Matches(msg, m.Keys.ResetTree):
			// Reset tree expansion to smart defaults (clear saved state)
			m.treePane = m.treePane.ResetExpansion()
			m.review.TreeUIState = nil
			m.treeContentWidth = 0 // Force layout recalculation
			m = m.recalculateLayout()
			cmds = appendCmd(cmds, m.requestSaveCmd())
			cmds = appendCmd(cmds, func() tea.Msg {
				return onInfoMsg{msg: "Tree reset"}
			})

		case key.Matches(msg, m.Keys.Reorganize):
			// Reorganize tree based on current assignments
			if m.hasDivergentAssignments() {
				m = m.reorganizeTree()
				cmd = m.requestSaveCmd()
				cmds = appendCmd(cmds, cmd)
			}

		case key.Matches(msg, m.Keys.AskAI):
			// Request AI commit recommendation
			m.Logger.Info("AskAI key matched, requesting AI recommendation")
			if m.recommendationInProgress {
				m.Logger.Info("AI request already in progress, ignoring")
			} else if m.lastRecommendation != nil {
				// Use in-memory cached recommendation - show immediately
				m.Logger.Info("Using cached AI recommendation")
				m = m.showRecommendationModal(m.lastRecommendation)
			} else if activeBatch := m.review.ActiveBatch(); activeBatch != nil && activeBatch.RecommendationMeta != nil {
				// Use recommendation data from persisted batch
				m.Logger.Info("Using persisted batch recommendation data", "batch_id", activeBatch.ID)
				m = m.showBatchRecommendationModal(activeBatch)
			} else if recBatch := m.getLatestRecommendationBatch(); recBatch != nil {
				// Found a recommendation batch (not active) - show it
				m.Logger.Info("Using existing recommendation batch", "batch_id", recBatch.ID)
				m = m.showBatchRecommendationModal(recBatch)
			} else {
				// No cached or persisted recommendation - generate new one
				m.recommendationInProgress = true
				// Show "Generating..." dialog immediately
				m.recommendationModal = m.recommendationModal.PreparingOpen()
				m.recommendationModal = m.recommendationModal.SetSize(m.terminalWidth, m.terminalHeight)
				// Then dispatch the AI request
				cmd = m.requestRecommendation()
				cmds = appendCmd(cmds, cmd)
			}

		case key.Matches(msg, m.Keys.SwitchBatch):
			// Open batch selector modal
			m = m.openBatchSelector()

		case key.Matches(msg, m.Keys.CopyMessages):
			// Copy all message candidates to clipboard (when CommitGroup is selected)
			if m.showMessageEditor && m.selectedGroupID > 0 {
				m.copyAllMessagesToClipboard()
			}

		case key.Matches(msg, m.Keys.PasteMessage):
			// Paste message from clipboard (only when CommitGroup selected and editor in read-only mode)
			if m.showMessageEditor && m.selectedGroupID > 0 && !m.messageEditor.IsEditing() {
				m, cmd = m.pasteMessageFromClipboard()
				cmds = appendCmd(cmds, cmd)
			}

		case key.Matches(msg, m.Keys.EditMessage):
			// Edit commit message (only when CommitGroup is selected)
			if m.showMessageEditor && m.selectedGroupID > 0 {
				m.messageEditor, cmd = m.messageEditor.Update(msg)
				cmds = appendCmd(cmds, cmd)
			}

		case key.Matches(msg, m.Keys.SelectMessage):
			// Open message selector (only when CommitGroup is selected)
			if m.showMessageEditor && m.selectedGroupID > 0 {
				m = m.openMessageSelector()
			}

		case key.Matches(msg, m.Keys.GenerateMessage):
			// Generate commit message via AI (only when CommitGroup is selected)
			if m.showMessageEditor && m.selectedGroupID > 0 {
				m, cmd = m.handleGenerateMessage(m.selectedGroupID)
				cmds = appendCmd(cmds, cmd)
			}

		case key.Matches(msg, m.Keys.Commit):
			// Execute commit (when any node under a commit group is selected and group has message)
			if cgID := m.committableGroupID(); cgID > 0 && m.groupHasCommittableMessage(cgID) {
				if !m.messageGenerationInProgress {
					m, cmd = m.showCommitConfirmation(cgID)
					cmds = appendCmd(cmds, cmd)
				}
			}

		default:
			// Delegate to focused pane
			switch m.focusedPane {
			case FocusTree:
				m, cmd = m.handleTreePaneFocus(msg)
				cmds = appendCmd(cmds, cmd)
			case FocusCode:
				m, cmd = m.handleCodePaneFocus(msg)
				cmds = appendCmd(cmds, cmd)
			}
		}
	}

	return m, tea.Batch(cmds...)
}

// View implements tea.Model
// View implements tea.Model (FOLLOWS ClearPath)
func (m BatchAssignmentModel) View() (view tea.View) {
	var panes []string
	var paneHeight int
	var treeRendered string
	var splitRendered string
	var treeWidth int
	var splitWidth int
	var totalWidth int
	var treeContent string
	var treeContentActualWidth int
	var contentLineCount int
	var contentLines []string
	var treeStyle lipgloss.Style
	var background string
	var promptStyle lipgloss.Style

	if !m.CanView() {
		view = tea.NewView("Loading commit review...")
		goto end
	}

	paneHeight = m.calculatePaneHeight()

	// Create styled panes based on visibility
	if m.showPane1 {
		// Heading + tree content
		promptStyle = m.palette.System.AccentAlt.Foreground().
			Bold(true)
		treeContent = promptStyle.Render(treeHeading) + "\n" + m.treePane.View().Content
		contentLines = strings.Split(treeContent, "\n")
		if len(contentLines) > 0 {
			treeContentActualWidth = ansi.StringWidth(contentLines[0])
			contentLineCount = len(contentLines)
		}

		// DEBUG: Log if tree content is empty
		if treeContent == "" || contentLineCount == 0 {
			m.Logger.Warn("TREE BLANK DEBUG: Tree content is empty",
				"treeContent", treeContent,
				"contentLineCount", contentLineCount,
				"modalOpen", m.batchSelector.IsOpen(),
			)
		}

		// Tree pane: auto-sizes to content width, right padding is dynamic
		// v2: Width() IS total rendered width (border + padding + content all inside)
		// Using Width(total - border) causes premature word-wrapping (BEST_PRACTICES_CHARM_V2.md)
		treeStyle = lipgloss.NewStyle().
			Width(m.treeTotalWidth).
			PaddingLeft(1).
			PaddingRight(m.treeRightPadding).
			Height(paneHeight).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(m.treeBorderColor())

		treeRendered = treeStyle.Render(treeContent)
		panes = append(panes, treeRendered)

		// Measure actual width (first line of rendered output)
		if lines := strings.Split(treeRendered, "\n"); len(lines) > 0 {
			treeWidth = ansi.StringWidth(lines[0])
		}

		// DEBUG: Log tree rendering details
		m.Logger.Info("WIDTH DEBUG View tree details",
			"treeContentWidth", m.treeContentWidth,
			"treeContentActualWidth", treeContentActualWidth,
			"treeRightPadding", m.treeRightPadding,
			"treeTotalWidth", m.treeTotalWidth,
			"treeRenderedWidth", treeWidth,
		)
	}

	// Right pane: message editor, split diff, or context info
	// Parent applies custom border with T-connectors
	if m.showPane2 && m.showPane3 {
		switch {
		case m.showMessageEditor:
			// Show message editor for CommitGroup nodes
			splitRendered = m.renderMessageEditorWithBorder()
		case m.showContextPane:
			// Show context info pane for directory/unassigned nodes
			splitRendered = m.renderContextPaneWithBorder()
		default:
			// Show split diff pane for file nodes
			splitRendered = m.renderSplitPaneWithBorder()
		}
		panes = append(panes, splitRendered)

		// Measure actual width (first line of rendered output)
		if lines := strings.Split(splitRendered, "\n"); len(lines) > 0 {
			splitWidth = ansi.StringWidth(lines[0])
		}
	}

	totalWidth = treeWidth + splitWidth

	// DEBUG: Log actual rendered widths
	m.Logger.Info("WIDTH DEBUG View",
		"treeWidth", treeWidth,
		"splitWidth", splitWidth,
		"totalWidth", totalWidth,
		"terminalWidth", m.terminalWidth,
		"gap", m.terminalWidth-totalWidth,
	)

	background = lipgloss.JoinHorizontal(lipgloss.Top, panes...)

	// Overlay unverified warning if entered without verification
	m.Logger.Debug("View: checking isVerified", "isVerified", m.isVerified)
	if !m.isVerified {
		background = m.overlayUnverifiedWarning(background)
	}

	// Overlay modals if open (recommendation takes priority over batch selector)
	if m.recommendationModal.IsOpen() {
		background = m.recommendationModal.OverlayModal(background)
	}
	if !m.recommendationModal.IsOpen() && m.batchSelector.IsOpen() {
		background = m.batchSelector.OverlayModal(background)
	}
	if m.messageSelector.IsOpen() {
		background = m.messageSelector.OverlayModal(background)
	}
	if m.commitResultModal.IsOpen() {
		background = m.commitResultModal.OverlayModal(background)
	}
	if m.commitConfirmModal.IsOpen() {
		background = m.commitConfirmModal.OverlayModal(background)
	}
	if m.allCommittedModal.IsOpen() {
		background = m.allCommittedModal.OverlayModal(background)
	}
	if m.exitConfirmModal.IsOpen() {
		background = m.exitConfirmModal.OverlayModal(background)
	}
	if m.generatingModal.IsOpen() {
		background = m.generatingModal.OverlayModal(background)
	}

	view = tea.NewView(background)

end:
	return view
}

// overlayUnverifiedWarning overlays "[UNVERIFIED]" warning over the bottom border of the tree view
func (m BatchAssignmentModel) overlayUnverifiedWarning(mainView string) string {
	warningText := "[UNVERIFIED]"

	// Style the warning text with yellow background and black text for visibility
	warningStyle := m.palette.System.EditFg.Foreground().
		Background(m.palette.System.StatusWarn).
		Bold(true).
		Padding(0, 1) // Add padding on left/right

	styledWarning := warningStyle.Render(warningText)

	// Calculate position: ON the bottom border of the left pane (tree)
	mainLines := strings.Split(mainView, "\n")
	mainHeight := len(mainLines)

	// v2: Height(paneHeight) = total rendered height including borders
	// Bottom border is the last row: paneHeight - 1 (0-indexed)
	paneHeight := m.calculatePaneHeight()
	row := paneHeight - 1 // Position ON the bottom border
	if row < 0 {
		row = 0
	}
	if row >= mainHeight {
		row = mainHeight - 1
	}

	// Center horizontally in the left pane
	warningWidth := lipgloss.Width(styledWarning)
	col := (m.treeTotalWidth - warningWidth) / 2
	if col < 0 {
		col = 0
	}

	return teamodal.OverlayModal(mainView, styledWarning, row, col)
}

// WithVerified returns a new model with the verification state updated (used when reusing cached viewer)
// WithVerified returns a new model with the verification state updated (used when reusing cached viewer)
func (m BatchAssignmentModel) WithVerified(verified bool) StackViewer {
	m.Logger.Info("WithVerified called",
		"oldValue", m.isVerified,
		"newValue", verified)
	m.isVerified = verified
	return m
}

// OnEnter implements StackViewer
func (m BatchAssignmentModel) OnEnter() tea.Cmd {
	return m.Init()
}

// OnExit implements StackViewer
func (m BatchAssignmentModel) OnExit() tea.Cmd {
	// Trigger immediate save when exiting to ensure all changes are persisted
	return m.requestImmediateSaveCmd()
}

// CanDrillDown implements StackViewer
func (m BatchAssignmentModel) CanDrillDown() bool {
	return false
}

// CanDrillUp implements StackViewer
func (m BatchAssignmentModel) CanDrillUp() bool {
	return true
}

// HandleDrillDown implements StackViewer
func (m BatchAssignmentModel) HandleDrillDown(_ DrillDownMsg, _ DrillDownArgs) (StackViewer, error) {
	return nil, fmt.Errorf("BatchAssignmentModel does not support drill-down")
}

// CanView implements StackViewer
func (m BatchAssignmentModel) CanView() (canView bool) {
	if m.Logger == nil {
		goto end
	}
	if m.terminalWidth == 0 {
		goto end
	}
	if m.terminalHeight == 0 {
		goto end
	}
	if m.review == nil {
		goto end
	}
	canView = true
end:
	return canView
}

// GetKeyBindings implements StackViewer
func (m BatchAssignmentModel) GetKeyBindings() []teautils.KeyMeta {
	return []teautils.KeyMeta{
		// Navigation
		{
			ID:             teautils.MustParseKeyIdentifier("batch-assignment.exit"),
			Binding:        m.Keys.Exit,
			StatusBar:      true,
			StatusBarLabel: "Back",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Return to file intent view",
		},
		{
			ID:             teautils.MustParseKeyIdentifier("batch-assignment.cycle-focus"),
			Binding:        m.Keys.CycleFocus,
			StatusBar:      true,
			StatusBarLabel: "Focus",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Cycle focus between tree and code panes",
		},
		{
			ID:             teautils.MustParseKeyIdentifier("batch-assignment.toggle-layout"),
			Binding:        m.Keys.ToggleLayout,
			StatusBar:      true,
			StatusBarLabel: "Layout",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Toggle between full view and code-only view",
		},
		// Actions
		{
			ID:             teautils.MustParseKeyIdentifier("batch-assignment.recommendations"),
			Binding:        m.Keys.AskAI,
			StatusBar:      true,
			StatusBarLabel: "Recs",
			HelpModal:      true,
			Category:       "Actions",
			HelpText:       "Request AI recommendations for commit grouping",
		},
		{
			ID:             teautils.MustParseKeyIdentifier("batch-assignment.reorganize"),
			Binding:        m.Keys.Reorganize,
			StatusBar:      true,
			StatusBarLabel: "Reorg",
			HelpModal:      true,
			Category:       "Actions",
			HelpText:       "Reorganize tree based on current assignments",
		},
		{
			ID:             teautils.MustParseKeyIdentifier("batch-assignment.switch-batch"),
			Binding:        m.Keys.SwitchBatch,
			StatusBar:      true,
			StatusBarLabel: "Batch",
			HelpModal:      true,
			Category:       "Actions",
			HelpText:       "Switch between commit batches",
		},
		{
			ID:        teautils.MustParseKeyIdentifier("batch-assignment.copy-messages"),
			Binding:   m.Keys.CopyMessages,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "Copy all messages to clipboard",
		},
	}
}

// StatusIndicators implements StackViewer - returns right-side status indicators.
func (m BatchAssignmentModel) StatusIndicators() (indicators []teastatus.StatusIndicator) {
	if m.review != nil {
		indicators = append(indicators, teastatus.NewStatusIndicator(
			fmt.Sprintf("%d batches", len(m.review.Batches)),
		))
	}
	if m.messageEditor.IsEditing() && m.messageEditor.HasOverlongLine() {
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "!",
			Style: m.palette.System.StatusError.Foreground().Bold(true),
		})
	}
	if !m.isVerified {
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "Unverified",
			Style: m.palette.System.StatusError.Foreground(),
		})
	}
	return indicators
}

// ContentHeight implements StackViewer
func (m BatchAssignmentModel) ContentHeight() int {
	return m.terminalHeight
}

// ContentWidth implements StackViewer
func (m BatchAssignmentModel) ContentWidth() int {
	return m.terminalWidth
}

// togglePane toggles the visibility of a pane (1, 2, or 3)
// toggleLayout cycles between 2 layout states:
// - Full view: Tree + Split diff panes (default)
// - Code focus: Split diff panes only (tree hidden)
func (m BatchAssignmentModel) toggleLayout() BatchAssignmentModel {
	// Toggle tree visibility - code panes always stay visible
	m.showPane1 = !m.showPane1

	// If tree is now hidden and focus was on tree, move focus to code
	if !m.showPane1 && m.focusedPane == FocusTree {
		m.focusedPane = FocusCode
		m.splitPane = m.splitPane.Focus()
	}

	m = m.recalculateLayout()

	return m
}

// cycleFocus cycles focus between tree pane and code pane (skipping pane 2)
func (m BatchAssignmentModel) cycleFocus() BatchAssignmentModel {
	// Clear double-tap state when changing focus
	m.blockAssignPending = false
	m.lastBlockAssignGroup = -1

	switch m.focusedPane {
	case FocusTree:
		m.focusedPane = FocusCode
		if m.showContextPane {
			m.contextPane = m.contextPane.Focus()
		} else {
			m.splitPane = m.splitPane.Focus()
		}
	case FocusCode:
		m.focusedPane = FocusTree
		if m.showContextPane {
			m.contextPane = m.contextPane.Blur()
		} else {
			m.splitPane = m.splitPane.Blur()
		}
	}

	return m
}

// hasDivergentAssignments returns true if the tree needs a reorg.
// This is derived: checks if any file has lines assigned to multiple groups
// or if the tree structure doesn't match the reactive derivation.
// Since the tree is rebuilt on reorg, divergence means the tree
// was built before the latest assignment changes.
func (m BatchAssignmentModel) hasDivergentAssignments() bool {
	tree := m.treePane.Tree()
	if tree == nil {
		return false
	}

	batch := m.review.ActiveBatch()
	if batch == nil {
		return false
	}

	// Build set of which groups each file currently appears under in the tree
	treeFileGroups := make(map[dt.RelFilepath]map[int]bool)
	for _, rootNode := range tree.Nodes() {
		m.collectTreeFileGroups(rootNode, treeFileGroups)
	}

	// For every file in fileBlocks, check if the tree matches the reactive derivation
	for filePath, blockInfo := range m.fileBlocks {
		groupIDs := batch.GetGroupIDsForFile(filePath, blockInfo.Blocks)
		treeGroups := treeFileGroups[filePath]

		// Build expected set of groups from data
		expected := make(map[int]bool, len(groupIDs))
		for _, gid := range groupIDs {
			expected[gid] = true
		}

		// If file has only unassigned lines and no tree presence, skip
		// (normal on first load before tree is built)
		if treeGroups == nil {
			continue
		}

		// Compare expected vs actual tree groups (both directions)
		if len(expected) != len(treeGroups) {
			return true
		}
		for gid := range expected {
			if !treeGroups[gid] {
				return true
			}
		}
	}

	// Fallback: check for sticky indicators on tree nodes.
	// Indicators persist until reorg, so if any file node still has
	// DivergentGroups set, the tree needs a reorg.
	for _, rootNode := range tree.Nodes() {
		if m.hasNodeWithDivergentGroups(rootNode) {
			return true
		}
	}

	return false
}

// committableGroupID returns the commit group ID available from the current selection.
// When a commit group node is selected, returns that group's ID.
// When a file or directory under a commit group is selected, returns the parent group ID.
// Returns 0 when no commit group context is available (e.g. "Not Assigned" selection).
func (m BatchAssignmentModel) committableGroupID() (groupID int) {
	var focused *teatree.Node[BatchAssignmentNodeData]
	var data *BatchAssignmentNodeData

	if m.showMessageEditor && m.selectedGroupID > 0 {
		groupID = m.selectedGroupID
		goto end
	}

	focused = m.treePane.FocusedNode()
	if focused == nil {
		goto end
	}

	data = focused.Data()
	if (data.Kind == BANodeFile || data.Kind == BANodeDirectory) && data.GroupID > 0 {
		groupID = data.GroupID
	}

end:
	return groupID
}

// groupHasCommittableMessage returns true if the specified group has a non-empty active message.
// Works whether or not the message editor is loaded for the group.
func (m BatchAssignmentModel) groupHasCommittableMessage(groupID int) (has bool) {
	var batch *gompkg.CommitBatch
	var active *gompkg.MessageCandidate

	if groupID == 0 {
		goto end
	}

	// If message editor is loaded for this group, delegate to it
	if m.showMessageEditor && m.selectedGroupID == groupID {
		has = m.messageEditor.hasMessage()
		goto end
	}

	// Check group data directly
	batch = m.review.ActiveBatch()
	if batch == nil {
		goto end
	}

	for _, g := range batch.Groups {
		if g.ID == groupID {
			active = g.Candidates.Active()
			has = active != nil && !active.IsEmpty()
			goto end
		}
	}

end:
	return has
}

// hasNodeWithDivergentGroups recursively checks if any file node has non-empty DivergentGroups.
func (m BatchAssignmentModel) hasNodeWithDivergentGroups(node *teatree.Node[BatchAssignmentNodeData]) bool {
	data := node.Data()
	if data.Kind == BANodeFile && len(data.DivergentGroups) > 0 {
		return true
	}
	for _, child := range node.Children() {
		if m.hasNodeWithDivergentGroups(child) {
			return true
		}
	}
	return false
}

// collectTreeFileGroups recursively collects which groups each file appears under in the tree.
func (m BatchAssignmentModel) collectTreeFileGroups(node *teatree.Node[BatchAssignmentNodeData], result map[dt.RelFilepath]map[int]bool) {
	data := node.Data()
	if data.Kind == BANodeFile {
		if result[data.FilePath] == nil {
			result[data.FilePath] = make(map[int]bool)
		}
		result[data.FilePath][data.GroupID] = true
	}
	for _, child := range node.Children() {
		m.collectTreeFileGroups(child, result)
	}
}

// reorganizeTree rebuilds the tree with reactive multi-group membership.
// Files appear under EVERY group that has >=1 line assigned to it.
// Preserves expanded/collapsed state of existing nodes.
// If the focused file moves to a different group, focus follows it.
func (m BatchAssignmentModel) reorganizeTree() BatchAssignmentModel {
	// Capture tree state before reorganizing
	treeState := m.treePane.CaptureTreeState()

	// Capture focused file path before rebuild (node IDs include group prefix
	// like "g0:errors.go" — when a file moves groups, the ID changes)
	var focusedFilePath dt.RelFilepath
	focusedNode := m.treePane.FocusedNode()
	if focusedNode != nil && focusedNode.Data().Kind == BANodeFile {
		focusedFilePath = focusedNode.Data().FilePath
	}

	// Reset cached tree width so layout recalculates for new content structure
	m.treeContentWidth = 0

	// Rebuild tree — reactive getFilesForGroup derives multi-group membership
	m.treePane = m.treePane.SetFileBlocks(m.fileBlocks)

	// Restore tree state (expanded/collapsed nodes, focus)
	if treeState != nil {
		m.treePane = m.treePane.RestoreTreeState(treeState)
	}

	// If the focused file moved groups, its old node ID won't exist.
	// FocusedNode() falls back to FirstNode() in that case — detect and fix.
	if focusedFilePath != "" {
		currentFocused := m.treePane.FocusedNode()
		if currentFocused == nil || currentFocused.Data().FilePath != focusedFilePath {
			m.treePane = m.treePane.FocusFile(focusedFilePath)
		}
	}

	// Recalculate layout for the new tree content
	m = m.recalculateLayout()

	return m
}

// getFilesInGroup returns files that have at least one line assigned to the specified group.
func (m BatchAssignmentModel) getFilesInGroup(groupID int) []dt.RelFilepath {
	batch := m.review.ActiveBatch()
	if batch == nil {
		return nil
	}
	return batch.FilePathsForGroup(groupID)
}

// selectFile loads file content into both code panes
func (m BatchAssignmentModel) selectFile(path dt.RelFilepath) (m2 BatchAssignmentModel) {
	var fileChanges *gitutils.FileChanges
	var blockInfo *gompkg.FileBlockInfo
	var err error
	var exists bool

	m2 = m
	m2.selectedFile = path

	// Clear double-tap state when switching files
	m2.blockAssignPending = false
	m2.lastBlockAssignGroup = -1

	// Get split pane diff data
	fileChanges, err = m.repo.GetFileChanges(m.context, path)
	if err != nil {
		m2.Logger.Error("Failed to get file changes", "path", path, "error", err)
		goto end
	}
	if fileChanges == nil {
		panic("Make Goland's faulty nil-checker stop complaining")
	}

	// Load content into split pane using new method
	m2.splitPane = m2.splitPane.SetContent(fileChanges.ToDiffContent())

	// Center view on first change block for optimal initial display
	m2.splitPane = m2.splitPane.CenterOnFirstChangeBlock()

	// Recalculate layout now that line number widths may have changed
	m2 = m2.recalculateLayout()

	// Load block info if available
	blockInfo, exists = m2.fileBlocks[path]
	if !exists {
		goto end
	}

	// Update gutter based on assignments
	m2 = m2.updateGutterFromBlocks(blockInfo)

end:
	return m2
}

// assignLinesToGroup assigns cursor line (or Shift+arrow selection) to a commit group.
// Use plain number keys (1-8, 0) for line-level assignment.
// Returns the updated model and a command to trigger debounced save.
func (m BatchAssignmentModel) assignLinesToGroup(groupID int) (BatchAssignmentModel, tea.Cmd) {
	var start int
	var end int
	var blockInfo *gompkg.FileBlockInfo
	var rowIdx int
	var row teadiffview.SplitPaneRow
	var block *gompkg.ChangeBlockInfo
	var exists bool
	var forked bool

	// Fork if editing a recommendation batch
	m, forked = m.forkBatchIfNeeded()
	if forked {
		m.Logger.Info("Forked batch before line assignment")
	}

	// Get file block info
	blockInfo, exists = m.fileBlocks[m.selectedFile]
	if !exists || blockInfo == nil {
		m.Logger.Warn("No block info for file", "file", m.selectedFile)
		return m, nil
	}

	// Get selected lines from split pane (Shift+arrow selection)
	start, end = m.splitPane.GetSelectedLines()

	if start == -1 || end == -1 {
		// No selection - use cursor position only
		cursorIdx := m.splitPane.CursorIndex()
		if cursorIdx < 0 || cursorIdx >= len(m.splitPane.Rows()) {
			return m, nil
		}
		start = cursorIdx
		end = cursorIdx
	}

	// Get the active batch for mutation
	batch := m.review.ActiveBatch()
	if batch == nil {
		return m, nil
	}

	// Process each row in the selection
	for rowIdx = start; rowIdx <= end; rowIdx++ {
		if rowIdx < 0 || rowIdx >= len(m.splitPane.Rows()) {
			continue
		}
		row = m.splitPane.Rows()[rowIdx]

		// Skip unchanged lines
		if row.BlockIndex == 0 {
			continue
		}

		// Get the block for this row
		block = blockInfo.GetBlockByIndex(row.BlockIndex)
		if block == nil {
			continue
		}

		// Assign only this specific line via CommitBatch (single source of truth)
		batch.SetLineGroupID(m.selectedFile, block.Checksum, row.LineOffset, groupID, block.LineCount())
		m.Logger.Info("Assigned line to group",
			"block_index", row.BlockIndex,
			"line_offset", row.LineOffset,
			"group_id", groupID,
			"file", m.selectedFile,
		)
	}

	// Update UI from CommitBatch
	m = m.updateFileUI(m.selectedFile)

	return m, m.requestSaveCmd()
}

// assignBlockToGroup assigns all lines in the current block to a commit group.
// Use Alt+number keys (Alt+1-8, Alt+0) for block-level assignment.
// Returns the updated model and a command to trigger debounced save.
func (m BatchAssignmentModel) assignBlockToGroup(groupID int) (BatchAssignmentModel, tea.Cmd) {
	var blockInfo *gompkg.FileBlockInfo
	var row teadiffview.SplitPaneRow
	var block *gompkg.ChangeBlockInfo
	var batch *gompkg.CommitBatch
	var exists bool
	var cursorIdx int
	var forked bool

	// Fork if editing a recommendation batch
	m, forked = m.forkBatchIfNeeded()
	if forked {
		m.Logger.Info("Forked batch before block assignment")
	}

	// Get file block info
	blockInfo, exists = m.fileBlocks[m.selectedFile]
	if !exists || blockInfo == nil {
		m.Logger.Warn("No block info for file", "file", m.selectedFile)
		return m, nil
	}

	// Get the current cursor position
	cursorIdx = m.splitPane.CursorIndex()
	if cursorIdx < 0 || cursorIdx >= len(m.splitPane.Rows()) {
		return m, nil
	}

	row = m.splitPane.Rows()[cursorIdx]

	// Skip if cursor is on an unchanged line
	if row.BlockIndex == 0 {
		m.Logger.Warn("Cursor not on a change block", "cursor_idx", cursorIdx)
		return m, nil
	}

	// Get the block for this row
	block = blockInfo.GetBlockByIndex(row.BlockIndex)
	if block == nil {
		return m, nil
	}

	// Mutate CommitPlan (single source of truth)
	batch = m.review.ActiveBatch()
	if batch == nil {
		return m, nil
	}
	batch.AssignBlockToGroup(m.selectedFile, block.Checksum, groupID, block.LineCount())

	m.Logger.Info("Assigned block to group via CommitBatch",
		"block_index", row.BlockIndex,
		"group_id", groupID,
		"line_count", block.LineCount(),
		"file", m.selectedFile,
	)

	// Update UI from CommitBatch
	m = m.updateFileUI(m.selectedFile)

	return m, m.requestSaveCmd()
}

// clearAllAssignments clears all block assignments in the currently selected file.
// All blocks become unassigned (groupID = 0).
func (m BatchAssignmentModel) clearAllAssignments() (BatchAssignmentModel, tea.Cmd) {
	var batch *gompkg.CommitBatch
	var forked bool

	// Fork if editing a recommendation batch
	m, forked = m.forkBatchIfNeeded()
	if forked {
		m.Logger.Info("Forked batch before clearing assignments")
	}

	if m.fileBlocks[m.selectedFile] == nil {
		m.Logger.Warn("No block info for file", "file", m.selectedFile)
		return m, nil
	}

	// Mutate CommitPlan (single source of truth)
	batch = m.review.ActiveBatch()
	if batch == nil {
		return m, nil
	}
	batch.ClearFileAssignments(m.selectedFile)

	m.Logger.Info("Cleared all assignments via CommitBatch", "file", m.selectedFile)

	// Update UI from CommitBatch
	m = m.updateFileUI(m.selectedFile)

	return m, m.requestSaveCmd()
}

// assignAllToGroup assigns all blocks in the currently selected file to the specified group.
func (m BatchAssignmentModel) assignAllToGroup(groupID int) (BatchAssignmentModel, tea.Cmd) {
	var blockInfo *gompkg.FileBlockInfo
	var batch *gompkg.CommitBatch
	var exists bool
	var forked bool

	// Fork if editing a recommendation batch
	m, forked = m.forkBatchIfNeeded()
	if forked {
		m.Logger.Info("Forked batch before assigning all blocks")
	}

	blockInfo, exists = m.fileBlocks[m.selectedFile]
	if !exists || blockInfo == nil {
		m.Logger.Warn("No block info for file", "file", m.selectedFile)
		return m, nil
	}

	// Mutate CommitPlan (single source of truth)
	batch = m.review.ActiveBatch()
	if batch == nil {
		return m, nil
	}
	for _, block := range blockInfo.Blocks {
		batch.AssignBlockToGroup(m.selectedFile, block.Checksum, groupID, block.LineCount())
	}

	m.Logger.Info("Assigned all blocks to group via CommitBatch", "file", m.selectedFile, "group_id", groupID)

	// Update UI from CommitBatch
	m = m.updateFileUI(m.selectedFile)

	return m, m.requestSaveCmd()
}

// calculateLayout calculates and stores all pane widths
// Returns updated model with layout cache populated
func (m BatchAssignmentModel) calculateLayout() BatchAssignmentModel {
	const (
		treePaddingWidth = 2 // PaddingLeft(1) + PaddingRight(1)
		treeBorderLeft   = 1 // Left border: 1 char
		treeBorderRight  = 1 // Right border: 1 char
	)
	var remainingWidth int
	var treeBorderWidth int
	var normalTreeTotal int
	var potentialRemaining int

	// Reset calculated widths
	m.treeTotalWidth = 0
	m.treeRightPadding = 1 // Default right padding
	m.splitContentWidth = 0
	m.splitTotalWidth = 0

	// Calculate tree dimensions
	if m.showPane1 {
		// Tree auto-sizes to content: 1 column padding on each side
		// Minimum width ensures the heading doesn't wrap
		m.treeContentWidth = m.treePane.LayoutWidth()
		if m.treeContentWidth < len(treeHeading) {
			m.treeContentWidth = len(treeHeading)
		}

		// Full border (both sides)
		treeBorderWidth = treeBorderLeft + treeBorderRight

		// Calculate what tree total would be with default padding
		normalTreeTotal = m.treeContentWidth + 1 + 1 + treeBorderWidth // left pad + right pad + border

		// Split pane formula: total = 3 + leftLineNum + rightLineNum + 2*content
		// Integer division (remaining - 3 - leftLineNum - rightLineNum) / 2 loses precision when odd
		// So we need (remaining - 3 - leftLineNum - rightLineNum) to be EVEN
		// Calculate what remaining would be with default padding
		potentialRemaining = m.terminalWidth - normalTreeTotal
		// Account for line numbers in odd-width calculation
		leftLineNumWidth := m.splitPane.LeftLineNumWidth()
		rightLineNumWidth := m.splitPane.RightLineNumWidth()
		availableForContent := potentialRemaining - 3 - leftLineNumWidth - rightLineNumWidth
		// If available width for content is ODD, add padding to make it EVEN
		if (m.showPane2 && m.showPane3) && availableForContent%2 == 1 {
			m.treeRightPadding = 2 // Consume 1 extra char to make content width even
		}

		// Calculate actual tree total with dynamic right padding
		m.treeTotalWidth = m.treeContentWidth + 1 + m.treeRightPadding + treeBorderWidth
	}

	// Remaining width for split pane
	remainingWidth = m.terminalWidth - m.treeTotalWidth

	// Allocate to split pane if both code panes visible
	if m.showPane2 && m.showPane3 {
		// Single split pane gets all remaining width
		m.splitTotalWidth = remainingWidth

		// Content width for each side, accounting for line numbers
		// Parent border: │content│ = 2 chars (left + right)
		// Separator between panes: 1 char
		// Line numbers: leftLineNumWidth + rightLineNumWidth
		// Formula: total = border(2) + leftLineNum + leftContent + separator(1) + rightLineNum + rightContent
		// So: total = 3 + leftLineNum + rightLineNum + 2*content
		// Therefore: content = (total - 3 - leftLineNum - rightLineNum) / 2
		leftLineNumWidth := m.splitPane.LeftLineNumWidth()
		rightLineNumWidth := m.splitPane.RightLineNumWidth()
		m.splitContentWidth = (m.splitTotalWidth - 3 - leftLineNumWidth - rightLineNumWidth) / 2

		// DEBUG: Log width calculations
		m.Logger.Info("WIDTH DEBUG calculateLayout",
			"terminalWidth", m.terminalWidth,
			"treeContentWidth", m.treeContentWidth,
			"treeRightPadding", m.treeRightPadding,
			"treeTotalWidth", m.treeTotalWidth,
			"normalTreeTotal", normalTreeTotal,
			"potentialRemaining", potentialRemaining,
			"remainingWidth", remainingWidth,
			"splitTotalWidth", m.splitTotalWidth,
			"leftLineNumWidth", leftLineNumWidth,
			"rightLineNumWidth", rightLineNumWidth,
			"splitContentWidth", m.splitContentWidth,
		)
	}

	return m
}

// calculateTreeHeight returns the content height for the tree pane (inner, excluding borders).
func (m BatchAssignmentModel) calculateTreeHeight() int {
	return m.calculatePaneHeight() - PaneBorderLines
}

// calculatePaneHeight returns the total rendered height for panes (outer, including borders).
// In lipgloss v2, Height(n) sets total rendered height — borders fit inside n.
func (m BatchAssignmentModel) calculatePaneHeight() int {
	return m.terminalHeight - PaneHeightForDirectoryView
}

// calculatePaneInnerHeight returns the content height inside a pane (inner, excluding borders).
func (m BatchAssignmentModel) calculatePaneInnerHeight() int {
	return m.calculatePaneHeight() - PaneBorderLines
}

// renderSplitPaneWithBorder renders the split pane with custom border and T-connectors
func (m BatchAssignmentModel) renderSplitPaneWithBorder() string {
	var contentWidth int
	var expectedContentWidth int
	var result strings.Builder
	var content string
	var lines []string
	var paddedLine string
	var visualWidth int
	var actualContentWidth int

	contentWidth = m.splitContentWidth
	content = m.splitPane.View().Content
	lines = strings.Split(content, "\n")

	// Measure actual content width from first line
	if len(lines) > 0 {
		actualContentWidth = ansi.StringWidth(lines[0])
	}

	// Expected width of content from split pane:
	// leftLineNum + leftContent + separator + rightLineNum + rightContent
	leftLineNumWidth := m.splitPane.LeftLineNumWidth()
	rightLineNumWidth := m.splitPane.RightLineNumWidth()
	expectedContentWidth = leftLineNumWidth + contentWidth + 1 + rightLineNumWidth + contentWidth

	// DEBUG: Log split pane rendering
	m.Logger.Info("WIDTH DEBUG renderSplitPaneWithBorder",
		"splitContentWidth", contentWidth,
		"leftLineNumWidth", leftLineNumWidth,
		"rightLineNumWidth", rightLineNumWidth,
		"expectedContentWidth", expectedContentWidth,
		"actualContentWidth", actualContentWidth,
		"lineCount", len(lines),
	)

	// Build top border with T-connector
	// Each side: lineNumWidth + contentWidth
	leftSideWidth := leftLineNumWidth + contentWidth
	rightSideWidth := rightLineNumWidth + contentWidth
	result.WriteString("╭")
	result.WriteString(strings.Repeat("─", leftSideWidth))
	result.WriteString("┬")
	result.WriteString(strings.Repeat("─", rightSideWidth))
	result.WriteString("╮\n")

	// Content lines with left/right borders - ensure each line is padded to full width
	for _, line := range lines {
		// Get visual width (accounting for ANSI codes)
		visualWidth = ansi.StringWidth(line)

		// Pad line to expected width if needed
		paddedLine = line
		if visualWidth < expectedContentWidth {
			paddedLine = line + strings.Repeat(" ", expectedContentWidth-visualWidth)
		}

		result.WriteString("│")
		result.WriteString(paddedLine)
		result.WriteString("│\n")
	}

	// Build bottom border with T-connector
	result.WriteString("╰")
	result.WriteString(strings.Repeat("─", leftSideWidth))
	result.WriteString("┴")
	result.WriteString(strings.Repeat("─", rightSideWidth))
	result.WriteString("╯")

	return result.String()
}

// recalculateLayout updates all pane sizes
func (m BatchAssignmentModel) recalculateLayout() BatchAssignmentModel {
	var innerHeight int
	var contextWidth int

	// Calculate and cache all widths
	m = m.calculateLayout()
	innerHeight = m.calculatePaneInnerHeight()

	// SetSize receives content dimensions (inner, excluding borders)
	m.treePane = m.treePane.SetSize(m.treeContentWidth, innerHeight)
	m.splitPane = m.splitPane.SetSize(m.splitContentWidth, innerHeight)

	// Context pane uses full width (spans both sides of what would be split pane)
	contextWidth = m.splitPane.LeftLineNumWidth() + m.splitContentWidth + 1 + m.splitPane.RightLineNumWidth() + m.splitContentWidth
	m.contextPane = m.contextPane.SetSize(contextWidth, innerHeight)

	return m
}

// handleTreePaneFocus handles updates when tree pane has focus
func (m BatchAssignmentModel) handleTreePaneFocus(msg tea.Msg) (BatchAssignmentModel, tea.Cmd) {
	var cmd tea.Cmd
	var selectedFile dt.RelFilepath
	var ok bool
	var node *teatree.Node[BatchAssignmentNodeData]
	var data *BatchAssignmentNodeData
	var groupID int
	var matched bool

	// Check for number keys 1-8 and 0 for tree-based assignment BEFORE delegating
	// This allows assigning all blocks in a file or directory to a commit group
	groupID, matched = m.lineGroupIDFromKeyMsg(msg)
	if matched {
		node = m.treePane.FocusedNode()
		if node != nil {
			data = node.Data()
			if data != nil && (data.Kind == BANodeFile || data.Kind == BANodeDirectory || data.Kind == BANodeCommitGroup || data.Kind == BANodeUnassigned) {
				return m.assignTreeNodeToGroup(node, groupID)
			}
		}
	}

	// Remember previous selection and tree width
	previousFile := m.selectedFile
	previousTreeWidth := m.treePane.LayoutWidth()

	// Delegate to tree pane
	m.treePane, cmd = m.treePane.Update(msg)

	// Recalculate layout if tree width changed (e.g. expand/collapse)
	if m.treePane.LayoutWidth() != previousTreeWidth {
		m = m.recalculateLayout()
	}

	// Get focused node to determine content type
	node = m.treePane.FocusedNode()
	if node == nil {
		return m, cmd
	}

	data = node.Data()
	if data == nil {
		return m, cmd
	}

	// Handle based on node kind
	switch data.Kind {
	case BANodeFile:
		// File selected - show split diff pane
		m.showContextPane = false
		m.showMessageEditor = false
		m.selectedGroupID = 0
		selectedFile, ok = m.treePane.SelectedFile()
		if ok && selectedFile != previousFile {
			m = m.selectFile(selectedFile)
		}

	case BANodeCommitGroup:
		// Commit group selected - show message editor instead of context pane
		m.showContextPane = false
		m.showMessageEditor = true
		m.selectedGroupID = data.GroupID
		m = m.loadMessageEditor(data.GroupID)

	case BANodeDirectory:
		// Directory selected - show context pane with condensed diffs
		m.showContextPane = true
		m.showMessageEditor = false
		m.selectedGroupID = 0
		m = m.loadDirectoryContext(data.FilePath, data.GroupID)

	case BANodeUnassigned:
		// "Not Assigned" selected - show context pane with help
		m.showContextPane = true
		m.showMessageEditor = false
		m.selectedGroupID = 0
		m = m.loadUnassignedContext()
	}

	return m, cmd
}

// assignTreeNodeToGroup assigns all blocks in a file or all files under a directory
// to the specified commit group. This is triggered by pressing 1-8 or 0 while
// a file or directory node is focused in the tree pane.
func (m BatchAssignmentModel) assignTreeNodeToGroup(node *teatree.Node[BatchAssignmentNodeData], groupID int) (BatchAssignmentModel, tea.Cmd) {
	var files []dt.RelFilepath
	var forked bool
	var fileCount int
	var infoMsg string

	// Fork if editing a recommendation batch
	m, forked = m.forkBatchIfNeeded()
	if forked {
		m.Logger.Info("Forked batch before tree node assignment")
	}

	// Collect all file paths from this node (single file or recursive directory)
	files = m.collectFilesFromNode(node)
	if len(files) == 0 {
		return m, nil
	}

	// Mutate CommitPlan (single source of truth)
	batch := m.review.ActiveBatch()
	if batch == nil {
		return m, nil
	}

	for _, filePath := range files {
		blockInfo, exists := m.fileBlocks[filePath]
		if !exists || blockInfo == nil {
			continue
		}

		if groupID == 0 {
			// Clear assignments — remove file from batch
			batch.ClearFileAssignments(filePath)
		} else {
			// Assign all blocks in this file to the specified group
			for _, block := range blockInfo.Blocks {
				batch.AssignBlockToGroup(filePath, block.Checksum, groupID, block.LineCount())
			}
		}
		fileCount++
	}

	if fileCount == 0 {
		return m, nil
	}

	m.Logger.Info("Assigned tree node to group via CommitBatch",
		"node_kind", node.Data().Kind.String(),
		"group_id", groupID,
		"file_count", fileCount,
	)

	// Update ALL file UI from CommitBatch
	m = m.updateAllFileUI()

	data := node.Data()

	// Expand first-level children of the focused node so files are visible
	// after bulk assignment from a parent (directory, group, or unassigned)
	if data.Kind != BANodeFile {
		for _, child := range node.Children() {
			child.SetExpanded(true)
		}
	}

	// Recalculate layout since tree content changed (new nodes visible)
	m = m.recalculateLayout()

	// Build info message
	var nodeName string
	switch data.Kind {
	case BANodeFile:
		nodeName = string(data.FilePath.Base())
	case BANodeCommitGroup, BANodeUnassigned:
		nodeName = data.GroupName
	default:
		nodeName = string(data.FilePath.Base())
	}

	if groupID == 0 {
		if data.Kind == BANodeFile {
			infoMsg = fmt.Sprintf("Unassigned %s", nodeName)
		} else {
			infoMsg = fmt.Sprintf("Unassigned %d files in %s", fileCount, nodeName)
		}
	} else {
		if data.Kind == BANodeFile {
			infoMsg = fmt.Sprintf("%s → commit #%d", nodeName, groupID)
		} else {
			infoMsg = fmt.Sprintf("%d files in %s → commit #%d", fileCount, nodeName, groupID)
		}
	}

	return m, tea.Batch(m.requestSaveCmd(), func() tea.Msg { return onInfoMsg{msg: infoMsg} })
}

// collectFilesFromNode collects all file paths from a node.
// For file nodes, returns a single-element slice.
// For directory nodes, recursively collects all files underneath.
func (m BatchAssignmentModel) collectFilesFromNode(node *teatree.Node[BatchAssignmentNodeData]) []dt.RelFilepath {
	var files []dt.RelFilepath

	data := node.Data()
	if data == nil {
		return files
	}

	switch data.Kind {
	case BANodeFile:
		// Single file
		files = append(files, data.FilePath)

	case BANodeDirectory, BANodeUnassigned, BANodeCommitGroup:
		// Recursively collect files from children
		for _, child := range node.Children() {
			files = append(files, m.collectFilesFromNode(child)...)
		}
	}

	return files
}

// handleCodePaneFocus handles updates when code pane has focus
func (m BatchAssignmentModel) handleCodePaneFocus(msg tea.Msg) (m2 BatchAssignmentModel, cmd tea.Cmd) {
	var groupID int
	var matched bool

	m2 = m

	// If context pane is showing, handle scrolling for it instead of split pane
	if m2.showContextPane {
		m2 = m2.handleContextPaneFocus(msg)
		return m2, nil
	}

	// Check for line assignment keys (1-8, 0)
	groupID, matched = m.lineGroupIDFromKeyMsg(msg)
	if matched {
		m2.blockAssignPending = false // Clear double-tap state
		m2.lastBlockAssignGroup = -1
		m2, cmd = m2.assignLinesToGroup(groupID)
		goto end
	}

	// Check for block assignment keys (Alt+1-8, Alt+0)
	// Double-tap: first Alt+n assigns block, second Alt+n assigns all blocks in file
	groupID, matched = m.blockGroupIDFromKeyMsg(msg)
	if matched {
		if m2.blockAssignPending && m2.lastBlockAssignGroup == groupID {
			// Double-tap detected: assign ALL blocks in file
			m2.blockAssignPending = false
			m2.lastBlockAssignGroup = -1
			m2, cmd = m2.assignAllToGroup(groupID)
			// Send info message to AppModel for display
			var infoMsg string
			if groupID == 0 {
				infoMsg = "All blocks unassigned"
			} else {
				infoMsg = fmt.Sprintf("All blocks assigned to commit #%d", groupID)
			}
			cmd = tea.Batch(cmd, func() tea.Msg { return onInfoMsg{msg: infoMsg} })
			m2.Logger.Info("Double-tap detected, assigning all blocks", "group_id", groupID)
		} else {
			// First tap: assign current block, set up for potential double-tap
			m2, cmd = m2.assignBlockToGroup(groupID)
			m2.blockAssignPending = true
			m2.lastBlockAssignGroup = groupID
		}
		goto end
	}

	// Any other key clears the double-tap state
	m2.blockAssignPending = false
	m2.lastBlockAssignGroup = -1

	// Delegate navigation to split pane
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.Keys.CodeUp):
			m2.splitPane = m2.splitPane.ClearSelection()
			m2.splitPane = m2.splitPane.MoveCursorUp()
		case key.Matches(msg, m.Keys.CodeDown):
			m2.splitPane = m2.splitPane.ClearSelection()
			m2.splitPane = m2.splitPane.MoveCursorDown()
		case key.Matches(msg, m.Keys.CodeSelectUp):
			m2.splitPane = m2.splitPane.ExtendSelectionUp()
		case key.Matches(msg, m.Keys.CodeSelectDown):
			m2.splitPane = m2.splitPane.ExtendSelectionDown()
		case key.Matches(msg, m.Keys.CodeSelectAll):
			m2.splitPane = m2.splitPane.ToggleBlockSelection()
		case key.Matches(msg, m.Keys.CodePageUp):
			m2.splitPane = m2.splitPane.ClearSelection()
			m2.splitPane = m2.splitPane.PageUp()
		case key.Matches(msg, m.Keys.CodePageDown):
			m2.splitPane = m2.splitPane.ClearSelection()
			m2.splitPane = m2.splitPane.PageDown()
		case key.Matches(msg, m.Keys.CodeGoToTop):
			m2.splitPane = m2.splitPane.ClearSelection()
			m2.splitPane = m2.splitPane.GoToTop()
		case key.Matches(msg, m.Keys.CodeGoToBottom):
			m2.splitPane = m2.splitPane.ClearSelection()
			m2.splitPane = m2.splitPane.GoToBottom()
		case key.Matches(msg, m.Keys.ScrollLeft):
			m2.splitPane = m2.splitPane.ScrollLeft()
		case key.Matches(msg, m.Keys.ScrollRight):
			m2.splitPane = m2.splitPane.ScrollRight()
		case key.Matches(msg, m.Keys.ScrollHome):
			m2.splitPane = m2.splitPane.ScrollToColumn(0)
		case key.Matches(msg, m.Keys.ScrollEnd):
			m2.splitPane = m2.splitPane.ScrollToEnd()
		default:
			m2.splitPane, cmd = m2.splitPane.Update(msg)
		}
	default:
		m2.splitPane, cmd = m2.splitPane.Update(msg)
	}

end:
	return m2, cmd
}

// handleContextPaneFocus handles key events when the context pane has focus
func (m BatchAssignmentModel) handleContextPaneFocus(msg tea.Msg) BatchAssignmentModel {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.Keys.CodeUp):
			m.contextPane = m.contextPane.ScrollUp()
		case key.Matches(msg, m.Keys.CodeDown):
			m.contextPane = m.contextPane.ScrollDown()
		case key.Matches(msg, m.Keys.CodePageUp):
			// Scroll up by multiple lines
			for i := 0; i < 10; i++ {
				m.contextPane = m.contextPane.ScrollUp()
			}
		case key.Matches(msg, m.Keys.CodePageDown):
			// Scroll down by multiple lines
			for i := 0; i < 10; i++ {
				m.contextPane = m.contextPane.ScrollDown()
			}
		case key.Matches(msg, m.Keys.CodeGoToTop):
			// Scroll to top
			for m.contextPane.scrollOffset > 0 {
				m.contextPane = m.contextPane.ScrollUp()
			}
		case key.Matches(msg, m.Keys.CodeGoToBottom):
			// Scroll to bottom
			for i := 0; i < 1000; i++ {
				prev := m.contextPane.scrollOffset
				m.contextPane = m.contextPane.ScrollDown()
				if m.contextPane.scrollOffset == prev {
					break
				}
			}
		}
	}
	return m
}

// lineGroupIDFromKeyMsg extracts a group ID from a key message if it matches a line assignment key (1-8, 0)
func (m BatchAssignmentModel) lineGroupIDFromKeyMsg(msg tea.Msg) (groupID int, matched bool) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return 0, false
	}

	switch {
	case key.Matches(keyMsg, m.Keys.AssignLineGroup1):
		return 1, true
	case key.Matches(keyMsg, m.Keys.AssignLineGroup2):
		return 2, true
	case key.Matches(keyMsg, m.Keys.AssignLineGroup3):
		return 3, true
	case key.Matches(keyMsg, m.Keys.AssignLineGroup4):
		return 4, true
	case key.Matches(keyMsg, m.Keys.AssignLineGroup5):
		return 5, true
	case key.Matches(keyMsg, m.Keys.AssignLineGroup6):
		return 6, true
	case key.Matches(keyMsg, m.Keys.AssignLineGroup7):
		return 7, true
	case key.Matches(keyMsg, m.Keys.AssignLineGroup8):
		return 8, true
	case key.Matches(keyMsg, m.Keys.UnassignLine):
		return 0, true
	default:
		return 0, false
	}
}

// blockGroupIDFromKeyMsg extracts a group ID from a key message if it matches a block assignment key (Alt+1-8, Alt+0)
func (m BatchAssignmentModel) blockGroupIDFromKeyMsg(msg tea.Msg) (groupID int, matched bool) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return 0, false
	}

	switch {
	case key.Matches(keyMsg, m.Keys.AssignBlockGroup1):
		return 1, true
	case key.Matches(keyMsg, m.Keys.AssignBlockGroup2):
		return 2, true
	case key.Matches(keyMsg, m.Keys.AssignBlockGroup3):
		return 3, true
	case key.Matches(keyMsg, m.Keys.AssignBlockGroup4):
		return 4, true
	case key.Matches(keyMsg, m.Keys.AssignBlockGroup5):
		return 5, true
	case key.Matches(keyMsg, m.Keys.AssignBlockGroup6):
		return 6, true
	case key.Matches(keyMsg, m.Keys.AssignBlockGroup7):
		return 7, true
	case key.Matches(keyMsg, m.Keys.AssignBlockGroup8):
		return 8, true
	case key.Matches(keyMsg, m.Keys.UnassignBlock):
		return 0, true
	default:
		return 0, false
	}
}

// getCommitFiles returns the list of files from the active batch's FileAssignments
func (m BatchAssignmentModel) getCommitFiles() (files []dt.RelFilepath) {
	batch := m.review.ActiveBatch()
	if batch == nil {
		return []dt.RelFilepath{}
	}

	files = make([]dt.RelFilepath, 0, len(batch.FileAssignments))
	for _, assignment := range batch.FileAssignments {
		files = append(files, assignment.FilePath)
	}

	return files
}

// unionFileLists returns the union of two file lists with no duplicates.
func unionFileLists(a, b []dt.RelFilepath) (result []dt.RelFilepath) {
	seen := make(map[dt.RelFilepath]bool, len(a)+len(b))
	for _, f := range a {
		if !seen[f] {
			seen[f] = true
			result = append(result, f)
		}
	}
	for _, f := range b {
		if !seen[f] {
			seen[f] = true
			result = append(result, f)
		}
	}
	return result
}

// loadDiffData loads diff data for all commit files
func (m BatchAssignmentModel) loadDiffData(files []dt.RelFilepath) (err error) {
	var batch *gompkg.CommitBatch
	var savedAssignments map[dt.RelFilepath]*gompkg.FileBlockAssignment
	var file dt.RelFilepath
	var blockInfo *gompkg.FileBlockInfo

	batch = m.review.ActiveBatch()
	if batch == nil {
		goto end
	}

	// Build map of saved assignments from batch's flat FileAssignments
	savedAssignments = make(map[dt.RelFilepath]*gompkg.FileBlockAssignment)
	for _, assignment := range batch.FileAssignments {
		savedAssignments[assignment.FilePath] = assignment
	}

	// Load block info for each file
	for _, file = range files {
		blockInfo, err = gompkg.LoadFileBlockInfo(m.context, m.repo, file, savedAssignments[file])
		if err != nil {
			m.Logger.Error("Failed to load block info", "file", file, "error", err)
			err = NewErr(ErrLoadingBlockInfo, "file", file, err)
			goto end
		}
		m.fileBlocks[file] = blockInfo

		// Ensure every runtime block has an explicit BlockAssignment entry.
		// Without this, blocks lacking stored assignments are implicitly treated
		// as group 0 by GetGroupIDsForFile, causing files to persist under
		// "Not Assigned" even after the user assigns all visible lines.
		batch.EnsureBlockAssignments(file, blockInfo.Blocks)
	}

end:
	return err
}

// updateGutterFromBlocks updates the gutter display based on change block assignments.
// This uses the row's BlockIndex and LineOffset to look up per-line group assignments,
// ensuring proper alignment between gutter indicators and UI rows.
func (m BatchAssignmentModel) updateGutterFromBlocks(blockInfo *gompkg.FileBlockInfo) BatchAssignmentModel {
	var rowCount int
	var gutterChars []rune
	var gutterColors []color.Color
	var row teadiffview.SplitPaneRow
	var block *gompkg.ChangeBlockInfo
	var rowIdx int
	var groupID int
	var batch *gompkg.CommitBatch

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	// Get total rows in split pane
	rowCount = m.splitPane.RowCount()

	// Initialize gutter arrays
	gutterChars = make([]rune, rowCount)
	gutterColors = make([]color.Color, rowCount)

	for rowIdx = range gutterChars {
		gutterChars[rowIdx] = ' '
	}

	// Mark rows based on per-line block assignments from CommitBatch
	// Each row has a BlockIndex (1-based) indicating which ChangeBlock it belongs to
	// BlockIndex 0 means unchanged line (no assignment)
	// LineOffset indicates which line within the block (for per-line assignments)
	for rowIdx, row = range m.splitPane.Rows() {
		if row.BlockIndex == 0 {
			continue // Unchanged line, no gutter indicator
		}

		// Look up the block info for this row's block
		block = blockInfo.GetBlockByIndex(row.BlockIndex)
		if block == nil {
			continue
		}

		// Get the group ID for this specific line from CommitBatch
		groupID = batch.GetLineGroupID(m.selectedFile, block.Checksum, row.LineOffset)
		if groupID == 0 {
			continue // Unassigned line
		}

		// Mark this row with the group indicator
		gutterChars[rowIdx] = rune('0' + groupID)
		gutterColors[rowIdx] = teadiffview.CommitGroupColors[(groupID-1)%len(teadiffview.CommitGroupColors)]
	}

	m.splitPane = m.splitPane.SetGutter(gutterChars, gutterColors)

	return m
}

// updateFileUI refreshes UI state for a single file after assignment changes.
// Ensures file node is in the correct tree group, updates divergence indicators,
// and refreshes gutter display if the file is currently selected.
func (m BatchAssignmentModel) updateFileUI(filePath dt.RelFilepath) BatchAssignmentModel {
	// Update UI: ensure file node is in the correct tree group
	m.treePane = m.treePane.EnsureFileInTree(filePath)

	// Update divergence indicators
	m.treePane = m.treePane.UpdateDivergenceIndicators()

	if filePath == m.selectedFile {
		blockInfo := m.fileBlocks[filePath]
		if blockInfo != nil {
			m = m.updateGutterFromBlocks(blockInfo)
		}
	}

	return m
}

// updateAllFileUI refreshes UI state for all files after bulk assignment changes.
func (m BatchAssignmentModel) updateAllFileUI() BatchAssignmentModel {
	for filePath := range m.fileBlocks {
		m.treePane = m.treePane.EnsureFileInTree(filePath)
	}
	m.treePane = m.treePane.UpdateDivergenceIndicators()

	blockInfo := m.fileBlocks[m.selectedFile]
	if blockInfo != nil {
		m = m.updateGutterFromBlocks(blockInfo)
	}

	return m
}

// requestSaveCmd returns a command to request a debounced save.
// Captures tree UI state before saving so expanded/collapsed state persists.
func (m BatchAssignmentModel) requestSaveCmd() tea.Cmd {
	// Capture tree state before saving
	m.review.TreeUIState = m.treePane.CaptureTreeState()

	return func() tea.Msg {
		return requestDebouncedSaveMsg{
			repoRoot:   m.repo.Root,
			modRelPath: m.modulePath,
		}
	}
}

// requestImmediateSaveCmd returns a command to save immediately (no debounce).
// Use this for critical actions like accepting AI recommendations where the user
// may exit immediately after. Captures tree UI state before saving.
func (m BatchAssignmentModel) requestImmediateSaveCmd() tea.Cmd {
	// Capture tree state before saving
	m.review.TreeUIState = m.treePane.CaptureTreeState()

	return func() tea.Msg {
		return saveCommitPlanMsg{
			repoRoot:   m.repo.Root,
			modRelPath: m.modulePath,
			showAlert:  false,
		}
	}
}

// treeBorderColor returns the border color for the tree pane based on focus
func (m BatchAssignmentModel) treeBorderColor() color.Color {
	if m.focusedPane == FocusTree {
		return m.palette.System.FocusBorder
	}
	return m.palette.System.Border
}

// currentPaneBorderColor returns the border color for the current pane based on focus
func (m BatchAssignmentModel) currentPaneBorderColor() color.Color {
	if m.focusedPane == FocusCode {
		return m.palette.System.FocusBorder
	}
	return m.palette.System.Border
}

// requestGrouping creates a tea.Cmd that requests AI grouping suggestions
func (m BatchAssignmentModel) requestGrouping(contextPrompt string) tea.Cmd {
	return func() tea.Msg {
		var req gompkg.GroupingRequest
		var args askai.ClaudeCLIProviderArgs
		var provider *askai.ClaudeCLIProvider
		var ctx context.Context
		var cancel context.CancelFunc
		var timeout time.Duration
		var batch *gompkg.CommitBatch
		var err error

		// Build request from current file blocks
		req = gompkg.BuildGroupingRequest(m.fileBlocks, contextPrompt)

		// Create provider with defaults
		args = askai.DefaultClaudeCLIProviderArgs()
		provider = askai.NewClaudeCLIProvider(args)

		// Use provider's configured timeout (default 60s, but may be increased)
		// Multiply by 3 for safety margin - AI requests can be slow with large diffs
		timeout = time.Duration(provider.TimeoutSeconds) * time.Second * 3
		ctx, cancel = context.WithTimeout(m.context, timeout)
		defer cancel()

		// Make AI request
		batch, err = gompkg.RequestGrouping(ctx, provider, req)
		if err != nil {
			return groupingErrorMsg{err: err}
		}

		return groupingCompleteMsg{batch: batch}
	}
}

// openBatchSelector opens the batch selector modal with current batches
func (m BatchAssignmentModel) openBatchSelector() BatchAssignmentModel {
	var items []BatchListItem
	var batch *gompkg.CommitBatch

	items = make([]BatchListItem, 0, len(m.review.Batches))
	for _, batch = range m.review.Batches {
		if batch.Archived {
			continue
		}
		items = append(items, BatchListItem{
			batch:    batch,
			isActive: batch.ID == m.review.ActiveBatchID,
		})
	}

	m.batchSelector = m.batchSelector.SetItems(items)
	m.batchSelector = m.batchSelector.Open()

	return m
}

// refreshBatchListItems updates the modal's items to reflect current active state
func (m BatchAssignmentModel) refreshBatchListItems() BatchAssignmentModel {
	var items []BatchListItem
	var batch *gompkg.CommitBatch

	items = make([]BatchListItem, 0, len(m.review.Batches))
	for _, batch = range m.review.Batches {
		if batch.Archived {
			continue
		}
		items = append(items, BatchListItem{
			batch:    batch,
			isActive: batch.ID == m.review.ActiveBatchID,
		})
	}

	m.batchSelector = m.batchSelector.SetItems(items)

	return m
}

// handleBatchSelectorUpdate delegates messages to the batch selector modal
func (m BatchAssignmentModel) handleBatchSelectorUpdate(msg tea.Msg) (BatchAssignmentModel, tea.Cmd) {
	var cmd tea.Cmd

	m.batchSelector, cmd = m.batchSelector.Update(msg)

	return m, cmd
}

// switchToBatch switches to a different batch by ID.
// Syncs current state before switching and reloads fileBlocks from the new batch.
func (m BatchAssignmentModel) switchToBatch(batchID int) (BatchAssignmentModel, tea.Cmd) {
	var files []dt.RelFilepath
	var blockInfo *gompkg.FileBlockInfo
	var exists bool
	var err error
	var sameBatch bool

	// Check if we're switching to the same batch
	sameBatch = (batchID == m.review.ActiveBatchID)

	// 1. Set new active batch ID (data is already in CommitBatch — no sync needed)
	m.review.ActiveBatchID = batchID

	// 3. Reload fileBlocks from new batch's assignments
	files = m.getCommitFiles()
	err = m.loadDiffData(files)
	if err != nil {
		m.Logger.Error("Failed to load diff data after switching batch", "error", err)
	}

	// 4. Refresh gutter display for the currently selected file
	blockInfo, exists = m.fileBlocks[m.selectedFile]
	if exists {
		m = m.updateGutterFromBlocks(blockInfo)
	}

	// 5. Only rebuild tree if switching to a DIFFERENT batch
	if !sameBatch {
		m.treePane = m.treePane.RebuildTree()
		// Recalculate layout to restore tree width
		m = m.recalculateLayout()
	}

	// DEBUG: Log tree state after switch
	treeViewContent := m.treePane.View().Content
	treeFiles := len(files)
	m.Logger.Info("Switched to batch",
		"batch_id", batchID,
		"same", sameBatch,
		"fileCount", treeFiles,
		"treeViewEmpty", treeViewContent == "",
		"treeViewLen", len(treeViewContent),
	)

	// 6. Trigger save
	return m, m.requestSaveCmd()
}

// createNewBatch creates a new batch with files copied from the current one.
// Files are copied but assignments are cleared (all blocks unassigned).
func (m BatchAssignmentModel) createNewBatch() (BatchAssignmentModel, tea.Cmd) {
	var newBatch *gompkg.CommitBatch
	var currentBatch *gompkg.CommitBatch
	var newID int

	// Generate new ID
	newID = m.review.NextBatchID()

	// Get files from current batch to copy
	currentBatch = m.review.ActiveBatch()

	// Create new batch
	newBatch = &gompkg.CommitBatch{
		ID:        newID,
		Source:    gompkg.UserSource,
		Label:     fmt.Sprintf("Commit Batch #%d", newID),
		Groups:    make([]*gompkg.CommitGroup, 0),
		CreatedAt: time.Now(),
	}

	// Copy file paths (but not block assignments) to batch-level FileAssignments
	if currentBatch != nil {
		newBatch.FileAssignments = make([]*gompkg.FileAssignment, 0, len(currentBatch.FileAssignments))
		for _, assignment := range currentBatch.FileAssignments {
			newBatch.FileAssignments = append(newBatch.FileAssignments, &gompkg.FileAssignment{
				FilePath: assignment.FilePath,
				Checksum: "",
				Blocks:   make([]*gompkg.BlockAssignment, 0),
			})
		}

		// Create a default group
		newBatch.Groups = append(newBatch.Groups, &gompkg.CommitGroup{
			ID:         1,
			Name:       "Unassigned",
			Candidates: gompkg.NewMessageCandidateSet(),
		})
	}

	// Add to review
	m.review.Batches = append(m.review.Batches, newBatch)

	// Switch to the new batch
	m, cmd := m.switchToBatch(newID)

	// Update selector modal to show new item and position cursor on it
	m = m.openBatchSelector()
	m.batchSelector = m.batchSelector.SetCursorToLast()

	m.Logger.Info("Created new batch", "batch_id", newID)

	return m, cmd
}

// updateBatchLabel updates the label of a batch.
func (m BatchAssignmentModel) updateBatchLabel(batchID int, newLabel string) BatchAssignmentModel {
	batch := m.review.GetBatchByID(batchID)
	if batch == nil {
		m.Logger.Warn("Batch not found for label update", "batch_id", batchID)
		return m
	}

	batch.Label = newLabel
	m = m.refreshBatchListItems()
	m.Logger.Info("Updated batch label", "batch_id", batchID, "new_label", newLabel)

	return m
}

// deleteBatch removes a batch by ID after archiving it.
// Cannot delete the active batch or if there's only one batch.
func (m BatchAssignmentModel) deleteBatch(batchID int) (BatchAssignmentModel, tea.Cmd) {
	var batch *gompkg.CommitBatch
	var err error

	// 1. Cannot delete active batch - show feedback
	if batchID == m.review.ActiveBatchID {
		m.Logger.Warn("Cannot delete active batch", "batch_id", batchID)
		m.batchSelector = m.batchSelector.SetStatus("Cannot delete the [ACTIVE] selection")
		return m, nil
	}

	// 2. Cannot delete if only one batch remains - show feedback
	if len(m.review.Batches) == 1 {
		m.Logger.Warn("Cannot delete last batch", "batch_id", batchID)
		m.batchSelector = m.batchSelector.SetStatus("Cannot delete the last batch")
		return m, nil
	}

	// 3. Get the batch to archive
	batch = m.review.GetBatchByID(batchID)
	if batch == nil {
		m.Logger.Warn("Batch not found", "batch_id", batchID)
		return m, nil
	}

	// 4. Archive before removing
	err = gompkg.ArchiveBatch(m.repo.Root, batch, "", "", "deleted")
	if err != nil {
		m.Logger.Error("Failed to archive batch", "batch_id", batchID, "error", err)
		// Continue with deletion even if archiving failed
	}

	// 5. Remove from batches slice
	m.review.RemoveBatch(batchID)

	// 6. Update the selector modal with new items
	m = m.openBatchSelector()

	m.Logger.Info("Deleted batch", "batch_id", batchID)

	// 7. Trigger save
	return m, m.requestSaveCmd()
}

// =============================================================================
// AI Recommendation Methods
// =============================================================================

// requestRecommendation creates a tea.Cmd that requests AI commit recommendations
func (m BatchAssignmentModel) requestRecommendation() tea.Cmd {
	return func() tea.Msg {
		var ctx context.Context
		var cancel context.CancelFunc
		var args askai.ClaudeCLIProviderArgs
		var provider *askai.ClaudeCLIProvider
		var timeout time.Duration
		var rec *gompkg.CommitRecommendation
		var err error

		// Create provider with defaults
		args = askai.DefaultClaudeCLIProviderArgs()
		provider = askai.NewClaudeCLIProvider(args)

		// Use provider's configured timeout (default 60s, but may be increased)
		// Multiply by 3 for safety margin - AI requests can be slow with large diffs
		timeout = time.Duration(provider.TimeoutSeconds) * time.Second * 3
		ctx, cancel = context.WithTimeout(m.context, timeout)
		defer cancel()

		// Make AI request
		rec, err = gompkg.RequestCommitRecommendation(ctx, provider, m.fileBlocks)
		if err != nil {
			return recommendationErrorMsg{err: err}
		}

		return recommendationCompleteMsg{recommendation: rec}
	}
}

// getLatestRecommendationBatch returns the most recent batch with RecommendationMeta, or nil if none.
// This is used when the active batch doesn't have recommendations but other batches do.
func (m BatchAssignmentModel) getLatestRecommendationBatch() *gompkg.CommitBatch {
	var latest *gompkg.CommitBatch

	for _, batch := range m.review.Batches {
		if batch.RecommendationMeta == nil {
			continue
		}
		if latest == nil || batch.CreatedAt.After(latest.CreatedAt) {
			latest = batch
		}
	}

	return latest
}

// showBatchRecommendationModal opens the recommendation modal using data from a persisted batch.
// This is used when the user presses 'r' and the active batch already has RecommendationMeta.
func (m BatchAssignmentModel) showBatchRecommendationModal(batch *gompkg.CommitBatch) BatchAssignmentModel {
	var groups []RecommendedGroup
	var meta *gompkg.RecommendationMeta

	if batch == nil || batch.RecommendationMeta == nil {
		return m
	}

	meta = batch.RecommendationMeta

	// Build groups from the batch's commit groups
	groups = make([]RecommendedGroup, len(batch.Groups))
	for i, g := range batch.Groups {
		groups[i] = RecommendedGroup{
			Name:      g.Name,
			FileCount: len(batch.FilePathsForGroup(g.ID)),
		}
	}

	// Create recommendation data from persisted meta
	data := &RecommendationData{
		IsOneCommit: meta.IsOneCommit,
		Groups:      groups,
		TotalFiles:  meta.TotalFiles,
		TotalLines:  meta.TotalLines,
	}

	// Update and open the modal
	// Show regenerate button since this is a persisted recommendation
	m.recommendationModal = m.recommendationModal.SetData(data)
	m.recommendationModal = m.recommendationModal.SetHasExistingAssignments(m.hasAnyAssignments())
	m.recommendationModal = m.recommendationModal.SetShowRegenerate(true)
	m.recommendationModal = m.recommendationModal.SetSize(m.terminalWidth, m.terminalHeight)
	m.recommendationModal = m.recommendationModal.Open()

	// Set lastRecommendationBatchID so accept/reject handlers know which batch to use
	m.lastRecommendationBatchID = batch.ID

	return m
}

// showRecommendationModal opens the recommendation modal with the AI recommendation
// showRecommendationModal opens the recommendation modal with the given recommendation
func (m BatchAssignmentModel) showRecommendationModal(rec *gompkg.CommitRecommendation) BatchAssignmentModel {
	var groups []RecommendedGroup
	var i int
	var g gompkg.RecommendedGroup

	// Convert gompkg types to gomtui types
	groups = make([]RecommendedGroup, len(rec.Groups))
	for i, g = range rec.Groups {
		groups[i] = RecommendedGroup{
			Name:      g.Name,
			FileCount: g.FileCount,
		}
	}

	// Create recommendation data
	data := &RecommendationData{
		IsOneCommit: rec.IsOneCommit,
		Groups:      groups,
		TotalFiles:  rec.TotalFiles,
		TotalLines:  rec.TotalLines,
	}

	// Update and open the modal
	// Show regenerate button if we already have a cached recommendation
	m.recommendationModal = m.recommendationModal.SetData(data)
	m.recommendationModal = m.recommendationModal.SetHasExistingAssignments(m.hasAnyAssignments())
	m.recommendationModal = m.recommendationModal.SetShowRegenerate(m.lastRecommendation != nil)
	m.recommendationModal = m.recommendationModal.SetSize(m.terminalWidth, m.terminalHeight)
	m.recommendationModal = m.recommendationModal.Open()

	return m
}

// handleRecommendationModalUpdate delegates messages to the recommendation modal
func (m BatchAssignmentModel) handleRecommendationModalUpdate(msg tea.Msg) (BatchAssignmentModel, tea.Cmd) {
	var cmd tea.Cmd

	m.recommendationModal, cmd = m.recommendationModal.Update(msg)

	return m, cmd
}

// handleRecommendationAccepted processes the accepted AI recommendation.
// Switches to the AI-generated batch, applies the file→group mapping,
// and auto-switches to commit-first view for workflow progression.
func (m BatchAssignmentModel) handleRecommendationAccepted(saveFirst bool) (BatchAssignmentModel, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	// If user wants to save current assignments first, create a copy of current batch
	if saveFirst {
		m = m.saveCurrentBatchAsNew()
	}

	// Switch to the AI-generated batch
	if m.lastRecommendationBatchID > 0 {
		m, cmd = m.switchToBatch(m.lastRecommendationBatchID)
		cmds = appendCmd(cmds, cmd)
		m.Logger.Info("Switched to AI recommendation batch", "batch_id", m.lastRecommendationBatchID)
	}

	// Apply the file→group mapping from the recommendation to fileBlocks
	// The batch was created with file assignments but empty block assignments,
	// so we need to populate the actual block-level assignments now
	if m.lastRecommendation != nil {
		m = m.applyRecommendationToFileBlocks(m.lastRecommendation)
	}

	// Clear the cached recommendation (user has acted on it)
	m.lastRecommendation = nil
	m.lastRecommendationBatchID = 0

	// Trigger IMMEDIATE save to persist the assignments.
	// Critical: Use immediate save, not debounced, because user may exit quickly
	// after accepting a recommendation and debounce would not complete in time.
	cmd = m.requestImmediateSaveCmd()
	cmds = appendCmd(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// handleRecommendationRejected processes the rejected AI recommendation.
// The AI batch remains in the list (user can switch to it later or delete it).
// User stays on their current batch.
func (m BatchAssignmentModel) handleRecommendationRejected(wasMultiple bool) (BatchAssignmentModel, tea.Cmd) {
	// Clear the cached recommendation (user has acted on it)
	// The batch remains in review.Batches - user can access it via batch switcher
	m.lastRecommendation = nil
	m.lastRecommendationBatchID = 0

	m.Logger.Info("Recommendation rejected, batch kept in list for later access")

	return m, nil
}

// handleRecommendationRegenerate handles user request to regenerate the recommendation.
// The current AI batch stays in the list (user paid for it, might want it later).
// Generates a new recommendation which will create another batch.
func (m BatchAssignmentModel) handleRecommendationRegenerate() (BatchAssignmentModel, tea.Cmd) {
	var cmd tea.Cmd

	// Log that we're keeping the old batch
	if m.lastRecommendationBatchID > 0 {
		m.Logger.Info("Regenerating - keeping previous recommendation batch",
			"previous_batch_id", m.lastRecommendationBatchID,
		)
	}

	// Clear the current cached recommendation (batch stays in review.Batches)
	m.lastRecommendation = nil
	m.lastRecommendationBatchID = 0

	// Start new request
	m.recommendationInProgress = true

	// Show "Generating..." dialog
	m.recommendationModal = m.recommendationModal.PreparingOpen()
	m.recommendationModal = m.recommendationModal.SetSize(m.terminalWidth, m.terminalHeight)

	// Dispatch the request
	cmd = m.requestRecommendation()

	return m, cmd
}

// hasAnyAssignments returns true if any blocks have been assigned to a group
func (m BatchAssignmentModel) hasAnyAssignments() bool {
	var batch *gompkg.CommitBatch

	batch = m.review.ActiveBatch()
	if batch == nil {
		return false
	}

	for path, blockInfo := range m.fileBlocks {
		for _, block := range blockInfo.Blocks {
			if batch.IsBlockAssigned(path, block.Checksum) {
				return true
			}
		}
	}

	return false
}

// saveCurrentBatchAsNew saves the current assignments as a new batch
func (m BatchAssignmentModel) saveCurrentBatchAsNew() BatchAssignmentModel {
	var currentBatch *gompkg.CommitBatch
	var newBatch *gompkg.CommitBatch
	var newID int

	currentBatch = m.review.ActiveBatch()
	if currentBatch == nil {
		return m
	}

	// Generate new batch ID
	newID = m.review.NextBatchID()

	// Deep copy the current batch with a new ID
	newBatch = &gompkg.CommitBatch{
		ID:              newID,
		Source:          gompkg.UserSource,
		ContextPrompt:   currentBatch.ContextPrompt,
		Label:           fmt.Sprintf("Saved Batch #%d", newID),
		Groups:          m.deepCopyGroups(currentBatch.Groups),
		FileAssignments: deepCopyFileAssignments(currentBatch.FileAssignments),
		CreatedAt:       time.Now(),
	}

	// Add new batch to review (don't switch to it)
	m.review.Batches = append(m.review.Batches, newBatch)

	m.Logger.Info("Saved current batch as new", "new_batch_id", newID)

	return m
}

// applyRecommendationToFileBlocks applies the file→group mapping from a recommendation
// to the current fileBlocks. This assigns all blocks in each file to the recommended group.
func (m BatchAssignmentModel) applyRecommendationToFileBlocks(rec *gompkg.CommitRecommendation) BatchAssignmentModel {
	var batch *gompkg.CommitBatch

	if rec == nil {
		return m
	}

	// Mutate CommitPlan (single source of truth)
	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}
	batch.ApplyRecommendation(rec, m.fileBlocks)

	// Rebuild tree to reflect new assignments
	m.treePane = m.treePane.RebuildTree()

	m.Logger.Info("Applied recommendation via CommitBatch",
		"files_mapped", len(rec.FileBlocks),
	)

	return m
}

// =============================================================================
// Forking Methods
// =============================================================================

// forkBatchIfNeeded creates a fork of the active batch if it's a recommendation
// that hasn't been forked yet. Returns true if a fork was created.
// This preserves the original AI recommendation while allowing edits.
func (m BatchAssignmentModel) forkBatchIfNeeded() (BatchAssignmentModel, bool) {
	var activeBatch *gompkg.CommitBatch
	var forkedBatch *gompkg.CommitBatch
	var newID int

	activeBatch = m.review.ActiveBatch()
	if activeBatch == nil {
		return m, false
	}

	// Only fork if:
	// 1. Batch is from a recommendation (has RecommendationMeta)
	// 2. Batch has NOT already been forked (ParentBatchID == 0)
	if !activeBatch.IsFromRecommendation() || activeBatch.IsForked() {
		return m, false
	}

	// Create a fork of the current batch
	newID = m.review.NextBatchID()

	forkedBatch = &gompkg.CommitBatch{
		ID:                 newID,
		Source:             gompkg.UserSource, // User now owns this batch
		ContextPrompt:      activeBatch.ContextPrompt,
		Label:              "Edited: " + activeBatch.Label,
		Groups:             m.deepCopyGroups(activeBatch.Groups),
		CreatedAt:          time.Now(),
		RecommendationMeta: activeBatch.RecommendationMeta, // Preserve recommendation data
		ParentBatchID:      activeBatch.ID,                 // Link to original
		ForkedAt:           time.Now(),
	}

	// Add forked batch to review
	m.review.Batches = append(m.review.Batches, forkedBatch)

	// Switch to the forked batch
	m.review.ActiveBatchID = newID

	m.Logger.Info("Forked recommendation batch",
		"original_batch_id", activeBatch.ID,
		"forked_batch_id", newID,
	)

	return m, true
}

// deepCopyGroups creates a deep copy of commit groups
func (m BatchAssignmentModel) deepCopyGroups(groups []*gompkg.CommitGroup) []*gompkg.CommitGroup {
	var copied []*gompkg.CommitGroup
	var group *gompkg.CommitGroup
	var i int

	copied = make([]*gompkg.CommitGroup, len(groups))
	for i, group = range groups {
		copied[i] = &gompkg.CommitGroup{
			ID:         group.ID,
			Name:       group.Name,
			Candidates: group.Candidates.Clone(),
		}
	}

	return copied
}

// deepCopyFileAssignments creates a deep copy of file assignments
func deepCopyFileAssignments(assignments []*gompkg.FileAssignment) []*gompkg.FileAssignment {
	copied := make([]*gompkg.FileAssignment, len(assignments))
	for i, assignment := range assignments {
		newAssignment := &gompkg.FileAssignment{
			FilePath: assignment.FilePath,
			Checksum: assignment.Checksum,
			Blocks:   make([]*gompkg.BlockAssignment, len(assignment.Blocks)),
		}
		for k, block := range assignment.Blocks {
			ba := &gompkg.BlockAssignment{
				Index:    block.Index,
				Type:     block.Type,
				Checksum: block.Checksum,
				GroupID:  block.GroupID,
			}
			if block.LineGroupIDs != nil {
				ba.LineGroupIDs = make([]int, len(block.LineGroupIDs))
				copy(ba.LineGroupIDs, block.LineGroupIDs)
			}
			newAssignment.Blocks[k] = ba
		}
		copied[i] = newAssignment
	}
	return copied
}

// =============================================================================
// Context Pane Methods
// =============================================================================

// loadCommitGroupContext loads context data for a commit group node
func (m BatchAssignmentModel) loadCommitGroupContext(groupID int) BatchAssignmentModel {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup
	var fileChanges *gitutils.FileChanges
	var err error

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	// Find the group
	for _, g := range batch.Groups {
		if g.ID == groupID {
			group = g
			break
		}
	}

	if group == nil {
		m.Logger.Warn("Commit group not found", "group_id", groupID)
		return m
	}

	groupFiles := batch.FilePathsForGroup(groupID)
	ctx := &CommitGroupContext{
		GroupID:   groupID,
		GroupName: group.Name,
		Files:     make([]FileChangeSummary, 0, len(groupFiles)),
	}

	// Build file summaries
	for _, filePath := range groupFiles {
		fileChanges, err = m.repo.GetFileChanges(m.context, filePath)
		if err != nil {
			m.Logger.Warn("Failed to get file changes", "path", filePath, "error", err)
			continue
		}

		summary := BuildFileSummary(fileChanges)

		// Populate divergent groups from CommitBatch
		allGroupIDs := batch.GetAllGroupIDsForFile(filePath)
		var divergentGroupIDs []int
		for _, gid := range allGroupIDs {
			if gid != groupID {
				divergentGroupIDs = append(divergentGroupIDs, gid)
			}
		}
		if len(divergentGroupIDs) > 0 {
			summary.DivergentGroups = make(map[int]int)
			// Count lines assigned to each divergent group
			if blockInfo, ok := m.fileBlocks[filePath]; ok {
				for _, block := range blockInfo.Blocks {
					ba := batch.FindBlockAssignment(filePath, block.Checksum)
					if ba == nil {
						continue
					}
					if ba.LineGroupIDs != nil {
						for _, lineGID := range ba.LineGroupIDs {
							if lineGID != 0 && lineGID != groupID {
								summary.DivergentGroups[lineGID]++
							}
						}
					} else if ba.GroupID != 0 && ba.GroupID != groupID {
						summary.DivergentGroups[ba.GroupID] += block.LineCount()
					}
				}
			}
		}

		ctx.Files = append(ctx.Files, summary)
		ctx.TotalAdded += summary.AddedLines
		ctx.TotalDeleted += summary.DeletedLines
	}

	m.contextPane = m.contextPane.SetCommitGroupContext(ctx)
	return m
}

// loadDirectoryContext loads context data for a directory node.
// groupID filters to files assigned to that commit group (0 = all files).
func (m BatchAssignmentModel) loadDirectoryContext(dirPath dt.RelFilepath, groupID int) BatchAssignmentModel {
	var batch *gompkg.CommitBatch
	var filesUnderDir []dt.RelFilepath
	var fileChanges *gitutils.FileChanges
	var err error

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	// Get files under this directory, filtered by group if specified
	filesUnderDir = m.getFilesUnderDirectory(batch, dirPath, groupID)

	ctx := &DirectoryContext{
		DirPath:    dirPath,
		Files:      make([]FileCondensedDiff, 0, len(filesUnderDir)),
		TotalFiles: len(filesUnderDir),
	}

	// Build condensed diffs for each file
	for _, filePath := range filesUnderDir {
		fileChanges, err = m.repo.GetFileChanges(m.context, filePath)
		if err != nil {
			m.Logger.Warn("Failed to get file changes", "path", filePath, "error", err)
			continue
		}

		condensed := BuildCondensedDiff(fileChanges)
		ctx.Files = append(ctx.Files, condensed)
		ctx.TotalBlocks += len(condensed.Blocks)
	}

	m.contextPane = m.contextPane.SetDirectoryContext(ctx)
	return m
}

// loadUnassignedContext loads context data for the "Not Assigned" node
func (m BatchAssignmentModel) loadUnassignedContext() BatchAssignmentModel {
	var batch *gompkg.CommitBatch
	var unassignedFiles []dt.RelFilepath
	var fileChanges *gitutils.FileChanges
	var err error

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	// Get unassigned files from tree model
	unassignedFiles = m.treePane.getUnassignedFiles(batch)

	ctx := &UnassignedContext{
		FileCount: len(unassignedFiles),
		Files:     make([]FileChangeSummary, 0, len(unassignedFiles)),
	}

	// Build file summaries
	for _, filePath := range unassignedFiles {
		fileChanges, err = m.repo.GetFileChanges(m.context, filePath)
		if err != nil {
			m.Logger.Warn("Failed to get file changes", "path", filePath, "error", err)
			continue
		}

		summary := BuildFileSummary(fileChanges)
		ctx.Files = append(ctx.Files, summary)
	}

	m.contextPane = m.contextPane.SetUnassignedContext(ctx)
	return m
}

// getFilesUnderDirectory returns files under the specified directory from the current batch.
// When groupID > 0, only files assigned to that commit group are returned.
// When groupID == 0, all files under the directory are returned.
func (m BatchAssignmentModel) getFilesUnderDirectory(batch *gompkg.CommitBatch, dirPath dt.RelFilepath, groupID int) []dt.RelFilepath {
	var files []dt.RelFilepath
	var dirPrefix string
	var candidates []dt.RelFilepath

	if batch == nil {
		return files
	}

	dirPrefix = string(dirPath)
	if dirPrefix != "" && dirPrefix != "." {
		dirPrefix = dirPrefix + "/"
	} else {
		dirPrefix = "" // Root directory, match all
	}

	// Get candidate files: filtered by group or all
	if groupID > 0 {
		candidates = batch.FilePathsForGroup(groupID)
	} else {
		candidates = make([]dt.RelFilepath, 0, len(batch.FileAssignments))
		for _, assignment := range batch.FileAssignments {
			candidates = append(candidates, assignment.FilePath)
		}
	}

	// Filter by directory prefix
	for _, filePath := range candidates {
		if dirPrefix == "" || strings.HasPrefix(string(filePath), dirPrefix) {
			files = append(files, filePath)
		}
	}

	return files
}

// renderContextPaneWithBorder renders the context pane with lipgloss border
func (m BatchAssignmentModel) renderContextPaneWithBorder() string {
	var content string
	var paneHeight int

	content = m.contextPane.View().Content
	paneHeight = m.calculatePaneHeight()

	// v2: Width() = total rendered width (borders + padding + content).
	// Determine border color based on focus state
	var borderColor color.Color = m.palette.System.Border
	if m.focusedPane == FocusCode && m.showContextPane {
		borderColor = m.palette.System.FocusBorder
	}

	style := lipgloss.NewStyle().
		Width(m.splitTotalWidth).
		Height(paneHeight).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(borderColor)

	return style.Render(content)
}

// =============================================================================
// Commit Message Editor Methods
// =============================================================================

// loadMessageEditor loads the message editor with data from the specified commit group
func (m BatchAssignmentModel) loadMessageEditor(groupID int) BatchAssignmentModel {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	// Find the group
	for _, g := range batch.Groups {
		if g.ID == groupID {
			group = g
			break
		}
	}

	if group == nil {
		m.Logger.Warn("Commit group not found for message editor", "group_id", groupID)
		return m
	}

	// Ensure candidates exist (migrates legacy Message field if needed)
	group.EnsureCandidates()

	// Set up the editor
	m.messageEditor = m.messageEditor.SetGroup(groupID, group.Name)
	m.messageEditor = m.messageEditor.SetCandidates(group.Candidates)

	// Update size based on current layout
	contextWidth := m.splitPane.LeftLineNumWidth() + m.splitContentWidth + 1 + m.splitPane.RightLineNumWidth() + m.splitContentWidth
	m.messageEditor = m.messageEditor.SetSize(contextWidth, m.calculatePaneInnerHeight())

	return m
}

// renderMessageEditorWithBorder renders the message editor with lipgloss border
func (m BatchAssignmentModel) renderMessageEditorWithBorder() string {
	var content string
	var paneHeight int

	content = m.messageEditor.View().Content
	paneHeight = m.calculatePaneHeight()

	// v2: Width() = total rendered width (borders + padding + content).
	// Determine border color based on focus and edit state
	var borderColor color.Color = m.palette.System.Border
	if m.focusedPane == FocusCode && m.showMessageEditor {
		borderColor = m.palette.System.FocusBorder
	}
	if m.messageEditor.IsEditing() {
		borderColor = m.palette.System.EditBg // Yellow border for edit mode
	}

	style := lipgloss.NewStyle().
		Width(m.splitTotalWidth).
		Height(paneHeight).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(borderColor)

	return style.Render(content)
}

// openMessageSelector opens the message selector modal for the current group
func (m BatchAssignmentModel) openMessageSelector() BatchAssignmentModel {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup

	batch = m.review.ActiveBatch()
	if batch == nil {
		goto end
	}

	// Find the group
	for _, g := range batch.Groups {
		if g.ID == m.selectedGroupID {
			group = g
			break
		}
	}

	if group == nil {
		m.Logger.Warn("Commit group not found for message selector", "group_id", m.selectedGroupID)
		goto end
	}

	// Ensure candidates exist
	group.EnsureCandidates()

	// Build list items and open
	m.messageSelector = m.messageSelector.SetSize(m.terminalWidth, m.terminalHeight)
	m.messageSelector = m.messageSelector.SetItems(buildMessageListItems(group.Candidates))
	m.messageSelector = m.messageSelector.Open()

end:
	return m
}

// handleMessageSelected handles selection of a message candidate
func (m BatchAssignmentModel) handleMessageSelected(groupID int, candidate *gompkg.MessageCandidate) BatchAssignmentModel {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	// Find the group
	for _, g := range batch.Groups {
		if g.ID == groupID {
			group = g
			break
		}
	}

	if group == nil || group.Candidates == nil {
		return m
	}

	// Set the selected candidate as active
	group.Candidates.SetActive(candidate.ID)

	// Refresh the message editor and selector items (updates [ACTIVE] badge)
	if m.selectedGroupID == groupID {
		m.messageEditor = m.messageEditor.SetCandidates(group.Candidates)
		m.messageSelector = m.messageSelector.SetItems(buildMessageListItems(group.Candidates))
	}

	m.Logger.Info("Message candidate selected", "group_id", groupID, "candidate_id", candidate.ID)
	return m
}

// handleMessageDelete handles deletion of a message candidate
func (m BatchAssignmentModel) handleMessageDelete(groupID int, candidateID string) BatchAssignmentModel {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	// Find the group
	for _, g := range batch.Groups {
		if g.ID == groupID {
			group = g
			break
		}
	}

	if group == nil || group.Candidates == nil {
		return m
	}

	// Delete the candidate
	group.Candidates.Delete(candidateID)

	// Refresh the message editor and update selector items
	if m.selectedGroupID == groupID {
		m.messageEditor = m.messageEditor.SetCandidates(group.Candidates)
		m.messageSelector = m.messageSelector.SetItems(buildMessageListItems(group.Candidates))
	}

	m.Logger.Info("Message candidate deleted", "group_id", groupID, "candidate_id", candidateID)
	return m
}

// handleNewMessage creates a new user message candidate and enters edit mode
func (m BatchAssignmentModel) handleNewMessage(groupID int) (BatchAssignmentModel, tea.Cmd) {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup
	var editCmd tea.Cmd

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m, nil
	}

	// Find the group
	for _, g := range batch.Groups {
		if g.ID == groupID {
			group = g
			break
		}
	}

	if group == nil {
		return m, nil
	}

	// Ensure candidates exist
	group.EnsureCandidates()

	// Create new empty user candidate
	newCandidate := gompkg.NewMessageCandidate("", "", gompkg.UserMessageSource)
	group.Candidates.Add(newCandidate)
	group.Candidates.SetActive(newCandidate.ID)

	// Refresh the message editor and enter edit mode
	if m.selectedGroupID == groupID {
		m.messageEditor = m.messageEditor.SetCandidates(group.Candidates)
		m.messageEditor, editCmd = m.messageEditor.enterEditMode()
	}

	m.Logger.Info("New message candidate created", "group_id", groupID, "candidate_id", newCandidate.ID)
	return m, editCmd
}

// syncMessageToBatch syncs the message editor's current message back to the batch
func (m BatchAssignmentModel) syncMessageToBatch(groupID int) BatchAssignmentModel {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	// Find the group
	for _, g := range batch.Groups {
		if g.ID == groupID {
			group = g
			break
		}
	}

	if group == nil {
		return m
	}

	// Get candidates from editor and update group
	candidates := m.messageEditor.Candidates()
	if candidates != nil {
		group.Candidates = candidates
	}

	return m
}

// =============================================================================
// Commit Message Generation
// =============================================================================

// handleGenerateMessage starts async AI commit message generation for a group.
// Shows loading state in the editor and dispatches the generation command.
func (m BatchAssignmentModel) handleGenerateMessage(groupID int) (BatchAssignmentModel, tea.Cmd) {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup

	// Prevent duplicate requests
	if m.messageGenerationInProgress {
		m.Logger.Info("Message generation already in progress, ignoring")
		return m, nil
	}

	// Find the group
	batch = m.review.ActiveBatch()
	if batch == nil {
		m.Logger.Warn("No active batch for message generation")
		return m, nil
	}

	for _, g := range batch.Groups {
		if g.ID == groupID {
			group = g
			break
		}
	}

	if group == nil {
		m.Logger.Warn("Group not found for message generation", "group_id", groupID)
		return m, nil
	}

	// Check that group has file assignments
	groupFiles := batch.FilePathsForGroup(groupID)
	if len(groupFiles) == 0 {
		m.Logger.Info("No files assigned to group, cannot generate message", "group_id", groupID)
		return m, nil
	}

	// Set generation state
	m.messageGenerationInProgress = true
	m.messageGeneratingGroupID = groupID

	// Show loading modal (replaces inline editor loading state)
	m.generatingModal = m.generatingModal.Open()

	m.Logger.Info("Starting message generation", "group_id", groupID, "file_count", len(groupFiles))

	// Dispatch async generation command
	return m, m.requestGenerateMessage(groupID, groupFiles)
}

// requestGenerateMessage creates a tea.Cmd that generates a commit message via AI.
func (m BatchAssignmentModel) requestGenerateMessage(groupID int, files []dt.RelFilepath) tea.Cmd {
	return func() tea.Msg {
		var ctx context.Context
		var cancel context.CancelFunc
		var args askai.ClaudeCLIProviderArgs
		var provider *askai.ClaudeCLIProvider
		var agent *askai.Agent
		var timeout time.Duration
		var diff string
		var result gompkg.CommitMessageResponse
		var candidate *gompkg.MessageCandidate
		var err error

		// Create provider with defaults
		args = askai.DefaultClaudeCLIProviderArgs()
		provider = askai.NewClaudeCLIProvider(args)

		// Use provider's configured timeout with safety margin
		timeout = time.Duration(provider.TimeoutSeconds) * time.Second * 2
		ctx, cancel = context.WithTimeout(m.context, timeout)
		defer cancel()

		// Get diff for the files in this group
		diff, err = m.repo.GetFilesDiffs(ctx, files)
		if err != nil {
			return generateMessageErrorMsg{groupID: groupID, err: err}
		}

		if diff == "" {
			return generateMessageErrorMsg{
				groupID: groupID,
				err:     gompkg.NewErr(gompkg.ErrCommitMsg, "message", "no diff for files"),
			}
		}

		// Create agent
		agent = askai.NewAgent(askai.AgentArgs{
			Provider:       provider,
			TimeoutSeconds: int(timeout.Seconds()),
		})

		// Generate message using existing GenerateCommitMessage
		result, err = gompkg.GenerateCommitMessage(ctx, agent, gompkg.CommitMessageRequest{
			ModuleDir:           dt.DirPath(m.repo.Root),
			Branch:              string(m.repo.Branch),
			StagedDiff:          diff,
			ConventionalCommits: true,
			MaxSubjectChars:     50,
		})
		if err != nil {
			return generateMessageErrorMsg{groupID: groupID, err: err}
		}

		// Create AI message candidate
		candidate = gompkg.NewAIMessageCandidate(result.Subject, result.Body, "claude")

		return generateMessageCompleteMsg{groupID: groupID, candidate: candidate}
	}
}

// handleMessageGenerationComplete adds the generated message as a candidate and updates the editor.
func (m BatchAssignmentModel) handleMessageGenerationComplete(groupID int, candidate *gompkg.MessageCandidate) BatchAssignmentModel {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup

	// Find the group
	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	for _, g := range batch.Groups {
		if g.ID == groupID {
			group = g
			break
		}
	}

	if group == nil {
		return m
	}

	// Ensure candidates set exists
	group.EnsureCandidates()

	// Add the AI-generated candidate and make it active
	group.Candidates.Add(candidate)
	group.Candidates.SetActive(candidate.ID)

	m.Logger.Info("Added AI message candidate",
		"group_id", groupID,
		"candidate_id", candidate.ID,
		"subject", candidate.Subject,
	)

	// Update the editor with new candidates
	m.messageEditor = m.messageEditor.SetCandidates(group.Candidates)

	return m
}

// showCommitConfirmation opens the commit confirmation dialog for a group
func (m BatchAssignmentModel) showCommitConfirmation(groupID int) (BatchAssignmentModel, tea.Cmd) {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup
	var message string
	var activeCandidate *gompkg.MessageCandidate

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m, nil
	}

	// Find the group
	for _, g := range batch.Groups {
		if g.ID == groupID {
			group = g
			break
		}
	}

	if group == nil {
		return m, nil
	}

	// Get active message candidate
	if group.Candidates != nil {
		activeCandidate = group.Candidates.Active()
	}
	if activeCandidate == nil {
		return m, nil
	}

	// Build confirmation message: title + truncated body + file count
	commitFileCount := len(batch.FilePathsForGroup(groupID))
	message = m.buildCommitConfirmMessage(activeCandidate, commitFileCount)

	// Update and open the confirmation modal
	m.commitConfirmModal = teamodal.NewChoiceModel(&teamodal.ChoiceModelArgs{
		ScreenWidth:  m.terminalWidth,
		ScreenHeight: m.terminalHeight,
		Title:        "Commit Changes",
		Message:      message,
		Options: []teamodal.ChoiceOption{
			{Label: "Commit", Hotkey: 'c', ID: "commit"},
			{Label: "Cancel", Hotkey: 0, ID: "cancel"},
		},
		DefaultIndex: 0, // Commit is default
	})
	m.commitConfirmModal, _ = m.commitConfirmModal.Open()

	m.commitFlowState = commitFlowConfirm
	m.commitGroupID = groupID

	m.Logger.Info("Showing commit confirmation",
		"group_id", groupID,
		"file_count", commitFileCount,
		"subject", activeCandidate.Subject,
	)

	return m, nil
}

// buildCommitConfirmMessage builds the confirmation dialog message
func (m BatchAssignmentModel) buildCommitConfirmMessage(candidate *gompkg.MessageCandidate, fileCount int) string {
	var lines []string

	// Subject
	lines = append(lines, candidate.Subject)
	lines = append(lines, "")

	// Body preview (first 3 lines + "N more lines" if longer)
	if candidate.Body != "" {
		bodyLines := strings.Split(candidate.Body, "\n")
		previewLines := 3
		if len(bodyLines) <= previewLines {
			lines = append(lines, bodyLines...)
		} else {
			lines = append(lines, bodyLines[:previewLines]...)
			remaining := len(bodyLines) - previewLines
			lines = append(lines, fmt.Sprintf("... and %d more lines", remaining))
		}
		lines = append(lines, "")
	}

	// File count
	fileWord := "file"
	if fileCount != 1 {
		fileWord = "files"
	}
	lines = append(lines, fmt.Sprintf("%d %s to commit", fileCount, fileWord))

	return strings.Join(lines, "\n")
}

// startCommitExecution closes confirmation and starts the commit
func (m BatchAssignmentModel) startCommitExecution(groupID int) (BatchAssignmentModel, tea.Cmd) {
	// Close confirmation modal
	m.commitConfirmModal, _ = m.commitConfirmModal.Close()

	// Open result modal in committing state
	m.commitResultModal = m.commitResultModal.Open()
	m.commitFlowState = commitFlowCommit

	m.Logger.Info("Starting commit execution", "group_id", groupID)

	// Return command to execute commit
	return m, m.executeCommit(groupID)
}

// fileStageInfo holds the pre-computed staging plan for a single file.
type fileStageInfo struct {
	path      string
	wholeFile bool                  // true = use git add; false = partial staging
	blockInfo *gompkg.FileBlockInfo // non-nil only for partial staging
}

// executeCommit creates a tea.Cmd that executes the git commit
func (m BatchAssignmentModel) executeCommit(groupID int) tea.Cmd {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup
	var repoRoot dt.DirPath
	var stageInfos []fileStageInfo
	var fullMessage string
	var subject string
	var action gompkg.StagingAction

	batch = m.review.ActiveBatch()
	if batch == nil {
		return nil
	}

	// Find the group
	for _, g := range batch.Groups {
		if g.ID == groupID {
			group = g
			break
		}
	}

	if group == nil {
		return nil
	}

	// Get repo root
	repoRoot = m.repo.Root

	// Pre-compute staging plan for each file with lines assigned to this group
	for _, assignment := range batch.FileAssignments {
		if !batch.FileHasGroupAssignment(assignment, groupID) {
			continue
		}
		blockInfo := m.fileBlocks[assignment.FilePath]
		if blockInfo == nil {
			// No block info means whole-file staging
			stageInfos = append(stageInfos, fileStageInfo{
				path:      string(assignment.FilePath),
				wholeFile: true,
			})
			continue
		}

		action = blockInfo.StagingActionForBatch(batch, groupID)
		switch action {
		case gompkg.StageSkip:
			continue
		case gompkg.StageWhole:
			stageInfos = append(stageInfos, fileStageInfo{
				path:      string(assignment.FilePath),
				wholeFile: true,
			})
		case gompkg.StagePartial:
			stageInfos = append(stageInfos, fileStageInfo{
				path:      string(assignment.FilePath),
				wholeFile: false,
				blockInfo: blockInfo,
			})
		}
	}

	// Get commit message
	if group.Candidates != nil {
		if active := group.Candidates.Active(); active != nil {
			fullMessage = active.FullMessage()
			subject = active.Subject
		}
	}

	if fullMessage == "" {
		return func() tea.Msg {
			return commitErrorMsg{
				groupID: groupID,
				err:     NewErr(ErrCommit, "no commit message"),
				output:  "No commit message available",
			}
		}
	}

	// Capture values for closure
	capturedGroupID := groupID
	capturedRepoRoot := repoRoot
	capturedStageInfos := stageInfos
	capturedFullMessage := fullMessage
	capturedSubject := subject
	capturedRepo := m.repo
	capturedCtx := m.context
	capturedBatch := batch

	return func() tea.Msg {
		var out string
		var err error
		var commitHash string
		var wholeFilePaths []string
		var fileCount int

		// Step 1: UnstageAll to prevent contamination
		_, err = gitutils.UnstageAll(capturedRepoRoot)
		if err != nil {
			return commitErrorMsg{
				groupID: capturedGroupID,
				err:     NewErr(ErrCommit, "unstage failed", err),
				output:  fmt.Sprintf("Failed to unstage: %v", err),
			}
		}

		// Step 2: Stage files according to their staging plan
		for _, info := range capturedStageInfos {
			if info.wholeFile {
				wholeFilePaths = append(wholeFilePaths, info.path)
				continue
			}

			// Partial staging: build content and stage via git plumbing
			var fileChanges *gitutils.FileChanges
			fileChanges, err = capturedRepo.GetFileChanges(capturedCtx, dt.RelFilepath(info.path))
			if err != nil {
				return commitErrorMsg{
					groupID: capturedGroupID,
					err:     NewErr(ErrCommit, "get file changes failed", "path", info.path, err),
					output:  fmt.Sprintf("Failed to get file changes for %s: %v", info.path, err),
				}
			}

			stagedLines := gompkg.BuildStagedContent(
				fileChanges.CommitLines,
				fileChanges.ActualLines,
				fileChanges.ChangeBlocks,
				info.blockInfo.Blocks,
				capturedBatch,
				dt.RelFilepath(info.path),
				capturedGroupID,
			)

			content := strings.Join(stagedLines, "\n")
			// Preserve trailing newline if actual file has one
			if len(fileChanges.ActualLines) > 0 {
				content += "\n"
			}

			err = gitutils.StageFileContent(capturedRepoRoot, info.path, []byte(content))
			if err != nil {
				return commitErrorMsg{
					groupID: capturedGroupID,
					err:     NewErr(ErrCommit, "partial stage failed", "path", info.path, err),
					output:  fmt.Sprintf("Failed to stage partial content for %s: %v", info.path, err),
				}
			}
		}

		// Stage whole files via git add
		if len(wholeFilePaths) > 0 {
			err = gitutils.StageFiles(capturedRepoRoot, wholeFilePaths...)
			if err != nil {
				return commitErrorMsg{
					groupID: capturedGroupID,
					err:     NewErr(ErrCommit, "stage failed", err),
					output:  fmt.Sprintf("Failed to stage files: %v", err),
				}
			}
		}

		fileCount = len(capturedStageInfos)

		// Step 3: Execute commit
		out, err = gitutils.Commit(capturedRepoRoot, capturedFullMessage)
		if err != nil {
			return commitErrorMsg{
				groupID: capturedGroupID,
				err:     NewErr(ErrCommit, err),
				output:  fmt.Sprintf("Commit failed: %v\n%s", err, out),
			}
		}

		// Extract commit hash from output
		commitHash = extractCommitHash(out)

		return commitCompleteMsg{
			groupID:    capturedGroupID,
			commitHash: commitHash,
			fileCount:  fileCount,
			subject:    capturedSubject,
			output:     out,
		}
	}
}

// extractCommitHash extracts the short commit hash from git commit output
// Git outputs: "[branch shortHash] commit title"
func extractCommitHash(output string) string {
	// Look for pattern: [branch hash] in the first line
	lines := strings.Split(output, "\n")
	if len(lines) == 0 {
		return ""
	}

	firstLine := lines[0]
	// Find content between [ and ]
	start := strings.Index(firstLine, "[")
	end := strings.Index(firstLine, "]")
	if start == -1 || end == -1 || end <= start {
		return ""
	}

	// Extract "branch hash" and split to get hash
	bracketContent := firstLine[start+1 : end]
	parts := strings.Fields(bracketContent)
	if len(parts) >= 2 {
		return parts[len(parts)-1] // Last part is the hash
	}

	return ""
}

// removeCommittedGroup removes a committed group from the active batch and
// cleans up all related state: editor cache, block assignments, and file references.
func (m BatchAssignmentModel) removeCommittedGroup(groupID int) BatchAssignmentModel {
	var batch *gompkg.CommitBatch
	var removedFilePaths map[dt.RelFilepath]bool
	var validGroupIDs map[int]bool
	var commitFiles []dt.RelFilepath

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	// Step 1: Clean editor state for the committed group
	m.messageEditor = m.messageEditor.RemoveGroupState(groupID)

	// Step 2: Mutate CommitPlan — remove group, committed files, prune stale refs
	removedFilePaths = batch.RemoveGroup(groupID)

	// Step 3: Build valid group ID set from remaining groups
	validGroupIDs = make(map[int]bool, len(batch.Groups))
	for _, g := range batch.Groups {
		validGroupIDs[g.ID] = true
	}

	// Step 4: Delete committed files from fileBlocks — they have no diff after commit
	for fp := range removedFilePaths {
		delete(m.fileBlocks, fp)
	}

	// Step 5: Clean editor states for any groups removed during RemoveGroup
	m.messageEditor = m.messageEditor.RemoveStaleGroupStates(validGroupIDs)

	m.Logger.Info("Removed committed group",
		"group_id", groupID,
		"remaining_groups", len(batch.Groups),
		"committed_files", len(removedFilePaths),
	)

	// Step 7: Rebuild tree, reset selection, load initial content
	commitFiles = m.getCommitFiles()
	m.treePane = NewBatchAssignmentTreeModel(m.review, commitFiles, m.calculateTreeHeight(), m.Logger, m.fileBlocks, m.palette.App)
	m = m.recalculateLayout()

	m.showMessageEditor = false
	m.selectedGroupID = 0

	if node := m.treePane.FocusedNode(); node != nil {
		m = m.loadInitialContent()
	}

	return m
}

// copyAllMessagesToClipboard copies all message candidates for the current group to clipboard.
// Format: title\nbody\n\n----\n\ntitle2\nbody2\n\n----\n\n...
func (m BatchAssignmentModel) copyAllMessagesToClipboard() {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup
	var messages []string

	batch = m.review.ActiveBatch()
	if batch == nil {
		return
	}

	// Find the selected group
	for _, g := range batch.Groups {
		if g.ID == m.selectedGroupID {
			group = g
			break
		}
	}

	if group == nil || group.Candidates == nil {
		return
	}

	// Collect all message candidates
	for _, candidate := range group.Candidates.Candidates {
		if candidate == nil {
			continue
		}
		var msgParts []string
		msgParts = append(msgParts, candidate.Subject)
		if candidate.Body != "" {
			msgParts = append(msgParts, candidate.Body)
		}
		messages = append(messages, strings.Join(msgParts, "\n"))
	}

	if len(messages) == 0 {
		return
	}

	// Join with separator
	content := strings.Join(messages, "\n\n----\n\n")

	// Write to clipboard
	writeToClipboard(content)

	m.Logger.Info("Copied messages to clipboard",
		"group_id", m.selectedGroupID,
		"message_count", len(messages),
	)
}

// pasteMessageFromClipboard reads from clipboard, parses subject/body,
// creates a user message candidate, and enters edit mode.
func (m BatchAssignmentModel) pasteMessageFromClipboard() (BatchAssignmentModel, tea.Cmd) {
	var batch *gompkg.CommitBatch
	var group *gompkg.CommitGroup
	var content string
	var subject string
	var body string
	var cmd tea.Cmd

	// Read clipboard
	err := clipboard.Init()
	if err != nil {
		return m, nil
	}
	raw := clipboard.Read(clipboard.FmtText)
	if len(raw) == 0 {
		return m, nil
	}
	content = string(raw)

	// If multiple messages (separated by \n\n----\n\n), take first one
	separator := "\n\n----\n\n"
	sepIdx := strings.Index(content, separator)
	if sepIdx >= 0 {
		content = content[:sepIdx]
	}

	// Split into subject (first line) and body (after first \n\n)
	parts := strings.SplitN(content, "\n\n", 2)
	subject = strings.TrimSpace(parts[0])
	if len(parts) > 1 {
		body = strings.TrimSpace(parts[1])
	}

	if subject == "" {
		return m, nil
	}

	// Find the selected group
	batch = m.review.ActiveBatch()
	if batch == nil {
		return m, nil
	}
	for _, g := range batch.Groups {
		if g.ID == m.selectedGroupID {
			group = g
			break
		}
	}
	if group == nil {
		return m, nil
	}

	// Create user candidate with full subject+body
	group.EnsureCandidates()
	mc := gompkg.NewMessageCandidate(subject, body, gompkg.UserMessageSource)
	group.Candidates.Add(mc)
	group.Candidates.SetActive(mc.ID)

	// Update editor with new candidates
	m.messageEditor = m.messageEditor.SetCandidates(group.Candidates)

	// Enter edit mode (which auto-parses type from subject)
	m.messageEditor, cmd = m.messageEditor.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})

	m.Logger.Info("Pasted message from clipboard",
		"group_id", m.selectedGroupID,
		"subject", subject,
	)

	return m, tea.Batch(cmd, m.requestSaveCmd())
}

// writeToClipboard writes text to the system clipboard
func writeToClipboard(text string) {
	err := clipboard.Init()
	if err != nil {
		return
	}
	clipboard.Write(clipboard.FmtText, []byte(text))
}

// BuildGuideData returns context-aware workflow guidance for the batch assignment view.
func (m BatchAssignmentModel) BuildGuideData() (data teaguide.GuideData) {
	var recommended []teaguide.GuideItem
	var available []teaguide.GuideItem
	var blocked []teaguide.GuideItem

	data.Title = "What's Next?"

	hasBatches := m.review != nil && m.review.HasBatches()
	batch := m.review.ActiveBatch()

	// Check if any group has a message
	hasMessages := false
	if batch != nil {
		for _, group := range batch.Groups {
			if m.groupHasCommittableMessage(group.ID) {
				hasMessages = true
				break
			}
		}
	}

	switch {
	case !hasBatches:
		recommended = append(recommended, teaguide.GuideItem{
			ActionKey:  "a",
			KeyDisplay: "[A]",
			Label:      "Get AI Recommendation",
			Prose:      "Ask AI to analyze your changes and suggest how to group them into logical commits.",
		})
		blocked = append(blocked, teaguide.GuideItem{
			Label:       "Generate messages",
			BlockReason: "no batches created yet",
		})
		blocked = append(blocked, teaguide.GuideItem{
			Label:       "Commit",
			BlockReason: "no batches created yet",
		})

	case !hasMessages:
		recommended = append(recommended, teaguide.GuideItem{
			ActionKey:  "m",
			KeyDisplay: "[M]",
			Label:      "Generate Messages",
			Prose:      "Generate commit messages for your groups. You can also press [G] to generate via AI or [E] to edit manually.",
		})
		blocked = append(blocked, teaguide.GuideItem{
			Label:       "Commit",
			BlockReason: "groups need commit messages first",
		})

	default:
		// Messages ready — recommend commit
		groupID := m.committableGroupID()
		if groupID > 0 && m.groupHasCommittableMessage(groupID) {
			recommended = append(recommended, teaguide.GuideItem{
				ActionKey:  "c",
				KeyDisplay: "[C]",
				Label:      "Commit",
				Prose:      "Selected group has a message. Commit the changes.",
			})
		} else {
			recommended = append(recommended, teaguide.GuideItem{
				KeyDisplay: "",
				Label:      "Select a group with a message",
				Prose:      "Navigate to a commit group that has a message, then press [C] to commit.",
			})
		}
	}

	// Available actions (derived from key registry where possible)
	available = append(available,
		teaguide.NewGuideItem(m.keyMeta("batch-assignment.recommendations"), &teaguide.GuideItemOpts{Label: "AI Recommendations"}),
		teaguide.GuideItem{ActionKey: "e", KeyDisplay: "[E]", Label: "Edit Message"},
		teaguide.NewGuideItem(m.keyMeta("batch-assignment.reorganize"), &teaguide.GuideItemOpts{Label: "Reorganize Tree"}),
		teaguide.GuideItem{ActionKey: "+", KeyDisplay: "[+]", Label: "New Group"},
		teaguide.NewGuideItem(m.keyMeta("batch-assignment.cycle-focus"), &teaguide.GuideItemOpts{Label: "Cycle Focus"}),
		teaguide.NewGuideItem(m.keyMeta("batch-assignment.exit"), nil),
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
