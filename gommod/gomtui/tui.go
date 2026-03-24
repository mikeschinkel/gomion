package gomtui

import (
	"context"
	"log/slog"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	// TODO: Uncomment after ultraviolet DisableCaps() PR merges and bubbletea
	// WithoutCaps() PR merges upstream:
	//   - ultraviolet: https://github.com/charmbracelet/ultraviolet (feat/disable-caps)
	//   - bubbletea:   https://github.com/charmbracelet/bubbletea (feat/without-caps)
	// uv "github.com/charmbracelet/ultraviolet"
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/askai"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// TUI represents the GRU TUI staging editor
type TUI struct {
	Writer cliutil.Writer
	Logger *slog.Logger
	Config any // Config interface for gompkg.Config
}

type TUIArgs struct {
	Writer cliutil.Writer
	Logger *slog.Logger
	Config any // Config interface for gompkg.Config
}

// New creates a new TUI instance
func New(args TUIArgs) *TUI {
	return &TUI{
		Writer: args.Writer,
		Logger: args.Logger,
		Config: args.Config,
	}
}

// Run is the entry point for the GRU TUI staging editor
// It takes the CLI args and launches the bubbletea app
// NOTE: This single-module entry point is temporary. Eventually this will be
// called from a multi-module tree view where user selects which module to work on.
func (t *TUI) Run(ctx context.Context, startDir dt.DirPath) (err error) {
	var moduleDir dt.DirPath
	var userRepo *gitutils.Repo
	var exists bool
	var state AppModel
	var program *tea.Program

	startDir, err = startDir.Expand()
	if err != nil {
		err = NewErr(dt.ErrFailedToExpandPath, err)
		goto end
	}
	// Parse starting directory from args (defaults to current directory)
	if startDir == "" {
		// Default to current directory
		startDir, err = dtx.GetWorkingDir()
		if err != nil {
			err = NewErr(dt.ErrCannotDetermineWorkingDirectory, err)
			goto end
		}
	}

	// Ensure starting directory exists
	exists, err = startDir.Exists()
	if err != nil {
		err = NewErr(dt.ErrFileSystem, err)
		goto end
	}
	if !exists {
		err = NewErr(dt.ErrDirNotExist, startDir.ErrKV())
		goto end
	}

	// Auto-detect module directory (find go.mod)
	moduleDir, err = gompkg.AutoDetectModule(startDir)
	if err != nil {
		goto end
	}

	// OpenRepo user repository
	userRepo, err = gitutils.OpenRepo(ctx, moduleDir)
	if err != nil {
		err = NewErr(ErrGit, err)
		goto end
	}

	// Ensure that term.GetSize() is initialized before continuing. This is needed in
	// Goland terminal for debugging, but is not harmful if not technically needed.
	EnsureTermGetSize(os.Stdout.Fd())

	// Instantiate AppModel
	// Default to ModuleScope - will eventually be passed from a module selector UI
	state = NewAppModel(moduleDir, AppModelArgs{
		Context:     ctx,
		UserRepo:    userRepo,
		Writer:      t.Writer,
		Logger:      t.Logger,
		Config:      t.Config,
		CommitScope: gomion.ModuleScope, // Start in module scope
	})

	// Launch BubbleTea program
	// WithoutSignalHandler() disables the default signal handler so Ctrl+C is passed
	// to the application as a key event instead of sending SIGINT. This allows
	// Ctrl+C to be used for copy operations in the text editor.
	{
		opts := []tea.ProgramOption{
			tea.WithoutSignalHandler(),
		}
		// JediTerm (GoLand/IntelliJ) mishandles CBT (Cursor Backward Tab)
		// escape sequences that ultraviolet emits. Override TERM=ansi to
		// disable those sequences while forcing TrueColor so colors are
		// not degraded.
		//
		// TODO: After upstream PRs merge, replace this block with:
		//   opts = append(opts, tea.WithoutCaps(uv.CapCBT))
		// and remove overrideTERM(), the colorprofile import, and the
		// strings import. Uncomment the uv import above.
		if teautils.IsJediTerm() {
			opts = append(opts,
				tea.WithEnvironment(overrideTERM(os.Environ(), "ansi")),
				tea.WithColorProfile(colorprofile.TrueColor),
			)
		}
		// Optional escape-sequence logger for debugging terminal rendering.
		if logPath := os.Getenv("GOMION_TUI_TRACE"); logPath != "" {
			tee, teeErr := NewTeeWriter(os.Stdout, logPath)
			if teeErr != nil {
				err = NewErr(ErrGit, teeErr)
				goto end
			}
			defer dt.CloseOrLog(tee)
			opts = append(opts, tea.WithOutput(tee))
		}
		program = tea.NewProgram(state, opts...)
	}
	_, err = program.Run()
	if err != nil {
		err = NewErr(ErrGit, err)
		goto end
	}

end:
	if err != nil {
		err = WithErr(err, startDir.ErrKV())
	}
	return err
}

// loadOrGenerateTakes loads cached takes or generates new ones via AI
func (t *TUI) loadOrGenerateTakes(
		ctx context.Context,
		userRepo *gitutils.Repo,
		cachedRepo *gitutils.CachedWorktree,
) (err error) {
	var changedFiles []dt.RelFilepath
	var diff string
	var cacheKey string
	var takes *gompkg.PlanTakes
	var defaultTake *gompkg.PlanTakes

	// Get changed files from git status
	changedFiles, err = t.getChangedFiles(ctx, userRepo)
	if err != nil {
		goto end
	}

	// If no changes, nothing to do
	if len(changedFiles) == 0 {
		t.Writer.Printf("No changes to stage\n")
		goto end
	}

	// Get git diff output
	diff, err = t.getGitDiff(ctx, userRepo)
	if err != nil {
		goto end
	}

	// Compute cache key based on files and diff
	cacheKey = gompkg.ComputeAnalysisCacheKey(changedFiles, diff)

	// Try to load from cache
	takes, err = gompkg.LoadPlanTakes(cacheKey)
	if err == nil {
		t.Writer.Printf("Loaded cached takes for %d files\n", len(changedFiles))
		goto end
	}

	// Cache miss - generate via AI or use default
	t.Writer.Printf("Generating takes for %d changed files...\n", len(changedFiles))

	// Try AI generation (may fail if no AI agent configured)
	takes, err = t.generateTakesViaAI(ctx, changedFiles, diff)
	if err != nil {
		// AI generation failed - use default take
		t.Writer.Printf("AI generation failed, using default take: %v\n", err)
		defaultTake = gompkg.CreateDefaultTake(changedFiles)
		takes = defaultTake
		err = nil // Clear error, default is fine
	}

	// Set cache key and save to cache
	takes.CacheKey = cacheKey
	err = gompkg.SavePlanTakes(cacheKey, takes)
	if err != nil {
		// Non-fatal - just log warning
		t.Writer.Printf("Warning: Failed to cache takes: %v\n", err)
		err = nil
	}

end:
	return err
}

// getChangedFiles returns list of changed files in working directory
func (t *TUI) getChangedFiles(ctx context.Context, repo *gitutils.Repo) (files []dt.RelFilepath, err error) {
	files, err = repo.GetChangedFiles(ctx)
	if err != nil {
		err = NewErr(ErrGit, err, "operation", "GetChangedFiles")
	}
	return files, err
}

// getGitDiff returns full git diff output for changed files
func (t *TUI) getGitDiff(ctx context.Context, repo *gitutils.Repo) (diff string, err error) {
	diff, err = repo.GetWorkingDiff(ctx)
	if err != nil {
		err = NewErr(ErrGit, err, "operation", "GetWorkingDiff")
	}
	return diff, err
}

// generateTakesViaAI calls AI to generate takes using Claude CLI
func (t *TUI) generateTakesViaAI(
		ctx context.Context,
		files []dt.RelFilepath,
		diff string,
) (takes *gompkg.PlanTakes, err error) {
	var agent *askai.Agent

	// Create agent with default Claude CLI provider
	// NewAgent defaults to ClaudeCLIProvider with "claude" executable
	agent = askai.NewAgent(askai.AgentArgs{
		TimeoutSeconds: 120, // 2 minute timeout for AI generation
	})

	// Generate takes via AI
	takes, err = gompkg.GeneratePlanTakes(ctx, agent, files, diff)
	if err != nil {
		err = NewErr(ErrGit, err, "operation", "GeneratePlanTakes")
	}

	return takes, err
}

// overrideTERM returns a copy of environ with TERM set to the given value,
// replacing any existing TERM entry.
// TODO: Remove after upstream PRs merge — see TODO in Run().
func overrideTERM(environ []string, term string) []string {
	result := make([]string, 0, len(environ))
	for _, e := range environ {
		if !strings.HasPrefix(e, "TERM=") {
			result = append(result, e)
		}
	}
	return append(result, "TERM="+term)
}
