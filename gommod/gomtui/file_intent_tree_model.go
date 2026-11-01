package gomtui

import (
	"image/color"
	"log/slog"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// FileIntentTreeModel wraps teatree.Model for hierarchical file display
type FileIntentTreeModel struct {
	Logger *slog.Logger
	model  teatree.TreeModel[teatree.File]
}
type FileIntentTreeModelArgs struct {
	CommitPlan       *gompkg.CommitPlan
	Height           int
	IntentFunc       func(dt.RelFilepath) gomion.FileIntent
	Logger           *slog.Logger
	CommitScope      gomion.CommitScope // Module or Repo scope
	ModulePath       dt.RelDirPath      // For module scope filtering
	CommitGroupPaths []dt.RelDirPath    // All paths in the commit group (primary + companions)
	Colors           GomionColors       // Domain colors for intent rendering
}

// NewFileIntentTreeModel creates a new folder tree model from a flat list of files
func NewFileIntentTreeModel(args FileIntentTreeModelArgs) (m FileIntentTreeModel) {

	files := args.CommitPlan.FilesSlice()

	// Filter files based on commit scope via gompkg
	filter := &gompkg.FileScopeFilter{
		CommitScope:      args.CommitScope,
		ModulePath:       args.ModulePath,
		CommitGroupPaths: args.CommitGroupPaths,
		PlanFilesets:     args.CommitPlan.Filesets,
	}
	files = filter.FilterFiles(files)

	// Determine root node name (module/repo directory name)
	// For commit group mode: use repo name as synthetic root (member files have full relative paths)
	// For root modules: use repo name as synthetic root
	// For non-root modules: use empty root (files already have module prefix)
	var rootName string
	switch {
	case len(args.CommitGroupPaths) > 0:
		// Commit group: files have full paths like "dtx/test/go.mod"
		// Use repo base name as root so single-child collapsing merges naturally
		rootName = filepath.Base(string(args.CommitPlan.RepoRoot))
	case args.ModulePath.IsRoot():
		rootName = filepath.Base(string(args.CommitPlan.RepoRoot))
	default:
		// For non-root modules, use empty root to avoid duplication
		// Files have paths like "dtx/file.go" which already contain the module prefix
		rootName = ""
	}

	tree := NewFileIntentTree(files, rootName, args.IntentFunc, args.Colors)

	// Create BubbleTea model
	m.model = teatree.NewTreeModel(tree.tree, args.Height)
	m.Logger = args.Logger

	return m
}

// NewEmptyFileIntentTreeModel creates an empty tree with a message
func NewEmptyFileIntentTreeModel(message string, height int, intentionFn func(dt.RelFilepath) gomion.FileIntent, colors GomionColors, logger *slog.Logger) FileIntentTreeModel {
	// Create a single node with the message
	nodes := []*teatree.FileNode{
		teatree.NewNode("empty", message, teatree.File{
			Path: dt.RelFilepath(""),
		}),
	}

	tree := teatree.NewTree[teatree.File](nodes, &teatree.TreeArgs[teatree.File]{
		NodeProvider: NewFileIntentNodeProvider(intentionFn, colors),
	})

	return FileIntentTreeModel{
		model:  teatree.NewTreeModel(tree, height),
		Logger: logger,
	}
}

func (m FileIntentTreeModel) HasTree() bool {
	return m.model.Tree() != nil
}

// Init initializes the model
func (m FileIntentTreeModel) Init() tea.Cmd {
	return m.model.Init()
}

// Update handles messages and updates the model
func (m FileIntentTreeModel) Update(msg tea.Msg) (_ FileIntentTreeModel, cmd tea.Cmd) {
	// Handle refreshTableMsg to trigger tree re-render (for intent changes)
	m.Logger.Info("FileIntentTreeModel.Update()", teaMsgAttrs(msg))
	switch msg := msg.(type) {
	case refreshTableMsg:
		// Tree nodes get their styling from the node provider which queries intentions
		// Just re-rendering will pick up the new intent colors
		// Force a refresh by calling the model's update with nil to trigger re-render
	default:
		m.Logger.Info("teatree.Model.Update()", teaMsgAttrs(msg))
		m.model, cmd = m.model.Update(msg)
	}
	return m, cmd
}

// View renders the tree
func (m FileIntentTreeModel) View() tea.View {
	return m.model.View()
}

// SelectedFile returns the currently selected file/folder
func (m FileIntentTreeModel) SelectedFile() *teatree.File {
	node := m.model.FocusedNode()
	if node == nil {
		return nil
	}
	return node.Data()
}

// SelectedFilePath returns the real file path from the selected node
// This uses the node's text field, which contains the unprefixed path for file I/O
func (m FileIntentTreeModel) SelectedFilePath() dt.RelFilepath {
	node := m.model.FocusedNode()
	if node == nil {
		return ""
	}
	return dt.RelFilepath(node.Text())
}

// FocusedNode returns the currently selected node
func (m FileIntentTreeModel) FocusedNode() *teatree.FileNode {
	return m.model.FocusedNode()
}

// Tree returns the underlying tree structure
func (m FileIntentTreeModel) Tree() *teatree.Tree[teatree.File] {
	return m.model.Tree()
}

// SetFocusedNode sets the focused node by ID
func (m FileIntentTreeModel) SetFocusedNode(nodeID string) {
	m.model = m.model.SetFocusedNode(nodeID)
}

// SetSize updates the model dimensions
func (m FileIntentTreeModel) SetSize(width, height int) FileIntentTreeModel {
	m.model = m.model.SetSize(width, height)
	return m
}

// MaxVisibleWidth calculates the actual width of the longest rendered line
func (m FileIntentTreeModel) MaxVisibleWidth() int {
	return m.model.MaxLineWidth()
}

// LayoutWidth returns the width this component needs for layout purposes.
func (m FileIntentTreeModel) LayoutWidth() int {
	return m.MaxVisibleWidth()
}

// WithFrame sets a lipgloss style for a self-managed border+padding frame.
func (m FileIntentTreeModel) WithFrame(style lipgloss.Style) FileIntentTreeModel {
	m.model = m.model.WithFrame(style)
	return m
}

// WithHeader sets an optional header line rendered inside the frame, above tree content.
func (m FileIntentTreeModel) WithHeader(text string, style lipgloss.Style) FileIntentTreeModel {
	m.model = m.model.WithHeader(text, style)
	return m
}

// SetBorderColor updates the frame border foreground color at runtime.
func (m FileIntentTreeModel) SetBorderColor(c color.Color) FileIntentTreeModel {
	m.model = m.model.SetBorderColor(c)
	return m
}

// RequiredWidth returns the total width needed including frame chrome.
func (m FileIntentTreeModel) RequiredWidth() int {
	return m.model.RequiredWidth()
}
