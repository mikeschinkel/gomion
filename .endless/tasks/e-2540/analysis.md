Planning with Mike, 2026-11-15 (from go-goutil E-2608's session).

**Where argument handling is fixed: wait for go-cliutil E-2544.** go-cliutil's CmdRunner strips the command words, parses flags anywhere, and assigns positionals in order to the declared ArgDef pointers, but never applies ArgDef.Default and silently drops positionals beyond the declared ArgDefs. Options were (A) compensate in gomion's handler, (B) a small go-cliutil bugfix first, (C) block on E-2544 and its implementation. Mike chose C: B implements something E-2544 will likely change, and fixing upstream dependencies before downstream ones is the priority, not landing sooner. E-2540's handler is written once, against the input design E-2544 settles, so the plan is written after E-2544 is decided.

**Decided without objection:**
- The branch drops 73ceaee (RunCLI's signature, now E-2555's) and is reset to main in place when work starts; no worktree is removed.
- E-2555 blocks E-2540 (was "should follow"): the end-to-end test calls RunCLI with RunCLIArgs.
- E-2568 keeps blocking E-2540: tests use go-fsfix's real git fixtures, not hand-rolled ones.
- Per ED-1650, command tests live in a new gommod/gomcmds/test/ module driving each command line through cliutil.CmdRunner; the one end-to-end test lives in the root test/ module; no *_test.go beside the code. A CmdRunner test helper, if any, is E-2544's.
- E-2540 was claimed by `claim --unattended`, which was the wrong route; it returns to revisit until its plan is written.
