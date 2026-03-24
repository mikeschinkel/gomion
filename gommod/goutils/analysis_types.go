package goutils

// OutputFormat specifies the output format for analysis summaries
type OutputFormat string

const (
	MarkdownFormat    OutputFormat = "markdown"     // For AI prompts
	TextFormat        OutputFormat = "text"         // Plain text (logs, files)
	ANSIEscapedFormat OutputFormat = "ansi_escaped" // Terminal display (colors, bold, etc.)
)

// AnalysisResult is implemented by all analysis result types for formatting
type AnalysisResult interface {
	AnalysisSummary(format OutputFormat) string
}

// FindingType indicates compatibility assessment
type FindingType string

const (
	FindingUnspecified              FindingType = ""
	FindingBreaking                 FindingType = "breaking"
	FindingLikelyCompatible         FindingType = "likely-compatible" // NEVER claim absolute "compatible"
	FindingMaybeCompatible          FindingType = "maybe-compatible"
	FindingUnknown                  FindingType = "unknown"
	FindingNoChanges                FindingType = "no-changes"
	FindingUserReviewedNonBreaking  FindingType = "user-reviewed-non-breaking"
)
