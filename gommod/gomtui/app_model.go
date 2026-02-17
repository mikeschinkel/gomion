package gomtui

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/bubblestatus"
	"github.com/mikeschinkel/gomion/gommod/bubbleutils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
	"go.dalton.dog/bubbleup"
)

// AppModel is the main bubbletea model for the GRU staging editor
type AppModel struct {
	Keys   AppKeyMap // Keyboard bindings
	Writer cliutil.Writer
	Logger *slog.Logger
	cmds   *CommandInvoker

	// Services
	commitPlans *CommitPlanService // Registry/service for CommitPlan instances

	// Repository state
	UserRepo    *gitutils.Repo
	ModuleDir   dt.DirPath
	modulePath  dt.RelDirPath
	CommitScope gomion.CommitScope // Module or Repo scope
	Config      any                // Config interface for gompkg.Config

	context context.Context // This is not idiomatic for Go, but necessary for a BubbleTea app

	// Multi-view navigation (Phase 1: ViewStack architecture)
	viewStack *ViewStack // nil until first view is ready

	// Generic viewer cache - preserves UI state when drilling up/down
	// Key format: "UISelector:contextKey" (e.g., "FileIntentUI:/Users/mike/go-dt::gommod/gompkg")
	viewerCache map[string]UIViewer

	// File Selection View state (legacy - will be replaced by viewStack)
	layout FileIntentModel

	// Takes View state
	Takes      *gomcfg.PlanTakes
	ActiveTake int // 1-based index

	// ChangeSets state
	ActiveCS   int // Active ChangeSet index (1-based)
	ChangeSets []*ChangeSet

	dirMetaLoaded map[dt.RelDirPath]struct{} // Track when a directory has had its file meta loaded

	// Alert system for notifications
	Alert bubbleup.AlertModel // Alert overlay for save notifications

	// Verification modal
	verifyModal VerificationModel    // Verification progress/results modal
	verifyCh    <-chan tea.Msg        // Channel for streaming verification messages
	repoConfig  *gomcfg.RepoConfigV1 // Repo config for verification settings

	// Status bar
	statusBar bubblestatus.Model

	// Help system (KeyRegistry)
	keyRegistry *bubbleutils.KeyRegistry
	helpVisor   HelpVisorModel // Stateful help visor with paging

	// Centralized auto-save debouncing
	saveSeq      int           // Sequence number for debouncing
	saveDebounce time.Duration // 3 seconds default

	// UI state
	ViewMode ViewMode
	Width    int
	Height   int
}

type AppModelArgs struct {
	Context     context.Context
	UserRepo    *gitutils.Repo
	Logger      *slog.Logger
	Writer      cliutil.Writer
	Config      any                // Config interface for gompkg.Config
	CommitScope gomion.CommitScope // Module or Repo scope
}

func NewAppModel(moduleDir dt.DirPath, args AppModelArgs) AppModel {
	m := AppModel{
		Keys:          DefaultAppKeyMap(),
		context:       args.Context,
		Logger:        args.Logger,
		Writer:        args.Writer,
		Config:        args.Config,
		cmds:          NewCommandInvoker(args.Context, args.Logger),
		commitPlans:   NewCommitPlanService(args.Context, args.Logger),
		ModuleDir:     moduleDir,
		UserRepo:      args.UserRepo,
		CommitScope:   args.CommitScope,
		ViewMode:      FileIntentsView, // Start in File Selection View
		dirMetaLoaded: make(map[dt.RelDirPath]struct{}),
		viewerCache:   make(map[string]UIViewer),
		statusBar:     bubblestatus.New(),
		keyRegistry:   bubbleutils.NewKeyRegistry(),
		helpVisor:     NewHelpVisorModel(),
		saveDebounce:  3 * time.Second,
		Alert: bubbleup.NewAlertModel(50, false, 3*time.Second).
			WithMinWidth(10).
			WithUnicodePrefix().
			WithPosition(bubbleup.TopRightPosition).
			WithAllowEscToClose(),
		verifyModal: NewVerificationModel(&VerificationModelArgs{Logger: args.Logger}),
	}

	// Register app-level keys
	m = m.registerAppKeys()

	return m
}

// Ensure AppModel implements tea.Model interface
var _ tea.Model = (*AppModel)(nil)

func (m AppModel) Context() context.Context {
	if m.context == nil {
		m.context = context.Background()
	}
	return m.context
}

// registerAppKeys registers app-level key bindings (for initial setup)
func (m AppModel) registerAppKeys() AppModel {
	m = m.registerAppKeysFirst()
	m = m.registerAppKeysLast()
	return m
}

