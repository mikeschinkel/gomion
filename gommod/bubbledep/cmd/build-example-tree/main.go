package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-logutil"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

func main() {
	var output string
	var pkgName string
	var scanDirs string
	var err error

	// Initialize go-dt package
	err = dt.EnsureUserHomeDir()
	if err != nil {
		cliutil.Stderrf("Error: Failed to initialize home directory path handling\n\n")
		cliutil.Stderrf("Details: %v\n\n", err)
		cliutil.Stderrf("This is required to resolve paths like ~/Projects\n")
		cliutil.Stderrf("Check that HOME environment variable is set correctly.\n")
		os.Exit(cliutil.ExitInitializeationError)
	}

	flag.StringVar(&output, "output", "", "Output file path (required)")
	flag.StringVar(&pkgName, "package", "", "Package name (default: directory name)")
	flag.StringVar(&scanDirs, "scan-dirs", os.Getenv("GOMION_SCAN_DIRS"), "Comma-separated directories to scan for go.mod files (default: GOMION_SCAN_DIRS env var or ~/Projects)")
	flag.Parse()
	if scanDirs == "" {
		scanDirs = "~/Projects"
	}

	// Check for flag ordering issues FIRST (before checking if flags are missing)
	// If user put repo-path before flags, they won't be parsed and we need to detect this
	if flag.NArg() > 0 && output == "" {
		// Check if any unparsed arguments look like our flags
		flagLikeArgs := []string{}
		for i := 0; i < flag.NArg(); i++ {
			arg := flag.Arg(i)
			if strings.HasPrefix(arg, "-") {
				flagLikeArgs = append(flagLikeArgs, arg)
			}
		}

		if len(flagLikeArgs) > 0 {
			cliutil.Stderrf("Error: Flags provided in wrong order\n\n")
			cliutil.Stderrf("IMPORTANT: Flags must come BEFORE the positional <repo-path> argument.\n\n")
			cliutil.Stderrf("You provided:\n")
			cliutil.Stderrf("  1. <repo-path>: %q\n", flag.Arg(0))
			cliutil.Stderrf("  2. Flags (not parsed): %v\n\n", flagLikeArgs)
			cliutil.Stderrf("Usage: build-example-tree --output <file> [--package <name>] [--scan-dirs <dirs>] <repo-path>\n")
			cliutil.Stderrf("\nCorrect example:\n")
			cliutil.Stderrf("  build-example-tree --output tree_generated.go --package=main ~/Projects/myrepo\n")
			cliutil.Stderrf("\nIncorrect (what you did):\n")
			cliutil.Stderrf("  build-example-tree ~/Projects/myrepo --output tree_generated.go  ← WRONG!\n")
			os.Exit(cliutil.ExitFlagsParseError)
		}
	}

	// Now check for missing required flags (after ruling out ordering issues)
	if output == "" {
		cliutil.Stderrf("Error: --output flag is required\n\n")
		cliutil.Stderrf("Usage: build-example-tree --output <file> [--package <name>] [--scan-dirs <dirs>] <repo-path>\n")
		if flag.NArg() > 0 {
			cliutil.Stderrf("\nArguments provided:\n")
			cliutil.Stderrf("  <repo-path>: %q\n", flag.Arg(0))
		}
		if pkgName != "" || scanDirs != "" {
			cliutil.Stderrf("\nOther flags provided:\n")
			if pkgName != "" {
				cliutil.Stderrf("  --package=%q\n", pkgName)
			}
			if scanDirs != "" {
				cliutil.Stderrf("  --scan-dirs=%q\n", scanDirs)
			}
		}
		cliutil.Stderrf("\nExample:\n")
		cliutil.Stderrf("  build-example-tree --output tree_generated.go ~/Projects/myrepo\n")
		os.Exit(cliutil.ExitFlagsParseError)
	}

	if flag.NArg() == 0 {
		cliutil.Stderrf("Error: <repo-path> argument is required\n\n")
		cliutil.Stderrf("Usage: build-example-tree --output <file> [--package <name>] [--scan-dirs <dirs>] <repo-path>\n")
		cliutil.Stderrf("\nFlags provided:\n")
		cliutil.Stderrf("  --output=%q\n", output)
		if pkgName != "" {
			cliutil.Stderrf("  --package=%q\n", pkgName)
		}
		if scanDirs != "" {
			cliutil.Stderrf("  --scan-dirs=%q\n", scanDirs)
		}
		cliutil.Stderrf("\nExample:\n")
		cliutil.Stderrf("  build-example-tree --output tree_generated.go ~/Projects/myrepo\n")
		os.Exit(cliutil.ExitOptionsParseError)
	}

	if flag.NArg() > 1 {
		// Check if any of the extra args look like flags
		flagLikeArgs := []string{}
		pathLikeArgs := []string{}
		for i := 0; i < flag.NArg(); i++ {
			arg := flag.Arg(i)
			if strings.HasPrefix(arg, "-") {
				flagLikeArgs = append(flagLikeArgs, arg)
			} else {
				pathLikeArgs = append(pathLikeArgs, arg)
			}
		}

		cliutil.Stderrf("Error: Too many arguments - only one <repo-path> expected\n\n")
		cliutil.Stderrf("Arguments provided (%d):\n", flag.NArg())
		for i := 0; i < flag.NArg(); i++ {
			cliutil.Stderrf("  %d. %q\n", i+1, flag.Arg(i))
		}

		if len(flagLikeArgs) > 0 {
			cliutil.Stderrf("\nProblem detected: Found flag-like arguments after positional argument!\n")
			cliutil.Stderrf("These look like flags but weren't parsed as flags:\n")
			for _, arg := range flagLikeArgs {
				cliutil.Stderrf("  - %q\n", arg)
			}
			cliutil.Stderrf("\nIMPORTANT: Flags must come BEFORE the positional argument.\n")
		}

		cliutil.Stderrf("\nUsage: build-example-tree --output <file> [--package <name>] [--scan-dirs <dirs>] <repo-path>\n")

		if len(pathLikeArgs) > 1 {
			cliutil.Stderrf("\nNote: Only one repo path is allowed.\n")
			cliutil.Stderrf("If you meant to scan multiple directories, use --scan-dirs flag instead.\n")
			cliutil.Stderrf("Example: --scan-dirs=~/Projects/repo1,~/Projects/repo2\n")
		}

		cliutil.Stderrf("\nCorrect example:\n")
		cliutil.Stderrf("  build-example-tree --output tree_generated.go ~/Projects/myrepo\n")
		os.Exit(cliutil.ExitOptionsParseError)
	}

	repoPath := flag.Arg(0)

	// Convert to absolute paths
	var repoDir dt.DirPath
	repoDir, err = dt.ParseDirPath(repoPath)
	if err != nil {
		cliutil.Stderrf("Error: Failed to parse repo path\n\n")
		cliutil.Stderrf("Repo path provided: %q\n", repoPath)
		cliutil.Stderrf("Parse error: %v\n\n", err)
		cliutil.Stderrf("The repo path should be a valid directory path.\n")
		cliutil.Stderrf("Examples: ~/Projects/myrepo, /absolute/path, ./relative/path\n")
		os.Exit(cliutil.ExitInitializeationError)
	}

	repoDir, err = repoDir.Abs()
	if err != nil {
		var cwd string
		cwd, _ = os.Getwd()
		cliutil.Stderrf("Error: Failed to resolve repo path to absolute path\n\n")
		cliutil.Stderrf("Repo path provided: %q\n", repoPath)
		cliutil.Stderrf("Parsed as: %q\n", repoDir)
		if cwd != "" {
			cliutil.Stderrf("Current directory: %q\n", cwd)
		}
		cliutil.Stderrf("Resolution error: %v\n\n", err)
		cliutil.Stderrf("Common causes:\n")
		cliutil.Stderrf("  - Directory does not exist\n")
		cliutil.Stderrf("  - No permission to access directory\n")
		cliutil.Stderrf("  - Invalid symbolic link\n")
		os.Exit(cliutil.ExitInitializeationError)
	}

	// Validate output file path
	outputDir := filepath.Dir(output)
	if outputDir != "." && outputDir != "" {
		var fileInfo os.FileInfo
		fileInfo, err = os.Stat(outputDir)
		if err != nil {
			if os.IsNotExist(err) {
				cliutil.Stderrf("Error: Output directory does not exist\n\n")
				cliutil.Stderrf("Output file: %q\n", output)
				cliutil.Stderrf("Directory: %q\n\n", outputDir)
				cliutil.Stderrf("You need to create the directory first or use an existing directory.\n")
				cliutil.Stderrf("Example: mkdir -p %q\n", outputDir)
			} else {
				cliutil.Stderrf("Error: Cannot access output directory\n\n")
				cliutil.Stderrf("Output file: %q\n", output)
				cliutil.Stderrf("Directory: %q\n", outputDir)
				cliutil.Stderrf("Error details: %v\n", err)
			}
			os.Exit(cliutil.ExitOptionsParseError)
		}
		if !fileInfo.IsDir() {
			cliutil.Stderrf("Error: Output path's parent is not a directory\n\n")
			cliutil.Stderrf("Output file: %q\n", output)
			cliutil.Stderrf("Parent path: %q (this should be a directory, but it's a file)\n\n", outputDir)
			cliutil.Stderrf("Check the --output path is correct.\n")
			os.Exit(cliutil.ExitOptionsParseError)
		}
	}

	// Determine package name from output directory if not specified
	if pkgName == "" {
		pkgName = filepath.Base(outputDir)
	}

	// Parse scan directories
	var repoDirs []dt.DirPath
	if scanDirs != "" {
		var paths []string
		paths = strings.Split(scanDirs, ",")
		for i, path := range paths {
			var dir dt.DirPath
			dir, err = dt.ParseDirPath(strings.TrimSpace(path))
			if err != nil {
				cliutil.Stderrf("Error: Failed to parse scan directory\n\n")
				cliutil.Stderrf("Full --scan-dirs value: %q\n", scanDirs)
				cliutil.Stderrf("Failed directory (entry %d of %d): %q\n", i+1, len(paths), path)
				cliutil.Stderrf("Parse error: %v\n\n", err)
				if len(repoDirs) > 0 {
					cliutil.Stderrf("Successfully parsed directories so far:\n")
					for j, validDir := range repoDirs {
						cliutil.Stderrf("  %d. %q\n", j+1, validDir)
					}
					cliutil.Stderrf("\n")
				}
				cliutil.Stderrf("The --scan-dirs flag expects comma-separated directory paths.\n")
				cliutil.Stderrf("Example: --scan-dirs=~/Projects,/opt/repos,./local\n")
				os.Exit(cliutil.ExitOptionsParseError)
			}
			repoDirs = append(repoDirs, dir)
		}
	}
	ctx := context.Background()
	// Generate the tree code
	err = gompkg.GenerateExampleTree(ctx, gompkg.GenerateExampleTreeArgs{
		RepoPath:    repoDir,
		OutputFile:  output,
		PackageName: pkgName,
		RepoDirs:    repoDirs,
		Logger:      logutil.CreateStderrTextLogger(),
		Writer: cliutil.NewWriter(&cliutil.WriterArgs{
			Quiet:     false,
			Verbosity: 3,
		}),
	})
	if err != nil {
		cliutil.Stderrf("Error: Failed to generate dependency tree code\n\n")
		cliutil.Stderrf("Configuration used:\n")
		cliutil.Stderrf("  Repo path: %q\n", repoDir)
		cliutil.Stderrf("  Output file: %q\n", output)
		cliutil.Stderrf("  Package name: %q\n", pkgName)
		if len(repoDirs) > 0 {
			cliutil.Stderrf("  Scan directories (%d):\n", len(repoDirs))
			for i, dir := range repoDirs {
				cliutil.Stderrf("    %d. %q\n", i+1, dir)
			}
		} else {
			cliutil.Stderrf("  Scan directories: (none - using repo path only)\n")
		}
		cliutil.Stderrf("\nError details: %v\n\n", err)
		cliutil.Stderrf("Common causes:\n")
		cliutil.Stderrf("  - No go.mod files found in scan directories\n")
		cliutil.Stderrf("  - Cannot parse go.mod files (syntax errors)\n")
		cliutil.Stderrf("  - Cannot write to output file (permission denied, directory doesn't exist)\n")
		cliutil.Stderrf("  - Git repository issues (no remote URL, not a git repo)\n")
		os.Exit(cliutil.ExitExecutionError)
	}

	fmt.Printf("Generated %s\n", output)
}
