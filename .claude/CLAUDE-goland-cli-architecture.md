# Golang CLI Architecture for Gomion

### Command Registration Pattern

Commands auto-register via `init()` using the go-cliutil framework:

```go
// gommod/gomcmds/mycommand_cmd.go
package gomioncmds

import "github.com/mikeschinkel/go-cliutil"

type MyCmd struct {
    *cliutil.CmdBase
}

func init() {
    cliutil.RegisterCommand(&MyCmd{
        CmdBase: cliutil.NewCmdBase(cliutil.CmdArgs{
            Name:        "mycommand",
            Usage:       "mycommand [options]",
            Description: "Brief description",
            Order:       10,  // Display order in help
        }),
    })
}

func (c *MyCmd) Handle() error {
    config := c.Config.(*common.Config)
    // Access: c.Writer, c.Logger, c.Args, c.AppInfo
    c.Writer.Printf("Executing...\n")
    return nil
}
```

**Key Points**:
1. Commands MUST embed `*cliutil.CmdBase`
2. Commands MUST implement `Handle() error`
3. Register in `init()` for auto-discovery
4. Import gomioncmds package with blank import in run.go: `_ "github.com/mikeschinkel/gomion/gompkg/gomioncmds"`

## Type Assertions for Context
Commands receive context via interfaces, type-assert to concrete types:
```go
options := c.Options.(*gomion.Options)
config := c.Config.(*gompkg.Config)
```


### Logging and Stdio Output

References to a logger and a writer should be injected into called functions, typically using an "args" parameter.

- Logger — `*slog.Logger` (`struct`)
- Writer — `clituil.Writer` (`interface`)

#### Main `Writer` methods
Writers support `Printf()` and `Errorf()` for Stdio and Stderr, respectively.
- Use `cliutil.Printf(...)` instead of `fmt.Printf(...)`
- Use `cliutil.Errorf(...)` instead of `fmt.Fprintf(os.Stderr, ...)`

#### MUST NOT USE `fmt.Fprintf(os.Stderr, ...)`
Prior to acquiring `clituil.Writer` in `main.go`, use `cliutil.Stderrf(...)` instead


### Exit Codes (run_cli.go)
Use these for exiting a `main.go` file with os.Exit()

- `clituil.ExitSuccess`              — Successful execution
- `clituil.ExitOptionsParseError`    — Command-line options parsing failed
- `clituil.ExitFlagsParseError`      — Command-line flags parsing failed
- `clituil.ExitInitializeationError` — Initialization error
- `clituil.ExitConfigLoadError`      — Configuration file loading failed
- `clituil.ExitConfigParseError`     — Configuration parsing/validation failed
- `clituil.ExitExecutionError`       — Runtime error during execution
- `clituil.ExitKnownRuntimeError`    — Expected/known runtime error during execution
- `clituil.ExitUnknownRuntimeError`  — Unexpected/unknown runtime error
- `clituil.ExitUnexpectedError`      — Unexpected error
- `clituil.ExitLoggerSetupError`     — Logger initialization failed

## Design Patterns

### Blank Import for Side Effects
Commands auto-register via init():
```go
import _ "github.com/mikeschinkel/gomion/gommod/gomcmds"
```

### Initializer Registry
Packages can register callbacks for logger/writer initialization:
```go
gomion.RegisterSetLoggerFunc(func(l *slog.Logger) {
    myPackageLogger = l
})
```
