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

// VerifyCmd handles running verification tools (vet, test, lint)
type VerifyCmd struct {
	*cliutil.CmdBase
	dir      string
	tools    []string
	failFast bool
	timeout  int
	jsonOut  bool
	stream   bool
}

func init() {
	cliutil.RegisterCommand(NewVerifyCmd)
}

// NewVerifyCmd is the verify command's cliutil.CommandFunc
func NewVerifyCmd() cliutil.Command {
	c := &VerifyCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Order:       50,
		Name:        "verify",
		Usage:       "verify [flags] [directory]",
		Description: "Run verification tools (go vet, go test, golangci-lint) on a Go module",
		ArgDefs: []*cliutil.ArgDef{
			{
				Name:          "dir",
				Usage:         "Go Module directory",
				DefaultString: ".",
				String:        &c.dir,
				Example:       "~/Projects/example/mygomod",
			},
		},
		FlagSets: []*cliutil.FlagSet{
			{
				Name: "verify",
				FlagDefs: []cliutil.FlagDef{
					{
						Name:    "tools",
						Usage:   "Tools to run, comma-separated or repeated: tidy,vet,test,lint,gopls (default: all)",
						Strings: &c.tools,
						Split:   true,
						Example: "vet,test",
					},
					{
						Name:  "fail-fast",
						Usage: "Stop on first tool failure (cancel remaining tools)",
						Bool:  &c.failFast,
					},
					{
						Name:    "tool-timeout",
						Usage:   "Per-tool timeout in minutes (0 = repo config, else 10 min)",
						Int:     &c.timeout,
						Example: "10",
					},
					{
						Name:  "json",
						Usage: "Output results as JSON (for CI)",
						Bool:  &c.jsonOut,
					},
					{
						Name:  "stream",
						Usage: "Print each tool's output line by line as it runs",
						Bool:  &c.stream,
					},
				},
			},
		},
	})
	return c
}

// Handle executes the verify command
func (c *VerifyCmd) Handle(args cliutil.HandleArgs) (err error) {
	var moduleDir dt.DirPath
	var lintTimeout time.Duration
	var settings goutils.VerifySettings
	var settingsArgs goutils.VerifySettingsArgs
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
	var onProgress func(goutils.ToolResult)
	var onOutputLine func(string, string)

	// Resolve canary dir for pre-flight build cache check (non-fatal)
	configDir, cdErr = cfgstore.CLIConfigDir(gomion.ConfigSlug)
	if cdErr == nil {
		canaryDir = dt.DirPathJoin(configDir, "canary")
	}

	moduleDir, err = dt.DirPath(c.dir).Expand()
	if err != nil {
		goto end
	}

	ctx = args.Context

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

	settingsArgs = goutils.VerifySettingsArgs{
		FlagTools:   c.tools,
		FlagTimeout: time.Duration(c.timeout) * time.Minute,
	}
	if verifyConfig != nil {
		settingsArgs.ConfigTools = verifyConfig.GetTools(modulePath, goutils.AllTools())
		settingsArgs.ConfigTimeout = verifyConfig.GetTimeout()
		lintTimeout = verifyConfig.GetLintTimeout(modulePath)
		testFlags = verifyConfig.GetTestFlags(modulePath)
		lintVersion = verifyConfig.LintVersion
	}
	settings = goutils.ChooseVerifySettings(settingsArgs)

	onProgress, onOutputLine = verifyCallbacks(args.Writer, c.jsonOut, c.stream)
	result, err = goutils.Verify(goutils.VerifyArgs{
		Modules:      []dt.DirPath{moduleDir},
		Tools:        settings.Tools,
		FailFast:     c.failFast,
		Timeout:      settings.Timeout,
		LintTimeout:  lintTimeout,
		TestFlags:    testFlags,
		LintVersion:  lintVersion,
		CanaryDir:    canaryDir,
		Ctx:          ctx,
		OnProgress:   onProgress,
		OnOutputLine: onOutputLine,
	})
	if err != nil {
		goto end
	}

	if c.jsonOut {
		err = outputJSON(args.Writer, result)
	} else {
		outputHuman(args.Writer, result)
	}

	// Set error if verification failed (for exit code)
	if !result.AllPassed {
		err = NewErr(goutils.ErrVerification, "module", string(moduleDir))
	}

end:
	return err
}

// verifyCallbacks returns verify's progress and per-line callbacks. With
// stream, each output line prints as the tool writes it, so the after-tool
// report shows only the command; without it, the report shows the output.
// JSON output prints neither.
func verifyCallbacks(w cliutil.Writer, jsonOut, stream bool) (onProgress func(goutils.ToolResult), onOutputLine func(string, string)) {
	onProgress = func(r goutils.ToolResult) {
		if jsonOut {
			return
		}
		w.Printf("$ %s\n", r.Command)
		if !stream && r.Output != "" {
			w.Printf("%s\n", r.Output)
		}
	}
	onOutputLine = func(toolName string, line string) {
		if stream {
			w.Printf("[%s] %s\n", toolName, line)
		}
	}
	return onProgress, onOutputLine
}

// ANSI color codes
const (
	colorReset       = "\x1b[0m"
	colorBrightRed   = "\x1b[1;31m"
	colorBrightGreen = "\x1b[1;32m"
)

func outputHuman(w cliutil.Writer, result goutils.VerifyResult) {
	// Tools already printed via OnProgress callback
	// Show a clear summary line at the end

	if result.AllPassed {
		w.Printf("%sSUCCEEDED%s\n", colorBrightGreen, colorReset)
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
	w.Printf("%s%s%s\n", colorBrightRed, summary, colorReset)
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

func outputJSON(w cliutil.Writer, result goutils.VerifyResult) (err error) {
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

	_, _ = fmt.Fprintln(w.Writer(), string(jsonBytes))

end:
	return err
}
