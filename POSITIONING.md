# Gomion Positioning

## Category

**DevOps for Go**

Gomion creates and owns the "DevOps for Go" category — a space that, as of this writing, has no established leader. The positioning follows the principle from *The 22 Immutable Laws of Marketing*: if you can't be first in an existing category, create a new one.

## Tagline

> **Gomion — DevOps for Go**

## What "DevOps for Go" Means

"DevOps for Go" is the category. When people ask *"but what does it actually do?"*, we explain it as:

**Release engineering for Go modules** — the full lifecycle from commit to release, purpose-built for Go's module system.

Specifically, Gomion handles the workflows that Go developers currently manage with Makefiles, shell scripts, and manual coordination:

- Managing `replace` directives and `go.work` for multi-repo local development
- Orchestrating pre-commit validation (vet, test, lint, tidy) across dependency trees
- AI-assisted commit grouping and message generation
- Version tagging integrated with CI/CD
- Dependency cascade management (when you tag module A, update downstream modules that depend on A)
- Consistent project configuration across repos

The common thread: **if it requires a Makefile or a multi-step manual process today, Gomion should handle it.**

## Relationship with GoReleaser

This distinction is critical to get right.

**Gomion is complementary to GoReleaser, not competitive.**

GoReleaser is excellent at what it does: building binaries, packaging, publishing releases, managing changelogs. Gomion does not replicate any of that.

Gomion operates *upstream* of GoReleaser in the development pipeline:

```
[Developer workflow]     →  [Release pipeline]     →  [Distribution]
 Gomion's domain              GoReleaser's domain       Package managers, etc.

 - commit orchestration       - binary builds            - Homebrew
 - replace directive mgmt     - packaging                - APT/RPM
 - pre-commit validation      - changelog generation     - Docker Hub
 - version tagging            - GitHub/GitLab releases   - etc.
 - dependency cascades         - artifact signing
 - go.work management
```

When a Gomion user also uses GoReleaser, Gomion will trigger and integrate with GoReleaser at the appropriate point in the workflow. When a user does not use GoReleaser, Gomion still handles everything in its domain independently.

**How to talk about this:**
- "Gomion gets your code from working to tagged. GoReleaser gets your tagged code from repo to users' machines."
- "Gomion manages the commit-to-tag lifecycle. GoReleaser manages the tag-to-release lifecycle."
- "If you use GoReleaser, Gomion makes the workflow upstream of it smoother. If you don't, Gomion still handles everything you need."

**Never say or imply:**
- That Gomion replaces GoReleaser
- That GoReleaser is insufficient or lacking
- That you need Gomion instead of GoReleaser

## Naming Conventions

- **"Go" in human-facing copy** — taglines, docs, README, talks, videos
- **"Golang" in search-targeted contexts** — GitHub topics, SEO metadata, keyword-rich descriptions (e.g., "Gomion is a Golang DevOps tool that...")

This matches Go community convention. The language is "Go"; "Golang" is the search keyword.

## Audience Mental Model

Different audiences need different entry points into understanding Gomion:

**For Go developers managing multiple modules:**
"You know how you have Makefiles and scripts to manage replace directives, run tests across repos, and coordinate releases? Gomion replaces all of that with one tool."

**For Go developers with a single module:**
"Gomion handles your commit-to-release workflow — validation, tagging, and release — so you stop doing it manually."

**For people explaining Gomion to others (trainers, influencers, etc.):**
"Gomion is DevOps for Go. It's the missing piece between writing Go code and releasing it. It manages the full module lifecycle — commits, validation, versioning, dependency coordination — all purpose-built for how Go modules actually work. If your audience uses GoReleaser, Gomion is the perfect upstream complement."

## "DevOps for Go" vs "Go for DevOps"

This distinction is critical because search engines conflate the two, and readers may assume the wrong meaning if we don't address it head-on.

