package gompkg

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/bubbledep"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

var _ bubbledep.Node = (*ModuleNode)(nil)

// ModuleNode represents a Go module in the dependency tree
type ModuleNode struct {
	*bubbledep.BaseNode
	ModulePath goutils.ModulePath // Go module path from go.mod
	ModuleDir  dt.DirPath         // Directory containing the module (parent of go.mod)
	RepoRoot   dt.DirPath         // Git repository root (may be same as ModuleDir or parent)
}

type ModuleNodeArgs struct {
	DisplayName  string           // Optional: defaults to module path
	Dependencies []bubbledep.Node // Optional: defaults to nil
}

// NewModuleNode creates a new ModuleNode for the dependency tree
func NewModuleNode(modulePath goutils.ModulePath, moduleDir dt.DirPath, repoRoot dt.DirPath, args *ModuleNodeArgs) *ModuleNode {
	var displayName string
	var dependencies []bubbledep.Node

	// Use provided display name or default to module path
	if args != nil && args.DisplayName != "" {
		displayName = args.DisplayName
	} else {
		displayName = string(modulePath)
	}

	// Use provided dependencies or default to nil
	if args != nil {
		dependencies = args.Dependencies
	}

	return &ModuleNode{
		BaseNode: bubbledep.NewBaseNode(
			displayName,
			&bubbledep.BaseNodeArgs{
				Dependencies: dependencies,
			},
		),
		ModulePath: modulePath,
		ModuleDir:  moduleDir,
		RepoRoot:   repoRoot,
	}
}