// registerAppKeysFirst registers high-priority app keys (shown before view keys)
func (m AppModel) registerAppKeysFirst() AppModel {
	m.keyRegistry.MustRegisterMany([]bubbleutils.KeyMeta{
		{
			ID:             bubbleutils.MustParseKeyIdentifier("app.help"),
			Binding:        m.Keys.Help,
			StatusBar:      true, // Always visible
			StatusBarLabel: "Menu",
			HelpModal:      true,
			Category:       "System",
			HelpText:       "Toggle this help screen",
		},
	})
	return m
}

// registerAppKeysLast registers lower-priority app keys (shown after view keys)
func (m AppModel) registerAppKeysLast() AppModel {
	m.keyRegistry.MustRegisterMany([]bubbleutils.KeyMeta{
		// Note: Quit is registered by CommitTarget view (only valid at top level)
		{
			ID:        bubbleutils.MustParseKeyIdentifier("app.force-quit"),
			Binding:   m.Keys.ForceQuit,
			StatusBar: false,
			HelpModal: true,
			Category:  "System",
			HelpText:  "Force quit immediately",
		},
		{
			ID:        bubbleutils.MustParseKeyIdentifier("app.refresh"),
			Binding:   m.Keys.RefreshData,
			StatusBar: false,
			HelpModal: true,
			Category:  "System",
			HelpText:  "Refresh cached data",
		},
		{
			ID:        bubbleutils.MustParseKeyIdentifier("app.view-verification"),
			Binding:   m.Keys.ViewVerification,
			StatusBar: false,
			HelpModal: true,
			Category:  "Actions",
			HelpText:  "View last verification output",
		},
		// Note: Verify is registered by FileIntentModel (only valid at that level)
	})
	return m
}

// registerViewKeys registers view-specific key bindings
// Clears previous view keys and re-registers app keys + current view keys
// Order: high-priority app keys, view keys, low-priority app keys
//
//goland:noinspection GoAssignmentToReceiver
func (m AppModel) registerViewKeys(view UIViewer) AppModel {
	// Clear all keys
	m.keyRegistry.Clear()

	// Register high-priority app keys first (e.g., Help)
	m = m.registerAppKeysFirst()

	// Register view-specific keys by asking the view for its bindings
	viewKeys := view.GetKeyBindings()
	m.keyRegistry.MustRegisterMany(viewKeys)

	// Register low-priority app keys last (e.g., Quit)
	m = m.registerAppKeysLast()
	return m
}

// Init implements tea.Model - kicks off file loading and commit plan loading
func (m AppModel) Init() (cmd tea.Cmd) {
	m.Logger.Info("Initializing editor state")

	// Bootstrap message will initialize ViewStack in Update()
	// (Model modifications in Init() are discarded - only commands persist)
	return tea.Batch(
		m.cmds.requestBootstrapCmd(m.Logger),
		m.Alert.Init(),
	)
}

