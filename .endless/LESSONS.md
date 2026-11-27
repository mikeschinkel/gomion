# Lessons Learned

A capture log of corrections, newest last. Entries are appended by
`endless lesson write`, which commits this file on the main checkout as it
writes — so recording a lesson never waits on a task landing, and never
dirties a worktree.

## Format

```
### [YYYY-MM-DD] One-line summary
<the lesson — what went wrong, why, and the rule that replaces it>
- **Project**: <project>
```

---

## Entries

### [2026-11-01] Hand over verify only when it can pass
On E-2501 I handed Mike 'esu && endless task verify E-2501' while I knew it would fail until go-cfgstore's E-2352 landed, with a caveat saying so. He ran it anyway. Mike: 'You should have NOT given me the verify script UNTIL is was ready to verify. You just wasted a lot of time for me.' Why: a verify command reads as 'run this now'; a caveat does not stop it costing him a run. Scope: said about E-2501.
- **Project**: gomion

### [2026-11-01] Fix the red suite instead of offering option menus
On E-2501 the reconciliation flagged failures that predated the task. I wrote up three long options and called E-2377 'maybe' because another session had misfiled it. Mike: 'Your description and options are so very verbose. Let's make this simple. FIX EVERYTHING. SOONER THAN LATER.' He also had me fold the go 1.27 raise into the task, citing ED-1550, instead of filing it. Why: he wanted the suite green, not a menu, and the write-up was too long to read quickly. Scope: said about E-2501.
- **Project**: gomion

