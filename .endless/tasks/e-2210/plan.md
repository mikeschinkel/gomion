# Bring gomion up to current Endless usage

gomion was registered with Endless long ago and has been on hold since. Same
job as go-cfgstore's onboarding task: anything Endless should have provided is
filed in `endless`, not patched around here.

1. Run `endless guide` from the repo. Compare `.endless/` (config.json,
   db-ledger, sessions, templates) and CLAUDE.md with what a current project
   needs. Remove what Endless no longer uses (check `.endless/sessions` and
   `.endless/templates` against current Endless before deleting either).
2. Review gomion's 11 existing tasks: still valid, plans current, phases right.
   Mark obsolete ones with a reason.
3. Exercise claim, work and land on a throwaway task in this repo (Makefile,
   go.work), and file every gap in `endless`.
4. Leave the legacy planning documents alone; they have their own task.
