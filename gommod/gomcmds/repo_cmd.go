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
	cliutil.RegisterCommand(NewRepoCmd)
}

// NewRepoCmd is the repo command's cliutil.CommandFunc
func NewRepoCmd() cliutil.Command {
	return &RepoCmd{
		CmdBase: cliutil.NewCmdBase(cliutil.CmdArgs{
			Order:       60,
			Name:        "repo",
			Usage:       "repo <command> [flags] [dir...]",
			Description: "Keep a repo's own files (CI workflows, go directives) consistent",
		}),
	}
}

// Handle shows the repo command's help, listing its subcommands
func (c *RepoCmd) Handle(args cliutil.HandleArgs) (err error) {
	return cliutil.ShowCmdHelp(args.CommandPath, args.UsageArgs())
}
