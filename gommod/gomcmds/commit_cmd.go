package gomcmds

import (
	"errors"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

var _ cliutil.CommandHandler = (*CommitCmd)(nil)

var commitOpts = &struct {
	dir *string
}{
	dir: new(string),
}

// CommitCmd handles launching the GRU TUI staging editor
type CommitCmd struct {
	*cliutil.CmdBase
}

func init() {
	var err error

	err = cliutil.RegisterCommand(&CommitCmd{
		CmdBase: cliutil.NewCmdBase(cliutil.CmdArgs{
			Order:       99,
			Name:        "commit",
			Usage:       "commit [directory]",
			Description: "Launch TUI for interactive commit workflow",
			ArgDefs: []*cliutil.ArgDef{
				{
					Name:    "dir",
					Usage:   "Go Module directory ",
					Default: ".",
					String:  commitOpts.dir,
					Example: "~/Projects/example/mygomod",
				},
			},
		}),
	})
	if err != nil {
		panic(err)
	}
}

// Handle executes the commit command
func (c *CommitCmd) Handle() (err error) {
	var tui *gomtui.TUI

	// Create TUI instance with writer, logger, and config
	tui = gomtui.New(gomtui.TUIArgs{
		Writer: c.Writer,
		Logger: c.Logger,
		Config: c.Config,
	})

	var modDir dt.DirPath
	modDir, err = dt.ParseDirPath(*commitOpts.dir)
	if errors.Is(err, dt.ErrEmpty) {
		err = nil
		modDir = "." // TODO: We need to fix defaults in cliutils.ArgDefs
	}
	if err != nil {
		goto end
	}
	// Run TUI with remaining args
	err = tui.Run(c.CmdRunnerArgs.Context, modDir)
end:
	return err
}
