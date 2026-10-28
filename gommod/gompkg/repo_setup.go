package gompkg

import (
	"context"
	"errors"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
)

var ErrRepoSetup = errors.New("repo setup")

// RepoSetupStep is one thing `gomion repo setup` keeps consistent in a repo
type RepoSetupStep interface {
	// Name is the step's name as `gomion repo <name>` and in reports
	Name() string

	// Run inspects the repo and, unless setup.Check, brings it into line
	Run(ctx context.Context, setup *RepoSetup) ([]RepoSetupChange, error)
}

// RepoSetupSteps returns every setup step, in the order setup runs them
func RepoSetupSteps() []RepoSetupStep {
	return []RepoSetupStep{
		&GoMinimumStep{Minimum: GoMinimumVersion},
		&WorkflowsStep{},
	}
}

// RepoSetupChange is one file or module a step changed, or would change
type RepoSetupChange struct {
	Step string

	// Path is the file changed, relative to the repo root
	Path string

	// Detail says what changed, e.g. "go 1.25.3 -> 1.27" or "written"
	Detail string

	// Refused is true when the step needed this change but would not make
	// it, e.g. because the file has uncommitted changes
	Refused bool
}

// RepoSetupArgs configures RunRepoSetup
type RepoSetupArgs struct {
	// Dir is any directory inside the repo
	Dir dt.DirPath

	// Steps to run; nil runs RepoSetupSteps()
	Steps []RepoSetupStep

	// Check reports what would change and writes nothing
	Check bool
}

// RepoSetup is the state one run of the steps shares
type RepoSetup struct {
	Root   dt.DirPath
	Layout *RepoLayout
	Check  bool
}

// RepoSetupResult is everything one run of the steps changed or would change
type RepoSetupResult struct {
	Root    dt.DirPath
	Changes []RepoSetupChange
}

// Clean reports whether nothing needed to change
func (r RepoSetupResult) Clean() bool {
	return len(r.Changes) == 0
}

// Refused reports whether any step needed a change it would not make
func (r RepoSetupResult) Refused() bool {
	for _, c := range r.Changes {
		if c.Refused {
			return true
		}
	}
	return false
}

// RunRepoSetup runs the setup steps on the repo containing args.Dir
func RunRepoSetup(ctx context.Context, args RepoSetupArgs) (result RepoSetupResult, err error) {
	var setup RepoSetup
	var changes []RepoSetupChange

	if args.Steps == nil {
		args.Steps = RepoSetupSteps()
	}

	setup.Check = args.Check
	setup.Root, err = gitutils.FindRepoRoot(ctx, args.Dir)
	if err != nil {
		err = NewErr(ErrRepoRoot, err)
		goto end
	}
	result.Root = setup.Root

	for _, step := range args.Steps {
		// Each step can change the modules, so read them afresh for each
		setup.Layout, err = LoadRepoLayout(ctx, setup.Root)
		if err != nil {
			goto end
		}
		changes, err = step.Run(ctx, &setup)
		result.Changes = append(result.Changes, changes...)
		if err != nil {
			err = WithErr(err, "step", step.Name())
			goto end
		}
	}

end:
	if err != nil {
		err = WithErr(err, ErrRepoSetup, args.Dir.ErrKV())
	}
	return result, err
}