### [2026-11-01] File cross-project work as tasks in the other project
Work that would change another Endless project's repo is filed as a task in that project, so that a session for that project makes the change. The working task itself doesn't edit, commit or push in that repo. Origin: on 2026-10-28, while planning E-2454 (generate CI/Release workflows for 14 go-pkgs repos), Mike said the plan should not update repos for other projects, only file tasks in them. E-2454 was narrowed to building 'gomion repo setup' and filing one adoption task per project. On 2026-10-30 he confirmed this applies to cross-project work generally, not only E-2454. Why: each project, for example each go-pkgs repo, has its own sessions, in-flight work and landing. Committing into it from another project's task bypasses all of that. How to apply: when a task's plan reaches into another project's repo, make that part a task filed in the other project (blocked by this task when it depends on it), and ask Mike before filing anything he didn't ask for. Reading the other repo, or working on throwaway clones of it in a scratch directory (as E-2454's dry run did), is fine.
- **Project**: gomion

### [2026-11-01] Write verify suites as verify.toml, not verify.sh
Write Endless verification suites as .endless/tasks/e-NNNN/verify.toml ([[check]] entries). Don't write verify.sh. Why: on 2026-10-28, during E-2454 (go-pkgs CI/Release workflows), Mike said verify.sh is deprecated and verify.toml should be used for all future Endless verifications. The E-2454 spawn prompt still told the session to write verify.sh, and 'endless guide orchestration' still listed verify.sh as an equal alternative, so both of those sources were out of date. How to apply: follow this even when a spawn prompt or guide text names verify.sh. The handoff command is still 'esu && endless task verify E-NNNN'.
- **Project**: gomion

### [2026-11-01] lipgloss v2 Width/Height include borders and padding
Established 2026-03-18. In lipgloss v2, Width(w) and Height(h) are the TOTAL rendered size INCLUDING borders AND padding. Content area = Width - horizontalBorders - horizontalPadding. This differs from v1, where Width excluded borders. Verified in lipgloss v2 source (style.go lines 407-408: width -= horizontalBorderSize). Text wraps at Width - borders - padding (line 413: wrapAt := width - leftPadding - rightPadding). Common mistake: Width(contentWidth + padding) should be Width(contentWidth + padding + borders). With RoundedBorder + Padding(1): Width(content + 4) (borders=2 + padding=2).
- **Project**: gomion

### [2026-11-01] lipgloss v1.1.0 NoColor is a type
lipgloss.NoColor is a type (NoColor{}), not a value. Use a type assertion: _, isNoColor := style.GetForeground().(lipgloss.NoColor). GetForeground() returns the lipgloss.TerminalColor interface; compare with a type assertion, not !=.
- **Project**: gomion

### [2026-11-01] Every package needs its own doterr.go
Every package needs its own doterr.go copy. Use sed to change the package name when copying: sed 's/^package oldpkg$/package newpkg/' doterr.go > target/doterr.go. Always pair it with errors.go for sentinel errors.
- **Project**: gomion

### [2026-11-01] ClearPath style rules
goto end instead of early returns. Named return variables. No else statements. All variables declared before the first goto. No := after the first goto end. Only one end: label per function; no end: label if there is no goto end.
- **Project**: gomion

### [2026-11-01] Block assignment is per-line, non-negotiable
Per-line assignment is an ABSOLUTE requirement. NEVER propose per-block-only. BlockAssignment must store per-line data (LineGroupIDs []int), not just a single GroupID. Different lines within a single block CAN be assigned to different groups. This has been settled permanently. Do not re-raise.
- **Project**: gomion

### [2026-11-01] Single-character menu keys accept both cases
All single-character action/menu key bindings MUST accept both lowercase AND uppercase. Use the key.WithKeys("r", "R") pattern for all action keys. For intent keys use strings.ToUpper(): key.WithKeys(string(gomion.CommitIntent), strings.ToUpper(string(gomion.CommitIntent))). Exception: vim-style g/G (go-to-top/bottom), where case has distinct meaning. Exception: vim navigation keys j/k/h/l when used alongside arrow keys.
- **Project**: gomion

### [2026-11-01] Append new items to the end of ordered lists
When adding new items to ordered lists (TODO.md, ROADMAP.md, etc.), always append to the end; never insert before the last item. Respect chronological ordering.
- **Project**: gomion

### [2026-11-01] teastatus lives in go-tealeaves
Extracted to go-tealeaves 2026-02-23. Location: go-tealeaves/teastatus/ (imported as github.com/mikeschinkel/go-tealeaves/teastatus). Generic status bar component with no knowledge of gomion. The UIViewer interface has StatusMenuItems() and StatusIndicators() methods. AppModel builds status bar items by combining app-level and view-level items. The help visor system (KeyRegistry) is completely separate and unchanged.
- **Project**: gomion

### [2026-11-01] bubble* packages became go-tealeaves tea* packages
2026-02-23: all 7 bubble* packages were extracted from gommod/ to go-tealeaves/ as tea* packages. Mapping: bubbledd→teadd, bubbledep→teadep, bubblemodal→teamodal, bubblestatus→teastatus, bubbletextsel→teatextsel, bubbletree→teatree, bubbleutils→teautils. Import prefix: github.com/mikeschinkel/go-tealeaves/tea*. Local dev uses replace directives pointing to ../../go-pkgs/go-tealeaves/tea*.
- **Project**: gomion

### [2026-11-01] gomtui and gomcmds are thin layers over gompkg
Established 2026-03-02. gomtui and gomcmds are thin presentation layers over gompkg. Reason 1: CLI automation; all TUI functionality must be accessible via CLI for LLM/AI agents. Reason 2: a tmux-style command layer needs all functionality in gompkg. Hard line: gomtui must NOT call any functions/methods from gitutils or goutils. Case-by-case: gomtui may reference gitutils/goutils data types (structs, enums) for display. gomtui must NOT import gomcfg; config loading goes through gompkg.
- **Project**: gomion

### [2026-11-01] go-tealeaves v0.3.0 restructure plan
Planned 2026-03-02. Package renames: teadd→teadrpdwn, teadep→teadepview, teatextsel→teatxtsnip. Constructor renames: New()→NewGridModel(), NewModel()→NewDropdownModel(), etc. New teadiffr package for diff rendering. Theming system: teacolor, Palette, Theme, WithTheme(). Code audit: doterr, ClearPath, godoc, stability annotations. This gates gomion work: update imports once after v0.3.0, not before.
- **Project**: gomion

### [2026-11-01] Check go-tealeaves before writing custom UI
Established 2026-03-13. Before writing ANY modal, dialog, list or selector in gomtui, check go-tealeaves first. teamodal has ConfirmModel (OK/YesNo), ChoiceModel (2-5 options with hotkeys), ListModel[T] (scrollable CRUD list), ProgressModal. teautils has rendering helpers, theming, palette, RenderCenteredLine, ApplyBoxBorder, CenterModal. Only write custom code for genuinely novel patterns not covered by existing components. If cloning an existing gomtui modal as a template, STILL check whether that template should have been using teamodal.
- **Project**: gomion

### [2026-11-01] filepath.Rel returns . for identical paths
2026-03-17. filepath.Rel("/foo", "/foo") returns ".", NOT "". When checking whether a module is at the repo root, ALWAYS check BOTH == "" AND == ".". This was the root cause of the go-dt tree bug: "." bypassed the exclusion-pathspec branch, counting submodule commits as root commits. Any path comparison against "" to detect 'same directory' must also check ".".
- **Project**: gomion

### [2026-11-01] Bubble Tea v2 renderer leaves stale content across view changes
Established 2026-03-19. Bubble Tea v2's renderer does NOT fully clear stale content when transitioning between views with different widths. Symptom: borders/content from the previous view persist on screen even though View() returns correct output; resizing the terminal 'fixes' it because resize triggers a full repaint. Fix: return tea.ClearScreen() as a batched Cmd when transitioning between views (drilldown/drillup). tea.ClearScreen() returns a tea.Msg, so wrap it: func() tea.Msg { return tea.ClearScreen() }. Apply on ALL view transitions (DrillDownMsg, DrillUpMsg, breadcrumb navigation). Debugging lesson: if the string going into tea.NewView() is correct but the screen shows it wrong, suspect the differential renderer.
- **Project**: gomion

### [2026-11-01] Bubble Tea v2 mouse tracking is set on the View
Established 2026-03-19. v2 moved mouse tracking from program options to the View struct (declarative). Set view.MouseMode = tea.MouseModeAllMotion (every move) or tea.MouseModeCellMotion (drag only). tea.WithMouseAllMotion() / tea.WithMouseCellMotion() program options do NOT exist in v2. For debugging, switch to MouseModeCellMotion or comment out MouseMode to reduce noise.
- **Project**: gomion

### [2026-11-01] ModuleScope decides which module owns a path
Established 2026-03-17. gompkg/module_scope.go is the single source of truth for 'does path P belong to module M?'. Use FSScopeSource (filesystem walk) for dirty checks; GraphScopeSource misses physical submodules not in the dependency graph. CommitsSinceTag pathspecs need BOTH a positive pathspec AND :! exclusions for nested submodules.
- **Project**: gomion

### [2026-11-01] Check task show --plan after a plan update from a worktree
On 2026-10-28 (E-2454), 'endless task update E-2454 --plan-file …' run from the worktree printed '✓ Wrote plan' and committed the plan.md mirror on main, then failed with 'Not in a registered project directory'. The database plan stayed the old placeholder. I asked Mike to approve the plan without noticing, and he caught that the stored plan was still the placeholder. --items-file from the worktree did work. Running the same command from gomion's main checkout stored the plan. Why: a success line followed by an error is easy to misread as success, and Mike reviews the stored plan, not my local file. How to apply: after any plan/items update, confirm with 'endless task show <id> --plan' before asking for approval. If the update errors, retry it from the main checkout directory.
- **Project**: gomion

### [2026-11-01] Gomion test strategy is bottom-up
Established 2026-03-02. Bottom-up test priority: C1 (gitutils + goutils in parallel) → C2 (gompkg + gomcmds in parallel) → C3 (gomtui). Standard Go testing only (no testify) in gomion. go-tealeaves uses 3-layer testing: Layer 1 (Update state), Layer 2 (View render), Layer 3 (teatest, disabled until v2).
- **Project**: gomion

### [2026-11-01] Do not add requirements nobody asked for; a plan line Mike approved is not consent
While planning gomion E-2454 (repo setup command), the session added 'several dirs can be given in one run' to the plan. Mike approved the plan without grasping every line, because the volume of generated planning text makes line-by-line review impossible. Nothing ever needed multiple dirs: the dry run and all twelve adoption tasks run one repo at a time. The unneeded feature produced the bug that E-2534 exists to settle and cost a whole brainstorm. Mike: 'you add in requirements that are never needed', 'SEE HOW MUCH TIME WE HAVE WASTED ON THIS nice-to-have ALREADY'. Apply: put in a plan only what the task or Mike asked for. If a nice-to-have seems worth it, name it as a question for Mike, not as a plan line. Treat Mike's plan approval as approval of the ask, not as a request for every line the session wrote.
- **Project**: gomion

### [2026-11-01] In Mike's code, Args means the raw argument vector including flags, not positionals only
In gomion E-2534 the session argued that a handler field named Args 'reads as my arguments' and should hold only positional values, not flags. Mike checked with another model and the POSIX/argv usage: Args is the umbrella term for everything after the executable, flags included; 'positionals' or 'operands' is the narrow term. The session's reading was training bias from Cobra/Clap style APIs, not a standard, and the session had written a bug on that assumption in E-2454. Apply: in go-cliutil and Mike's other packages, read Args as the raw vector unless the type's doc says otherwise. When a slice's exact contents matter, check what fills it before reading from it, and name narrow slices with narrow words (positionals, operands, flags) rather than arguing about what Args should mean.
- **Project**: gomion

### [2026-11-02] Reusable packages come before finishing the task; test helpers that touch git or fixtures belong in go-gitutil, go-fsfix or go-testutil
In gomion E-2540 planning (2026-11-02) Mike found the fixture helper the E-2454 session wrote into gompkg's test file (runGit, newFixtureRepo, writeFixtureFile): 'adhoc code you wrote just to complete a task without any concern for long term usability'. In his architecture git behaviour belongs in a git utility package, test aspects in go-testutil, and fixture creation in go-fsfix. He wants the opposite of the session's usual inclination: pull back and build the reusable functionality first, even when that means a series of brainstorms across projects, rather than finishing the task sooner. Apply: before writing a helper in a test file, check go-fsfix, go-testutil and the git utility package; if the capability is missing there, propose adding it there and let Mike choose, instead of hand-rolling it locally.
- **Project**: gomion

### [2026-11-02] Mike's request overrides task scoping; never argue an out-of-scope line against something he asks for
In gomion E-2540 planning (2026-11-02) the session listed migrating gompkg's fixture helper to go-fsfix as out of scope; Mike: 'No: In scope', and 'if I say we address it THEN my request OVERRIDES task scoping. (ALWAYS, BTW.)'. A plan's exclusion lines and a task's scope are the session's proposal, not authority over Mike. Apply: when Mike asks for something a plan marked out of scope, do it or plan it; do not cite the exclusion back at him.
- **Project**: gomion

### [2026-11-02] No package-level mutable variables as test doubles, and do not mock git
In gomion E-2540 planning (2026-11-02) the session recommended a package-level function variable in gomcmds that tests swap for a recorder. Mike: 'A mutable package variable in production code makes A a non-starter, and mocking Git means we will absolutely miss edge cases such as permissions issues'. He chose running the real handler on a real fixture repo. Apply: in Mike's Go projects, do not propose swappable package variables as seams; inject through args structs or run the real thing on a fixture. Git in particular is exercised for real, with fixture repos, not doubled.
- **Project**: gomion

### [2026-11-02] Code Mike hands over as a starting point is incomplete, not buggy; do not call its gaps defects
On 2026-11-02 Mike moved his own partial StdIO edits onto task branches and the session described two nil dereferences in his go-cliutil writer.go as 'defects' and 'a defect in the edit'. Mike: 'I handed that code to you as incomplete for you to complete; bugs would imply we thought the code was finished; it never was.' Apply: when Mike hands over work in progress, describe what remains as the work to complete, not as bugs or defects; reserve those words for code that was believed finished.
- **Project**: gomion

### [2026-11-02] When Mike asks for exact code with file and line numbers, give the complete literal change, or put it in the task with a review gate
On 2026-11-02 Mike asked to see 'the code that will fix it, and what file:line(s) will hold the fix' for go-cliutil E-2550. The session gave a sketch with an elided literal ('...') and a description of three other edits by line number, and Mike said that was not the exact code he asked for. His alternative: update the task so it requires him to review and approve the code in its worktree before completion. Apply: 'exact code' means the full literal diff, every line, no elisions, with the file and line numbers it applies to; and when the code will be written by a task session, put that diff in the task plan and add an item that Mike reviews the code in the worktree before the task completes.
- **Project**: gomion

### [2026-11-03] Put gomion tests in test/ modules, not *_test.go beside the code
While deciding fixture requirements for E-2546, Mike pointed out that the eight in-package *_test.go files in gommod were all created by Claude in past sessions against his preference. His practice: all tests live in a test/ module with its own go.mod, black-box against the exported API, because testing unexported functionality is a sign of a bad package and because test dependencies (go-fsfix, go-testutil) then stay out of the library's go.mod. Where an unexported func genuinely must be tested, he uses a Go build tag to expose an exported wrapper rather than an in-package test. Apply this when adding tests to gomion or his other Go packages: write them in test/ and reach for a build-tagged wrapper, not package-internal tests, when the exported API is not enough.
- **Project**: gomion

### [2026-11-03] Go struct types follow New<Type>(params, <Type>Args) plus Initialize(params) error
While writing E-2548's open questions (go-gitutil operations), Claude framed where git creation operations live as a choice between package-level functions returning a Repo and methods on a hand-built Repo, and listed 'a Repo whose fields are unset' as a con. Mike pointed out that his Go packages have an established pattern: a New<Type>(params..., <Type>Args) constructor that does no I/O, followed by an Initialize(params...) error method that does. A constructed-but-not-initialized value is a normal state in that pattern, so operations that must run before a repository exists (init, clone) belong on the constructed value, and open-existing is Initialize. Apply this when designing types in go-gitutil, go-fsfix, go-cfgstore, go-cliutil or gomion: look for an existing New<Type>/Initialize pair before proposing constructors, and frame design options in terms of it.
- **Project**: gomion

### [2026-11-05] Graph intensity: all copies of an id draw alike
While planning E-2357 (session-status graph dimming) I kept the existing rule that a task id drawn a second time in the graph draws dim. Mike rejected it: a reader may see only one copy and get the wrong impression, so every copy of an id must draw the same, bright or dim as the task's own state dictates. Intensity in the graph means 'needs work' (bright) versus 'landed or handled elsewhere' (dim); repetition is not a reason to dim.
- **Project**: gomion

### [2026-11-05] Describe code behaviour in the user's terms, not the code's
While presenting E-2357's open questions I used the graph code's internal word 'seed' for the rows the session-status graph starts drawing from, and wrote 'keep dropping a landed own task' for 'the graph stops showing your own task once it lands'. Mike could not map either phrase to its meaning and called them obtuse. When describing behaviour to Mike, say what the user sees ('your own task disappears from the graph after it lands') rather than borrowing an identifier from the code, and define any code term I must use the first time. Mike also ruled on the substance: a session's own task is the 'You are here' pointer on a mall map; the graph never removes it, it only dims it when the task is terminal.
- **Project**: gomion

### [2026-11-12] A module requirement is not a compiled dependency
Planning E-2557 I listed as a con of moving all of goutils into one module that a consumer wanting go.mod parsing 'also gets x/tools, apidiff and runners that exec gopls and golangci-lint, and the gitutils import drags go-gitutil in'. Mike said that sounded wrong. It was overstated: Go links only the packages a consumer imports, and code that execs gopls or golangci-lint links nothing from them at all. The only real cost is extra require lines in the consumer's go.mod and go.sum. When weighing a package split, name the module-graph cost as that, and never count a runtime exec as a dependency.
- **Project**: gomion

### [2026-11-15] Verify suites are irrelevant when planning other tasks
While drafting E-2628's plan (replace gomion's Makefile with a justfile), I listed 'E-2610's verify suite is left alone' as a decision, because that suite checks make recipes. Mike said this is not relevant to E-2628: a verify suite is specific to its task and valid only while that task lands, so another task's plan never needs to mention it. What did matter was ordering: E-2610 should block E-2628, and I recorded that dependency.
- **Project**: gomion