// Update implements tea.Model - dispatches to view-specific update handlers
//
//goland:noinspection GoAssignmentToReceiver
func (m AppModel) Update(msg tea.Msg) (_ tea.Model, cmd tea.Cmd) {
	var alertCmd tea.Cmd
	var hadActiveAlert bool

	// Check if alert is active before updating (ESC will close it)
	hadActiveAlert = m.Alert.HasActiveAlert()

	// Delegate all messages to Alert first (for ticks and ESC)
	m, alertCmd = m.alertCmd(msg)

	// If alert was active and this is ESC, consume it (don't pass to views)
	if hadActiveAlert {
		if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "esc" {
			return m, alertCmd
		}
	}

	m.Logger.Info("AppModel.Update()", teaMsgAttrs(msg))

	switch msg := msg.(type) {
	case tea.KeyMsg:

		// When help visor is open, delegate ALL keys to it
		if m.helpVisor.IsOpen() {
			m.helpVisor, cmd = m.helpVisor.Update(msg)
			return m, cmd
		}

		// Global keys (always work)
		switch {
		case key.Matches(msg, m.Keys.Help):
			// Open help visor
			m.helpVisor = m.helpVisor.Open(m.keyRegistry.ByCategory())
			return m, nil

		case key.Matches(msg, m.Keys.Quit):
			// Only quit at top level (CommitTargetUI), not in drill-down views
			if m.viewStack != nil && m.viewStack.Depth() == 1 {
				cmd = tea.Quit
			}
		case key.Matches(msg, m.Keys.ForceQuit):
			// Ctrl+C always quits (emergency exit)
			cmd = tea.Quit
		case key.Matches(msg, m.Keys.RefreshData):
			// Refresh caches (Ctrl+R)
			cmd = m.Init()

		case key.Matches(msg, m.Keys.Verify):
			// Only allow verification from views that provide module info (FileIntentUI)
			if m.viewStack != nil && m.viewStack.Current() != nil {
				if _, ok := m.viewStack.Current().(ModuleInfoProvider); ok {
					cmd = m.startVerification()
				}
			}

		case key.Matches(msg, m.Keys.ViewVerification):
			// Re-view last verification output
			if m.verifyModal.HasLastResult() {
				m.verifyModal = m.verifyModal.ShowLastOutput()
			}
		}

	case verifyStartMsg:
		// Check for cached verification first
		state, isFresh, cachedResult := m.checkVerificationCache(msg.moduleInfo)
		if state != nil && isFresh && state.Passed {
			// Fresh passing verification exists - show cached result
			m.Logger.Info("verifyStartMsg: using cached verification",
				"module", msg.moduleInfo.Name,
				"passed", state.Passed)
			m.verifyModal = m.verifyModal.SetSize(m.Width, m.Height)
			m.verifyModal = m.verifyModal.ShowCachedResult(msg.moduleInfo, cachedResult)
		} else {
			// No cache, stale cache, or failed - run fresh verification
			m.Logger.Info("verifyStartMsg: running fresh verification",
				"module", msg.moduleInfo.Name,
				"has_cache", state != nil,
				"is_fresh", isFresh)
			m.verifyModal = m.verifyModal.SetSize(m.Width, m.Height)
			m.verifyModal = m.verifyModal.Start(msg.moduleInfo)
			cmd = m.cmds.startVerifyCmd(m.verifyModal.CancelContext(), msg.moduleInfo, m.repoConfig)
		}

	case verifyRerunMsg:
		// Force re-run verification (ignore cache)
		m.Logger.Info("verifyRerunMsg: forcing fresh verification",
			"module", msg.moduleInfo.Name)
		m.verifyModal = m.verifyModal.SetSize(m.Width, m.Height)
		m.verifyModal = m.verifyModal.Start(msg.moduleInfo)
		cmd = m.cmds.startVerifyCmd(m.verifyModal.CancelContext(), msg.moduleInfo, m.repoConfig)

	case verifyChannelMsg:
		// Store channel and start listening
		m.verifyCh = msg.ch
		cmd = m.cmds.listenVerifyCmd(m.verifyCh)

	case verifyOutputLineMsg:
		// Stream a single output line to the modal
		m.verifyModal = m.verifyModal.AddOutputLine(msg.toolName, msg.line)
		cmd = m.cmds.listenVerifyCmd(m.verifyCh)

	case verifyToolDoneMsg:
		// A tool finished — add its result and keep listening
		m.verifyModal = m.verifyModal.AddToolResult(msg.toolResult)
		cmd = m.cmds.listenVerifyCmd(m.verifyCh)

	case verifyProgressMsg:
		// Legacy streaming progress (kept for compatibility)
		m.verifyModal = m.verifyModal.AddToolResult(msg.toolResult)

	case verifyCompleteMsg:
		// Verification completed — modal shows results
		m.verifyCh = nil
		m.verifyModal = m.verifyModal.Complete(msg.result)

		// Save verification state with file hash
		m.saveVerificationState(msg.moduleInfo, msg.result)

	case verifyErrorMsg:
		// Verification error
		m.verifyCh = nil
		m.verifyModal = m.verifyModal.Close()
		cmd = m.Alert.NewAlertCmd(bubbleup.ErrorKey, fmt.Sprintf("Verification error: %v", msg.err))

	case verifyCancelMsg:
		// Verification cancelled
		m.verifyModal = m.verifyModal.Close()
		cmd = m.Alert.NewAlertCmd(bubbleup.InfoKey, "Verification cancelled")

	case verifyContinueToReviewMsg:
		// User wants to continue to review after successful verification
		// Get module info from the current view if it's a ModuleInfoProvider
		if m.viewStack != nil && m.viewStack.Current() != nil {
			if mip, ok := m.viewStack.Current().(ModuleInfoProvider); ok {
				modInfo := mip.ModuleInfo()
				cmd = func() tea.Msg {
					return DrillDownMsg{
						Selector:     BatchAssignmentUI,
						RepoRoot:     dt.DirPath(modInfo.RepoRoot),
						ModulePath:   string(modInfo.RelPath),
						Breadcrumb:   Breadcrumb{Text: "Commit Review"},
						IsVerified: true, // Verified!
					}
				}
			}
		}

	case onErrorMsg:
		switch {
		case m.viewStack != nil && m.viewStack.Current() != nil:
			cmd = m.Alert.NewAlertCmd(bubbleup.ErrorKey,
				fmt.Sprintf("ERROR: %s, %v", msg.msg, msg.err),
			)
		default:
			m.Writer.Errorf("ERROR: %s =? %s", msg.msg, msg.err.Error())
			os.Exit(1)
		}

	case onInfoMsg:
		cmd = m.Alert.NewAlertCmd(bubbleup.InfoKey, msg.msg)

	case tea.WindowSizeMsg:
		// Update AppModel dimensions
		m.Width = msg.Width
		m.Height = msg.Height
		// Update status bar width
		m.statusBar = m.statusBar.SetSize(msg.Width - 1) // -1 for leading space prepended in View()
		// Update help visor dimensions
		m.helpVisor = m.helpVisor.SetSize(msg.Width, msg.Height)
		// Update verification modal
		m.verifyModal = m.verifyModal.SetSize(m.Width, m.Height)
		// After dimensions are set, request view creation if not yet created
		if m.viewStack == nil {
			cmd = m.cmds.requestCreateViewCmd()
		} else {
			cmd = m.cmds.requestScreenDimensionsCmd(m.Width, m.Height)
		}

	case bootstrapMsg:
		var err error
		m, cmd, err = m.bootstrap()
		if err != nil {
			cmd = m.cmds.onErrorCmd("Bootstrap failed", err)
			goto end
		}

	case createViewMsg:
		var err error
		m, cmd, err = m.createView()
		if err != nil {
			cmd = m.cmds.onErrorCmd("Failed to create view", err)
			goto end
		}

	case loadCommitPlanMsg:
		cmd = m.cmds.loadCommitPlanCmd(m.UserRepo.Root, gomcfg.CommitPlanV1Args{
			CommitScope: m.CommitScope,
			ModulePath:  m.modulePath,
		})

	case toggleCommitScopeMsg:
		// Toggle between module and repo scope
		switch m.CommitScope {
		case gomion.ModuleScope:
			m.CommitScope = gomion.RepoScope
		case gomion.RepoScope:
			m.CommitScope = gomion.ModuleScope
		}
		m.Logger.Info("AppModel: toggled commit scope", "new_scope", m.CommitScope)
		// Rebuild viewStack with new scope (reinitialize from scratch)
		cmd = m.Init()

	case saveCommitPlanMsg:
		// Viewer-initiated save - use the service
		m.Logger.Info("AppModel: received saveCommitPlanMsg",
			"repo_root", msg.repoRoot,
			"module_path", msg.modRelPath)
		if msg.repoRoot == "" {
			m.Logger.Error("AppModel: saveCommitPlanMsg missing repoRoot")
			goto end
		}
		cmd = m.commitPlans.Save(msg.repoRoot, msg.modRelPath, msg.showAlert)

	case requestDebouncedSaveMsg:
		// Increment sequence to invalidate any pending debounced saves
		m.saveSeq++
		seq := m.saveSeq
		repoRoot := msg.repoRoot
		modRelPath := msg.modRelPath
		debounce := m.saveDebounce
		cmd = func() tea.Msg {
			time.Sleep(debounce)
			return debouncedSaveMsg{
				repoRoot:   repoRoot,
				modRelPath: modRelPath,
				sequence:   seq,
			}
		}

	case debouncedSaveMsg:
		// Only save if sequence matches (not superseded by newer request)
		if msg.sequence == m.saveSeq {
			cmd = m.commitPlans.Save(msg.repoRoot, msg.modRelPath, false)
		}

	case commitPlanSavedMsg:
		// Save completed - show alert if requested
		if msg.showAlert {
			cmd = m.Alert.NewAlertCmd(bubbleup.InfoKey, "Commit plan saved")
		}

	case applyIgnoresCompleteMsg:
		// Apply ignore/exclude completed - show success alert
		cmd = m.Alert.NewAlertCmd(bubbleup.InfoKey, msg.message)

	//case directoryMetaLoadedMsg:
	//
	//	// Create directory table
	//	m.dirMetaLoaded[msg.relDirPath] = struct{}{}
	//
	//	cmd = m.cmds.requestReloadTableCmd(msg.relDirPath, msg.childFiles)
	//
	case loadDirectoryViewMsg:

		// Double-check if already loaded (second line of defense, in case of race)
		_, loaded := m.dirMetaLoaded[msg.relDirPath]
		if loaded {
			// Already loaded, skip
			goto end
		}

		// Trigger table reload
		cmd = m.cmds.requestReloadTableCmd(msg.relDirPath, msg.childFiles)

	case DrillDownMsg:
		// Handle drill-down navigation
		if m.viewStack == nil {
			goto end
		}
		var err error
		cmd, err = m.handleDrillDown(msg)
		if err != nil {
			m.Logger.Error("Failed to drill down", "error", err)
			m.cmds.onErrorCmd("Failed to drill down", err)
		}

	case DrillUpMsg:
		// Handle drill-up navigation
		if m.viewStack != nil && m.viewStack.CanDrillUp() {
			var err error
			cmd, err = m.viewStack.Pop()
			if err != nil {
				m.Logger.Error("Failed to drill up", "error", err)
				m.cmds.onErrorCmd("Failed to drill up", err)
			} else {
				// Register keys for the view we drilled back to
				if currentView := m.viewStack.Current(); currentView != nil {
					m = m.registerViewKeys(currentView)
				}
			}
		}

	default:
		// Just here to stop the linter from complaining
	}

end:
	// Update verification modal
	var verifyModalCmd tea.Cmd
	var viewStackCmd tea.Cmd

	// Track if modal was open before update (to consume key events)
	modalWasOpen := m.verifyModal.IsOpen()

	m.verifyModal, verifyModalCmd = m.verifyModal.Update(msg)

	// Only pass messages to view stack if no modal is open
	// This prevents key events (like ESC) from propagating through
	if _, isKey := msg.(tea.KeyMsg); isKey && modalWasOpen {
		// Modal consumed the key - don't pass to view stack
	} else {
		viewStackCmd = m.updateViewStack(msg)
	}

	return m, tea.Batch(cmd,
		viewStackCmd,
		alertCmd,
		verifyModalCmd,
	)
}

