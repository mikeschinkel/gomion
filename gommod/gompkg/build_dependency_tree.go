package gompkg

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-logutil"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gogit"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

type BuildDependencyTreeArgs struct {
	RepoDirs []dt.DirPath   // Optional - directories to scan for go.mod files
	Config   *Config        // Optional
	Logger   *slog.Logger   // Optional - defaults to logutil.NullLogger
	Writer   cliutil.Writer // Optional - defaults to cliutil.NewWriter(nil)
}

// BuildDependencyTree scans repos and builds a *teatree.Node[GomionNodeData] tree
// representing the module dependency graph across all scanned repos
func BuildDependencyTree(ctx context.Context, startRepoPath dt.DirPath, args *BuildDependencyTreeArgs) (root *teatree.Node[GomionNodeData], err error) {
	var files []dt.Filepath
	var graph *gogit.ModuleGraph
	var rootModule *goutils.Module
	var rootNode *teatree.Node[GomionNodeData]
	var nodeCache map[goutils.ModulePath]*teatree.Node[GomionNodeData]
	var stateCache map[goutils.ModulePath]*gogit.ModuleState
	var reachable map[goutils.ModulePath]*goutils.Module
	var repoDirsToScan []dt.DirPath
	var commitGroups map[goutils.ModulePath][]CompanionDir
	var companionSet map[goutils.ModulePath]bool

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
	files, err = FindGoModFiles[dt.Filepath](ctx, FindGoModFilesArgs{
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
	graph = gogit.NewGraph(startRepoPath, files, gogit.ModuleGraphArgs{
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

	// Build commit groups: detect importability and assign companions
	commitGroups, companionSet = buildCommitGroupsFromGraph(graph, startRepoPath)

	// Build nodes with caches to handle shared dependencies and avoid redundant checks
	nodeCache = make(map[goutils.ModulePath]*teatree.Node[GomionNodeData])
	stateCache = make(map[goutils.ModulePath]*gogit.ModuleState)

	// Collect only modules reachable from root (pure map lookups, no subprocesses)
	// then precompute module states concurrently for just those modules
	if rootModule != nil {
		reachable = collectReachableModules(rootModule, graph)
	} else {
		reachable = collectRepoModulesAndDeps(startRepoPath, graph)
	}
	precomputeModuleStates(ctx, graph, reachable, stateCache)

	if rootModule != nil {
		// Single-module repo or multi-module with root module
		rootNode, err = buildNode(ctx, rootModule, graph, nodeCache, stateCache, commitGroups, companionSet)
		if err != nil {
			goto end
		}
		// If root module doesn't need commit and has no children, exclude it
		state := getModuleState(ctx, rootModule, graph, stateCache)
		if rootNode != nil && !state.NeedsCommit() && len(rootNode.Children()) == 0 {
			rootNode = nil
		}
	} else {
		// Multi-module repo without root module - create RepoNode
		rootNode, err = buildRepoNode(ctx, startRepoPath, graph, nodeCache, stateCache, commitGroups, companionSet)
		if err != nil {
			goto end
		}
	}

	root = rootNode

end:
	return root, err
}

// findRootModule finds the module at the repository root
// Returns nil if no root module exists (multi-module repo without root go.mod)
func findRootModule(graph *gogit.ModuleGraph, repoPath dt.DirPath) (module *goutils.Module, err error) {
	var moduleDir goutils.ModuleDir

	// Look for module in the repo root directory
	moduleDir = goutils.ModuleDir(repoPath)
	module = graph.ModulesByModuleDir[moduleDir]
	// If nil, it's a multi-module repo without root module - not an error

	return module, err
}

// getModuleState returns the ModuleState for a module, using the cache.
// On error, returns a zero-value ModuleState (conservative: nothing needs attention).
func getModuleState(ctx context.Context, module *goutils.Module, graph *gogit.ModuleGraph, stateCache map[goutils.ModulePath]*gogit.ModuleState) (ms *gogit.ModuleState) {
	var mws *gogit.ModuleWithState
	var err error
	var ok bool

	// Check cache first
	ms, ok = stateCache[module.Path]
	if ok {
		goto end
	}

	// Create ModuleWithState to access ComputeModuleState() method
	mws = &gogit.ModuleWithState{
		Module: module,
	}
	err = mws.SetGraph(graph)
	if err != nil {
		ms = &gogit.ModuleState{}
		goto end
	}

	ms, err = mws.ComputeModuleState(ctx)
	if err != nil {
		ms = &gogit.ModuleState{}
		goto end
	}

	// Cache the result
	stateCache[module.Path] = ms

end:
	return ms
}

// collectReachableModules walks the requires graph from a root module,
// returning all local modules reachable via dependency edges.
// This is pure map lookups — no subprocesses.
func collectReachableModules(root *goutils.Module, graph *gogit.ModuleGraph) (reachable map[goutils.ModulePath]*goutils.Module) {
	var depModuleDirs goutils.ModuleDirMap
	var depModuleDir goutils.ModuleDir
	var depModule *goutils.Module
	var ok bool

	reachable = make(map[goutils.ModulePath]*goutils.Module)
	stack := []*goutils.Module{root}
	for len(stack) > 0 {
		mod := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		_, ok = reachable[mod.Path]
		if ok {
			continue
		}
		reachable[mod.Path] = mod

		for _, req := range mod.Requires {
			if !mod.IsProductionRequire(req) {
				continue
			}
			depModuleDirs, ok = graph.ModuleDirByModulePath[req.Path]
			if !ok {
				continue
			}
			for depModuleDir = range depModuleDirs {
				break
			}
			depModule, ok = graph.ModulesByModuleDir[depModuleDir]
			if !ok {
				continue
			}
			_, ok = reachable[depModule.Path]
			if ok {
				continue
			}
			stack = append(stack, depModule)
		}
	}
	return reachable
}

// collectRepoModulesAndDeps collects all modules in the given repo
// plus all their transitive local dependencies.
func collectRepoModulesAndDeps(repoPath dt.DirPath, graph *gogit.ModuleGraph) (reachable map[goutils.ModulePath]*goutils.Module) {
	reachable = make(map[goutils.ModulePath]*goutils.Module)
	for moduleDir, module := range graph.ModulesByModuleDir {
		if !dt.DirPath(moduleDir).HasPrefix(repoPath) {
			continue
		}
		// Collect this module and all its transitive deps
		for path, mod := range collectReachableModules(module, graph) {
			reachable[path] = mod
		}
	}
	return reachable
}

// precomputeModuleStates runs ComputeModuleState concurrently for the given
// modules, populating stateCache so subsequent calls are instant cache hits.
func precomputeModuleStates(ctx context.Context, graph *gogit.ModuleGraph, modules map[goutils.ModulePath]*goutils.Module, stateCache map[goutils.ModulePath]*gogit.ModuleState) {
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, module := range modules {
		wg.Add(1)
		go func(mod *goutils.Module) {
			var mws *gogit.ModuleWithState
			var ms *gogit.ModuleState

			defer wg.Done()

			mws = &gogit.ModuleWithState{
				Module: mod,
			}
			err := mws.SetGraph(graph)
			if err != nil {
				return
			}
			ms, err = mws.ComputeModuleState(ctx)
			if err != nil {
				return
			}
			mu.Lock()
			stateCache[mod.Path] = ms
			mu.Unlock()
		}(module)
	}
	wg.Wait()
}

// buildNode recursively builds a *teatree.Node[GomionNodeData] from a Module
func buildNode(ctx context.Context, module *goutils.Module, graph *gogit.ModuleGraph, cache map[goutils.ModulePath]*teatree.Node[GomionNodeData], stateCache map[goutils.ModulePath]*gogit.ModuleState, commitGroups map[goutils.ModulePath][]CompanionDir, companionSet map[goutils.ModulePath]bool) (node *teatree.Node[GomionNodeData], err error) {
	var ok bool
	var displayName string
	var depModulePath goutils.ModulePath
	var depModuleDirs goutils.ModuleDirMap
	var depModuleDir goutils.ModuleDir
	var depModule *goutils.Module
	var depNode *teatree.Node[GomionNodeData]
	var moduleNode *teatree.Node[GomionNodeData]
	var moduleDir dt.DirPath
	var repoRoot dt.DirPath

	// Skip companion modules — they are folded into their anchor's commit group
	if companionSet[module.Path] {
		goto end
	}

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

	// Create ModuleNode with companion dirs from commit groups
	moduleNode = NewModuleNode(module.Path, moduleDir, repoRoot, displayName)
	if companions, hasCompanions := commitGroups[module.Path]; hasCompanions {
		data := (*moduleNode.Data()).(*ModuleNodeData)
		data.CompanionDirs = companions
	}
	cache[module.Path] = moduleNode

	// Build and attach dependency nodes
	for _, req := range module.Requires {
		if !module.IsProductionRequire(req) {
			continue
		}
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

		// Skip companion modules — they don't appear as separate tree nodes
		if companionSet[depModule.Path] {
			continue
		}

		// Only include modules that need committing in the tree
		depState := getModuleState(ctx, depModule, graph, stateCache)
		if !depState.NeedsCommit() {
			continue
		}

		// Recursively build dependency node
		depNode, err = buildNode(ctx, depModule, graph, cache, stateCache, commitGroups, companionSet)
		if err != nil {
			goto end
		}

		if depNode != nil {
			moduleNode.AddChild(depNode)
		}
	}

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
func buildRepoNode(ctx context.Context, repoPath dt.DirPath, graph *gogit.ModuleGraph, cache map[goutils.ModulePath]*teatree.Node[GomionNodeData], stateCache map[goutils.ModulePath]*gogit.ModuleState, commitGroups map[goutils.ModulePath][]CompanionDir, companionSet map[goutils.ModulePath]bool) (node *teatree.Node[GomionNodeData], err error) {
	var remoteURL dt.URL
	var displayName string
	var repoNode *teatree.Node[GomionNodeData]
	var moduleDir goutils.ModuleDir
	var module *goutils.Module
	var depNode *teatree.Node[GomionNodeData]

	// Get git remote URL
	remoteURL, err = getGitRemoteURL(ctx, repoPath)
	if err != nil {
		goto end
	}

	// Create display name - just the URL
	displayName = string(remoteURL)
	repoNode = NewRepoNode(displayName, remoteURL)

	// Build nodes for all IN-FLUX modules in the repo
	for moduleDir, module = range graph.ModulesByModuleDir {
		// Check if module is in this repo
		if !dt.DirPath(moduleDir).HasPrefix(repoPath) {
			continue
		}

		// Skip companion modules — they are folded into their anchor's commit group
		if companionSet[module.Path] {
			continue
		}

		// Only include modules that need committing
		modState := getModuleState(ctx, module, graph, stateCache)
		if !modState.NeedsCommit() {
			continue
		}

		// Build node for this module
		depNode, err = buildNode(ctx, module, graph, cache, stateCache, commitGroups, companionSet)
		if err != nil {
			goto end
		}

		if depNode != nil {
			repoNode.AddChild(depNode)
		}
	}

	node = repoNode

end:
	return node, err
}

// buildCommitGroupsFromGraph detects importability for all modules in the graph
// and builds commit groups. Returns the groups map and a set of companion module paths.
func buildCommitGroupsFromGraph(graph *gogit.ModuleGraph, startRepoPath dt.DirPath) (groups map[goutils.ModulePath][]CompanionDir, companionSet map[goutils.ModulePath]bool) {
	var discovered []DiscoveredModule

	discovered = make([]DiscoveredModule, 0, len(graph.ModulesByModuleDir))
	for moduleDir, module := range graph.ModulesByModuleDir {
		result := goutils.DetectImportability(dt.DirPath(moduleDir))
		discovered = append(discovered, DiscoveredModule{
			ModulePath: module.Path,
			ModuleDir:  dt.DirPath(moduleDir),
			RepoRoot:   startRepoPath,
			Importable: result.Result != goutils.NonImportable,
		})
	}

	groups = BuildCommitGroups(discovered, startRepoPath)

	// Build companion set for quick lookups
	companionSet = make(map[goutils.ModulePath]bool)
	for _, companions := range groups {
		for _, c := range companions {
			companionSet[c.ModulePath] = true
		}
	}

	return groups, companionSet
}

// getGitRemoteURL gets the git remote URL for a repository
func getGitRemoteURL(ctx context.Context, repoPath dt.DirPath) (url dt.URL, err error) {
	var repo *gitutils.Repo

	repo, err = gitutils.OpenRepo(ctx, repoPath)
	if err != nil {
		goto end
	}

	url, err = repo.CurrentRemoteURL(ctx)
	if err != nil {
		goto end
	}

end:
	return url, err
}
