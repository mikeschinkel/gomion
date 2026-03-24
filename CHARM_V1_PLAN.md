# Gomion Charm v1 Baseline Plan

## Context

Gomion depends heavily on go-tealeaves and uses Charm v1 packages directly across gomtui. Before go-tealeaves migrates to Charm v2, gomion must be validated on the go-tealeaves Charm v1 baseline (`v0.1.0`).

This plan is a **hard gate** for the BRANCH phase of `/Users/mikeschinkel/Projects/go-pkgs/go-tealeaves/UPGRADE_V2_PLAN.md`.

## Execution Posture

1. Bias toward rapid progress.
2. Do early integration with local `replace` directives.
3. Keep strict final verification against published `v0.1.0` tags before declaring completion.

## Existing Checkpoint

Branch `checkpoint-2026-02-28_03.33.01-last-charm-v1` exists as a snapshot of gomion's last known Charm v1 state.

## Scope

In scope:
1. Migrate gomion code usage from `bubble-table` to `teagrid`.
2. Migrate gomion code usage from `bubbleup` to `teanotify`.
3. Remove `teagrid => teatree` aliasing and use real `teagrid` dependency wiring.
4. Validate gomion compiles and runs against go-tealeaves `v0.1.0` baseline tags.
5. Document the baseline state for future reference.

Out of scope:
1. Charm v2 migration (owned by `CHARM_V2_PLAN.md`).
2. Reactive refactor (owned by `REACTIVE_REFACTOR_PLAN.md`).
3. New features or architectural changes.

## PHASE `CODE_MIGRATE` — Explicit Code Migration

1. Replace `bubble-table` imports/usages with `teagrid` in gomion source.
2. Replace `bubbleup` imports/usages with `teanotify` in gomion source.
3. Update affected call sites for any rename-only baseline differences.
4. Remove transitional alias assumptions from code comments/docs.

Acceptance gate: Source code no longer depends on `bubble-table` or `bubbleup`; source references are updated to `teagrid` and `teanotify`.

## PHASE `GOMOD` — Dependency Wiring and Tag Pinning

1. Update `gommod/go.mod`:
   - Set go-tealeaves module requirements to `v0.1.0` where baseline tags are available.
   - Keep local `replace` directives during active development.
2. Remove `teagrid => teatree` replace alias and point `teagrid` to actual teagrid module path.
3. Confirm local dev resolution succeeds:
   - `go mod tidy`
   - `go build ./...`
4. Final tag verification pass:
   - confirm resolution against published `v0.1.0` tags
   - keep replaces in day-to-day development as needed after verification

Acceptance gate: `go.mod` is wired to real `teagrid`; alias removed; dependency resolution works for both local-progress mode and final tag verification mode.

## PHASE `VALIDATE` — Build and Smoke Verification

1. `go build ./...` in `gommod/`.
2. `go vet ./...` in `gommod/`.
3. `go test ./...` in `gommod/` (existing tests only).
4. `go build ./...` in `cmd/gomion/`.
5. Manual smoke test against a representative repo:
   - CommitTargetUI dependency tree rendering.
   - FileIntentUI tree navigation.
   - BatchAssignmentUI borders/layout.
   - Modal dialogs (choice, list, yes/no).
   - Status bar rendering.
   - Help visor behavior.

Acceptance gate: Builds and smoke checks pass; no significant behavioral regressions from baseline expectations.

## PHASE `DOCUMENT` — Baseline Record

1. Record validated go-tealeaves `v0.1.0` tag references.
2. Note workarounds or known issues discovered during validation.
3. Update checkpoint branch/tag if needed.

Acceptance gate: Baseline state is documented and reproducible.

## Risks

1. **Alias drift risk:** stale `teagrid => teatree` alias causes false confidence.
   Mitigation: explicit alias removal is a hard gate.
2. **Dependency drift:** transitive dependency mismatches may appear during tag pinning.
   Mitigation: run `go mod tidy` and full builds in validation.

## Completion Checklist

1. `CODE_MIGRATE` gate satisfied.
2. `GOMOD` gate satisfied.
3. `VALIDATE` gate satisfied.
4. `DOCUMENT` gate satisfied.
5. This plan no longer blocks BRANCH phase of `UPGRADE_V2_PLAN.md`.
