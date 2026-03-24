package gomtui

import (
	"context"
	"log/slog"

	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teacrumbs"
	"github.com/mikeschinkel/go-tealeaves/teaguide"
	"github.com/mikeschinkel/go-tealeaves/teastatus"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// StackViewer is the interface all stack-based UI views must implement.
type StackViewer interface {
	tea.Model // Init(), Update(), View()

	// Lifecycle

	OnEnter() tea.Cmd // Called when view becomes active
	OnExit() tea.Cmd  // Called when view becomes inactive

	// Navigation

	CanDrillDown() bool // Does this view support drilling down?
	CanDrillUp() bool   // Can user go back?

	// HandleDrillDown creates the next viewer for drill-down navigation
	// Returns the new viewer to push onto the stack, or an error if drill-down not supported
	HandleDrillDown(msg DrillDownMsg, args DrillDownArgs) (StackViewer, error)

	// Breadcrumb returns the breadcrumb for this view at render time.
	Breadcrumb() teacrumbs.Crumb

	// Rendering

	CanView() bool // Is the view ready to render? (dimensions set, data loaded, etc.)

	// Key bindings

	GetKeyBindings() []teautils.KeyMeta // View-specific key bindings

	// Status bar

	// StatusIndicators returns right-side status indicators.
	// Return nil for no indicators.
	StatusIndicators() []teastatus.StatusIndicator

	// Content dimensions

	ContentHeight() int // Height needed excluding borders/chrome
	ContentWidth() int  // Width needed excluding borders/chrome
}

// ModuleInfoProvider is an optional interface that views can implement
// to provide module context for verification. Views that don't implement this
// interface cannot be verified (verification will use AppModel defaults).
type ModuleInfoProvider interface {
	// ModuleInfo returns information about the module being viewed
	ModuleInfo() *goutils.ModuleInfo
}

// VerifiedStateUpdater is an optional interface for views that track verification state.
// Used to update cached viewers when verification status changes.
type VerifiedStateUpdater interface {
	WithVerified(verified bool) StackViewer
}

// GuideDataProvider is an optional interface for views that provide
// context-aware workflow guidance. Views implementing this will have
// their guide content shown when the user opens the guide overlay.
type GuideDataProvider interface {
	BuildGuideData() teaguide.GuideData
}

// UISelector identifies which UI to use
type UISelector string

const (
	CommitTargetUI    UISelector = "commit-target"
	FileIntentUI      UISelector = "file-intent"
	BatchAssignmentUI UISelector = "batch-assignment"
	TaggingUI         UISelector = "tagging"
)

// DrillDownMsg signals that a view wants to drill down
type DrillDownMsg struct {
	Selector         UISelector
	ModulePath       string     // Module path to drill into
	RepoRoot         dt.DirPath // Git repository root for loading the correct commit plan
	HasDependencies  bool       // True if module has in-flux dependencies (non-leaf)
	IsVerified       bool       // True if verification passed before entering
	CommitGroupPaths []string   // All paths in the commit group (primary + companions)
}

// transitionLoadingMsg signals that a loading overlay should be shown
// before a blocking operation (e.g., drill-down that loads diff data).
type transitionLoadingMsg struct {
	message string
}

// DrillUpMsg signals user wants to go back
type DrillUpMsg struct{}

// DrillDownArgs provides shared resources for creating viewers during drill-down
type DrillDownArgs struct {
	Context     context.Context
	Logger      *slog.Logger
	Width       int
	Height      int
	CommitScope gomion.CommitScope
	UserRepo    *gitutils.Repo         // Current user repo
	CommitPlans *CommitPlanService     // Service for getting CommitPlan instances
	Palette     GomionPalette          // System + app color palette
	Theme       teautils.Theme         // Derived UI theme
	KeyRegistry *teautils.KeyRegistry  // Shared key registry for status bar/guide derivation
}
