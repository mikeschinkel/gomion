Move gomtui onto tealayout's value Layout[K] from the tealayout redesign, and leave every gomtui model with only value receivers.

**1. Goldens first, on the current code.** Before any migration, add golden tests in gomtui's test module that record `View()` for CommitTargetModel, FileIntentModel, TaggingModel and BatchAssignmentModel at fixed sizes, once with the tree focused and once with the content pane focused. Hand them to Mike to review, so flaws in today's rendering are found and fixed or accepted before they become the reference.

**2. Move to go-tealeaves v0.6.0** in gommod's go.mod.

**3. Migrate each of the four owners** to the owner pattern:
- `layout()` builds a Layout[K] from model fields: visibility, solo modes, each pane's border style, normal and focus colours, and, for file-intent's right pane, whether it is framed (file content) or unframed (table).
- `relayout()` runs at the end of every Update. It calls Resolve with the model's hinters, then `WithSize` on each widget. The batch and tagging trees take the rectangle's height minus their heading line.
- Focus is a pane key field, moved with NextFocus/PrevFocus. Render draws the focus colour.
- View builds each pane's string, including the batch tree's heading, the tagging prompt and its "Loading..." state, and the right pane's content, then calls Render.
- teatree.DrillDownModel gets `WithBorderStyle(lipgloss.NewStyle())` so the layout draws its border.

**4. Keep the adapters' sizing rules** as SizeHint methods on gomtui values passed to Resolve: calculateDrillDownWidth; the wider of the heading or LayoutWidth plus 4 for the batch tree; LayoutWidth plus 4 with a minimum of 30 for the tagging tree; RequiredWidth for the file-intent tree; a minimum width of 10 for right panes. Then delete the seven adapter files and the code that re-points them before each render.

**5. AppModel's view stack** becomes a value StackLayoutModel holding model values, not pointers.

**6. Renames.** Every gomtui SetSize becomes a value-receiver WithSize returning the resized copy. DiffPaneModel.SetCursorLine becomes WithCursorLine and CommitTargetModel.TestSetRoot becomes WithRoot, both with value receivers. The commit-target right pane renders its module info from the model's scroll offset rather than through a callback.

**7. Goldens again.** Re-run the goldens, and show every difference to Mike to accept or fix.
