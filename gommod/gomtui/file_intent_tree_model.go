package gomtui

import (
	"log/slog"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/bubbletree"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// FileIntentTreeModel wraps bubbletree.Model for hierarchical file display
type FileIntentTreeModel struct {
	Logger *slog.Logger
	model  bubbletree.Model[bubbletree.File]
}
type FileIntentTreeModelArgs struct {
	CommitPlan  *gompkg.CommitPlan
	Height      int
	IntentFunc  func(dt.RelFilepath) gomion.FileIntent
	Logger      *slog.Logger
	CommitScope gomion.CommitScope // Module or Repo scope
	ModulePath  dt.RelDirPath      // For module scope filtering
}

// filterFilesByScope filters files based on commit scope (module vs repo)
// - RepoScope: includes all files
// - ModuleScope: includes only files within the specified module path, excluding nested modules
func filterFilesByScope(files []*bubbletree.File, args FileIntentTreeModelArgs) (filtered []*bubbletree.File) {
	var filter gitutils.FileFilter
	var nestedModules []dt.PathSegments

	if args.CommitScope == gomion.RepoScope {
		// Repo scope shows all files
		filtered = files
		goto end
	}

	// Module scope: filter to just files in this module, excluding nested modules
	filtered = make([]*bubbletree.File, 0, len(files))
	filter = gitutils.CreateDirPathFilter(args.ModulePath)

	// Build list of nested module prefixes to exclude
	// For example, if viewing root module (""), exclude files in "dtx/" (nested module)
	nestedModules = make([]dt.PathSegments, 0)
	for _, fs := range args.CommitPlan.Filesets {
		// Skip if this IS the current module
		if fs.RelPath == args.ModulePath {
			continue
		}
		// Check if this module is nested within current module
		if args.ModulePath == "" {
			// Root module: any non-empty RelPath is a direct child module
			// (already checked equality above, so any remaining are nested)
		} else {
			// Non-root module: must start with "ModulePath/" (with directory boundary)
			expectedPrefix := args.ModulePath + "/"
			if !fs.RelPath.HasPrefix(expectedPrefix) {
				// Not nested within current module (sibling or different branch)
				continue
			}
		}
		// This is a nested module - add it to exclusion list
		nestedPrefix := fs.RelPath
		if nestedPrefix != "" {
			nestedPrefix = nestedPrefix + "/"
		}
		nestedModules = append(nestedModules, nestedPrefix)
	}

	for _, file := range files {
		// Must be in current module path
		if !filter(file.Path) {
			continue
		}
		// Must NOT be in any nested module
		inNestedModule := false
		for _, nestedPrefix := range nestedModules {
			if file.Path.HasPrefix(nestedPrefix) {
				inNestedModule = true
				break
			}
		}
		if inNestedModule {
			continue
		}
		filtered = append(filtered, file)
	}
end:
	return filtered
}

// NewFileIntentTreeModel creates a new folder tree model from a flat list of files
func NewFileIntentTreeModel(args FileIntentTreeModelArgs) (m FileIntentTreeModel) {

	files := args.CommitPlan.FilesSlice()

	// Filter files based on commit scope
	// TODO: Can this be a method of CommitScope or other type?
	files = filterFilesByScope(files, args)

	// Determine root node name (module/repo directory name)
	// For root modules: use repo name as synthetic root
	// For non-root modules: use empty root (files already have module prefix)
	var rootName string
	switch {
	case args.ModulePath == "":
		rootName = filepath.Base(string(args.CommitPlan.RepoRoot))
	default:
		// For non-root modules, use empty root to avoid duplication
		// Files have paths like "dtx/file.go" which already contain the module prefix
		rootName = ""
	}

	tree := NewFileIntentTree(files, rootName, args.IntentFunc)

	// Create BubbleTea model
	m.model = bubbletree.NewModel(tree.tree, args.Height)
	m.Logger = args.Logger

	return m
}

// NewEmptyFileIntentTreeModel creates an empty tree with a message
func NewEmptyFileIntentTreeModel(message string, height int, intentionFn func(dt.RelFilepath) gomion.FileIntent) FileIntentTreeModel {
	// Create a single node with the message
	nodes := []*bubbletree.FileNode{
		bubbletree.NewNode("empty", message, bubbletree.File{
			Path: dt.RelFilepath(""),
		}),
	}

	tree := bubbletree.NewTree[bubbletree.File](nodes, &bubbletree.TreeArgs[bubbletree.File]{
		NodeProvider: NewFileIntentNodeProvider(intentionFn),
	})

	return FileIntentTreeModel{
		model: bubbletree.NewModel(tree, height),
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
		m.Logger.Info("bubbletree.Model.Update()", teaMsgAttrs(msg))
		m.model, cmd = m.model.Update(msg)
	}
	return m, cmd
}

// View renders the tree
func (m FileIntentTreeModel) View() string {
	return m.model.View()
}

// SelectedFile returns the currently selected file/folder
func (m FileIntentTreeModel) SelectedFile() *bubbletree.File {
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
func (m FileIntentTreeModel) FocusedNode() *bubbletree.FileNode {
	return m.model.FocusedNode()
}

// Tree returns the underlying tree structure
func (m FileIntentTreeModel) Tree() *bubbletree.Tree[bubbletree.File] {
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
