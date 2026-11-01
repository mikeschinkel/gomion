package gompkg

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/goutils"
	"golang.org/x/mod/modfile"
)

// CascadeUpdate represents a single require-line update in a dependent module's go.mod.
type CascadeUpdate struct {
	ModDir         dt.DirPath         // Directory of the dependent module
	ModulePath     goutils.ModulePath // Module path of the dependent
	TargetPath     goutils.ModulePath // The dependency being updated
	CurrentVersion dt.Version         // Current require version
	NewVersion     dt.Version         // New version to set
}

// ID returns a unique identifier for this cascade update (implements teamodal.MultiSelectItem)
func (u CascadeUpdate) ID() string {
	return string(u.ModulePath)
}

// Label returns the display text for this cascade update (implements teamodal.MultiSelectItem)
func (u CascadeUpdate) Label() string {
	return string(u.ModulePath) + "  " + string(u.CurrentVersion) + " → " + string(u.NewVersion)
}

// FindDependents scans go.mod files under scanDirs for modules that require targetPath.
// Returns a CascadeUpdate for each dependent found.
func FindDependents(targetPath goutils.ModulePath, newVersion dt.Version, goModFiles []dt.Filepath) (updates []CascadeUpdate, err error) {
	for _, goModFile := range goModFiles {
		var content []byte
		var parsed *modfile.File

		content, err = goModFile.ReadFile()
		if err != nil {
			goto end
		}

		// Use ParseLax here — we just need to read require lines, not validate buildability.
		// (ParseLax is fine for reading requires; it only drops local-path replaces.)
		parsed, err = modfile.ParseLax(string(goModFile), content, nil)
		if err != nil {
			// Skip unparseable go.mod files
			err = nil
			continue
		}

		if parsed.Module == nil {
			continue
		}

		// Skip the target module itself
		if goutils.ModulePath(parsed.Module.Mod.Path) == targetPath {
			continue
		}

		// Check require lines for the target module
		for _, req := range parsed.Require {
			if goutils.ModulePath(req.Mod.Path) != targetPath {
				continue
			}
			updates = append(updates, CascadeUpdate{
				ModDir:         goModFile.Dir(),
				ModulePath:     goutils.ModulePath(parsed.Module.Mod.Path),
				TargetPath:     targetPath,
				CurrentVersion: dt.Version(req.Mod.Version),
				NewVersion:     newVersion,
			})
			break
		}
	}

end:
	return updates, err
}

// ReadModulePath reads the module path from go.mod in the given directory.
// Returns empty string if the go.mod cannot be read or parsed.
func ReadModulePath(modDir dt.DirPath) goutils.ModulePath {
	goModPath := dt.FilepathJoin(modDir, "go.mod")
	content, err := goModPath.ReadFile()
	if err != nil {
		return ""
	}
	parsed, err := modfile.ParseLax(string(goModPath), content, nil)
	if err != nil || parsed.Module == nil {
		return ""
	}
	return goutils.ModulePath(parsed.Module.Mod.Path)
}

// ApplyCascadeUpdate modifies a dependent module's go.mod to update the require
// line for targetPath to newVersion.
func ApplyCascadeUpdate(update CascadeUpdate) (err error) {
	var goModPath dt.Filepath
	var content []byte
	var parsed *modfile.File
	var output []byte

	goModPath = dt.FilepathJoin(update.ModDir, "go.mod")

	content, err = goModPath.ReadFile()
	if err != nil {
		goto end
	}

	// Use Parse (not ParseLax) to preserve all directives accurately
	parsed, err = modfile.Parse(string(goModPath), content, nil)
	if err != nil {
		goto end
	}

	// Update the require line
	err = parsed.AddRequire(string(update.TargetPath), string(update.NewVersion))
	if err != nil {
		goto end
	}

	parsed.Cleanup()

	output, err = parsed.Format()
	if err != nil {
		goto end
	}

	err = goModPath.WriteFile(output, 0644)

end:
	return err
}
