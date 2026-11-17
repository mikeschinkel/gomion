package gompkg

import (
	"errors"
	"log/slog"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
	"golang.org/x/mod/modfile"
)

// DiscoverRequiresArgs contains arguments for discovering required repos
type DiscoverRequiresArgs struct {
	RepoRoot dt.DirPath
	Config   *Config
	Logger   *slog.Logger
	Writer   cliutil.Writer
}

// RepoRequirement represents a required repository dependency
type RepoRequirement struct {
	Path dt.TildeDirPath `json:"path"`
	// Future fields: note, enabled, etc.
}

// DiscoverRequires discovers required repositories based on module specs
func DiscoverRequires(args *DiscoverRequiresArgs) (requires []RepoRequirement, err error) {
	var scanDir dt.DirPath
	var moduleSpecs ModuleSpecs
	var matches []dt.TildeDirPath
	var allMatches []dt.TildeDirPath
	var errs []error

	// Skip if no module specs defined
	if len(args.Config.ModuleSpecs) == 0 {
		goto end
	}

	moduleSpecs = args.Config.ModuleSpecs
	// Scan each directory for repos
	for _, scanDir = range args.Config.ScanDirs {
		// Scan this dir for matching repos

		matches, err = moduleSpecs.ScanDir(scanDir, args.RepoRoot)
		if err != nil {
			args.Writer.Errorf("failed to scan dir %s: %v", scanDir, err)
			args.Logger.Warn("error scanning dir", "dir", scanDir, "error", err)
			err = nil //nolint:ineffassign // a dir that fails to scan is reported and skipped
		}
		if matches == nil {
			continue
		}
		allMatches = append(allMatches, matches...)
	}

	allMatches = dtx.TildeDirPaths(allMatches).Unique()

	// Build requires array from matches
	requires = make([]RepoRequirement, 0, len(allMatches))
	for _, repoPath := range allMatches {
		requires = append(requires, RepoRequirement{
			Path: repoPath,
		})
	}
	err = CombineErrs(errs)
end:
	return requires, err
}

// extractModulePath parses a go.mod file and returns its module path
func extractModulePath(goModPath dt.Filepath) (modulePath string, err error) {
	var content []byte
	var mf *modfile.File

	content, err = goModPath.ReadFile()
	if err != nil {
		goto end
	}

	// Use ParseLax for syntax-only validation (repo may not be buildable yet)
	mf, err = modfile.ParseLax(string(goModPath), content, nil)
	if err != nil {
		goto end
	}

	if mf.Module == nil {
		err = errors.New("module not found in go.mod")
		goto end
	}

	if mf.Module.Mod.Path == "" {
		err = errors.New("module path empty in go.mod")
		goto end
	}

	modulePath = mf.Module.Mod.Path

end:
	return modulePath, err
}

var ErrFindRepoError = errors.New("error attempting to find repository")
