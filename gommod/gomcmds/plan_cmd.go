package gomcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

var _ cliutil.CommandHandler = (*PlanCmd)(nil)
var _ cliutil.ConfigApplier = (*PlanCmd)(nil)

// PlanCmd displays the dependency graph for inspection
type PlanCmd struct {
	*cliutil.CmdBase
	dir    string
	config *gompkg.Config
}

func init() {
	cliutil.RegisterCommand(NewPlanCmd)
}

// NewPlanCmd is the plan command's cliutil.CommandFunc
func NewPlanCmd() cliutil.Command {
	c := &PlanCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Name:        "plan",
		Description: "Display module dependency graph",
		ArgDefs: []*cliutil.ArgDef{
			{
				Name:          "dir",
				Usage:         "Directory inside the repo to plan for",
				DefaultString: ".",
				String:        &c.dir,
				Example:       "~/Projects/myrepo",
			},
		},
	})
	return c
}

// ApplyConfig parses the run's config for its scan_dirs
func (c *PlanCmd) ApplyConfig(cfg cliutil.Config) (err error) {
	c.config, err = gompkg.ParseConfig(cfg)
	return err
}

// Handle executes the plan command
func (c *PlanCmd) Handle(args cliutil.HandleArgs) (err error) {
	var result *gompkg.PlanResult

	result, err = gompkg.Plan(args.Context, c.dir, gompkg.PlanArgs{
		Config: c.config,
		Logger: args.Logger,
		Writer: args.Writer,
	})
	if err != nil {
		goto end
	}

	args.Writer.Printf("\nSummary:\n")
	args.Writer.Printf("  Initialized: %d repos\n", result.Initialized)
	args.Writer.Printf("  Skipped:     %d repos\n", result.Skipped)

end:
	return err
}
