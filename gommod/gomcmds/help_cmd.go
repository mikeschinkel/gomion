package gomcmds

import (
	"github.com/mikeschinkel/go-cliutil"
)

var _ cliutil.CommandHandler = (*HelpCmd)(nil)

// HelpCmd handles showing help information
type HelpCmd struct {
	*cliutil.CmdBase
	topic []string
}

func init() {
	cliutil.RegisterCommand(NewHelpCmd)
}

// NewHelpCmd is the help command's cliutil.CommandFunc
func NewHelpCmd() cliutil.Command {
	c := &HelpCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Order:       99,
		Name:        "help",
		Usage:       "help [command]",
		Description: "Show help information",
		ArgDefs: []*cliutil.ArgDef{
			{
				Name:    "command",
				Usage:   "Command to explain",
				Strings: &c.topic,
				Example: "repo setup",
			},
		},
	})
	return c
}

// Handle shows the main help, or the help for the command named in topic
func (c *HelpCmd) Handle(args cliutil.HandleArgs) (err error) {
	if len(c.topic) == 0 || (len(c.topic) == 1 && c.topic[0] == "help") {
		err = cliutil.ShowMainHelp(args.UsageArgs())
		goto end
	}
	err = cliutil.ShowCmdHelp(c.topic, args.UsageArgs())
end:
	return err
}
