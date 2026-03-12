# CODE_ANALYSIS_AND_FIX.md

_Date: 2026-02-22_

## Purpose

This document outlines a long‑term architectural direction for adding configurable code analysis
and automated fixing capabilities to **Gomion** ("DevOps for Go").

The goal is to:
- Analyze Go packages/modules.
- Enforce project‑specific standards.
- Automatically fix selected violations.
- Integrate into daily DevOps workflows (verify, commit, tag, release).
- Provide strong value by correcting problematic AI‑generated code.

---

# 1. Core Design Principle

Use the **go/analysis** framework as the foundation.

Key characteristics:

- Analyzers produce diagnostics.
- Analyzers may optionally provide `SuggestedFix` edits.
- A driver decides whether to:
  - Report diagnostics only (verify mode).
  - Apply suggested fixes (fix mode).

Gomion should act as the driver.

---

# 2. High-Level Architecture

## 2.1 Analyzer Layer

Each rule is implemented as a `*analysis.Analyzer`.

Examples of Gomion-specific rules:

- Enum constant renaming conventions.
- Require zero-value “Unspecified” enum.
- Replace `iota` with hardcoded values.
- Detect functions that should be methods.
- Enforce value receivers for marked types.

Each rule declares:

- ID
- Description
- CanFix (bool)
- SafetyLevel (safe | cautious | unsafe)

---

## 2.2 Rule Policy Configuration

Users define what action Gomion takes per rule:

Possible modes:

- off
- flag
- fix

Example conceptual config:

```yaml
rules:
  enums.rename_const_prefix:
    mode: fix
  enums.require_unspecified_zero:
    mode: fix
  design.function_should_be_method:
    mode: flag
```

Behavior rules:

- If rule mode == fix AND rule supports fixing → apply edits.
- If rule mode == fix BUT rule cannot safely fix → error or downgrade to flag.
- If rule mode == flag → report only.
- If rule mode == off → skip entirely.

---

# 3. Execution Pipeline

Recommended order:

1. gomion fix
2. gofmt / import cleanup
3. go mod tidy
4. gomion verify
   - go vet
   - go test ./...
   - golangci-lint (optional)

Rationale:

- Fix first so module graph reflects final state.
- Format before tidy to ensure clean import graph.
- Run verification after stabilization.

---

# 4. Relationship to go fix and Modernizers

Go 1.26 modernized `go fix` to use the go/analysis framework.

Important clarifications:

- There is only one framework (go/analysis).
- “Modernizers” are analyzers bundled with Go.
- `go fix` is just a driver that applies suggested fixes.

Gomion should:

- Use go/analysis directly.
- Optionally allow running `go fix` as a separate step.
- Not depend on importing internal modernizer packages.

---

# 5. Why Not Rely Solely on golangci-lint

golangci-lint is:

- A diagnostics aggregator.
- Focused primarily on flagging, not policy-driven fixing.

Limitations:

- Inconsistent fix support across linters.
- Not ideal for project-specific refactoring rules.
- Not suited to selective "fix some, flag others" policies.

Recommended split:

Gomion:
- Owns project-specific analyzers.
- Owns fix policy and edit application.

golangci-lint:
- Provides commodity lint coverage.
- Runs as part of verify stage.

---

# 6. Fix Application Strategy

Fixing requires:

1. Collect diagnostics with SuggestedFix.
2. Group edits by file.
3. Detect overlapping edits.
4. Apply edits deterministically.
5. Run gofmt.
6. Re-run type check to confirm compile correctness.

For cross-package renames:

- Prefer symbol-aware renaming.
- Avoid raw text replacement.
- Consider future integration with refactor-grade tooling.

---

# 7. Design Philosophy for Gomion

Because Gomion is positioned as “DevOps for Go,” the analysis/fix system should:

- Be deterministic.
- Be configurable.
- Be CI-friendly.
- Be safe-by-default.
- Improve AI-generated code automatically.
- Integrate cleanly into build/commit/release workflows.

This feature should feel:

- Like policy enforcement.
- Not like a linter wrapper.
- Not like a code formatting tool.
- But like a governance layer for Go codebases.

---

# 8. Future Considerations

Potential enhancements:

- Rule categories (design, enums, receivers, naming, etc.).
- Per-package overrides.
- Commit-gated refactors.
- Dry-run mode with patch output.
- TUI visualization of violations and fixes.
- Integration with commit workflow.

---

# 9. Conclusion

The correct long-term direction is:

- Implement bespoke analyzers using go/analysis.
- Build a Gomion driver that applies selected fixes.
- Keep golangci-lint as optional verification support.
- Maintain full control over rule policy and execution order.

This architecture provides maximum flexibility and aligns with Gomion’s DevOps positioning.
