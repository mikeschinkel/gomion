package gompkg

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// GoMinimumVersion is the lowest go directive `gomion repo setup` accepts.
// Go 1.27 is the first release where encoding/json/v2 needs no GOEXPERIMENT.
const GoMinimumVersion = "1.27"

var _ RepoSetupStep = (*GoMinimumStep)(nil)

// GoMinimumStep raises every module's go directive to Minimum and tidies it
type GoMinimumStep struct {
	Minimum string
}

// Name returns the step's name
func (s *GoMinimumStep) Name() string {
	return "go-minimum"
}

// Run raises each module below Minimum, refusing a module whose go.mod or
// go.sum has uncommitted changes so it never mixes in someone else's work
func (s *GoMinimumStep) Run(ctx context.Context, setup *RepoSetup) (changes []RepoSetupChange, err error) {
	var change RepoSetupChange

	for _, m := range setup.Layout.Modules {
		change, err = s.runModule(ctx, setup, m)
		if err != nil {
			goto end
		}
		if change.Path != "" {
			changes = append(changes, change)
		}
	}

end:
	return changes, err
}

func (s *GoMinimumStep) runModule(ctx context.Context, setup *RepoSetup, m RepoModule) (change RepoSetupChange, err error) {
	var goMod string
	var raise goutils.GoDirectiveResult
	var dirty bool
	var tidy goutils.ToolResult

	goMod = path.Join(m.Dir, "go.mod")
	raise, err = goutils.RaiseGoDirective(goutils.GoDirectiveArgs{
		GoModPath: dt.FilepathJoin(setup.Root, goMod),
		Minimum:   s.Minimum,
	})
	if err != nil || !raise.Raised {
		goto end
	}

	change = RepoSetupChange{
		Step:   s.Name(),
		Path:   goMod,
		Detail: fmt.Sprintf("go %s -> %s", raise.Current, s.Minimum),
	}
	if raise.Current == "" {
		change.Detail = fmt.Sprintf("go (none) -> %s", s.Minimum)
	}
	if setup.Check {
		goto end
	}

	dirty, err = goModFilesDirty(ctx, setup.Root, m.Dir)
	if err != nil {
		goto end
	}
	if dirty {
		change.Refused = true
		change.Detail += ": refused, go.mod or go.sum has uncommitted changes"
		goto end
	}

	_, err = goutils.RaiseGoDirective(goutils.GoDirectiveArgs{
		GoModPath: dt.FilepathJoin(setup.Root, goMod),
		Minimum:   s.Minimum,
		Write:     true,
	})
	if err != nil {
		goto end
	}

	// A module that cannot be tidied is reported, not fatal: it is the
	// module's own problem, and the other modules still get raised
	tidy = goutils.RunTidy(ctx, dt.DirPathJoin(setup.Root, m.Dir), goutils.ToolRunnerArgs{})
	if tidy.Error != nil {
		change.Refused = true
		change.Detail += ", but go mod tidy failed: " + lastLine(tidy.Output)
		goto end
	}
	change.Detail += ", tidied"

end:
	return change, err
}

// goModFilesDirty reports whether the go.mod or go.sum in dir has
// uncommitted changes
func goModFilesDirty(ctx context.Context, root dt.DirPath, dir string) (dirty bool, err error) {
	var out string

	for _, file := range []string{"go.mod", "go.sum"} {
		out, err = gitutils.Status(ctx, root, &gitutils.StatusArgs{
			Path: dt.PathSegments(path.Join(dir, file)),
		})
		if err != nil {
			goto end
		}
		if strings.TrimSpace(out) != "" {
			dirty = true
			goto end
		}
	}

end:
	return dirty, err
}

// lastLine returns the last non-blank line of output, where go reports why
func lastLine(output string) string {
	var lines = strings.Split(strings.TrimSpace(output), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
