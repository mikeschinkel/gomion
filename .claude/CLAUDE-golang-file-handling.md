# CLAUDE Golang File Handling Guidelines

## Core Requirement

**ALWAYS use go-dt types for file and directory paths instead of strings.**

Import: `import "github.com/mikeschinkel/go-dt"`

## Path Types

- `dt.Filepath` - File path (absolute or relative)
- `dt.DirPath` - Directory path
- `dt.EntryPath` - File or directory path
- `dt.RelFilepath` - Relative file path
- `dt.Filename` - Filename only (no path component)
- `dt.PathSegment` - Single path segment
- `dt.PathSegments` - Multiple path segments
- `dt.FileExt` - File extension with leading period

## Join Functions

**NEVER use nested conversions with filepath.Join. Use typed Join functions:**

❌ Wrong:
```go
fp := dt.Filepath(filepath.Join(string(configDir), "bootstrap.sql"))
```

✅ Correct:
```go
fp := dt.FilepathJoin(configDir, "bootstrap.sql")
```

### Available Join Functions

All accept 2-5 arguments with generic `~string` types:
- `dt.FilepathJoin(a, b)` through `dt.FilepathJoin5(a, b, c, d, e)`
- `dt.DirPathJoin(a, b)` through `dt.DirPathJoin5(a, b, c, d, e)`
- `dt.EntryPathJoin(a, b)` through `dt.EntryPathJoin5(a, b, c, d, e)`
- `dt.RelFilepathJoin(a, b)` through `dt.RelFilepathJoin5(a, b, c, d, e)`

## Key Methods

### Filepath
- `fp.Dir() DirPath`
- `fp.Base() Filename`
- `fp.Ext() FileExt`
- `fp.ReadFile() ([]byte, error)`
- `fp.WriteFile(data, mode) error`
- `fp.Create() (*os.File, error)`
- `fp.Remove() error`
- `fp.Exists() (bool, error)`
- `fp.Stat() (os.FileInfo, error)`
- `fp.Join(elems...) Filepath`

### DirPath
- `dp.Join(elems...) DirPath`
- `dp.MkdirAll(mode) error`
- `dp.RemoveAll() error`
- `dp.EnsureExists() error`
- `dp.ReadDir() ([]os.DirEntry, error)`
- `dp.Base() PathSegment`
- `dp.Dir() DirPath`

## Parsing Functions

For validation when converting from strings:
```go
fp, err := dt.ParseFilepath("/etc/config.json")
dp, err := dt.ParseDirPath("/var/log")
```

## Usage Patterns

✅ Correct:
```go
configDir := dt.DirPath("/etc/myapp")
configFile := dt.FilepathJoin(configDir, "config.json")
data, err := configFile.ReadFile()
err = logDir.EnsureExists()
parentDir := configFile.Dir().Dir()
```

❌ Wrong:
```go
configDir := "/etc/myapp"  // Plain string
configFile := filepath.Join(configDir, "config.json")  // No type safety
data, err := os.ReadFile(string(configFile))  // Manual casting
err = os.MkdirAll(string(logDir), 0755)  // Manual casting
```

## Critical Rules

1. NEVER use `filepath.Join()` wrapped in type constructors - use `dt.FilepathJoin()` etc.
2. NEVER use plain strings for paths - always use typed paths
3. Use methods over stdlib functions - e.g., `fp.ReadFile()` not `os.ReadFile(string(fp))`
4. Use Parse functions for external string validation
5. Choose specific types (`Filepath`/`DirPath`) when you know the path type