### [2026-11-16] A .gitignore entry does not stop a stray binary appearing
In gomion (session for E-2610), a stray 'cli' binary appeared in the repo root, built by a bare go build of cmd/gomion, whose module path is .../gomion/cli. I suggested adding /cli to .gitignore so it would stop showing up. Mike pointed out that a .gitignore entry would not stop it showing up: it only hides the file from git status, and the binary still lands on disk. Fix the cause (here, the module path that names the binary 'cli'), not just git's view of it.
- **Project**: gomion

### [2026-11-16] Don't explain git basics back to Mike when he raises an architecture concern
In gomion (session for E-2610), Mike asked whether removing a large binary from history with git filter-repo exposed a big issue in Endless's architecture, since every later SHA changes. I answered by telling him rewriting is always possible and that SHA changes are how git works, not an Endless problem. He already knew both; his concern was that a rewrite could corrupt Endless with no way to recover. Answer the concern he raised, at his level, and don't restate fundamentals or reframe his question as one he wasn't asking.
- **Project**: gomion

### [2026-11-24] When planning a test seam, check go-testutil for an existing test double before specifying only raw streams
Planning E-2555 (RunCLI takes RunCLIArgs), I wrote P3 as 'the cliutil Writer is created with that StdIO', so the only way a test could capture output was by handing in a StdIO over buffers. Mike pointed out that go-testutil already has BufferedWriter (buffered_writer.go in github.com/mikeschinkel/go-testutil), a cliutil.Writer built for tests, and the plan ignored injecting it directly. Why it matters: a seam that only accepts the lowest-level input makes tests rebuild assertions that a house test double already provides. Next time I plan an injection point, I'll look in go-testutil (and the other go-pkgs) for a test double of the interface involved, and offer injecting it as an option.
- **Project**: gomion

