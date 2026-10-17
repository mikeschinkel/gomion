# Plan: Drop error checks from cliutil.RegisterCommand calls

Wait for the go-cliutil change this task is blocked by to land. After that, `cliutil.RegisterCommand(cmd, parents...)` returns nothing. The checks it used to do (FlagName conflicts, auto-registering a FlagName as a global option) now run inside `cliutil.Initialize()`, and any failure comes back as Initialize's error.

## Steps
1. In every file under `gommod/gomcmds/` that calls `cliutil.RegisterCommand(`, replace the call-and-check with a bare call. That means turning `err := cliutil.RegisterCommand(...)` / `panicErr := ...` plus `if err != nil { panic(err) }` into just `cliutil.RegisterCommand(...)`. Remove any variable or import left unused.
2. Leave files under any `.archive/` directory alone. Go doesn't compile directories that start with a dot.
3. Check `gommod/run.go`: the line after `err = cliutil.Initialize(args.Writer)` must test `if err != nil`. That one-line fix already exists as an uncommitted change in the main checkout. Make the same change on this task's branch so it lands here, and leave the main checkout's working tree alone. Without it, Initialize's errors (which used to panic in init()) are silently dropped.
4. `go build ./...` and `go vet ./...` in every module of the repo that depends on go-cliutil, then run the existing tests.
5. Run the CLI once with `--help` to confirm the commands and any flag-routed commands (e.g. `--setup`) still appear.

## Done when
The repo builds against the go-cliutil checkout, its tests pass, and `gommod/run.go` returns Initialize's error instead of dropping it.
