package gomcmds

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mikeschinkel/go-cfgstore"
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

var _ cliutil.CommandHandler = (*VerifyCmd)(nil)

var verifyOpts = &struct {
	dir      *string
	tools    *string
	failFast *bool
	timeout  *int
	jsonOut  *bool
	verbose  *bool
}{
	dir:      new(string),
	tools:    new(string),
	failFast: new(bool),
	timeout:  new(int),
	jsonOut:  new(bool),
	verbose:  new(bool),
}

// VerifyCmd handles running verification tools (vet, test, lint)
type VerifyCmd struct {
	*cliutil.CmdBase
}

func init() {
	cliutil.RegisterCommand(&VerifyCmd{
		CmdBase: cliutil.NewCmdBase(cliutil.CmdArgs{
			Order:       50,
			Name:        "verify",
			Usage:       "verify [flags] [directory]",
			Description: "Run verification tools (go vet, go test, golangci-lint) on a Go module",
			ArgDefs: []*cliutil.ArgDef{
				{
					Name:    "dir",
					Usage:   "Go Module directory",
					Default: ".",
					String:  verifyOpts.dir,
					Example: "~/Projects/example/mygomod",
				},
			},
			FlagSets: []*cliutil.FlagSet{
				{
					Name: "verify",
					FlagDefs: []cliutil.FlagDef{
						{
							Name:    "tools",
							Usage:   "Comma-separated list of tools to run: vet,test,lint (default: all)",
							String:  verifyOpts.tools,
							Example: "vet,test",
						},
						{
							Name:  "fail-fast",
							Usage: "Stop on first tool failure (cancel remaining tools)",
							Bool:  verifyOpts.failFast,
						},
						{
							Name:    "tool-timeout",
							Usage:   "Per-tool timeout in minutes (0 = default 10 min)",
							Default: 0,
							Int:     verifyOpts.timeout,
							Example: "10",
						},
						{
							Name:  "json",
							Usage: "Output results as JSON (for CI)",
							Bool:  verifyOpts.jsonOut,
						},
						{
							Name:     "verbose",
							Shortcut: 'v',
							Usage:    "Show tool output line-by-line during execution",
							Bool:     verifyOpts.verbose,
						},
					},
				},
			},
		}),
	})
}

// Handle executes the verify command
func (c *VerifyCmd) Handle() (err error) {
	var moduleDir dt.DirPath
	var timeout time.Duration
	var lintTimeout time.Duration
	var tools []string
	var result goutils.VerifyResult
	var ctx context.Context
	var repoConfig *gomcfg.RepoConfigV1
	var verifyConfig *gomcfg.VerificationConfigV1
	var testFlags []string
	var lintVersion string
	var modulePath string
	var canaryDir dt.DirPath
	var configDir dt.DirPath
	var cdErr error

	// Resolve canary dir for pre-flight build cache check (non-fatal)
	configDir, cdErr = cfgstore.CLIConfigDir(gomion.ConfigSlug)
	if cdErr == nil {
		canaryDir = dt.DirPathJoin(configDir, "canary")
	}

	moduleDir, err = dt.ParseDirPath(*verifyOpts.dir)
	if err != nil {
		moduleDir = "."
		err = nil //nolint:ineffassign // an unparseable --dir falls back to the current directory
	}

	moduleDir, err = moduleDir.Expand()
	if err != nil {
		goto end
	}

	ctx = c.CmdRunnerArgs.Context

	// Load repo config (nil config is valid - means no config file)
	repoConfig, err = gomcfg.LoadRepoConfigV1(ctx, moduleDir)
	if err != nil {
		goto end
	}

	// Extract verification config (may be nil)
	if repoConfig != nil {
		verifyConfig = repoConfig.Verification
	}

	// Module path for per-module config lookup
	modulePath = string(moduleDir)

	// Determine tools to run (CLI flag > config > default)
	if *verifyOpts.tools != "" {
		tools = strings.Split(*verifyOpts.tools, ",")
		for i, t := range tools {
			tools[i] = strings.TrimSpace(t)
		}
	} else if verifyConfig != nil {
		tools = verifyConfig.GetTools(modulePath, goutils.AllTools())
	}

	// Determine timeout (CLI flag > config > default)
	if *verifyOpts.timeout > 0 {
		timeout = time.Duration(*verifyOpts.timeout) * time.Minute
	} else if verifyConfig != nil && verifyConfig.GetTimeout() > 0 {
		timeout = verifyConfig.GetTimeout()
	} else {
		timeout = goutils.DefaultCLITimeout
	}

	// Get lint-specific timeout from config
	if verifyConfig != nil {
		lintTimeout = verifyConfig.GetLintTimeout(modulePath)
	}

	// Get test flags from config
	if verifyConfig != nil {
		testFlags = verifyConfig.GetTestFlags(modulePath)
	}

	// Get lint version from config
	if verifyConfig != nil && verifyConfig.LintVersion != "" {
		lintVersion = verifyConfig.LintVersion
	}

	result, err = goutils.Verify(goutils.VerifyArgs{
		Modules:     []dt.DirPath{moduleDir},
		Tools:       tools,
		FailFast:    *verifyOpts.failFast,
		Timeout:     timeout,
		LintTimeout: lintTimeout,
		TestFlags:   testFlags,
		LintVersion: lintVersion,
		CanaryDir:   canaryDir,
		Ctx:         ctx,
		OnProgress: func(r goutils.ToolResult) {
			if !*verifyOpts.jsonOut {
				c.printToolProgress(r)
			}
		},
		OnOutputLine: func(toolName string, line string) {
			if *verifyOpts.verbose {
				c.Writer.Printf("[%s] %s\n", toolName, line)
			}
		},
	})
	if err != nil {
		goto end
	}

	if *verifyOpts.jsonOut {
		err = c.outputJSON(result)
	} else {
		c.outputHuman(result)
	}

	// Set error if verification failed (for exit code)
	if !result.AllPassed {
		err = NewErr(goutils.ErrVerification, "module", string(moduleDir))
	}

end:
	return err
}

