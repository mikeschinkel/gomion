# E-2512 findings: what the bubbletea and ultraviolet forks change

Snapshot taken 2026-11-26. I read both forks without changing them (no fetch, commit or checkout). I read upstream through `gh`.

## Headline

- **The bubbletea fork contributes nothing functional.** Its checkout sits on `main` (b427e77 = v2.0.2 + 8 chore/docs/deps commits, with no Go code outside examples/tutorials changed since v2.0.2). The `WithoutCaps()` work lives on a branch that **is not checked out**. So gomion's `replace charm.land/bubbletea/v2 => ../../go-3rd-party/bubbletea` builds what amounts to v2.0.2.
- **The ultraviolet fork is the only one that changes behavior.** Its checkout sits on `feat/jediterm-autodetect`, which removes CBT from the xterm capability set when it detects JediTerm. gomion's JediTerm rendering fix comes from this commit alone. The commented-out `tea.WithoutCaps(uv.CapCBT)` block in `gommod/gomtui/tui.go` (grep `WithoutCaps`) plays no part.
- **No upstream release addresses any of the differences.** All three of Mike's PRs are still open and unmerged. The ultraviolet maintainer (aymanbagabas) declined the auto-detect approach on #101 ("should be fixed upstream so that we're not stacking exceptions"). He then opened JetBrains/jediterm#331 to add CBT/CHT support to JediTerm. That PR has been open and unreviewed since 2026-04-14; his last ping was 2026-07-16.

## Newest upstream releases

- **bubbletea:** v2.2.0, released 2026-11-26 (the "new release"). Before it came v2.1.3 (11-25), v2.1.2 (11-18), v2.1.1 (10-28), v2.1.0 (10-08) and v2.0.3–v2.0.10. v2.2.0 requires `go 1.26.0`, `x/ansi v0.12.0` and `ultraviolet v0.0.0-20261008173134-6b8d4baf91b4`.
- **ultraviolet:** has **no releases or tags**, so only pseudo-versions exist. Newest main is `8ed499892fb4` (2026-11-25). gomion pins `v0.0.0-20260223171050-89c142e4aa73`.
- None of the release notes from v2.0.3 through v2.2.0 mention CBT, capabilities, JediTerm or JetBrains. Upstream ultraviolet `main` still has the same `xtermCaps()` `default:` block (CBT enabled for `xterm-*`), with no `DisableCaps`, no exported `Cap*` constants and no JediTerm check.

## bubbletea fork (`../go-3rd-party/bubbletea` (sibling of the gomion checkout))

Remotes: `origin` = charmbracelet/bubbletea, `fork` = mikeschinkel/bubbletea. The checked-out branch is `main` = `origin/main` (b427e77), so `git log origin/main..HEAD` is empty.

