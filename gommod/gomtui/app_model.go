package gomtui

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teacrumbs"
	"github.com/mikeschinkel/go-tealeaves/teaguide"
	"github.com/mikeschinkel/go-tealeaves/teahelp"
	"github.com/mikeschinkel/go-tealeaves/tealayout"
	"github.com/mikeschinkel/go-tealeaves/teamodal"
	"github.com/mikeschinkel/go-tealeaves/teanotify"
	"github.com/mikeschinkel/go-tealeaves/teastatus"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gogit"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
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

	// Multi-view navigation
	viewStack *tealayout.StackLayoutModel // nil until first view is ready

	// File Selection View state (legacy - will be replaced by viewStack)
	layout FileIntentModel

	// Takes View state
	Takes      *gomcfg.PlanTakes
	ActiveTake int // 1-based index

	// ChangeSets state
	ActiveCS   int // Active ChangeSet index (1-based)
	ChangeSets []*ChangeSet

	dirMetaLoaded map[dt.RelDirPath]struct{} // Track when a directory has had its file meta loaded

	// Notification system
	Notify           teanotify.NotifyModel // Notification overlay for status notifications
	TransitionNotify teanotify.NotifyModel // Centered notification for loading transitions

	// Verification modal
	verifyModel VerifyModel          // Verification progress/results modal
	verifyCh    <-chan tea.Msg       // Channel for streaming verification messages
	repoConfig  *gomcfg.RepoConfigV1 // Repo config for verification settings

	// Replace directive management
	replaceConfirmModal ReplaceConfirmModal              // Confirmation modal for replace removal
	replaceBackups      map[string]*gompkg.ReplaceBackup // Per-module backups keyed by module dir

	// Push workflow
	pushModal PushModal // Push confirmation modal (code and tags)

	// Dependency cascade
	cascadeModal CascadeModal // Cascade selection modal (update dependents after tag+push)

	// Require version check
	requireCheckModal RequireCheckModal // Require version freshness check modal

	// Workflow guide overlay
	guide teaguide.GuideModel

	// Status bar
	statusBar teastatus.StatusBarModel

	// Help system (KeyRegistry)
	keyRegistry *teautils.KeyRegistry
	helpVisor   teahelp.HelpVisorModel // Stateful help visor with paging

	// Centralized auto-save debouncing
	saveSeq      int           // Sequence number for debouncing
	saveDebounce time.Duration // 3 seconds default

	// Theming
	palette GomionPalette
	theme   teautils.Theme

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
	pal := GomionPalette{
		System: teautils.AdaptiveSystemPalette(nil),
		App:    DefaultGomionColors(),
	}
	theme := teautils.NewTheme(pal.System)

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
		palette:       pal,
		theme:         theme,
		statusBar:     teastatus.NewStatusBarModel().WithTheme(theme),
		keyRegistry:   teautils.NewKeyRegistry(),
		helpVisor:     teahelp.NewHelpVisorModel().WithTheme(theme),
		saveDebounce:  3 * time.Second,
		Notify: teanotify.NewNotifyModel(teanotify.NotifyOpts{
			Width:            50,
			Duration:         3 * time.Second,
			MinWidth:         10,
			UseUnicodePrefix: true,
			AllowEscToClose:  true,
			Position:         teanotify.TopRightPosition,
		}).WithTheme(theme),
		TransitionNotify: teanotify.NewNotifyModel(teanotify.NotifyOpts{
			Width:            40,
			Duration:         5 * time.Second,
			MinWidth:         10,
			UseUnicodePrefix: true,
			NoAnimation:      true,
			Position:         teanotify.CenterPosition,
		}).WithTheme(theme),
		verifyModel:         NewVerifyModel(&VerifyModelArgs{Logger: args.Logger, Palette: pal}),
		replaceConfirmModal: NewReplaceConfirmModal(pal),
		replaceBackups:      make(map[string]*gompkg.ReplaceBackup),
		pushModal:           NewPushModal(pal),
		cascadeModal:        NewCascadeModal(pal),
		requireCheckModal:   NewRequireCheckModal(pal),
		guide:               teaguide.NewGuideModel(),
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

// AppColors returns the domain-specific color palette.
func (m AppModel) AppColors() GomionColors { return m.palette.App }

// Theme returns the UI theme derived from the system palette.
func (m AppModel) Theme() teautils.Theme { return m.theme }

// registerAppKeys registers app-level key bindings (for initial setup)
func (m AppModel) registerAppKeys() AppModel {
	m = m.registerAppKeysFirst()
	m = m.registerAppKeysLast()
	return m
}

// registerAppKeysFirst registers high-priority app keys (shown before view keys)
func (m AppModel) registerAppKeysFirst() AppModel {
	m.keyRegistry.MustRegisterMany([]teautils.KeyMeta{
		{
			ID:             teautils.MustParseKeyIdentifier("app.help"),
			Binding:        m.Keys.Help,
			StatusBar:      true, // Always visible
			StatusBarLabel: "Menu",
			HelpModal:      true,
			Category:       "System",
			HelpText:       "Toggle this help screen",
		},
		{
			ID:             teautils.MustParseKeyIdentifier("app.guide"),
			Binding:        m.Keys.Guide,
			StatusBar:      true,
			StatusBarLabel: "Guide",
			HelpModal:      true,
			Category:       "System",
			HelpText:       "Open workflow guide (what's next)",
		},
	})
	return m
}