func (m AppModel) handleDrillDown(msg DrillDownMsg) (cmd tea.Cmd, err error) {
	var nextViewer UIViewer
	var cachedViewer UIViewer
	var cached bool
	var cacheKey string
	var ctx AppDrillDownContext

	if m.viewStack == nil {
		err = NewErr(ErrViewStackEmpty)
		goto end
	}

	// Build cache key: "UISelector:repoRoot::modulePath"
	cacheKey = fmt.Sprintf("%s:%s::%s", msg.Selector, msg.RepoRoot, msg.ModulePath)

	// Check cache first
	cachedViewer, cached = m.viewerCache[cacheKey]
	if cached {
		m.Logger.Info("Reusing cached UIViewer", "cache_key", cacheKey, "selector", msg.Selector)
		nextViewer = cachedViewer

		// Update verification state on cached viewer if it supports it
		if setter, ok := nextViewer.(VerifiedStateSetter); ok {
			m.Logger.Info("handleDrillDown: calling SetVerified on cached viewer",
				"isVerified", msg.IsVerified,
				"selector", msg.Selector)
			setter.SetVerified(msg.IsVerified)
		} else {
			m.Logger.Warn("handleDrillDown: cached viewer does not implement VerifiedStateSetter",
				"selector", msg.Selector)
		}
	} else {
		// Ask current viewer to create next viewer
		m.Logger.Info("Creating new UIViewer", "cache_key", cacheKey, "selector", msg.Selector)
		ctx = AppDrillDownContext{
			Context:     m.context,
			Logger:      m.Logger,
			Width:       m.Width,
			Height:      m.Height,
			CommitScope: m.CommitScope,
			UserRepo:    m.UserRepo,
			CommitPlans: m.commitPlans,
		}

		nextViewer, err = m.viewStack.Current().HandleDrillDown(msg, ctx)
		if err != nil {
			m.Logger.Error("Failed to create drill-down viewer", "error", err)
			cmd = m.Alert.NewAlertCmd(bubbleup.ErrorKey,
				fmt.Sprintf("Failed to drill down: %v", err))
			goto end
		}

		// Cache the new viewer
		m.viewerCache[cacheKey] = nextViewer
	}

	// Push to stack
	cmd, err = m.viewStack.Push(nextViewer, msg.Breadcrumb)
	if err != nil {
		m.Logger.Error("Failed to push view to stack", "error", err)
		cmd = m.Alert.NewAlertCmd(bubbleup.ErrorKey,
			fmt.Sprintf("Failed to push view: %v", err))
	}

	// Register keys for the new view
	m.registerViewKeys(nextViewer)

end:
	return cmd, err
}

