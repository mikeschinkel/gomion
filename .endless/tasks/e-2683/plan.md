## Plan
1. In gommod and each test module that replaces bubbletea (test/ and gommod/<pkg>/test), delete the `replace charm.land/bubbletea/v2` line.
2. `go get charm.land/bubbletea/v2@v2.2.0` in gommod, which pulls x/ansi v0.12.0 and a newer ultraviolet requirement, then `go mod tidy` in each module (`just tidy`).
3. Build and run `just test`. Upstream's only incompatible API changes between v2.0.2 and v2.2.0 are two renumbered constants (KeyMediaRecord, MouseButton11), and neither gomion nor go-tealeaves uses them.
4. Guard the JediTerm fix so losing it costs minutes, not a day: add the CBT guard test (P6), and leave symptom-first comments where a diagnosis or a change has to pass. Those are the program-options block in gomtui/tui.go, the ultraviolet replace in each go.mod, and the GOMION_TUI_TRACE setup (P7–P9). The owner chose code comments over a CLAUDE.md entry, because CLAUDE.md loads into every session and most sessions don't touch the TUI.