// registerAppKeysLast registers lower-priority app keys (shown after view keys)
func (m AppModel) registerAppKeysLast() AppModel {
	m.keyRegistry.MustRegisterMany([]teautils.KeyMeta{
		// Note: Quit is registered by CommitTarget view (only valid at top level)
		{
			ID:        teautils.MustParseKeyIdentifier("app.refresh"),
			Binding:   m.Keys.RefreshData,
			StatusBar: false,
			HelpModal: true,
			Category:  "System",
			HelpText:  "Refresh cached data",
		},
		{
			ID:        teautils.MustParseKeyIdentifier("app.view-verification"),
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
func (m AppModel) registerViewKeys(view StackViewer) AppModel {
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
		m.Notify.Init(),
	)
}

// Update implements tea.Model - dispatches to view-specific update handlers
//
//goland:noinspection GoAssignmentToReceiver
func (m AppModel) Update(msg tea.Msg) (_ tea.Model, cmd tea.Cmd) {
	var notifyCmd tea.Cmd
	var hadActiveNotice bool

	// Check if notice is active before updating (ESC will close it)
	hadActiveNotice = m.Notify.HasActiveNotice()

	// Delegate all messages to Notify first (for ticks and ESC)
	m, notifyCmd = m.notifyCmd(msg)

	// If notice was active and this is ESC, consume it (don't pass to views)
	if hadActiveNotice {
		if keyMsg, ok := msg.(tea.KeyPressMsg); ok && keyMsg.String() == "esc" {
			return m, notifyCmd
		}
	}

	m.Logger.Info("AppModel.Update()", teaMsgAttrs(msg))

	switch msg := msg.(type) {
	case tea.KeyPressMsg:

		// When require check modal is open, delegate keys to it
		if m.requireCheckModal.IsOpen() {
			m.requireCheckModal, cmd = m.requireCheckModal.Update(msg)
			return m, tea.Batch(notifyCmd, cmd)
		}

		// When cascade modal is open, delegate keys to it
		if m.cascadeModal.IsOpen() {
			m.cascadeModal, cmd = m.cascadeModal.Update(msg)
			return m, tea.Batch(notifyCmd, cmd)
		}

		// When push modal is open, delegate keys to it
		if m.pushModal.IsOpen() {
			m.pushModal, cmd = m.pushModal.Update(msg)
			return m, tea.Batch(notifyCmd, cmd)
		}

		// When replace confirmation modal is open, delegate keys to it
		if m.replaceConfirmModal.IsOpen() {
			m.replaceConfirmModal, cmd = m.replaceConfirmModal.Update(msg)
			return m, tea.Batch(notifyCmd, cmd)
		}

		// When help visor is open, delegate ALL keys to it
		if m.helpVisor.IsOpen() {
			m.helpVisor, cmd = m.helpVisor.Update(msg)
			return m, cmd
		}

		// When guide overlay is open, delegate keys to it
		if m.guide.IsOpen() {
			var guideModel tea.Model
			guideModel, cmd = m.guide.Update(msg)
			m.guide = guideModel.(teaguide.GuideModel)
			return m, tea.Batch(notifyCmd, cmd)
		}

		// Global keys (always work)
		switch {
		case key.Matches(msg, m.Keys.Help):
			// Open help visor
			m.helpVisor = m.helpVisor.Open(m.keyRegistry.ByCategory())
			return m, nil

		case key.Matches(msg, m.Keys.Guide):
			if !m.guide.IsOpen() {
				m.guide = m.guide.SetSize(m.Width, m.Height)
				guideData := m.buildGuideData()
				m.guide, _ = m.guide.Open(guideData)
			}
			return m, notifyCmd

		case key.Matches(msg, m.Keys.Quit):
			// Only quit at top level (CommitTargetUI), not in drill-down views
			if m.viewStack != nil && m.viewStack.Depth() == 1 {
				// Restore all replace backups before quitting
				m = m.restoreAllReplaceBackups()
				cmd = tea.Quit
			}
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
			if m.verifyModel.HasLastResult() {
				m.verifyModel = m.verifyModel.ShowLastOutput()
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
			m.verifyModel = m.verifyModel.SetSize(m.Width, m.Height)
			m.verifyModel = m.verifyModel.ShowCachedResult(msg.moduleInfo, cachedResult)
		} else {
			// Check for external replaces before starting verification
			cmd = m.checkExternalReplacesBeforeVerify(msg.moduleInfo)
		}

	case verifyRerunMsg:
		// Force re-run verification (ignore cache)
		// Check for external replaces before starting verification
		cmd = m.checkExternalReplacesBeforeVerify(msg.moduleInfo)

	case replaceCheckMsg:
		// External replaces found — show confirmation or auto-proceed
		if m.repoConfig != nil && m.repoConfig.AutoRemoveExternalReplaces {
			// Auto-confirmed: remove replaces and start verification
			m.Logger.Info("replaceCheckMsg: auto-removing external replaces",
				"module", msg.moduleInfo.Name,
				"count", len(msg.externalReplaces))
			cmd = m.removeReplacesAndVerify(msg.moduleInfo)
		} else {
			// Show confirmation modal
			m.replaceConfirmModal = m.replaceConfirmModal.SetSize(m.Width, m.Height)
			m.replaceConfirmModal = m.replaceConfirmModal.Open(msg.moduleInfo, msg.modulePath, msg.externalReplaces)
		}

	case replaceConfirmedMsg:
		switch msg.action {
		case replaceActionCancel:
			m.Logger.Info("replaceConfirmedMsg: cancelled")
		case replaceActionAlwaysReplace:
			// Save auto-remove preference and proceed
			m.Logger.Info("replaceConfirmedMsg: always replace — saving config")
			if m.repoConfig == nil {
				m.repoConfig = gomcfg.NewRepoConfigV1()
			}
			m.repoConfig.AutoRemoveExternalReplaces = true
			_ = gomcfg.SaveRepoConfigV1(m.Context(), m.UserRepo.Root, m.repoConfig)
			cmd = m.removeReplacesAndVerify(msg.moduleInfo)
		case replaceActionReplace:
			cmd = m.removeReplacesAndVerify(msg.moduleInfo)
		}

	case replaceRemovedMsg:
		// Replaces removed — store backup and start verification
		m.replaceBackups[string(msg.moduleInfo.Dir)] = msg.backup
		m.Logger.Info("replaceRemovedMsg: starting verification",
			"module", msg.moduleInfo.Name,
			"removed", len(msg.backup.RemovedReplaces))
		m.verifyModel = m.verifyModel.SetSize(m.Width, m.Height)
		m.verifyModel = m.verifyModel.Start(m.Context(), msg.moduleInfo)
		cmd = m.cmds.startVerifyCmd(m.verifyModel.CancelContext(), msg.moduleInfo, m.repoConfig)

	case replaceRemoveErrorMsg:
		m.Logger.Error("replaceRemoveErrorMsg", "error", msg.err)
		cmd = m.Notify.NewNotifyCmd(teanotify.ErrorKey,
			fmt.Sprintf("Failed to remove replaces: %v", msg.err))

	case pushOfferMsg:
		// Construct moduleInfo if not provided (e.g. from batch model)
		if msg.moduleInfo == nil && msg.repoRoot != "" {
			moduleDir := dt.DirPath(path.Join(string(msg.repoRoot), string(msg.modulePath)))
			msg.moduleInfo = goutils.NewModuleInfo(moduleDir, msg.modulePath, msg.repoRoot, "")
		}
		// After commit — offer to push
		if m.repoConfig != nil && m.repoConfig.AutoPushAfterCommit {
			// Auto-push
			m.Logger.Info("pushOfferMsg: auto-pushing after commit")
			cmd = m.executePush(msg.moduleInfo, msg.repoRoot)
		} else {
			m.pushModal = m.pushModal.SetSize(m.Width, m.Height)
			m.pushModal = m.pushModal.OpenForCode(msg.moduleInfo, msg.repoRoot)
		}

	case pushConfirmedMsg:
		switch msg.action {
		case pushActionNotNow:
			m.Logger.Info("pushConfirmedMsg: not now")
		case pushActionAlwaysPush:
			m.Logger.Info("pushConfirmedMsg: always push — saving config")
			if m.repoConfig == nil {
				m.repoConfig = gomcfg.NewRepoConfigV1()
			}
			m.repoConfig.AutoPushAfterCommit = true
			if err := gomcfg.SaveRepoConfigV1(m.Context(), m.UserRepo.Root, m.repoConfig); err != nil {
				m.Logger.Error("failed to save repo config", "error", err)
			}
			cmd = m.executePush(msg.moduleInfo, msg.repoRoot)
		case pushActionPush:
			cmd = m.executePush(msg.moduleInfo, msg.repoRoot)
		}

	case pushCompleteMsg:
		m.Logger.Info("pushCompleteMsg: push succeeded", "output", msg.output)
		cmd = m.Notify.NewNotifyCmd(teanotify.InfoKey, "Pushed to remote successfully")

	case pushErrorMsg:
		m.Logger.Error("pushErrorMsg", "error", msg.err)
		cmd = m.Notify.NewNotifyCmd(teanotify.ErrorKey,
			fmt.Sprintf("Push failed: %v", msg.err))

	case tagPushOfferMsg:
		// After tagging — offer to push tags
		if m.repoConfig != nil && m.repoConfig.AutoPushAfterTag {
			// Auto-push tags
			if msg.codeIsPushed {
				cmd = m.executePushTags(msg.moduleInfo, msg.repoRoot, msg.tagVersion)
			} else {
				cmd = m.executePushAll(msg.moduleInfo, msg.repoRoot, msg.tagVersion)
			}
		} else {
			m.pushModal = m.pushModal.SetSize(m.Width, m.Height)
			m.pushModal = m.pushModal.OpenForTags(msg.moduleInfo, msg.repoRoot, msg.codeIsPushed, "", msg.tagVersion)
		}

	case tagPushConfirmedMsg:
		switch msg.action {
		case pushActionNotNow:
			m.Logger.Info("tagPushConfirmedMsg: not now")
		case pushActionAlwaysPush:
			m.Logger.Info("tagPushConfirmedMsg: always push tags — saving config")
			if m.repoConfig == nil {
				m.repoConfig = gomcfg.NewRepoConfigV1()
			}
			m.repoConfig.AutoPushAfterTag = true
			if err := gomcfg.SaveRepoConfigV1(m.Context(), m.UserRepo.Root, m.repoConfig); err != nil {
				m.Logger.Error("failed to save repo config", "error", err)
			}
			if msg.pushCodeToo {
				cmd = m.executePushAll(msg.moduleInfo, msg.repoRoot, msg.tagVersion)
			} else {
				cmd = m.executePushTags(msg.moduleInfo, msg.repoRoot, msg.tagVersion)
			}
		case pushActionPush:
			if msg.pushCodeToo {
				cmd = m.executePushAll(msg.moduleInfo, msg.repoRoot, msg.tagVersion)
			} else {
				cmd = m.executePushTags(msg.moduleInfo, msg.repoRoot, msg.tagVersion)
			}
		}

	case tagPushCompleteMsg:
		m.Logger.Info("tagPushCompleteMsg: tag push succeeded", "output", msg.output)
		// Notify success and check for dependents to cascade update
		notifyCmd := m.Notify.NewNotifyCmd(teanotify.InfoKey, "Tags pushed to remote successfully")
		if msg.modulePath != "" && msg.tagVersion != "" {
			cascadeCmd := m.checkDependentsCascade(msg.modulePath, msg.tagVersion)
			cmd = tea.Batch(notifyCmd, cascadeCmd)
		} else {
			cmd = notifyCmd
		}

	case tagPushErrorMsg:
		m.Logger.Error("tagPushErrorMsg", "error", msg.err)
		cmd = m.Notify.NewNotifyCmd(teanotify.ErrorKey,
			fmt.Sprintf("Tag push failed: %v", msg.err))

	case cascadeFoundMsg:
		if len(msg.updates) == 0 {
			m.Logger.Info("cascadeFoundMsg: no dependents found")
		} else {
			m.Logger.Info("cascadeFoundMsg: dependents found", "count", len(msg.updates))
			m.cascadeModal = m.cascadeModal.SetSize(m.Width, m.Height)
			m.cascadeModal = m.cascadeModal.Open(msg.updates)
		}

	case cascadeSelectedMsg:
		if len(msg.selected) == 0 {
			m.Logger.Info("cascadeSelectedMsg: user skipped cascade")
		} else {
			m.Logger.Info("cascadeSelectedMsg: applying updates", "count", len(msg.selected))
			cmd = m.applyCascadeUpdates(msg.selected)
		}

	case cascadeCompleteMsg:
		m.Logger.Info("cascadeCompleteMsg: cascade done", "updated", msg.updated)
		cmd = m.Notify.NewNotifyCmd(teanotify.InfoKey,
			fmt.Sprintf("Updated %d dependent module(s)", msg.updated))

	case cascadeErrorMsg:
		m.Logger.Error("cascadeErrorMsg", "error", msg.err)
		cmd = m.Notify.NewNotifyCmd(teanotify.ErrorKey,
			fmt.Sprintf("Cascade update failed: %v", msg.err))

	case requireCheckStartMsg:
		m.Logger.Info("requireCheckStartMsg: checking require versions")
		cmd = m.runRequireCheck(msg.moduleInfo)

	case requireCheckCompleteMsg:
		if msg.summary != nil && msg.summary.HasUpdates {
			m.Logger.Info("requireCheckCompleteMsg: stale requires found",
				"count", len(msg.summary.Results))
			m.requireCheckModal = m.requireCheckModal.SetSize(m.Width, m.Height)
			m.requireCheckModal = m.requireCheckModal.Open(msg.summary.Results)
		} else {
			m.Logger.Info("requireCheckCompleteMsg: all requires up to date")
			// Proceed directly to batch assignment
			cmd = m.proceedToBatchAssignment(msg.moduleInfo)
		}

	case requireCheckErrorMsg:
		m.Logger.Error("requireCheckErrorMsg", "error", msg.err)
		// On error, proceed to batch assignment anyway (advisory check)
		cmd = m.Notify.NewNotifyCmd(teanotify.ErrorKey,
			fmt.Sprintf("Require check failed: %v", msg.err))
		if m.viewStack != nil && m.viewStack.Current() != nil {
			if mip, ok := m.viewStack.Current().(ModuleInfoProvider); ok {
				modInfo := mip.ModuleInfo()
				proceedCmd := m.proceedToBatchAssignment(modInfo)
				cmd = tea.Batch(cmd, proceedCmd)
			}
		}

	case requireCheckSelectedMsg:
		if m.viewStack == nil || m.viewStack.Current() == nil {
			break
		}
		mip, ok := m.viewStack.Current().(ModuleInfoProvider)
		if !ok {
			break
		}
		modInfo := mip.ModuleInfo()
		if msg.cancelled {
			m.Logger.Info("requireCheckSelectedMsg: user cancelled")
			// Do nothing — return to where they were
		} else if len(msg.selected) == 0 {
			m.Logger.Info("requireCheckSelectedMsg: user skipped require updates")
			cmd = m.proceedToBatchAssignment(modInfo)
		} else {
			m.Logger.Info("requireCheckSelectedMsg: applying updates",
				"count", len(msg.selected), "needsReverify", msg.needsReverify)
			cmd = m.applyRequireUpdates(msg.selected, msg.needsReverify, modInfo)
		}

	case teaguide.ActionSelectedMsg:
		cmd = m.dispatchGuideAction(msg.ActionKey)

	case teaguide.GuideDismissedMsg:
		// Guide dismissed without action — no-op

	case teamodal.ChoiceSelectedMsg:
		// Handle single-item require check modal responses
		if m.requireCheckModal.IsOpen() && m.requireCheckModal.isSingleItem() {
			m.requireCheckModal = m.requireCheckModal.Close()
			if m.viewStack == nil || m.viewStack.Current() == nil {
				break
			}
			mip, ok := m.viewStack.Current().(ModuleInfoProvider)
			if !ok {
				break
			}
			modInfo := mip.ModuleInfo()
			r := m.requireCheckModal.results[0]
			switch msg.OptionID {
			case requireCheckOptionUpdate:
				m.Logger.Info("ChoiceSelectedMsg: updating single require",
					"path", r.RequirePath, "needsReverify", r.NeedsReverify)
				cmd = m.applyRequireUpdates(
					[]gompkg.RequireCheckResult{r}, r.NeedsReverify, modInfo,
				)
			case requireCheckOptionSkip:
				m.Logger.Info("ChoiceSelectedMsg: skipping require update")
				cmd = m.proceedToBatchAssignment(modInfo)
			case requireCheckOptionCancel:
				m.Logger.Info("ChoiceSelectedMsg: user cancelled")
			}
		}

	case teamodal.ChoiceCancelledMsg:
		// Handle Esc in single-item require check modal
		if m.requireCheckModal.IsOpen() && m.requireCheckModal.isSingleItem() {
			m.requireCheckModal = m.requireCheckModal.Close()
			m.Logger.Info("ChoiceCancelledMsg: user cancelled require check")
		}

	case teamodal.MultiSelectButtonPressedMsg[gompkg.CascadeUpdate]:
		// Route cascade multi-select result through wrapper for translation
		if m.cascadeModal.IsOpen() {
			m.cascadeModal, cmd = m.cascadeModal.Update(msg)
		}

	case teamodal.MultiSelectButtonPressedMsg[gompkg.RequireCheckResult]:
		// Route require check multi-select result through wrapper for translation
		if m.requireCheckModal.IsOpen() {
			m.requireCheckModal, cmd = m.requireCheckModal.Update(msg)
		}

	case teamodal.MultiSelectCancelledMsg:
		// Route multi-select cancellation to whichever modal is open
		if m.cascadeModal.IsOpen() {
			m.cascadeModal, cmd = m.cascadeModal.Update(msg)
		} else if m.requireCheckModal.IsOpen() {
			m.requireCheckModal, cmd = m.requireCheckModal.Update(msg)
		}

	case verifyStartDirectMsg:
		// Start verification directly (no replace check needed)
		m.Logger.Info("verifyStartDirectMsg: running verification",
			"module", msg.moduleInfo.Name)
		m.verifyModel = m.verifyModel.SetSize(m.Width, m.Height)
		m.verifyModel = m.verifyModel.Start(m.Context(), msg.moduleInfo)
		cmd = m.cmds.startVerifyCmd(m.verifyModel.CancelContext(), msg.moduleInfo, m.repoConfig)

	case verifyChannelMsg:
		// Store channel and start listening
		m.verifyCh = msg.ch
		cmd = m.cmds.listenVerifyCmd(m.verifyCh)

	case verifyOutputLineMsg:
		// Stream a single output line to the modal
		m.verifyModel = m.verifyModel.AddOutputLine(msg.toolName, msg.line)
		cmd = m.cmds.listenVerifyCmd(m.verifyCh)

	case verifyToolDoneMsg:
		// A tool finished — add its result and keep listening
		m.verifyModel = m.verifyModel.AddToolResult(msg.toolResult)
		cmd = m.cmds.listenVerifyCmd(m.verifyCh)

	case verifyProgressMsg:
		// Legacy streaming progress (kept for compatibility)
		m.verifyModel = m.verifyModel.AddToolResult(msg.toolResult)

	case verifyCompleteMsg:
		// Verification completed — modal shows results
		m.verifyCh = nil
		m.verifyModel = m.verifyModel.Complete(msg.result)

		// Save verification state with file hash
		m.saveVerificationState(msg.moduleInfo, msg.result)

		// If verification failed and we have a replace backup, restore immediately
		if !msg.result.AllPassed {
			if backup, ok := m.replaceBackups[string(msg.moduleInfo.Dir)]; ok {
				m.Logger.Info("verifyCompleteMsg: restoring replaces after failed verification",
					"module", msg.moduleInfo.Name)
				_ = gompkg.RestoreGoMod(backup)
				delete(m.replaceBackups, string(msg.moduleInfo.Dir))
			}
		}

	case verifyErrorMsg:
		// Verification error
		m.verifyCh = nil
		m.verifyModel = m.verifyModel.Close()
		cmd = m.Notify.NewNotifyCmd(teanotify.ErrorKey, fmt.Sprintf("Verification error: %v", msg.err))

	case verifyCancelMsg:
		// Verification cancelled — restore replaces if removed
		m.verifyModel = m.verifyModel.Close()
		if backup, ok := m.replaceBackups[string(msg.moduleInfo.Dir)]; ok {
			m.Logger.Info("verifyCancelMsg: restoring replaces after cancel",
				"module", msg.moduleInfo.Name)
			_ = gompkg.RestoreGoMod(backup)
			delete(m.replaceBackups, string(msg.moduleInfo.Dir))
		}
		cmd = m.Notify.NewNotifyCmd(teanotify.InfoKey, "Verification cancelled")

	case verifyContinueToReviewMsg:
		// User wants to continue to review after successful verification
		// Check require versions before proceeding to batch assignment
		if m.viewStack != nil && m.viewStack.Current() != nil {
			if mip, ok := m.viewStack.Current().(ModuleInfoProvider); ok {
				modInfo := mip.ModuleInfo()
				cmd = func() tea.Msg {
					return requireCheckStartMsg{moduleInfo: modInfo}
				}
			}
		}

	case onErrorMsg:
		switch {
		case m.viewStack != nil && m.viewStack.Current() != nil:
			cmd = m.Notify.NewNotifyCmd(teanotify.ErrorKey,
				fmt.Sprintf("ERROR: %s, %v", msg.msg, msg.err),
			)
		default:
			m.Writer.Errorf("ERROR: %s =? %s", msg.msg, msg.err.Error())
			os.Exit(1)
		}

	case onInfoMsg:
		cmd = m.Notify.NewNotifyCmd(teanotify.InfoKey, msg.msg)

	case tea.WindowSizeMsg:
		// Update AppModel dimensions
		m.Width = msg.Width
		m.Height = msg.Height
		// Update status bar width
		m.statusBar = m.statusBar.SetSize(msg.Width - 1) // -1 for leading space prepended in View()
		// Update help visor dimensions
		m.helpVisor = m.helpVisor.SetSize(msg.Width, msg.Height)
		// Update verification modal
		m.verifyModel = m.verifyModel.SetSize(m.Width, m.Height)
		// Update replace confirmation modal
		m.replaceConfirmModal = m.replaceConfirmModal.SetSize(m.Width, m.Height)
		// Update push modal
		m.pushModal = m.pushModal.SetSize(m.Width, m.Height)
		// Update cascade modal
		m.cascadeModal = m.cascadeModal.SetSize(m.Width, m.Height)
		// Update require check modal
		m.requireCheckModal = m.requireCheckModal.SetSize(m.Width, m.Height)
		// Update guide overlay
		m.guide = m.guide.SetSize(m.Width, m.Height)
		// After dimensions are set, request view creation if not yet created
		if m.viewStack == nil {
			cmd = m.cmds.requestCreateViewCmd()
		} else {
			// Propagate dimensions to StackLayoutModel so pop/push
			// can pass correct sizes to views via SetSize
			m.viewStack.SetSize(m.Width, m.Height)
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
			cmd = m.Notify.NewNotifyCmd(teanotify.InfoKey, "Commit plan saved")
		}

	case applyIgnoresCompleteMsg:
		// Apply ignore/exclude completed - show success alert
		cmd = m.Notify.NewNotifyCmd(teanotify.InfoKey, msg.message)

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

	case transitionLoadingMsg:
		// Show centered notification before a blocking operation
		cmd = m.TransitionNotify.NewNotifyCmd(teanotify.InfoKey, msg.message)

	case DrillDownMsg:
		// Dismiss loading notification now that drill-down is processing
		dismissCmd := m.TransitionNotify.DismissCmd()

		// Handle drill-down navigation
		if m.viewStack == nil {
			cmd = dismissCmd
			goto end
		}
		var err error
		cmd, err = m.handleDrillDown(msg)
		// Pushed view may be cached with stale dimensions — clear the renderer's
		// old buffer (the previous view has a completely different layout) and
		// re-send current size so the cached view gets correct dimensions.
		cmd = tea.Batch(dismissCmd, cmd, clearScreenCmd, m.cmds.requestScreenDimensionsCmd(m.Width, m.Height))

		if err != nil {
			m.Logger.Error("Failed to drill down", "error", err)
			m.cmds.onErrorCmd("Failed to drill down", err)
		}

	case teacrumbs.CrumbClickedMsg:
		// Click on a breadcrumb navigates back to that level
		if m.viewStack != nil && msg.Index < m.viewStack.Depth()-1 {
			var err error
			cmd, err = m.viewStack.PopTo(msg.Index)
			if err != nil {
				m.Logger.Error("Failed to navigate to breadcrumb", "error", err)
			} else if viewer := m.currentViewer(); viewer != nil {
				m = m.registerViewKeys(viewer)
			}
			// Restored view may have stale dimensions — clear renderer buffer and re-send size.
			cmd = tea.Batch(cmd, clearScreenCmd, m.cmds.requestScreenDimensionsCmd(m.Width, m.Height))
		}

	case DrillUpMsg:
		// Handle drill-up navigation
		if m.viewStack != nil && m.viewStack.CanPop() {
			// Before drilling up, restore replace backups for any module
			// whose commit flow we're exiting (e.g., back from BatchAssignment)
			m = m.restoreAllReplaceBackups()

			var err error
			cmd, err = m.viewStack.Pop()
			if err != nil {
				m.Logger.Error("Failed to drill up", "error", err)
				m.cmds.onErrorCmd("Failed to drill up", err)
			} else {
				// Register keys for the view we drilled back to
				if viewer := m.currentViewer(); viewer != nil {
					m = m.registerViewKeys(viewer)
				}
			}
			// Restored view may have stale dimensions — clear renderer buffer and re-send size.
			cmd = tea.Batch(cmd, clearScreenCmd, m.cmds.requestScreenDimensionsCmd(m.Width, m.Height))
		}

	default:
		// Just here to stop the linter from complaining
	}

end:
	// Update verification modal
	var verifyModalCmd tea.Cmd
	var viewStackCmd tea.Cmd

	// Track if modal was open before update (to consume key events)
	modalWasOpen := m.verifyModel.IsOpen()

	m.verifyModel, verifyModalCmd = m.verifyModel.Update(msg)

	// Only pass messages to view stack if no modal is open
	// This prevents key events (like ESC) from propagating through
	if _, isKey := msg.(tea.KeyPressMsg); isKey && modalWasOpen {
		// Modal consumed the key - don't pass to view stack
	} else {
		viewStackCmd = m.updateViewStack(msg)
	}

	return m, tea.Batch(cmd,
		viewStackCmd,
		notifyCmd,
		verifyModalCmd,
	)
}

func (m AppModel) handleDrillDown(msg DrillDownMsg) (cmd tea.Cmd, err error) {
	var nextViewer StackViewer
	var cachedView tealayout.StackView
	var currentViewer StackViewer
	var cached bool
	var cacheKey string

	if m.viewStack == nil {
		err = NewErr(ErrViewStackEmpty)
		goto end
	}

	// Build cache key: "UISelector:repoRoot::modulePath"
	cacheKey = fmt.Sprintf("%s:%s::%s", msg.Selector, msg.RepoRoot, msg.ModulePath)

	// BatchAssignmentUI must always be recreated to pick up file changes
	// (git reset, external edits, etc.) that happened while in FileIntentUI.
	if msg.Selector == BatchAssignmentUI {
		m.viewStack.DeleteCached(cacheKey)
	}

	// Check cache first
	cachedView, cached = m.viewStack.GetCached(cacheKey)
	if cached {
		m.Logger.Info("Reusing cached StackViewer", "cache_key", cacheKey, "selector", msg.Selector)
		nextViewer = cachedView.(StackViewer)

		// Update verification state on cached viewer if it supports it
		if updater, ok := nextViewer.(VerifiedStateUpdater); ok {
			m.Logger.Info("handleDrillDown: calling WithVerified on cached viewer",
				"isVerified", msg.IsVerified,
				"selector", msg.Selector)
			nextViewer = updater.WithVerified(msg.IsVerified)
		}
	}

	if !cached {
		// Ask current viewer to create next viewer
		m.Logger.Info("Creating new StackViewer", "cache_key", cacheKey, "selector", msg.Selector)
		currentViewer = m.currentViewer()
		if currentViewer == nil {
			err = NewErr(ErrViewStackEmpty)
			goto end
		}
		nextViewer, err = currentViewer.HandleDrillDown(msg, DrillDownArgs{
			Context:     m.context,
			Logger:      m.Logger,
			Width:       m.Width,
			Height:      m.Height,
			CommitScope: m.CommitScope,
			UserRepo:    m.UserRepo,
			CommitPlans: m.commitPlans,
			Palette:     m.palette,
			Theme:       m.theme,
			KeyRegistry: m.keyRegistry,
		})
		if err != nil {
			m.Logger.Error("Failed to create drill-down viewer", "error", err)
			cmd = m.Notify.NewNotifyCmd(teanotify.ErrorKey,
				fmt.Sprintf("Failed to drill down: %v", err))
			goto end
		}
	}

	// Push to stack (also caches the viewer under cacheKey)
	cmd = m.viewStack.Push(nextViewer, cacheKey)

	// Register keys for the new view
	m.registerViewKeys(nextViewer)

end:
	return cmd, err
}

// toStackView converts a tea.Model returned by Update() into a tealayout.StackView.
// BubbleTea Update() returns value types (e.g. CommitTargetModel) but StackView
// requires pointer receivers (SetSize). This wraps values back to pointers.
func toStackView(model tea.Model) tealayout.StackView {
	if sv, ok := model.(tealayout.StackView); ok {
		return sv
	}
	switch v := model.(type) {
	case CommitTargetModel:
		return &v
	case FileIntentModel:
		return &v
	case BatchAssignmentModel:
		return &v
	case TaggingModel:
		return &v
	}
	return nil
}

// currentViewer returns the current view as a StackViewer, or nil.
func (m AppModel) currentViewer() StackViewer {
	if m.viewStack == nil {
		return nil
	}
	sv := m.viewStack.Current()
	if sv == nil {
		return nil
	}
	viewer, _ := sv.(StackViewer)
	return viewer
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
	// Update the current view in stack (BubbleTea models are immutable).
	// BubbleTea Update() returns value types, but StackView requires pointer
	// receivers (SetSize). Convert value types back to pointers.
	m.viewStack.UpdateCurrent(toStackView(model))

end:
	return cmd
}

// trimGitURL normalizes a remote URL to "host/owner/repo" format.
// Handles SSH (git@github.com:user/repo.git) and HTTPS (https://github.com/user/repo.git).
func trimGitURL(url string) string {
	url = strings.TrimPrefix(url, "git@")
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "http://")
	url = strings.TrimSuffix(url, ".git")
	// SSH URLs use ":" between host and path — normalize to "/"
	url = strings.Replace(url, ":", "/", 1)
	return url
}

// breadcrumbStyles builds teacrumbs.Styles from the GomionColors palette.
func (m AppModel) breadcrumbStyles() teacrumbs.Styles {
	colors := m.palette.App
	// TODO: Any reason this cannot be cached instead of reinstantiated each view?
	return teacrumbs.Styles{
		ParentStyle:    colors.BreadcrumbParent.Foreground().Bold(false),
		CurrentStyle:   colors.BreadcrumbCurrent.Foreground().Bold(true),
		SeparatorStyle: colors.BreadcrumbSeparator.Foreground(),
		HoverStyle:     colors.BreadcrumbHover.Foreground().Underline(true),
	}
}

// View implements tea.Model - dispatches to view-specific renderers
// View implements tea.Model (FOLLOWS ClearPath)
//
//goland:noinspection GoAssignmentToReceiver
func (m AppModel) View() (v tea.View) {
	var breadcrumbs string
	var mainView string
	var fullView string
	var currentView StackViewer
	var bcView tea.View
	var statusBarStr string
	var helpView string
	var helpLines []string
	var mainLines []string
	var row int

	// Check if ViewStack is initialized
	currentView = m.currentViewer()
	if currentView == nil {
		v = tea.NewView("Initializing...")
		v.AltScreen = true
		//v.MouseMode = tea.MouseModeAllMotion
		v.MouseMode = tea.MouseModeCellMotion
		goto end
	}

	// Check if current view is ready to render
	if !currentView.CanView() {
		v = tea.NewView("Loading...")
		v.AltScreen = true
		//v.MouseMode = tea.MouseModeAllMotion
		v.MouseMode = tea.MouseModeCellMotion
		goto end
	}

	// Render breadcrumbs (always add newline to reserve space for notification overlay)
	bcView = m.viewStack.BreadcrumbsView(m.Width)
	breadcrumbs = bcView.Content + "\n" // Always add newline, even if empty

	// Render current view
	mainView = currentView.View().Content

	// Render status bar via teastatus.Model
	m.statusBar = m.statusBar.SetMenuItems(m.buildStatusBarMenuItems()).
		SetIndicators(m.buildStatusBarIndicators())
	statusBarStr = " " + m.statusBar.View().Content

	// Combine breadcrumbs + main view + status bar
	fullView = breadcrumbs + mainView + "\n" + statusBarStr

	// Overlay help visor if open
	if m.helpVisor.IsOpen() {
		helpView = m.helpVisor.View().Content
		helpLines = strings.Split(helpView, "\n")
		mainLines = strings.Split(fullView, "\n")
		row = len(mainLines) - len(helpLines) - 1
		if row < 0 {
			row = 0
		}
		fullView = teamodal.OverlayModal(fullView, helpView, row, 2)
	}

	// Overlay guide if open
	if m.guide.IsOpen() {
		fullView = m.guide.OverlayModal(fullView)
	}

	// Overlay verification modal if open
	if m.verifyModel.IsOpen() {
		fullView = m.verifyModel.OverlayModal(fullView)
	}

	// Overlay replace confirmation modal if open
	if m.replaceConfirmModal.IsOpen() {
		fullView = m.replaceConfirmModal.OverlayModal(fullView)
	}

	// Overlay push modal if open
	if m.pushModal.IsOpen() {
		fullView = m.pushModal.OverlayModal(fullView)
	}

	// Overlay cascade modal if open
	if m.cascadeModal.IsOpen() {
		fullView = m.cascadeModal.OverlayModal(fullView)
	}

	// Overlay require check modal if open
	if m.requireCheckModal.IsOpen() {
		fullView = m.requireCheckModal.OverlayModal(fullView)
	}

	// Overlay transition notification (centered)
	fullView = m.TransitionNotify.Render(fullView)

	// Overlay status notification (top-right)
	v = tea.NewView(m.Notify.Render(fullView))
	v.AltScreen = true
	//v.MouseMode = tea.MouseModeAllMotion
	v.MouseMode = tea.MouseModeCellMotion
	v.OnMouse = bcView.OnMouse

end:
	return v
}

// buildStatusBarMenuItems assembles menu items from the key registry.
// The registry contains app-level keys + current view's keys, re-registered
// on every view transition via registerViewKeys().
func (m AppModel) buildStatusBarMenuItems() []teastatus.MenuItem {
	return teastatus.MenuItemsFromMetas(m.keyRegistry.ForStatusBar())
}

// buildStatusBarIndicators assembles indicators from app-level and current view.
func (m AppModel) buildStatusBarIndicators() (indicators []teastatus.StatusIndicator) {
	// App-level verification indicator (before view indicators)
	switch m.verifyModel.State() {
	case RunningVerifyState:
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  fmt.Sprintf("VERIFYING %d", m.verifyModel.OutputLineCount()),
			Style: m.palette.System.StatusWarn.Foreground().Bold(true),
		})
	case CompleteVerifyState:
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "VERIFIED",
			Style: m.palette.System.StatusSuccess.Foreground().Bold(true),
		})
	case FailedVerifyState:
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "VERIFY FAILED",
			Style: m.palette.System.StatusError.Foreground().Bold(true),
		})

	default:
		// Just here to keep the linter quite
	}

	// Current view's indicators
	if viewer := m.currentViewer(); viewer != nil {
		indicators = append(indicators, viewer.StatusIndicators()...)
	}
	return indicators
}

