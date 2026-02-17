package gitutils

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/mod/semver"
)

type GitRef string

type Repo struct {
	Root   dt.DirPath
	Branch GitRef
	Remote GitRemote
}

func OpenRepo(dir dt.DirPath) (repo *Repo, err error) {
	var root dt.DirPath
	var out []byte

	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = string(dir)
	out, err = cmd.Output()
	if err != nil {
		err = NewErr(ErrNotGitRepo, err)
		goto end
	}

	root = dt.DirPath(bytes.TrimSpace(out))
	if root == "" {
		err = ErrNotGitRepo
	}
	repo = &Repo{
		Root: root,
	}

	// Get current branch
	repo.Branch, err = repo.currentBranch()
	if err != nil {
		goto end
	}

	// Get Remote name
	repo.Remote, err = repo.currentRemote()
	if err != nil {
		goto end
	}

end:
	if err != nil {
		err = WithErr(err, dir.ErrKV())
	}
	return repo, err
}

func (r *Repo) RevParse(ref string) (string, error) {
	out, err := r.runGit(context.Background(), r.Root, "rev-parse", ref)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// Status returns git status output
// By default returns machine-readable format (--porcelain)
// If args.HumanReadable is true, returns human-readable format
// If args.Path is provided, status is scoped to that path
func (r *Repo) Status(ctx context.Context, args *StatusArgs) (output string, err error) {
	return Status(ctx, r.Root, args)
}

func (r *Repo) FilesMap(ctx context.Context, args *StatusArgs) (m FilesMap, err error) {
	var output string
	if args == nil {
		args = &StatusArgs{}
	}
	args.HumanReadable = false
	output, err = r.Status(ctx, args)
	if err != nil {
		goto end
	}

	// Parse git status
	m, err = ParseFilesMap(output)
	if err != nil {
		goto end
	}

end:
	return m, err
}

func (r *Repo) IsDirty() (bool, error) {
	out, err := r.Status(context.Background(), nil)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

// IsDirtyInPath checks if there are uncommitted changes within a specific path
func (r *Repo) IsDirtyInPath(relPath dt.PathSegments) (bool, error) {
	out, err := r.Status(context.Background(), &StatusArgs{Path: relPath})
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

func (r *Repo) UpstreamState() (us UpstreamState, err error) {
	var out string
	var fields []string

	_, err = r.runGit(context.Background(), r.Root, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	if err != nil {
		goto end
	}
	out, err = r.runGit(context.Background(), r.Root, "rev-list", "--left-right", "--count", "HEAD...@{u}")
	if err != nil {
		goto end
	}
	fields = strings.Fields(strings.TrimSpace(out))
	if len(fields) != 2 {
		err = fmt.Errorf("unexpected rev-list output: %q", out)
		goto end
	}
	us = UpstreamState{
		ahead:  r.toIntPtr(fields[0]),
		behind: r.toIntPtr(fields[1]),
	}
end:
	return us, err
}

// currentBranch returns the name of the current branch
func (r *Repo) currentBranch() (ref GitRef, err error) {
	var branch string
	branch, err = r.runGit(context.Background(), r.Root, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		goto end
	}
	ref = GitRef(strings.TrimSpace(branch))
end:
	return ref, err
}

// currentRenote the name of the upstream Remote (typically "origin")
func (r *Repo) currentRemote() (remote GitRemote, err error) {
	var out string
	var parts []string

	out, err = r.runGit(context.Background(), r.Root, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	if err != nil {
		goto end
	}
	remote = GitRemote{}
	// Output is like "origin/main", extract "origin"
	parts = strings.Split(strings.TrimSpace(out), "/")
	switch len(parts) {
	case 1:
		remote.Name = RemoteName(parts[0])
		fallthrough
	case 2:
		remote.Branch = GitRef(parts[1])
	}
end:
	return remote, err
}

// CurrentRemoteURL returns the push URL of the current remote
// Tries get-url first, falls back to parsing remote -v output
func (r *Repo) CurrentRemoteURL() (url dt.URL, err error) {
	var remoteName string
	var out string
	var lines []string
	var fields []string
	var u string

	// Use remote name from Repo if available, otherwise default to first remote
	remoteName = DefaultRemote // origin
	if r.Remote.Name != "" {
		remoteName = string(r.Remote.Name)
	}

	// Try get-url first (simpler, but may not work on all git versions)
	u, err = r.runGit(context.Background(), r.Root, "remote", "get-url", remoteName)
	if err == nil && strings.TrimSpace(u) != "" {
		url, err = dt.ParseURL(strings.TrimSpace(u))
		goto end
	}

	// Fall back to parsing remote -v output
	out, err = r.runGit(context.Background(), r.Root, "remote", "-v")
	if err != nil {
		goto end
	}

	// Parse output: "remotename\turl (push)"
	// Find first line with "(push)"
	lines = strings.Split(strings.TrimSpace(out), "\n")
	for _, line := range lines {
		if strings.Contains(line, "(push)") {
			// Split on whitespace
			fields = strings.Fields(line)
			if len(fields) >= 2 {
				url, err = dt.ParseURL(fields[1])
				goto end
			}
		}
	}

	err = fmt.Errorf("no push remote found")

end:
	return url, err
}

// StatusCounts returns counts of staged, unstaged, and untracked files
type StatusCounts struct {
	Staged    int
	Unstaged  int
	Untracked int
}

func (r *Repo) StatusCounts(ctx context.Context, args *StatusArgs) (counts StatusCounts, err error) {
	var out string
	var lines []string

	out, err = r.Status(ctx, args)
	if err != nil {
		goto end
	}
	lines = strings.Split(strings.TrimSpace(out), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		if len(line) < 2 {
			continue
		}
		x := line[0] // Index (staged) status
		y := line[1] // Worktree (unstaged) status

		// Untracked files
		if x == '?' && y == '?' {
			counts.Untracked++
			continue
		}

		// Staged changes
		if x != ' ' && x != '?' {
			counts.Staged++
		}

		// Unstaged changes
		if y != ' ' && y != '?' {
			counts.Unstaged++
		}
	}

end:
	return counts, err
}

// StatusCountsInPathExcluding returns counts of staged, unstaged, and untracked files within a specific path,
// excluding files in specified subpaths (e.g., to exclude submodules)
func (r *Repo) StatusCountsInPathExcluding(relPath dt.PathSegments, excludePaths []dt.PathSegments) (counts StatusCounts, err error) {
	var out string
	var lines []string
	var pathPrefix string

	// Get status for the entire path
	out, err = r.Status(context.Background(), &StatusArgs{Path: relPath})
	if err != nil {
		goto end
	}

	// Build path prefix for filtering (with trailing slash if not root)
	// Note: "." means current directory (same as empty string for our purposes)
	if relPath != "" && relPath != "." {
		pathPrefix = string(relPath) + "/"
	}

	lines = strings.Split(strings.TrimSpace(out), "\n")
	for _, line := range lines {
		var filePath string
		var shouldExclude bool

		if line == "" {
			continue
		}
		if len(line) < 3 {
			continue
		}

		// Extract file path from git status output (format: "XY path" where XY is 2-char status)
		filePath = strings.TrimSpace(line[3:])

		// Remove the path prefix to get relative path within module
		if pathPrefix != "" {
			if !strings.HasPrefix(filePath, pathPrefix) {
				continue // Not in our path
			}
			filePath = strings.TrimPrefix(filePath, pathPrefix)
		}

		// Check if this file is in an excluded subpath
		shouldExclude = false
		for _, excludePath := range excludePaths {
			excludePrefix := string(excludePath) + "/"
			if strings.HasPrefix(filePath, excludePrefix) || filePath == string(excludePath) {
				shouldExclude = true
				break
			}
		}

		if shouldExclude {
			continue
		}

		// Count this file
		x := line[0] // Index (staged) status
		y := line[1] // Worktree (unstaged) status

		// Untracked files
		if x == '?' && y == '?' {
			counts.Untracked++
			continue
		}

		// Staged changes
		if x != ' ' && x != '?' {
			counts.Staged++
		}

		// Unstaged changes
		if y != ' ' && y != '?' {
			counts.Unstaged++
		}
	}

end:
	return counts, err
}

// FetchTags fetches all tags from the remote repository
func (r *Repo) FetchTags(ctx context.Context) error {
	var remoteName string

	// Get remote name (typically "origin")
	if r.Remote.Name != "" {
		remoteName = string(r.Remote.Name)
	} else {
		remoteName = "origin"
	}

	_, err := r.runGit(ctx, r.Root, "fetch", "--tags", remoteName)
	return err
}

func (r *Repo) toIntPtr(s string) (n *int) {
	n = new(int)
	*n, _ = strconv.Atoi(s)
	return n
}

func (r *Repo) Tags(ctx context.Context, prefix string) (tags []string, err error) {
	out, err := r.runGit(ctx, r.Root, "tag", "--list")
	if err != nil {
		goto end
	}

	// Normalize prefix: "." means root (same as empty)
	if prefix == "." {
		prefix = ""
	}

	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		tag := strings.TrimSpace(line)
		switch {
		case tag == "":
			continue
		case prefix == "" && strings.Contains(tag, "/"):
			continue
		case prefix != "" && !strings.HasPrefix(tag, prefix+"/"):
			continue
		}
		tags = append(tags, tag)
	}
end:
	return tags, err
}

// RemoteTags returns all tags from the remote repository
func (r *Repo) RemoteTags(ctx context.Context, prefix string) (tags []string, err error) {
	var out string
	var remoteName string

	// Get remote name (typically "origin")
	if r.Remote.Name != "" {
		remoteName = string(r.Remote.Name)
	} else {
		remoteName = "origin"
	}

	out, err = r.runGit(ctx, r.Root, "ls-remote", "--tags", remoteName)
	if err != nil {
		goto end
	}

	// Normalize prefix: "." means root (same as empty)
	if prefix == "." {
		prefix = ""
	}

	// Parse ls-remote output: "hash refs/tags/tagname" or "hash refs/tags/tagname^{}"
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		ref := fields[1]
		// Skip dereferenced tags (those ending with ^{})
		if strings.HasSuffix(ref, "^{}") {
			continue
		}

		// Extract tag name from refs/tags/tagname
		if !strings.HasPrefix(ref, "refs/tags/") {
			continue
		}
		tag := strings.TrimPrefix(ref, "refs/tags/")

		// Apply prefix filter
		switch {
		case prefix == "" && strings.Contains(tag, "/"):
			continue
		case prefix != "" && !strings.HasPrefix(tag, prefix+"/"):
			continue
		}

		tags = append(tags, tag)
	}

end:
	return tags, err
}

// CompareRemoteTags checks if remote has newer tags than local
// Returns: missingTags (tags on remote but not local), error
func (r *Repo) CompareRemoteTags(ctx context.Context, prefix string) (missingTags []string, err error) {
	var localTags []string
	var remoteTags []string
	var localTagSet map[string]bool

	localTags, err = r.Tags(ctx, prefix)
	if err != nil {
		goto end
	}

	remoteTags, err = r.RemoteTags(ctx, prefix)
	if err != nil {
		goto end
	}

	// Build set of local tags for fast lookup
	localTagSet = make(map[string]bool, len(localTags))
	for _, tag := range localTags {
		localTagSet[tag] = true
	}

	// Find tags that exist on remote but not locally
	for _, tag := range remoteTags {
		if !localTagSet[tag] {
			missingTags = append(missingTags, tag)
		}
	}

	// Sort missing tags (newest first if they're semver)
	if len(missingTags) > 0 {
		sort.Slice(missingTags, func(i, j int) bool {
			return semver.Compare(missingTags[i], missingTags[j]) > 0
		})
	}

end:
	return missingTags, err
}

type LatestTagArgs struct {
	IncludeUnreachable bool // default: false
	AllowNonSemver     bool // default: false
	ModuleRelPath      dt.RelDirPath
}

// LatestTag returns the latest reachable semver tag by default.
// Passing non-default options is currently unsupported.
func (r *Repo) LatestTag(ctx context.Context, headCommit string, args *LatestTagArgs) (latest string, err error) {
	var semverTags []string
	var reachable []string
	var tags []string

	switch {
	case args == nil:
		args = &LatestTagArgs{}
	case args.IncludeUnreachable:
		panic("IncludeUnreachable option for Repo.LatestTag() is not yet implemented")
	case args.AllowNonSemver:
		panic("AllowNonSemver option for Repo.LatestTag() is not yet implemented")
	}

	tags, err = r.Tags(ctx, string(args.ModuleRelPath))

	if err != nil {
		goto end
	}

	for _, tag := range tags {
		if !semver.IsValid(tag) {
			continue
		}
		semverTags = append(semverTags, tag)
	}

	if len(semverTags) == 0 {
		err = ErrNoSemverTags
		goto end
	}

	for _, tag := range semverTags {
		ok, err := r.isAncestor(r.Root, tag, headCommit)
		if err != nil {
			goto end
		}
		if ok {
			reachable = append(reachable, tag)
		}
	}
	if len(reachable) == 0 {
		err = ErrNoReachableSemverTags
		goto end
	}

	sort.Slice(reachable, func(i, j int) bool {
		return semver.Compare(reachable[i], reachable[j]) > 0
	})
	latest = reachable[0]
end:
	return latest, err
}

func (r *Repo) isAncestor(gitDir dt.DirPath, olderRef, newerRef string) (isAncestor bool, err error) {
	var ok bool
	var ee *exec.ExitError

	cmd := exec.Command("git", "merge-base", "--is-ancestor", olderRef, newerRef)
	cmd.Dir = string(gitDir)
	err = cmd.Run()
	if err == nil {
		isAncestor = true
		goto end
	}

	ok = errors.As(err, &ee)
	if !ok {
		err = fmt.Errorf("git merge-base failed: %w", err)
		goto end
	}
	if ee.ExitCode() != 1 {
		err = fmt.Errorf("git merge-base failed with exit code %d: %w", ee.ExitCode(), err)
		goto end
	}

end:
	return isAncestor, err
}

func (r *Repo) DiffNameStatus(ctx context.Context, fromRef, toRef string, patterns ...string) (newLines []string, err error) {
	var lines []string
	var out string
	var n int
	args := []string{"diff", "--name-status", fmt.Sprintf("%s..%s", fromRef, toRef), "--"}
	args = append(args, patterns...)
	out, err = r.runGit(ctx, r.Root, args...)
	if err != nil {
		goto end
	}
	lines = strings.Split(strings.TrimSpace(out), "\n")
	newLines = make([]string, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		newLines[n] = line
		n++
	}
	lines = newLines[:n]
end:
	return lines, err
}

func (r *Repo) DiffNumStat(fromRef, toRef string, patterns ...string) ([]string, error) {
	args := []string{"diff", "--numstat", fmt.Sprintf("%s..%s", fromRef, toRef), "--"}
	args = append(args, patterns...)
	out, err := r.runGit(context.Background(), r.Root, args...)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func (r *Repo) OpenCachedWorktree(ctx context.Context) (wt *CachedWorktree, err error) {
	return openCachedWorktree(ctx, r)
}

// GetChangedFiles returns all changed files in the working directory
// This includes both staged and unstaged changes
func (r *Repo) GetChangedFiles(ctx context.Context) (files []dt.RelFilepath, err error) {
	var out string
	var lines []string

	// Use git status --porcelain to get all changed files
	// Format: XY filename
	// X = staged status, Y = unstaged status
	out, err = r.Status(ctx, nil)
	if err != nil {
		goto end
	}

	lines = strings.Split(out, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		// Split on first space only to separate status from filename
		// Handles filenames with spaces correctly
		parts := strings.SplitN(line, " ", 2)
		if len(parts) < 2 {
			continue
		}
		fp := dt.RelFilepath(parts[1])
		if len(fp) == 0 {
			continue
		}
		if fp[0] == ' ' {
			fp = fp[1:]
		}
		files = append(files, fp)
	}

end:
	return files, err
}

// GetChangedFilesFiltered returns changed files matching the filter function
// This includes both staged and unstaged changes, filtered by the provided function
func (r *Repo) GetChangedFilesFiltered(ctx context.Context, filter FileFilter, _ *StatusArgs) (filtered []dt.RelFilepath, err error) {
	var allFiles []dt.RelFilepath

	// Get all changed files
	allFiles, err = r.GetChangedFiles(ctx)
	if err != nil {
		goto end
	}

	// Apply filter if provided
	if filter != nil {
		filtered = make([]dt.RelFilepath, 0, len(allFiles))
		for _, file := range allFiles {
			if filter(file) {
				filtered = append(filtered, file)
			}
		}
	} else {
		filtered = allFiles
	}

end:
	return filtered, err
}

// GetWorkingDiff returns the full diff of all changes in the working directory
// This includes both staged and unstaged changes
func (r *Repo) GetWorkingDiff(ctx context.Context) (diff string, err error) {
	var stagedDiff string
	var unstagedDiff string

	// Get staged diff (what's in the index)
	stagedDiff, err = r.GetStagedDiff(ctx)
	if err != nil {
		goto end
	}

	// Get unstaged diff (working directory changes not in index)
	unstagedDiff, err = r.runGit(ctx, r.Root, "diff")
	if err != nil {
		goto end
	}

	// Combine both diffs
	if stagedDiff != "" && unstagedDiff != "" {
		diff = stagedDiff + "\n" + unstagedDiff
	} else if stagedDiff != "" {
		diff = stagedDiff
	} else {
		diff = unstagedDiff
	}

end:
	return diff, err
}

func (r *Repo) runGit(ctx context.Context, dir dt.DirPath, args ...string) (string, error) {
	return newGitRunner(dir).runGit(ctx, runGitArgs{Command: args})
}
