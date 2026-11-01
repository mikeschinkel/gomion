# Open questions: how gomion's repo commands read their directory arguments

Terms used below:

- **raw command line**: the slice go-cliutil's `CmdRunner` receives (`os.Args[1:]`, as gomion's `RunArgs.CLIArgs` documents it). `CmdRunner.RunCmd` hands this same slice to the handler as `CmdRunnerArgs.Args`, so inside a handler `c.Args` holds the command words and flags too. gomion's `help` command depends on that.
- **positional remainder**: what is left after `CmdRunner.ParseCmd` strips the matched command words and every flag set parses its flags. `CmdBase.AssignArgs` receives it and copies element i into `ArgDefs[i].String`. Nothing keeps the slice itself, so a handler sees only as many positionals as it declared `ArgDef`s.
- **variadic ArgDef**: go-cliutil ROADMAP item 1, not yet built: an `ArgDef` flagged `Variadic` whose `Strings *[]string` receives every remaining positional.

The bug: `gommod/gomcmds/repo_setup_cmd.go` (`runRepoSetup`) reads its directories from `c.Args`, the raw command line, so `gomion repo setup --check` treats `repo`, `setup` and `--check` as directories and fails before doing anything. `repo workflows` shares the function. Both declare an `ArgDef` for `dir` (`repoDirArgDefs`) and never read it.

## Q1. Where does a repo command get its directories?

**A. One directory per run, read from the declared `ArgDef` pointer (`*dir`), as `plan` and `verify` already do.**
- Pros: a gomion-only change of a few lines; unblocks the twelve adopt-workflows tasks as soon as it lands; matches the convention every other gomion command follows.
- Cons: `gomion repo setup dir1 dir2 ...` over several repos, which E-2454's dry run relied on, becomes a shell loop; the usage strings `setup [--check] [dir...]` and the "repeatable" wording change to a single `[dir]`.

**B. Build the variadic ArgDef in go-cliutil and read `*dirs` from it.**
- Pros: keeps repeatable directories as the command's usage promises; retires a go-cliutil ROADMAP item that `xmlui` also wants.
- Cons: the fix waits on a go-cliutil change, its tag, and gomion raising its go-cliutil requirement, so the twelve blocked tasks wait on two repos instead of one; gomion today reaches go-cliutil through a local replace that E-2510 is removing, so the order of those lands matters.

**C. gomion strips the command words and flags from `c.Args` itself.**
- Pros: keeps repeatable directories with no go-cliutil change.
- Cons: re-implements `findBestCmdMatch` and the flag-set classification inside one command, and drifts from them the first time either changes; a flag interleaved with directories (`setup dir1 --check dir2`) is misparsed unless that logic is copied too.

Recommendation: A now. If repeatable directories are wanted, B is the follow-up, filed in go-cliutil, and the repo commands move to it when it ships.

## Q2. Should `CmdRunnerArgs.Args` keep meaning the raw command line inside a handler?

This is the root cause: a field named `Args` on the handler reads as "my arguments", and E-2454 took it that way. Whatever is chosen lands in go-cliutil, not gomion; it is here because the gomion session is where it was found.

**A. Keep it, and document on the field that it is the raw command line and that positionals arrive through `ArgDef.String`.**
- Pros: no go-cliutil API change; `help` keeps working unchanged.
- Cons: the field keeps inviting the same misreading; a doc comment is the only guard.

**B. Make it the positional remainder, and give `help` the raw command line another way.**
- Pros: `c.Args` means what its name says, and the bug class cannot recur.
- Cons: a breaking change for every go-cliutil consumer whose handler reads `c.Args` today (gomion's `help`, and any other app built on go-cliutil); needs a go-cliutil major bump or a migration note.

**C. Add a second field for the positional remainder and leave `Args` as it is.**
- Pros: non-breaking; a handler that wants "everything after my flags" has a named place to get it, which also covers Q1's repeatable directories without a variadic ArgDef.
- Cons: two similarly named slices on the handler, one of them the raw command line, so the misreading stays possible; overlaps with the variadic ArgDef if both are built.

Recommendation: A for now, as a go-cliutil task filed from this one. Revisit B when go-cliutil next takes a breaking change.

## Decided without asking

- The fix lands in a new gomion bugfix task that cleans up E-2454, not by reopening E-2454, which is large and already assumed.
- That bugfix adds a test that runs `repo setup --check` on a fixture repo through `cliutil.CmdRunner`, not only through `RunRepoSetup`: the unit tests passed while the command never worked.
- `AssignArgs` never applies `ArgDef.Default`, so with Q1-A the handler treats an empty `*dir` as `.`.
