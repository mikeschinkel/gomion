Releasing go-cfgstore (E-2209) means releasing its local dependency chain leaves-first: go-dt, go-cliutil and others, each with uncommitted work and `replace` directives that cannot be committed. Gomion was built to do this. It traces a module's dependencies to a leaf, then commits, versions and pushes that leaf before moving back up the tree. Its workflow is TUI-centric and unfinished, so an agent cannot drive it.

Mike's intent: gomion serves a team managing its own reusable packages, not an npm-style tree of thousands of third-party ones.
