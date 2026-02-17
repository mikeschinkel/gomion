# bubbledep Example

This example demonstrates the bubbledep dependency path viewer with the gomion project dependency tree.

## Running the Example

```bash
cd gommod/bubbledep/example
go mod tidy
go run .
```

## What You'll See

The example displays a dependency path for the gomion project:

```
┌────────────────────────────────────────────────────────────┐
│ Dependency Path:                                           │
│   git@github.com:mikeschinkel/gomion.git                   │
│ ▶ github.com/mikeschinkel/gomion/gommod                    │
│ ▶ github.com/mikeschinkel/go-cfgstore                      │
│ ▶ github.com/mikeschinkel/go-cliutil                       │
│ ▶ github.com/mikeschinkel/go-dt                            │
└────────────────────────────────────────────────────────────┘
```

### Display Format

- **Repo nodes**: Git remote URL (e.g., `git@github.com:mikeschinkel/gomion.git`)
- **Module nodes**: Module path from go.mod (e.g., `github.com/mikeschinkel/go-dt`)

### Visual Indicators

- `▶` = This node has alternatives (siblings) - press Space/→ to see dropdown
- Highlighted line = Currently selected level
- Leaf node is selected by default (bottom of path)

## Navigation

- `↑↓` or `kj`: Move selection between levels
- `Space` / `→`: Open dropdown to see alternatives at current level
- `Enter`: Select dependency (leaf)
- `q` / `Ctrl+C`: Quit

## Testing Alternatives

Try these interactions:

1. **Navigate to go-dt** (bottom): Press `Space` to see alternatives (go-dt/dtx)
2. **Select alternative**: Use arrow keys in dropdown, press `Enter`
3. **Path updates**: Notice the path rebuilds from that point
4. **Navigate up**: Press `↑` to move to gommod
5. **See alternatives**: The dropdown shows alternative dependencies at that level

## Child Selection Strategy

The example uses an intelligent selector with multiple heuristics:

```go
func selectBestChild(parent *bubbledep.Tree, children []*bubbledep.Tree, meta map[*bubbledep.Tree]*nodeMeta) (*bubbledep.Tree, error) {
    // Priority 1: Module kind (Exe > Lib > Test)
    // Priority 2: Reference count (higher better)
    // Priority 3: Max depth (longer better)
    ...
}
```

The selector prioritizes:
1. **Module kind**: Executables > Libraries > Tests
2. **Reference count**: Dependencies used by more modules
3. **Max depth**: Paths that lead to longer dependency chains

This demonstrates how Gomion would pick the "most interesting" path through a complex dependency tree (e.g., the path with the most uncommitted work or highest-priority modules).

## Tree Structure

The tree is auto-generated from the gomion repository structure using `go generate`:

```go
//go:generate go run ../cmd/build-example-tree --package=main --output=example_tree.go ~/Projects/gomion
```

The generated tree represents actual gomion dependencies:

```
mikeschinkel/gomion (repo)
  └─ gommod (module)
      ├─ go-cfgstore (best child - shown in path)
      │   ├─ go-cliutil (best child)
      │   │   ├─ go-dt (best child - leaf)
      │   │   └─ go-dt/dtx (alternative)
      │   └─ go-dt (alternative)
      │   └─ go-dt/dtx (alternative)
      ├─ go-cliutil (alternative)
      ├─ go-dt (alternative)
      ├─ go-dt/dtx (alternative)
      └─ bubble-table (alternative)
```

Each node with `▶` has alternatives at that level. The path shows the "best" route as determined by the selector function using module kind, reference count, and max depth heuristics.

## Code Structure

- `example_tree.go` (generated): Auto-generated dependency tree from gomion repo
- `analyze_tree.go`: Computes metadata (reference counts, depths, module kinds)
- `selectBestChild()`: Implements the intelligent selection strategy
- `kindDeterminer()`: Determines module kind from path heuristics
- `model`: Wraps PathViewerModel for the TUI
- `Update()`: Handles messages (delegating to path viewer)
- `View()`: Renders the path viewer with help text

## Notes

- The tree is auto-generated using `build-example-tree` tool
- Module kinds are inferred from paths (cmd/* = exe, test/* = test, else = lib)
- DisplayName comes directly from module paths and git URLs
- This demonstrates real-world dependency analysis with intelligent path selection
