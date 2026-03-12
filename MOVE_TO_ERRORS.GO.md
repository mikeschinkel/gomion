# MOVE_TO_ERRORS.GO.md

_Date: 2026-02-22_

## Purpose

Define an MVP Gomion **analysis + fix** rule that moves error variables into `errors.go` within the same Go package.

Target pattern (including `var (...)` blocks):

```go
// Err<Whatever> is used to ...
var Err<Whatever> = errors.New("...")

var (
    // Err<Whatever> is used to ...
    Err<Whatever> = errors.New("...")
)
```

The fixer moves matching declarations from any `*.go` file in the package into `errors.go`, preserving any existing comment if present.

---

## Scope (MVP)

### What gets moved

Move **only** declarations that meet all requirements:

1. A `var` declaration, either:
   - `var ErrX ...`
   - inside `var ( ... )`
2. The declared identifier **starts with** `Err` (exported form).
3. The initializer is a call to **standard library** `errors.New(...)`.
4. Allowed optional explicit type:
   - `var ErrX error = errors.New("...")` is allowed and should be normalized on move (see below).

### What does *not* get moved (MVP)

- Any error construction other than `errors.New(...)` (e.g., `fmt.Errorf`, `errors.Join`, custom constructors).
- Unexported errors (e.g., `errFoo`).
- Non-`Err*` vars, even if in the same `var (...)` group.
- Const errors or other patterns.

---

## Comment handling

- If a doc comment exists for the moved declaration, move it along with the declaration.
- If no comment exists, do nothing (no linting requirement for comments in this rule).
  - Commentary generation may be handled by a separate AI-augmented process.

Notes:
- Prefer `ValueSpec.Doc` when present; otherwise use line comment `ValueSpec.Comment` if present.
- Do not synthesize comments.

---

## Normalization performed during move

When moving, apply these normalizations:

1. If the declaration is:

   ```go
   var ErrX error = errors.New("...")
   ```

   normalize it to:

   ```go
   var ErrX = errors.New("...")
   ```

   Rationale: explicit `error` type is redundant for `errors.New`.

2. Otherwise, preserve the initializer and identifier exactly as parsed/formatted.

---

## Handling mixed var blocks

Example:

```go
var (
    ErrFoo = errors.New("foo")
    x      = 123
    ErrBar = errors.New("bar")
)
```

Behavior:
- Move only `ErrFoo` and `ErrBar` entries.
- Leave `x` and any other non-matching specs where they are.
- If a `var (...)` block becomes empty after removing moved entries, remove the entire block.

Implementation detail:
- Removal is at the `ValueSpec` level (or sub-range level) and may require careful whitespace cleanup.

---

## `errors.go` update strategy

### Non-canonical / append-oriented approach

`errors.go` does **not** need to have a canonical layout for MVP.

Instead:

- If `errors.go` does not exist, create it with:
  - `package <pkgname>`
  - `import "errors"`
  - an empty line (and optionally a header comment if desired later)

- If `errors.go` exists, **append** moved error declarations to the end of the file.

### Grouping strategy (planned enhancement)

Over time, Gomion will update `errors.go` to prefer `var (...)` groupings:

- Preserve existing groupings (don’t destroy hand-curated groups).
- If multiple trailing `var ErrX = ...` lines exist at the end, group them into:

  ```go
  var (
      ErrA = errors.New("...")
      ErrB = errors.New("...")
  )
  ```

This grouping rewrite can be a follow-up rule or an extension of this rule.
For MVP, simply appending is acceptable.

---

## Analyzer design (go/analysis)

### Goals

- Identify candidates reliably using `go/types` (not string matching).
- Return a per-package result containing:
  - which specs to move
  - where to remove from source files
  - text snippets to insert into `errors.go`

### Matching logic (MVP)

For each `*ast.GenDecl` where `Tok == token.VAR`:

- For each `*ast.ValueSpec` inside:
  - Support only single-name specs (`len(Names)==1`)
  - Support only single initializer (`len(Values)==1`)
  - Name starts with `"Err"`
  - Initializer is a call to `errors.New` where `types.Func.Pkg().Path() == "errors"` and func name is `"New"`

Optional:
- Accept `ValueSpec.Type` if it is the builtin interface type `error`.
- Ignore other explicit types.

### Output

Return a `Result` object for Gomion to consume, e.g.:

- package name
- path to `errors.go` if present
- list of move operations:
  - source filename
  - removal range (decl/spec positions)
  - formatted insertion text (including moved comment if present)

The analyzer may also emit diagnostics (for verify mode), but Gomion can also choose to render findings directly from the returned Result.

---

## Fixer design (Gomion driver)

The actual “move across files” behavior should be implemented in Gomion’s fix engine.

Key responsibilities:

1. Run analyzer(s) and collect per-package results.
2. Ensure `errors.go` exists (create if missing).
3. Apply removals in source files.
4. Append insertion snippets to `errors.go`.
5. Run `gofmt` on all touched files.
6. Ensure imports remain valid:
   - if `errors.New` moved into `errors.go`, ensure `errors.go` imports `"errors"`
   - source files may lose the `errors` import after removal; gofmt won’t remove imports by itself.
   - plan to run import cleanup (e.g., `goimports`-equivalent) or a dedicated import-pruner step.

### Applying removals safely

- Apply edits per file **from bottom to top** (descending token offsets) to avoid shifting ranges.
- When removing a `ValueSpec` from a `var (...)` block:
  - also remove its attached comment (if any),
  - and clean up any trailing blank lines.
- If a `var (...)` block becomes empty, remove the entire `GenDecl`.

### Appending to `errors.go`

- Append a newline if the file doesn’t already end with one.
- Append each moved declaration as either:
  - `var ErrX = errors.New("...")` (single-line style for MVP)
  - plus any moved comment immediately above it

Then `gofmt`.

---

## Ordering within Gomion pipeline

Recommended:

1. `gomion fix` (includes moving errors)
2. gofmt/import cleanup
3. `go mod tidy`
4. `gomion verify` (vet/test/lint)

Rationale:
- Fixes may change imports and package compilation behavior; format/import cleanup should occur before tidy/verify.

---

## Open decisions (post-MVP)

- Whether to support other constructors (`fmt.Errorf`, `errors.Join`, wrapped errors).
- Whether to move unexported errors (`errFoo`).
- Whether to enforce or generate doc comments as part of analysis (likely separate AI-driven step).
- How aggressively to re-group existing declarations in `errors.go` without disrupting structure.
- Whether to sort moved errors (alpha, stable by discovery order, etc.).

---

## Summary (MVP)

Implement a Gomion rule that:

- Finds `var Err* [error] = errors.New("...")` declarations (including inside `var (...)`).
- Moves only those declarations to `errors.go`.
- Preserves any existing comment.
- Normalizes `var ErrX error = ...` to `var ErrX = ...`.
- Appends to `errors.go` (create if missing).
- Formats and cleans imports.
