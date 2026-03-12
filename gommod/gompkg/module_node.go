package gompkg

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// GomionNodeData is a marker interface for dependency tree node data.
type GomionNodeData interface {
	gomionNodeData()
}

// ModuleNodeData holds data for a Go module node in the dependency tree.
type ModuleNodeData struct {
	ModulePath    goutils.ModulePath // Go module path from go.mod
	ModuleDir     dt.DirPath         // Directory containing the module (parent of go.mod)
	RepoRoot      dt.DirPath         // Git repository root (may be same as ModuleDir or parent)
	CompanionDirs []CompanionDir     // Non-importable sub-modules in this commit group
}

// CompanionDir represents a non-importable sub-module that belongs to this commit group.
type CompanionDir struct {
	RelPath    dt.RelDirPath      // Relative to ModuleDir (e.g., "test")
	ModulePath goutils.ModulePath // Module path from companion's go.mod
}

func (*ModuleNodeData) gomionNodeData() {}

// NewModuleNode creates a new dependency tree node for a Go module.
func NewModuleNode(modulePath goutils.ModulePath, moduleDir dt.DirPath, repoRoot dt.DirPath, displayName string) *teatree.Node[GomionNodeData] {
	if displayName == "" {
		displayName = string(modulePath)
	}
	return teatree.NewNode[GomionNodeData](string(modulePath), displayName, &ModuleNodeData{
		ModulePath: modulePath,
		ModuleDir:  moduleDir,
		RepoRoot:   repoRoot,
	})
}
