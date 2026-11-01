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
