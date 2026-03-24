package goutils

import (
	"strings"

	"github.com/mikeschinkel/gomion/gommod/gitutils"
)

// CommitSignalType represents the type of signal from a commit message
type CommitSignalType string

const (
	CommitSignalNone     CommitSignalType = ""
	CommitSignalFix      CommitSignalType = "fix"      // PATCH bump
	CommitSignalFeat     CommitSignalType = "feat"     // MINOR bump
	CommitSignalBreaking CommitSignalType = "breaking" // MAJOR bump (or MINOR for v0.x)
)

// CommitMessageFindings holds the results of analyzing commit messages
type CommitMessageFindings struct {
	Finding       FindingType      // Unified finding from all commit messages
	HighestSignal CommitSignalType // The highest-priority signal found
	BreakingCount int              // Number of commits with breaking indicators
	FeatCount     int              // Number of commits with feat: prefix
	FixCount      int              // Number of commits with fix: prefix
	TotalCommits  int              // Total commits analyzed
}

// AnalyzeCommitMessages scans commit messages for breaking change indicators,
// feature signals, and fix signals. The highest-priority signal wins across
// all commits: breaking > feat (MINOR) > fix (PATCH).
func AnalyzeCommitMessages(commits []gitutils.CommitLogEntry) (findings CommitMessageFindings) {
	findings.TotalCommits = len(commits)

	if len(commits) == 0 {
		findings.Finding = FindingNoChanges
		goto end
	}

	for _, commit := range commits {
		signal := classifyCommitMessage(commit)
		switch signal {
		case CommitSignalBreaking:
			findings.BreakingCount++
		case CommitSignalFeat:
			findings.FeatCount++
		case CommitSignalFix:
			findings.FixCount++
		}
	}

	// Determine highest priority signal and corresponding finding
	switch {
	case findings.BreakingCount > 0:
		findings.HighestSignal = CommitSignalBreaking
		findings.Finding = FindingBreaking
	case findings.FeatCount > 0:
		findings.HighestSignal = CommitSignalFeat
		findings.Finding = FindingLikelyCompatible
	case findings.FixCount > 0:
		findings.HighestSignal = CommitSignalFix
		findings.Finding = FindingLikelyCompatible
	default:
		findings.Finding = FindingUnknown
	}

end:
	return findings
}

// ClassifyCommitSubject determines the signal type from a commit subject line.
// Exported for use by UI code that needs per-commit colorization.
func ClassifyCommitSubject(subject string) CommitSignalType {
	return classifyCommitMessage(gitutils.CommitLogEntry{Subject: subject})
}

// classifyCommitMessage determines the signal type for a single commit.
// Checks for breaking change indicators first (highest priority), then feat/fix.
func classifyCommitMessage(commit gitutils.CommitLogEntry) (signal CommitSignalType) {
	subject := commit.Subject

	// Check for breaking change indicator via `!` after type/scope
	// Per conventional commits v1.0.0: "feat!:", "fix!:", "feat(scope)!:", etc.
	if hasBreakingBangPrefix(subject) {
		signal = CommitSignalBreaking
		goto end
	}

	// Check for BREAKING CHANGE footer in body
	if hasBreakingChangeFooter(commit.Body) {
		signal = CommitSignalBreaking
		goto end
	}

	// Check for feat: prefix (MINOR bump)
	if hasConventionalPrefix(subject, "feat") {
		signal = CommitSignalFeat
		goto end
	}

	// Check for fix: prefix (PATCH bump)
	if hasConventionalPrefix(subject, "fix") {
		signal = CommitSignalFix
		goto end
	}

end:
	return signal
}

// hasBreakingBangPrefix checks if the subject has a breaking change `!` indicator.
// Matches: "type!: ...", "type(scope)!: ..."
func hasBreakingBangPrefix(subject string) (found bool) {
	// Find the position of the first `:` in the subject
	colonIdx := strings.Index(subject, ":")
	if colonIdx < 2 {
		goto end
	}

	// The character before `:` must be `!`
	if subject[colonIdx-1] == '!' {
		found = true
	}

end:
	return found
}

// hasBreakingChangeFooter checks if the commit body contains a "BREAKING CHANGE:" footer.
func hasBreakingChangeFooter(body string) (found bool) {
	if body == "" {
		goto end
	}

	// Check for "BREAKING CHANGE:" or "BREAKING-CHANGE:" per conventional commits spec
	if strings.Contains(body, "BREAKING CHANGE:") || strings.Contains(body, "BREAKING-CHANGE:") {
		found = true
	}

end:
	return found
}

// hasConventionalPrefix checks if the subject starts with a conventional commit type prefix.
// Matches: "type: ...", "type(scope): ..."
func hasConventionalPrefix(subject, typeName string) (found bool) {
	// Direct prefix: "type: "
	if strings.HasPrefix(subject, typeName+": ") {
		found = true
		goto end
	}

	// Scoped prefix: "type(scope): "
	if strings.HasPrefix(subject, typeName+"(") {
		parenClose := strings.Index(subject, ")")
		if parenClose > 0 && parenClose+1 < len(subject) && subject[parenClose+1] == ':' {
			found = true
		}
	}

end:
	return found
}
