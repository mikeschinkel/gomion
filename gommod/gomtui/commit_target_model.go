package gomtui

import (
	"context"
	"fmt"
	"image/color"
	"log/slog"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teacrumbs"
	"github.com/mikeschinkel/go-tealeaves/teaguide"
	"github.com/mikeschinkel/go-tealeaves/teastatus"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// CommitTargetModel shows dependency tree of in-flux modules
// User selects a module, then drills down to FileIntentModel
type CommitTargetModel struct {
	Keys     CommitTargetKeyMap // Keyboard bindings
	help     help.Model         // Help component for rendering key bindings
	Logger   *slog.Logger
	context  context.Context
	UserRepo *gitutils.Repo
	palette  GomionPalette
	theme    teautils.Theme

	// UI components
	pathViewer  teatree.DrillDownModel[gompkg.GomionNodeData]
	appModel    *AppModel              // Reference to app for accessing app-level keys
	keyRegistry *teautils.KeyRegistry  // Shared key registry for guide data derivation

	// Dimensions
	width  int
	height int

	// State
	root     *teatree.Node[gompkg.GomionNodeData] // Root of dependency tree
	selected *teatree.Node[gompkg.GomionNodeData] // Currently selected node
	scanDirs []string                             // Directories being scanned for modules

	// Module status cache — keyed by "repoRoot::modulePath"
	statusCache     map[string]*moduleStatus
	lastSelectedKey string // Track selection changes to trigger status loading

	// Right pane focus and scrolling
	focusRight   bool // True when right pane has focus
	scrollOffset int  // Scroll position in right pane content

	// Breadcrumb fields (set during createView)
	repoLabel string // Trimmed remote URL (e.g., "github.com:mikeschinkel/gomion")
	repoShort string // Basename (e.g., "gomion")
}

// Ensure CommitTargetModel implements StackViewer and GuideDataProvider
var _ StackViewer = (*CommitTargetModel)(nil)
var _ GuideDataProvider = (*CommitTargetModel)(nil)

// CommitTargetModelArgs contains arguments for creating CommitTargetModel
type CommitTargetModelArgs struct {
	AppModel *AppModel
	Width    int
	Height   int
	ScanDirs []string
	Palette  GomionPalette
	Theme    teautils.Theme
}

// NewCommitTargetModel creates a new commit target selection model
func NewCommitTargetModel(args CommitTargetModelArgs) CommitTargetModel {
	return CommitTargetModel{
		Keys:        DefaultCommitTargetKeyMap(),
		help:        help.New(),
		Logger:      args.AppModel.Logger,
		context:     args.AppModel.context,
		UserRepo:    args.AppModel.UserRepo,
		appModel:    args.AppModel,
		keyRegistry: args.AppModel.keyRegistry,
		palette:     args.Palette,
		theme:       args.Theme,
		width:       args.Width,
		height:      args.Height,
		scanDirs:    args.ScanDirs,
		statusCache: make(map[string]*moduleStatus),
	}
}

// keyMeta retrieves a KeyMeta from the registry by identifier.
// Panics if the key is not registered (programming error).
func (m CommitTargetModel) keyMeta(id string) teautils.KeyMeta {
	meta, err := m.keyRegistry.Get(teautils.KeyIdentifier(id))
	if err != nil {
		panic(fmt.Sprintf("keyMeta: %s: %v", id, err))
	}
	return *meta
}

// Initialize builds the dependency tree and sets up the path viewer
func (m CommitTargetModel) Initialize(config *gompkg.Config) (CommitTargetModel, error) {
	var err error
	var root *teatree.Node[gompkg.GomionNodeData]
	var metadata map[*teatree.Node[gompkg.GomionNodeData]]*gompkg.NodeMeta
	var selector teatree.DrillDownSelectorFunc[gompkg.GomionNodeData]
	var contentHeight int
	var leftWidth int

	// Build dependency tree
	buildArgs := &gompkg.BuildDependencyTreeArgs{
		Config: config,
		Logger: m.Logger,
	}

	root, err = gompkg.BuildDependencyTree(m.context, m.UserRepo.Root, buildArgs)
	if err != nil {
		m.Logger.Error("Failed to build dependency tree", "error", err)
		goto end
	}

	m.root = root

	// Analyze tree to compute metadata
	metadata = gompkg.AnalyzeTree(root, kindDeterminer)

	// Create selector that captures metadata in closure
	selector = func(parent *teatree.Node[gompkg.GomionNodeData], children []*teatree.Node[gompkg.GomionNodeData]) (*teatree.Node[gompkg.GomionNodeData], error) {
		return selectBestChild(children, metadata)
	}

	// Create path viewer with selector
	m.pathViewer = teatree.NewDrillDownModel(root, teatree.DrillDownArgs[gompkg.GomionNodeData]{
		SelectorFunc: selector,
		Prompt:       "Select a Commit Target:",
	})
	m.pathViewer, err = m.pathViewer.Initialize()
	if err != nil {
		goto end
	}

	// Set initial dimensions (calculate based on content)
	contentHeight = m.height - 2 // breadcrumb + footer
	leftWidth = m.calculateLeftPaneWidth()
	m.pathViewer.Width = leftWidth
	m.pathViewer.Height = contentHeight

end:
	return m, err
}

// Init implements tea.Model
func (m CommitTargetModel) Init() tea.Cmd {
	if m.root == nil {
		return nil
	}
	return m.pathViewer.Init()
}

// Update implements tea.Model
func (m CommitTargetModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	if m.root == nil {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Update dimensions (View() will recalculate pane sizes)
		m.width = msg.Width
		m.height = msg.Height

	case moduleStatusLoadedMsg:
		cacheKey := fmt.Sprintf("%s::%s", msg.RepoRoot, msg.ModulePath)
		m.statusCache[cacheKey] = &moduleStatus{
			ModulePath:         msg.ModulePath,
			RepoRoot:           msg.RepoRoot,
			IsDirty:            msg.IsDirty,
			BaselineTag:        msg.BaselineTag,
			CommitCount:        msg.CommitCount,
			Finding:            msg.Finding,
			VersionSugg:        msg.VersionSugg,
			CommitGroupMembers: msg.CommitGroupMembers,
			CommitGroupDirty:   msg.CommitGroupDirty,
			Loaded:             true,
			Err:                msg.Err,
		}
		return m, nil

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.Keys.Back):
			// If dropdown is open, delegate esc to close it instead of going back
			if m.pathViewer.DropdownOpen {
				var updatedModel tea.Model
				updatedModel, cmd = m.pathViewer.Update(msg)
				m.pathViewer = updatedModel.(teatree.DrillDownModel[gompkg.GomionNodeData])
				return m, cmd
			}
			// Go back (if possible)
			cmd = func() tea.Msg {
				return DrillUpMsg{}
			}
			return m, cmd

		case key.Matches(msg, m.Keys.TogglePane):
			m.focusRight = !m.focusRight
			return m, nil

		case key.Matches(msg, m.Keys.Select):
			// If right pane is focused, ignore enter (no drill-down from info pane)
			if m.focusRight {
				return m, nil
			}

			// If dropdown is open, delegate to pathViewer to handle selection
			if m.pathViewer.DropdownOpen {
				var viewerCmd tea.Cmd
				var updatedModel tea.Model
				updatedModel, viewerCmd = m.pathViewer.Update(msg)
				m.pathViewer = updatedModel.(teatree.DrillDownModel[gompkg.GomionNodeData])
				return m, viewerCmd
			}

			// Dropdown is closed - drill down to FileIntentModel or TaggingModel
			if len(m.pathViewer.Path) == 0 {
				return m, nil
			}
			currentNode := m.pathViewer.Path[m.pathViewer.SelectedLevel]
			m.selected = currentNode
			if m.selected == nil {
				return m, nil
			}

			// Extract module path and repo root from selected node
			modulePath := m.extractModulePath(m.selected)
			repoRoot := m.extractRepoRoot(m.selected)

			// Check if selected node has children (non-leaf)
			hasDependencies := m.selected.HasChildren()

			// Choose UI based on commit group status
			statusKey := fmt.Sprintf("%s::%s", repoRoot, modulePath)
			status, statusOK := m.statusCache[statusKey]

			// Commit group clean → TaggingUI
			if statusOK && status.Loaded && !status.CommitGroupDirty {
				cmd = func() tea.Msg {
					return DrillDownMsg{
						Selector:        TaggingUI,
						ModulePath:      modulePath,
						RepoRoot:        repoRoot,
						HasDependencies: hasDependencies,
					}
				}
				return m, cmd
			}

			// Commit group dirty → FileIntentUI with all commit group paths
			commitGroupPaths := m.buildCommitGroupPaths(modulePath, status)
			cmd = func() tea.Msg {
				return DrillDownMsg{
					Selector:         FileIntentUI,
					ModulePath:       modulePath,
					RepoRoot:         repoRoot,
					HasDependencies:  hasDependencies,
					CommitGroupPaths: commitGroupPaths,
				}
			}
			return m, cmd
		}
	}

	// When right pane is focused, handle scroll keys directly
	if m.focusRight {
		if keyMsg, ok := msg.(tea.KeyPressMsg); ok {
			switch keyMsg.String() {
			case "up", "k":
				m = m.scrollUp()
				return m, nil
			case "down", "j":
				m = m.scrollDown()
				return m, nil
			}
		}
		return m, nil
	}

	// Delegate all other keys to path viewer (for navigation: up/down/space)
	var viewerCmd tea.Cmd
	var updatedModel tea.Model
	updatedModel, viewerCmd = m.pathViewer.Update(msg)
	m.pathViewer = updatedModel.(teatree.DrillDownModel[gompkg.GomionNodeData])
	if viewerCmd != nil {
		cmd = tea.Batch(cmd, viewerCmd)
	}

	// Check if selection changed — trigger status loading if needed
	var statusCmd tea.Cmd
	m, statusCmd = m.checkSelectionChanged()
	if statusCmd != nil {
		cmd = tea.Batch(cmd, statusCmd)
	}

	return m, cmd
}

