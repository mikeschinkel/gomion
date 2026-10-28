package gomcmds

import (
	"github.com/mikeschinkel/go-cliutil"
)

var _ cliutil.CommandHandler = (*RepoCmd)(nil)

// RepoCmd groups the commands that keep a repo's own files consistent
type RepoCmd struct {
	*cliutil.CmdBase
}

func init() {
	var err error

	err = cliutil.RegisterCommand(&RepoCmd{
		CmdBase: cliutil.NewCmdBase(cliutil.CmdArgs{
			Order:       60,
			Name:        "repo",
			Usage:       "repo <command> [flags] [dir...]",
			Description: "Keep a repo's own files (CI workflows, go directives) consistent",
		}),
	})
	if err != nil {
		panic(err)
	}
}

// Handle shows the repo command's help, listing its subcommands
func (c *RepoCmd) Handle() (err error) {
	return cliutil.ShowCmdHelp([]string{"repo"}, cliutil.UsageArgs{
		AppInfo: c.AppInfo,
		Writer:  c.Writer,
	})
}
