# Makefile for ent-extensions-tutorial
# Ent v0.14.6 extensions tutorial — codegen + demo

GO ?= go

.PHONY: all help deps tidy download generate gen run start gen-run build test vet fmt lint clean clean-ent clean-all ci

help: ## Show available make targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'

# ── Dependencies ──────────────────────────────────────────────

deps: tidy download ## Install and tidy Go modules

tidy: ## go mod tidy
	$(GO) mod tidy

download: ## go mod download
	$(GO) mod download

# ── Code generation ───────────────────────────────────────────

generate: ## Run Ent codegen with all extensions
	cd cmd/generate && $(GO) run .

gen: generate ## Alias for generate

# ── Build / run ───────────────────────────────────────────────

build: ## Build all packages
	$(GO) build ./...

run: build ## Run the tutorial demo (does NOT regenerate code; use gen-run to regenerate first)
	$(GO) run ./cmd/tutorial

start: run ## Build and run the tutorial demo

gen-run: generate run ## Regenerate code, then run the tutorial demo

# ── Quality checks ────────────────────────────────────────────

test: ## Run all tests
	$(GO) test ./...

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Format Go source files
	$(GO) fmt ./...

lint: ## Run golangci-lint if installed
	@command -v golangci-lint >/dev/null 2>&1 || { echo "golangci-lint not installed, skipping"; exit 0; }
	golangci-lint run

# ── Cleaning ──────────────────────────────────────────────────

clean: ## Clean Go build/test cache
	$(GO) clean -cache

clean-ent: ## Remove only Ent-generated code under ent/ (keeps schema/, mixin/, extension/, template/)
	@find ent -type f \
		! -path 'ent/schema/*' \
		! -path 'ent/mixin/*' \
		! -path 'ent/extension/*' \
		! -path 'ent/template/*' \
		-delete
	@find ent -type d -empty -delete
	@echo "Ent generated files removed. Run 'make generate' to restore."

clean-all: clean clean-ent ## Clean Go cache, all Ent-generated code, and the SQLite database
	@rm -f ent.db
	@echo "SQLite database removed."

# ── Default ───────────────────────────────────────────────────

all: deps generate build test ## Deps → codegen → build → test (default)

ci: fmt vet test ## CI checks: format, vet, test
