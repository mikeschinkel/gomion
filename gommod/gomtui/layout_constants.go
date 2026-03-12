package gomtui

// Layout dimension constants for UI chrome calculations.
//
// These constants define the fixed overhead for various UI components,
// making height calculations explicit and maintainable.
//
// View structure (from top to bottom):
//   Breadcrumb (rendered by AppModel - always 1 line even if empty, for alert space)
//   Body pane (variable height)
//   \n
//   Footer (ViewFooterLines)
//
// Pane structure:
//   Top border (1 line)
//   Content (variable height)
//   Bottom border (1 line)
//
// Table structure (rendered within a pane):
//   Top border (1 line)
//   Column headers (1 line)
//   Data rows (variable)
//   Bottom border (1 line)
//   [Footer - hidden in our case]

const (
	// View-level chrome (FileIntentModel.View())
	BreadcrumbLines  = 1 // Breadcrumb line rendered by AppModel (always present for alert space)
	ViewFooterLines  = 1 // Menu footer with key bindings
	ViewSpacingLines = 1 // Newline between body and footer

	// Pane chrome (lipgloss borders)
	PaneBorderLines = 2 // Top border + bottom borderq

	// Left pane width chrome (FileIntentModel left pane)
	// Empirically determined: borders + padding that affect width calculationsq
	LeftPaneChromeWidth = 4

	// Table chrome (teagrid borders and headers)
	TableBorderLines = 2 // Top border + bottom border
	TableHeaderLines = 1 // Column headers row
	TableFooterLines = 1 // Pagination footer (we hide this with WithFooterVisibility(false))
)

// Derived constants for common calculations

const (
	// ViewChromeLines is the total fixed overhead for the entire view.
	// Used for: calculating available space for panes
	// Calculation: breadcrumb + footer + spacing
	ViewChromeLines = BreadcrumbLines + ViewFooterLines + ViewSpacingLines // = 3qq

	// TableChromeLines is the total fixed overhead for table rendering.
	// Used for: calculating how many data rows fit in table height
	// Calculation: borders + headers + footer (footer is hidden but teagrid still allocates the line)
	TableChromeLines = TableBorderLines + TableHeaderLines + TableFooterLines // = 4

	// PaneHeightForDirectoryView is the overhead to subtract from terminal height
	// when calculating pane height for directory view (table).
	// Used in: PaneHeight() when IsDirectoryView == true
	// Calculation: breadcrumb + footer (spacing is added by AppModel after view renders)
	PaneHeightForDirectoryView = BreadcrumbLines + ViewFooterLines // = 2

	// PaneHeightForFileView is the overhead to subtract from terminal height
	// when calculating pane height for file content view.
	// Used in: PaneHeight() when IsDirectoryView == false
	// Calculation: breadcrumb + footer (spacing is added by AppModel after view renders)
	PaneHeightForFileView = BreadcrumbLines + ViewFooterLines // = 2
)
