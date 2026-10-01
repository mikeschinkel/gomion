# Design gomion's CLI for agent-driven dependency releases

A brainstorm; the deliverable is an outcome, not code.

## The problem

A Go module that imports sibling modules through local `replace` directives
cannot be built by anyone else until every dependency is committed, pushed and
tagged on its public remote, in dependency order (leaves first). The gomion TUI
lets a person walk that chain. An agent can now do most of the work, but it
needs commands that answer quickly and in machine-readable form.

## Questions to settle

1. Which commands, with what output: for example the modules in the chain in
   release order, each one's state (dirty, unpushed, untagged since change),
   and a proposed semver bump with its evidence.
2. How the bump is judged: exported API diff (`apidiff` or gorelease-style)
   for major/minor, anything else for patch. Where must a person confirm?
3. How the commands relate to the TUI: one shared engine, TUI and CLI as two
   front ends.
4. Output contract for agents (`--json`) and the refusal cases (a cycle, a
   dirty leaf, a missing remote).

## Inputs

- go-cfgstore's dependency-release task: its notes on what was done by hand
  are the first real case.
- The existing TUI code and gomion's command-layer design documents (read them
  before the planning-documents task deletes or moves them).

## Deliverable

An outcome with the command set, output contracts, bump rules, and the
implementation tasks to file once Mike accepts it.