### [2026-11-25] Being blocked by another task is not a con of a plan option
Planning E-2672 (go-cfgstore WriterLoggerArgs gaining Writer and DirsProvider), I listed 'blocked by E-2673' as a con of one option and 'does not depend on E-2673' as a pro of another. Mike: he has never told me that a less-than-optimal design is better if it avoids a blocker, and I should not assume it as a general concern. Waiting on another task is sequencing, not a cost of the design. Next time, compare options on what the result costs, and leave dependencies out of the pros and cons unless Mike says timing matters for that task.
- **Project**: gomion

### [2026-11-25] When every option has a significant con, reframe the question instead of presenting it
Planning E-2672, I asked what CreateWriterLogger should do with IO, Quiet and Verbosity when a Writer is supplied, and every option had a real con. One con, 'Quiet: false cannot be told apart from not set', showed the actual problem: WriterLoggerArgs represents Quiet wrongly. Mike: options that all carry significant cons mean we are asking the wrong question. Next time, when each option pays a real cost, look for the modelling flaw the cons point at and ask about that.
- **Project**: gomion

### [2026-11-25] Don't invent a requirement from an ambiguous phrase; ask what it means
Planning E-2672 and E-2555 (go-cfgstore WriterLoggerArgs and gomion RunCLI), Mike said 'Let's not leave a replace land mine; lets establish blockers as needed.' I read it as 'gomion must keep compiling between the landings of dependent tasks', reversed the E-2673/E-2674 order on that basis, and offered options built on it. Mike had never given that requirement; the land mine was the replace directive itself, which lets gomion silently build against unreleased local code. When a short instruction can mean more than one thing, ask which, rather than acting on a requirement I supplied.
- **Project**: gomion

