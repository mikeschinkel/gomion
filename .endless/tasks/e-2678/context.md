Filed from the E-2628 session, 2026-11-26, at Mike's request, while planning E-2672 (go-cfgstore WriterLoggerArgs) and E-2555 (RunCLI takes RunCLIArgs).

How it works today: gomion's go.mod files carry 209 replace directives pointing at the local go-pkgs checkouts (../../go-pkgs relative to gommod): gommod 24, test 27, cmd/gomion 5, and 25-26 in each gommod/<pkg>/test module. So gomion builds against whatever is on disk in those checkouts, released or not; go-cfgstore alone is 86 commits past its v0.4.1 tag, which is what gommod's require line names.

Why it matters: ED-1639 (accepted 2026-10-27) says publishable Go modules require siblings by a published version and carry no replace directive, with local development through an uncommitted go.work and CI under GOWORK=off. A module nobody else requires (a test module) may keep one replace pointing at the module it tests. Mike, 2026-11-25: dependent work across go-pkgs and gomion is sequenced with blockers on tagged releases, not by gomion silently building against unreleased local code; the replaces are the land mine.

Stale guidance: gomion's CLAUDE.md still says go.work alone is insufficient and that you MUST use replace directives ("Critical Reality", and "When In-flux, use via replace directive" under Key Dependencies). That text dates from 2025-11-29, before ED-1639, and is obsolete (Mike, 2026-11-25).
