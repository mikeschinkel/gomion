package gogit

import (
	"errors"
	"log/slog"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// ModuleMapRequires returns the unique module paths required by modules in the map
func ModuleMapRequires(mm goutils.ModuleMapByModulePath, g *ModuleGraph) (requires []goutils.ModulePath) {
	unique := make(map[goutils.ModulePath]struct{})

	// Iterate using OrderedMap's Values() iterator
	for module := range mm.Values() {
		for _, r := range module.Requires {
			unique[r.Path] = struct{}{}
		}
	}

	requires = make([]goutils.ModulePath, 0, len(unique))
	for mp := range unique {
		_, ok := g.ModuleDirByModulePath[mp]
		if !ok {
			// No local repo found
			continue
		}
		requires = append(requires, mp)
	}
	return requires
}

// ModuleGraph represents a dependency graph of Go modules
type ModuleGraph struct {
	RepoDir    dt.DirPath
	GoModFiles []dt.Filepath

	// Use OrderedMap for deterministic iteration
	ModulesMapByModulePathByRepoDir ModulesMapByModulePathByRepoDir
	RepoDirsByModuleDir             RepoDirsByModuleDir

	// Regular maps for lookups only
	Modules               map[goutils.ModuleKey]*goutils.Module
	ModulesByModuleDir    map[goutils.ModuleDir]*goutils.Module
	ModuleDirByModulePath map[goutils.ModulePath]goutils.ModuleDirMap
	ReposByRepoDir        map[goutils.RepoDir]*Repo
	ReposByModuleDir      map[goutils.ModuleDir]*Repo
	moduleDirVisited      map[dt.DirPath]struct{}

	Writer cliutil.Writer
	Logger *slog.Logger
}

type ModuleGraphArgs struct {
	Writer cliutil.Writer
	Logger *slog.Logger
}

func NewGraph(repoDir dt.DirPath, files []dt.Filepath, args ModuleGraphArgs) *ModuleGraph {
	return &ModuleGraph{
		RepoDir:                         repoDir,
		GoModFiles:                      files,
		ModulesMapByModulePathByRepoDir: make(ModulesMapByModulePathByRepoDir),
		RepoDirsByModuleDir:             dtx.NewOrderedMap[goutils.ModuleDir, goutils.RepoDir](len(files)),
		Modules:                         make(map[goutils.ModuleKey]*goutils.Module),
		ModulesByModuleDir:              make(map[goutils.ModuleDir]*goutils.Module),
		ModuleDirByModulePath:           make(map[goutils.ModulePath]goutils.ModuleDirMap),
		ReposByRepoDir:                  make(map[goutils.RepoDir]*Repo),
		ReposByModuleDir:                make(map[goutils.ModuleDir]*Repo),

		// moduleDirVisited is a cache of visits so we don't repeatedly visit the same modules
		moduleDirVisited: make(map[dt.DirPath]struct{}),
		Writer:           args.Writer,
		Logger:           args.Logger,
	}
}

var ErrNoGoModuleFound = errors.New("no Go modules found")

//goland:noinspection GoErrorStringFormat
var ErrMultipleGoModulesFound = errors.New("multiple Go modules found")

type TraverseResult struct {
	RepoModules *dtx.OrderedMap[goutils.RepoDir, []goutils.ModuleDir]
}

func (g *ModuleGraph) Traverse() (result *TraverseResult, err error) {
	result = &TraverseResult{
		RepoModules: dtx.NewOrderedMap[goutils.RepoDir, []goutils.ModuleDir](10),
	}

	// Get the modules required for this repo
	repo, ok := g.ReposByRepoDir[g.RepoDir]
	if !ok {
		err = NewErr(ErrNoGoModuleFound, "repo", g.RepoDir)
		goto end
	}

	// Now traverse the unique requires for those modules that have local repos
	err = g.traverseModule(repo.RequireDirs(), result)
end:
	return result, err
}

func (g *ModuleGraph) traverseModule(modDirs []goutils.ModuleDir, result *TraverseResult) (err error) {
	var errs []error

	for _, modDir := range modDirs {
		_, ok := g.moduleDirVisited[modDir]
		if ok {
			// Already processed this module, skip it
			continue
		}
		g.moduleDirVisited[modDir] = dtx.NULL{}

		// Get the specific module at this directory
		module, ok := g.ModulesByModuleDir[modDir]
		if !ok {
			dtx.Panicf("module not found for directory %s", modDir)
		}

		// Recursively process dependencies for THIS SPECIFIC MODULE first
		err = g.traverseModule(g.RequireDirs(module), result)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		// Get the repo for this module
		repo, ok := g.ReposByModuleDir[modDir]
		if !ok {
			dtx.Panicf("repo not found for Go module %s", modDir)
		}

		// Add this module to the repo's module list in the OrderedMap
		modules, exists := result.RepoModules.Get(repo.DirPath)
		if !exists {
			modules = []goutils.ModuleDir{}
		}
		modules = append(modules, modDir)
		result.RepoModules.Set(repo.DirPath, modules)
	}

	return CombineErrs(errs)
}

// RequireDirs returns directories of required modules for a given module (graph-aware).
// This was formerly Module.RequireDirs() but moved here since it requires graph context.
func (g *ModuleGraph) RequireDirs(module *goutils.Module) []goutils.ModuleDir {
	var dirs []goutils.ModuleDir
	for _, req := range module.Requires {
		if !req.Indirect {
			if mod, ok := g.Modules[goutils.ModuleKey(req.Path)]; ok {
				dirs = append(dirs, goutils.ModuleDir(mod.Dir()))
			}
		}
	}
	return dirs
}

// Dependent represents a module that depends on a given target module.
type Dependent struct {
	Module         *goutils.Module // The dependent module
	CurrentVersion dt.Version      // Current version in the require line
	NewVersion     dt.Version      // New version available (from tag)
}

// Dependents returns all modules in the graph that directly require the given module path.
// newVersion is the version to report as available (e.g., from a newly created tag).
func (g *ModuleGraph) Dependents(targetPath goutils.ModulePath, newVersion dt.Version) (dependents []Dependent) {
	for _, module := range g.Modules {
		if module.Path == targetPath {
			// Skip the target module itself
			continue
		}
		for _, req := range module.Requires {
			if req.Path != targetPath {
				continue
			}
			dependents = append(dependents, Dependent{
				Module:         module,
				CurrentVersion: req.Version,
				NewVersion:     newVersion,
			})
			break
		}
	}
	return dependents
}

func (g *ModuleGraph) Build() (err error) {
	var errs []error

	for _, modFile := range g.GoModFiles {
		var ok bool
		module := goutils.NewModule(modFile)
		err = module.Load()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		modDir := modFile.Dir()
		var repoDir goutils.RepoDir
		repoDir, err = goutils.FindRepoRoot(modDir)
		if err != nil {
			g.Writer.Errorf("Git repository not found for %s\n", modDir)
			continue
		}

		// Get or create OrderedMap for this repo
		var repoMods goutils.ModuleMapByModulePath
		repoMods, ok = g.ModulesMapByModulePathByRepoDir[repoDir]
		if !ok {
			repoMods = dtx.NewOrderedMap[goutils.ModulePath, *goutils.Module](10)
			g.ModulesMapByModulePathByRepoDir[repoDir] = repoMods
		}

		// Add module if not already present
		_, ok = repoMods.Get(module.Path)
		if !ok {
			repoMods.Set(module.Path, module)
		}

		// Update RepoDirsByModuleDir for all modules in repo
		for mod := range repoMods.Values() {
			g.RepoDirsByModuleDir.Set(mod.Dir(), repoDir)
		}

		// Regular map updates (lookups only, no iteration)
		mp := module.Path
		g.ModulesByModuleDir[modDir] = module
		g.Modules[goutils.ModuleKey(mp)] = module

		// Update ModuleDirByModulePath
		dpMap, ok := g.ModuleDirByModulePath[mp]
		if !ok {
			dpMap = goutils.ModuleDirMap{}
			g.ModuleDirByModulePath[mp] = dpMap
		}
		dpMap[modDir] = struct{}{}
	}

	// Clean up empty entries
	for mp, dp := range g.ModuleDirByModulePath {
		if len(dp) == 0 {
			delete(g.ModuleDirByModulePath, mp)
		}
	}

	// Create Repo objects (now deterministic due to OrderedMap)
	for modDir, repoDir := range g.RepoDirsByModuleDir.Iterator() {
		repo := NewRepo(repoDir)
		err = repo.SetGraph(g)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		g.ReposByModuleDir[modDir] = repo
		g.ReposByRepoDir[repoDir] = repo
	}

	return CombineErrs(errs)
}
