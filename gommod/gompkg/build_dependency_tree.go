package gompkg

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-logutil"
	"github.com/mikeschinkel/gomion/gommod/bubbledep"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

type BuildDependencyTreeArgs struct {
	RepoDirs []dt.DirPath   // Optional - directories to scan for go.mod files
	Config   *Config        // Optional
	Logger   *slog.Logger   // Optional - defaults to logutil.NullLogger
	Writer   cliutil.Writer // Optional - defaults to cliutil.NewWriter(nil)
}

// BuildDependencyTree scans repos and builds a bubbledep.Tree structure
// representing the module dependency graph across all scanned repos
func BuildDependencyTree(ctx context.Context, startRepoPath dt.DirPath, args *BuildDependencyTreeArgs) (tree *bubbledep.Tree, err error) {
	var files []dt.Filepath
	var graph *goutils.ModuleGraph
	var rootModule *goutils.Module
	var rootNode bubbledep.Node
	var nodeCache map[goutils.ModulePath]bubbledep.Node
	var repoDirsToScan []dt.DirPath

	// Apply defaults
	if args == nil {
		args = &BuildDependencyTreeArgs{}
	}
	if args.Logger == nil {
		args.Logger = logutil.NullLogger
	}
	if args.Writer == nil {
		args.Writer = cliutil.NewWriter(nil)
	}

	// Determine which directories to scan
	if len(args.RepoDirs) > 0 {
		// Use provided directories
		repoDirsToScan = args.RepoDirs
	} else if args.Config != nil && len(args.Config.ScanDirs) > 0 {
		// Use config scan dirs
		repoDirsToScan = args.Config.ScanDirs
	} else {
		// Default: just scan the start repo
		repoDirsToScan = []dt.DirPath{startRepoPath}
	}

	// Always ensure startRepoPath is included in scan list
	// TODO The next 10+ lines should be in dtx as AppendUnique()
	hasStartRepo := false
	for _, dir := range repoDirsToScan {
		if dir == startRepoPath {
			hasStartRepo = true
			break
		}
	}
	if !hasStartRepo {
		repoDirsToScan = append([]dt.DirPath{startRepoPath}, repoDirsToScan...)
	}

	args.Logger.Info("BuildDependencyTree scanning directories",
		"count", len(repoDirsToScan),
		"dirs", repoDirsToScan,
	)

	// Find all go.mod files across all repos to scan
	// Include all repos - filtering by dirty/clean happens later in buildNode()
	files, err = FindGoModFiles[dt.Filepath](FindGoModFilesArgs{
		DirPaths:          repoDirsToScan,
		Config:            args.Config,
		ContinueOnErr:     false,
		SilenceErrs:       false,
		IncludeCleanRepos: true, // Find all modules, filter dependencies by dirty/clean in buildNode()
		Logger:            args.Logger,
		Writer:            args.Writer,
	})
	if err != nil {
		goto end
	}

	if len(files) == 0 {
		err = fmt.Errorf("no go.mod files found in scan directories")
		goto end
	}

	// Build dependency graph from ALL go.mod files
	graph = goutils.NewGraph(startRepoPath, files, goutils.ModuleGraphArgs{
		Writer: args.Writer,
		Logger: args.Logger,
	})

	err = graph.Build()
	if err != nil {
		goto end
	}

	// Find root module (the one in the start repo root) - may be nil for multi-module repos
	rootModule, err = findRootModule(graph, startRepoPath)
	if err != nil {
		goto end
	}

	// Build nodes with cache to handle shared dependencies
	nodeCache = make(map[goutils.ModulePath]bubbledep.Node)

	if rootModule != nil {
		// Single-module repo or multi-module with root module
		rootNode, err = buildNode(ctx, rootModule, graph, nodeCache)
		if err != nil {
			goto end
		}
	} else {
		// Multi-module repo without root module - create RepoNode
		rootNode, err = buildRepoNode(ctx, startRepoPath, graph, nodeCache)
		if err != nil {
			goto end
		}
	}

	// Create Tree structure
	tree = bubbledep.NewTree(rootNode)

end:
	return tree, err
}

// findRootModule finds the module at the repository root
// Returns nil if no root module exists (multi-module repo without root go.mod)
func findRootModule(graph *goutils.ModuleGraph, repoPath dt.DirPath) (module *goutils.Module, err error) {
	var moduleDir goutils.ModuleDir

	// Look for module in the repo root directory
	moduleDir = goutils.ModuleDir(repoPath)
	module = graph.ModulesByModuleDir[moduleDir]
	// If nil, it's a multi-module repo without root module - not an error

	return module, err
}

// isModuleInFlux checks if a module is in-flux by checking git status
// Returns true if the module's working tree is dirty or has other in-flux indicators
func isModuleInFlux(module *goutils.Module, graph *goutils.ModuleGraph) (inFlux bool) {
	var moduleExt *ModuleExt
	var err error
	var reason string

	// Create ModuleExt to access IsInFlux() method
	moduleExt = &ModuleExt{
		Module: module,
	}
	err = moduleExt.SetGraph(graph)
	if err != nil {
		goto end
	}

	// Check if module is in-flux (dirty git status, etc.)
	inFlux, reason, err = moduleExt.IsInFlux(context.Background())
	if err != nil {
		// On error, assume not in-flux (conservative choice)
		// Errors might happen if directory is not a git repo, no permissions, etc.
		// TODO: Add logging once logger is available in this context
		_ = reason // Keep reason for potential debugging
		goto end
	}

end:
	return inFlux
}

