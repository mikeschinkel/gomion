## Plan
In `gommod/run.go` `Initialize()`, the check after `err = cliutil.Initialize(args.Writer)` tests `args.Writer == nil` instead of `err != nil`, so a real error from cliutil.Initialize is swallowed (and a nil writer would wrap a nil err).

1. Change `if args.Writer == nil {` to `if err != nil {` (Mike's existing one-line fix on main).
2. `go build ./...` in gommod.
3. Commit on the task branch as `E-<id>: ...`. Touch nothing else on main (temp/, other uncommitted changes stay as-is).
