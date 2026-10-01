# Turn gomion's planning documents into tasks

The repo root holds pre-Endless planning files: PLAN.md, TODO.md, BUGS.md,
ROADMAP.md, DONE.md, CHARM_V1_PLAN.md, CHARM_V2_PLAN.md, COMMAND_LAYER_PLAN.md,
COMPANION_MODULE_PLAN.md, GOMION_TUI_COMMAND_LAYER_DESIGN_BRIEF.md,
CODE_ANALYSIS_AND_FIX.md, MOVE_TO_ERRORS.GO.md (and similar).

1. Classify each file: a to-do list (becomes tasks), a design record (moves to
   `adrs/` or `docs/`), history (DONE.md: delete, since git keeps it), or
   stale (delete, with the reason in the commit message).
2. For to-dos: check each item against the code and the existing tasks, then
   file what is still wanted, grouped by root cause. Lean toward fewer tasks.
3. Show Mike the proposed classification and task list before filing or
   deleting anything.
4. Delete the converted files in a commit that names the filed task ids.
