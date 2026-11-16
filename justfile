linter := "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"
binary_name := "gomion"
install_path := "/usr/local/bin"
cache_backup := "/tmp/go-cache-backup.tar.gz"

# Every directory holding a go.mod, found rather than listed, so a new module
# needs no edit here. Worktrees under .endless are other checkouts, not modules.
modules := `find . -path ./.endless -prune -o -name go.mod -print | sed 's|/go.mod$||' | sort | tr '\n' ' '`

# The per-package test modules (gommod/<pkg>/test). They run with build tag
# "test", which compiles the exported test wrappers beside the package code
# (files marked //go:build test).
test_modules := `find ./gommod -path './gommod/*/test/go.mod' | sed 's|/go.mod$||' | sort | tr '\n' ' '`

# List recipes
help:
    @just --list

# Add every module in the repo to go.work; removes nothing, so entries outside it survive
work-use:
    @go work use {{modules}}

# Sync workspace with go work sync
work-sync:
    go work sync

# Run tidy, test, lint and vet
ensure-valid: tidy test lint vet
    @echo "All quality checks passed!"

# Run unit tests (gommod, gommod/*/test, test) with -tags test
test: work-use
    #!/usr/bin/env bash
    set -euo pipefail
    for m in ./gommod {{test_modules}} ./test; do
        echo "Running tests in $m..."
        (cd "$m" && go test -tags test -v ./...)
    done

# Run all tests with coverage and race detection
test-all: work-use
    #!/usr/bin/env bash
    set -euo pipefail
    echo "Running tests with coverage in ./gommod..."
    (cd gommod && go test -tags test -v -race -coverprofile=coverage.txt -covermode=atomic ./...)
    for m in {{test_modules}} ./test; do
        echo "Running tests with race detection in $m..."
        (cd "$m" && go test -tags test -v -race ./...)
    done
    echo "All tests passed!"

# Run E2E tests (slow, builds binary)
test-e2e:
    cd test && go test -tags test,e2e -v -run TestGomionBinary ./...

# Regenerate golden files in test/
test-update:
    cd test && go test -tags test ./... -update

# Run golangci-lint in gommod, cmd/gomion and every gommod/*/test module
lint: work-use
    #!/usr/bin/env bash
    set -euo pipefail
    for m in ./gommod ./cmd/gomion; do
        echo "Running linter in $m..."
        (cd "$m" && go run {{linter}} run ./... --timeout=5m)
    done
    for m in {{test_modules}}; do
        echo "Running linter in $m..."
        (cd "$m" && go run {{linter}} run --build-tags test ./... --timeout=5m)
    done

# Format code with gofmt
fmt:
    gofmt -s -w .

# Run go vet in gommod, cmd/gomion and every gommod/*/test module
vet: work-use
    #!/usr/bin/env bash
    set -euo pipefail
    for m in ./gommod ./cmd/gomion {{test_modules}}; do
        echo "Running go vet in $m..."
        (cd "$m" && go vet -tags test ./...)
    done

# Run go work sync, then go mod tidy in every module
tidy: work-use
    #!/usr/bin/env bash
    set -euo pipefail
    go work sync
    for m in {{modules}}; do
        echo "Running go mod tidy in $m..."
        (cd "$m" && go mod tidy)
    done

# Build the gomion binary to ./bin/
build:
    mkdir -p bin
    cd cmd/gomion && go build -o ../../bin/{{binary_name}} .
    @echo "Built to ./bin/{{binary_name}}"

# Install gomion to /usr/local/bin
install: build
    cp ./bin/{{binary_name}} {{install_path}}/{{binary_name}}
    @echo "Installed to {{install_path}}/{{binary_name}}"

# Clean build artifacts
clean:
    rm -rf bin
    rm -f gommod/coverage.txt test/coverage.txt
    cd gommod && go clean
    cd cmd/gomion && go clean
    cd test && go clean
    @echo "Clean complete!"

# Run all CI checks (fmt, vet, lint, test-all)
ci: fmt vet lint test-all
    @echo "All CI checks passed!"

# Back up the Go build cache (for reproducing version mismatch issues)
backup-cache:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -f "{{cache_backup}}" ]; then
        echo "Error: {{cache_backup}} already exists. Run 'just clear-cache-backup' first."
        exit 1
    fi
    tar czf "{{cache_backup}}" -C "$(go env GOCACHE)" .
    echo "Go build cache backed up to {{cache_backup}}"

# Restore the Go build cache from backup
restore-cache:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ ! -f "{{cache_backup}}" ]; then
        echo "Error: {{cache_backup}} not found. Run 'just backup-cache' first."
        exit 1
    fi
    cache="$(go env GOCACHE)"
    go clean -cache
    mkdir -p "$cache"
    tar xzf "{{cache_backup}}" -C "$cache"
    echo "Go build cache restored from {{cache_backup}}"

# Remove the cache backup file
clear-cache-backup:
    rm -f "{{cache_backup}}"
    @echo "Removed {{cache_backup}}"
