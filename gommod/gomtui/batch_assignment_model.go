package gomtui

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/askai"
	"github.com/mikeschinkel/gomion/gommod/bubblemodal"
	"github.com/mikeschinkel/gomion/gommod/bubblestatus"
	"github.com/mikeschinkel/gomion/gommod/bubbletree"
	"github.com/mikeschinkel/gomion/gommod/bubbleutils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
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

// BatchListItem adapts CommitBatch for use with bubblemodal.ListModel
type BatchListItem struct {
	batch    *gompkg.CommitBatch
	isActive bool
}

// ID implements bubblemodal.ListItem
func (b BatchListItem) ID() string {
	return fmt.Sprintf("%d", b.batch.ID)
}

// recommendationLabelWidth is the fixed content width for recommendation labels.
// This allows consistent internal padding between left and right parts.
// "Recommendation #99" = 18 chars, "(99 commits)" = 12 chars, need space between.
const recommendationLabelWidth = 32

// Label implements bubblemodal.ListItem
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

// IsActive implements bubblemodal.ListItem
func (b BatchListItem) IsActive() bool {
	return b.isActive
}

// BatchAssignmentModel manages the commit review UI with three panes
type BatchAssignmentModel struct {
	// Dependencies
	Keys    BatchAssignmentKeyMap
	Logger  *slog.Logger
	context context.Context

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
	splitPane           SplitDiffPaneModel   // Replaces committedPane and currentPane
	contextPane         ContextInfoPaneModel // Context info for non-file nodes
	batchSelector       bubblemodal.ListModel[BatchListItem]
	recommendationModal RecommendationModel       // AI recommendation dialog
	exitConfirmModal    bubblemodal.ChoiceModel   // Exit confirmation when divergent assignments exist

	// Context pane state
	showContextPane bool // true when non-file node selected in commit-first view

	// Commit message editing
	messageEditor        CommitMessageEditor
	messageSelector      bubblemodal.ListModel[MessageListItem]
	selectedGroupID      int  // Currently selected commit group (for message editing)
	showMessageEditor    bool // true when CommitGroup selected (vs context pane)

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
}

// BatchAssignmentModelArgs contains parameters for creating a new BatchAssignmentModel
type BatchAssignmentModelArgs struct {
	Context      context.Context
	Logger       *slog.Logger
	Repo         *gitutils.Repo
	ModulePath   dt.RelDirPath
	Review       *gompkg.CommitReview
	Width        int
	Height       int
	IsVerified bool // True if verification passed before entering
}

// Ensure BatchAssignmentModel implements UIViewer
var _ UIViewer = (*BatchAssignmentModel)(nil)

// Ensure BatchAssignmentModel implements DynamicBreadcrumb
var _ DynamicBreadcrumb = (*BatchAssignmentModel)(nil)

// CurrentBreadcrumb implements DynamicBreadcrumb.
// Returns the active batch label for display in the breadcrumb trail.
func (m BatchAssignmentModel) CurrentBreadcrumb() string {
	batch := m.review.ActiveBatch()
	if batch == nil {
		return "Batch Assignment"
	}
	return batch.Label
}

// NewBatchAssignmentModel creates a new commit review model
func NewBatchAssignmentModel(args BatchAssignmentModelArgs) (m BatchAssignmentModel, err error) {
	var commitFiles []dt.RelFilepath
	var treeHeight int

	if args.Height == 0 || args.Width == 0 {
		panic("gomtui.NewBatchAssignmentModel called before height or width set via tea.WindowSizeMsg")
	}

	m = BatchAssignmentModel{
		Keys:                 DefaultBatchAssignmentKeyMap(),
		Logger:               args.Logger,
		context:              args.Context,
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
	}

	// Get list of files from active take
	commitFiles = m.getCommitFiles()

	// Calculate initial pane sizes
	treeHeight = m.calculateTreeHeight()

	// Initialize tree pane (temporary size, will be recalculated)
	m.treePane = NewBatchAssignmentTreeModel(args.Review, commitFiles, treeHeight, args.Logger, m.fileBlocks)

	// Calculate all layout dimensions
	m = m.calculateLayout()

	// Initialize split diff pane with calculated dimensions
	m.splitPane = NewSplitDiffPaneModel(m.splitContentWidth, m.calculatePaneHeight(), m.Logger)

	// Initialize context info pane with full width (spans both sides of what would be split pane)
	// Width = leftLineNumWidth + splitContentWidth + separator(1) + rightLineNumWidth + splitContentWidth
	contextWidth := m.splitPane.leftLineNumWidth + m.splitContentWidth + 1 + m.splitPane.rightLineNumWidth + m.splitContentWidth
	m.contextPane = NewContextInfoPaneModel(contextWidth, m.calculatePaneHeight(), m.Logger)

	// Initialize batch selector modal (empty initially, populated when opened)
	m.batchSelector = bubblemodal.NewListModel[BatchListItem](nil, &bubblemodal.ListModelArgs{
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
	})

	// Initialize exit confirmation modal
	m.exitConfirmModal = bubblemodal.NewChoiceModal(&bubblemodal.ChoiceModelArgs{
		ScreenWidth:  args.Width,
		ScreenHeight: args.Height,
		Title:        "Exit with Pending Changes",
		Message:      "Some files have been reassigned:",
		Options: []bubblemodal.ChoiceOption{
			{Label: "Reorg & exit", Hotkey: 'r', ID: "reorganize"},
			{Label: "Save & exit", Hotkey: 's', ID: "save"},
			{Label: "Cancel", Hotkey: 0, ID: "cancel"},
		},
		DefaultIndex: 2, // Cancel is default
	})

	// Initialize commit message editor and selector
	m.messageEditor = NewCommitMessageEditor(args.Logger)
	m.messageEditor = m.messageEditor.SetSize(contextWidth, m.calculatePaneHeight())
	m.messageSelector = bubblemodal.NewListModel[MessageListItem](nil, &bubblemodal.ListModelArgs{
		ScreenWidth:  args.Width,
		ScreenHeight: args.Height,
		Title:        "Select Commit Message",
	})
	m.messageSelector.Keys.Edit.SetEnabled(false)

	// Load diff data for commit files
	err = m.loadDiffData(commitFiles)
	if err != nil {
		goto end
	}

	// Update tree divergence indicators now that fileBlocks is populated
	// (Tree was built with empty fileBlocks, so divergent groups were not calculated)
	m.treePane = m.treePane.UpdateDivergenceIndicators(m.fileBlocks)

	// Restore tree UI state (expanded/collapsed nodes, focus) from saved state
	if args.Review.TreeUIState != nil {
		m.treePane = m.treePane.RestoreTreeState(args.Review.TreeUIState)
		// Recalculate layout since expanded tree may need more width
		m.treeContentWidth = 0 // Reset to force recalculation
		m = m.recalculateLayout()
	}

	// Load initial content based on the initially focused node
	m = m.loadInitialContent()

end:
	return m, err
}