// buildGuideData delegates to the current view's GuideDataProvider if implemented,
// otherwise returns a minimal fallback guide.
func (m AppModel) buildGuideData() (data teaguide.GuideData) {
	if m.viewStack == nil || m.viewStack.Current() == nil {
		data = teaguide.GuideData{
			Title: "What's Next?",
			Sections: []teaguide.GuideSection{{
				Priority: teaguide.PriorityAvailable,
				Heading:  "Available",
				Items: []teaguide.GuideItem{
					{ActionKey: "?", KeyDisplay: "[?]", Label: "Help"},
					{ActionKey: "q", KeyDisplay: "[Q]", Label: "Quit"},
				},
			}},
		}
		goto end
	}

	if provider, ok := m.viewStack.Current().(GuideDataProvider); ok {
		data = provider.BuildGuideData()
	} else {
		data = teaguide.GuideData{
			Title: "What's Next?",
			Sections: []teaguide.GuideSection{{
				Priority: teaguide.PriorityAvailable,
				Heading:  "Available",
				Items: []teaguide.GuideItem{
					{ActionKey: "?", KeyDisplay: "[?]", Label: "Help"},
					{ActionKey: "q", KeyDisplay: "[Q]", Label: "Quit"},
				},
			}},
		}
	}

end:
	return data
}

