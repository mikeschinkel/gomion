# CLAUDE Golang Error Handling Guidelines

## Core Requirements

### 1. Embed doterr.go in Every Package
- **If doterr.go does not exist**: Copy from `/Users/mikeschinkel/Projects/go-pkgs/go-doterr/doterr.go`
- Each package gets its own embedded copy

### 2. Use doterr Functions Exclusively

**ALWAYS use:**
- `NewErr(parts ...any)` - Create error with sentinels, metadata, optional trailing cause
- `WithErr(err error, parts ...any)` - Enrich existing error with metadata
- `CombineErrs(errs []error)` - Combine multiple independent errors
- `AppendErr(err, newErr error)` - Append error to existing error

**DO NOT use:**
- `fmt.Errorf()`
- `errors.Join()` directly
- String formatting in errors (no `%s`, `%w`, `%d`, etc.)

### 3. Sentinel Errors in errors.go

- **Create all sentinel errors** in package's `errors.go` file
- **Name with `Err` prefix**: `ErrNotFound`, `ErrInvalidInput`, etc.
- **Use `errors.New()`** for declarations

Example:
```go
var (
    ErrNotFound      = errors.New("not found")
    ErrInvalidInput  = errors.New("invalid input")
    ErrDatabase      = errors.New("database")
)
```

### 4. Generic Composable Sentinels

**Prefer generic sentinels that compose:**
- ✅ `ErrFileNotExist` + `ErrCannotLoadConfig`
- ❌ `ErrConfigFileDoesNotExist`

Generic sentinels can be reused and composed for specific contexts.

### 5. Check go-dt Before Creating Sentinels

**BEFORE creating ANY sentinel:**
1. Check `/Users/mikeschinkel/Projects/go-pkgs/go-dt/errors.go` for existing generic sentinels
2. Reuse if appropriate
3. **If creating widely-applicable sentinel**: STOP and ask if it belongs in `/Users/mikeschinkel/Projects/go-pkgs/go-dt`

### 6. NewErr() Parameter Rules

**NewErr() accepts ONLY these parameter types:**
1. **Sentinel errors** (type `error`) - e.g., `ErrCmd`, `ErrNotFound`
2. **Metadata key-value pairs** - string key followed by any value: `"id", 42`
3. **Trailing cause error** (optional, must be last)

**NEVER pass descriptive string messages:**

❌ WRONG:
```go
err = NewErr(ErrCmd, "failed to resolve config directory", err)
err = NewErr(ErrCmd, fmt.Sprintf("no branch found (tried: %s)", branches), err)
```

✅ CORRECT:
```go
err = NewErr(ErrCmd, ErrResolvingConfigDir, err)
err = NewErr(ErrCmd, ErrNoBranchFound, "tried", strings.Join(branches, ","))
```

**Why this matters:**
- String messages bypass `errors.Is()` checking
- They cannot be programmatically matched
- They duplicate information that belongs in sentinel definitions
- Metadata context should use key-value pairs, not embedded in strings

### 7. Key-Value Pairs for Error Attributes

✅ Correct:
```go
return NewErr(ErrDatabase, ErrQuery,
    "table", "users",
    "id", userID,
    cause,
)
```

❌ Wrong:
```go
return fmt.Errorf("database query failed for table users with id %d: %w", userID, cause)
```

## Usage Patterns

### Basic Error Creation
```go
err = NewErr(ErrDatabase, ErrNotFound,
    "table", "users",
    "id", id,
    err,  // trailing cause
)
```

### Function-Level Context at end: Label

**IMPORTANT:** When using ClearPath style with `goto end`, add function-level context once at the `end:` label using `WithErr()` instead of repeating it at every error creation:

✅ Correct:
```go
func (c *Cmd) processFile() (err error) {
    var filepath dt.Filepath
    var data []byte

    filepath = dt.FilepathJoin(c.Dir, "config.json")
    data, err = filepath.ReadFile()
    if err != nil {
        err = NewErr(ErrFileRead, err)  // No filepath here
        goto end
    }

    err = c.parseData(data)
    if err != nil {
        err = NewErr(ErrParsing, err)  // No filepath here
        goto end
    }

end:
    if err != nil {
        err = WithErr(err, "filepath", filepath)  // Add context once
    }
    return err
}
```

❌ Wrong (repetitive):
```go
func (c *Cmd) processFile() (err error) {
    filepath := dt.FilepathJoin(c.Dir, "config.json")

    data, err := filepath.ReadFile()
    if err != nil {
        err = NewErr(ErrFileRead, "filepath", filepath, err)  // Repeated
        goto end
    }

    err = c.parseData(data)
    if err != nil {
        err = NewErr(ErrParsing, "filepath", filepath, err)  // Repeated
        goto end
    }

end:
    return err
}
```

### Error Enrichment (same function)
```go
err = WithErr(err, "attempt", retryCount)
```

### Multiple Independent Errors
```go
err = CombineErrs([]error{err1, err2, err3})
```

### Incremental Error Accumulation
```go
err = AppendErr(err, NewErr(ErrProcessing, "item_id", item.ID, itemErr))
```

## Sentinel Conventions

### Layered Sentinels
Provide layer + category sentinels:
```go
// In errors.go
var (
    ErrRepo     = errors.New("repository")    // layer
    ErrDatabase = errors.New("database")      // category
    ErrNotFound = errors.New("not found")     // category
)

// In code
return NewErr(ErrRepo, ErrDatabase, ErrNotFound,
    "table", "users",
    "id", id,
    cause,
)
```

This allows checking:
- `errors.Is(err, ErrRepo)` - Any repository error
- `errors.Is(err, ErrDatabase)` - Any database error
- `errors.Is(err, ErrNotFound)` - Any not-found error

## Error Inspection

```go
// Check sentinels
if errors.Is(err, ErrNotFound) { }

// Extract metadata
meta := ErrMeta(err)

// Extract typed errors
if sqlErr, ok := FindErr[*sql.Error](err); ok { }
```

## Critical Rules

1. Every package MUST have `doterr.go` embedded
2. NO `fmt.Errorf()` - use `NewErr()` or `WithErr()`
3. NO string formatting - use key-value pairs
4. Check go-dt/errors.go BEFORE creating sentinels
5. Prefer generic composable sentinels
6. Always use at least one sentinel per error (ideally two: layer + category)
7. Trailing cause goes last in `NewErr()`, `WithErr()` never takes a cause
8. **Add function-level context once at `end:` label with `WithErr()` - don't repeat it at every error creation**