// loadInitialContent loads the appropriate content for the initially focused node.
// This handles both file nodes (show split diff) and non-file nodes (show context pane).
func (m BatchAssignmentModel) loadInitialContent() BatchAssignmentModel {
	var node *bubbletree.Node[BatchAssignmentNodeData]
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
		m = m.loadDirectoryContext(data.FilePath)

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
	case bubblemodal.ItemSelectedMsg[BatchListItem]:
		// User preview-selected a batch (Space key) - switch to it but keep modal open
		m, cmd = m.switchToBatch(msg.Item.batch.ID)
		cmds = appendCmd(cmds, cmd)
		// Update the list items to show new active state
		m = m.refreshBatchListItems()
		return m, tea.Batch(cmds...)

	case bubblemodal.ListAcceptedMsg[BatchListItem]:
		// User pressed Enter to accept current selection and close
		// Modal already closed itself, just switch to the batch
		m, cmd = m.switchToBatch(msg.Item.batch.ID)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)

	case bubblemodal.NewItemRequestedMsg:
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

	case bubblemodal.EditCompletedMsg[BatchListItem]:
		// User completed inline editing of a batch's label
		m.Logger.Info("Edit batch completed", "batch_id", msg.Item.batch.ID, "new_label", msg.NewLabel)
		m = m.updateBatchLabel(msg.Item.batch.ID, msg.NewLabel)
		return m, nil

	case bubblemodal.DeleteItemRequestedMsg[BatchListItem]:
		// User requested deletion of a batch
		m, cmd = m.deleteBatch(msg.Item.batch.ID)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)

	case bubblemodal.ListCancelledMsg:
		// Modal was cancelled without selection - nothing to do
		return m, nil

	case bubblemodal.ChoiceSelectedMsg:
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

	case bubblemodal.ChoiceCancelledMsg:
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

	case bubblemodal.ItemSelectedMsg[MessageListItem]:
		// User space-selected a message candidate (preview without closing)
		m = m.handleMessageSelected(m.selectedGroupID, msg.Item.candidate)
		return m, m.requestSaveCmd()

	case bubblemodal.ListAcceptedMsg[MessageListItem]:
		// User pressed Enter to accept and close message selector
		m = m.handleMessageSelected(m.selectedGroupID, msg.Item.candidate)
		return m, m.requestSaveCmd()

	case bubblemodal.DeleteItemRequestedMsg[MessageListItem]:
		// User requested deletion of a message candidate
		m = m.handleMessageDelete(m.selectedGroupID, msg.Item.candidate.ID)
		return m, m.requestSaveCmd()

	case CommitMessageSavedMsg:
		// Commit message was saved - sync to batch
		m.Logger.Info("Commit message saved", "group_id", msg.GroupID, "title", msg.Title)
		m = m.syncMessageToBatch(msg.GroupID)
		return m, m.requestSaveCmd()

	case ExecuteCommitMsg:
		// User requested to execute a commit
		m.Logger.Info("Execute commit requested", "group_id", msg.GroupID)
		// TODO: Implement actual git commit execution
		return m, nil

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

	// If exit confirmation modal is open, delegate to it
	if m.exitConfirmModal.IsOpen() {
		var modalModel tea.Model
		modalModel, cmd = m.exitConfirmModal.Update(msg)
		m.exitConfirmModal = modalModel.(bubblemodal.ChoiceModel)
		cmds = appendCmd(cmds, cmd)
		return m, tea.Batch(cmds...)
	}

	// If message selector modal is open, delegate to it
	if m.messageSelector.IsOpen() {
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
		// Update message editor size based on context pane width
		contextWidth := m.splitPane.leftLineNumWidth + m.splitContentWidth + 1 + m.splitPane.rightLineNumWidth + m.splitContentWidth
		m.messageEditor = m.messageEditor.SetSize(contextWidth, m.calculatePaneHeight())

	case groupingCompleteMsg:
		// Add AI-generated batch to review
		m.review.Batches = append(m.review.Batches, msg.batch)
		m.review.ActiveBatchID = msg.batch.ID
		// Rebuild tree for new batch
		m.treePane = m.treePane.SetViewMode(m.review.ViewMode)
		m.Logger.Info("AI grouping completed", "batch_id", msg.batch.ID, "groups", len(msg.batch.Groups))
		// TODO: Show success message to user

	case groupingErrorMsg:
		// Log error and notify user
		m.Logger.Error("AI grouping failed", "error", msg.err)
		// TODO: Display error to user (status bar or modal)

	case groupingProgressMsg:
		// Optional: update status bar with progress
		m.Logger.Debug("AI grouping progress", "status", msg.status)

	case tea.KeyMsg:
		// Debug: log all key presses
		m.Logger.Info("BatchAssignmentModel key pressed",
			"key", msg.String(),
			"type", msg.Type,
			"runes", string(msg.Runes),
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

		case key.Matches(msg, m.Keys.Commit):
			// Execute commit (only when CommitGroup is selected and has message)
			if m.showMessageEditor && m.selectedGroupID > 0 && m.messageEditor.hasMessage() {
				m.Logger.Info("Commit requested", "group_id", m.selectedGroupID)
				// TODO: Implement actual git commit execution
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
func (m BatchAssignmentModel) View() string {
	var panes []string
	var paneHeight int
	var treeRendered string
	var splitRendered string
	var treeWidth int
	var splitWidth int
	var totalWidth int

	if !m.CanView() {
		return "Loading commit review..."
	}

	paneHeight = m.calculatePaneHeight()

	// Create styled panes based on visibility
	if m.showPane1 {
		// Measure tree content before styling
		treeContent := m.treePane.View()
		treeContentActualWidth := 0
		contentLineCount := 0
		if contentLines := strings.Split(treeContent, "\n"); len(contentLines) > 0 {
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

		// Tree pane: force to calculated total width
		// Right padding is dynamic (1 or 2) to consume odd columns and ensure equal code panes
		// Width() in lipgloss includes padding but excludes border, so:
		// Width = treeTotalWidth - borderWidth
		treeBorderWidth := 2 // 1 left + 1 right
		treeStyle := lipgloss.NewStyle().
			Width(m.treeTotalWidth - treeBorderWidth).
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
		if m.showMessageEditor {
			// Show message editor for CommitGroup nodes
			splitRendered = m.renderMessageEditorWithBorder()
		} else if m.showContextPane {
			// Show context info pane for directory/unassigned nodes
			splitRendered = m.renderContextPaneWithBorder()
		} else {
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

	background := lipgloss.JoinHorizontal(lipgloss.Top, panes...)

	// Overlay unverified warning if entered without verification
	m.Logger.Debug("View: checking isVerified", "isVerified", m.isVerified)
	if !m.isVerified {
		background = m.overlayUnverifiedWarning(background)
	}

	// Overlay modals if open (recommendation takes priority over batch selector)
	if m.recommendationModal.IsOpen() {
		return m.recommendationModal.OverlayModal(background)
	}

	if m.batchSelector.IsOpen() {
		return m.batchSelector.OverlayModal(background)
	}

	if m.messageSelector.IsOpen() {
		return m.messageSelector.OverlayModal(background)
	}

	if m.exitConfirmModal.IsOpen() {
		return m.exitConfirmModal.OverlayModal(background)
	}

	return background
}

// overlayUnverifiedWarning overlays "[UNVERIFIED]" warning over the bottom border of the tree view
func (m BatchAssignmentModel) overlayUnverifiedWarning(mainView string) string {
	warningText := "[UNVERIFIED]"

	// Style the warning text with yellow background and black text for visibility
	warningStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("220")). // Yellow background
		Foreground(lipgloss.Color("0")).   // Black text
		Bold(true).
		Padding(0, 1) // Add padding on left/right

	styledWarning := warningStyle.Render(warningText)

	// Calculate position: ON the bottom border of the left pane (tree)
	mainLines := strings.Split(mainView, "\n")
	mainHeight := len(mainLines)

	// The tree pane has content height + 2 rows for border (top and bottom)
	// Content height = paneHeight, so bottom border is at row paneHeight + 1 (0-indexed)
	paneHeight := m.calculatePaneHeight()
	row := paneHeight + 1 // Position ON the bottom border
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

	return bubblemodal.OverlayModal(mainView, styledWarning, row, col)
}

// SetVerified updates the verification state (used when reusing cached viewer)
func (m *BatchAssignmentModel) SetVerified(verified bool) {
	m.Logger.Info("SetVerified called",
		"oldValue", m.isVerified,
		"newValue", verified)
	m.isVerified = verified
}

// OnEnter implements UIViewer
func (m BatchAssignmentModel) OnEnter() tea.Cmd {
	return m.Init()
}

// OnExit implements UIViewer
func (m BatchAssignmentModel) OnExit() tea.Cmd {
	// Trigger immediate save when exiting to ensure all changes are persisted
	return m.requestImmediateSaveCmd()
}

// CanDrillDown implements UIViewer
func (m BatchAssignmentModel) CanDrillDown() bool {
	return false
}

// CanDrillUp implements UIViewer
func (m BatchAssignmentModel) CanDrillUp() bool {
	return true
}

// HandleDrillDown implements UIViewer
func (m BatchAssignmentModel) HandleDrillDown(msg DrillDownMsg, ctx AppDrillDownContext) (UIViewer, error) {
	return nil, fmt.Errorf("BatchAssignmentModel does not support drill-down")
}

// CanView implements UIViewer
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

// GetKeyBindings implements UIViewer
func (m BatchAssignmentModel) GetKeyBindings() []bubbleutils.KeyMeta {
	return []bubbleutils.KeyMeta{
		// Navigation
		{
			ID:             bubbleutils.MustParseKeyIdentifier("batch-assignment.exit"),
			Binding:        m.Keys.Exit,
			StatusBar:      true,
			StatusBarLabel: "Back",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Return to file intent view",
		},
		{
			ID:             bubbleutils.MustParseKeyIdentifier("batch-assignment.cycle-focus"),
			Binding:        m.Keys.CycleFocus,
			StatusBar:      true,
			StatusBarLabel: "Focus",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Cycle focus between tree and code panes",
		},
		{
			ID:             bubbleutils.MustParseKeyIdentifier("batch-assignment.toggle-layout"),
			Binding:        m.Keys.ToggleLayout,
			StatusBar:      true,
			StatusBarLabel: "Layout",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Toggle between full view and code-only view",
		},
		// Actions
		{
			ID:             bubbleutils.MustParseKeyIdentifier("batch-assignment.recommendations"),
			Binding:        m.Keys.AskAI,
			StatusBar:      true,
			StatusBarLabel: "Recs",
			HelpModal:      true,
			Category:       "Actions",
			HelpText:       "Request AI recommendations for commit grouping",
		},
		{
			ID:             bubbleutils.MustParseKeyIdentifier("batch-assignment.reorganize"),
			Binding:        m.Keys.Reorganize,
			StatusBar:      true,
			StatusBarLabel: "Reorg",
			HelpModal:      true,
			Category:       "Actions",
			HelpText:       "Reorganize tree based on current assignments",
		},
		{
			ID:             bubbleutils.MustParseKeyIdentifier("batch-assignment.switch-batch"),
			Binding:        m.Keys.SwitchBatch,
			StatusBar:      true,
			StatusBarLabel: "Batch",
			HelpModal:      true,
			Category:       "Actions",
			HelpText:       "Switch between commit batches",
		},
	}
}

// StatusMenuItems implements UIViewer - returns dynamic status bar menu items.
func (m BatchAssignmentModel) StatusMenuItems() (items []bubblestatus.MenuItem) {
	// Clear status bar menu when message editor is active
	if m.messageEditor.IsEditing() {
		return nil
	}
	items = []bubblestatus.MenuItem{
		bubblestatus.NewMenuItemFromBinding(m.Keys.Exit, "Back"),
		bubblestatus.NewMenuItemFromBinding(m.Keys.CycleFocus, "Focus"),
		bubblestatus.NewMenuItemFromBinding(m.Keys.ToggleLayout, "Layout"),
		bubblestatus.NewMenuItemFromBinding(m.Keys.AskAI, "Recs"),
	}

	// Only show Reorg when files have divergent assignments
	if m.hasDivergentAssignments() {
		items = append(items, bubblestatus.NewMenuItemFromBinding(m.Keys.Reorganize, "Reorg"))
	}

	// Show Edit/Messages/Commit when a commit group is selected
	if m.showMessageEditor && m.selectedGroupID > 0 {
		items = append(items, bubblestatus.NewMenuItemFromBinding(m.Keys.EditMessage, "Edit"))
		items = append(items, bubblestatus.NewMenuItemFromBinding(m.Keys.SelectMessage, "Msgs"))
		if m.messageEditor.hasMessage() {
			items = append(items, bubblestatus.NewMenuItemFromBinding(m.Keys.Commit, "Commit"))
		}
	}

	items = append(items, bubblestatus.NewMenuItemFromBinding(m.Keys.SwitchBatch, "Batch"))
	return items
}

// StatusIndicators implements UIViewer - returns right-side status indicators.
func (m BatchAssignmentModel) StatusIndicators() (indicators []bubblestatus.StatusIndicator) {
	if m.review != nil {
		indicators = append(indicators, bubblestatus.NewStatusIndicator(
			fmt.Sprintf("%d batches", len(m.review.Batches)),
		))
	}
	if m.messageEditor.IsEditing() && m.messageEditor.HasOverlongLine() {
		indicators = append(indicators, bubblestatus.StatusIndicator{
			Text:  "!",
			Style: lipgloss.NewStyle().Foreground(lipgloss.Color(RedColor)).Bold(true),
		})
	}
	if !m.isVerified {
		indicators = append(indicators, bubblestatus.StatusIndicator{
			Text:  "Unverified",
			Style: lipgloss.NewStyle().Foreground(lipgloss.Color("196")), // Red
		})
	}
	return indicators
}

// ContentHeight implements UIViewer
func (m BatchAssignmentModel) ContentHeight() int {
	return m.terminalHeight
}

// ContentWidth implements UIViewer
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

// hasDivergentAssignments returns true if any files have blocks assigned
// to groups different from where the file appears in the tree.
func (m BatchAssignmentModel) hasDivergentAssignments() bool {
	batch := m.review.ActiveBatch()
	if batch == nil {
		return false
	}

	for _, group := range batch.Groups {
		files := m.getFilesInGroup(group.ID)
		for _, filePath := range files {
			blockInfo, ok := m.fileBlocks[filePath]
			if !ok {
				continue
			}
			divergent := blockInfo.GetDivergentGroups(group.ID)
			if len(divergent) > 0 {
				return true
			}
		}
	}
	return false
}

// reorganizeTree rebuilds the tree by reassigning files to their dominant groups.
// Files are placed in the group that has the most assigned lines.
// Preserves expanded/collapsed state of existing nodes.
func (m BatchAssignmentModel) reorganizeTree() BatchAssignmentModel {
	// Capture tree state before reorganizing
	treeState := m.treePane.CaptureTreeState()

	// Reorganize batch - moves files to their dominant groups
	m = m.reorganizeBatch()

	// Reset cached tree width so layout recalculates for new content structure
	m.treeContentWidth = 0

	// Rebuild tree - divergence indicators will be removed since files are now in correct groups
	m.treePane = m.treePane.SetFileBlocks(m.fileBlocks)

	// Restore tree state (expanded/collapsed nodes, focus)
	if treeState != nil {
		m.treePane = m.treePane.RestoreTreeState(treeState)
	}

	// Recalculate layout for the new tree content
	m = m.recalculateLayout()

	return m
}

// getFilesInGroup returns files that appear under the specified group in the tree.
func (m BatchAssignmentModel) getFilesInGroup(groupID int) []dt.RelFilepath {
	batch := m.review.ActiveBatch()
	if batch == nil {
		return nil
	}

	var files []dt.RelFilepath
	for _, group := range batch.Groups {
		if group.ID != groupID {
			continue
		}
		for _, assignment := range group.Assignments {
			files = append(files, assignment.FilePath)
		}
		break
	}
	return files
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
	m2.splitPane = m2.splitPane.SetContent(fileChanges, path)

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
	var row SplitPaneRow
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

		// Assign only this specific line
		block.SetLineGroupID(row.LineOffset, groupID)
		m.Logger.Info("Assigned line to group",
			"block_index", row.BlockIndex,
			"line_offset", row.LineOffset,
			"group_id", groupID,
			"file", m.selectedFile,
		)
	}

	// Refresh gutter display
	m = m.updateGutterFromBlocks(blockInfo)

	// Sync changes to batch structure and trigger auto-save
	m = m.syncToBatch()

	// Update divergence indicators in place (preserves tree expansion state)
	m.treePane = m.treePane.UpdateDivergenceIndicators(m.fileBlocks)

	return m, m.requestSaveCmd()
}

// assignBlockToGroup assigns all lines in the current block to a commit group.
// Use Alt+number keys (Alt+1-8, Alt+0) for block-level assignment.
// Returns the updated model and a command to trigger debounced save.
func (m BatchAssignmentModel) assignBlockToGroup(groupID int) (BatchAssignmentModel, tea.Cmd) {
	var blockInfo *gompkg.FileBlockInfo
	var row SplitPaneRow
	var block *gompkg.ChangeBlockInfo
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

	// Assign ALL lines in the block
	block.SetAllLineGroupIDs(groupID)
	m.Logger.Info("Assigned entire block to group",
		"block_index", row.BlockIndex,
		"group_id", groupID,
		"line_count", block.LineCount(),
		"file", m.selectedFile,
	)

	// Refresh gutter display
	m = m.updateGutterFromBlocks(blockInfo)

	// Sync changes to batch structure and trigger auto-save
	m = m.syncToBatch()

	// Update divergence indicators in place (preserves tree expansion state)
	m.treePane = m.treePane.UpdateDivergenceIndicators(m.fileBlocks)

	return m, m.requestSaveCmd()
}

// clearAllAssignments clears all block assignments in the currently selected file.
// All blocks become unassigned (groupID = 0).
func (m BatchAssignmentModel) clearAllAssignments() (BatchAssignmentModel, tea.Cmd) {
	var blockInfo *gompkg.FileBlockInfo
	var exists bool
	var forked bool

	// Fork if editing a recommendation batch
	m, forked = m.forkBatchIfNeeded()
	if forked {
		m.Logger.Info("Forked batch before clearing assignments")
	}

	blockInfo, exists = m.fileBlocks[m.selectedFile]
	if !exists || blockInfo == nil {
		m.Logger.Warn("No block info for file", "file", m.selectedFile)
		return m, nil
	}

	// Clear all block assignments
	for _, block := range blockInfo.Blocks {
		block.SetAllLineGroupIDs(0)
	}

	m.Logger.Info("Cleared all assignments", "file", m.selectedFile)

	// Refresh gutter display
	m = m.updateGutterFromBlocks(blockInfo)

	// Sync changes to batch structure and trigger auto-save
	m = m.syncToBatch()

	// Update divergence indicators in place (preserves tree expansion state)
	m.treePane = m.treePane.UpdateDivergenceIndicators(m.fileBlocks)

	return m, m.requestSaveCmd()
}

// assignAllToGroup assigns all blocks in the currently selected file to the specified group.
func (m BatchAssignmentModel) assignAllToGroup(groupID int) (BatchAssignmentModel, tea.Cmd) {
	var blockInfo *gompkg.FileBlockInfo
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

	// Assign all blocks to the specified group
	for _, block := range blockInfo.Blocks {
		block.SetAllLineGroupIDs(groupID)
	}

	m.Logger.Info("Assigned all blocks to group", "file", m.selectedFile, "group_id", groupID)

	// Refresh gutter display
	m = m.updateGutterFromBlocks(blockInfo)

	// Sync changes to batch structure and trigger auto-save
	m = m.syncToBatch()

	// Update divergence indicators in place (preserves tree expansion state)
	m.treePane = m.treePane.UpdateDivergenceIndicators(m.fileBlocks)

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

	// Store previous tree width before resetting (to preserve on content change)
	prevTreeContentWidth := m.treeContentWidth

	// Reset calculated widths (but preserve tree content width logic below)
	m.treeTotalWidth = 0
	m.treeRightPadding = 1 // Default right padding
	m.splitContentWidth = 0
	m.splitTotalWidth = 0

	// Calculate tree dimensions
	if m.showPane1 {
		newTreeWidth := m.treePane.LayoutWidth()

		// Preserve existing tree width if it's larger (prevents shrinking on content change)
		// Also enforce a minimum width of 20 characters
		const minTreeWidth = 20
		if prevTreeContentWidth > 0 && prevTreeContentWidth > newTreeWidth {
			// Keep existing width to prevent tree from shrinking
			m.treeContentWidth = prevTreeContentWidth
		} else if newTreeWidth < minTreeWidth {
			m.treeContentWidth = minTreeWidth
		} else {
			m.treeContentWidth = newTreeWidth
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
		leftLineNumWidth := m.splitPane.leftLineNumWidth
		rightLineNumWidth := m.splitPane.rightLineNumWidth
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
		leftLineNumWidth := m.splitPane.leftLineNumWidth
		rightLineNumWidth := m.splitPane.rightLineNumWidth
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

// calculateTreeHeight returns the height for the tree pane
func (m BatchAssignmentModel) calculateTreeHeight() int {
	const chromeHeight = 4 // breadcrumbs, status bar, etc.
	return m.terminalHeight - chromeHeight
}

// calculatePaneHeight returns the height for code panes
func (m BatchAssignmentModel) calculatePaneHeight() int {
	const chromeHeight = 4
	return m.terminalHeight - chromeHeight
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
	content = m.splitPane.View()
	lines = strings.Split(content, "\n")

	// Measure actual content width from first line
	if len(lines) > 0 {
		actualContentWidth = ansi.StringWidth(lines[0])
	}

	// Expected width of content from split pane:
	// leftLineNum + leftContent + separator + rightLineNum + rightContent
	leftLineNumWidth := m.splitPane.leftLineNumWidth
	rightLineNumWidth := m.splitPane.rightLineNumWidth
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
	var paneHeight int
	var contextWidth int

	// Calculate and cache all widths
	m = m.calculateLayout()
	paneHeight = m.calculatePaneHeight()

	// SetSize receives content widths from cache
	m.treePane = m.treePane.SetSize(m.treeContentWidth, paneHeight)
	m.splitPane = m.splitPane.SetSize(m.splitContentWidth, paneHeight)

	// Context pane uses full width (spans both sides of what would be split pane)
	contextWidth = m.splitPane.leftLineNumWidth + m.splitContentWidth + 1 + m.splitPane.rightLineNumWidth + m.splitContentWidth
	m.contextPane = m.contextPane.SetSize(contextWidth, paneHeight)

	return m
}

// handleTreePaneFocus handles updates when tree pane has focus
func (m BatchAssignmentModel) handleTreePaneFocus(msg tea.Msg) (BatchAssignmentModel, tea.Cmd) {
	var cmd tea.Cmd
	var selectedFile dt.RelFilepath
	var ok bool
	var node *bubbletree.Node[BatchAssignmentNodeData]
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
			if data != nil && (data.Kind == BANodeFile || data.Kind == BANodeDirectory) {
				return m.assignTreeNodeToGroup(node, groupID)
			}
		}
	}

	// Remember previous selection
	previousFile := m.selectedFile

	// Delegate to tree pane
	m.treePane, cmd = m.treePane.Update(msg)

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
		m = m.loadDirectoryContext(data.FilePath)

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
func (m BatchAssignmentModel) assignTreeNodeToGroup(node *bubbletree.Node[BatchAssignmentNodeData], groupID int) (BatchAssignmentModel, tea.Cmd) {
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

	// Assign all blocks in each file to the specified group
	for _, filePath := range files {
		blockInfo, exists := m.fileBlocks[filePath]
		if !exists || blockInfo == nil {
			continue
		}

		// Assign all blocks in this file
		for _, block := range blockInfo.Blocks {
			block.SetAllLineGroupIDs(groupID)
		}
		fileCount++
	}

	if fileCount == 0 {
		return m, nil
	}

	m.Logger.Info("Assigned tree node to group",
		"node_kind", node.Data().Kind.String(),
		"group_id", groupID,
		"file_count", fileCount,
	)

	// Refresh gutter display if the currently selected file was affected
	if blockInfo, exists := m.fileBlocks[m.selectedFile]; exists {
		m = m.updateGutterFromBlocks(blockInfo)
	}

	// Sync changes to batch structure
	m = m.syncToBatch()

	// Update divergence indicators in place (preserves tree expansion state)
	m.treePane = m.treePane.UpdateDivergenceIndicators(m.fileBlocks)

	// Build info message
	data := node.Data()
	if groupID == 0 {
		if data.Kind == BANodeFile {
			infoMsg = fmt.Sprintf("Unassigned %s", data.FilePath.Base())
		} else {
			infoMsg = fmt.Sprintf("Unassigned %d files in %s", fileCount, data.FilePath.Base())
		}
	} else {
		if data.Kind == BANodeFile {
			infoMsg = fmt.Sprintf("%s → commit #%d", data.FilePath.Base(), groupID)
		} else {
			infoMsg = fmt.Sprintf("%d files in %s → commit #%d", fileCount, data.FilePath.Base(), groupID)
		}
	}

	return m, tea.Batch(m.requestSaveCmd(), func() tea.Msg { return onInfoMsg{msg: infoMsg} })
}

// collectFilesFromNode collects all file paths from a node.
// For file nodes, returns a single-element slice.
// For directory nodes, recursively collects all files underneath.
func (m BatchAssignmentModel) collectFilesFromNode(node *bubbletree.Node[BatchAssignmentNodeData]) []dt.RelFilepath {
	var files []dt.RelFilepath

	data := node.Data()
	if data == nil {
		return files
	}

	switch data.Kind {
	case BANodeFile:
		// Single file
		files = append(files, data.FilePath)

	case BANodeDirectory:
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
	case tea.KeyMsg:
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
	case tea.KeyMsg:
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
	keyMsg, ok := msg.(tea.KeyMsg)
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
	keyMsg, ok := msg.(tea.KeyMsg)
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

// getCommitFiles returns the list of files marked for commit
func (m BatchAssignmentModel) getCommitFiles() (files []dt.RelFilepath) {
	var batch *gompkg.CommitBatch
	var fileSet map[dt.RelFilepath]bool

	batch = m.review.ActiveBatch()
	if batch == nil {
		return []dt.RelFilepath{}
	}

	fileSet = make(map[dt.RelFilepath]bool)
	for _, group := range batch.Groups {
		for _, assignment := range group.Assignments {
			fileSet[assignment.FilePath] = true
		}
	}

	files = make([]dt.RelFilepath, 0, len(fileSet))
	for file := range fileSet {
		files = append(files, file)
	}

	return files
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

	// Build map of saved assignments (convert FileAssignment to FileBlockAssignment alias)
	savedAssignments = make(map[dt.RelFilepath]*gompkg.FileBlockAssignment)
	for _, group := range batch.Groups {
		for _, assignment := range group.Assignments {
			savedAssignments[assignment.FilePath] = assignment
		}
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
	var gutterColors []lipgloss.Color
	var row SplitPaneRow
	var block *gompkg.ChangeBlockInfo
	var rowIdx int
	var groupID int

	// Get total rows in split pane
	rowCount = m.splitPane.RowCount()

	// Initialize gutter arrays
	gutterChars = make([]rune, rowCount)
	gutterColors = make([]lipgloss.Color, rowCount)

	for rowIdx = range gutterChars {
		gutterChars[rowIdx] = ' '
	}

	// Mark rows based on per-line block assignments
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

		// Get the group ID for this specific line within the block
		groupID = block.GetLineGroupID(row.LineOffset)
		if groupID == 0 {
			continue // Unassigned line
		}

		// Mark this row with the group indicator
		gutterChars[rowIdx] = rune('0' + groupID)
		gutterColors[rowIdx] = CommitGroupColors[(groupID-1)%len(CommitGroupColors)]
	}

	m.splitPane = m.splitPane.SetGutter(gutterChars, gutterColors)

	return m
}

// syncToBatch updates block assignments in the batch WITHOUT moving files between groups.
// Files stay in their current group; only their block assignments are updated.
// This preserves the tree structure while tracking where blocks are actually assigned.
func (m BatchAssignmentModel) syncToBatch() BatchAssignmentModel {
	var activeBatch *gompkg.CommitBatch
	var blockInfo *gompkg.FileBlockInfo
	var ok bool

	activeBatch = m.review.ActiveBatch()
	if activeBatch == nil {
		return m
	}

	// Update block assignments for each file in its current group
	// Files stay where they are - we only update their block-level assignments
	for _, group := range activeBatch.Groups {
		for _, assignment := range group.Assignments {
			blockInfo, ok = m.fileBlocks[assignment.FilePath]
			if !ok {
				continue
			}

			// Update blocks with ALL current assignments (blocks may point to different groups)
			assignment.Blocks = make([]*gompkg.BlockAssignment, 0)
			for _, block := range blockInfo.Blocks {
				dominantGroupID := block.GetDominantGroupID()
				if dominantGroupID != 0 {
					assignment.Blocks = append(assignment.Blocks, &gompkg.BlockAssignment{
						Index:    block.Index,
						Type:     block.Type.String(),
						Checksum: block.Checksum,
						GroupID:  dominantGroupID,
					})
				}
			}
			assignment.Checksum = blockInfo.FileChecksum
		}
	}

	return m
}

// reorganizeBatch moves files to their dominant group based on current block assignments.
// Called when user presses 'r' to reorganize the tree.
func (m BatchAssignmentModel) reorganizeBatch() BatchAssignmentModel {
	var activeBatch *gompkg.CommitBatch
	var assignments []*gompkg.FileAssignment
	var groupAssignments map[int][]*gompkg.FileAssignment
	var fileDominantGroup map[dt.RelFilepath]int
	var path dt.RelFilepath
	var blockInfo *gompkg.FileBlockInfo

	activeBatch = m.review.ActiveBatch()
	if activeBatch == nil {
		return m
	}

	// Extract current assignments from fileBlocks
	assignments = gompkg.ExtractBlockAssignments(m.fileBlocks)

	// Find dominant group for each file (group with most assigned blocks)
	fileDominantGroup = make(map[dt.RelFilepath]int)
	for _, assignment := range assignments {
		// Count blocks per group
		groupBlockCounts := make(map[int]int)
		for _, block := range assignment.Blocks {
			if block.GroupID != 0 {
				groupBlockCounts[block.GroupID]++
			}
		}

		// Find dominant group (most blocks)
		maxCount := 0
		dominantGroup := 0
		for gid, count := range groupBlockCounts {
			if count > maxCount {
				maxCount = count
				dominantGroup = gid
			}
		}
		if dominantGroup != 0 {
			fileDominantGroup[assignment.FilePath] = dominantGroup
		}
	}

	// Rebuild group assignments - each file goes to its dominant group only
	groupAssignments = make(map[int][]*gompkg.FileAssignment)
	for _, assignment := range assignments {
		dominantGroup := fileDominantGroup[assignment.FilePath]
		if dominantGroup != 0 {
			groupAssignments[dominantGroup] = append(groupAssignments[dominantGroup], assignment)
		}
	}

	// Handle unassigned files - keep in first group
	if len(activeBatch.Groups) > 0 {
		firstGroupID := activeBatch.Groups[0].ID
		for path, blockInfo = range m.fileBlocks {
			if _, exists := fileDominantGroup[path]; !exists {
				groupAssignments[firstGroupID] = append(groupAssignments[firstGroupID], &gompkg.FileAssignment{
					FilePath: path,
					Checksum: blockInfo.FileChecksum,
					Blocks:   make([]*gompkg.BlockAssignment, 0),
				})
			}
		}
	}

	// Update batch with reorganized assignments
	for _, group := range activeBatch.Groups {
		group.Assignments = groupAssignments[group.ID]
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
func (m BatchAssignmentModel) treeBorderColor() lipgloss.Color {
	if m.focusedPane == FocusTree {
		return lipgloss.Color(CyanColor)
	}
	return lipgloss.Color(GrayColor)
}

// currentPaneBorderColor returns the border color for the current pane based on focus
func (m BatchAssignmentModel) currentPaneBorderColor() lipgloss.Color {
	if m.focusedPane == FocusCode {
		return lipgloss.Color(CyanColor)
	}
	return lipgloss.Color(GrayColor)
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

	// 1. Sync current state to active batch before switching
	m = m.syncToBatch()

	// 2. Set new active batch ID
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
		m.treePane = m.treePane.SetViewMode(m.review.ViewMode)
		// Recalculate layout to restore tree width
		m = m.recalculateLayout()
	}

	// DEBUG: Log tree state after switch
	treeView := m.treePane.View()
	treeFiles := len(files)
	m.Logger.Info("Switched to batch",
		"batch_id", batchID,
		"same", sameBatch,
		"fileCount", treeFiles,
		"treeViewEmpty", treeView == "",
		"treeViewLen", len(treeView),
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
	var defaultGroup *gompkg.CommitGroup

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

	// Create a default group and copy file paths (but not block assignments)
	if currentBatch != nil {
		// Collect all unique file paths from current batch
		fileSet := make(map[dt.RelFilepath]bool)
		for _, group := range currentBatch.Groups {
			for _, assignment := range group.Assignments {
				fileSet[assignment.FilePath] = true
			}
		}

		// Create default group with unassigned files
		defaultGroup = &gompkg.CommitGroup{
			ID:          1,
			Name:        "Unassigned",
			Candidates:  gompkg.NewMessageCandidateSet(),
			Assignments: make([]*gompkg.FileAssignment, 0, len(fileSet)),
		}

		for filePath := range fileSet {
			defaultGroup.Assignments = append(defaultGroup.Assignments, &gompkg.FileAssignment{
				FilePath: filePath,
				Checksum: "", // Will be computed when loaded
				Blocks:   make([]*gompkg.BlockAssignment, 0),
			})
		}

		newBatch.Groups = append(newBatch.Groups, defaultGroup)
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
			FileCount: len(g.Assignments),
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

	// Auto-switch to commit-first view for workflow progression
	// This helps the user focus on reviewing commits after accepting recommendations
	if m.review.ViewMode != gompkg.CommitFirstView {
		m.treePane = m.treePane.SetViewMode(gompkg.CommitFirstView)
		m.review.ViewMode = gompkg.CommitFirstView
		m.treeContentWidth = 0 // Reset so layout recalculates
		m = m.recalculateLayout()
		m.Logger.Info("Auto-switched to commit-first view after accepting recommendation")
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
	var path dt.RelFilepath
	var blockInfo *gompkg.FileBlockInfo
	var block *gompkg.ChangeBlockInfo

	for path = range m.fileBlocks {
		blockInfo = m.fileBlocks[path]
		for _, block = range blockInfo.Blocks {
			if block.IsAssigned() {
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

	// Sync current state to the batch before copying
	m = m.syncToBatch()

	// Generate new batch ID
	newID = m.review.NextBatchID()

	// Deep copy the current batch with a new ID
	newBatch = &gompkg.CommitBatch{
		ID:            newID,
		Source:        gompkg.UserSource,
		ContextPrompt: currentBatch.ContextPrompt,
		Label:         fmt.Sprintf("Saved Batch #%d", newID),
		Groups:        make([]*gompkg.CommitGroup, len(currentBatch.Groups)),
		CreatedAt:     time.Now(),
	}

	// Deep copy groups
	for i, group := range currentBatch.Groups {
		newGroup := &gompkg.CommitGroup{
			ID:          group.ID,
			Name:        group.Name,
			Candidates:  group.Candidates.Clone(),
			Assignments: make([]*gompkg.FileAssignment, len(group.Assignments)),
		}
		for j, assignment := range group.Assignments {
			newAssignment := &gompkg.FileAssignment{
				FilePath: assignment.FilePath,
				Checksum: assignment.Checksum,
				Blocks:   make([]*gompkg.BlockAssignment, len(assignment.Blocks)),
			}
			for k, block := range assignment.Blocks {
				newAssignment.Blocks[k] = &gompkg.BlockAssignment{
					Index:    block.Index,
					Type:     block.Type,
					Checksum: block.Checksum,
					GroupID:  block.GroupID,
				}
			}
			newGroup.Assignments[j] = newAssignment
		}
		newBatch.Groups[i] = newGroup
	}

	// Add new batch to review (don't switch to it)
	m.review.Batches = append(m.review.Batches, newBatch)

	m.Logger.Info("Saved current batch as new", "new_batch_id", newID)

	return m
}

// applyRecommendationToFileBlocks applies the file→group mapping from a recommendation
// to the current fileBlocks. This assigns all blocks in each file to the recommended group.
func (m BatchAssignmentModel) applyRecommendationToFileBlocks(rec *gompkg.CommitRecommendation) BatchAssignmentModel {
	var path dt.RelFilepath
	var groupID int
	var blockInfo *gompkg.FileBlockInfo
	var block *gompkg.ChangeBlockInfo

	if rec == nil {
		return m
	}

	// Apply the file→group mapping from the recommendation
	for path, groupID = range rec.FileBlocks {
		blockInfo = m.fileBlocks[path]
		if blockInfo == nil {
			m.Logger.Warn("File not found in fileBlocks", "path", path)
			continue
		}

		// Assign all blocks in this file to the recommended group
		for _, block = range blockInfo.Blocks {
			block.SetAllLineGroupIDs(groupID)
		}

		m.Logger.Debug("Applied recommendation to file",
			"path", path,
			"group_id", groupID,
			"block_count", len(blockInfo.Blocks),
		)
	}

	// Refresh gutter for currently selected file
	blockInfo = m.fileBlocks[m.selectedFile]
	if blockInfo != nil {
		m = m.updateGutterFromBlocks(blockInfo)
	}

	// Rebuild tree to reflect new assignments
	m.treePane = m.treePane.SetViewMode(m.review.ViewMode)

	// Sync changes to the batch structure
	m = m.syncToBatch()

	m.Logger.Info("Applied recommendation to fileBlocks",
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
	var newGroup *gompkg.CommitGroup
	var group *gompkg.CommitGroup
	var i int

	copied = make([]*gompkg.CommitGroup, len(groups))
	for i, group = range groups {
		newGroup = &gompkg.CommitGroup{
			ID:          group.ID,
			Name:        group.Name,
			Candidates:  group.Candidates.Clone(),
			Assignments: make([]*gompkg.FileAssignment, len(group.Assignments)),
		}
		for j, assignment := range group.Assignments {
			newAssignment := &gompkg.FileAssignment{
				FilePath: assignment.FilePath,
				Checksum: assignment.Checksum,
				Blocks:   make([]*gompkg.BlockAssignment, len(assignment.Blocks)),
			}
			for k, block := range assignment.Blocks {
				newAssignment.Blocks[k] = &gompkg.BlockAssignment{
					Index:    block.Index,
					Type:     block.Type,
					Checksum: block.Checksum,
					GroupID:  block.GroupID,
				}
			}
			newGroup.Assignments[j] = newAssignment
		}
		copied[i] = newGroup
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

	ctx := &CommitGroupContext{
		GroupID:   groupID,
		GroupName: group.Name,
		Files:     make([]FileChangeSummary, 0, len(group.Assignments)),
	}

	// Build file summaries
	for _, assignment := range group.Assignments {
		fileChanges, err = m.repo.GetFileChanges(m.context, assignment.FilePath)
		if err != nil {
			m.Logger.Warn("Failed to get file changes", "path", assignment.FilePath, "error", err)
			continue
		}

		summary := BuildFileSummary(fileChanges)

		// Populate divergent groups from fileBlocks
		if blockInfo, ok := m.fileBlocks[assignment.FilePath]; ok {
			divergentGroups := blockInfo.GetDivergentGroups(groupID)
			if len(divergentGroups) > 0 {
				summary.DivergentGroups = make(map[int]int)
				// Count lines assigned to each divergent group
				for _, block := range blockInfo.Blocks {
					for _, lineGID := range block.LineGroupIDs {
						if lineGID != 0 && lineGID != groupID {
							summary.DivergentGroups[lineGID]++
						}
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

// loadDirectoryContext loads context data for a directory node
func (m BatchAssignmentModel) loadDirectoryContext(dirPath dt.RelFilepath) BatchAssignmentModel {
	var batch *gompkg.CommitBatch
	var filesUnderDir []dt.RelFilepath
	var fileChanges *gitutils.FileChanges
	var err error

	batch = m.review.ActiveBatch()
	if batch == nil {
		return m
	}

	// Get all files under this directory
	filesUnderDir = m.getFilesUnderDirectory(batch, dirPath)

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

// getFilesUnderDirectory returns all files under the specified directory from the current batch
func (m BatchAssignmentModel) getFilesUnderDirectory(batch *gompkg.CommitBatch, dirPath dt.RelFilepath) []dt.RelFilepath {
	var files []dt.RelFilepath
	var dirPrefix string

	if batch == nil {
		return files
	}

	dirPrefix = string(dirPath)
	if dirPrefix != "" && dirPrefix != "." {
		dirPrefix = dirPrefix + "/"
	} else {
		dirPrefix = "" // Root directory, match all
	}

	// Collect all files that are under this directory
	for _, group := range batch.Groups {
		for _, assignment := range group.Assignments {
			filePath := string(assignment.FilePath)
			if dirPrefix == "" || strings.HasPrefix(filePath, dirPrefix) {
				files = append(files, assignment.FilePath)
			}
		}
	}

	return files
}

// renderContextPaneWithBorder renders the context pane with lipgloss border
func (m BatchAssignmentModel) renderContextPaneWithBorder() string {
	var content string
	var paneHeight int

	content = m.contextPane.View()
	paneHeight = m.calculatePaneHeight()

	// Calculate width to match split pane total width
	// Split pane total: 2 (borders) + leftLineNumWidth + splitContentWidth + 1 (separator) + rightLineNumWidth + splitContentWidth
	// For lipgloss: Width() includes padding but excludes border
	// So Width = splitTotalWidth - borderWidth (2)
	borderWidth := 2 // 1 left + 1 right
	styleWidth := m.splitTotalWidth - borderWidth

	// Determine border color based on focus state
	borderColor := lipgloss.Color(GrayColor)
	if m.focusedPane == FocusCode && m.showContextPane {
		borderColor = lipgloss.Color(CyanColor)
	}

	style := lipgloss.NewStyle().
		Width(styleWidth).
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
	contextWidth := m.splitPane.leftLineNumWidth + m.splitContentWidth + 1 + m.splitPane.rightLineNumWidth + m.splitContentWidth
	m.messageEditor = m.messageEditor.SetSize(contextWidth, m.calculatePaneHeight())

	return m
}

// renderMessageEditorWithBorder renders the message editor with lipgloss border
func (m BatchAssignmentModel) renderMessageEditorWithBorder() string {
	var content string
	var paneHeight int

	content = m.messageEditor.View()
	paneHeight = m.calculatePaneHeight()

	// Calculate width to match split pane total width
	// For lipgloss: Width() includes padding but excludes border
	// So Width = splitTotalWidth - borderWidth (2)
	borderWidth := 2 // 1 left + 1 right
	styleWidth := m.splitTotalWidth - borderWidth

	// Determine border color based on focus and edit state
	borderColor := lipgloss.Color(GrayColor)
	if m.focusedPane == FocusCode && m.showMessageEditor {
		borderColor = lipgloss.Color(CyanColor)
	}
	if m.messageEditor.IsEditing() {
		borderColor = lipgloss.Color("220") // Yellow for edit mode
	}

	style := lipgloss.NewStyle().
		Width(styleWidth).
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
