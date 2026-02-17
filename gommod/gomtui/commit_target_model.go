package gomtui

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/bubbledep"
	"github.com/mikeschinkel/gomion/gommod/bubblestatus"
	"github.com/mikeschinkel/gomion/gommod/bubbleutils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// CommitTargetModel shows dependency tree of in-flux modules
// User selects a module, then drills down to FileIntentModel
type CommitTargetModel struct {
	Keys     CommitTargetKeyMap // Keyboard bindings
	help     help.Model         // Help component for rendering key bindings
	Logger   *slog.Logger
	context  context.Context
	UserRepo *gitutils.Repo

	// UI components
	pathViewer bubbledep.PathViewerModel
	appModel   *AppModel // Reference to app for accessing app-level keys

	// Dimensions
	width  int
	height int

	// State
	tree     *bubbledep.Tree
	selected bubbledep.Node // Currently selected node
	scanDirs []string       // Directories being scanned for modules
}

// Ensure CommitTargetModel implements UIViewer
var _ UIViewer = (*CommitTargetModel)(nil)

// CommitTargetModelArgs contains arguments for creating CommitTargetModel
type CommitTargetModelArgs struct {
	AppModel *AppModel
	Width    int
	Height   int
	ScanDirs []string
}

// NewCommitTargetModel creates a new commit target selection model
func NewCommitTargetModel(args CommitTargetModelArgs) CommitTargetModel {
	return CommitTargetModel{
		Keys:     DefaultCommitTargetKeyMap(),
		help:     help.New(),
		Logger:   args.AppModel.Logger,
		context:  args.AppModel.context,
		UserRepo: args.AppModel.UserRepo,
		appModel: args.AppModel,
		width:    args.Width,
		height:   args.Height,
		scanDirs: args.ScanDirs,
	}
}

// Initialize builds the dependency tree and sets up the path viewer
func (m CommitTargetModel) Initialize(config *gompkg.Config) (CommitTargetModel, error) {
	var err error
	var tree *bubbledep.Tree
	var metadata map[*bubbledep.Tree]*gompkg.NodeMeta
	var selector func(parent *bubbledep.Tree, children []*bubbledep.Tree) (*bubbledep.Tree, error)
	var contentHeight int
	var leftWidth int

	// Build dependency tree
	buildArgs := &gompkg.BuildDependencyTreeArgs{
		Config: config,
		Logger: m.Logger,
	}

	tree, err = gompkg.BuildDependencyTree(m.context, m.UserRepo.Root, buildArgs)
	if err != nil {
		m.Logger.Error("Failed to build dependency tree", "error", err)
		goto end
	}

	m.tree = tree

	// Analyze tree to compute metadata
	metadata = gompkg.AnalyzeTree(tree, kindDeterminer)

	// Create selector that captures metadata in closure
	selector = func(parent *bubbledep.Tree, children []*bubbledep.Tree) (*bubbledep.Tree, error) {
		return selectBestChild(children, metadata)
	}

	// Create path viewer with selector
	m.pathViewer = bubbledep.NewPathViewer(tree, bubbledep.PathViewerArgs{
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
	if m.tree == nil {
		return nil
	}
	return m.pathViewer.Init()
}

// Update implements tea.Model
func (m CommitTargetModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	if m.tree == nil {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Update dimensions (View() will recalculate pane sizes)
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.Keys.Back):
			// Go back (if possible) - always handle this without delegating
			cmd = func() tea.Msg {
				return DrillUpMsg{}
			}
			return m, cmd

		case key.Matches(msg, m.Keys.Select):
			// If dropdown is open, delegate to pathViewer to handle selection
			if m.pathViewer.DropdownOpen {
				var viewerCmd tea.Cmd
				var updatedModel tea.Model
				updatedModel, viewerCmd = m.pathViewer.Update(msg)
				m.pathViewer = updatedModel.(bubbledep.PathViewerModel)
				return m, viewerCmd
			}

			// Dropdown is closed - drill down to FileIntentModel
			if len(m.pathViewer.Path) == 0 {
				return m, nil
			}
			currentTree := m.pathViewer.Path[m.pathViewer.SelectedLevel]
			m.selected = currentTree.Node
			if m.selected == nil {
				return m, nil
			}

			// Extract module path and repo root from selected node
			modulePath := m.extractModulePath(m.selected)
			repoRoot := m.extractRepoRoot(m.selected)

			// Check if selected node has dependencies (non-leaf)
			hasDependencies := len(m.selected.Dependencies()) > 0

			// Create breadcrumb text (use repo base name for root modules)
			breadcrumbText := modulePath
			if breadcrumbText == "" {
				breadcrumbText = string(repoRoot.Base())
			}

			cmd = func() tea.Msg {
				return DrillDownMsg{
					Selector:        FileIntentUI,
					ModulePath:      modulePath,
					RepoRoot:        repoRoot,
					Breadcrumb:      Breadcrumb{Text: breadcrumbText},
					HasDependencies: hasDependencies,
				}
			}
			return m, cmd
		}
	}

	// Delegate all other keys to path viewer (for navigation: up/down/space)
	var viewerCmd tea.Cmd
	var updatedModel tea.Model
	updatedModel, viewerCmd = m.pathViewer.Update(msg)
	m.pathViewer = updatedModel.(bubbledep.PathViewerModel)
	if viewerCmd != nil {
		cmd = tea.Batch(cmd, viewerCmd)
	}

	return m, cmd
}