### [2026-11-25] An accepted decision outranks older CLAUDE.md text; check decisions before citing a project rule
Planning E-2672, I called removing gomion's replace directives a con because it 'goes against gomion's own rule that in-flux dependencies use replace directives', citing CLAUDE.md text from 2025-11-29. ED-1639 (accepted 2026-10-27) says publishable Go modules require siblings by published version and carry no replace directive, with local development through an uncommitted go.work. Mike: that CLAUDE.md text is obsolete legacy from before he learned the problems with replace directives. Before citing a project rule as a cost, search the accepted decisions (endless decision list --all) for one that covers it, and treat the newer decision as authority.
- **Project**: gomion

### [2026-11-26] Needs-plan options must show code, not describe it
In E-2651's /needs-plan (gomion's move to go-cliutil v0.6.0), I described Q4's options for gomion's ConfigFunc in prose and claimed a con of 'about 10 lines of gomion code' without showing them. Mike: 'I do not understand the cons of option B nor the 10 lines... I need to see the code.' When an option is a code shape, show the code for each option in the question, so he can judge the cost himself rather than take my word for it.
- **Project**: gomion

### [2026-11-26] Plan detail looked like a regression; Mike preferred the app-specific fix
In E-2651 (gomion move to go-cliutil v0.6.0) I flagged that cfgstore.CLIConfigArgs{} also loads <cwd>/.gomion/config.json, the RepoConfigV1 file, and that RootConfigV1.Merge returning the project copy would swap the user's scan_dirs for empty ones. I recommended loading the CLI dir only and argued a custom Merge would 'only ever merge an empty value'. Mike called that much ado about nothing: go-cfgstore's Merge hook exists so the app resolves such conflicts, and a Merge that keeps the CLI value when the project's is empty is the correct, simple fix. When a go-cfgstore load misbehaves, fix it in the app's RootConfig.Merge before narrowing which dirs load.
- **Project**: gomion

