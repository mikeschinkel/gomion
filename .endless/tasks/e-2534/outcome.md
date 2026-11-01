# E-2534 synthesis: how gomion repo commands read directory arguments

Brainstorm with Mike, 2026-11-01.

## The decision

`gomion repo setup` and `gomion repo workflows` take one optional directory per run, read from the declared `ArgDef` pointer the way `plan` and `verify` already read theirs. An empty value means the current directory. The usage `[dir...]` and the "(repeatable)" wording go. Running over several repos is the shell's job. Filed as gomion bugfix E-2540, which also takes over blocking the twelve adoption tasks.

## Why that answer

The bug: `runRepoSetup` reads directories from the handler's `Args` field. In go-cliutil that field is `os.Args[1:]`, command words and flags included, so `gomion repo setup --check` runs `git rev-parse` in `./repo`, `./setup` and `./--check` and fails in every form. The command declares an `ArgDef` for `dir` and never reads it.

The "several dirs in one run" line came from E-2454's plan. Mike approved that plan without grasping every line, because the volume of generated planning text makes line-by-line review impossible. Nothing ever needed multiple directories: E-2454's 14-repo dry run loops in Go and calls `RunRepoSetup` once per repo, and each adoption task runs inside one repo. Mike's verdict: this is the recurring pattern of sessions adding requirements nobody asked for, and the unneeded feature cost a whole brainstorm. Recorded as a lesson.

## What was settled about terminology

Mike is right and the session was wrong: in POSIX usage, arguments include flags. `Args` is the umbrella term; positionals or operands is the narrow one. The session's "Args means my positionals" reading is Cobra-shaped training bias, and it is the bias that produced the bug. Recorded as a lesson.

What survives the correction: go-cliutil's handler `Args` also holds the command words, so it is argv minus the program name, which only `help` wants. Mike's instinct is three narrowly named things for a handler: the raw vector, the parameters after the command words, and the positionals alone, with flags already typed through FlagDef pointers. That belongs to go-cliutil.

## go-cliutil defects found on the way

- `CmdRunnerArgs.Args` has no doc comment saying what it holds.
- `AssignArgs` copies positional i into `ArgDefs[i].String` and discards the slice, so no variadic tail is possible.
- A positional beyond the declared `ArgDef`s is silently dropped, not rejected.
- `ArgDef.Default` is never applied; only `FlagDef.Default` is.
- Mike believes flags cannot appear in any position, as they can with Python's click.
- Mike calls the help system very inadequate.

Backward compatibility is not a concern: go-cliutil is pre-1.0 and Mike describes its architecture as best effort at the time, built to replace Cobra's weak typing and tight coupling with a RegisterCommand model. All of this goes to two go-cliutil brainstorms, not into this task.

## Testing

The failure was a seam failure. gompkg's business logic was unit-tested; `gommod/gomcmds/` has no tests at all, so the wiring from parsed command line to handler is untested for every gomion command. E-2454 recorded that the commands had never run as a binary, and Mike accepted the deferral on the promise that the first adoption task would exercise the CLI. The lesson is that a deferral like that should come with a seam test, not a promise.

The fix: every gomion command gets at least one test that drives a realistic command line through `cliutil.CmdRunner` (ParseCmd then RunCmd) and asserts what the handler received. Not end-to-end business logic, which gompkg covers. E-2540 adds the first one for `repo setup --check` on a fixture repo. A CmdRunner test helper in go-cliutil, so consumers write the table and not the harness, is in E-2544's scope.

## New findings about the command itself

Mike raised two things the command does that are wrong for a general-purpose tool: it hardcodes Go 1.27 as the minimum (what about 1.28, what about a user pinning 1.26) and it imposes two fixed workflow templates with no knobs (what about a user who dislikes them). Both encode Mike's go-pkgs policy as if universal. Filed as gomion brainstorm E-2543.

## Decisions

None filed. The one-directory choice is E-2540's implementation; the scope-creep finding is a lesson, not a decision.

## Follow-ups spawned

- E-2540 (gomion, bugfix, urgent): read one directory from the ArgDef; drop repeatable wording; seam test through CmdRunner. Blocks E-2464 to E-2478.
- E-2543 (gomion, brainstorm): how repo setup takes its Go version and workflow policy from the user.
- E-2544 (go-cliutil, brainstorm): what a handler receives as input: raw vector, parameters, positionals, variadic tail, extra-positional rejection, ArgDef defaults, flag order, test helper.
- E-2541 (go-cliutil, brainstorm): the help system.
- E-2542 (endless, todo): a project status (active, inactive, archived) that sessions respect when citing projects.

## Lessons recorded

Two, in gomion's .endless/LESSONS.md: do not add requirements nobody asked for, and a plan line Mike approved is not consent; in Mike's code, Args means the raw argument vector including flags.

## Added after the synthesis: one positional per command

Mike set a go-cliutil invariant: a command takes at most one positional argument, either a scalar or a variadic tail, never two or more distinct positionals. Extra values of other kinds are flags. His reason: multiple positionals make command evolution very difficult, since adding, reordering or removing one silently changes what every caller means, while flags are named and order-free. He named the shape to avoid, `task plan approve <task_id> <plan_item_no...>`, and the shape he wants, `task plan approve <task_id> --items <plan_item_no...>`. Filed as a go-cliutil decision linked to E-2544, which it simplifies: a command declares at most one ArgDef, so the handler's positional input is one value or one tail. The Endless example is Endless's own command, not go-cliutil's; Mike expressed a preference about it but did not ask for a change, so no Endless task is filed.