| # | Difference | What it does | What depends on it | Upstream | Addressed in v2.2.0? |
|---|---|---|---|---|---|
| B1 | Uncommitted: `go.mod`/`go.sum` bump `clipperhouse/uax29/v2` 2.5.0→2.7.0 and `x/sync` 0.19.0→0.20.0 | Indirect dep bumps, probably left behind by a `go mod tidy` | Nothing. gomion's own go.mod resolves these through MVS anyway | Not a PR. Upstream has since bumped deps further | Fully (v2.2.0 needs newer versions still) |
| B2 | Uncommitted: `examples/go.mod`/`.sum` bump `x/sync`; `tutorials/go.mod`/`.sum` move to `go 1.25.0`, drop `toolchain`, bump colorprofile, uax29, x/sync and x/sys | Tidy left-overs in example/tutorial modules | Nothing (separate modules, never built by gomion) | n/a | n/a |
| B3 | Uncommitted, staged: `PR.md` | Draft body for the `WithoutCaps` PR | Nothing | Submitted as [bubbletea#1641](https://github.com/charmbracelet/bubbletea/pull/1641). **Open**, no reviews, now `CONFLICTING` with main | Not addressed |
| B4 | Branch `feat/without-caps` (9caee1b, pushed to `fork`, **not checked out**): `WithoutCaps(...uv.Capability)` ProgramOption plus a `disabledCaps` field on `Program` and `cursedRenderer.setDisabledCaps()`, re-applied on `reset()` (+43 lines: options.go, options_test.go, cursed_renderer.go, tea.go) | Lets an app turn off chosen terminal caps (e.g. CBT) | **Nothing live.** Only the commented-out block in `gommod/gomtui/tui.go` (grep `WithoutCaps`) would use it, and it would not compile against the checked-out fork. It also needs ultraviolet's `DisableCaps`/`CapCBT` (U4) | [bubbletea#1641](https://github.com/charmbracelet/bubbletea/pull/1641), open. It depends on [ultraviolet#100](https://github.com/charmbracelet/ultraviolet/pull/100), also open | Not addressed |

## ultraviolet fork (`../go-3rd-party/ultraviolet`)

Remotes: `origin` = charmbracelet/ultraviolet, `fork` = mikeschinkel/ultraviolet. The checked-out branch is `feat/jediterm-autodetect`, one commit ahead of `origin/main` (b93f6a3, as of the last local fetch).

| # | Difference | What it does | What depends on it | Upstream | Addressed upstream? |
|---|---|---|---|---|---|
| U1 | **Local commit 28fb40b** "feat: auto-disable CBT for Goland's JediTerm" (`terminal_renderer.go` +29, `terminal_renderer_test.go` +86) | Adds `isJediTerm()`, which returns true when any of these holds: `TERMINAL_EMULATOR=JetBrains-JediTerm`, `__CFBundleIdentifier` starts with `com.jetbrains.`, `XPC_SERVICE_NAME` contains `com.jetbrains.`, or `TOOLBOX_VERSION` is set. When it returns true, `xtermCaps()` drops `capCBT` in the generic `xterm-*` case | **gomion's TUI rendering in GoLand/IntelliJ** (Terminal tool window and "Emulate terminal" Run/Debug, including Delve). Without it, CBT corrupts view transitions there. go-tealeaves does not use the fork. Its `tealayout/examples/multipane` works around the problem with `TERM=ansi` + `WithColorProfile(TrueColor)` when `teautils.IsJediTerm()` returns true | [ultraviolet#101](https://github.com/charmbracelet/ultraviolet/pull/101), **open**. The maintainer declined the approach in a comment (2026-04-06) and redirected the fix to [JetBrains/jediterm#331](https://github.com/JetBrains/jediterm/pull/331), which is open and unreviewed | **Not addressed** in ultraviolet main (8ed4998) or in bubbletea v2.2.0's pinned uv. Upstream xtermCaps' `default:` block is unchanged, so the 3-line patch would still apply |
| U2 | Uncommitted, staged: `PR.md` | Draft body for `DisableCaps` (U4) | Nothing | Submitted as [ultraviolet#100](https://github.com/charmbracelet/ultraviolet/pull/100). Open, no reviews or comments | Not addressed |
| U3 | Uncommitted, staged: `PR2.md` | Draft body for the JediTerm auto-detect (U1) | Nothing | Submitted as [ultraviolet#101](https://github.com/charmbracelet/ultraviolet/pull/101). Open, declined in a comment (see U1) | Not addressed |
| U4 | Branch `feat/disable-caps` (6bbd685, pushed to `fork`, **not checked out**, a sibling of U1 branched from `main`): new `disable_caps.go` exporting the `Capability` alias, the 10 `Cap*` constants and `(*TerminalRenderer).DisableCaps()`, plus the `UV_DISABLE_CAPS=CBT,REP` env var, applied in `NewTerminalRenderer()` (+174 lines) | Manual, per-cap opt-out for apps and end users | Nothing live. B4 needs it, and so would the commented-out `tui.go` block | [ultraviolet#100](https://github.com/charmbracelet/ultraviolet/pull/100), open, still MERGEABLE/CLEAN against main | Not addressed |
| U5 | Uncommitted: `examples/go.mod`/`.sum` move to `go 1.25.0` and bump colorprofile, uax29, x/sync and x/sys | Tidy left-overs in the examples module | Nothing | n/a | n/a |
| U6 | Untracked `.DS_Store` | macOS Finder junk | Nothing | n/a | n/a |

Because the uv fork's base is b93f6a3 rather than the pinned 89c142e, gomion also picks up two upstream commits through the fork: `0b88c25` (wait for the internal goroutine in StreamEvents) and dependabot bumps. Any upstream pseudo-version at or after b93f6a3 keeps them.

## A fork-free lever (an unverified lead, worth testing in E-2518)

Upstream ultraviolet only emits CBT when hard tabs are enabled (`relativeCursorMove` in `terminal_renderer.go`: `useTabs && s.tabs != nil && s.caps.Contains(capCBT)`). bubbletea enables hard tabs only when the TTY's output flags have `TABDLY == TAB0` (`termios_unix.go` `checkOptimizedMovements`). So setting TABDLY to TAB3 (tab expansion, macOS `OXTABS`) on the TTY before `tea.NewProgram` would, by reading the code, stop both HT and CBT on stock upstream, losing only the hard-tab cursor optimization rather than all of TrueColor. I have **not** tried this in JediTerm.

## Upstream versions gomion could require instead of the forks

I tested these by building `gommod` with `GOWORK=off` against scratch copies of go.mod (`-modfile`). I did not edit gomion's go.mod. A clean whole-module build is impossible right now for reasons unrelated to the forks: in-flight go-cliutil E-2648 removed `cliutil.GlobalOptionsGetter` and `ConfigFunc`/`ConfigArgs`, and go-tealeaves `tealayout/stack_layout_model.go` has uncommitted edits. With the forks, without them, and on v2.2.0, the build fails with the **same** errors, and the fork changes add no new ones. Because of that drift, gomtui itself could not be compiled in any of the three cases, so I checked API compatibility with `apidiff` instead.

| Option | Requires | Builds? | What breaks |
|---|---|---|---|
| **A. Drop both replaces, keep the current pins** (`bubbletea v2.0.2`, uv `89c142e`) | No go.mod change except removing the two `replace` lines (in gommod and the 7 test modules) | No new compile errors (same as baseline). bubbletea fork main has no Go code delta from v2.0.2 | **The JediTerm CBT fix goes away.** gomion's TUI renders view transitions incorrectly in the GoLand/IntelliJ terminal and in Run/Debug. Also loses upstream `0b88c25` (StreamEvents goroutine wait), which is minor. Misses the v2.1.1 resize vulnerability fix ([GHSA-qc58-pfg9-7pph](https://github.com/charmbracelet/bubbletea/security/advisories/GHSA-qc58-pfg9-7pph)) and the v2.1.3 >32-param escape-sequence panic fix |
| **B. Drop both replaces, require `bubbletea v2.2.0`** (pulls uv `6b8d4baf91b4`, `x/ansi v0.12.0`, colorprofile v0.4.3) | `go 1.26` (gomion is on 1.27, fine) | No new compile errors. `apidiff` v2.0.2→v2.2.0 shows only two incompatible changes, both constant renumberings (`KeyMediaRecord`, `MouseButton11`), and neither gomion nor go-tealeaves uses either. x/ansi v0.11.6→v0.12.0 shows no incompatible changes | Same JediTerm regression as A. go-tealeaves modules still require v2.0.0/v2.0.2, and MVS lifts them inside gomion. Published tealeaves would need a bump only to advertise v2.2.0 themselves. Gains the renderer fixes (v2.1.2 lists ~18) and the security fixes. Behavior changes to expect: the frame ticker stops when idle, and `Exec` clears the view first |
| **C. Drop only the bubbletea replace** (v2.0.2 or v2.2.0) and keep the uv replace | As A or B | With v2.0.2: as A. With v2.2.0: **does not compile.** Tested: bubbletea v2.2.0 needs `uv.ProgramState*`/`uv.ProgramStatusKind*`, which the March-based fork lacks | With v2.0.2, nothing extra breaks and the JediTerm fix stays, but gomion still cannot build from published modules because the uv `replace` remains. Moving to v2.2.0 this way means rebasing the uv fork onto upstream main first. U1's 3-line `xtermCaps` patch still applies to upstream's unchanged `default:` block |

Choosing among these is E-2518's job. This task does not decide it.

## Addendum: #101's merge conflict

#101 shows `CONFLICTING` because upstream added `resetTouched()` directly after `xtermCaps()` in `terminal_renderer.go`, the same spot where #101 adds `isJediTerm()`. Both sides also add an import (`os` vs `unicode/utf8`). The fix is to keep both functions and both imports. I reproduced it in a scratch clone: after rebasing onto upstream main and keeping both sides, `go test ./...` passes. #100 has no conflicts.

## Addendum: after the uv fork was rebased (2026-11-26)

Mike rebased `feat/jediterm-autodetect` onto upstream main 8ed4998 (it is now 6e64791). gomion builds against that checkout through its `replace`, and with gomion's current pins (`bubbletea v2.0.2`, `x/ansi v0.11.6`) **ultraviolet no longer compiles**. `uv.go` needs `ansi.ProgramState*`/`ansi.ProgramStatusKind*`, which first appear in x/ansi v0.12.0. With `bubbletea v2.2.0` (which brings in x/ansi v0.12.0) plus the rebased uv fork, bubbletea and ultraviolet compile. So once the fork is rebased, gomion has to move to bubbletea v2.2.0, or at least x/ansi v0.12.0. The bubbletea `replace` adds nothing and can go.

Mike's decision (2026-11-26): keep the uv fork. The hard-tab workaround was rejected as fragile complexity, adopted only to avoid maintaining a trivial fork.