// checkSelectionChanged detects when the selected module changes
// and triggers async status loading if the status is not cached.
func (m CommitTargetModel) checkSelectionChanged() (CommitTargetModel, tea.Cmd) {
	if len(m.pathViewer.Path) == 0 {
		return m, nil
	}

	node := m.pathViewer.Path[m.pathViewer.SelectedLevel]
	if node == nil {
		return m, nil
	}

	modulePath := m.extractModulePath(node)
	repoRoot := m.extractRepoRoot(node)
	cacheKey := fmt.Sprintf("%s::%s", repoRoot, modulePath)

	if cacheKey == m.lastSelectedKey {
		return m, nil
	}
	m.lastSelectedKey = cacheKey
	m.scrollOffset = 0 // Reset scroll when selection changes

	// Check if already cached
	if _, cached := m.statusCache[cacheKey]; cached {
		return m, nil
	}

	// Determine the repo to query
	var repo *gitutils.Repo
	if repoRoot != "" && repoRoot != m.UserRepo.Root {
		var err error
		repo, err = gitutils.OpenRepo(m.context, repoRoot)
		if err != nil {
			m.Logger.Error("Failed to open repo for status", "repo_root", repoRoot, "error", err)
			return m, nil
		}
	} else {
		repo = m.UserRepo
	}

	// Extract companion dirs from node data
	companions := m.extractCompanionDirs(node)

	return m, loadModuleStatusCmd(m.context, repo, dt.RelDirPath(modulePath), companions)
}