**"DevOps for Go"** (Gomion's category) means: DevOps tooling purpose-built for Go module development workflows — commit orchestration, validation, versioning, dependency cascades, and release engineering, all designed around how `go.mod`, `go.work`, and Go's module system actually work.

**"Go for DevOps"** (a different thing entirely) means: using the Go programming language to build DevOps infrastructure — writing tools, CLIs, and automation in Go because of its static binaries, performance, and deployment simplicity.

As of this writing, searching "DevOps for Go" returns results almost exclusively about "Go for DevOps":
- [DevOps ❤️ Golang](https://alexandre-couedelo.medium.com/devops-%EF%B8%8F-golang-5eaf6e064f0e) — Using Go to build DevOps tools
- [Golang for DevOps](https://devopscube.com/golang-for-devops/) — Learning Go for infrastructure automation

This confirms the category is unclaimed. Nobody is talking about DevOps *for* Go — they're all talking about Go *for* DevOps.

**The irony that works in our favor:** Teams that use Go for DevOps are themselves Go developers who need DevOps for their Go modules. Gomion is the tool they're missing. When a DevOps team writes infrastructure tooling in Go, they still need to manage commits, versioning, and releases of those Go modules — and that's exactly what Gomion does.

**How to talk about this:**
- "You've heard about using Go for DevOps. Gomion is the other direction — DevOps built specifically for Go."
- "If you write DevOps tools in Go, you still need DevOps for those Go modules. That's Gomion."
- "Gomion isn't about writing DevOps in Go. It's about bringing DevOps practices to Go module development."

## Relationship with GoLand

**Gomion is complementary to GoLand, not competitive.**

GoLand (by JetBrains) is currently one of the few tools that addresses aspects of "DevOps for Go" — offering integrated Git workflows, run configurations, and deployment tooling within its IDE:
- [GoLand for DevOps](https://www.jetbrains.com/go/devops/)
- [8 Common DevOps Problems and How to Solve Them with GoLand](https://blog.jetbrains.com/go/2025/09/17/8-common-devops-problems-and-how-to-solve-them-with-goland/)
- [GoLand DevOps workflows (LinkedIn)](https://www.linkedin.com/posts/bhavya-bojanapalli-1b29671a1_goland-devops-jetbrains-activity-7389171649973084160-EJVp/)

However, GoLand and Gomion operate at different layers:

```
[IDE-level workflows]              [Module lifecycle orchestration]
 GoLand's strengths                  Gomion's domain

 - Code editing & navigation         - Multi-repo replace directive mgmt
 - Integrated terminal & git UI      - Dependency cascade coordination
 - Run/debug configurations          - AI-assisted commit grouping
 - Refactoring tools                 - Pre-commit validation across repos
 - Built-in testing UI               - Version tagging with CI/CD integration
 - Code inspection & analysis        - go.work + go.mod consistency
```

GoLand gives developers a powerful environment to write and debug Go code. Gomion handles the cross-repo orchestration and release engineering workflows that live outside any single IDE session.

**How to talk about this:**
- "GoLand is where you write Go. Gomion is how you ship it."
- "Gomion works great alongside GoLand — run Gomion in GoLand's terminal to manage your commit-to-release workflow without leaving the IDE."
- "GoLand makes you productive within a project. Gomion coordinates across projects."

**Importantly:** Gomion is editor-agnostic. It works equally well from VS Code, Neovim, the standalone terminal, or GoLand's integrated terminal. This is a strength — teams with mixed editor preferences can all use the same release engineering workflow.

## Why This Category Works

1. **No incumbent** — Nobody owns "DevOps for Go" as a defined space (search results confirm the category is conflated with "Go for DevOps")
2. **Real pain** — Multi-module Go development involves significant manual orchestration that no existing tool addresses holistically
3. **Room to grow** — The category accommodates future features (GitHub workflow management, breaking change detection, etc.) without needing repositioning
4. **Clear differentiation** — Not a build tool, not a linter, not a release packager — a workflow orchestrator for the Go module lifecycle
5. **Natural audience crossover** — Teams using Go for DevOps are themselves Go developers who need exactly what Gomion provides
