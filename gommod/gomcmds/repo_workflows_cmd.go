package gomcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

var _ cliutil.CommandHandler = (*RepoWorkflowsCmd)(nil)

// RepoWorkflowsCmd runs only the workflows setup step
type RepoWorkflowsCmd struct {
	*cliutil.CmdBase
	dirs  []string
	check bool
}

func init() {
	cliutil.RegisterCommand(NewRepoWorkflowsCmd, &RepoCmd{})
}

// NewRepoWorkflowsCmd is the repo workflows command's cliutil.CommandFunc
func NewRepoWorkflowsCmd() cliutil.Command {
	c := &RepoWorkflowsCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Order:       20,
		Name:        "workflows",
		Usage:       "repo workflows [--check] [dir...]",
		Description: "Generate .github/workflows/test.yml and release.yml from the repo's go.mod files",
		ArgDefs:     repoDirArgDefs(&c.dirs),
		FlagSets:    repoCheckFlagSets("workflows", &c.check),
	})
	return c
}

// Handle runs the workflows step on each repo named
func (c *RepoWorkflowsCmd) Handle(args cliutil.HandleArgs) (err error) {
	return runRepoSetup(args, c.dirs, []gompkg.RepoSetupStep{&gompkg.WorkflowsStep{}}, c.check)
}
