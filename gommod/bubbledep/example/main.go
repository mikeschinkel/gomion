package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/gomion/gommod/bubbledd"
	"github.com/mikeschinkel/gomion/gommod/bubbledep"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

//go:generate go run ../cmd/build-example-tree  --package=main --output=example_tree.go ~/Projects/gomion

// Module kind constants for this example
const (
	unspecifiedKind = 0
	libKind         = 1
	exeKind         = 2
	testKind        = 3
)

type model struct {
	pathViewer bubbledep.PathViewerModel
	width      int
	height     int
}

func main() {
	// Ensure that term.GetSize() is initialized before continuing.
	// This is needed in GoLand terminal for debugging, but is not harmful if not needed.
	bubbledd.EnsureTermGetSize(os.Stdout.Fd())

	// Build dependency tree from generated code
	root := ExampleTree()

	// Analyze tree to compute metadata
	metadata := analyzeTree(root, kindDeterminer)

	// Create selector that captures metadata in closure
	selector := func(parent *bubbledep.Tree, children []*bubbledep.Tree) (*bubbledep.Tree, error) {
		return selectBestChild(parent, children, metadata)
	}

	// Create path viewer with selector (metadata captured in closure)
	pathViewer := bubbledep.NewPathViewer(root, bubbledep.PathViewerArgs{
		SelectorFunc: selector,
		Prompt:       "Select a Commit Target:",
	})

	// Initialize the path viewer (validates and builds initial path)
	pathViewer, err := pathViewer.Initialize()
	if err != nil {
		cliutil.Stderrf("Error initializing path viewer: %v\n", err)
		os.Exit(1)
	}

	m := model{
		pathViewer: pathViewer,
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		cliutil.Stderrf("Error running program: %v\n", err)
		os.Exit(1)
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var pathViewer tea.Model

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Let pathViewer handle the size update via its Update method
		pathViewer, cmd = m.pathViewer.Update(msg)
		m.pathViewer = pathViewer.(bubbledep.PathViewerModel)
		return m, cmd

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}

	case bubbledep.SelectNodeMsg:
		fmt.Printf("Selected: %s\n", msg.Tree.Node.DisplayName())
		return m, tea.Quit

	case bubbledep.ChangeNodeMsg:
		// Alternative was selected, path updated automatically
		return m, nil
	}

	// Delegate to path viewer
	pathViewer, cmd = m.pathViewer.Update(msg)
	m.pathViewer = pathViewer.(bubbledep.PathViewerModel)
	return m, cmd
}

func (m model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	view := m.pathViewer.View()
	view += "\n\n"
	view += "↑↓: navigate | Space/→: alternatives | Enter: select leaf | q: quit"

	return view
}

// selectBestChild chooses the best child using metadata
// Priority: Executables > Libraries > Tests
// Then by reference count (higher better)
// Then by max depth (longer better)
func selectBestChild(parent *bubbledep.Tree, children []*bubbledep.Tree, meta map[*bubbledep.Tree]*nodeMeta) (*bubbledep.Tree, error) {
	var best *bubbledep.Tree
	var bestMeta *nodeMeta
	var childMeta *nodeMeta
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

			// Convert testKind to lowest priority (-1)
			if childKind == testKind {
				childKind = -1
			}
			if bestKind == testKind {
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
func kindDeterminer(node bubbledep.Node) (kind int, ok bool) {
	var moduleNode *gompkg.ModuleNode
	var isModule bool
	var modulePath string
	var detectedKind int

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
		detectedKind = testKind
	case len(modulePath) >= 4 && modulePath[len(modulePath)-4:] == "/cmd":
		detectedKind = exeKind
	case len(modulePath) >= 5 && (modulePath[len(modulePath)-5:] == "/test" || modulePath[len(modulePath)-6:] == "/tests"):
		detectedKind = testKind
	default:
		// Check for /cmd/, /test/, /tests/ in path
		for i := 0; i < len(modulePath)-4; i++ {
			if modulePath[i] == '/' {
				if i+5 <= len(modulePath) && modulePath[i:i+5] == "/cmd/" {
					detectedKind = exeKind
					goto end
				}
				if i+6 <= len(modulePath) && modulePath[i:i+6] == "/test/" {
					detectedKind = testKind
					goto end
				}
				if i+7 <= len(modulePath) && modulePath[i:i+7] == "/tests/" {
					detectedKind = testKind
					goto end
				}
			}
		}
		detectedKind = libKind
	}

	ok = true
end:
	return detectedKind, ok
}