// buildNode recursively builds a bubbledep.Node from a Module
func buildNode(ctx context.Context, module *goutils.Module, graph *goutils.ModuleGraph, cache map[goutils.ModulePath]bubbledep.Node) (node bubbledep.Node, err error) {
	var ok bool
	var displayName string
	var depModulePath goutils.ModulePath
	var depModuleDirs goutils.ModuleDirMap
	var depModuleDir goutils.ModuleDir
	var depModule *goutils.Module
	var depNode bubbledep.Node
	var dependencies []bubbledep.Node
	var moduleNode *ModuleNode
	var moduleDir dt.DirPath
	var repoRoot dt.DirPath

	// Check cache first to handle shared dependencies
	node, ok = cache[module.Path]
	if ok {
		goto end
	}

	// Create display name
	displayName, err = formatDisplayName(module)
	if err != nil {
		goto end
	}

	// Extract module directory from go.mod filepath
	moduleDir = module.Filepath.Dir()

	// Find repo root for this module
	repoRoot, err = gitutils.FindRepoRoot(ctx, moduleDir)
	if err != nil {
		// If we can't find repo root, use module dir as fallback
		repoRoot = moduleDir
		err = nil
	}

	// Create ModuleNode placeholder (will set dependencies later to avoid infinite recursion)
	moduleNode = NewModuleNode(module.Path, moduleDir, repoRoot, &ModuleNodeArgs{
		DisplayName: displayName,
	})

	// Add to cache immediately to handle cycles
	cache[module.Path] = moduleNode

	// Build dependency nodes
	for _, req := range module.Requires {
		depModulePath = req.Path

		// Look up module directory for this dependency
		depModuleDirs, ok = graph.ModuleDirByModulePath[depModulePath]
		if !ok {
			// Dependency not in local graph (external package)
			continue
		}

		// Get first module dir from the map
		for depModuleDir = range depModuleDirs {
			break
		}

		// Get the module
		depModule, ok = graph.ModulesByModuleDir[depModuleDir]
		if !ok {
			continue
		}

		// Check if dependency is in-flux using git status
		// Only include in-flux modules in the tree
		if !isModuleInFlux(depModule, graph) {
			continue
		}

		// Recursively build dependency node
		depNode, err = buildNode(ctx, depModule, graph, cache)
		if err != nil {
			goto end
		}

		dependencies = append(dependencies, depNode)
	}

	// Now set dependencies (after recursion)
	moduleNode.SetDependencies(dependencies)
	node = moduleNode

end:
	return node, err
}

// formatDisplayName creates the display string for a module
// Uses the module path (from go.mod) rather than the directory path
func formatDisplayName(module *goutils.Module) (name string, err error) {
	name = string(module.Path)
	return name, err
}

// buildRepoNode creates a RepoNode for multi-module repos without root go.mod
func buildRepoNode(ctx context.Context, repoPath dt.DirPath, graph *goutils.ModuleGraph, cache map[goutils.ModulePath]bubbledep.Node) (node bubbledep.Node, err error) {
	var remoteURL dt.URL
	var displayName string
	var dependencies []bubbledep.Node
	var moduleDir goutils.ModuleDir
	var module *goutils.Module
	var depNode bubbledep.Node

	// Get git remote URL
	remoteURL, err = getGitRemoteURL(repoPath)
	if err != nil {
		goto end
	}

	// Create display name - just the URL
	displayName = string(remoteURL)

	// Build nodes for all IN-FLUX modules in the repo
	for moduleDir, module = range graph.ModulesByModuleDir {
		// Check if module is in this repo
		if !dt.DirPath(moduleDir).HasPrefix(repoPath) {
			continue
		}

		// Only include in-flux modules
		// TEMPORARY: Disable filtering to debug tree building
		inFlux := true // isModuleInFlux(module, graph)
		if !inFlux {
			continue
		}

		// Build node for this module
		depNode, err = buildNode(ctx, module, graph, cache)
		if err != nil {
			goto end
		}

		dependencies = append(dependencies, depNode)
	}

	// Log result
	if len(dependencies) == 0 {
		// This might be expected if no modules are in-flux
		_ = dependencies
	}

	// Create RepoNode
	node = NewRepoNode(displayName, remoteURL, dependencies)

end:
	return node, err
}

// getGitRemoteURL gets the git remote URL for a repository
func getGitRemoteURL(repoPath dt.DirPath) (url dt.URL, err error) {
	var repo *gitutils.Repo

	repo, err = gitutils.OpenRepo(repoPath)
	if err != nil {
		goto end
	}

	url, err = repo.CurrentRemoteURL()
	if err != nil {
		goto end
	}

end:
	return url, err
}
