GOLANGCI_LINT_VERSION := v2.16.0
GOVULNCHECK_VERSION   := v1.11.0
GITLEAKS_VERSION      := v8.30.1

COVERAGE_MIN := 95
FUZZ_TIME    := 15s

BIN := $(CURDIR)/bin
export GOBIN := $(BIN)

.DEFAULT_GOAL := help
.PHONY: help tools tool-lint tool-vuln tool-secrets hooks fmt lint test cover fuzz vuln secrets tidy check

help: ## List targets
	@grep -E '^[a-z]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "%-10s %s\n", $$1, $$2}'

tools: tool-lint tool-vuln tool-secrets ## Install pinned tools into ./bin

tool-lint:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

tool-vuln:
	go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)

tool-secrets:
	go install github.com/zricethezav/gitleaks/v8@$(GITLEAKS_VERSION)

hooks: ## Enable the git hooks in .githooks
	git config core.hooksPath .githooks

fmt: ## Format the code
	$(BIN)/golangci-lint fmt

lint: ## Static analysis and architecture rules
	$(BIN)/golangci-lint run

test: ## All tests, with race detector and coverage
	go test -race -shuffle=on -covermode=atomic -coverprofile=coverage.out ./...

cover: test ## Tests, failing if total coverage is below COVERAGE_MIN
	@go tool cover -func=coverage.out | awk -v min=$(COVERAGE_MIN) ' \
		/^total:/ { found = 1; sub("%", "", $$3); total = $$3 } \
		END { \
			if (!found) { print "no coverage total found"; exit 1 } \
			printf "total coverage %s%%, minimum %s%%\n", total, min; \
			exit (total + 0 < min + 0) \
		}'

fuzz: ## Run every fuzz test for FUZZ_TIME
	@set -e; for package in $$(go list ./...); do \
		targets=$$(go test -list '^Fuzz' $$package); \
		for target in $$(echo "$$targets" | grep '^Fuzz' || true); do \
			echo "fuzzing $$package $$target"; \
			go test -run '^$$' -fuzz "^$$target$$" -fuzztime $(FUZZ_TIME) $$package; \
		done; \
	done

vuln: ## Known vulnerabilities in reachable code
	$(BIN)/govulncheck ./...

secrets: ## Secrets in git history
	$(BIN)/gitleaks git --redact .

tidy: ## Verify go.mod and go.sum are tidy
	go mod tidy -diff

check: lint cover vuln secrets tidy ## Everything except fuzzing; run in parallel with: make -j4 check
