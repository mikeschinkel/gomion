2026-11-07, prior art from go-tealeaves E-2440:
`.endless/tasks/e-2440/release.sh` in go-tealeaves releases a multi-module
repo tier by tier. It reads the tags, tiers and release notes from
`release.json`, pushes behind an empty `[skip ci]` commit, then for each tier
tests the tier's modules on GitHub Actions, creates each tag and release with
`gh`, and polls proxy.golang.org until it serves them. It ends by testing
every module and deploying the docs. `setup.sh` and `modzip/` in the same
directory verify proposed tags before they exist, by serving zips of the
commit from a local file `GOPROXY`; their hashes match what sum.golang.org
will record. It answers EQ-123's question in practice: go.work for local
development, no `replace` in publishable modules (ED-1639, ED-1643).