// updateViewStack delegates messages to the current view in the ViewStack
func (m AppModel) updateViewStack(msg tea.Msg) (cmd tea.Cmd) {
	var model tea.Model

	if m.viewStack == nil || m.viewStack.Current() == nil {
		goto end
	}

	// Filter out messages that should not be delegated to views
	switch msg.(type) {
	case bootstrapMsg, createViewMsg, setCommitPlanMsg:
		goto end
	}

	// Delegate to current view in ViewStack
	model, cmd = m.viewStack.Current().Update(msg)
	// Update the current view in stack (BubbleTea models are immutable)
	m.viewStack.UpdateCurrent(model.(UIViewer))

end:
	return cmd
}

// View implements tea.Model - dispatches to view-specific renderers
func (m AppModel) View() string {
	var breadcrumbs string
	var mainView string
	var fullView string
	var currentView UIViewer

	// Check if ViewStack is initialized
	if m.viewStack == nil || m.viewStack.Current() == nil {
		return "Initializing..."
	}

	currentView = m.viewStack.Current()

	// Check if current view is ready to render
	if !currentView.CanView() {
		return "Loading..."
	}

	// Render breadcrumbs (always add newline to reserve space for alert overlay)
	trail := m.viewStack.Breadcrumbs()
	breadcrumbs = RenderBreadcrumbs(trail, m.Width)
	breadcrumbs = breadcrumbs + "\n" // Always add newline, even if empty

	// Render current view
	mainView = currentView.View()

	// Render status bar via bubblestatus.Model
	m.statusBar = m.statusBar.SetMenuItems(m.buildStatusBarMenuItems()).
		SetIndicators(m.buildStatusBarIndicators())
	statusBarStr := " " + m.statusBar.View()

	// Combine breadcrumbs + main view + status bar
	fullView = breadcrumbs + mainView + "\n" + statusBarStr

	// Overlay help visor if open
	if m.helpVisor.IsOpen() {
		fullView = m.helpVisor.OverlayOnView(fullView)
	}

	// Overlay verification modal if open
	if m.verifyModal.IsOpen() {
		fullView = m.verifyModal.OverlayModal(fullView)
	}

	// Overlay alert
	return m.Alert.Render(fullView)
}