// dispatchGuideAction re-emits an action key as a synthetic KeyPressMsg so existing
// key handlers process it. The guide has already closed itself before this is called.
func (m AppModel) dispatchGuideAction(actionKey string) tea.Cmd {
	keyMsg := synthesizeKeyPress(actionKey)
	return func() tea.Msg {
		return keyMsg
	}
}

// synthesizeKeyPress parses key strings like "enter", "tab", "esc", "ctrl+r", "v"
// into proper tea.KeyPressMsg values.
func synthesizeKeyPress(keyStr string) tea.KeyPressMsg {
	// Handle modifier prefixes
	var mod tea.KeyMod
	rest := keyStr
	if strings.HasPrefix(rest, "ctrl+") {
		mod |= tea.ModCtrl
		rest = rest[5:]
	}
	if strings.HasPrefix(rest, "alt+") {
		mod |= tea.ModAlt
		rest = rest[4:]
	}
	if strings.HasPrefix(rest, "shift+") {
		mod |= tea.ModShift
		rest = rest[6:]
	}

	// Handle special key names
	switch rest {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter, Mod: mod}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: mod}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape, Mod: mod}
	case "space":
		return tea.KeyPressMsg{Code: ' ', Text: " ", Mod: mod}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp, Mod: mod}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown, Mod: mod}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft, Mod: mod}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight, Mod: mod}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace, Mod: mod}
	case "delete":
		return tea.KeyPressMsg{Code: tea.KeyDelete, Mod: mod}
	case "home":
		return tea.KeyPressMsg{Code: tea.KeyHome, Mod: mod}
	case "end":
		return tea.KeyPressMsg{Code: tea.KeyEnd, Mod: mod}
	case "pgup":
		return tea.KeyPressMsg{Code: tea.KeyPgUp, Mod: mod}
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: mod}
	}

	// Single printable character
	if len(rest) == 1 {
		r := rune(rest[0])
		return tea.KeyPressMsg{Code: r, Text: rest, Mod: mod}
	}

	// Multi-rune (unicode) — use first rune
	runes := []rune(rest)
	if len(runes) == 1 {
		return tea.KeyPressMsg{Code: runes[0], Text: rest, Mod: mod}
	}

	// Fallback: return empty key press
	return tea.KeyPressMsg{}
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

	// Initialize notification models (validates opts and registers notices)
	m.Notify, err = m.Notify.Initialize()
	if err != nil {
		goto end
	}
	m.TransitionNotify, err = m.TransitionNotify.Initialize()
	if err != nil {
		goto end
	}

	// Load repo config for verification settings
	m = m.loadRepoConfig()

