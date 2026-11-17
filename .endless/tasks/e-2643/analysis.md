Mike's answers on 2026-11-16: rename all 21 model and modal SetSize methods to WithSize, each returning the resized copy (S1 B); fold in SetCursorLine and TestSetRoot as value-receiver WithCursorLine and WithRoot (S3 A), so every gomtui model has only value receivers.

S2 B (change tealayout rather than keep pointer adapters) grew into the tealayout redesign this task is blocked by: the layout becomes a value Layout[K] the owner builds, Resolve returns pane rectangles, and Render draws borders and the focus colour. This task moves every gomtui owner to that pattern.

Q1 A (2026-11-16): visual regressions are caught by golden files of each migrated model's View, recorded on the current code before migrating. Mike reviews them first, since today's rendering may itself be flawed, and then reviews every difference after the migration.

The seven adapters are deleted, but their logic moves rather than goes. Their width rules become SizeHint methods; their headings, prompt and loading text move into View; their focus colour switching moves to tealayout's Render; and the right-pane callbacks become direct rendering in View. Only the widget pointer and the re-pointing before each render are dropped, and those caused the bug. Mike asked about this on 2026-11-16.

Decided without asking and shown to Mike: DrillDownModel's own border is turned off with WithBorderStyle so the layout draws it like every other pane's; each owner uses the pane key type tealayout's TreeContentLayout function defines, unless its panes differ; each owner has its own layout() and relayout(); AppModel holds the view stack and the models it pushes as values; the done-check is just test, just vet, and just lint with no new findings.
