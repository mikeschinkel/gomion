Planned with Mike in the E-2546 session, 2026-11-12.

**Overlap with E-2540.** E-2540's settled list already said RunCLI takes the args and a RunCLIArgs struct carrying the StdIO and the config dirs provider, and its branch carries Mike's first cut, `RunCLI(args []string, io dt.StdIO)`. Two options: (A) this task goes first and E-2540 rebases, at the cost of one conflicting commit on E-2540's branch; (B) fold this task into E-2540, at the cost that the plumbing waits for everything E-2540 waits on (go-dt, go-cliutil, go-cfgstore, go-fsfix, go-gitutil). Mike chose A. The link to E-2540 flips from "should follow" to "should precede".

**What actually reads the real user config dir.** Only root config load and save (gomcfg) and gompkg.ProjectConfigFilepath, which ignores its argument and resolves from the current directory (a bug fixed here). The gompkg sites that hand-build a DirsProvider pin it at a specific repo or module directory under inspection; tests control those with temp dirs already. The original description's "pass that one provider through gompkg" was therefore wrong and is dropped; those sites are left alone.

**Exit code.** Returning it instead of exiting is what lets a test call RunCLI in-process; E-2540 settled the same thing on 2026-11-02.

**Injected Writer (Mike, 2026-11-24).** The first P3 said the cliutil Writer is built from the StdIO, leaving tests no way to pass go-testutil's BufferedWriter. Options were: (A) RunCLIArgs gains an optional Writer beside IO; (B) Writer replaces IO, which would break -q/-v because main.go builds the Writer before flags are parsed; (C) IO only, so tests hand-check raw buffers. Mike chose A. Because gomion's Writer comes from cfgstore.CreateWriterLogger, WriterLoggerArgs needs a Writer field: E-2672.

**Applying -q/-v to an injected Writer.** cliutil.Writer has no way to change quiet or verbosity. Options: (A) mutating SetQuiet/SetVerbosity, which leave the cached V2()/V3()/Loud() Writers stale; (B) WithQuiet/WithVerbosity returning a new Writer over the same streams or buffers; (C) leave an injected Writer's settings alone. Mike chose B, with getters Quiet() and Verbosity(). BufferedWriter.SetVerbosity takes an int today.

**Log file.** CreateWriterLogger puts the log under CLIConfigDir(slug) with no provider, i.e. the real user config dir, and RunCLI sets TruncateLog, so an in-process test would empty gomion's real log. WriterLoggerArgs gains an optional DirsProvider (Mike, 2026-11-24: optional), also in E-2672.
