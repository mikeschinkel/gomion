Planned with Mike in the E-2546 session, 2026-11-12.

**Overlap with E-2540.** E-2540's settled list already said RunCLI takes the args and a RunCLIArgs struct carrying the StdIO and the config dirs provider, and its branch carries Mike's first cut, `RunCLI(args []string, io dt.StdIO)`. Two options: (A) this task goes first and E-2540 rebases, at the cost of one conflicting commit on E-2540's branch; (B) fold this task into E-2540, at the cost that the plumbing waits for everything E-2540 waits on (go-dt, go-cliutil, go-cfgstore, go-fsfix, go-gitutil). Mike chose A. The link to E-2540 flips from "should follow" to "should precede".

**What actually reads the real user config dir.** Only root config load and save (gomcfg) and gompkg.ProjectConfigFilepath, which ignores its argument and resolves from the current directory (a bug fixed here). The gompkg sites that hand-build a DirsProvider pin it at a specific repo or module directory under inspection; tests control those with temp dirs already. The original description's "pass that one provider through gompkg" was therefore wrong and is dropped; those sites are left alone.

**Exit code.** Returning it instead of exiting is what lets a test call RunCLI in-process; E-2540 settled the same thing on 2026-11-02.
