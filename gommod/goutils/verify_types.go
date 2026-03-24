package goutils

import (
	"context"
	"log/slog"
	"time"

	"github.com/mikeschinkel/go-dt"
)

// ToolStatus represents the execution status of a verification tool
type ToolStatus int

const (
	StatusPending ToolStatus = iota
	StatusRunning
	StatusPassed
	StatusFailed
	StatusSkipped
)

// String returns a human-readable status string
func (s ToolStatus) String() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusRunning:
		return "running"
	case StatusPassed:
		return "passed"
	case StatusFailed:
		return "failed"
	case StatusSkipped:
		return "skipped"
	default:
		return "unknown"
	}
}

// Symbol returns a single-character status symbol for display
func (s ToolStatus) Symbol() string {
	switch s {
	case StatusPending:
		return "○"
	case StatusRunning:
		return "●"
	case StatusPassed:
		return "✓"
	case StatusFailed:
		return "✗"
	case StatusSkipped:
		return "⊘"
	default:
		return "?"
	}
}

// ToolResult represents the result of running a single verification tool
type ToolResult struct {
	Name     string        // Tool name: "vet", "test", "lint"
	Command  string        // The exact command that was run (e.g., "go vet ./...")
	Status   ToolStatus    // Execution status
	Output   string        // Full stdout/stderr output
	Duration time.Duration // How long the tool ran
	Error    error         // nil if passed
}

// Passed returns true if the tool completed successfully
func (r ToolResult) Passed() bool {
	return r.Status == StatusPassed
}

// VerifyResult represents the aggregated result of all verification tools for a module
type VerifyResult struct {
	Module     dt.RelDirPath // Module relative path (empty for root)
	Tools      []ToolResult  // Results from each tool
	AllPassed  bool          // True if all tools passed
	Duration   time.Duration // Total verification time
	StartedAt  time.Time     // When verification started
	FinishedAt time.Time     // When verification finished
}

// VerifyArgs contains arguments for the Verify function
type VerifyArgs struct {
	// Modules to verify (can be multiple for future extension)
	Modules []dt.DirPath

	// Tools to run: "vet", "test", "lint" (empty means all)
	Tools []string

	// FailFast cancels remaining tools on first failure
	FailFast bool

	// Timeout per tool (0 means default of 5 minutes)
	Timeout time.Duration

	// TestFlags are additional flags to pass to `go test`
	TestFlags []string

	// LintTimeout overrides Timeout for golangci-lint (which often needs more time)
	LintTimeout time.Duration

	// LintVersion is the golangci-lint version to use (e.g., "v2.1.6")
	LintVersion string

	// Logger for debug output
	Logger *slog.Logger

	// OnProgress callback for streaming updates (nil = no streaming)
	OnProgress func(ToolResult)

	// OnOutputLine callback for per-line streaming (nil = no per-line streaming)
	OnOutputLine func(toolName string, line string)

	// Context for cancellation
	Ctx context.Context

	// CanaryDir is a persistent directory for the pre-flight build cache check.
	// A trivial Go program is written here and compiled to detect stale caches
	// from Go version upgrades. If empty, the canary check uses a temp directory.
	CanaryDir dt.DirPath
}

// DefaultCLITimeout is the default per-tool timeout for CLI usage
const DefaultCLITimeout = 10 * time.Minute

// DefaultTUITimeout is the default per-tool timeout for TUI usage (long-running)
const DefaultTUITimeout = 24 * time.Hour

// DefaultTimeout is the default per-tool timeout (alias for DefaultCLITimeout)
const DefaultTimeout = DefaultCLITimeout

// AllTools returns the list of all available verification tools.
// "tidy" runs first (sequentially), then remaining tools run in parallel.
func AllTools() []string {
	return []string{"tidy", "vet", "test", "lint", "gopls"}
}

// ToolRunnerFunc is a function signature for running a verification tool
type ToolRunnerFunc func(ctx context.Context, moduleDir dt.DirPath, args ToolRunnerArgs) ToolResult

// ToolRunnerArgs contains arguments for individual tool runners
type ToolRunnerArgs struct {
	// TestFlags are additional flags for go test
	TestFlags []string

	// Timeout for this specific tool
	Timeout time.Duration

	// LintVersion is the golangci-lint version to use (e.g., "v2.1.6")
	LintVersion string

	// OnOutputLine callback for per-line streaming (nil = no per-line streaming)
	OnOutputLine func(toolName string, line string)
}