// buildStatusBarMenuItems assembles menu items from app-level and current view.
func (m AppModel) buildStatusBarMenuItems() (items []bubblestatus.MenuItem) {
	// App-level first: [?] Menu
	items = append(items, bubblestatus.NewMenuItemFromBinding(m.Keys.Help, "Menu"))

	// Current view's dynamic items
	currentView := m.viewStack.Current()
	if currentView != nil {
		items = append(items, currentView.StatusMenuItems()...)
	}

	return items
}

// buildStatusBarIndicators assembles indicators from app-level and current view.
func (m AppModel) buildStatusBarIndicators() (indicators []bubblestatus.StatusIndicator) {
	// App-level verification indicator (before view indicators)
	switch m.verifyModal.State() {
	case VerifyStateRunning:
		indicators = append(indicators, bubblestatus.StatusIndicator{
			Text:  fmt.Sprintf("VERIFYING %d", m.verifyModal.OutputLineCount()),
			Style: lipgloss.NewStyle().Foreground(lipgloss.Color(YellowColor)).Bold(true),
		})
	case VerifyStateComplete:
		indicators = append(indicators, bubblestatus.StatusIndicator{
			Text:  "VERIFIED",
			Style: lipgloss.NewStyle().Foreground(lipgloss.Color(GreenColor)).Bold(true),
		})
	case VerifyStateFailed:
		indicators = append(indicators, bubblestatus.StatusIndicator{
			Text:  "VERIFY FAILED",
			Style: lipgloss.NewStyle().Foreground(lipgloss.Color(RedColor)).Bold(true),
		})
	}

	// Current view's indicators
	currentView := m.viewStack.Current()
	if currentView != nil {
		indicators = append(indicators, currentView.StatusIndicators()...)
	}
	return indicators
}


//func (m AppModel) CreateLayout() (model FileIntentModel, err error) {
//	// Ensure commit plan exists
//	if m.commitPlan == nil {
//		// TODO: If a commit plan does not exist here this is an error.
//		//  But to fix we need to rearchitect.
//		m.commitPlan = gompkg.NewCommitPlan(m.UserRepo.Root, 0)
//	}
//
//	var fs *gompkg.PlanFileset
//	// Get module plan pointer for current module
//	fs, err = m.commitPlan.FindPlanFileset(m.modulePath)
//	if err != nil {
//		goto end
//	}
//
//	model = NewFileIntentModel(FileIntentModelArgs{
//		Context:     m.context,
//		Logger:      m.Logger,
//		UserRepo:    m.UserRepo,
//		ModulePath:  m.modulePath,
//		CommitPlan:  m.commitPlan,
//		CommitScope: m.CommitScope,
//		Width:       m.Width,
//		Height:      m.Height,
//		PlanFileset: fs,
//	})
//end:
//	return model, err
//}

// bootstrap performs minimal initialization - just ensures logger is set
func (m AppModel) bootstrap() (_ AppModel, cmd tea.Cmd, err error) {
	// Universal initialization: ensure modulePath
	m, cmd = m.ensureModulePath()

	// Load repo config for verification settings
	m.loadRepoConfig()

	return m, cmd, err
}

