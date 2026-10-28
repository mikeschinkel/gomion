package gomcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

var _ cliutil.CommandHandler = (*RepoWorkflowsCmd)(nil)

var repoWorkflowsOpts = &struct {
	dir   *string
	check *bool
}{
	dir:   new(string),
	check: new(bool),
}

// RepoWorkflowsCmd runs only the workflows setup step
type RepoWorkflowsCmd struct {
	*cliutil.CmdBase
}

func init() {
	var err error

	err = cliutil.RegisterCommand(&RepoWorkflowsCmd{
		CmdBase: cliutil.NewCmdBase(cliutil.CmdArgs{
			Order:       20,
			Name:        "workflows",
			Usage:       "workflows [--check] [dir...]",
			Description: "Generate .github/workflows/test.yml and release.yml from the repo's go.mod files",
			ArgDefs:     repoDirArgDefs(repoWorkflowsOpts.dir),
			FlagSets:    repoCheckFlagSets("workflows", repoWorkflowsOpts.check),
		}),
	}, &RepoCmd{})
	if err != nil {
		panic(err)
	}
}

// Handle runs the workflows step on each repo named
func (c *RepoWorkflowsCmd) Handle() (err error) {
	return runRepoSetup(c.CmdBase, []gompkg.RepoSetupStep{&gompkg.WorkflowsStep{}}, *repoWorkflowsOpts.check)
}
