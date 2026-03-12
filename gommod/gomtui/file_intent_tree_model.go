package gomtui

import (
	"log/slog"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// FileIntentTreeModel wraps teatree.Model for hierarchical file display
type FileIntentTreeModel struct {
	Logger *slog.Logger
	model  teatree.TreeModel[teatree.File]
}
type FileIntentTreeModelArgs struct {
	CommitPlan     *gompkg.CommitPlan
	Height         int
	IntentFunc     func(dt.RelFilepath) gomion.FileIntent
	Logger         *slog.Logger
	CommitScope    gomion.CommitScope // Module or Repo scope
	ModulePath     dt.RelDirPath      // For module scope filtering
	CommitGroupPaths []dt.RelDirPath    // All paths in the commit group (primary + companions)
	Colors         GomionColors       // Domain colors for intent rendering
}

// filterByCommitGroup filters files to include only those belonging to any
// of the commit group paths, excluding nested sub-modules within each member.
func filterByCommitGroup(files []*teatree.File, args FileIntentTreeModelArgs) (filtered []*teatree.File) {
	var companionSet map[dt.RelDirPath]bool
	var filters []gitutils.FileFilter
	var nestedModules []dt.PathSegments

	filtered = make([]*teatree.File, 0, len(files))

	// Build a set of commit group paths for quick lookup
	companionSet = make(map[dt.RelDirPath]bool, len(args.CommitGroupPaths))
	for _, cp := range args.CommitGroupPaths {
		companionSet[cp] = true
	}

	// Build a filter per companion path
	filters = make([]gitutils.FileFilter, 0, len(args.CommitGroupPaths))
	for _, cp := range args.CommitGroupPaths {
		filters = append(filters, gitutils.CreateDirPathFilter(cp))
	}

	// Build exclusion set: filesets NOT in companion set but nested under a companion
	nestedModules = make([]dt.PathSegments, 0)
	for _, fs := range args.CommitPlan.Filesets {
		if companionSet[fs.RelPath] {
			continue // This IS a companion, don't exclude
		}
		// Check if this fileset is nested under any companion
		for _, cp := range args.CommitGroupPaths {
			expectedPrefix := cp + "/"
			if cp == "" || fs.RelPath.HasPrefix(expectedPrefix) {
				nestedPrefix := fs.RelPath + "/"
				nestedModules = append(nestedModules, nestedPrefix)
				break
			}
		}
	}

	for _, file := range files {
		// Must match at least one companion filter
		matchesCompanion := false
		for _, filter := range filters {
			if filter(file.Path) {
				matchesCompanion = true
				break
			}
		}
		if !matchesCompanion {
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

	return filtered
}

// filterFilesByScope filters files based on commit scope (module vs repo)
// - RepoScope: includes all files
// - ModuleScope: includes only files within the specified module path, excluding nested modules
func filterFilesByScope(files []*teatree.File, args FileIntentTreeModelArgs) (filtered []*teatree.File) {
	var filter gitutils.FileFilter
	var nestedModules []dt.PathSegments

	// Commit group mode: show files from all members (primary + companions)
	if len(args.CommitGroupPaths) > 0 {
		filtered = filterByCommitGroup(files, args)
		goto end
	}

	if args.CommitScope == gomion.RepoScope {
		// Repo scope shows all files
		filtered = files
		goto end
	}

	// Module scope: filter to just files in this module, excluding nested modules
	filtered = make([]*teatree.File, 0, len(files))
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
	// For commit group mode: use repo name as synthetic root (member files have full relative paths)
	// For root modules: use repo name as synthetic root
	// For non-root modules: use empty root (files already have module prefix)
	var rootName string
	switch {
	case len(args.CommitGroupPaths) > 0:
		// Commit group: files have full paths like "dtx/test/go.mod"
		// Use repo base name as root so single-child collapsing merges naturally
		rootName = filepath.Base(string(args.CommitPlan.RepoRoot))
	case args.ModulePath == "":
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
func NewEmptyFileIntentTreeModel(message string, height int, intentionFn func(dt.RelFilepath) gomion.FileIntent, colors GomionColors) FileIntentTreeModel {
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
		model: teatree.NewTreeModel(tree, height),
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