func (c *VerifyCmd) printToolProgress(r goutils.ToolResult) {
	// Show the command being run
	c.Writer.Printf("$ %s\n", r.Command)

	// Show raw output (stdout/stderr combined)
	if r.Output != "" {
		c.Writer.Printf("%s\n", r.Output)
	}
}

// ANSI color codes
const (
	colorReset       = "\x1b[0m"
	colorBrightRed   = "\x1b[1;31m"
	colorBrightGreen = "\x1b[1;32m"
)

func (c *VerifyCmd) outputHuman(result goutils.VerifyResult) {
	// Tools already printed via OnProgress callback
	// Show a clear summary line at the end

	if result.AllPassed {
		c.Writer.Printf("%sSUCCEEDED%s\n", colorBrightGreen, colorReset)
		return
	}

	// Collect failed tools
	var failed []string
	var skipped []string
	for _, tool := range result.Tools {
		switch tool.Status {
		case goutils.StatusFailed:
			failed = append(failed, tool.Name)
		case goutils.StatusSkipped:
			skipped = append(skipped, tool.Name)
		}
	}

	// Build summary
	summary := "FAILED"
	if len(failed) > 0 {
		summary += ": " + strings.Join(failed, ", ")
	}
	if len(skipped) > 0 {
		summary += " (skipped: " + strings.Join(skipped, ", ") + ")"
	}
	c.Writer.Printf("%s%s%s\n", colorBrightRed, summary, colorReset)
}

// JSONResult is the JSON output format for verification results
type JSONResult struct {
	Module    string           `json:"module"`
	Passed    bool             `json:"passed"`
	Duration  string           `json:"duration"`
	StartedAt string           `json:"started_at"`
	Tools     []JSONToolResult `json:"tools"`
}

// JSONToolResult is the JSON output format for a single tool result
type JSONToolResult struct {
	Name     string `json:"name"`
	Command  string `json:"command"`
	Status   string `json:"status"`
	Duration string `json:"duration"`
	Output   string `json:"output,omitempty"`
	Error    string `json:"error,omitempty"`
}

func (c *VerifyCmd) outputJSON(result goutils.VerifyResult) (err error) {
	var jsonBytes []byte

	jsonResult := JSONResult{
		Module:    string(result.Module),
		Passed:    result.AllPassed,
		Duration:  result.Duration.String(),
		StartedAt: result.StartedAt.Format(time.RFC3339),
		Tools:     make([]JSONToolResult, len(result.Tools)),
	}

	for i, tool := range result.Tools {
		jsonResult.Tools[i] = JSONToolResult{
			Name:     tool.Name,
			Command:  tool.Command,
			Status:   tool.Status.String(),
			Duration: tool.Duration.String(),
			Output:   tool.Output,
		}
		if tool.Error != nil {
			jsonResult.Tools[i].Error = tool.Error.Error()
		}
	}

	jsonBytes, err = json.MarshalIndent(jsonResult, "", "  ")
	if err != nil {
		goto end
	}

	_, _ = fmt.Fprintln(c.Writer.Writer(), string(jsonBytes))

end:
	return err
}
