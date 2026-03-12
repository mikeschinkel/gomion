package gompkg

import (
	"context"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// ApplyIgnoreIntentsResult contains the results of applying ignore/exclude intents
type ApplyIgnoreIntentsResult struct {
	IgnoredCount  int // Number of patterns written to .gitignore
	ExcludedCount int // Number of patterns written to .git/info/exclude
	IgnoredFiles  []dt.RelFilepath
	ExcludedFiles []dt.RelFilepath
}

// ApplyIgnoreIntents writes ignore/exclude intents to appropriate git ignore files.
// Orchestrates the process:
//  1. Collects files with ignore/exclude intents from commit plan
//  2. Converts file paths to git ignore patterns
//  3. Writes patterns to .gitignore and/or .git/info/exclude
//  4. Unstages the files (so they're actually ignored by git)
//  5. Returns counts for success messaging
//
// Note: Does NOT modify the commit plan - caller should remove applied files.
func ApplyIgnoreIntents(ctx context.Context, commitPlan *CommitPlan, repoRoot dt.DirPath) (result ApplyIgnoreIntentsResult, err error) {
	var ignoredFiles []dt.RelFilepath
	var excludedFiles []dt.RelFilepath
	var ignoredPatterns []string
	var excludedPatterns []string
	var allFiles []dt.RelFilepath

	// Collect files with ignore/exclude intents
	ignoredFiles, excludedFiles = collectIgnoreExcludeFiles(commitPlan)

	// Convert file paths to git ignore patterns
	ignoredPatterns = filesToPatterns(ignoredFiles)
	excludedPatterns = filesToPatterns(excludedFiles)

	// Write to .gitignore if we have ignore intents
	if len(ignoredPatterns) > 0 {
		err = gitutils.AppendToGitignore(repoRoot, ignoredPatterns)
		if err != nil {
			err = NewErr(ErrApplyIgnores, err)
			goto end
		}
		result.IgnoredFiles = ignoredFiles
		result.IgnoredCount = len(ignoredFiles)
	}

	// Write to .git/info/exclude if we have exclude intents
	if len(excludedPatterns) > 0 {
		err = gitutils.AppendToGitExclude(repoRoot, excludedPatterns)
		if err != nil {
			err = NewErr(ErrApplyIgnores, err)
			goto end
		}
		result.ExcludedFiles = excludedFiles
		result.ExcludedCount = len(excludedFiles)
	}

	// Unstage all files (necessary for staged files to be ignored)
	allFiles = append(append([]dt.RelFilepath{}, ignoredFiles...), excludedFiles...)
	if len(allFiles) > 0 {
		err = gitutils.UnstageFiles(ctx, repoRoot, allFiles)
		if err != nil {
			err = NewErr(ErrApplyIgnores, err)
			goto end
		}
	}

end:
	return result, err
}

// collectIgnoreExcludeFiles scans commit plan and returns files with ignore/exclude intents.
// Scans all filesets (modules) in the commit plan.
func collectIgnoreExcludeFiles(commitPlan *CommitPlan) (ignoredFiles, excludedFiles []dt.RelFilepath) {
	ignoredFiles = make([]dt.RelFilepath, 0)
	excludedFiles = make([]dt.RelFilepath, 0)

	for fp, entry := range commitPlan.Files {
		switch entry.Intent {
		case gomion.GitIgnoreIntent:
			ignoredFiles = append(ignoredFiles, fp)
		case gomion.GitExcludeIntent:
			excludedFiles = append(excludedFiles, fp)
		}
	}

	return ignoredFiles, excludedFiles
}

// filesToPatterns converts file paths to git ignore patterns.
// Directories get trailing "/" to match directory and contents.
// Files are used as-is (relative to repo root).
func filesToPatterns(files []dt.RelFilepath) (patterns []string) {
	patterns = make([]string, 0, len(files))

	for _, file := range files {
		pattern := string(file)
		// TODO: Detect if path is a directory and append "/"
		// For now, assume files are files and dirs already end with /
		// This will need to be enhanced if we don't store directory marker
		patterns = append(patterns, pattern)
	}

	return patterns
}
