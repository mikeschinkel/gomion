# ADR 2026-01-25: Module/Repo Nodes Implement bubbledep.Node

**Status**: Accepted

## Context

bubbledep component needs tree of dependency nodes. gompkg already has ModuleNode and RepoNode types. Needed to decide: create separate types for bubbledep or reuse existing?

## Decision

ModuleNode and RepoNode implement `bubbledep.Node` interface directly.

```go
// bubbledep.Node interface
type Node interface {
    DisplayName() string
    SetDisplayName(string)
    Dependencies() []Node
    SetDependencies([]Node)
}

// gompkg types
type ModuleNode struct {
    bubbledep.NodeBase
    ModulePath goutils.ModulePath
    Status     *ModuleStatus
}

type RepoNode struct {
    bubbledep.NodeBase
    URL    string
    Status *ModuleStatus
}
```

## Consequences

**Positive**:
- No data duplication or conversion
- bubbledep.Tree can use gompkg nodes directly
- Status information embedded in nodes
- BuildDependencyTree returns `*bubbledep.Tree` ready to use

**Negative**:
- gompkg types coupled to bubbledep interface (acceptable: bubbledep is general-purpose)

**Result**: BuildDependencyTree() returns bubbledep.Tree ready for PathViewerModel with zero conversion.