end:
	return m, cmd, err
}

// createView creates the ViewStack and initial view
// Called after dimensions are known (after WindowSizeMsg)
func (m AppModel) createView() (_ AppModel, cmd tea.Cmd, err error) {
	var scanDirs []string
	var targetModel CommitTargetModel
	var remoteURL dt.URL
	var slm tealayout.StackLayoutModel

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
		Palette:  m.palette,
		Theme:    m.theme,
	})

	// Initialize (builds tree and path viewer)
	targetModel, err = targetModel.Initialize(config)
	if err != nil {
		m.Logger.Error("Failed to initialize commit target model", "error", err)
		goto end
	}

	remoteURL, err = m.UserRepo.CurrentRemoteURL(m.Context())
	if err != nil {
		dir := m.UserRepo.Root
		m.Logger.Error("Failed to acquire remote URL for current repo", "dir", dir, "error", err)
		err = MsgErr(fmt.Sprintf("No remote Git URL for %s", dir))
		goto end
	}

	// Set breadcrumb fields on the target model
	targetModel.repoLabel = trimGitURL(string(remoteURL))
	targetModel.repoShort = path.Base(targetModel.repoLabel)

	// Initialize StackLayoutModel with CommitTargetModel and breadcrumb styles
	slm = tealayout.NewStackLayoutModel(&targetModel, m.breadcrumbStyles())
	// The stack is created after the first WindowSizeMsg, which Bubble Tea
	// sends only at startup and on resize. Size it now, or Pop() resizes the
	// view it returns to 0x0 and that view renders "Loading..." until the
	// terminal is resized.
	slm.SetSize(m.Width, m.Height)
	m.viewStack = &slm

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

