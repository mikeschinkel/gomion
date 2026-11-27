# Plan: move gomion to go-cliutil v0.6.0

Binding decisions: go-cliutil ED-1647 and ED-1666 to ED-1672. Mike's answers in the
planning session: Q1 B (this task takes over the repo setup argument fix; E-2555
follows on top of it), Q2 B (variadic dirs), Q3 A (`verify --stream`), Q4 D (parse
config in `ApplyConfig`), Q5 B, Q6 A.

## Dependencies
- `gommod/go.mod` requires go-cliutil v0.6.0 and go-cfgstore v0.4.1. Its `replace`
  lines stay; E-2678 removes them.

## Bootstrap (`gommod`)
- `run_cli.go` and `run.go` collapse into one `RunCLI` that builds the file Logger
  with go-cfgstore, then one `cliutil.NewCmdRunner` with
  `Config: cfgstore.CLIConfigFunc[gomcfg.RootConfigV1](cfgstore.CLIConfigArgs{})`,
  `Options: gomion.NewOptions`, `Writer` nil (go-cliutil builds it from the parsed
  `-q`/`-v`), and calls `runner.Run(args)`; exit codes come from `cliutil.ExitCode`.
- Gone: `cliutil.ParseGlobalOptions`, `SetWriter`, `cliutil.Printf`,
  `gommod.ParseOptions`, `gommod.ParseConfig`, `gommod.Initialize`'s writer
  setup, `gomcfg.Flags`, `gomcfg.Options`.
- `gomion.Options` is `struct{ *cliutil.GlobalOptions }`; `gomion.NewOptions` is the
  OptionsFunc and omits `dry-run`, `force` and `timeout`.

## Config (`gompkg`)
- `gompkg.ParseConfig(cfg cliutil.Config) (*Config, error)` does the `ConfigAs` to
  `*gomcfg.RootConfigV1` and parses `ScanDirs` and `ModuleSpecs`.
- `gompkg.Config` drops `Options`, `Logger` and `Writer`.
- A command that needs parsed config implements `ApplyConfig` and stores the
  result on itself; `Handle` reads it from there.

## Commands (`gomcmds`)
- Every command registers a `CommandFunc` and implements `Handle(cliutil.HandleArgs)`.
  Flag and operand targets are fields on the command struct; the package-level
  `*Opts` vars go. Typed defaults replace `Default:`.
- `help` declares a variadic `command` operand.
- `repo setup` and `repo workflows` declare a variadic `dir` operand with
  `DefaultStrings: ["."]`; `runRepoSetup` takes the dirs and keeps its per-dir
  error collection.
- `verify`: `--verbose` becomes `--stream` with no shortcut. When streaming, lines
  print live and the after-tool dump leaves out the output it already printed.
  `--tools` becomes a `Split` Strings flag. Choosing tools and timeouts (flag, then
  repo config, then default) moves into a `goutils` function the handler calls.

## Tests
- New `gommod/gomcmds/test` module of command-line tests (`cliutiltest.Run`
  tables over the real registry): `help`, `repo setup`, `repo workflows` and `plan`
  run on go-fsfix git fixtures; `commit` and `verify` cover argument and flag errors.
- `goutils/test` gains unit tests for the tool and timeout choice.

## Review
- The session commits on the task branch; Mike reviews the code in the worktree
  before the task leaves `unverified`.
