package gompkg

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

var ErrFailedToCheckGitStatus = errors.New("failed to check git status")

func skipPaths() []dt.PathSegment {
	return []dt.PathSegment{
		// Version control
		".git",
		".hg",
		".svn",
		".bzr",

		// Dependency / package managers
		"node_modules",
		"vendor",

		// Go conventions
		"testdata",

		// Editors / IDEs
		".idea",
		".vscode",
		".vscode-test",

		// Build artifacts
		"bin",
		"dist",
		"build",
		"out",
		"obj",
		"target",

		// Infra / tooling caches
		".terraform",
		".terragomcfgnt-cache",
		".helm",
		".kube",

		// OS junk (directories)
		".AppleDouble",
		".Spotlight-V100",
		".Trashes",
		"$RECYCLE.BIN",
		"System Volume Information",

		// Gomion itself
		gomion.ProjectConfigPath,
	}
}

var goModRegexp = regexp.MustCompile(`go\.mod$`)
var pkgModRegexp = regexp.MustCompile(`pkg[/\\]mod$`)

type FindGoModFilesArgs struct {
	DirPaths          []dt.DirPath
	Config            *Config
	ContinueOnErr     bool
	SilenceErrs       bool
	IncludeCleanRepos bool // If false (default), skip modules in repos with no uncommitted changes
	MatchBehavior     dtx.MatchBehavior
	ParseEntryFunc    dtx.ParseEntryFunc
	Logger            *slog.Logger
	Writer            cliutil.Writer
}

type findGoModResultType interface {
	dt.Filepath | dt.RelFilepath | dt.DirPath | dt.EntryPath | dt.PathSegments
}

func FindGoModFiles[P findGoModResultType](ctx context.Context, args FindGoModFilesArgs) (files []P, err error) {
	var errs []error

	if args.DirPaths == nil {
		args.DirPaths = args.Config.ScanDirs
	}
	for _, dp := range args.DirPaths {
		var results []P
		results, err = findGoModFiles[P](ctx, dp, args)
		if err != nil {
			errs = append(errs, err)
		}
		files = append(files, results...)
	}

	// If any errors occurred, return no results - only errors
	if len(errs) > 0 {
		err = CombineErrs(errs)
		files = nil
		goto end
	}

	if len(files) == 0 {
		args.Writer.Printf("No go.mod files found in %s\n", dtx.DirPaths(args.DirPaths).Join(", "))
		goto end
	}
end:
	return files, err
}

func findGoModFiles[P findGoModResultType](ctx context.Context, dp dt.DirPath, args FindGoModFilesArgs) (paths []P, err error) {
	repoDirtyCache := make(map[dt.DirPath]bool)
	errs := make([]error, 0)
	skipdirFunc := func(root dt.DirPath, de *dt.DirEntry) (skip bool) {
		skip = true
		if pkgModRegexp.MatchString(string(de.Rel)) {
			// Special-case skipping Go module cache: ${GOPATH}/pkg/mod
			de.SkipDir()
		}
		return skip
	}
	skipEntryFunc := func(root dt.DirPath, de *dt.DirEntry) (skip bool) {
		return maybeSkipEntry(ctx, root, de, repoDirtyCache, &errs, args)
	}
	scanner := dtx.NewDirPathScanner(dp, dtx.DirPathScannerArgs{
		ContinueOnErr:  args.ContinueOnErr,
		Writer:         args.Writer,
		MatchBehavior:  args.MatchBehavior,
		SkipPaths:      skipPaths(),
		SkipDirFunc:    skipdirFunc,
		SkipEntryFunc:  skipEntryFunc,
		ParseEntryFunc: args.ParseEntryFunc,
	})
	var entries []dt.EntryPath
	entries, err = scanner.Scan()
	errs = AppendErr(errs, err)

	// If any errors occurred, return no results - only errors
	if len(errs) > 0 {
		err = CombineErrs(errs)
		paths = nil
		goto end
	}

	paths = make([]P, len(entries))
	for i, e := range entries {
		paths[i] = P(e)
	}
end:
	return paths, err
}

func maybeSkipEntry(ctx context.Context, root dt.DirPath, de *dt.DirEntry, repoDirtyCache map[dt.DirPath]bool, errs *[]error, args FindGoModFilesArgs) (skip bool) {
	var moduleDir dt.DirPath
	var repoRoot dt.DirPath
	var cached bool
	var isDirty bool
	var path dt.Filepath
	var err error

	if !goModRegexp.MatchString(string(de.Rel)) {
		skip = true
		goto end
	}

	// Build absolute filepath from root and relative path
	path = dt.FilepathJoin(root, de.Rel)

	// Get module directory
	moduleDir = path.Dir()

	// Find repo root
	repoRoot, err = goutils.FindRepoRoot(moduleDir)
	switch {
	case errors.Is(err, goutils.ErrRepoRootNotFound):
		// Not in a git repo, include the module
		err = nil //nolint:ineffassign // a module outside any git repo is still included
		skip = false
		goto end
	case err != nil:
		err = NewErr(ErrFindRepoError, "module_dir", moduleDir, err)
		*errs = append(*errs, err)
		if !args.SilenceErrs {
			args.Logger.Warn(ErrNoRepoRoot.Error(), "path", path, "error", err)
		}
		// Continue scanning, but skip this entry
		skip = true
		goto end
	default:
		// Carry on
	}

	// If IncludeCleanRepos is true, don't filter by repo status
	if args.IncludeCleanRepos {
		skip = false
		goto end
	}

	// Check if we've already checked this repo's dirty status
	isDirty, cached = repoDirtyCache[repoRoot]
	if !cached {
		// Check git status to see if repo has uncommitted changes
		isDirty, err = isRepoDirty(ctx, repoRoot)
		if err != nil {
			err = NewErr(ErrFailedToCheckGitStatus, repoRoot.ErrKV(), err)
			*errs = append(*errs, err)
			if !args.SilenceErrs {
				args.Logger.Warn("failed to check git status", "repo_root", repoRoot, "error", err)
			}
			// Continue scanning, but skip this entry
			skip = true
			goto end
		}
		repoDirtyCache[repoRoot] = isDirty
	}

	// Skip modules in clean repos
	skip = !isDirty

end:
	if skip && de.IsDir() {
		de.SkipDir()
	}
	return skip
}

// isRepoDirty checks if a git repository has uncommitted changes
// Returns true if there are any uncommitted changes (staged, unstaged, or untracked files)
// Uses git status --porcelain which doesn't check upstream branches
func isRepoDirty(ctx context.Context, repoRoot dt.DirPath) (isDirty bool, err error) {
	var repo *gitutils.Repo
	var output string

	repo, err = gitutils.OpenRepo(ctx, repoRoot)
	if err != nil {
		goto end
	}

	// Use git status --porcelain which returns empty output for clean repos
	// This doesn't check upstream branches, just working tree status
	output, err = repo.Status(ctx, nil)
	if err != nil {
		goto end
	}

	// If output is non-empty, repo has changes
	isDirty = len(strings.TrimSpace(output)) > 0

end:
	return isDirty, err
}
