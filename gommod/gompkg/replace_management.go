package gompkg

import (
	"os"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/goutils"
	"golang.org/x/mod/modfile"
)

// ReplaceBackup holds the original go.mod and go.sum bytes for restoration.
type ReplaceBackup struct {
	ModDir          dt.DirPath
	GoModBytes      []byte
	GoSumBytes      []byte
	HasGoSum        bool
	RemovedReplaces []goutils.Replace
}

// SaveAndRemoveExternalReplaces backs up go.mod and go.sum, then removes external
// replace directives from go.mod. Returns a backup for later restoration.
//
// This is the core operation for preparing a module for verification and commit:
// external replaces point to local paths that won't exist in CI or for other
// developers, so they must be removed before `go mod tidy` can validate that
// all dependencies are published.
func SaveAndRemoveExternalReplaces(repoRoot, modDir dt.DirPath) (backup *ReplaceBackup, err error) {
	var goModPath dt.Filepath
	var goSumPath dt.Filepath
	var goModBytes []byte
	var goSumBytes []byte
	var parsed *modfile.File
	var hasGoSum bool
	var external []goutils.Replace
	var modifiedBytes []byte

	goModPath = dt.FilepathJoin(modDir, "go.mod")
	goSumPath = dt.FilepathJoin(modDir, "go.sum")

	// Read original go.mod
	goModBytes, err = goModPath.ReadFile()
	if err != nil {
		err = NewErr(ErrFileOperation, "op", "read go.mod", "path", goModPath, err)
		goto end
	}

	// Read original go.sum (may not exist)
	goSumBytes, err = goSumPath.ReadFile()
	if err != nil {
		if os.IsNotExist(err) {
			err = nil //nolint:ineffassign // a module may have no go.sum
			hasGoSum = false
		} else {
			err = NewErr(ErrFileOperation, "op", "read go.sum", "path", goSumPath, err)
			goto end
		}
	} else {
		hasGoSum = true
	}

	// Parse go.mod to find and remove external replaces.
	// Use modfile.Parse (not ParseLax) because ParseLax silently drops replace
	// directives with local filesystem paths — which are exactly the ones we need.
	parsed, err = modfile.Parse(string(goModPath), goModBytes, nil)
	if err != nil {
		err = NewErr(ErrParsing, "op", "parse go.mod", "path", goModPath, err)
		goto end
	}

	// Classify replaces
	_, external = goutils.ClassifyReplaces(repoRoot, modDir, replacesFromModfile(parsed))

	if len(external) == 0 {
		// No external replaces to remove — return nil backup (no-op)
		goto end
	}

	// Drop external replaces from parsed modfile
	for _, rep := range external {
		err = parsed.DropReplace(string(rep.Old.Path), string(rep.Old.Version))
		if err != nil {
			err = NewErr(ErrFileOperation, "op", "drop replace", "module", string(rep.Old.Path), err)
			goto end
		}
	}

	// Format and write modified go.mod
	parsed.Cleanup()
	modifiedBytes, err = parsed.Format()
	if err != nil {
		err = NewErr(ErrFileOperation, "op", "format go.mod", "path", goModPath, err)
		goto end
	}

	err = goModPath.WriteFile(modifiedBytes, 0644)
	if err != nil {
		err = NewErr(ErrFileWrite, "path", goModPath, err)
		goto end
	}

	backup = &ReplaceBackup{
		ModDir:          modDir,
		GoModBytes:      goModBytes,
		GoSumBytes:      goSumBytes,
		HasGoSum:        hasGoSum,
		RemovedReplaces: external,
	}

end:
	return backup, err
}

// RestoreGoMod restores go.mod and go.sum from a backup. This is a full-file
// restore rather than surgical re-addition of replace directives because
// `go mod tidy` may have partially modified require lines before failing.
func RestoreGoMod(backup *ReplaceBackup) (err error) {
	var goModPath dt.Filepath
	var goSumPath dt.Filepath

	if backup == nil {
		goto end
	}

	goModPath = dt.FilepathJoin(backup.ModDir, "go.mod")
	goSumPath = dt.FilepathJoin(backup.ModDir, "go.sum")

	// Restore go.mod
	err = goModPath.WriteFile(backup.GoModBytes, 0644)
	if err != nil {
		err = NewErr(ErrFileWrite, "path", goModPath, err)
		goto end
	}

	// Restore go.sum
	if backup.HasGoSum {
		err = goSumPath.WriteFile(backup.GoSumBytes, 0644)
		if err != nil {
			err = NewErr(ErrFileWrite, "path", goSumPath, err)
			goto end
		}
	}

end:
	return err
}

// FindExternalReplaces checks a module's go.mod for external replace directives.
// Returns the list of external replaces found (empty if none).
func FindExternalReplaces(repoRoot, modDir dt.DirPath) (external []goutils.Replace, err error) {
	var goModPath dt.Filepath
	var goModBytes []byte
	var parsed *modfile.File

	goModPath = dt.FilepathJoin(modDir, "go.mod")

	goModBytes, err = goModPath.ReadFile()
	if err != nil {
		err = NewErr(ErrFileOperation, "op", "read go.mod", "path", goModPath, err)
		goto end
	}

	parsed, err = modfile.Parse(string(goModPath), goModBytes, nil)
	if err != nil {
		err = NewErr(ErrParsing, "op", "parse go.mod", "path", goModPath, err)
		goto end
	}

	_, external = goutils.ClassifyReplaces(repoRoot, modDir, replacesFromModfile(parsed))

end:
	return external, err
}

// replacesFromModfile converts modfile.File.Replace entries to goutils.Replace slice.
func replacesFromModfile(f *modfile.File) []goutils.Replace {
	replaces := make([]goutils.Replace, 0, len(f.Replace))
	for _, rep := range f.Replace {
		replaces = append(replaces, goutils.NewReplace(
			goutils.NewPathVersion(goutils.ModulePath(rep.Old.Path), dt.Version(rep.Old.Version)),
			goutils.NewPathVersion(goutils.ModulePath(rep.New.Path), dt.Version(rep.New.Version)),
		))
	}
	return replaces
}