### [2026-11-26] Verify a claimed build break in the real checkout before reporting it
While researching E-2512 (bubbletea/ultraviolet forks), I told Mike that rebasing the ultraviolet fork broke gomion's build at its current pins, and filed E-2683 as a bugfix in phase now on that basis. The claim came only from a scratch -modfile copy of go.mod, which for an untracked reason stayed on x/ansi v0.11.6. The real checkout's MVS selected v0.11.9 (required by the rebased fork) and built fine. Mike's question about whether E-2683 belonged in 'later' surfaced the error. Lesson: a scratch-modfile build is a proxy. Before telling Mike something is broken, and especially before that claim sets a task's urgency or type, reproduce it in the real checkout (go build there, or go list -m to confirm the selected versions).
- **Project**: gomion

### [2026-11-26] Put narrow-domain diagnostic knowledge in code comments at the point of failure, not CLAUDE.md
In E-2512/E-2683 (JediTerm CBT rendering fix in gomion's TUI), I proposed a CLAUDE.md entry so a future session wouldn't spend a day rediscovering the fix. Mike rejected it: CLAUDE.md loads into every session, and most sessions have nothing to do with the TUI. Instead, leave symptom-first comments (using the words someone would search for) where a diagnosis or a change has to pass: the program setup, the go.mod replace line, the trace/logging hook. Back them with a guard test whose failure message names the fix.
- **Project**: gomion

### [2026-11-26] Freeing a standard shortcut is a cost, not a benefit
In E-2651 (gomion on go-cliutil v0.6.0) I said omitting the unused --force and --timeout globals 'frees -f and -t for commands'. Mike pointed out that gomion commands will likely need force/timeout later, and then a command that took -f or -t for something else would make those letters nonstandard. Conventional shortcuts like -f (force), -t (timeout) and -n (dry-run) carry meaning users already know; treat reusing them for anything else as a cost, and keep them reserved for their usual meaning even when the flag itself is omitted.
- **Project**: gomion

### [2026-11-26] A task owns making its own land possible
In E-2651, endless worktree land failed because main had an uncommitted edit to gommod/gomcmds/repo_cmd.go. I said the edit wasn't mine and told Mike how he could clear it. Mike: it's the task's responsibility to make sure it can land. That means reporting the dirty main, showing exactly what the change is, and proposing a resolution, instead of handing the problem back. Before a handoff, check main for uncommitted changes to files the branch touches, and bring a concrete proposal.
- **Project**: gomion