// calculateLeftPaneWidth determines the width needed for the left pane
// based on the longest line in the path viewer
func (m CommitTargetModel) calculateLeftPaneWidth() int {
	var maxLen int
	var lineLen int
	var tree *bubbledep.Tree
	var promptLen int

	// Check prompt length
	if m.pathViewer.Prompt != "" {
		promptLen = len(m.pathViewer.Prompt) + 1 // +1 for leading space
		if promptLen > maxLen {
			maxLen = promptLen
		}
	}

	// Check each path item (prefix + name)
	for _, tree = range m.pathViewer.Path {
		// Format: " ▶ <name>" or "   <name>" (prefix is 3 chars + space)
		lineLen = 4 + len(tree.Node.DisplayName())
		if lineLen > maxLen {
			maxLen = lineLen
		}
	}

	// Add space for borders (2) and internal padding (2)
	return maxLen + 4
}

// CanView implements UIViewer
func (m CommitTargetModel) CanView() bool {
	return m.width > 0 && m.height > 0
}

// GetKeyBindings implements UIViewer - returns view-specific key bindings
func (m CommitTargetModel) GetKeyBindings() []bubbleutils.KeyMeta {
	return []bubbleutils.KeyMeta{
		{
			ID:             bubbleutils.MustParseKeyIdentifier("commit-target.select"),
			Binding:        m.Keys.Select,
			StatusBar:      true,
			StatusBarLabel: "Select",
			HelpModal:      true,
			Category:       "Navigation",
			HelpText:       "Drill down to selected module's files",
		},
		{
			ID:             bubbleutils.MustParseKeyIdentifier("commit-target.quit"),
			Binding:        m.appModel.Keys.Quit,
			StatusBar:      true,
			StatusBarLabel: "Quit",
			HelpModal:      true,
			Category:       "System",
			HelpText:       "Quit application (from top level)",
		},
	}
}

// StatusMenuItems implements UIViewer - returns dynamic status bar menu items.
func (m CommitTargetModel) StatusMenuItems() []bubblestatus.MenuItem {
	return []bubblestatus.MenuItem{
		bubblestatus.NewMenuItemFromBinding(m.Keys.Select, "Select"),
		bubblestatus.NewMenuItemFromBinding(m.appModel.Keys.Quit, "Quit"),
	}
}

// StatusIndicators implements UIViewer - returns right-side status indicators.
func (m CommitTargetModel) StatusIndicators() []bubblestatus.StatusIndicator {
	return nil
}

// View implements tea.Model
func (m CommitTargetModel) View() string {
	var sb strings.Builder
	var leftPane string
	var rightPane string
	var rightPaneContent string
	var body, footer string
	var contentHeight int
	var leftWidth int
	var rightWidth int

	// Calculate dimensions (breadcrumb takes 1 line, footer takes 1 line)
	contentHeight = m.height - 2

	// Calculate left pane width based on content (longest line + borders + padding)
	leftWidth = m.calculateLeftPaneWidth()
	rightWidth = m.width - leftWidth

	// Guard: Ensure rightWidth is reasonable
	if rightWidth < 10 {
		// Terminal too narrow - just show left pane
		return m.pathViewer.View()
	}

	// Update pathViewer dimensions with calculated width
	m.pathViewer.Width = leftWidth
	m.pathViewer.Height = contentHeight

	// Left pane: bubbledep PathViewer (already has its own dimensions set)
	leftPane = m.pathViewer.View()

	// Right pane: module info with border and padding
	rightPaneContent = m.renderModuleInfo(rightWidth - 4) // -4 for border (2) and padding (2)
	rightPane = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Width(rightWidth-2).     // -2 for border
		Height(contentHeight-2). // -2 for border
		Padding(0, 1).           // 1 column padding left and right
		Render(rightPaneContent)

	// Combine panes horizontally
	body = lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)

	// Footer - Status bar is now handled by AppModel
	footer = ""

	// Assemble view (no trailing newline - AppModel adds status bar)
	sb.WriteString(body)
	sb.WriteString(footer)
	return sb.String()
}