// notifyCmd delegates a message to both notification models and returns the updated AppModel.
//
//goland:noinspection GoAssignmentToReceiver
func (m AppModel) notifyCmd(msg tea.Msg) (_ AppModel, cmd tea.Cmd) {
	var transCmd tea.Cmd
	m.Notify, cmd = m.Notify.Update(msg)
	m.TransitionNotify, transCmd = m.TransitionNotify.Update(msg)
	if transCmd != nil {
		cmd = tea.Batch(cmd, transCmd)
	}
	return m, cmd
}

//// renderFileSelectionView renders the file selection view
//func (m AppModel) renderFileSelectionView() string {
//	var breadcrumbs string
//	var mainView string
//	var fullView string
//
//	// Check if layout is initialized before delegating
//	if !m.layout.CanView() {
//		return "Initializing..."
//	}
//
//	// Render breadcrumbs if viewStack exists
//	if m.viewStack != nil {
//		breadcrumbs = m.viewStack.BreadcrumbsView(m.Width, m.breadcrumbStyles()).Content
//		breadcrumbs = breadcrumbs + "\n"
//	}
//
//	// Delegate to current view for rendering
//	if m.viewStack != nil && m.viewStack.Current() != nil {
//		mainView = m.viewStack.Current().View().Content
//	} else {
//		// Fallback to legacy layout
//		mainView = m.layout.View().Content
//	}
//
//	// Combine breadcrumbs + main view
//	fullView = breadcrumbs + mainView
//
//	// Overlay notification on top of all content (MUST be last)
//	return m.Notify.Render(fullView)
//}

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

