# Gomion **/ˈɡɒm.jən/**

> Multi-repo Go development tool that automates workflows, manages workspaces, and consolidates one-off utilities.

[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go)](https://go.dev/)

![Gomion Mascot](./assets/gomion-mascot.png)

## Status
Gomion is pre-alpha and is in active development as of Jan 2026.  IOW, it is not usable at this time, but will hopefully be usable soon.

---


## What is Gomion?

Gomion is a CLI tool that solves daily friction in Go development across multiple repositories and modules. It replaces repetitive Makefiles, manages multi-repo workflows where `go.work` alone isn't enough, and consolidates scattered tools into one discoverable place.

**Core Philosophy**: Orchestrate workflows that would otherwise require Makefiles or shell scripts. Don't duplicate what `go` already does well.

## How to Pronounce

**GOM‑yun** — Short "o" (as in _pom_) + _yun_. Two syllables, first stressed.

**Not** _go‑MY‑on_ or _GO‑mee‑on_.

## Why Gomion?

Multi-repo Go development has recurring pain points:

- **Multi-repo chaos**: `go.work` and `replace` directives drift out of sync
- **Makefile proliferation**: Every project has similar `test`, `lint`, `build` targets
- **Forgotten tools**: One-off utilities get lost and accidentally recreated
- **Workspace friction**: Constantly referencing paths across related projects

Gomion provides workspace-aware orchestration and tool consolidation.

## Current Status

🚧 **Early Development** (Dec 2025) — Core concepts established, initial features implemented.

## Key Concepts

### Workspaces

Logical groupings of related Go modules. Define once, work without constant path references.

### In-Flux State

A module is "in-flux" (not ready for release) if ANY of:
1. Dirty working tree (uncommitted/untracked changes)
2. Commits not tagged
3. Tags not pushed

**Normal during development** — Most modules are in-flux. The workflow systematically releases them one-by-one.

### Leaf Algorithm

Find which in-flux module can be released next:
- Among all in-flux modules, find one whose dependencies are all clean
- Release bottom-up through the dependency tree
- Repeat until nothing is in-flux

### Release Automation Goal

Automate the manual multi-repo release workflow:
1. Find in-flux modules → 2. Find the leaf → 3. Prepare for release (tidy, vet, lint, test) → 4. Commit → 5. Tag and release → 6. Repeat

## Design Principles

1. **Orchestration Over Duplication** — Don't replace `go` commands; orchestrate them
2. **One Source of Truth** — Discover from `go.mod`/`go.work`/git, don't duplicate
3. **Minimal Configuration** — Store only what can't be discovered
4. **Workspace Awareness** — Work on configured workspaces without constant paths

## Planned Features

- Workspace management and discovery (with TUI)
- Multi-repo testing, linting, building across dependency trees
- Dev mode toggling (`go.work` + `replace` directive management)
- Interactive commit workflow with AI-generated messages
- GitHub workflow integration and release automation
- GoReleaser integration for binary releases
- API stability management across modules
- ClearPath custom linter

See [ROADMAP.md](ROADMAP.md) for details.

## TUI Keyboard Shortcuts

The `gomion commit` command launches a TUI with three views for managing commits. Navigation flows: **Commit Targets → File Intent → Batch Assignment**.

### Global Keys

| Key | Action |
|-----|--------|
| `Esc` | Go back / Exit view |
| `Tab` | Cycle focus between panes |
| `?` | Show help |
| `q` | Quit application |

### 1. Commit Target View

Select which module to commit from the dependency tree.

| Key | Action |
|-----|--------|
| `↑/↓` or `k/j` | Navigate modules |
| `Enter` | Select module → File Intent view |
| `Esc` | Exit |

### 2. File Intent View

Assign intent to each changed file (commit, omit, ignore, exclude).

| Key | Action |
|-----|--------|
| `↑/↓` or `k/j` | Navigate files |
| `Tab` / `Shift+Tab` | Switch between tree and diff panes |
| `c` | Mark file for **commit** |
| `o` | **Omit** file from commit |
| `i` | Add to `.gitignore` |
| `x` | Add to `.git/info/exclude` |
| `r` | **Review commits** → Batch Assignment view |
| `Ctrl+S` | Save commit plan |
| `Alt+A` | Apply ignore/exclude patterns |
| `Esc` | Back to Commit Targets |

### 3. Batch Assignment View

Assign change blocks to commit groups (for splitting changes into multiple commits).

#### Navigation

| Key | Action |
|-----|--------|
| `Tab` | Cycle focus (tree ↔ code pane) |
| `Alt+T` | Toggle layout (full view ↔ code only) |
| `t` | Toggle view mode (file-first ↔ commit-first) |
| `Esc` | Back to File Intent |

#### Tree Pane (when focused)

| Key | Action |
|-----|--------|
| `↑/↓` or `k/j` | Move up/down |
| `→/l/Enter` | Expand node |
| `←/h` | Collapse node |

#### Code Pane (when focused)

**Navigation:**

| Key | Action |
|-----|--------|
| `↑/↓` or `k/j` | Move cursor up/down |
| `←/h` / `→/l` | Scroll left/right |
| `PgUp` / `Ctrl+B/U` | Page up |
| `PgDn` / `Ctrl+F/D` | Page down |
| `g` / `Cmd+↑` | Go to top |
| `G` / `Cmd+↓` | Go to bottom |
| `Home` / `End` | Jump to start/end of line |

**Selection:**

| Key | Action |
|-----|--------|
| `Shift+↑/↓` | Extend selection up/down |
| `Ctrl+A` | Cycle selection: line → block → all blocks → clear |

**Line Assignment** (assigns cursor line or Shift+arrow selection):

| Key | Action |
|-----|--------|
| `1`-`8` | Assign line(s) to commit group 1-8 |
| `0` | Unassign line(s) |

**Block Assignment** (assigns entire current change block):

| Key | Action |
|-----|--------|
| `Alt+1` - `Alt+8` | Assign block to commit group 1-8 |
| `Alt+0` | Unassign block |

**Double-Tap for File-Level Assignment** (all blocks in current file):

| Key | Action |
|-----|--------|
| `Alt+n` twice | First tap assigns block, second tap assigns ALL blocks in file to group n |
| `Alt+0` twice | First tap unassigns block, second tap clears ALL assignments in file |

#### Actions

| Key | Action |
|-----|--------|
| `A` | Ask AI for commit grouping suggestions |
| `Alt+A` | Switch between batches |
| `n` | Create new commit group |

## Installation

_Installation instructions will be added once initial release is available._

For now, build from source:

```bash
git clone https://github.com/mikeschinkel/gomion.git
cd gomion
go install ./cmd/...
```

## Project Structure

Go workspace with three modules:

- **`cmd/`** — CLI entry point
- **`gommod/`** — Core library (importable by other tools)
- **`test/`** — Test module (avoids circular dependencies)

## Mission

Gomion streamlines commit and release workflows for Go developers managing multiple interdependent modules across repos—whether working solo or on a team.

## Vision

A world where Go developers can build and maintain portfolios of truly reusable modules without the friction that currently pushes everyone toward monorepos and copy-paste.

## Documentation

- **[ROADMAP.md](ROADMAP.md)** — Planned features and status
- **[CLAUDE.md](CLAUDE.md)** — Architectural guide for AI-assisted development
- **[LICENSE](LICENSE)** — Apache License 2.0

## Contributing

Gomion welcomes contributions but is still in early development.

**Before contributing**:
- Read [ROADMAP.md](ROADMAP.md) to understand vision and design
- Read [CLAUDE.md](CLAUDE.md) for architectural patterns
- Open an issue to discuss significant changes

## License

Apache License, Version 2.0 — See [LICENSE](LICENSE) for details.

## Author

**Mike Schinkel** — [@mikeschinkel](https://github.com/mikeschinkel)

## Built With

- [go-cliutil](https://github.com/mikeschinkel/go-cliutil) — Command framework
- [go-cfgstore](https://github.com/mikeschinkel/go-cfgstore) — Configuration management
- [go-dt](https://github.com/mikeschinkel/go-dt) — Type-safe data types

---

**Note**: Opinionated tool prioritizing the author's workflows, but designed to be useful to others with similar multi-repo pain points.