// renderModuleInfo renders the right pane showing module metadata and scan info
// maxWidth is the maximum width for content (truncates if needed)
func (m CommitTargetModel) renderModuleInfo(maxWidth int) string {
	var sb strings.Builder
	var dir string
	var line string
	var currentTree *bubbledep.Tree
	var node bubbledep.Node
	var deps []*bubbledep.Tree

	// Guard: Ensure maxWidth is reasonable
	if maxWidth < 10 {
		return "Terminal too narrow"
	}

	// Module information (if selected)
	if len(m.pathViewer.Path) == 0 {
		sb.WriteString("No project repo available\n")
		goto end
	}

	currentTree = m.pathViewer.Path[m.pathViewer.SelectedLevel]
	node = currentTree.Node

	line = node.DisplayName()
	// Guard: Only truncate if line is too long AND maxWidth is sufficient
	if len(line) > maxWidth-6 && maxWidth > 15 { // -6 for "Module: "
		line = line[:maxWidth-9] + "..." // -9 for "Module: " + "..."
	}
	sb.WriteString(fmt.Sprintf("Module: %s\n", line))

	deps = currentTree.Children
	sb.WriteString(fmt.Sprintf("\nDependencies: %d\n", len(deps)))

	// Scan directories section (always shown)
	sb.WriteString("\nScan Directories\n")
	if len(m.scanDirs) == 0 {
		sb.WriteString("  (none)\n\n")
		goto end
	}

	for _, dir = range m.scanDirs {
		line = dir
		// Guard: Only truncate if line is too long AND maxWidth is sufficient
		if len(line) > maxWidth-2 && maxWidth > 10 { // -2 for indent
			line = line[:maxWidth-5] + "..." // -5 for indent + "..."
		}
		sb.WriteString(fmt.Sprintf("  %s\n", line))
	}
	sb.WriteString("\n")

end:
	return sb.String()
}

