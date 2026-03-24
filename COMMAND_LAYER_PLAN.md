# Plan: tmux-Like Command Layer for Gomion TUI

## Context

Gomion's TUI currently has all keybindings hardcoded in `Default*KeyMap()` factory functions with no user configuration. As feature surface grows, this creates: keybinding overload, zero discoverability beyond the help visor, no automation/scripting surface, and no path to LLM-AI interaction (which requires a text-based command interface).

This plan captures the design for a tmux-like command layer that makes **every action a named command**, with keybindings as shortcuts to commands. It introduces a `:` command prompt, a tmux-style config format, and a command dispatch architecture that replaces the current `key.Matches()` switch blocks.

**Timing**: Post-Bubble Tea v2 migration, post-MVP naming audit. This is a design document to revisit when ready to implement.

---

## Decisions Made

### DEC-1: Everything Is a Command
Every user-facing action becomes a named command. Keybindings are mappings from keys to command names. Pressing `r` and typing `:set-intent review` are equivalent paths to the same handler.

### DEC-2: Config Format — tmux-Style
Replace JSON config with a single tmux-style text format for all configuration (keybindings, settings, verification config, etc.). One format, one file per level.

- User-level: `~/.config/gomion/gomion.conf`
- Repo-level: `.gomion/gomion.conf`

go-cfgstore continues to manage file locations and layering order; parsing moves to a tmux-style parser.

### DEC-3: Config Verbs — `set` / `add` / `remove` / `bind` / `unbind`
```
set verification-timeout 10m          # scalar — replaces value
add scan-dir ~/Projects/go-pkgs       # collection — appends one item
remove scan-dir ~/Projects/old        # collection — removes one item
bind ? help                           # key → command mapping
bind -T file-intent c set-intent commit   # scoped binding
unbind -T file-intent x              # remove a binding
```

`add`/`remove` solve the multi-value problem cleanly and enable repo-level configs to extend user-level lists without replacing them.

### DEC-4: Nested Data — Block Syntax + Dot Notation
For **config files** (authoring), HCL-inspired block syntax:
```
companion-group {
    paths / cmd/acme/
    tag-with ""
}

verification-module "gommod/foo" {
    test-flags -count=1
    skip lint
}
```

For the **`:` prompt** (runtime), JQ-like dot notation for single-line commands:
```
:set verification.modules["gommod/foo"].skip ["lint"]
```

Both are complementary — blocks for files, dot-paths for interactive.

### DEC-5: Handler Env Type — `any` Core + Optional Generic Wrapper
The handler signature uses `any` for maximum simplicity:
```go
// teautils — core
type ActionHandler func(state any, args []string) tea.Cmd
```

An optional `TypedRegistry[S]` wrapper provides type safety with zero duplication:
```go
// teautils — optional typed layer
type TypedRegistry[S any] struct {
    inner *ActionRegistry
}

func (r *TypedRegistry[S]) Register(name string, h func(S, []string) tea.Cmd) {
    r.inner.Register(name, func(state any, args []string) tea.Cmd {
        return h(state.(S), args)
    })
}
```

Developer chooses: `any` with one cast per handler, or generics with no casts. Both coexist.

### DEC-6: Env Type Name — `ActionState`
The concrete type in gomtui that holds what command handlers need:
```go
type ActionState struct {
    Logger      *slog.Logger
    GoCtx       context.Context
    CurrentView UIViewer
    ViewStack   *ViewStack
    Engine      *gompkg.Engine
    Repo        *gitutils.Repo
    // ... fields TBD during implementation
}
```

Not `AppState` (conflicts with tea.Model as "the app state"), not `CommandContext` (conflicts with `context.Context`).

### DEC-7: Scoping — tmux Key Tables
Each UIViewer is a key table. Scoped bindings use `-T <table>`:
```
# Always active (app scope)
bind ? help
bind ctrl-r refresh

# Only in file-intent view
bind -T file-intent c set-intent commit
bind -T file-intent o set-intent omit
```

Table names correspond to `UISelector` constants: `commit-target`, `file-intent`, `batch-assignment`, `tagging`.

### DEC-8: Command Prompt — Overlay
The `:` prompt overlays the status bar area, pushing menu items aside but keeping right-side indicators visible. Status information remains accessible while typing commands.

