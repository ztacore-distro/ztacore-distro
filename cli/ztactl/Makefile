# ztactl CLI Makefile

BINARY_NAME := ztactl
MAIN_PATH := ./cmd/ztactl

.PHONY: all build test clean help run

all: build

build: ## Build the ztactl binary
	@go build -ldflags="-s -w" -o $(BINARY_NAME) $(MAIN_PATH)

run: ## Run ztactl directly
	@go run $(MAIN_PATH) $(ARGS)

test: ## Run tests
	@go test ./...

clean: ## Clean build artifacts
	@rm -f $(BINARY_NAME)

demo: ## Run demo via CLI
	@go run $(MAIN_PATH) demo

deploy: ## Deploy via CLI (requires --values flag)
	@go run $(MAIN_PATH) deploy --values values.yaml --overlay prod

evidence: ## Generate evidence via CLI
	@go run $(MAIN_PATH) evidence --output evidence.json

version: ## Print version
	@go run $(MAIN_PATH) version

help: ## Show help
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
