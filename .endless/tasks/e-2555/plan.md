E-2555 goes first and E-2540 rebases onto it (Mike, 2026-11-12). E-2540's branch carries Mike's first cut, `RunCLI(args []string, io dt.StdIO)`, which this task supersedes; that one commit is the conflict E-2540's session resolves.

**Signature.** In gommod/run_cli.go: `func RunCLI(args []string, cliArgs RunCLIArgs) int` with `type RunCLIArgs struct { IO dt.StdIO; DirsProvider *cfgstore.DirsProvider }`. A nil IO means dt.NewDefaultStdIO(); a nil DirsProvider means cfgstore.DefaultDirsProvider(). Every os.Exit in RunCLI becomes a return of the same exit code, and the stderr writes before the Writer exists go to the StdIO's stderr. cmd/gomion/main.go becomes `os.Exit(gommod.RunCLI(os.Args, gommod.RunCLIArgs{IO: dt.NewStdIO(os.Stdout, os.Stderr)}))`.

**Streams.** RunCLI passes cliArgs.IO into cfgstore.WriterLoggerArgs.IO, which E-2551 adds; this task is blocked on E-2551 landing.

**Config dirs.** gomcfg.LoadRootConfigV1Args and SaveRootConfigV1Args gain `DirsProvider *cfgstore.DirsProvider`, passed into ConfigStoreArgs; RunCLI hands its provider to LoadRootConfigV1. gompkg.ProjectConfigFilepath today ignores its projectDir argument and resolves from the current directory while caching by projectDir; it builds its path through a provider pinned to projectDir instead.

**Not threaded.** gompkg's per-directory stores (project config of a repo under inspection, the .gomion custom dir of a module) keep their own pinned providers; the run-wide provider would point them at the wrong place. When E-2558 lands they shorten to DefaultDirsProvider().WithProjectDir(dir); that is a one-line follow-up in whichever task touches them next, not this one.

**Test.** In the root test module: call RunCLI in-process with a StdIO over two buffers and a DirsProvider whose directories sit under t.TempDir(); run a command that reads the root config; assert the exit code, the captured output, and that the config file was looked for under the temp root (write one there first and see it honoured). Use cstest.NewTestDirsProvider once E-2558 lands; a literal DirsProvider until then.