// createView creates the ViewStack and initial view
// Called after dimensions are known (after WindowSizeMsg)
func (m AppModel) createView() (_ AppModel, cmd tea.Cmd, err error) {
	var scanDirs []string
	var targetModel CommitTargetModel
	var remoteURL dt.URL

	// Capture scan dirs for display
	config := m.Config.(*gompkg.Config)
	if config != nil && len(config.ScanDirs) > 0 {
		for _, dir := range config.ScanDirs {
			scanDirs = append(scanDirs, string(dir))
		}
	}
	scanDirs = append(scanDirs, string(m.UserRepo.Root))

	// Create CommitTargetModel (doesn't build tree yet)
	targetModel = NewCommitTargetModel(CommitTargetModelArgs{
		AppModel: &m,
		Width:    m.Width,
		Height:   m.Height,
		ScanDirs: scanDirs,
	})

	// Initialize (builds tree and path viewer)
	targetModel, err = targetModel.Initialize(config)
	if err != nil {
		m.Logger.Error("Failed to initialize commit target model", "error", err)
		goto end
	}

	remoteURL, err = m.UserRepo.CurrentRemoteURL()
	if err != nil {
		dir := m.UserRepo.Root
		m.Logger.Error("Failed to acquire remote URL for current repo", "dir", dir, "error", err)
		err = MsgErr(fmt.Sprintf("No remote Git URL for %s", dir))
		goto end
	}

	// Initialize ViewStack with CommitTargetModel
	m.viewStack = NewViewStack(&targetModel, Breadcrumb{Text: string(remoteURL)})

	// Register keys for the initial view
	m.registerViewKeys(&targetModel)

	// Trigger commit plan loading
	cmd = tea.Batch(
		m.cmds.requestCommitPlanCmd(),
		targetModel.Init(),
	)

end:
	return m, cmd, err
}

// updateFileIntents handles updates for file selection view
// Returns updated model and command (following BubbleTea's immutable Elm architecture)
//
//goland:noinspection GoAssignmentToReceiver
func (m AppModel) alertCmd(msg tea.Msg) (_ AppModel, cmd tea.Cmd) {
	alertModel, alertCmd := m.Alert.Update(msg)
	m.Alert = alertModel.(bubbleup.AlertModel)
	return m, alertCmd
}

// renderFileSelectionView renders the file selection view
func (m AppModel) renderFileSelectionView() string {
	var breadcrumbs string
	var mainView string
	var fullView string

	// Check if layout is initialized before delegating
	if !m.layout.CanView() {
		return "Initializing..."
	}

	// Render breadcrumbs if viewStack exists
	if m.viewStack != nil {
		trail := m.viewStack.Breadcrumbs()
		breadcrumbs = RenderBreadcrumbs(trail, m.Width)
		breadcrumbs = breadcrumbs + "\n"
	}

	// Delegate to current view for rendering
	if m.viewStack != nil && m.viewStack.Current() != nil {
		mainView = m.viewStack.Current().View()
	} else {
		// Fallback to legacy layout
		mainView = m.layout.View()
	}

	// Combine breadcrumbs + main view
	fullView = breadcrumbs + mainView

	// Overlay alert on top of all content (MUST be last)
	return m.Alert.Render(fullView)
}

// ensureModulePath ensures that modulePath will have a valid value
func (m AppModel) ensureModulePath() (_ AppModel, cmd tea.Cmd) {
	var err error
	if m.ModuleDir != m.UserRepo.Root {
		// Calculate relative path from repo root to module
		m.modulePath, err = m.ModuleDir.Rel(m.UserRepo.Root)
	}
	if err != nil {
		msg := fmt.Sprintf("Directory mismatch: Module (%s) vs Repo (%s); %v",
			m.ModuleDir,
			m.UserRepo.Root,
			err,
		)
		cmd = m.cmds.onInternalErrorCmd(msg, err)
	}
	return m, cmd
}

// startVerification starts the verification process for the current module
func (m AppModel) startVerification() tea.Cmd {
	var moduleInfo *goutils.ModuleInfo

	// Check if current view provides module info
	if m.viewStack != nil && m.viewStack.Current() != nil {
		if mip, ok := m.viewStack.Current().(ModuleInfoProvider); ok {
			moduleInfo = mip.ModuleInfo()
			m.Logger.Info("startVerification: using module info from current view",
				"moduleName", moduleInfo.Name,
				"moduleDir", moduleInfo.Dir)
			return m.cmds.requestVerifyCmd(moduleInfo)
		}
	}

	// Fall back to AppModel's module (original behavior)
	moduleInfo = goutils.NewModuleInfo(m.ModuleDir, m.modulePath, m.UserRepo.Root, "")
	m.Logger.Info("startVerification: using AppModel defaults",
		"moduleName", moduleInfo.Name,
		"moduleDir", moduleInfo.Dir)
	return m.cmds.requestVerifyCmd(moduleInfo)
}

// loadRepoConfig loads the repo configuration for verification settings
func (m AppModel) loadRepoConfig() {
	var err error
	m.repoConfig, err = gomcfg.LoadRepoConfigV1(m.context, m.UserRepo.Root)
	if err != nil {
		m.Logger.Warn("Failed to load repo config", "error", err)
		// Non-fatal - verification will use defaults
	}
}

