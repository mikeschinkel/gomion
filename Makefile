.PHONY: help work-use test test-all lint build install clean fmt vet tidy ci ensure-valid work-sync checkpoint backup-cache restore-cache clear-cache-backup

LINTER = "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"
BINARY_NAME = gomion
INSTALL_PATH = /usr/local/bin
GOCACHE_DIR := $(shell go env GOCACHE)
CACHE_BACKUP := /tmp/go-cache-backup.tar.gz

# Default target
help:
	@echo "Available targets:"
	@echo "  make help         - Show this help message"
	@echo "  make build        - Build the gomion binary to ./bin/"
	@echo "  make install      - Install gomion to $(INSTALL_PATH)"
	@echo "  make test         - Run unit tests (gommod, gommod/*/test, test) with -tags test"
	@echo "  make test-all     - Run all tests with coverage and race detection"
	@echo "  make lint         - Run golangci-lint"
	@echo "  make fmt          - Format code with gofmt"
	@echo "  make vet          - Run go vet"
	@echo "  make tidy         - Run go mod tidy (all modules)"
	@echo "  make work-sync    - Sync workspace with go work sync"
	@echo "  make work-use     - Add gommod/*/test modules to go.work"

	@echo "  make clean        - Clean build artifacts"
	@echo "  make ci           - Run all CI checks (fmt, vet, lint, test-all)"
	@echo "  make ensure-valid - Run quality checks (tidy, test, lint, vet)"
	@echo "  make test-e2e     - Run E2E tests (requires build)"
	@echo "  make test-update  - Regenerate golden files"
	@echo "  make checkpoint   - Create checkpoint branch and reset main (saves work)"
	@echo "                      Use TAG=name to add suffix: checkpoint-<timestamp>-<tag>"
	@echo "  make backup-cache     - Backup Go build cache (for testing version mismatch)"
	@echo "  make restore-cache    - Restore Go build cache from backup"
	@echo "  make clear-cache-backup - Remove the cache backup file"

# Go environment (requires jsonv2 experiment)
GOEXPERIMENT ?= jsonv2
GO := GOEXPERIMENT=$(GOEXPERIMENT) go

# Ensure all quality checks pass
ensure-valid: tidy test lint vet
	@echo "All quality checks passed!"

# Sync workspace
work-sync:
	@echo "Syncing workspace..."
	@go work sync