// calculateLeftPaneWidth determines the width needed for the left pane
// based on the longest line in the path viewer.
//
// Width = max content line width + border chrome (2 for RoundedBorder).
// Content lines are measured to match DrillDownModel.View() format exactly:
//
//	Prompt:    " <prompt>"                → 1 + len(prompt)
//	Path item: " ▶ <name> " or "   <name> " → 4 + len(name)
func (m CommitTargetModel) calculateLeftPaneWidth() int {
	var maxLen int
	var lineLen int
	var node *teatree.Node[gompkg.GomionNodeData]
	var promptLen int

	// Check prompt length: View() renders as " " + prompt
	if m.pathViewer.Prompt != "" {
		promptLen = 1 + len(m.pathViewer.Prompt)
		if promptLen > maxLen {
			maxLen = promptLen
		}
	}

	// Check each path item (prefix + name)
	// View() renders as: fmt.Sprintf(" %s%s ", prefix, name)
	// where prefix is "▶ " (2 display cols) or "  " (2 cols)
	// Total: 1 + 2 + len(name) + 1 = 4 + len(name)
	for _, node = range m.pathViewer.Path {
		lineLen = 4 + len(node.Name())
		if lineLen > maxLen {
			maxLen = lineLen
		}
	}

	// Add border chrome only (RoundedBorder = 2 columns, no padding)
	return maxLen + m.pathViewer.BorderStyle.GetHorizontalBorderSize()
}

// CanView implements StackViewer
func (m CommitTargetModel) CanView() bool {
	return m.width > 0 && m.height > 0
}

// GetKeyBindings implements StackViewer - returns view-specific key bindings
func (m CommitTargetModel) GetKeyBindings() []teautils.KeyMeta {
	return []teautils.KeyMeta{
		{
			ID:             teautils.MustParseKeyIdentifier("commit-target.toggle-pane"),
			Binding:        m.Keys.TogglePane,
			StatusBar:      false,
			StatusBarLabel: "Switch Pane",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Switch focus between left and right panes",
		},
		{
			ID:             teautils.MustParseKeyIdentifier("commit-target.select"),
			Binding:        m.Keys.Select,
			StatusBar:      true,
			StatusBarLabel: "Select",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Drill down to selected module's files",
		},
		{
			ID:             teautils.MustParseKeyIdentifier("commit-target.quit"),
			Binding:        m.appModel.Keys.Quit,
			StatusBar:      true,
			StatusBarLabel: "Quit",
			HelpModal:      true,
			Category:       "System",
			HelpText:       "Quit application (from top level)",
		},
	}
}

// StatusIndicators implements StackViewer - returns right-side status indicators.
func (m CommitTargetModel) StatusIndicators() []teastatus.StatusIndicator {
	var indicators []teastatus.StatusIndicator
	var status *moduleStatus

	if len(m.pathViewer.Path) == 0 {
		goto end
	}

	{
		node := m.pathViewer.Path[m.pathViewer.SelectedLevel]
		modulePath := m.extractModulePath(node)
		repoRoot := m.extractRepoRoot(node)
		cacheKey := fmt.Sprintf("%s::%s", repoRoot, modulePath)
		status = m.statusCache[cacheKey]
	}

	if status == nil || !status.Loaded {
		goto end
	}

	if status.CommitGroupDirty {
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "Uncommitted",
			Style: m.palette.System.StatusWarn.Foreground().Bold(true),
		})
	} else {
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  "Clean",
			Style: m.palette.System.StatusSuccess.Foreground(),
		})
	}

	if status.BaselineTag != "" {
		indicators = append(indicators, teastatus.StatusIndicator{
			Text:  status.BaselineTag,
			Style: m.palette.System.TextMuted.Foreground(),
		})
	}

end:
	return indicators
}

// scrollUp scrolls the right pane content up
func (m CommitTargetModel) scrollUp() CommitTargetModel {
	if m.scrollOffset > 0 {
		m.scrollOffset--
	}
	return m
}

// scrollDown scrolls the right pane content down
func (m CommitTargetModel) scrollDown() CommitTargetModel {
	m.scrollOffset++
	return m
}

