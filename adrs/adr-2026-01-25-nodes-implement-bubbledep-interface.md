# ADR 2026-01-25: Module/Repo Nodes Implement teadep.Node

**Status**: Accepted

## Context

teadep component needs tree of dependency nodes. gompkg already has ModuleNode and RepoNode types. Needed to decide: create separate types for teadep or reuse existing?

## Decision

ModuleNode and RepoNode implement `teadep.Node` interface directly.

```go
// teadep.Node interface
type Node interface {
    DisplayName() string
    SetDisplayName(string)
    Dependencies() []Node
    SetDependencies([]Node)
}

// gompkg types
type ModuleNode struct {
    teadep.NodeBase
    ModulePath goutils.ModulePath
    Status     *ModuleStatus
}

type RepoNode struct {
    teadep.NodeBase
    URL    string
    Status *ModuleStatus
}
```

## Consequences

**Positive**:
- No data duplication or conversion
- teadep.Tree can use gompkg nodes directly
- Status information embedded in nodes
- BuildDependencyTree returns `*teadep.Tree` ready to use

**Negative**:
- gompkg types coupled to teadep interface (acceptable: teadep is general-purpose)

**Result**: BuildDependencyTree() returns teadep.Tree ready for PathViewerModel with zero conversion.