// loadRepoConfig returns the model with the repo configuration loaded for
// verification, replace-removal and push settings
func (m AppModel) loadRepoConfig() AppModel {
	var err error
	m.repoConfig, err = gomcfg.LoadRepoConfigV1(m.context, m.UserRepo.Root)
	if err != nil {
		m.Logger.Warn("Failed to load repo config", "error", err)
		// Non-fatal - verification will use defaults
	}
	return m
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

// checkExternalReplacesBeforeVerify checks for external replaces and either
// shows confirmation or proceeds directly to verification.
func (m AppModel) checkExternalReplacesBeforeVerify(moduleInfo *goutils.ModuleInfo) tea.Cmd {
	return func() tea.Msg {
		external, err := gompkg.FindExternalReplaces(moduleInfo.RepoRoot, moduleInfo.Dir)
		if err != nil {
			return replaceRemoveErrorMsg{moduleInfo: moduleInfo, err: err}
		}

		if len(external) == 0 {
			// No external replaces — proceed directly to verification
			return verifyStartDirectMsg{moduleInfo: moduleInfo}
		}

		// Read full module path for display in the confirmation modal
		modPath := gompkg.ReadModulePath(moduleInfo.Dir)

		// External replaces found — need confirmation or auto-removal
		return replaceCheckMsg{
			moduleInfo:       moduleInfo,
			modulePath:       modPath,
			externalReplaces: external,
		}
	}
}

// removeReplacesAndVerify removes external replaces from go.mod and starts verification.
func (m AppModel) removeReplacesAndVerify(moduleInfo *goutils.ModuleInfo) tea.Cmd {
	return func() tea.Msg {
		backup, err := gompkg.SaveAndRemoveExternalReplaces(moduleInfo.RepoRoot, moduleInfo.Dir)
		if err != nil {
			return replaceRemoveErrorMsg{moduleInfo: moduleInfo, err: err}
		}
		if backup == nil {
			// No external replaces were removed (shouldn't happen if we checked first)
			return verifyStartDirectMsg{moduleInfo: moduleInfo}
		}
		return replaceRemovedMsg{
			moduleInfo: moduleInfo,
			backup:     backup,
		}
	}
}

// executePush runs git push in a goroutine
func (m AppModel) executePush(moduleInfo *goutils.ModuleInfo, repoRoot dt.DirPath) tea.Cmd {
	ctx := m.Context()
	return func() tea.Msg {
		repo, err := m.repoForRoot(ctx, repoRoot)
		if err != nil {
			return pushErrorMsg{moduleInfo: moduleInfo, err: err}
		}
		output, err := repo.Push(ctx)
		if err != nil {
			return pushErrorMsg{moduleInfo: moduleInfo, err: err}
		}
		return pushCompleteMsg{moduleInfo: moduleInfo, output: output}
	}
}

// executePushTags runs git push --tags in a goroutine
func (m AppModel) executePushTags(moduleInfo *goutils.ModuleInfo, repoRoot dt.DirPath, tagVersion string) tea.Cmd {
	ctx := m.Context()
	modPath := gompkg.ReadModulePath(moduleInfo.Dir)
	return func() tea.Msg {
		repo, err := m.repoForRoot(ctx, repoRoot)
		if err != nil {
			return tagPushErrorMsg{moduleInfo: moduleInfo, err: err}
		}
		output, err := repo.PushTags(ctx)
		if err != nil {
			return tagPushErrorMsg{moduleInfo: moduleInfo, err: err}
		}
		return tagPushCompleteMsg{
			moduleInfo: moduleInfo,
			output:     output,
			modulePath: modPath,
			tagVersion: tagVersion,
		}
	}
}

// executePushAll runs git push with --follow-tags in a goroutine
func (m AppModel) executePushAll(moduleInfo *goutils.ModuleInfo, repoRoot dt.DirPath, tagVersion string) tea.Cmd {
	ctx := m.Context()
	modPath := gompkg.ReadModulePath(moduleInfo.Dir)
	return func() tea.Msg {
		repo, err := m.repoForRoot(ctx, repoRoot)
		if err != nil {
			return tagPushErrorMsg{moduleInfo: moduleInfo, err: err}
		}
		output, err := repo.PushAll(ctx)
		if err != nil {
			return tagPushErrorMsg{moduleInfo: moduleInfo, err: err}
		}
		return tagPushCompleteMsg{
			moduleInfo: moduleInfo,
			output:     output,
			modulePath: modPath,
			tagVersion: tagVersion,
		}
	}
}

// restoreAllReplaceBackups restores all pending replace backups.
// Called during cleanup/exit to ensure go.mod files are always restored.
func (m AppModel) restoreAllReplaceBackups() AppModel {
	for dir, backup := range m.replaceBackups {
		m.Logger.Info("restoreAllReplaceBackups: restoring",
			"dir", dir)
		_ = gompkg.RestoreGoMod(backup)
	}
	m.replaceBackups = make(map[string]*gompkg.ReplaceBackup)
	return m
}

// repoForRoot returns the correct git repo for the given root directory.
// If repoRoot matches the startup repo or is empty, returns the existing UserRepo.
// Otherwise opens a new repo for the given directory.
func (m AppModel) repoForRoot(ctx context.Context, repoRoot dt.DirPath) (*gitutils.Repo, error) {
	if repoRoot == "" || repoRoot == m.UserRepo.Root {
		return m.UserRepo, nil
	}
	return gitutils.OpenRepo(ctx, repoRoot)
}

// checkDependentsCascade searches for workspace modules that depend on the
// tagged module and returns a command that emits cascadeFoundMsg.
func (m AppModel) checkDependentsCascade(modulePath goutils.ModulePath, tagVersion string) tea.Cmd {
	config, ok := m.Config.(*gompkg.Config)
	if !ok || config == nil {
		return nil
	}
	ctx := m.Context()
	logger := m.Logger
	writer := m.Writer
	return func() tea.Msg {
		goModFiles, err := gompkg.FindGoModFiles[dt.Filepath](ctx, gompkg.FindGoModFilesArgs{
			Config:            config,
			ContinueOnErr:     true,
			SilenceErrs:       true,
			IncludeCleanRepos: true,
			Logger:            logger,
			Writer:            writer,
		})
		if err != nil {
			return cascadeErrorMsg{err: err}
		}
		updates, err := gompkg.FindDependents(modulePath, dt.Version(tagVersion), goModFiles)
		if err != nil {
			return cascadeErrorMsg{err: err}
		}
		return cascadeFoundMsg{updates: updates}
	}
}

// applyCascadeUpdates applies selected cascade updates in a goroutine.
func (m AppModel) applyCascadeUpdates(updates []gompkg.CascadeUpdate) tea.Cmd {
	return func() tea.Msg {
		for _, u := range updates {
			err := gompkg.ApplyCascadeUpdate(u)
			if err != nil {
				return cascadeErrorMsg{err: err}
			}
		}
		return cascadeCompleteMsg{updated: len(updates)}
	}
}

// runRequireCheck runs the require version check asynchronously.
func (m AppModel) runRequireCheck(moduleInfo *goutils.ModuleInfo) tea.Cmd {
	config, ok := m.Config.(*gompkg.Config)
	if !ok || config == nil {
		// No config, skip require check and proceed
		return func() tea.Msg {
			return requireCheckCompleteMsg{
				moduleInfo: moduleInfo,
				summary:    nil,
			}
		}
	}

	logger := m.Logger
	writer := m.Writer
	ctx := m.Context()
	return func() tea.Msg {
		goModFiles, err := gompkg.FindGoModFiles[dt.Filepath](ctx, gompkg.FindGoModFilesArgs{
			Config:            config,
			ContinueOnErr:     true,
			SilenceErrs:       true,
			IncludeCleanRepos: true,
			Logger:            logger,
			Writer:            writer,
		})
		if err != nil {
			return requireCheckErrorMsg{moduleInfo: moduleInfo, err: err}
		}

		graph := gogit.NewGraph(moduleInfo.RepoRoot, goModFiles, gogit.ModuleGraphArgs{
			Logger: logger,
			Writer: writer,
		})
		err = graph.Build()
		if err != nil {
			return requireCheckErrorMsg{moduleInfo: moduleInfo, err: err}
		}

		summary, err := gompkg.CheckRequireVersions(ctx, gompkg.CheckRequireVersionsArgs{
			ModDir:   moduleInfo.Dir,
			RepoRoot: moduleInfo.RepoRoot,
			Graph:    graph,
		})
		if err != nil {
			return requireCheckErrorMsg{moduleInfo: moduleInfo, err: err}
		}
		return requireCheckCompleteMsg{
			moduleInfo: moduleInfo,
			summary:    summary,
		}
	}
}

// proceedToBatchAssignment emits the DrillDownMsg to enter BatchAssignmentUI.
func (m AppModel) proceedToBatchAssignment(moduleInfo *goutils.ModuleInfo) tea.Cmd {
	return func() tea.Msg {
		return DrillDownMsg{
			Selector:   BatchAssignmentUI,
			RepoRoot:   moduleInfo.RepoRoot,
			ModulePath: string(moduleInfo.RelPath),
			IsVerified: true,
		}
	}
}

// applyRequireUpdates applies selected require updates and either re-verifies or proceeds.
func (m AppModel) applyRequireUpdates(updates []gompkg.RequireCheckResult, needsReverify bool, moduleInfo *goutils.ModuleInfo) tea.Cmd {
	return func() tea.Msg {
		err := gompkg.ApplyRequireUpdates(updates)
		if err != nil {
			return onErrorMsg{msg: "Failed to update requires", err: err}
		}

		if needsReverify {
			// Navigate back to verification
			return verifyStartMsg{moduleInfo: moduleInfo}
		}
		// Proceed to batch assignment
		return DrillDownMsg{
			Selector:   BatchAssignmentUI,
			RepoRoot:   moduleInfo.RepoRoot,
			ModulePath: string(moduleInfo.RelPath),
			IsVerified: true,
		}
	}
}
