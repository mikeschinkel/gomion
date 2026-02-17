# GitHub Integration

**GitHub API Access**:
Use GitHub's Go SDK (google/go-github) rather than shelling out to `gh` CLI:
- No dependency on external `gh` binary
- No version compatibility issues
- Programmatic access to GitHub API

**Workflow Management**:
- Ensure all managed repos have appropriate `.github/workflows/*.yml`
- Templates should be flexible/configurable for different project needs
- Release workflow should run tests/lint/vet before tagging
- Integration with GoReleaser for compiled binaries

**Version Tagging**:
- Versions tagging configurable by Gomion or GitHub Actions
- Tagging only after passing validation: vet, lint, tests

### Important Definitions
- Repo — Git repository with one or more Go modules, non necessarily in the root.
- Root — Go executable, Go module or Go test package for Gomion to manage.
- Upstream — Go module that depends on a Target; Root is top-level Upstream
- Target — A Go module depended upon by an Upstream
- In-flux — Targets with changes since last reachable tag.
- Fileset — Collections of files within a Target grouped together for a commit.
- Prep — Prepare for commit: remvoe `replace`, run tidy, stage Fileset
- Validation — Ensure code is valid: vet, lint, tests

