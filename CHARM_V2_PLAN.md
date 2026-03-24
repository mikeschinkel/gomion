I have # Gomion Charm v2 Migration Plan

## Context

After go-tealeaves migrates to Charm v2, gomion must follow. Gomion has broad direct Charm API usage plus heavy go-tealeaves integration, so this migration has high surface area.

This plan is a **hard gate** for the RELEASE phase of `/Users/mikeschinkel/Projects/go-pkgs/go-tealeaves/UPGRADE_V2_PLAN.md`.

## Execution Posture

1. Bias toward moving forward with practical parallel prework.
2. Avoid blocking implementation unnecessarily.
3. Keep strict final gates to avoid shipping regressions.

## Prerequisites

Prework start requirements:
1. `CHARM_V1_PLAN.md` acceptance gates satisfied.
2. Local replace-based access to in-progress go-tealeaves v2 modules is available.

Final-release requirements:
1. go-tealeaves linked plans required by root `UPGRADE_V2_PLAN.md` are complete.
2. go-tealeaves `v0.2.0` tags are available and validated for gomion integration.

## External Blockers Awareness Checklist

Track these as release blockers (without process bloat):
1. `/Users/mikeschinkel/Projects/go-pkgs/go-tealeaves/UPGRADE_V2_PLAN.md`
2. `/Users/mikeschinkel/Projects/go-pkgs/go-tealeaves/teautils/THEMING_PLAN.md`
3. `/Users/mikeschinkel/Projects/go-pkgs/go-tealeaves/teanotify/PLAN.md`
4. `/Users/mikeschinkel/Projects/go-pkgs/go-tealeaves/teagrid/PLAN.md`
5. `/Users/mikeschinkel/Projects/gomion/CHARM_V1_PLAN.md`
6. `/Users/mikeschinkel/Projects/gomion/CHARM_V2_PLAN.md`
7. `/Users/mikeschinkel/Projects/go-pkgs/go-tealeaves/site/UPGRADE_V2_PLAN.md`

## Scope

In scope:
1. Migrate gomion Charm v1 API usage to Charm v2.
2. Migrate gomion go-tealeaves usage to `v0.2.0` APIs.
3. Validate all major TUI flows on Charm v2.
4. Update module dependency wiring.

Out of scope:
1. Reactive refactor (owned by `REACTIVE_REFACTOR_PLAN.md`).
2. New features.
3. go-tealeaves migration implementation itself.

## PHASE `IMPORTS` — Mechanical Dependency Update

1. Update `gommod/go.mod` and `cmd/gomion/go.mod`:
   - Charm imports to v2 paths.
   - go-tealeaves requirements toward `v0.2.0`.
2. Update import paths in source:
   - `github.com/charmbracelet/bubbletea` -> `charm.land/bubbletea/v2`
   - `github.com/charmbracelet/bubbles` -> `charm.land/bubbles/v2`
   - `github.com/charmbracelet/lipgloss` -> `charm.land/lipgloss/v2`
3. Run `go mod tidy` for both modules.

Acceptance gate: imports/dependencies updated cleanly; remaining failures are API-migration failures only.

## PHASE `BTEA` — Bubble Tea v2 API Migration

1. Migrate `tea.KeyMsg` -> `tea.KeyPressMsg`.
2. Migrate key field usage (`Type`/`Runes` -> `Code`/`Text`).
3. Update `View() string` -> `View() tea.View` as needed.
4. Move alt screen/mouse program options to v2 view configuration patterns.
5. Update mouse handling to v2 message model.

High-risk files should be migrated incrementally with frequent compile checks.

Acceptance gate: all gomtui models compile with Bubble Tea v2 APIs.

## PHASE `BUBLIP` — Bubbles and Lip Gloss v2 Migration

1. Update lipgloss color/type usage for v2.
2. Update bubbles component API changes (`DefaultKeyMap()`, constructors, width/height methods, style structure changes).
3. Keep `github.com/charmbracelet/x/ansi` path unless an actual API break requires change.

Acceptance gate: gomion compiles cleanly with Charm v2 + go-tealeaves v2 module set.

## PHASE `VALIDATE` — Full Verification

1. `go build ./...` in `gommod/` and `cmd/gomion/`.
2. `go vet ./...` in `gommod/`.
3. `go test ./...` in `gommod/` and `test/`.
4. Manual smoke checks for key UI flows:
   - CommitTargetUI
   - FileIntentUI
   - BatchAssignmentUI
   - Modal dialogs
   - Status bar
   - Help visor
5. Compare behavior with v1 baseline; document any intentional v2-renderer differences.

Acceptance gate: builds/tests/smokes pass; no unacceptable regressions.

## PHASE `RELEASE` — Release Readiness

1. Ensure gomion works with published go-tealeaves `v0.2.0` tags.
2. Keep replace directives for normal gomion development workflow.
3. Optionally run a no-replace validation pass as confidence check (non-blocking unless release criteria says otherwise).
4. Mark plan complete.

Acceptance gate: gomion is release-ready on Charm v2 and this plan no longer blocks root RELEASE.

## Risks

1. **Large-file migration risk:** key files are complex and easy to regress.
   Mitigation: incremental migration with frequent compile/smoke checks.
2. **Renderer differences:** Charm v2 may alter visual output.
   Mitigation: smoke-check all key views and document intentional differences.
3. **Cross-plan timing risk:** go-tealeaves linked plan slippage can block final release.
   Mitigation: track blockers lightly while continuing local prework.

## Completion Checklist

1. `IMPORTS` gate satisfied.
2. `BTEA` gate satisfied.
3. `BUBLIP` gate satisfied.
4. `VALIDATE` gate satisfied.
5. `RELEASE` gate satisfied.
6. This plan no longer blocks RELEASE phase of `UPGRADE_V2_PLAN.md`.
