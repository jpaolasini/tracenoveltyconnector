GOLANGCI_LINT_VERSION := v2.16.0
GOVULNCHECK_VERSION   := v1.11.0
GITLEAKS_VERSION      := v8.30.1

BIN := $(CURDIR)/bin
export GOBIN := $(BIN)

.DEFAULT_GOAL := help
.PHONY: help tools hooks fmt lint test vuln secrets tidy check

help: ## List targets
	@grep -E '^[a-z]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "%-10s %s\n", $$1, $$2}'

tools: ## Install pinned tools into ./bin
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	go install github.com/zricethezav/gitleaks/v8@$(GITLEAKS_VERSION)

hooks: ## Enable the git hooks in .githooks
	git config core.hooksPath .githooks

fmt: ## Format the code
	$(BIN)/golangci-lint fmt

lint: ## Static analysis and architecture rules
	$(BIN)/golangci-lint run

test: ## All tests, with race detector and coverage
	go test -race -shuffle=on -covermode=atomic -coverprofile=coverage.out ./...

vuln: ## Known vulnerabilities in reachable code
	$(BIN)/govulncheck ./...

secrets: ## Secrets in git history
	$(BIN)/gitleaks git --redact .

tidy: ## Verify go.mod and go.sum are tidy
	go mod tidy -diff

check: lint test vuln secrets tidy ## Everything; run in parallel with: make -j4 check