// View implements tea.Model
func (m CommitTargetModel) View() tea.View {
	var sb strings.Builder
	var leftPane string
	var rightPane string
	var rightPaneContent string
	var body, footer string
	var contentHeight int
	var leftWidth int
	var rightWidth int
	var actualLeftWidth int
	var leftBorderColor color.Color
	var rightBorderColor color.Color

	// Calculate dimensions (breadcrumb takes 1 line, footer takes 1 line)
	contentHeight = m.height - 2

	// Calculate left pane width for the DrillDownModel's internal layout.
	leftWidth = m.calculateLeftPaneWidth()

	// Border colors based on focus
	leftBorderColor = m.palette.System.Border
	rightBorderColor = m.palette.System.Border
	if m.focusRight {
		rightBorderColor = m.palette.System.FocusBorder
	} else {
		leftBorderColor = m.palette.System.FocusBorder
	}

	// Update pathViewer dimensions with calculated width
	m.pathViewer.Width = leftWidth
	m.pathViewer.Height = contentHeight
	m.pathViewer.BorderStyle = m.pathViewer.BorderStyle.
		BorderForeground(leftBorderColor)

	// Left pane: DrillDownModel (already has its own dimensions set)
	leftPane = m.pathViewer.View().Content

	// Compute right pane width from the ACTUAL rendered left pane width.
	// v2: Width() = total rendered width (borders + padding + content).
	// Measuring the rendered output ensures the layout is self-consistent.
	actualLeftWidth = lipgloss.Width(leftPane)
	// v2: Width(rightWidth) = total rendered = rightWidth. No extra subtraction.
	rightWidth = m.width - actualLeftWidth

	// Guard: Ensure rightWidth is reasonable
	if rightWidth < 10 {
		// Terminal too narrow - just show left pane
		return m.pathViewer.View()
	}

	// Right pane: module info with border and padding
	// v2: content area = Width - borders(2) - padding(2) = rightWidth - 4.
	rightPaneContent = m.renderModuleInfo(rightWidth - 4)

	// Apply scroll offset and truncate to fit within available height.
	// lipgloss Height() pads short content but does NOT truncate tall content,
	// so we must handle both scrolling and truncation manually.
	{
		maxLines := contentHeight - 2 // -2 for top/bottom border
		lines := strings.Split(rightPaneContent, "\n")

		// Clamp scroll offset
		maxScroll := len(lines) - maxLines
		if maxScroll < 0 {
			maxScroll = 0
		}
		if m.scrollOffset > maxScroll {
			m.scrollOffset = maxScroll
		}

		// Apply scroll offset
		if m.scrollOffset > 0 && m.scrollOffset < len(lines) {
			lines = lines[m.scrollOffset:]
		}

		// Truncate to fit
		if len(lines) > maxLines {
			lines = lines[:maxLines]
		}
		rightPaneContent = strings.Join(lines, "\n")
	}

	rightPane = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(rightBorderColor).
		Width(rightWidth).
		Height(contentHeight).
		Padding(0, 1). // 1 column padding left and right
		Render(rightPaneContent)

	// Combine panes horizontally
	body = lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)

	// Footer - Status bar is now handled by AppModel
	footer = ""

	// Assemble view (no trailing newline - AppModel adds status bar)
	sb.WriteString(body)
	sb.WriteString(footer)

	return tea.NewView(sb.String())
}

// renderModuleInfo renders the right pane showing module metadata and status.
// maxWidth is the maximum width for content (truncates if needed).
func (m CommitTargetModel) renderModuleInfo(maxWidth int) string {
	var sb strings.Builder
	var dir string
	var line string
	var currentNode *teatree.Node[gompkg.GomionNodeData]
	var deps []*teatree.Node[gompkg.GomionNodeData]
	var modulePath string
	var repoRoot dt.DirPath
	var cacheKey string
	var status *moduleStatus

	// Styles
	titleStyle := m.palette.System.AccentAlt.Foreground().Bold(true)
	labelStyle := m.palette.System.TextMuted.Foreground()
	valueStyle := m.palette.System.TextSecondary.Foreground()

	// Guard: Ensure maxWidth is reasonable
	if maxWidth < 10 {
		return "Terminal too narrow"
	}

	// Module information (if selected)
	if len(m.pathViewer.Path) == 0 {
		sb.WriteString("No project repo available\n")
		goto end
	}

	currentNode = m.pathViewer.Path[m.pathViewer.SelectedLevel]

	// Module name
	line = currentNode.Name()
	if len(line) > maxWidth-2 && maxWidth > 15 {
		line = line[:maxWidth-5] + "..."
	}
	sb.WriteString(titleStyle.Render("Module"))
	sb.WriteString("\n")
	sb.WriteString(valueStyle.Render("  " + line))
	sb.WriteString("\n\n")

	// Dependencies
	deps = currentNode.Children()
	sb.WriteString(labelStyle.Render(fmt.Sprintf("Dependencies: %d", len(deps))))
	sb.WriteString("\n\n")

	// Module status (async-loaded)
	modulePath = m.extractModulePath(currentNode)
	repoRoot = m.extractRepoRoot(currentNode)
	cacheKey = fmt.Sprintf("%s::%s", repoRoot, modulePath)
	status = m.statusCache[cacheKey]

	if status == nil {
		sb.WriteString(labelStyle.Render("Loading status..."))
		sb.WriteString("\n\n")
	} else if status.Err != nil {
		sb.WriteString(m.palette.System.StatusError.Foreground().Render(
			fmt.Sprintf("Status error: %v", status.Err)))
		sb.WriteString("\n\n")
	} else {
		m.renderStatusSection(&sb, status, currentNode.Name())
	}

	// Scan directories section (always shown)
	sb.WriteString(titleStyle.Render("Scan Directories"))
	sb.WriteString("\n")
	if len(m.scanDirs) == 0 {
		sb.WriteString(labelStyle.Render("  (none)"))
		sb.WriteString("\n\n")
		goto end
	}

	for _, dir = range m.scanDirs {
		line = string(dt.DirPathToTilde(dt.DirPath(dir), dt.OrFullPath))
		if len(line) > maxWidth-2 && maxWidth > 10 {
			line = line[:maxWidth-5] + "..."
		}
		sb.WriteString(labelStyle.Render("  " + line))
		sb.WriteString("\n")
	}
	sb.WriteString("\n")

end:
	return sb.String()
}

