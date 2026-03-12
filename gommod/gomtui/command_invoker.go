package gomtui

import (
	"context"
	"fmt"
	"image/color"
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-cfgstore"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// CommandInvoker provides command factory methods with access to logger
type CommandInvoker struct {
	Logger  *slog.Logger
	Context context.Context
}

func NewCommandInvoker(context context.Context, logger *slog.Logger) *CommandInvoker {
	return &CommandInvoker{Logger: logger, Context: context}
}

// ============================================================================
// Alert Messages
// ============================================================================

type onErrorMsg struct {
	msg      string
	internal bool
	err      error
}

type onInfoMsg struct {
	msg string
}

func (ci *CommandInvoker) onErrorCmd(msg string, err error) tea.Cmd {
	ci.Logger.Error("ERROR:", "reason", msg, "error", err)
	return func() tea.Msg {
		return onErrorMsg{
			msg: msg,
			err: err,
		}
	}
}

func (ci *CommandInvoker) onInternalErrorCmd(msg string, err error) tea.Cmd {
	ci.Logger.Error("ERROR:", "reason", msg, "internal", true, "error", err)
	return func() tea.Msg {
		return onErrorMsg{
			msg:      fmt.Sprintf("%s (internal error)", msg),
			internal: true,
			err:      err,
		}
	}
}

// ============================================================================
// File Intent Messages
// ============================================================================

// changeIntentMsg is emitted when a file intent changes
type changeIntentMsg struct {
	Node   *FileIntentNode // Optional: if set, cascade to all descendants (directory)
	Path   dt.RelFilepath  // Single path (used when Node is nil, for files)
	Intent gomion.FileIntent
}

func (ci *CommandInvoker) requestIntentChangeCmd(item any, fd gomion.FileIntent) tea.Cmd {
	return func() tea.Msg {
		msg := changeIntentMsg{
			Intent: fd,
		}
		switch t := item.(type) {
		case *FileIntentNode:
			msg.Node = t
		case dt.RelFilepath:
			msg.Path = t
		}
		return msg
	}
}

// ============================================================================
// Commit Plan Messages
// ============================================================================

type loadCommitPlanMsg struct{}

func (ci *CommandInvoker) requestCommitPlanCmd() tea.Cmd {
	return func() tea.Msg {
		return loadCommitPlanMsg{}
	}
}

type commitPlanLoadedMsg struct {
	plan *gompkg.CommitPlan
}

func (ci *CommandInvoker) loadCommitPlanCmd(repoRoot dt.DirPath, args gomcfg.CommitPlanV1Args) tea.Cmd {
	return func() (msg tea.Msg) {
		var cfgPlan gomcfg.CommitPlanV1
		var plan *gompkg.CommitPlan
		var err error

		cfgPlan, err = gomcfg.LoadCommitPlanV1(ci.Context, string(repoRoot), args)
		if err != nil {
			ci.Logger.Error("Loading commit plan failed", "repoRoot", repoRoot, "error", err)
			msg = onErrorMsg{
				msg: fmt.Sprintf("Loading commit plan from %s", repoRoot),
				err: err,
			}
			goto end
		}

		plan, err = gompkg.ParseCommitPlan(cfgPlan)
		if err != nil {
			ci.Logger.Error("Parsing commit plan failed", "repoRoot", repoRoot, "error", err)
			msg = onErrorMsg{
				msg: fmt.Sprintf("Parsing commit plan from %s", repoRoot),
				err: err,
			}
			goto end
		}

		msg = commitPlanLoadedMsg{
			plan: plan,
		}

	end:
		return msg
	}
}

type setCommitPlanMsg struct {
	plan *gompkg.CommitPlan
}

func (ci *CommandInvoker) requestCommitPlanSetCmd(plan *gompkg.CommitPlan) tea.Cmd {
	return func() tea.Msg {
		return setCommitPlanMsg{
			plan: plan,
		}
	}
}

type saveCommitPlanMsg struct {
	modRelPath dt.RelDirPath
	repoRoot   dt.DirPath // The repo root to save to (identifies which plan)
	sequence   int
	showAlert  bool
}

// requestDebouncedSaveMsg is sent by viewers when auto-save is needed.
// AppModel handles debouncing centrally to avoid duplicate saves.
type requestDebouncedSaveMsg struct {
	repoRoot   dt.DirPath
	modRelPath dt.RelDirPath
}

// debouncedSaveMsg is sent after debounce period expires.
// Only processes if sequence matches current saveSeq (not superseded).
type debouncedSaveMsg struct {
	repoRoot   dt.DirPath
	modRelPath dt.RelDirPath
	sequence   int
}

// ============================================================================
// Commit Scope Messages
// ============================================================================

type toggleCommitScopeMsg struct{}

func (ci *CommandInvoker) toggleCommitScopeCmd() tea.Cmd {
	return func() tea.Msg {
		return toggleCommitScopeMsg{}
	}
}

// ============================================================================
// UI Request Messages
// ============================================================================

type requestFileIntentUIMsg struct{}

func (ci *CommandInvoker) requestFileIntentUICmd() tea.Cmd {
	return func() tea.Msg {
		return requestFileIntentUIMsg{}
	}
}

// ============================================================================
// Layout Messages
// ============================================================================

type resizeLayoutMsg struct{}

func (ci *CommandInvoker) resizeLayoutCmd() tea.Cmd {
	return func() tea.Msg {
		return resizeLayoutMsg{}
	}
}

type createLayoutMsg struct{}

func (ci *CommandInvoker) requestLayoutCmd() tea.Cmd {
	return func() tea.Msg {
		time.Sleep(100 * time.Millisecond)
		return createLayoutMsg{}
	}
}

type refreshIntentLayoutMsg struct{}

func (ci *CommandInvoker) refreshIntentLayoutCmd() tea.Cmd {
	return func() tea.Msg {
		return refreshIntentLayoutMsg{}
	}
}

// ============================================================================
// Tree Messages
// ============================================================================

type refreshTreeMsg struct{}

func (ci *CommandInvoker) refreshTreeCmd() tea.Cmd {
	return func() tea.Msg {
		return refreshTreeMsg{}
	}
}

// ============================================================================
// Table Messages
// ============================================================================

type refreshTableMsg struct{}

func (ci *CommandInvoker) refreshTableCmd() tea.Cmd {
	return func() tea.Msg {
		return refreshTableMsg{}
	}
}

type reloadTableMsg struct {
	relDirPath dt.RelDirPath
	childFiles []*teatree.File // Files with metadata loaded
}

func (ci *CommandInvoker) requestReloadTableCmd(dirPath dt.RelDirPath, childFiles []*teatree.File) tea.Cmd {
	return func() tea.Msg {
		return reloadTableMsg{
			relDirPath: dirPath,
			childFiles: childFiles,
		}
	}
}

// ============================================================================
// Bootstrap Messages
// ============================================================================

type bootstrapMsg struct {
	logger *slog.Logger
}

func (ci *CommandInvoker) requestBootstrapCmd(lgr *slog.Logger) tea.Cmd {
	return func() tea.Msg {
		return bootstrapMsg{logger: lgr}
	}
}

// ============================================================================
// Screen Dimensions Messages
// ============================================================================

type screenDimensionsMsg struct {
	Height int
	Width  int
}

func (ci *CommandInvoker) requestScreenDimensionsCmd(w, h int) tea.Cmd {
	return func() tea.Msg {
		return screenDimensionsMsg{
			Width:  w,
			Height: h,
		}
	}
}

// ============================================================================
// View Creation Messages
// ============================================================================

type createViewMsg struct{}

func (ci *CommandInvoker) requestCreateViewCmd() tea.Cmd {
	return func() tea.Msg {
		return createViewMsg{}
	}
}

// ============================================================================
// File Content Messages
// ============================================================================

type loadFileContentMsg struct {
	path dt.RelFilepath // File path to load
}

func (ci *CommandInvoker) requestFileContentCmd(path dt.RelFilepath) tea.Cmd {
	return func() tea.Msg {
		return loadFileContentMsg{path: path}
	}
}

type fileContentLoadedMsg struct {
	path    dt.RelFilepath
	content string
	yOffset int
}

func (ci *CommandInvoker) loadFileContentCmd(repoRoot dt.DirPath, path dt.RelFilepath, warningColor color.Color) tea.Cmd {
	return func() tea.Msg {
		content, yOffset, err := loadFileContent(repoRoot, path, warningColor)
		if err != nil {
			ci.Logger.Error("Loading file content failed", "path", path, "error", err)
			return onErrorMsg{
				msg: fmt.Sprintf("Loading content from %s", path),
				err: err,
			}
		}
		return fileContentLoadedMsg{
			path:    path,
			content: content,
			yOffset: yOffset,
		}
	}
}

// ============================================================================
// Directory Messages
// ============================================================================

type loadDirectoryViewMsg struct {
	relDirPath dt.RelDirPath
	childFiles []*teatree.File
}

func (ci *CommandInvoker) requestDirectoryViewCmd(dirPath dt.RelDirPath, childFiles []*teatree.File) tea.Cmd {
	return func() tea.Msg {
		return loadDirectoryViewMsg{
			relDirPath: dirPath,
			childFiles: childFiles,
		}
	}
}

// ============================================================================
// Background Loading Messages (Sequential, Event-Driven)
// ============================================================================

type loadFileMetaMsg struct {
	file           *teatree.File
	remainingFiles []*teatree.File // Queue of files still to load
}

func (ci *CommandInvoker) requestFileMetaLoadCmd(file *teatree.File, remaining []*teatree.File) tea.Cmd {
	return func() tea.Msg {
		return loadFileMetaMsg{
			file:           file,
			remainingFiles: remaining,
		}
	}
}

type loadNextFileContentMsg struct {
	path           dt.RelFilepath
	remainingPaths []dt.RelFilepath // Queue of files still to load
}

func (ci *CommandInvoker) requestNextFileContentCmd(path dt.RelFilepath, remaining []dt.RelFilepath) tea.Cmd {
	return func() tea.Msg {
		return loadNextFileContentMsg{
			path:           path,
			remainingPaths: remaining,
		}
	}
}

// ============================================================================
// Alert Messages
// ============================================================================

type alertMsg struct {
	msg string
}

func (ci *CommandInvoker) alertCmd(msg string) tea.Cmd {
	return func() tea.Msg {
		return alertMsg{
			msg: msg,
		}
	}
}

// ============================================================================
// Verification Messages
// ============================================================================

func (ci *CommandInvoker) requestVerifyCmd(moduleInfo *goutils.ModuleInfo) tea.Cmd {
	return func() tea.Msg {
		return verifyStartMsg{
			moduleInfo: moduleInfo,
		}
	}
}

// startVerifyCmd launches verification in a goroutine and returns a channel for streaming messages
func (ci *CommandInvoker) startVerifyCmd(ctx context.Context, moduleInfo *goutils.ModuleInfo, repoConfig *gomcfg.RepoConfigV1) tea.Cmd {
	return func() tea.Msg {
		var verifyConfig *gomcfg.VerificationConfigV1
		var tools []string
		var timeout time.Duration
		var lintTimeout time.Duration
		var testFlags []string
		var lintVersion string
		var modPathStr string
		var canaryDir dt.DirPath

		outputCh := make(chan tea.Msg, 256)

		// Resolve canary dir for pre-flight build cache check
		configDir, cdErr := cfgstore.CLIConfigDir(gomion.ConfigSlug)
		if cdErr == nil {
			canaryDir = dt.DirPathJoin(configDir, "canary")
		}

		modPathStr = string(moduleInfo.RelPath)

		// Extract verification config
		if repoConfig != nil {
			verifyConfig = repoConfig.Verification
		}

		// Get tools from config or use defaults
		if verifyConfig != nil {
			tools = verifyConfig.GetTools(modPathStr, goutils.AllTools())
		}

		// Get timeout from config or use default (TUI uses long timeout)
		if verifyConfig != nil && verifyConfig.GetTimeout() > 0 {
			timeout = verifyConfig.GetTimeout()
		} else {
			timeout = goutils.DefaultTUITimeout
		}

		// Get lint-specific timeout
		if verifyConfig != nil {
			lintTimeout = verifyConfig.GetLintTimeout(modPathStr)
		}

		// Get test flags
		if verifyConfig != nil {
			testFlags = verifyConfig.GetTestFlags(modPathStr)
		}

		// Get lint version
		if verifyConfig != nil && verifyConfig.LintVersion != "" {
			lintVersion = verifyConfig.LintVersion
		}

		go func() {
			defer close(outputCh)

			result, err := goutils.Verify(goutils.VerifyArgs{
				Modules:     []dt.DirPath{moduleInfo.Dir},
				Tools:       tools,
				Timeout:     timeout,
				LintTimeout: lintTimeout,
				TestFlags:   testFlags,
				LintVersion: lintVersion,
				CanaryDir:   canaryDir,
				Ctx:         ctx,
				OnOutputLine: func(toolName string, line string) {
					outputCh <- verifyOutputLineMsg{
						toolName: toolName,
						line:     line,
					}
				},
				OnProgress: func(tr goutils.ToolResult) {
					outputCh <- verifyToolDoneMsg{
						toolResult: tr,
					}
				},
			})

			if err != nil {
				ci.Logger.Error("Verification failed", "module", moduleInfo.Name, "error", err)
				outputCh <- verifyErrorMsg{
					moduleInfo: moduleInfo,
					err:        err,
				}
				return
			}

			outputCh <- verifyCompleteMsg{
				moduleInfo: moduleInfo,
				result:     &result,
			}
		}()

		return verifyChannelMsg{ch: outputCh}
	}
}

// listenVerifyCmd reads the next message from the verification channel
func (ci *CommandInvoker) listenVerifyCmd(ch <-chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return nil // channel closed
		}
		return msg
	}
}