// saveVerificationState saves verification results with file hash to commit-plan.json
func (m AppModel) saveVerificationState(moduleInfo *goutils.ModuleInfo, result *goutils.VerifyResult) {
	var modulePath string
	var repoRoot dt.DirPath
	var plan *gompkg.CommitPlan
	var exists bool
	var err error

	// Use moduleInfo's repo root (not AppModel's default repo)
	if moduleInfo != nil {
		repoRoot = dt.DirPath(moduleInfo.RepoRoot)
		modulePath = string(moduleInfo.RelPath)
	} else {
		repoRoot = m.UserRepo.Root
	}

	// Get commit plan from registry using the correct repo root
	plan, exists = m.commitPlans.plans[repoRoot]
	if !exists {
		m.Logger.Warn("saveVerificationState: no commit plan in registry",
			"repo_root", repoRoot)
		return
	}

	// Compute files hash from files marked for commit
	commitFiles := plan.GetFilesWithIntent(gomion.CommitIntent)
	filesHash := gompkg.ComputeStagingHash(commitFiles)

	// Convert tool results to config format
	toolResults := make([]gomcfg.ToolResultV1, len(result.Tools))
	for i, tr := range result.Tools {
		errStr := ""
		if tr.Error != nil {
			errStr = tr.Error.Error()
		}
		toolResults[i] = gomcfg.ToolResultV1{
			Name:     tr.Name,
			Command:  tr.Command,
			Status:   tr.Status.String(),
			Duration: tr.Duration.String(),
			Output:   tr.Output,
			Error:    errStr,
		}
	}

	// Convert to config layer and set verification state
	cfgPlan := plan.ToConfigV1()
	cfgPlan.SetVerificationState(modulePath, result.AllPassed, filesHash, toolResults)

	// Also update the runtime plan's verification state
	if plan.VerificationState == nil {
		plan.VerificationState = make(map[string]*gomcfg.VerificationStateV1)
	}
	plan.VerificationState[modulePath] = cfgPlan.GetVerificationState(modulePath)

	// Save the config to the correct repo
	err = cfgPlan.Save(repoRoot)
	if err != nil {
		m.Logger.Error("saveVerificationState: failed to save",
			"repo_root", repoRoot,
			"error", err)
		return
	}

	m.Logger.Info("saveVerificationState: saved verification state",
		"repo_root", repoRoot,
		"module_path", modulePath,
		"passed", result.AllPassed,
		"files_hash", filesHash)
}

// checkVerificationCache checks if there's a valid cached verification for the module.
// Returns the cached state, whether it's fresh (files haven't changed), and the cached result.
func (m AppModel) checkVerificationCache(moduleInfo *goutils.ModuleInfo) (state *gomcfg.VerificationStateV1, isFresh bool, result *goutils.VerifyResult) {
	var modulePath string
	var repoRoot dt.DirPath
	var plan *gompkg.CommitPlan
	var exists bool
	var currentHash string

	if moduleInfo != nil {
		repoRoot = dt.DirPath(moduleInfo.RepoRoot)
		modulePath = string(moduleInfo.RelPath)
	} else {
		repoRoot = m.UserRepo.Root
	}

	// Get commit plan from registry
	plan, exists = m.commitPlans.plans[repoRoot]
	if !exists {
		m.Logger.Debug("checkVerificationCache: no commit plan",
			"repo_root", repoRoot)
		return nil, false, nil
	}

	// Get cached state
	if plan.VerificationState == nil {
		return nil, false, nil
	}
	state = plan.VerificationState[modulePath]
	if state == nil {
		m.Logger.Debug("checkVerificationCache: no cached state",
			"module_path", modulePath)
		return nil, false, nil
	}

	// Compute current files hash
	commitFiles := plan.GetFilesWithIntent(gomion.CommitIntent)
	currentHash = gompkg.ComputeStagingHash(commitFiles)

	// Check if hash matches (files haven't changed)
	isFresh = state.FilesHash == currentHash

	m.Logger.Info("checkVerificationCache: found cached state",
		"module_path", modulePath,
		"passed", state.Passed,
		"is_fresh", isFresh,
		"cached_hash", state.FilesHash,
		"current_hash", currentHash)

	// Convert cached state back to VerifyResult for display
	if state.Passed || len(state.ToolResults) > 0 {
		result = &goutils.VerifyResult{
			Module:    dt.RelDirPath(modulePath),
			AllPassed: state.Passed,
			Tools:     make([]goutils.ToolResult, len(state.ToolResults)),
		}
		for i, tr := range state.ToolResults {
			var status goutils.ToolStatus
			switch tr.Status {
			case "passed":
				status = goutils.StatusPassed
			case "failed":
				status = goutils.StatusFailed
			case "skipped":
				status = goutils.StatusSkipped
			default:
				status = goutils.StatusPending
			}
			result.Tools[i] = goutils.ToolResult{
				Name:    tr.Name,
				Command: tr.Command,
				Status:  status,
				Output:  tr.Output,
			}
			if tr.Duration != "" {
				result.Tools[i].Duration, _ = time.ParseDuration(tr.Duration)
			}
		}
	}

	return state, isFresh, result
}
