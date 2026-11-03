# Plan: gomion repo setup reads one directory (provisional)

Provisional, attached on 2026-11-02 so the task worktree could be created and carry Mike's RunCLI edit. The open questions below are being settled with Mike in the E-2534 session; the plan is rewritten and itemized when they are.

## Settled with Mike

- `repo setup` and `repo workflows` take one optional directory, read from the declared ArgDef pointer as `plan` and `verify` do; empty means the current directory. Usage becomes `setup [--check] [dir]` and `workflows [--check] [dir]`; the "(repeatable)" wording goes. `runRepoSetup` takes one directory; the loop and per-directory error collection go.
- Two kinds of test, no duplicated coverage. Command unit tests in `gommod/gomcmds` drive each command line through `cliutil.CmdRunner` (ParseCmd then RunCmd) and run the real handler on a real git fixture repo: both commands, with and without a directory, with `--check`. One end-to-end test in the `test/` module calls `gommod.RunCLI` in-process with buffered streams and asserts exit code and output. No package-level variables as test seams; git is never mocked.
- `RunCLI` takes the args slice and a `RunCLIArgs` struct carrying the `dt.StdIO` and whatever else tests must inject (the config dirs provider at least); main is `os.Exit(gommod.RunCLI(os.Args, ...))`. `Run` returns its error and never exits. Mike's first cut of this edit (main.go, run_cli.go) is the first commit on this branch.
- Fixture repos come from go-fsfix with real git operations from go-gitutil, not hand-rolled helpers; gompkg's existing helper migrates to them (in scope per Mike).

## Waiting on

- go-dt E-2549, go-cliutil E-2550, go-cfgstore E-2551: Mike's StdIO edits, each on its own task branch; this branch does not build until they land in their main checkouts.
- gomion E-2546, go-fsfix E-2547, go-gitutil E-2548: fixture requirements and design, which decide the fixture API these tests use.

## Open

- The exact shape of `RunCLIArgs`. Settled with Mike on 2026-11-02: RunCLI returns the exit code and main is `os.Exit(gommod.RunCLI(os.Args, gommod.RunCLIArgs{...}))`, because RunCLI already maps every failure to its go-cliutil exit code and prints the message itself, so main has nothing to decide. An injected exit handler is wanted only if main ever needs boilerplate after the call, such as a switch on the result.
- How the end-to-end test isolates the config directory.
