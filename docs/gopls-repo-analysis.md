# Using `gopls` to Analyze an Entire Go Repository from a Go Program

## Problem

`gopls check` operates primarily on a single file at a time.\
When analyzing an entire repository (or a large collection of files)
from within a Go program, repeatedly calling:

``` bash
gopls check <file>
```

is inefficient and not aligned with how `gopls` is designed to operate.

------------------------------------------------------------------------

## Recommended Architecture

### 1. Run a Single Long-Lived `gopls` Process

`gopls` is designed to operate as a **stateful Language Server (LSP)**:

-   It loads the workspace once
-   Builds internal caches
-   Performs incremental analysis
-   Publishes diagnostics via LSP

Instead of invoking `gopls check` repeatedly, start **one** `gopls`
process and communicate with it over:

-   **stdio (simplest)**
-   TCP or Unix socket (optional)
-   or via `gopls` daemon mode

------------------------------------------------------------------------

## Correct Integration Strategy

### Step 1 --- Start `gopls` as an LSP Server

From your Go program:

-   Start `gopls` using `exec.Command`
-   Wire stdin/stdout for JSON-RPC 2.0 communication
-   Treat it as an LSP server

Do **not** repeatedly spawn new processes.

------------------------------------------------------------------------

### Step 2 --- Initialize Workspace

Send the standard LSP initialization sequence:

1.  `initialize` with:
    -   `rootUri`
    -   `workspaceFolders`
2.  `initialized` notification

This loads and indexes the repository once.

------------------------------------------------------------------------

### Step 3 --- Diagnose Multiple Files

Use:

    workspace/executeCommand

With command:

    gopls.diagnose_files

Arguments:

``` json
{
  "Files": ["file:///path/to/file1.go", "..."]
}
```

`gopls` will respond by emitting:

    textDocument/publishDiagnostics

notifications for each file.

This allows you to batch process files efficiently.

------------------------------------------------------------------------

## Why Not Spawn Many `exec` Calls?

Running many goroutines that call:

``` bash
gopls check <file>
```

is suboptimal because:

-   Each process reloads module metadata
-   Workspace indexing repeats
-   Performance degrades dramatically on large repos
-   Results may vary depending on cache state

`gopls` is optimized for long-lived sessions.

------------------------------------------------------------------------

## Optional: Use Daemon Mode

If analysis runs repeatedly (e.g., CI loops):

    gopls -remote=auto

or

    gopls -listen unix;/tmp/gopls.sock

This allows cache reuse across invocations.

------------------------------------------------------------------------

## Is There a Reusable Library?

There is **no officially supported "gopls as a Go library" API**.

However, the practical solution is:

-   Use an existing Go LSP client implementation
-   Treat `gopls` as an external server

Example reference implementation:

-   `mcp-gopls` (open source)
    -   Demonstrates process management
    -   Implements LSP client logic
    -   Aggregates diagnostics

Even if not used directly, it is a good reference for: - JSON-RPC
framing - Workspace handling - Diagnostic collection

------------------------------------------------------------------------

## Final Recommendation

**Best Practice:**

-   Start one `gopls` process
-   Communicate over LSP
-   Use `gopls.diagnose_files`
-   Collect `publishDiagnostics` notifications
-   Reuse the same session for the entire repository

Avoid per-file subprocess execution.

------------------------------------------------------------------------

## Summary

  Approach                  Recommended   Reason
  ------------------------- ------------- ------------------------------
  `exec` per file           ❌ No         Slow, redundant indexing
  Goroutines + many execs   ❌ No         Wastes caching benefits
  Single LSP session        ✅ Yes        Efficient and designed usage
  Daemon mode               ✅ Optional   Best for repeated runs