# Per-package test modules (gommod/<pkg>/test), each with its own go.mod.
# They run with build tag "test", which compiles the exported test wrappers
# beside the package code (files marked //go:build test).
TEST_MODULES := $(patsubst %/go.mod,%,$(sort $(wildcard gommod/*/test/go.mod)))
TEST_TAGS := -tags test

# go.work is local and gitignored, so add the test modules to it before any
# recipe that runs in them; go work use is a no-op for modules already listed.
work-use:
	@go work use $(TEST_MODULES)

# Run unit tests: gommod, every per-package test module, and test/
test: work-use
	@echo "Running tests in gommod..."
	@cd gommod && $(GO) test $(TEST_TAGS) -v ./... || exit 1
	@for m in $(TEST_MODULES); do \
		echo "Running tests in $$m..."; \
		(cd $$m && $(GO) test $(TEST_TAGS) -v ./...) || exit 1; \
	done
	@echo "Running tests in test module..."
	@cd test && $(GO) test $(TEST_TAGS) -v ./... || exit 1

# Run E2E tests (slow, builds binary)
test-e2e:
	@echo "Running E2E tests..."
	@cd test && $(GO) test -v -tags e2e -run TestGomionBinary ./... || exit 1

# Regenerate golden files
test-update:
	@echo "Updating golden files in test..."
	@cd test && $(GO) test -update ./... || exit 1

# Run all tests with coverage and race detection
test-all: work-use
	@echo "Running tests with coverage in gommod..."
	@cd gommod && $(GO) test $(TEST_TAGS) -v -race -coverprofile=coverage.txt -covermode=atomic ./... || exit 1
	@for m in $(TEST_MODULES); do \
		echo "Running tests with race detection in $$m..."; \
		(cd $$m && $(GO) test $(TEST_TAGS) -v -race ./...) || exit 1; \
	done
	@echo "Running tests with race detection in test module..."
	@cd test && $(GO) test $(TEST_TAGS) -v -race ./... || exit 1
	@echo "All tests passed!"

# Run linter
lint:
	@echo "Running linter in gommod..."
	@cd gommod && $(GO) run $(LINTER) run ./... --timeout=5m || exit 1
	@echo "Running linter in cmd/gomion..."
	@cd cmd/gomion && $(GO) run $(LINTER) run ./... --timeout=5m || exit 1

# Format code
fmt:
	@echo "Formatting code..."
	@gofmt -s -w .

# Run go vet
vet: work-use
	@echo "Running go vet in gommod..."
	@cd gommod && $(GO) vet ./... || exit 1
	@echo "Running go vet in cmd/gomion..."
	@cd cmd/gomion && $(GO) vet ./... || exit 1
	@for m in $(TEST_MODULES); do \
		echo "Running go vet in $$m..."; \
		(cd $$m && $(GO) vet $(TEST_TAGS) ./...) || exit 1; \
	done

# Run go mod tidy for all modules
tidy: work-use
	@echo "Running go work sync..."
	@go work sync
	@echo "Running go mod tidy in gommod..."
	@cd gommod && $(GO) mod tidy || exit 1
	@echo "Running go mod tidy in cmd/gomion..."
	@cd cmd/gomion && $(GO) mod tidy || exit 1
	@echo "Running go mod tidy in test..."
	@cd test && $(GO) mod tidy || exit 1
	@for m in $(TEST_MODULES); do \
		echo "Running go mod tidy in $$m..."; \
		(cd $$m && $(GO) mod tidy) || exit 1; \
	done

# Build the gomion binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p bin
	@cd cmd/gomion && $(GO) build -o ../../bin/$(BINARY_NAME) . || exit 1
	@echo "Built to ./bin/$(BINARY_NAME)"

# Install gomion to system path
install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	@cp ./bin/$(BINARY_NAME) $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "Installed to $(INSTALL_PATH)/$(BINARY_NAME)"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin
	@rm -f gommod/coverage.txt test/coverage.txt
	@cd gommod && $(GO) clean
	@cd cmd/gomion && $(GO) clean
	@cd test && $(GO) clean
	@echo "Clean complete!"

# Run all CI checks locally
ci: fmt vet lint test-all
	@echo "All CI checks passed!"

# Create checkpoint branch with current changes
# Usage: make checkpoint [TAG=name]
checkpoint:
	@CURRENT_BRANCH=$$(git branch --show-current); \
		git add . ; \
		git commit -m "checkpoint" > /dev/null 2>&1; \
		TIMESTAMP=$$(date +%Y-%m-%d_%H.%M.%S); \
		BRANCH="checkpoint-$$TIMESTAMP"; \
		if [ -n "$(TAG)" ]; then BRANCH="$$BRANCH-$(TAG)"; fi; \
		git switch -c $$BRANCH 2>&1 | sed 's/Switched to a //'; \
		git switch $$CURRENT_BRANCH > /dev/null 2>&1; \
		git reset --soft HEAD^ > /dev/null

# Backup Go build cache (for reproducing version mismatch issues)
backup-cache:
	@if [ -f "$(CACHE_BACKUP)" ]; then \
		echo "Error: $(CACHE_BACKUP) already exists. Run 'make clear-cache-backup' first."; \
		exit 1; \
	fi
	@tar czf "$(CACHE_BACKUP)" -C "$(GOCACHE_DIR)" .
	@echo "Go build cache backed up to $(CACHE_BACKUP)"

# Restore Go build cache from backup
restore-cache:
	@if [ ! -f "$(CACHE_BACKUP)" ]; then \
		echo "Error: $(CACHE_BACKUP) not found. Run 'make backup-cache' first."; \
		exit 1; \
	fi
	@go clean -cache
	@mkdir -p "$(GOCACHE_DIR)"
	@tar xzf "$(CACHE_BACKUP)" -C "$(GOCACHE_DIR)"
	@echo "Go build cache restored from $(CACHE_BACKUP)"

# Remove the cache backup file
clear-cache-backup:
	@rm -f "$(CACHE_BACKUP)"
	@echo "Removed $(CACHE_BACKUP)"