// extractModulePath extracts the relative module path from repo root
func (m CommitTargetModel) extractModulePath(node bubbledep.Node) string {
	var moduleNode *gompkg.ModuleNode
	var ok bool
	var relPath dt.RelDirPath
	var err error

	// Check if this is a ModuleNode
	moduleNode, ok = node.(*gompkg.ModuleNode)
	if !ok {
		// Not a ModuleNode - fallback to display name
		m.Logger.Info("extractModulePath: not a ModuleNode, using display name",
			"display_name", node.DisplayName())
		return node.DisplayName()
	}

	m.Logger.Info("extractModulePath: calculating relative path",
		"module_dir", moduleNode.ModuleDir,
		"repo_root", moduleNode.RepoRoot,
		"module_path", moduleNode.ModulePath)

	// Calculate relative path from repo root to module directory
	relPath, err = moduleNode.ModuleDir.Rel(moduleNode.RepoRoot)
	if err != nil {
		m.Logger.Error("Failed to calculate relative module path",
			"module_dir", moduleNode.ModuleDir,
			"repo_root", moduleNode.RepoRoot,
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
func (m CommitTargetModel) extractRepoRoot(node bubbledep.Node) dt.DirPath {
	var moduleNode *gompkg.ModuleNode
	var ok bool

	// Check if this is a ModuleNode
	moduleNode, ok = node.(*gompkg.ModuleNode)
	if !ok {
		// Not a ModuleNode - fallback to current repo
		return m.UserRepo.Root
	}

	// Return the repo root from the module node
	return moduleNode.RepoRoot
}

// OnEnter implements UIViewer
func (m CommitTargetModel) OnEnter() tea.Cmd {
	return m.Init()
}

// OnExit implements UIViewer
func (m CommitTargetModel) OnExit() tea.Cmd {
	return nil
}

// CanDrillDown implements UIViewer
func (m CommitTargetModel) CanDrillDown() bool {
	return len(m.pathViewer.Path) > 0
}

// CanDrillUp implements UIViewer
func (m CommitTargetModel) CanDrillUp() bool {
	return true
}

// HandleDrillDown implements UIViewer - creates FileIntentModel for selected module
func (m CommitTargetModel) HandleDrillDown(msg DrillDownMsg, ctx AppDrillDownContext) (UIViewer, error) {
	var err error
	var modulePath dt.RelDirPath
	var targetRepo *gitutils.Repo
	var targetCommitPlan *gompkg.CommitPlan
	var fs *gompkg.PlanFileset

	// Only support FileIntentUI drill-down
	if msg.Selector != FileIntentUI {
		return nil, fmt.Errorf("unsupported drill-down selector: %s", msg.Selector)
	}

	// Get module path from message (empty string means root module)
	modulePath = dt.RelDirPath(msg.ModulePath)

	ctx.Logger.Info("CommitTargetModel.HandleDrillDown",
		"module_path", modulePath,
		"repo_root", msg.RepoRoot)

	// Determine target repo (may be different from current repo)
	if msg.RepoRoot != "" && msg.RepoRoot != ctx.UserRepo.Root {
		// Different repo - open it
		targetRepo, err = gitutils.OpenRepo(msg.RepoRoot)
		if err != nil {
			ctx.Logger.Error("Failed to open target repo", "repo_root", msg.RepoRoot, "error", err)
			return nil, fmt.Errorf("failed to open repo %s: %w", msg.RepoRoot, err)
		}
	} else {
		// Same repo
		targetRepo = ctx.UserRepo
	}

	// Get or load commit plan from service (ensures single instance per repo)
	targetCommitPlan, err = ctx.CommitPlans.GetOrLoad(targetRepo.Root, gomcfg.CommitPlanV1Args{
		CommitScope: ctx.CommitScope,
		ModulePath:  modulePath,
	})
	if err != nil {
		ctx.Logger.Error("Failed to get/load commit plan", "repo_root", targetRepo.Root, "error", err)
		return nil, fmt.Errorf("failed to get commit plan for %s: %w", targetRepo.Root, err)
	}

	// Get or create module plan for the target
	fs, err = targetCommitPlan.FindPlanFileset(modulePath)
	if err != nil {
		ctx.Logger.Info("Plan fileset not found, creating new one",
			"module_path", modulePath,
			"repo_root", targetRepo.Root)
		// Create a new empty fileset for this module
		fs = gompkg.NewPlanFileset(targetCommitPlan, modulePath)
		targetCommitPlan.Filesets = append(targetCommitPlan.Filesets, fs)
	}

	// Create FileIntentModel
	ctx.Logger.Info("Creating FileIntentModel",
		"module_path", modulePath,
		"repo_root", targetRepo.Root)

	newModel := NewFileIntentModel(FileIntentModelArgs{
		Context:         ctx.Context,
		Logger:          ctx.Logger,
		UserRepo:        targetRepo,
		ModulePath:      modulePath,
		CommitPlan:      targetCommitPlan,
		CommitScope:     ctx.CommitScope,
		Width:           ctx.Width,
		Height:          ctx.Height,
		PlanFileset:     fs,
		HasDependencies: msg.HasDependencies,
	})

	return &newModel, nil
}

// ContentHeight implements UIViewer
func (m CommitTargetModel) ContentHeight() int {
	return m.height
}

// ContentWidth implements UIViewer
func (m CommitTargetModel) ContentWidth() int {
	return m.width
}

//goland:noinspection GoUnusedConst

// selectBestChild chooses the best child using metadata
// Priority: Executables > Libraries > Tests
// Then by reference count (higher better)
// Then by max depth (longer better)
func selectBestChild(children []*bubbledep.Tree, meta map[*bubbledep.Tree]*gompkg.NodeMeta) (*bubbledep.Tree, error) {
	var best *bubbledep.Tree
	var bestMeta *gompkg.NodeMeta
	var childMeta *gompkg.NodeMeta
	var child *bubbledep.Tree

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

		// Priority 2: Reference count (higher better)
		if childMeta.ReferenceCount > bestMeta.ReferenceCount {
			best = child
			bestMeta = childMeta
			continue
		}
		if childMeta.ReferenceCount < bestMeta.ReferenceCount {
			continue
		}

		// Priority 3: Max depth (longer better)
		if childMeta.MaxDepth > bestMeta.MaxDepth {
			best = child
			bestMeta = childMeta
		}
	}

	return best, nil
}

// kindDeterminer determines module kind based on the node type
func kindDeterminer(node bubbledep.Node) (kind gompkg.TargetKind, ok bool) {
	var moduleNode *gompkg.ModuleNode
	var isModule bool
	var modulePath string
	var detectedKind gompkg.TargetKind

	// Check if this is a ModuleNode
	moduleNode, isModule = node.(*gompkg.ModuleNode)
	if !isModule {
		goto end
	}

	// Get module path
	modulePath = string(moduleNode.ModulePath)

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
