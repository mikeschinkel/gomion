package gompkg

import (
	"context"
	"sort"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gogit"
	"github.com/mikeschinkel/gomion/gommod/goutils"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

// RequireCheckResult represents a single require line that may need updating.
type RequireCheckResult struct {
	ModDir         dt.DirPath         // Directory of the module containing the go.mod
	ModulePath     goutils.ModulePath // Module path of the module containing the require
	RequirePath    goutils.ModulePath // The dependency in the require line
	CurrentVersion dt.Version         // Current require version
	LatestVersion  dt.Version         // Latest published tag version
	HasReplace     bool               // True if a replace covers this require
	IsIntraRepo    bool               // True if replace is intra-repo (relative path)
	NeedsReverify  bool               // True if updating requires re-verification
}

// ID returns a unique identifier for this require check result (implements teamodal.MultiSelectItem)
func (r RequireCheckResult) ID() string {
	return string(r.ModulePath) + ":" + string(r.RequirePath)
}

// Label returns the display text for this require check result (implements teamodal.MultiSelectItem)
func (r RequireCheckResult) Label() string {
	label := string(r.RequirePath) + "  " + string(r.CurrentVersion) + " → " + string(r.LatestVersion)
	if r.HasReplace && r.IsIntraRepo {
		label += "  [replace active]"
	}
	if r.NeedsReverify {
		label += "  [re-verify needed]"
	}
	return label
}

// RequireCheckSummary groups results for a single module's go.mod.
type RequireCheckSummary struct {
	ModDir     dt.DirPath
	ModulePath goutils.ModulePath
	Results    []RequireCheckResult
	HasUpdates bool
}

// CheckRequireVersionsArgs holds the parameters for CheckRequireVersions.
type CheckRequireVersionsArgs struct {
	ModDir   dt.DirPath
	RepoRoot dt.DirPath
	Graph    *gogit.ModuleGraph
}

// CheckRequireVersions parses the go.mod in modDir and checks each require line
// against the latest tag in the dependency's local repo. Returns a summary of
// stale requires with available updates.
func CheckRequireVersions(ctx context.Context, args CheckRequireVersionsArgs) (summary *RequireCheckSummary, err error) {
	var content []byte
	var parsed *modfile.File
	var goModPath dt.Filepath

	goModPath = dt.FilepathJoin(args.ModDir, "go.mod")

	content, err = goModPath.ReadFile()
	if err != nil {
		err = NewErr(ErrRequireCheck, "go_mod_path", goModPath, err)
		goto end
	}

	parsed, err = modfile.ParseLax(string(goModPath), content, nil)
	if err != nil {
		err = NewErr(ErrRequireCheck, "go_mod_path", goModPath, err)
		goto end
	}

	if parsed.Module == nil {
		goto end
	}

	summary = &RequireCheckSummary{
		ModDir:     args.ModDir,
		ModulePath: goutils.ModulePath(parsed.Module.Mod.Path),
	}

	for _, req := range parsed.Require {
		result := checkSingleRequire(ctx, args, parsed, req)
		if result == nil {
			continue
		}
		result.ModDir = args.ModDir
		result.ModulePath = goutils.ModulePath(parsed.Module.Mod.Path)
		summary.Results = append(summary.Results, *result)
	}

	summary.HasUpdates = len(summary.Results) > 0

end:
	return summary, err
}

// checkSingleRequire checks one require line against its latest tag.
// Returns nil if the require is up-to-date or the dependency is not local.
func checkSingleRequire(ctx context.Context, args CheckRequireVersionsArgs, parsed *modfile.File, req *modfile.Require) *RequireCheckResult {
	reqPath := goutils.ModulePath(req.Mod.Path)

	// Check if this required module is in the local graph
	if args.Graph == nil {
		return nil
	}
	dirMap, ok := args.Graph.ModuleDirByModulePath[reqPath]
	if !ok {
		return nil
	}

	// Find the repo for this module
	var modDir goutils.ModuleDir
	for md := range dirMap {
		modDir = md
		break
	}
	repo, ok := args.Graph.ReposByModuleDir[modDir]
	if !ok {
		return nil
	}

	// Look up the latest tag for this module
	gitRepo, repoErr := gitutils.OpenRepo(ctx, repo.DirPath)
	if repoErr != nil {
		return nil
	}

	// Determine the tag prefix for sub-modules
	tagPrefix := tagPrefixForModule(reqPath, repo.DirPath, modDir)

	latestVersion, latestErr := latestSemverTag(ctx, gitRepo, tagPrefix)
	if latestErr != nil || latestVersion == "" {
		return nil
	}

	currentVersion := dt.Version(req.Mod.Version)
	if semver.Compare(string(currentVersion), string(latestVersion)) >= 0 {
		// Current version is already at or ahead of latest
		return nil
	}

	// Check if a replace directive covers this require
	hasReplace, isIntraRepo := checkReplaceForRequire(parsed, reqPath, args.RepoRoot, args.ModDir)

	return &RequireCheckResult{
		RequirePath:    reqPath,
		CurrentVersion: currentVersion,
		LatestVersion:  latestVersion,
		HasReplace:     hasReplace,
		IsIntraRepo:    isIntraRepo,
		NeedsReverify:  !hasReplace,
	}
}

// tagPrefixForModule determines the git tag prefix for a module.
// For root modules, the prefix is empty. For sub-modules, it's the relative path
// from the repo root (e.g., "dtx" for a module at repo/dtx/).
func tagPrefixForModule(modulePath goutils.ModulePath, repoDir, modDir dt.DirPath) dt.PathSegments {
	rel, err := modDir.Rel(repoDir)
	if err != nil || dt.RelDirPath(rel).IsRoot() {
		return ""
	}
	return rel
}

// latestSemverTag finds the latest semver tag with the given prefix.
// For root modules (prefix=""), looks for tags like "v1.2.3".
// For sub-modules (prefix="dtx"), looks for tags like "dtx/v1.2.3" and extracts "v1.2.3".
func latestSemverTag(ctx context.Context, repo *gitutils.Repo, prefix dt.PathSegments) (dt.Version, error) {
	tags, err := repo.Tags(ctx, prefix)
	if err != nil {
		return "", err
	}

	var semverTags []string
	for _, tag := range tags {
		// Extract the version part: for "dtx/v1.2.3" → "v1.2.3", for "v1.2.3" → "v1.2.3"
		ver := tag
		if !prefix.IsRoot() {
			ver = strings.TrimPrefix(tag, string(prefix)+"/")
		}
		if semver.IsValid(ver) {
			semverTags = append(semverTags, ver)
		}
	}

	if len(semverTags) == 0 {
		return "", nil
	}

	sort.Slice(semverTags, func(i, j int) bool {
		return semver.Compare(semverTags[i], semverTags[j]) > 0
	})

	return dt.Version(semverTags[0]), nil
}

// checkReplaceForRequire checks if any replace directive in the parsed go.mod
// covers the given require path. Returns (hasReplace, isIntraRepo).
func checkReplaceForRequire(parsed *modfile.File, reqPath goutils.ModulePath, repoRoot, modDir dt.DirPath) (hasReplace, isIntraRepo bool) {
	for _, rep := range parsed.Replace {
		if goutils.ModulePath(rep.Old.Path) != reqPath {
			continue
		}
		hasReplace = true
		// Check if the replace target is a local path (intra-repo)
		newPath := rep.New.Path
		if isLocalReplacePath(newPath) {
			goReplace := goutils.NewReplace(
				goutils.NewPathVersion(goutils.ModulePath(rep.Old.Path), dt.Version(rep.Old.Version)),
				goutils.NewPathVersion(goutils.ModulePath(rep.New.Path), dt.Version(rep.New.Version)),
			)
			kind := goutils.ClassifyReplace(repoRoot, modDir, goReplace)
			isIntraRepo = kind == goutils.IntraRepoReplace
		}
		break
	}
	return hasReplace, isIntraRepo
}

// isLocalReplacePath returns true if the path looks like a local filesystem path.
func isLocalReplacePath(p string) bool {
	switch {
	case len(p) == 0:
		return false
	case p[0] == '/' || p[0] == '~':
		return true
	case len(p) >= 2 && p[:2] == "./":
		return true
	case len(p) >= 3 && p[:3] == "../":
		return true
	case p == "." || p == "..":
		return true
	default:
		return false
	}
}

// ApplyRequireUpdates modifies go.mod files to update require lines to their
// latest versions. Same pattern as ApplyCascadeUpdate.
func ApplyRequireUpdates(updates []RequireCheckResult) (err error) {
	for _, u := range updates {
		err = applySingleRequireUpdate(u)
		if err != nil {
			goto end
		}
	}
end:
	return err
}

// applySingleRequireUpdate updates a single require line in a go.mod file.
func applySingleRequireUpdate(update RequireCheckResult) (err error) {
	var goModPath dt.Filepath
	var content []byte
	var parsed *modfile.File
	var output []byte

	goModPath = dt.FilepathJoin(update.ModDir, "go.mod")

	content, err = goModPath.ReadFile()
	if err != nil {
		goto end
	}

	parsed, err = modfile.Parse(string(goModPath), content, nil)
	if err != nil {
		goto end
	}

	err = parsed.AddRequire(string(update.RequirePath), string(update.LatestVersion))
	if err != nil {
		goto end
	}

	parsed.Cleanup()

	output, err = parsed.Format()
	if err != nil {
		goto end
	}

	err = goModPath.WriteFile(output, 0644)

end:
	return err
}
