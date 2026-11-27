# Analysis

- v0.6.0 rejects verify's `-v` shortcut at registry validation, because the global
  `--verbosity` owns `-v`. Mike: verbosity is how much a command reports; streaming
  is when tool output appears, so it gets its own flag, `--stream`. Today
  `--verbose` prints each line live and then again in the after-tool dump.
- Config parsing sits in `ApplyConfig` (Q4 D) so go-cliutil wraps a parse failure
  with `ErrConfigApplyFailed`, which `ExitCode` maps to `ExitConfigParseError`, and
  only commands needing config parse it, so `help` works with a broken config file.
  `ParseConfig` moves to `gompkg` because `gomcmds` cannot import `gommod`.
- Variadic dirs (Q2 B) keep today's `gomion repo setup a b` for several dirs; E-2540 chose a
  single dir before go-cliutil had variadic operands.
- E-2555 was planned against `cliutil.ParseGlobalOptions`, which v0.6.0 removed; it
  is re-planned on top of this task. E-2290's fix lives in code this task deletes.
- `dry-run`, `force` and `timeout` are omitted because no gomion command reads them;
  verify has its own `--tool-timeout`.
- TUI testing stays out (Mike): `commit` starts the TUI; E-2682 under epic E-605
  decides how TUIs are tested.
