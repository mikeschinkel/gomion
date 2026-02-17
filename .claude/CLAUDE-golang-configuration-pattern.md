# Golang Config System (Three Layers, Three Scopes)

## Configuration Scopes
Gomion uses a hierarchical config system with three levels:
1. **User-level** (`~/.config/gomion/config.json`) - Workspace definitions, global settings
2. **Repo-level** (`.gomion/config.json` OR `.gomion.json` in repo root) - Repo-specific settings
3. **Module-level** (`.gomion/config.json` OR `.gomion.json` in module dir) - Module-specific settings

**Note**: Config file location (directory vs. file) is managed by go-cfgstore and may be standardized as project evolves.

## Config merging

- User → Repo → Module → CLI flags (later overrides earlier)

## Configuration

1. **Layer 1: Raw Config** (`gomcfg` package)
- Loaded from user/repo/module  files
  - User: `~/.config/gomion/config.json`
  - Project: `.gomion/config.json`
- Versioned schema (`RootConfigV1`)
- Managed by `go-cfgstore` (supports multi-location merging)
- ALL loading and saving should be done in `gomcfg`

2. **Layer 2: Options** (`gomion` package)
- CLI flags parsed into `gomion.Options`
- Embeds `cliutil.CLIOptions` for standard flags
- Transformation: `gomcfg.Options` → `gomion.Options` via `ParseOptions()`

3. **Layer 3: Runtime Config** (`gompkg` package)
- `gompkg.Config` contains Options + AppInfo + Logger + Writer
- Injected into commands via CmdRunner
- Access in commands: `config := c.Config.(*gompkg.Config)`

## Important Principles

### One Source of Truth
Don't duplicate information that can be discovered:
- Module info comes from go.mod files, not config
- Dependency relationships from go.mod, not config
- Config should only store user preferences and settings

Following ancient Chinese proverb: "Man with one watch knows the time; man with two watches never sure."

### Minimal Configuration
Store only what cannot be discovered. Discover everything else from:
- go.mod files (modules, dependencies, versions)
- go.work files (workspace members)
- .git directories (repo roots)
- GitHub API (repos, releases, workflows)

