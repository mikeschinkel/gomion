package gomtui

import (
	"context"
	"log/slog"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/bubblestatus"
	"github.com/mikeschinkel/gomion/gommod/bubbleutils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// UIViewer is the interface all UI views must implement
type UIViewer interface {
	tea.Model // Init(), Update(), View()

	// Lifecycle

	OnEnter() tea.Cmd // Called when view becomes active
	OnExit() tea.Cmd  // Called when view becomes inactive

	// Navigation

	CanDrillDown() bool // Does this view support drilling down?
	CanDrillUp() bool   // Can user go back?

	// HandleDrillDown creates the next viewer for drill-down navigation
	// Returns the new viewer to push onto the stack, or an error if drill-down not supported
	HandleDrillDown(msg DrillDownMsg, ctx AppDrillDownContext) (UIViewer, error)

	// Rendering

	CanView() bool // Is the view ready to render? (dimensions set, data loaded, etc.)

	// Key bindings

	GetKeyBindings() []bubbleutils.KeyMeta // View-specific key bindings

	// Status bar

	// StatusMenuItems returns menu items visible RIGHT NOW in the status bar.
	// Called on every View() render, enabling dynamic visibility.
	StatusMenuItems() []bubblestatus.MenuItem

	// StatusIndicators returns right-side status indicators.
	// Return nil for no indicators.
	StatusIndicators() []bubblestatus.StatusIndicator

	// Content dimensions

	ContentHeight() int // Height needed excluding borders/chrome
	ContentWidth() int  // Width needed excluding borders/chrome
}

// Breadcrumb represents a navigation breadcrumb entry
type Breadcrumb struct {
	Text string // Display text for the breadcrumb
}

// DynamicBreadcrumb is an optional interface that views can implement to provide
// dynamic breadcrumb text. If not implemented, the static Breadcrumb.Text is used.
type DynamicBreadcrumb interface {
	CurrentBreadcrumb() string
}

// ModuleInfoProvider is an optional interface that views can implement
// to provide module context for verification. Views that don't implement this
// interface cannot be verified (verification will use AppModel defaults).
type ModuleInfoProvider interface {
	// ModuleInfo returns information about the module being viewed
	ModuleInfo() *goutils.ModuleInfo
}

// VerifiedStateSetter is an optional interface for views that track verification state.
// Used to update cached viewers when verification status changes.
type VerifiedStateSetter interface {
	SetVerified(verified bool)
}

// UISelector identifies which UI to use
type UISelector string

const (
	CommitTargetUI      UISelector = "commit-target"
	FileIntentUI        UISelector = "file-intent"
	BatchAssignmentUI   UISelector = "batch-assignment"
)

// DrillDownMsg signals that a view wants to drill down
type DrillDownMsg struct {
	Selector        UISelector
	ModulePath      string     // Module path to drill into
	RepoRoot        dt.DirPath // Git repository root for loading the correct commit plan
	Breadcrumb      Breadcrumb // Breadcrumb label for navigation
	HasDependencies bool       // True if module has in-flux dependencies (non-leaf)
	IsVerified      bool       // True if verification passed before entering
}

// DrillUpMsg signals user wants to go back
type DrillUpMsg struct{}

// AppDrillDownContext provides shared resources for creating viewers during drill-down
type AppDrillDownContext struct {
	Context      context.Context
	Logger       *slog.Logger
	Width        int
	Height       int
	CommitScope  gomion.CommitScope
	UserRepo     *gitutils.Repo         // Current user repo
	CommitPlans  *CommitPlanService     // Service for getting CommitPlan instances
}
