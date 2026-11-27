package gomcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

var _ cliutil.CommandHandler = (*RepoSetupCmd)(nil)

// RepoSetupCmd runs every repo setup step
type RepoSetupCmd struct {
	*cliutil.CmdBase
	dirs  []string
	check bool
}

func init() {
	cliutil.RegisterCommand(NewRepoSetupCmd, &RepoCmd{})
}

// NewRepoSetupCmd is the repo setup command's cliutil.CommandFunc
func NewRepoSetupCmd() cliutil.Command {
	c := &RepoSetupCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Order:       10,
		Name:        "setup",
		Usage:       "repo setup [--check] [dir...]",
		Description: "Run every repo setup step: raise go directives to Go " + gompkg.GoMinimumVersion + ", then generate CI workflows",
		ArgDefs:     repoDirArgDefs(&c.dirs),
		FlagSets:    repoCheckFlagSets("setup", &c.check),
	})
	return c
}

// Handle runs every setup step on each repo named
func (c *RepoSetupCmd) Handle(args cliutil.HandleArgs) (err error) {
	return runRepoSetup(args, c.dirs, nil, c.check)
}

// repoDirArgDefs declares the variadic dir operand, "." when none is given
func repoDirArgDefs(dirs *[]string) []*cliutil.ArgDef {
	return []*cliutil.ArgDef{
		{
			Name:           "dir",
			Usage:          "Directory inside each repo to set up",
			DefaultStrings: []string{"."},
			Strings:        dirs,
			Example:        "~/Projects/go-pkgs/go-dt",
		},
	}
}

func repoCheckFlagSets(name string, check *bool) []*cliutil.FlagSet {
	return []*cliutil.FlagSet{
		{
			Name: name,
			FlagDefs: []cliutil.FlagDef{
				{
					Name:  "check",
					Usage: "Write nothing; list what would change and exit non-zero if anything would",
					Bool:  check,
				},
			},
		},
	}
}

// runRepoSetup runs steps (nil for all) on each of dirs, collecting the error
// from each dir so one failing repo does not stop the rest
func runRepoSetup(args cliutil.HandleArgs, dirs []string, steps []gompkg.RepoSetupStep, check bool) (err error) {
	var dir dt.DirPath
	var result gompkg.RepoSetupResult
	var errs []error
	var pending bool

	for _, d := range dirs {
		dir, err = dt.DirPath(d).Expand()
		if err == nil {
			result, err = gompkg.RunRepoSetup(args.Context, gompkg.RepoSetupArgs{
				Dir:   dir,
				Steps: steps,
				Check: check,
			})
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		printRepoSetupResult(args.Writer, result, check)
		if result.Refused() || (check && !result.Clean()) {
			pending = true
		}
	}

	err = CombineErrs(errs)
	if err == nil && pending {
		err = NewErr(gompkg.ErrRepoSetup, "reason", "changes are pending")
	}
	return err
}

func printRepoSetupResult(w cliutil.Writer, result gompkg.RepoSetupResult, check bool) {
	var verb = "changed"

	if check {
		verb = "would change"
	}
	if result.Clean() {
		w.Printf("%s: up to date\n", result.Root)
		return
	}
	w.Printf("%s: %d %s\n", result.Root, len(result.Changes), verb)
	for _, ch := range result.Changes {
		w.Printf("  [%s] %s: %s\n", ch.Step, ch.Path, ch.Detail)
	}
}
