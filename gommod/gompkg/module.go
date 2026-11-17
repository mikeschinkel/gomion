package gompkg

import (
	"fmt"

	"github.com/mikeschinkel/go-cfgstore"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"golang.org/x/mod/modfile"
)

// Module represents a single Go module that Gomion knows about.
// It includes its location, semantic kind, and dependencies on other modules.

type Module struct {
	// RepoRoot is the filesystem root for the repo containing this module.
	RepoRoot dt.DirPath

	// RelDir is the module's path relative to RepoRoot, e.g. "./", "./cmd", "./test".
	RelDir dt.PathSegments

	// ModulePath is the Go module path from this module's go.mod "module" directive,
	// e.g. "github.com/mikeschinkel/go-dt".
	ModulePath ModulePath

	// Kind classifies the module as lib/cmd/test.
	Kind ModuleKind

	// Versioned indicates whether this module is considered a versionable unit.
	// Phase 2 computes this via heuristics (see determineVersioned).
	Versioned bool

	// Requires lists the Go module paths of Gomion-managed modules that
	// this module depends on (from its go.mod "require" directives).
	//
	// Only requires that are themselves known Gomion-managed modules are included.
	Requires []ModulePath
}

// RepoName returns the human-readable repository name (last component of repo root path)
// Example: ~/Projects/go-pkgs/go-dt -> "go-dt"
func (m *Module) RepoName() (name string) {
	name = string(m.RepoRoot.Base())
	return name
}

// ShortName returns the short module name (last component of module path)
// Example: github.com/mikeschinkel/go-dt -> "go-dt"
func (m *Module) ShortName() (name string) {
	var parts []dt.URLSegment

	// Split module path by /
	parts = m.ModulePath.Split("/")

	// Return last component
	if len(parts) > 0 {
		name = string(parts[len(parts)-1])
		goto end
	}

	// Fallback to full module path if no / found
	name = string(m.ModulePath)

end:
	return name
}

// AutoDetectModule finds go.mod and returns module directory
// Searches from startDir upward until a go.mod file is found
func AutoDetectModule(startDir dt.DirPath) (moduleDir dt.DirPath, err error) {
	var current dt.DirPath
	var goModPath dt.Filepath
	var found bool

	current = startDir

	// Search upward from startDir
	for {
		// Check if go.mod exists in current directory
		goModPath = dt.FilepathJoin(current, "go.mod")

		found, err = goModPath.Exists()
		if err != nil {
			err = NewErr(ErrFileOperation, goModPath.ErrKV(), err)
			goto end
		}

		if found {
			moduleDir = current
			goto end
		}

		// Move up one directory
		parent := current.Dir()

		// If we've reached the root (parent == current), stop
		if parent == current {
			err = NewErr(ErrGoModuleNotFound, startDir.ErrKV())
			goto end
		}

		current = parent
	}

end:
	return moduleDir, err
}

// parseGoMod reads and parses a go.mod file
func parseGoMod(goModPath dt.Filepath) (mf *modfile.File, err error) {
	var content []byte

	content, err = goModPath.ReadFile()
	if err != nil {
		goto end
	}

	// Use ParseLax for syntax-only validation (go.mod may not be buildable during local dev)
	mf, err = modfile.ParseLax(string(goModPath), content, nil)
	if err != nil {
		goto end
	}

end:
	return mf, err
}

// DiscoverModules discovers Gomion-managed modules starting at rootDir.
//
// rootDir is typically a path inside a "root repo" that Gomion knows how
// to locate based on existing behavior (Phase 1 / v0). DiscoverModules
// uses .gomion/config.json plus each module's go.mod to build a ModuleSet.
//
// If the repo's .gomion/config.json contains a requires field, DiscoverModules
// will recursively discover modules from those repos as well, using BFS traversal
// with a visited set to avoid circular dependencies.
func DiscoverModules(rootDir string) (ms *ModuleSet, err error) {
	var dirPath dt.DirPath
	var repoRoot dt.DirPath
	var visited map[string]bool
	var queue []dt.DirPath
	var currentRepo dt.DirPath
	var reqPath dt.TildeDirPath
	var reqDir dt.DirPath

	// Parse the root directory
	dirPath = dt.DirPath(rootDir)

	// Find the repo root
	repoRoot, err = findRepoRootFromDir(dirPath)
	if err != nil {
		goto end
	}

	// Create module set
	ms = NewModuleSet()

	// Initialize BFS queue and visited set
	visited = make(map[string]bool)
	queue = []dt.DirPath{repoRoot}
	visited[string(repoRoot)] = true

	// BFS traversal
	for len(queue) > 0 {
		// Dequeue
		currentRepo = queue[0]
		queue = queue[1:]

		// Discover modules in current repo
		err = discoverSingleRepoModules(currentRepo, ms)
		if err != nil {
			goto end
		}

		// Load requires from current repo's config
		var repoConfig RepoConfig
		var store cfgstore.ConfigStore

		store = cfgstore.NewConfigStore(cfgstore.ProjectConfigDirType, cfgstore.ConfigStoreArgs{
			ConfigSlug:  gomion.ConfigSlug,
			RelFilepath: gomion.ConfigFile,
			DirsProvider: &cfgstore.DirsProvider{
				ProjectDirFunc: func() (dt.DirPath, error) {
					return currentRepo, nil
				},
			},
		})

		err = store.LoadJSON(&repoConfig)
		if err != nil {
			// If config doesn't exist or can't be loaded, skip requires processing
			err = nil
			continue
		}

		// Add required repos to queue if not visited
		for _, req := range repoConfig.Requires {
			reqPath = req.Path

			// Parse and expand path (handles tilde)
			reqDir, err = dt.ParseDirPath(string(reqPath))
			if err != nil {
				// Skip invalid paths
				err = nil
				continue
			}

			// Skip if already visited
			if visited[string(reqDir)] {
				continue
			}

			// Check if repo has .gomion/config.json
			var reqStore cfgstore.ConfigStore
			reqStore = cfgstore.NewConfigStore(cfgstore.ProjectConfigDirType, cfgstore.ConfigStoreArgs{
				ConfigSlug:  gomion.ConfigSlug,
				RelFilepath: gomion.ConfigFile,
				DirsProvider: &cfgstore.DirsProvider{
					ProjectDirFunc: func() (dt.DirPath, error) {
						return reqDir, nil
					},
				},
			})

			if !reqStore.Exists() {
				// Skip repos without .gomion/config.json
				continue
			}

			// Add to queue and mark as visited
			queue = append(queue, reqDir)
			visited[string(reqDir)] = true
		}
	}

end:
	return ms, err
}