### DEC-9: Repo-Level Config — No Keybinding Override
Repo-level `.gomion/gomion.conf` can set verification options, companion groups, etc. but CANNOT use `bind`/`unbind`. This prevents hostile repos from hijacking keybindings. Start restrictive; relax later if requested.

### DEC-10: Commit Plan State — Orthogonal
`commit-plan.json` is persistent machine-managed state, not user-authored config. Remains JSON, managed separately. Completely orthogonal to the command/config layer.

### DEC-11: teautils Boundary — Opt-In for Consumers
All command/action infrastructure lives in teautils (generic, reusable). go-tealeaves consumers who don't want commands simply never create an `ActionRegistry`. Existing `key.Binding` infrastructure remains usable standalone.

---

## Decisions Deferred

### DEF-1: Command Naming Convention
Deferred until post-MVP naming audit. Current `KeyIdentifier` names (`"app.help"`, `"file-intent.commit"`) may not be the right names. Need to audit all terms before publishing command names in a v1.0 release.

Preliminary direction: dotted names internally, flat human-friendly names for the `:` prompt (e.g., `:help` not `:app.help`), with aliases mapping between them. But this needs the naming audit first.

### DEF-2: Argument Parsing Richness
Deferred until we have a (mostly) complete list of commands and their required arguments. Start with minimal tokenization (split on spaces, quoted strings) for phase 1.

### DEF-3: Complete Command Inventory
Needs the naming audit. Preliminary inventory from current codebase:

**App-scope (always available):**
- help, quit, refresh, verify, view-verification

**Navigation (always available):**
- drill-down, drill-up/back, toggle-pane

**commit-target scope:**
- toggle-scope, select

**file-intent scope:**
- set-intent (with args: commit/omit/review/defer/split)
- toggle-expand, go-top, go-bottom

**batch-assignment scope:**
- assign-group, new-group, generate-message, edit-message, commit

**tagging scope (planned):**
- tag, push

### DEF-4: go-cfgstore Evolution
Depends on whether the tmux-style parser is generic enough to live in cfgstore. If yes, cfgstore evolves to support pluggable format parsers. If no, cfgstore handles only directory resolution and layering orchestration.

### DEF-5: Parser Approach
Hand-written recursive descent (~200-300 lines) vs parser generator (e.g., cznic/egg). The grammar is simple enough for hand-written, but a formal grammar definition could be valuable for documentation. Decide at implementation time.

---

## Problem Catalog

### Architecture
- **P-ARCH-1**: CommandInvoker methods → registered action handlers. The ~500-line `command_invoker.go` becomes naturally organized by the registry. Each method becomes a handler function.
- **P-ARCH-2**: `key.Matches()` switch blocks in every `Update()` → route through action dispatch. This is the biggest refactor — every view's `Update()` method changes.
- **P-ARCH-3**: KeyMeta/KeyRegistry evolve to include handler references, not just display metadata. KeyMeta gains an `ActionHandler` field (or the registry maps KeyIdentifier → handler separately).
- **P-ARCH-4**: teautils needs generic action infrastructure that's opt-in. Must not force command architecture on consumers who just want `key.Binding`.
- **P-ARCH-5**: Reconcile Charm's `key.Binding` with command dispatch. `key.Binding` still handles the key-matching; the result feeds into command lookup instead of inline action code.

### Config
- **P-CFG-1**: Parser for tmux-style `bind`/`unbind`/`set`/`add`/`remove` syntax + HCL-inspired block syntax.
- **P-CFG-2**: go-cfgstore role change — directory/layering management, not format parsing.
- **P-CFG-3**: Repo-level config restrictions enforcement (reject `bind`/`unbind` in repo configs).
- **P-CFG-4**: Nested structured data (companion groups, per-module verification) must work in tmux-style format via block syntax.
- **P-CFG-5**: Deterministic ordering — existing JSON map-based configs (like verification `modules` map) violate ordered-array convention. Fix during migration.

### UX
- **P-UX-1**: CommandPromptModel widget — text input, cursor, rendering as overlay in status area.
- **P-UX-2**: Tab completion for command names (phase 2).
- **P-UX-3**: Help visor must reflect custom bindings from config, not just hardcoded defaults.
- **P-UX-4**: Error feedback for unknown commands or wrong args in the `:` prompt.
- **P-UX-5**: Scope-aware command validation — reject commands that don't apply to the current view, with clear error message.

