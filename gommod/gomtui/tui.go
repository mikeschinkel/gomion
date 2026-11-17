package gomtui

import (
	"context"
	"log/slog"
	"os"

	tea "charm.land/bubbletea/v2"
	//uv "github.com/charmbracelet/ultraviolet"
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"

	//"github.com/mikeschinkel/go-tealeaves/teautils"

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
	var recorder *RecordingModel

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
		// JediTerm (GoLand/IntelliJ) mishandles certain escape sequences
		// that ultraviolet emits (e.g. CBT). Disable those capabilities
		// when running inside JediTerm.
		//if teautils.IsJediTerm() {
		//	opts = append(opts, tea.WithoutCaps(uv.CapCBT))
		//}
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
		// Optional frame recorder for capturing View() outputs.
		if recordPath := os.Getenv("GOMION_TUI_RECORD"); recordPath != "" {
			recorder = NewRecordingModel(state, recordPath)
			program = tea.NewProgram(recorder, opts...)
		} else {
			program = tea.NewProgram(state, opts...)
		}
	}
	_, err = program.Run()
	if recorder != nil {
		if closeErr := recorder.Close(); closeErr != nil {
			cliutil.Stderrf("recording: %v\n", closeErr)
		}
	}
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
