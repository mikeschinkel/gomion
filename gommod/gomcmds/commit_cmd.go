package gomcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

var _ cliutil.CommandHandler = (*CommitCmd)(nil)
var _ cliutil.ConfigApplier = (*CommitCmd)(nil)

// CommitCmd handles launching the GRU TUI staging editor
type CommitCmd struct {
	*cliutil.CmdBase
	dir    string
	config *gompkg.Config
}

func init() {
	cliutil.RegisterCommand(NewCommitCmd)
}

// NewCommitCmd is the commit command's cliutil.CommandFunc
func NewCommitCmd() cliutil.Command {
	c := &CommitCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Order:       99,
		Name:        "commit",
		Usage:       "commit [directory]",
		Description: "Launch TUI for interactive commit workflow",
		ArgDefs: []*cliutil.ArgDef{
			{
				Name:          "dir",
				Usage:         "Go Module directory",
				DefaultString: ".",
				String:        &c.dir,
				Example:       "~/Projects/example/mygomod",
			},
		},
	})
	return c
}

// ApplyConfig parses the run's config for the TUI
func (c *CommitCmd) ApplyConfig(cfg cliutil.Config) (err error) {
	c.config, err = gompkg.ParseConfig(cfg)
	return err
}

// Handle executes the commit command
func (c *CommitCmd) Handle(args cliutil.HandleArgs) (err error) {
	var tui *gomtui.TUI
	var modDir dt.DirPath

	modDir, err = dt.ParseDirPath(c.dir)
	if err != nil {
		goto end
	}

	tui = gomtui.New(gomtui.TUIArgs{
		Writer: args.Writer,
		Logger: args.Logger,
		Config: c.config,
	})
	err = tui.Run(args.Context, modDir)
end:
	return err
}
