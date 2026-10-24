Gomion was started as a TUI to help with releasing Go modules, and it is unfinished. With an
AI agent in the loop, a CLI that Endless (and agents) can call may be the more useful shape.
Examples of what it could answer or do:
- Which module to commit, land or tag next.
- Remove cross-project replace directives for publishing, and restore them for development.
- Report a compatibility verdict and a suggested next version under the pre-1.0 rule 0.X.Y
  (X breaking, Y not), using Gomion's existing AST tooling.

Endless would turn the CLI's output into tasks.

This brainstorm comes after E-2433 (Endless: decide how Endless manages Go module
dependencies) and takes its outcome as its requirements. Plan it once E-2433 is complete,
starting with a review of Gomion's current code and commands.