// discoverSingleRepoModules discovers modules within a single repo
func discoverSingleRepoModules(repoRoot dt.DirPath, ms *ModuleSet) (err error) {
	var store cfgstore.ConfigStore
	var repoConfig RepoConfig
	var relDir dt.PathSegments
	var moduleDir dt.DirPath
	var goModPath dt.Filepath
	var exists bool
	var mf *modfile.File
	var module *Module
	var require *modfile.Require

	// Create config store for this repo
	store = cfgstore.NewConfigStore(cfgstore.ProjectConfigDirType, cfgstore.ConfigStoreArgs{
		ConfigSlug:  gomion.ConfigSlug,
		RelFilepath: gomion.ConfigFile,
		DirsProvider: &cfgstore.DirsProvider{
			ProjectDirFunc: func() (dt.DirPath, error) {
				return repoRoot, nil
			},
		},
	})

	// Load config
	err = store.LoadJSON(&repoConfig)
	if err != nil {
		err = fmt.Errorf("failed to load .gomion/config.json at %s: %w", repoRoot, err)
		goto end
	}

	// Process each module from config
	for moduleDir = range repoConfig.Modules {
		// Determine module directory; config keys are relative to the repo root
		relDir = dt.PathSegments(moduleDir).TrimPrefix("./")
		moduleDir = dt.DirPathJoin(repoRoot, relDir)

		// Read go.mod
		goModPath = dt.FilepathJoin(moduleDir, "go.mod")
		exists, err = goModPath.Exists()
		if err != nil {
			goto end
		}

		if !exists {
			err = fmt.Errorf("go.mod not found for module at: %s", moduleDir)
			goto end
		}

		mf, err = parseGoMod(goModPath)
		if err != nil {
			err = fmt.Errorf("failed to parse go.mod at %s: %w", goModPath, err)
			goto end
		}

		// Create module
		module = &Module{
			RepoRoot:   repoRoot,
			RelDir:     relDir,
			ModulePath: ModulePath(mf.Module.Mod.Path),
			Kind:       determineModuleKind(relDir),
			Requires:   make([]ModulePath, 0),
		}

		module.Versioned = determineVersioned(module.Kind)

		// Add to set (without dependencies first)
		ms.Add(module)
	}

	// Second pass: build dependencies
	for moduleDir = range repoConfig.Modules {
		moduleDir = dt.DirPathJoin(repoRoot, dt.PathSegments(moduleDir).TrimPrefix("./"))
		goModPath = dt.FilepathJoin(moduleDir, "go.mod")

		mf, err = parseGoMod(goModPath)
		if err != nil {
			err = fmt.Errorf("failed to parse go.mod at %s: %w", goModPath, err)
			goto end
		}

		// Find the module we created in first pass
		module, exists = ms.Get(ModulePath(mf.Module.Mod.Path))
		if !exists {
			err = fmt.Errorf("module not found in set: %s", mf.Module.Mod.Path)
			goto end
		}

		// Add requires that are in our module set
		for _, require = range mf.Require {
			_, inSet := ms.Get(ModulePath(require.Mod.Path))
			if inSet {
				module.Requires = append(module.Requires, ModulePath(require.Mod.Path))
			}
		}
	}

end:
	return err
}

// findRepoRootFromDir finds the repo root starting from a directory
func findRepoRootFromDir(startDir dt.DirPath) (repoRoot dt.DirPath, err error) {
	var dir dt.DirPath
	var gitDir dt.DirPath
	var exists bool
	var parent dt.DirPath

	dir = startDir

	for {
		gitDir = dt.DirPathJoin(dir, ".git")
		exists, err = gitDir.Exists()
		if err != nil {
			goto end
		}

		if exists {
			repoRoot = dir
			goto end
		}

		parent = dir.Dir()
		if parent == dir {
			// Reached filesystem root without finding .git
			err = fmt.Errorf("no .git directory found starting from: %s", startDir)
			goto end
		}
		dir = parent
	}

end:
	return repoRoot, err
}
