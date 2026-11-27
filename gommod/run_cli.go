package gommod

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/mikeschinkel/go-cfgstore"
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-logutil"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gomion"

	_ "github.com/mikeschinkel/gomion/gommod/gomcmds"
)

// RunCLI runs the gomion command line in os.Args and exits with the code
// cliutil.ExitCode maps its error to, or ExitLoggerSetupError when the log
// file cannot be opened.
func RunCLI() {
	var err error
	var logger *slog.Logger
	var runner *cliutil.CmdRunner

	logger, err = setupLogger()
	if err != nil {
		cliutil.Stderrf("Failed to set up logging: %v\n", err)
		os.Exit(cliutil.ExitLoggerSetupError)
	}

	runner = cliutil.NewCmdRunner(cliutil.CmdRunnerArgs{
		AppInfo: AppInfo(),
		Logger:  logger,
		Config:  cfgstore.CLIConfigFunc[gomcfg.RootConfigV1](cfgstore.CLIConfigArgs{}),
		Options: gomion.NewOptions,
	})

	err = runner.Run(os.Args[1:])
	switch {
	case err == nil:
	case errors.Is(err, context.Canceled):
		cliutil.Stderrf("Operation cancelled by user\n")
	case errors.Is(err, cliutil.ErrOmitUserNotify):
	default:
		cliutil.Stderrf("Error: %v\n", err)
		logger.Error("Run failed", "error", err)
	}
	os.Exit(cliutil.ExitCode(err))
}

// setupLogger opens gomion's log file and hands the logger to the packages
// that log outside a run's HandleArgs.
func setupLogger() (logger *slog.Logger, err error) {
	var wl cliutil.WriterLogger

	err = cliutil.Initialize()
	if err != nil {
		goto end
	}

	// The Writer this builds goes unused; each run builds its own from the
	// parsed --quiet and --verbosity.
	wl, err = cfgstore.CreateWriterLogger(&cfgstore.WriterLoggerArgs{
		Verbosity:   cliutil.LowVerbosity,
		ConfigSlug:  gomion.ConfigSlug,
		LogFile:     gomion.LogFile,
		TruncateLog: true, // TODO Make this a command line switch and/or config option
	})
	if err != nil {
		goto end
	}
	logger = wl.Logger

	gomion.SetLogger(logger)
	cfgstore.SetLogger(logger)
	err = logutil.CallInitializerFuncs(logutil.InitializerArgs{
		AppInfo: AppInfo(),
		Logger:  logger,
	})

end:
	return logger, err
}
