package goutils

import (
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"

	"github.com/mikeschinkel/go-dt"
)

// GoDirectiveArgs configures RaiseGoDirective
type GoDirectiveArgs struct {
	// GoModPath is the go.mod file to inspect
	GoModPath dt.Filepath

	// Minimum is the lowest acceptable go directive, e.g. "1.27"
	Minimum string

	// Write saves the raised go.mod; when false the file is only inspected
	Write bool
}

// GoDirectiveResult reports what RaiseGoDirective found
type GoDirectiveResult struct {
	// Current is the go directive found, or "" when go.mod has none
	Current string

	// Raised is true when Current is below Minimum, whether or not it was written
	Raised bool
}

// RaiseGoDirective raises a go.mod's go directive to args.Minimum when it is
// lower, dropping a toolchain line the new directive makes redundant.
func RaiseGoDirective(args GoDirectiveArgs) (result GoDirectiveResult, err error) {
	var content []byte
	var parsed *modfile.File
	var formatted []byte

	content, err = args.GoModPath.ReadFile()
	if err != nil {
		goto end
	}

	// Parse, not ParseLax: ParseLax skips the toolchain line this edits
	parsed, err = modfile.Parse(string(args.GoModPath), content, nil)
	if err != nil {
		err = NewErr(ErrInvalidModule, "go_mod", args.GoModPath, err)
		goto end
	}

	if parsed.Go != nil {
		result.Current = parsed.Go.Version
	}

	if result.Current != "" && goVersionCompare(result.Current, args.Minimum) >= 0 {
		goto end
	}
	result.Raised = true

	if !args.Write {
		goto end
	}

	err = parsed.AddGoStmt(args.Minimum)
	if err != nil {
		goto end
	}

	// A toolchain older than the go directive is meaningless, and `go mod
	// tidy` would drop it anyway
	if parsed.Toolchain != nil && goVersionCompare(strings.TrimPrefix(parsed.Toolchain.Name, "go"), args.Minimum) <= 0 {
		parsed.DropToolchainStmt()
	}
	parsed.Cleanup()

	formatted, err = parsed.Format()
	if err != nil {
		goto end
	}

	err = args.GoModPath.WriteFile(formatted, 0644)

end:
	if err != nil {
		err = WithErr(err, "go_mod", args.GoModPath)
	}
	return result, err
}

// goVersionCompare compares Go versions such as "1.25", "1.25.3" and "1.27"
func goVersionCompare(a, b string) int {
	return semver.Compare("v"+a, "v"+b)
}
