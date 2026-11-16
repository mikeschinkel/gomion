package gomcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

var _ cliutil.CommandHandler = (*RepoSetupCmd)(nil)

var repoSetupOpts = &struct {
	dir   *string
	check *bool
}{
	dir:   new(string),
	check: new(bool),
}

// RepoSetupCmd runs every repo setup step
type RepoSetupCmd struct {
	*cliutil.CmdBase
}

func init() {
	cliutil.RegisterCommand(&RepoSetupCmd{
		CmdBase: cliutil.NewCmdBase(cliutil.CmdArgs{
			Order:       10,
			Name:        "setup",
			Usage:       "setup [--check] [dir...]",
			Description: "Run every repo setup step: raise go directives to Go " + gompkg.GoMinimumVersion + ", then generate CI workflows",
			ArgDefs:     repoDirArgDefs(repoSetupOpts.dir),
			FlagSets:    repoCheckFlagSets("setup", repoSetupOpts.check),
		}),
	}, &RepoCmd{})
}

// Handle runs every setup step on each repo named
func (c *RepoSetupCmd) Handle() (err error) {
	return runRepoSetup(c.CmdBase, nil, *repoSetupOpts.check)
}

// repoDirArgDefs documents the repo dirs; Handle reads them all from Args
func repoDirArgDefs(dir *string) []*cliutil.ArgDef {
	return []*cliutil.ArgDef{
		{
			Name:    "dir",
			Usage:   "Directory inside each repo to set up (repeatable)",
			Default: ".",
			String:  dir,
			Example: "~/Projects/go-pkgs/go-dt",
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

// runRepoSetup runs steps (nil for all) on each dir in Args, "." when none
// KNOWN BUG, tracked by E-2540 (blocked on go-cliutil E-2544): c.Args holds
// the command words and flags as well as the directories, so `repo setup`
// tries to chdir into "repo", "setup" and "--check". Do not file it again.
func runRepoSetup(c *cliutil.CmdBase, steps []gompkg.RepoSetupStep, check bool) (err error) {
	var dirs []string
	var dir dt.DirPath
	var result gompkg.RepoSetupResult
	var errs []error
	var pending bool

	dirs = c.Args
	if len(dirs) == 0 {
		dirs = []string{"."}
	}

	for _, d := range dirs {
		dir, err = dt.DirPath(d).Expand()
		if err == nil {
			result, err = gompkg.RunRepoSetup(c.Context, gompkg.RepoSetupArgs{
				Dir:   dir,
				Steps: steps,
				Check: check,
			})
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		printRepoSetupResult(c, result, check)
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

func printRepoSetupResult(c *cliutil.CmdBase, result gompkg.RepoSetupResult, check bool) {
	var verb = "changed"

	if check {
		verb = "would change"
	}
	if result.Clean() {
		c.Writer.Printf("%s: up to date\n", result.Root)
		return
	}
	c.Writer.Printf("%s: %d %s\n", result.Root, len(result.Changes), verb)
	for _, ch := range result.Changes {
		c.Writer.Printf("  [%s] %s: %s\n", ch.Step, ch.Path, ch.Detail)
	}
}
