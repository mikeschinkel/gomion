# CLAUDE Golang ⚠️ CRITICAL INSTRUCTIONS - MUST READ!!!

**These are non-negotiable requirements. Read and follow these instructions at the start of every session before proceeding with any tasks.**

### Coding Conventions (READ FIRST)
Read these files to understand and follow coding conventions. Use pre-existing functionality from the packages below instead of reimplementing from scratch in a less maintainable form:

- `.claude/CLAUDE-golang.md`
- `.claude/CLAUDE-golang-error-handling.md`
- `.claude/CLAUDE-golang-file-handling.md`
- `.claude/CLAUDE-golang-testing.md`
- `.claude/CLAUDE-golang-coding-guidelines.md`  — The "ClearPath" style

### Required Packages (USE THESE)
You MUST use these packages whenever applicable instead of standard library or third-party alternatives:

All of these repos are locally stored in ~/Projects/go-pkgs/
**For production code:**
- `github.com/mikeschinkel/go-doterr/README.md` - Error handling
- `github.com/mikeschinkel/go-dt/README.md` - Data types (paths, etc.)
- `github.com/mikeschinkel/go-dt/dtx/README.md` - Data type extensions
- `github.com/mikeschinkel/go-cfgstore/README.md` - Configuration management
- `github.com/mikeschinkel/go-cliutil/README.md` - CLI utils and command handling
- `github.com/mikeschinkel/go-logutil/README.md` - Logging utilities

**For writing tests:**
- `github.com/mikeschinkel/go-testutil/README.md` - Testing utilities
- `github.com/mikeschinkel/go-fsfix/README.md` - Filesystem fixtures for tests
- `github.com/mikeschinkel/go-jsontest/README.md` - JSON testing utilities
- `github.com/mikeschinkel/go-jsontest/pipefuncs/README.md` - JSON pipeline functions


---
## Miscellaneous Issues that Claude Constantly gets wrong

### Method vs Function Design Pattern
**CRITICAL: Prefer methods over package-level functions**

When writing code that operates on a specific type, ALWAYS use methods instead of package-level functions.

**❌ WRONG - Package function:**
```go
func calculateDepths(tree *Tree, metadata map[*Tree]*NodeMetadata) (maxDepth int) {
    // ...
}
```

**✅ CORRECT - Method:**
```go
func (t *Tree) calculateDepths(metadata map[*Tree]*NodeMetadata) (maxDepth int) {
    // ...
}
```

**Heuristic: If the first parameter is a pointer/value of a struct type and the operation is conceptually about that type's behavior or state, make it a method.**

**Benefits:**
- Better encapsulation and discoverability
- Cleaner call sites: `tree.calculateDepths(meta)` vs `calculateDepths(tree, meta)`
- More idiomatic Go - types should have behavior attached to them
- IDE autocomplete shows available operations on the type
- Easier to test and mock

**When to use package functions:**
- Utility functions that operate on multiple different types
- Factory functions (though consider `NewTypeName()` constructor pattern)
- Functions that don't have a clear "primary" type as their subject

### Other Common Issues
- When using `regexp.MustCompile()` you MUST assign directly to a package level variable
- You MUST NOT declare a variable and immediately assign it. Collapse to using `:=` assignment
- You MUST NOT ignore ANY errors with `_` unless the user approves.
- You MUST NOT use compound expressions seperated by `;` on `if` statements, e.g. no `if err := foo(); err!=nil {...}`
- You MUST NOT type cast string literals when the compiler can infer the type.
- If you are constantly typecasting to and from `string` for types defined in the `go-dt` package then you are probably doing it wrong; then there is probably a method or package func in `go-dt` designed to meet the same needs without type-casting.
- - Similarly if you are having to cast a types defined in the `go-dt` package to string in order to pass to a function then the function probably should declare its parameters with the `go-dt`'s package type. 