// renderStatusSection renders the module status with bright color indicators.
// nodeName is the display name of the selected tree node (used for root module label).
func (m CommitTargetModel) renderStatusSection(sb *strings.Builder, status *moduleStatus, nodeName string) {
	titleStyle := m.palette.System.AccentAlt.Foreground().Bold(true)
	labelStyle := m.palette.System.TextMuted.Foreground()

	// Status indicator — bright and hard to miss
	sb.WriteString(titleStyle.Render("Status"))
	sb.WriteString("\n  ")
	if status.CommitGroupDirty {
		style := m.palette.System.StatusWarn.Foreground().Bold(true)
		sb.WriteString(style.Render("● Uncommitted changes"))
	} else {
		style := m.palette.System.StatusSuccess.Foreground().Bold(true)
		sb.WriteString(style.Render("● All committed"))
	}
	sb.WriteString("\n\n")

	// Commit group composition section
	if len(status.CommitGroupMembers) > 1 {
		sb.WriteString(titleStyle.Render("Commit Group"))
		sb.WriteString("\n")

		// Derive root label from repo root base name
		rootLabel := string(status.RepoRoot.Base()) + "/"
		if !status.ModulePath.IsRoot() {
			rootLabel = string(status.ModulePath) + "/"
		}

		// Sort: dirty members first, then clean
		dirtyMembers := make([]gompkg.CommitGroupMemberStatus, 0, len(status.CommitGroupMembers))
		cleanMembers := make([]gompkg.CommitGroupMemberStatus, 0, len(status.CommitGroupMembers))
		for _, member := range status.CommitGroupMembers {
			if member.IsDirty {
				dirtyMembers = append(dirtyMembers, member)
			} else {
				cleanMembers = append(cleanMembers, member)
			}
		}

		// Render dirty first, then clean
		for _, member := range append(dirtyMembers, cleanMembers...) {
			sb.WriteString("  ")
			name := rootLabel
			if member.RelPath != "" {
				name = rootLabel + member.RelPath + "/"
			}
			if member.IsDirty {
				dirtyStyle := m.palette.System.StatusWarn.Foreground()
				sb.WriteString(dirtyStyle.Render("✗ " + name))
			} else {
				cleanStyle := m.palette.System.StatusSuccess.Foreground()
				sb.WriteString(cleanStyle.Render("✓ " + name))
			}
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	// Latest tag
	sb.WriteString(titleStyle.Render("Latest Tag"))
	sb.WriteString("\n")
	if status.BaselineTag == "" {
		sb.WriteString(labelStyle.Render("  (no tags)"))
	} else {
		tagStyle := m.palette.System.StatusSuccess.Foreground()
		sb.WriteString("  ")
		sb.WriteString(tagStyle.Render(status.BaselineTag))
	}
	sb.WriteString("\n")

	// Commits since tag
	if status.BaselineTag != "" {
		if status.CommitCount == 0 {
			sb.WriteString(labelStyle.Render("  Up to date"))
		} else {
			sb.WriteString(labelStyle.Render(fmt.Sprintf("  %d commits since tag", status.CommitCount)))
		}
		sb.WriteString("\n")
	}
	sb.WriteString("\n")

	// Breaking changes finding (only if there are commits since tag)
	if status.CommitCount > 0 {
		sb.WriteString(titleStyle.Render("Breaking Changes"))
		sb.WriteString("\n  ")
		if status.Finding == goutils.FindingBreaking {
			style := m.palette.System.StatusError.Foreground().Bold(true)
			sb.WriteString(style.Render("Has breaking change(s)"))
		} else {
			style := m.palette.System.StatusWarn.Foreground()
			sb.WriteString(style.Render("Backward compatibility uncertain"))
		}
		sb.WriteString("\n\n")
	}

	// Suggested version (only for clean modules with commits since tag)
	if !status.IsDirty && status.CommitCount > 0 {
		sb.WriteString(titleStyle.Render("Suggested Version"))
		sb.WriteString("\n")
		if status.VersionSugg.Compatible != "" {
			sb.WriteString("  ")
			versionStyle := m.palette.System.StatusSuccess.Foreground().Bold(true)
			sb.WriteString(versionStyle.Render(status.VersionSugg.Compatible))
			sb.WriteString("\n")
		}
		if status.VersionSugg.Breaking != "" && status.VersionSugg.Breaking != status.VersionSugg.Compatible {
			sb.WriteString(labelStyle.Render(fmt.Sprintf("  Breaking: %s", status.VersionSugg.Breaking)))
			sb.WriteString("\n")
		}
		sb.WriteString("\n")

		// Drill-down hint
		hintStyle := m.palette.System.TextMuted.Foreground().Italic(true)
		sb.WriteString(hintStyle.Render("  Press Enter to tag →"))
		sb.WriteString("\n\n")
	}
}

// currentModuleStatus returns the cached status for the currently selected module, or nil
func (m CommitTargetModel) currentModuleStatus() *moduleStatus {
	if len(m.pathViewer.Path) == 0 {
		return nil
	}
	node := m.pathViewer.Path[m.pathViewer.SelectedLevel]
	if node == nil {
		return nil
	}
	modulePath := m.extractModulePath(node)
	repoRoot := m.extractRepoRoot(node)
	cacheKey := fmt.Sprintf("%s::%s", repoRoot, modulePath)
	status := m.statusCache[cacheKey]
	if status == nil || !status.Loaded {
		return nil
	}
	return status
}

// buildCommitGroupPaths builds the list of all paths in the commit group.
// Includes the primary module and all its companions.
func (m CommitTargetModel) buildCommitGroupPaths(modulePath string, status *moduleStatus) (paths []string) {
	// Always include the primary module path
	paths = append(paths, modulePath)

	// Add companion paths from status (which comes from node data CompanionDirs)
	if status == nil {
		goto end
	}
	for _, member := range status.CommitGroupMembers {
		if !member.IsCompanion {
			continue
		}
		fullPath := member.RelPath
		if modulePath != "" {
			fullPath = modulePath + "/" + member.RelPath
		}
		paths = append(paths, fullPath)
	}

end:
	return paths
}

// extractCompanionDirs extracts CompanionDirs from a tree node's ModuleNodeData.
func (m CommitTargetModel) extractCompanionDirs(node *teatree.Node[gompkg.GomionNodeData]) []gompkg.CompanionDir {
	iface := *node.Data()
	moduleData, ok := iface.(*gompkg.ModuleNodeData)
	if !ok {
		return nil
	}
	return moduleData.CompanionDirs
}

// extractModulePath extracts the relative module path from repo root
func (m CommitTargetModel) extractModulePath(node *teatree.Node[gompkg.GomionNodeData]) string {
	var ok bool
	var relPath dt.RelDirPath
	var err error

	iface := *node.Data()
	moduleData, ok := iface.(*gompkg.ModuleNodeData)
	if !ok {
		// Not a ModuleNode - fallback to display name
		m.Logger.Info("extractModulePath: not a ModuleNodeData, using display name",
			"display_name", node.Name())
		return node.Name()
	}

	m.Logger.Info("extractModulePath: calculating relative path",
		"module_dir", moduleData.ModuleDir,
		"repo_root", moduleData.RepoRoot,
		"module_path", moduleData.ModulePath)

	// Calculate relative path from repo root to module directory
	relPath, err = moduleData.ModuleDir.Rel(moduleData.RepoRoot)
	if err != nil {
		m.Logger.Error("Failed to calculate relative module path",
			"module_dir", moduleData.ModuleDir,
			"repo_root", moduleData.RepoRoot,
			"error", err)
		// Fallback to empty string for root module
		return ""
	}

	m.Logger.Info("extractModulePath: calculated relative path",
		"rel_path", relPath)

	// Normalize: "." means root module, which is stored as empty string in commit plan
	if string(relPath) == "." {
		return ""
	}

	return string(relPath)
}

// extractRepoRoot extracts the repo root from a selected node
func (m CommitTargetModel) extractRepoRoot(node *teatree.Node[gompkg.GomionNodeData]) dt.DirPath {
	iface := *node.Data()
	moduleData, ok := iface.(*gompkg.ModuleNodeData)
	if !ok {
		// Not a ModuleNode - fallback to current repo
		return m.UserRepo.Root
	}
	return moduleData.RepoRoot
}

// Breadcrumb implements StackViewer.
func (m CommitTargetModel) Breadcrumb() teacrumbs.Crumb {
	return teacrumbs.NewCrumb(m.repoLabel, &teacrumbs.CrumbArgs{Short: m.repoShort})
}

// OnEnter implements StackViewer
func (m CommitTargetModel) OnEnter() tea.Cmd {
	return m.Init()
}

// OnExit implements StackViewer
func (m CommitTargetModel) OnExit() tea.Cmd {
	return nil
}

// CanDrillDown implements StackViewer
func (m CommitTargetModel) CanDrillDown() bool {
	return len(m.pathViewer.Path) > 0
}

// CanDrillUp implements StackViewer
func (m CommitTargetModel) CanDrillUp() bool {
	return true
}

// HandleDrillDown implements StackViewer - creates FileIntentModel for selected module
func (m CommitTargetModel) HandleDrillDown(msg DrillDownMsg, args DrillDownArgs) (StackViewer, error) {
	var err error
	var modulePath dt.RelDirPath
	var targetRepo *gitutils.Repo
	var targetCommitPlan *gompkg.CommitPlan
	var fs *gompkg.PlanFileset
	var viewer StackViewer

	// Only support FileIntentUI and TaggingUI drill-down
	if msg.Selector != FileIntentUI && msg.Selector != TaggingUI {
		return nil, fmt.Errorf("unsupported drill-down selector: %s", msg.Selector)
	}

	// Get module path from message (empty string means root module)
	modulePath = dt.RelDirPath(msg.ModulePath)

	args.Logger.Info("CommitTargetModel.HandleDrillDown",
		"selector", msg.Selector,
		"module_path", modulePath,
		"repo_root", msg.RepoRoot)

	// Determine target repo (may be different from current repo)
	if msg.RepoRoot != "" && msg.RepoRoot != args.UserRepo.Root {
		// Different repo - open it
		targetRepo, err = gitutils.OpenRepo(args.Context, msg.RepoRoot)
		if err != nil {
			args.Logger.Error("Failed to open target repo", "repo_root", msg.RepoRoot, "error", err)
			return nil, fmt.Errorf("failed to open repo %s: %w", msg.RepoRoot, err)
		}
	} else {
		// Same repo
		targetRepo = args.UserRepo
	}

	// TaggingUI: load commit plan for annotation persistence, then create TaggingModel
	if msg.Selector == TaggingUI {
		args.Logger.Info("Creating TaggingModel",
			"module_path", modulePath,
			"repo_root", targetRepo.Root)

		// Load commit plan for annotation persistence
		targetCommitPlan, err = args.CommitPlans.GetOrLoad(targetRepo.Root, gomcfg.CommitPlanV1Args{
			CommitScope: args.CommitScope,
			ModulePath:  modulePath,
		})
		if err != nil {
			args.Logger.Warn("Failed to load commit plan for tagging annotations, continuing without persistence",
				"repo_root", targetRepo.Root,
				"error", err)
			err = nil
		}

		taggingModel := NewTaggingModel(TaggingModelArgs{
			Context:     args.Context,
			Logger:      args.Logger,
			Repo:        targetRepo,
			ModulePath:  modulePath,
			Width:       args.Width,
			Height:      args.Height,
			CommitPlan:  targetCommitPlan,
			Palette:     args.Palette,
			Theme:       args.Theme,
			KeyRegistry: args.KeyRegistry,
		})
		viewer = &taggingModel
		goto end
	}

	// FileIntentUI: load commit plan and create FileIntentModel

	// Get or load commit plan from service (ensures single instance per repo)
	targetCommitPlan, err = args.CommitPlans.GetOrLoad(targetRepo.Root, gomcfg.CommitPlanV1Args{
		CommitScope: args.CommitScope,
		ModulePath:  modulePath,
	})
	if err != nil {
		args.Logger.Error("Failed to get/load commit plan", "repo_root", targetRepo.Root, "error", err)
		return nil, fmt.Errorf("failed to get commit plan for %s: %w", targetRepo.Root, err)
	}

	// Get or create module plan for the target
	fs, err = targetCommitPlan.FindPlanFileset(modulePath)
	if err != nil {
		args.Logger.Info("Plan fileset not found, creating new one",
			"module_path", modulePath,
			"repo_root", targetRepo.Root)
		// Create a new empty fileset for this module
		fs = gompkg.NewPlanFileset(targetCommitPlan, modulePath)
		targetCommitPlan.Filesets = append(targetCommitPlan.Filesets, fs)
		err = nil
	}

	// Ensure each commit group path has a PlanFileset
	if len(msg.CommitGroupPaths) > 0 {
		for _, cp := range msg.CommitGroupPaths {
			cpPath := dt.RelDirPath(cp)
			_, fsErr := targetCommitPlan.FindPlanFileset(cpPath)
			if fsErr != nil {
				newFS := gompkg.NewPlanFileset(targetCommitPlan, cpPath)
				targetCommitPlan.Filesets = append(targetCommitPlan.Filesets, newFS)
			}
		}
	}

	// Create FileIntentModel
	args.Logger.Info("Creating FileIntentModel",
		"module_path", modulePath,
		"repo_root", targetRepo.Root,
		"commit_group_paths", msg.CommitGroupPaths)

	{
		// Convert commit group paths to dt.RelDirPath
		var commitGroupPaths []dt.RelDirPath
		for _, cp := range msg.CommitGroupPaths {
			commitGroupPaths = append(commitGroupPaths, dt.RelDirPath(cp))
		}

		newModel := NewFileIntentModel(FileIntentModelArgs{
			Context:          args.Context,
			Logger:           args.Logger,
			UserRepo:         targetRepo,
			ModulePath:       modulePath,
			CommitPlan:       targetCommitPlan,
			CommitScope:      args.CommitScope,
			Width:            args.Width,
			Height:           args.Height,
			PlanFileset:      fs,
			HasDependencies:  msg.HasDependencies,
			CommitGroupPaths: commitGroupPaths,
			Palette:          args.Palette,
			Theme:            args.Theme,
			KeyRegistry:      args.KeyRegistry,
		})
		viewer = &newModel
	}

end:
	return viewer, err
}

// ContentHeight implements StackViewer
func (m CommitTargetModel) ContentHeight() int {
	return m.height
}

// ContentWidth implements StackViewer
func (m CommitTargetModel) ContentWidth() int {
	return m.width
}

//goland:noinspection GoUnusedConst

// selectBestChild chooses the best child using metadata
// Priority: Executables > Libraries > Tests
// Then by max depth (longer chain better — shows full scope of changes)
// Then by reference count (higher better, as tiebreaker)
func selectBestChild(children []*teatree.Node[gompkg.GomionNodeData], meta map[*teatree.Node[gompkg.GomionNodeData]]*gompkg.NodeMeta) (*teatree.Node[gompkg.GomionNodeData], error) {
	var best *teatree.Node[gompkg.GomionNodeData]
	var bestMeta *gompkg.NodeMeta
	var childMeta *gompkg.NodeMeta
	var child *teatree.Node[gompkg.GomionNodeData]

	if len(children) == 0 {
		return nil, fmt.Errorf("no children")
	}

	best = children[0]
	bestMeta = meta[best]

	for _, child = range children[1:] {
		childMeta = meta[child]

		// Priority 1: Module kind (Exe > Lib > Test > Unspecified)
		if childMeta.ModuleKindSet && bestMeta.ModuleKindSet {
			childKind := childMeta.ModuleKind
			bestKind := bestMeta.ModuleKind

			// Convert TestKind to lowest priority (-1)
			if childKind == gompkg.TestKind {
				childKind = -1
			}
			if bestKind == gompkg.TestKind {
				bestKind = -1
			}

			if childKind > bestKind {
				best = child
				bestMeta = childMeta
				continue
			}
			if childKind < bestKind {
				continue
			}
		}

		// Priority 2: Max depth (longer chain better)
		// With shared Node[T] instances, longest chain is the primary signal
		if childMeta.MaxDepth > bestMeta.MaxDepth {
			best = child
			bestMeta = childMeta
			continue
		}
		if childMeta.MaxDepth < bestMeta.MaxDepth {
			continue
		}

		// Priority 3: Reference count (higher better, as tiebreaker)
		if childMeta.ReferenceCount > bestMeta.ReferenceCount {
			best = child
			bestMeta = childMeta
		}
	}

	return best, nil
}

// kindDeterminer determines module kind based on the node type
func kindDeterminer(node *teatree.Node[gompkg.GomionNodeData]) (kind gompkg.TargetKind, ok bool) {
	var modulePath string
	var detectedKind gompkg.TargetKind

	iface := *node.Data()
	moduleData, isModule := iface.(*gompkg.ModuleNodeData)
	if !isModule {
		goto end
	}

	// Get module path
	modulePath = string(moduleData.ModulePath)

	// Determine kind based on module path
	// Simple heuristics:
	// - Contains "/cmd/" or ends with "/cmd" → Exe
	// - Is "test", "tests", or contains "/test/", "/tests/" → Test
	// - Otherwise → Lib
	switch {
	case modulePath == "test" || modulePath == "tests":
		detectedKind = gompkg.TestKind
	case len(modulePath) >= 4 && modulePath[len(modulePath)-4:] == "/cmd":
		detectedKind = gompkg.ExeKind
	case len(modulePath) >= 5 && (modulePath[len(modulePath)-5:] == "/test" || modulePath[len(modulePath)-6:] == "/tests"):
		detectedKind = gompkg.TestKind
	default:
		// Check for /cmd/, /test/, /tests/ in path
		for i := 0; i < len(modulePath)-4; i++ {
			if modulePath[i] == '/' {
				if i+5 <= len(modulePath) && modulePath[i:i+5] == "/cmd/" {
					detectedKind = gompkg.ExeKind
					goto end
				}
				if i+6 <= len(modulePath) && modulePath[i:i+6] == "/test/" {
					detectedKind = gompkg.TestKind
					goto end
				}
				if i+7 <= len(modulePath) && modulePath[i:i+7] == "/tests/" {
					detectedKind = gompkg.TestKind
					goto end
				}
			}
		}
		detectedKind = gompkg.LibKind
	}

	ok = true
end:
	return detectedKind, ok
}

// BuildGuideData returns context-aware workflow guidance for the commit target view.
func (m CommitTargetModel) BuildGuideData() (data teaguide.GuideData) {
	var recommended []teaguide.GuideItem
	var available []teaguide.GuideItem
	var blocked []teaguide.GuideItem

	data.Title = "What's Next?"

	status := m.currentModuleStatus()

	// Determine recommended action based on selected node state
	if len(m.pathViewer.Path) == 0 {
		recommended = append(recommended, teaguide.GuideItem{
			KeyDisplay: "",
			Label:      "Navigate to a module",
			Prose:      "Use arrow keys to select a module from the dependency tree.",
		})
	} else {
		node := m.pathViewer.Path[m.pathViewer.SelectedLevel]
		isLeaf := node != nil && !node.HasChildren()

		switch {
		case node == nil:
			recommended = append(recommended, teaguide.GuideItem{
				KeyDisplay: "",
				Label:      "Select a module",
				Prose:      "Navigate to a module in the tree to see its status.",
			})

		case !isLeaf:
			recommended = append(recommended, teaguide.GuideItem{
				KeyDisplay: "",
				Label:      "Select a leaf module first",
				Prose:      "Leaf modules (no in-flux dependencies) must be committed and tagged before their dependents. Navigate deeper into the tree.",
			})
			if status != nil && status.CommitGroupDirty {
				blocked = append(blocked, teaguide.GuideItem{
					Label:       "Commit this module",
					BlockReason: "has in-flux dependencies that must be tagged first",
				})
			}

		case status == nil || !status.Loaded:
			recommended = append(recommended, teaguide.GuideItem{
				KeyDisplay: "",
				Label:      "Loading module status...",
				Prose:      "Module status is being loaded. Please wait.",
			})

		case status.CommitGroupDirty:
			recommended = append(recommended, teaguide.GuideItem{
				ActionKey:  "enter",
				KeyDisplay: "[Enter]",
				Label:      "Select Module",
				Prose:      "This module has uncommitted changes. Enter to assign file intents and prepare a commit.",
			})

		default:
			// Clean module — tag it
			recommended = append(recommended, teaguide.GuideItem{
				ActionKey:  "enter",
				KeyDisplay: "[Enter]",
				Label:      "Tag Module",
				Prose:      "This module is committed. Enter to review and create a version tag.",
			})
		}
	}

	// Available actions (derived from key registry)
	available = append(available,
		teaguide.NewGuideItem(m.keyMeta("commit-target.toggle-pane"), nil),
		teaguide.NewGuideItem(m.keyMeta("app.refresh"), nil),
		teaguide.NewGuideItem(m.keyMeta("app.help"), nil),
		teaguide.NewGuideItem(m.keyMeta("commit-target.quit"), nil),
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
