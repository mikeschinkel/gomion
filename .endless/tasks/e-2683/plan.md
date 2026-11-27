## Plan
1. In gommod and each test module that replaces bubbletea (test/ and gommod/<pkg>/test), delete the `replace charm.land/bubbletea/v2` line.
2. `go get charm.land/bubbletea/v2@v2.2.0` in gommod, which pulls x/ansi v0.12.0 and a newer ultraviolet requirement, then `go mod tidy` in each module (`just tidy`).
3. Build and run `just test`. Upstream's only incompatible API changes between v2.0.2 and v2.2.0 are two renumbered constants (KeyMediaRecord, MouseButton11), and neither gomion nor go-tealeaves uses them.
