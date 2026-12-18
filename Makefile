.DEFAULT_GOAL := help

GO ?= go
GOLANGCI_LINT ?= golangci-lint
MARKDOWNLINT ?= markdownlint-cli2
VALE ?= vale
LYCHEE ?= lychee
OPENSPEC ?= openspec

.PHONY: help build test test-race test-integration lint lint-docs fmt fmt-check vulncheck openspec-validate check release-snapshot

help: ## Show available commands
	@awk 'BEGIN { FS = ":.*## " } /^[a-zA-Z0-9_-]+:.*## / { printf "%-22s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

build: ## Build the FileHook CLI
	$(GO) build ./cmd/filehook

test: ## Run unit tests
	$(GO) test ./...

test-race: ## Run tests with the Go race detector
	$(GO) test -race ./...

test-integration: ## Run integration-tagged tests
	$(GO) test -tags=integration ./...

lint: ## Run golangci-lint
	$(GOLANGCI_LINT) run

lint-docs: ## Check prose, Markdown, and links
	$(VALE) README.md AGENTS.md CONTRIBUTING.md CODE_OF_CONDUCT.md CHANGELOG.md .github/copilot-instructions.md .github/pull_request_template.md docs openspec
	$(MARKDOWNLINT) "**/*.md"
	$(LYCHEE) --config .lychee.toml README.md "**/*.md"

fmt: ## Format Go source files
	$(GO) fmt ./...

fmt-check: ## Verify Go source files are formatted
	@unformatted="$$(gofmt -l .)"; if [ -n "$$unformatted" ]; then printf '%s\n' "$$unformatted"; exit 1; fi

vulncheck: ## Scan dependencies and packages with govulncheck
	$(GO) run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...

openspec-validate: ## Validate OpenSpec changes and specifications
	$(OPENSPEC) validate --all

check: fmt-check test lint lint-docs vulncheck openspec-validate ## Run local pre-submission checks

release-snapshot: ## Build an unpublished GoReleaser snapshot
	goreleaser release --snapshot --clean