### Scoping
- **P-SCOPE-1**: Map all existing actions to scopes (app-global, per-view). Needs the naming audit.
- **P-SCOPE-2**: Precedence rules when app-scope and view-scope have the same command name.
- **P-SCOPE-3**: Commands that exist in multiple views with different semantics (e.g., `drill-down` means different things in different views — or does it?).

---

## Implementation Sequence (Rough)

These phases are sequential. Each builds on the previous.

### PHASE-0: Prerequisites
- Complete Bubble Tea v2 migration
- Complete MVP feature set
- Naming audit: review all KeyIdentifier names, UISelector names, message types, and settle on final command vocabulary

### PHASE-1: Action Registry in teautils
- Define `ActionHandler`, `ActionRegistry`, `TypedRegistry[S]` in teautils
- Define scope/table concept (`ActionScope` or similar)
- Keep `key.Binding` and `KeyMeta` working as-is — additive only
- Unit tests for registry, scoping, lookup

### PHASE-2: Command Dispatch in gomtui
- Define `ActionState` struct in gomtui
- Convert CommandInvoker methods to registered action handlers
- Refactor `AppModel.Update()` to route key events through action dispatch
- Refactor each view's `Update()` similarly
- All existing keybindings continue working — same behavior, different dispatch path
- This is the big refactor but has no user-visible behavior change

### PHASE-3: `:` Command Prompt
- Build `CommandPromptModel` in teautils (text input widget)
- Integrate into AppModel — `:` enters command mode, `Enter` dispatches, `Esc` cancels
- Overlay rendering in status bar area
- Command parsing (tokenize, lookup in registry, dispatch)
- Error display for unknown commands

### PHASE-4: tmux-Style Config Parser
- Design grammar for `set`/`add`/`remove`/`bind`/`unbind` + block syntax
- Implement parser (hand-written or generated — decide then)
- Config file loading: `~/.config/gomion/gomion.conf` and `.gomion/gomion.conf`
- Layering: user-level defaults, repo-level overrides (with bind/unbind restrictions)
- Migrate existing JSON config values to new format
- go-cfgstore integration (or separation) as appropriate

### PHASE-5: Help Visor + Status Bar Updates
- Help visor reads from action registry (reflecting custom bindings)
- Status bar reflects current scope's available commands
- `:help` command shows full command reference
- `:commands` lists available commands in current scope

### PHASE-6: Refinements (Post-Launch)
- Tab completion in command prompt
- Command history (up/down arrow in command mode)
- `:help <command>` for per-command help
- Macro support (record/replay command sequences)
- stdin command piping for automation/LLM-AI interaction

---

## Key Files That Will Change

### teautils (go-tealeaves)
- `key_registry.go` — evolves to include action handler references
- `key_identifier.go` — may evolve if naming convention changes
- NEW: `action_registry.go` — core `ActionHandler`, `ActionRegistry`, `TypedRegistry[S]`
- NEW: `action_scope.go` — scope/table management
- NEW: `command_prompt_model.go` — the `:` input widget
- NEW: `config_parser.go` — tmux-style config parser (or separate package)

### gomtui (gomion)
- `command_invoker.go` — methods become registered handlers, file may dissolve
- `app_model.go` — key dispatch refactored to use action registry
- `ui_viewer.go` — `GetKeyBindings()` may evolve or be supplemented
- `view_stack.go` — may gain scope-awareness
- Every `*_keymap.go` — become declarative binding configs instead of the source of truth
- Every `*_model.go` `Update()` method — key dispatch refactored

### Config (gomion)
- `gomcfg/` — parsers change from JSON to tmux-style (or new package)
- `~/.config/gomion/config.json` → `~/.config/gomion/gomion.conf`
- `.gomion/config.json` → `.gomion/gomion.conf`

---

## References

- ChatGPT design brief: `GOMION_TUI_COMMAND_LAYER_DESIGN_BRIEF.md`
- tmux key tables: `-T` flag for `bind-key`, scoped to named tables
- HCL block syntax: HashiCorp Configuration Language — inspiration for nested config
- cznic/egg parser generator: `https://gitlab.com/cznic/egg/` (option for config parser)
- Blog on parser generation: `https://modern-c.blogspot.com/2026/01/building-high-performance-json-parser.html`
