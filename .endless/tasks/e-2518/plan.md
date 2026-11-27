## Plan
1. When a gomion release is planned, re-check the state of the upstream ultraviolet PR and of the JediTerm CBT fix, since either could remove the need for the fork.
2. Compare the two ways a release can build against the ultraviolet fork: a `replace` to the pushed fork at github.com/mikeschinkel/ultraviolet (cheap; builds from a clone, in CI and in GoReleaser, but `go install ...@version` refuses modules with a replace), or forks under our own module path (makes `go install` work, but bubbletea imports ultraviolet by its upstream path, so bubbletea, and possibly lipgloss and bubbles, would need forking too).
3. Record the choice as the outcome. The current leaning, from the E-2512 discussion, is the pushed-fork replace plus GoReleaser binaries.
