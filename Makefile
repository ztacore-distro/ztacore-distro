# ZTA Core Distro Makefile
# Provides targets for demo, build, test, lint, scan, release, evidence, clean

SHELL := /bin/bash
.DEFAULT_GOAL := help

# Version info
VERSION ?= $(shell cat VERSION 2>/dev/null || echo "0.0.0-dev")
GIT_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Go settings
GO_VERSION := 1.26.12
# Go Cryptographic Module version linked by FIPS builds (CMVP cert #5581).
FIPS_MODULE_VERSION := v1.26.0
# Build output directory, relative to the repo root (CLI) or each module (operators).
BIN_DIR ?= bin
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)
GO_BUILD_LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(GIT_COMMIT) -X main.date=$(BUILD_DATE)

# Directories
ROOT_DIR := $(shell pwd)
OPERATORS_DIR := $(ROOT_DIR)/operators
CLI_DIR := $(ROOT_DIR)/cli/ztactl
CHARTS_DIR := $(ROOT_DIR)/charts/ztacore
DEMO_DIR := $(ROOT_DIR)/demo
COMPLIANCE_DIR := $(ROOT_DIR)/compliance
CHART_VERSION ?= $(shell awk '/^version:/{print $$2; exit}' $(CHARTS_DIR)/Chart.yaml 2>/dev/null || echo "$(VERSION)")

# Tool versions
GOLANGCI_LINT_VERSION := v2.15.0
HADOLINT_VERSION := v2.12.0
KUBESCORE_VERSION := v1.17.0
TRIVY_VERSION := v0.76.2
CHECKOV_VERSION := 3.2.151
KIND_VERSION := v0.24.0
HELM_VERSION := v3.14.0
GORELEASER_VERSION := v2.3.0
COSIGN_VERSION := v2.2.0
SYFT_VERSION := v0.17.0

# Image registries
GHCR_REGISTRY ?= ghcr.io
IRONBANK_REGISTRY := registry1.dso.mil/ironbank
PROJECT_NAME ?= ztacore-distro

# Colors for output
RED := \033[0;31m
GREEN := \033[0;32m
YELLOW := \033[1;33m
BLUE := \033[0;34m
NC := \033[0m # No Color

.PHONY: help
help: ## Show this help message
	@echo "$(BLUE)ZTA Core Distro - DoD IL4/IL5 Zero Trust Distribution$(NC)"
	@echo ""
	@echo "$(GREEN)Available targets:$(NC)"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo ""
	@echo "$(BLUE)Version:$(NC) $(VERSION) | $(BLUE)Commit:$(NC) $(GIT_COMMIT) | $(BLUE)Date:$(NC) $(BUILD_DATE)"

.PHONY: demo
demo: ## Run 5-minute local demo on kind (kind cluster + full stack)
	@echo "$(BLUE)=== ZTA Core Distro Demo ===$(NC)"
	@$(MAKE) -C $(DEMO_DIR) demo

.PHONY: build
build: build-operators build-cli build-chart ## Build all components (operators, CLI, Helm chart)

.PHONY: build-operators
build-operators: ## Build all operators
	@echo "$(BLUE)Building operators...$(NC)"
	@for dir in $(OPERATORS_DIR)/*/; do \
		if [ -f "$$dir/go.mod" ]; then \
			echo "  Building $$(basename $$dir)..."; \
			(cd $$dir && go build -ldflags="$(GO_BUILD_LDFLAGS)" -o $(BIN_DIR)/manager ./cmd/manager); \
		fi; \
	done

.PHONY: build-cli
build-cli: ## Build ztactl CLI
	@echo "$(BLUE)Building CLI...$(NC)"
	@cd $(CLI_DIR)/cmd/ztactl && go build -ldflags="$(GO_BUILD_LDFLAGS)" -o $(ROOT_DIR)/$(BIN_DIR)/ztactl .

.PHONY: build-fips
build-fips: BIN_DIR = bin/fips
build-fips: export GOFIPS140 = $(FIPS_MODULE_VERSION)
build-fips: build-operators build-cli ## Build FIPS 140-3 variants of all binaries

.PHONY: fips-build-report
fips-build-report: build-fips ## Generate machine-readable FIPS build report
	@bash scripts/fips-build-report.sh dist/fips-build-report.json

.PHONY: fips-image-inventory
fips-image-inventory: ## Generate FIPS image inventory from values-fips overlay
	@python3 scripts/fips-image-inventory.py --values charts/ztacore/values-fips.yaml --config-values charts/ztacore/values.yaml --provenance config/fips-upstream-provenance.json --output dist/fips-image-inventory.json

.PHONY: fips-evidence-report
fips-evidence-report: fips-build-report fips-image-inventory ## Generate machine-readable FIPS evidence report
	@python3 scripts/fips-evidence-report.py --build-report dist/fips-build-report.json --image-inventory dist/fips-image-inventory.json --output dist/fips-evidence.json --profile fips --chart-version $(CHART_VERSION)

.PHONY: fips-evidence-oscal
fips-evidence-oscal: ## Convert dist/fips-evidence.json to OSCAL component-definition fragment
	@python3 scripts/fips-evidence-to-oscal.py --input dist/fips-evidence.json --output dist/fips-evidence.oscal.json

.PHONY: fips-deploy-plan
fips-deploy-plan: ## Render FIPS profile manifests without deploying
	@mkdir -p dist
	@helm template ztacore-fips $(CHARTS_DIR) --namespace ztacore-system -f $(CHARTS_DIR)/values-fips.yaml > dist/fips-deploy-plan.yaml
	@python3 scripts/fips-deploy-plan-check.py --manifest dist/fips-deploy-plan.yaml --values $(CHARTS_DIR)/values-fips.yaml --output dist/fips-deploy-plan.json

.PHONY: fips-evidence-package
fips-evidence-package: ## Inventory available FIPS evidence artifacts without assembling a package
	@mkdir -p dist
	@python3 scripts/fips-evidence-package-check.py --dist dist --output dist/fips-evidence-package.json

.PHONY: fips-runtime-smoke
fips-runtime-smoke: ## Run best-effort FIPS runtime smoke (requires kubectl context; MODE=strict|observe, TLS_TARGETS_FILE=...)
	@bash scripts/fips-runtime-smoke.sh --mode $(or $(MODE),observe) --output dist/fips-runtime-smoke.json --namespace $(or $(NAMESPACE),ztacore-system) --expected-version $(FIPS_MODULE_VERSION) $(if $(TLS_TARGETS_FILE),--tls-targets-file $(TLS_TARGETS_FILE),)

.PHONY: fips-policy-eval-check
fips-policy-eval-check: ## Observe local Cedar/Rego policy tests without cluster claims
	@python3 scripts/fips-policy-eval-check.py --output dist/fips-policy-eval.json

.PHONY: fips-stig-scan-readiness
fips-stig-scan-readiness: ## Inspect local STIG readiness inputs without scan or FIPS claims
	@python3 scripts/fips-stig-scan-readiness-check.py --output dist/fips-stig-scan-readiness.json

.PHONY: fips-mtls-readiness
fips-mtls-readiness: ## Inspect local mTLS readiness inputs without live FIPS cipher claims
	@mkdir -p dist
	@python3 scripts/fips-mtls-readiness-check.py --output dist/fips-mtls-readiness.json

.PHONY: fips-operator-runtime-readiness
fips-operator-runtime-readiness: ## Inspect operator runtime readiness inputs without live FIPS claims
	@mkdir -p dist
	@python3 scripts/fips-operator-runtime-readiness-check.py --output dist/fips-operator-runtime-readiness.json

.PHONY: fips-ztactl-runtime-readiness
fips-ztactl-runtime-readiness: ## Inspect ztactl runtime readiness inputs without live FIPS claims
	@mkdir -p dist
	@python3 scripts/fips-ztactl-runtime-readiness-check.py --output dist/fips-ztactl-runtime-readiness.json

.PHONY: fips-tls-readiness
fips-tls-readiness: ## Inspect TLS readiness inputs without live FIPS cipher claims
	@mkdir -p dist
	@python3 scripts/fips-tls-readiness-check.py --output dist/fips-tls-readiness.json

.PHONY: fips-spire-readiness
fips-spire-readiness: ## Inspect SPIRE runtime readiness inputs without live FIPS claims
	@mkdir -p dist
	@python3 scripts/fips-spire-readiness-check.py --output dist/fips-spire-readiness.json

.PHONY: test-fips-scripts
test-fips-scripts: ## Run FIPS script smoke tests
	@bash scripts/test-values-fips.sh
	@bash scripts/test-fips-image-base-check.sh
	@bash scripts/test-fips-distroless-check.sh
	@bash scripts/test-fips-runtime-smoke.sh
	@python3 scripts/test-fips-image-inventory.py
	@bash scripts/test-fips-cedar-report.sh
	@$(MAKE) test-cedar-fips
	@python3 scripts/test-fips-host-config-check.py
	@python3 scripts/test-fips-deployment-guide.py
	@python3 scripts/test-fips-kind-readiness-check.py
	@python3 scripts/test-fips-cavp-readiness-check.py
	@python3 scripts/test-fips-deploy-plan.py
	@python3 scripts/test-fips-evidence-package-check.py
	@python3 scripts/test-fips-oscal-check.py
	@python3 scripts/test-fips-doc-claim-check.py
	@python3 scripts/test-fips-policy-eval-check.py
	@python3 scripts/test-fips-stig-scan-readiness-check.py
	@python3 scripts/test-fips-mtls-readiness-check.py
	@python3 scripts/test-fips-operator-runtime-readiness-check.py
	@python3 scripts/test-fips-ztactl-runtime-readiness-check.py
	@python3 scripts/test-fips-tls-readiness-check.py
	@python3 scripts/test-fips-spire-readiness-check.py
	@bash scripts/test-fips-spire-svid-probe.sh
	@bash scripts/test-fips-tls-probe.sh
	@python3 scripts/test-fips-evidence-report.py
	@python3 scripts/test-fips-evidence-to-oscal.py

.PHONY: build-fips-distroless
build-fips-distroless: ## Build opt-in distroless-minimal FIPS-linked images
	@for dir in $(OPERATORS_DIR)/*/; do \
		if [ -f "$$dir/Dockerfile.distroless" ]; then \
			name=$$(basename $$dir); \
			docker buildx build --load --build-arg GOFIPS140=v1.26.0 -f "$$dir/Dockerfile.distroless" -t "$(GHCR_REGISTRY)/$(PROJECT_NAME)/$$name:fips-distroless" "$$dir"; \
		fi; \
	done
	@docker buildx build --load --build-arg GOFIPS140=v1.26.0 -f "$(CLI_DIR)/Dockerfile.distroless" -t "$(GHCR_REGISTRY)/$(PROJECT_NAME)/ztactl:fips-distroless" "$(CLI_DIR)"

.PHONY: test-cedar-fips
test-cedar-fips: ## Run Cedar/aws-lc-rs FIPS evaluator tests
	@cargo test --manifest-path $(ROOT_DIR)/cedar-evaluator/Cargo.toml

.PHONY: build-cedar-fips
build-cedar-fips: ## Build the opt-in Cedar FIPS evaluator image
	@docker buildx build --load -f $(ROOT_DIR)/cedar-evaluator/Dockerfile -t "$(GHCR_REGISTRY)/$(PROJECT_NAME)/cedar-evaluator:fips" $(ROOT_DIR)/cedar-evaluator

.PHONY: build-chart
build-chart: ## Package Helm chart
	@echo "$(BLUE)Packaging Helm chart...$(NC)"
	@helm dependency update $(CHARTS_DIR)
	@helm package $(CHARTS_DIR) -d $(ROOT_DIR)/dist

.PHONY: test
test: test-unit test-integration test-conformance ## Run all tests

.PHONY: test-unit
test-unit: ## Run unit tests
	@echo "$(BLUE)Running unit tests...$(NC)"
	@for dir in $(OPERATORS_DIR)/*/; do \
		if [ -f "$$dir/go.mod" ]; then \
			echo "  Testing $$(basename $$dir)..."; \
			(cd $$dir && go test -v ./... -count=1); \
		fi; \
	done
	@echo "  Testing cli/ztactl..."
	@cd $(CLI_DIR) && go test -v ./... -count=1

.PHONY: test-integration
test-integration: ## Run integration tests (requires kind cluster)
	@echo "$(BLUE)Running integration tests...$(NC)"
	@if command -v ginkgo >/dev/null 2>&1; then \
		ginkgo -v ./tests/integration/...; \
	else \
		echo "$(YELLOW)ginkgo not installed, skipping integration tests$(NC)"; \
	fi

.PHONY: test-conformance
test-conformance: ## Run policy conformance tests
	@echo "$(BLUE)Running policy conformance tests...$(NC)"
	@if command -v opa >/dev/null 2>&1; then \
		opa test $(ROOT_DIR)/policies/rego/ -v; \
	else \
		echo "$(YELLOW)opa not installed, skipping Rego tests$(NC)"; \
	fi
	@if command -v cedar >/dev/null 2>&1; then \
		cedar test $(ROOT_DIR)/policies/cedar/; \
	else \
		echo "$(YELLOW)cedar not installed, skipping Cedar tests$(NC)"; \
	fi

.PHONY: lint
lint: lint-go lint-docker lint-markdown lint-yaml ## Run all linters

.PHONY: lint-go
lint-go: ## Run golangci-lint on each module
	@echo "$(BLUE)Running golangci-lint...$(NC)"
	@for dir in operators/* cli/ztactl; do \
		if [ -f "$$dir/go.mod" ]; then \
			echo "$(BLUE)Linting $$dir...$(NC)"; \
			(cd $$dir && golangci-lint run --timeout=5m ./...) || exit 1; \
		fi; \
	done

.PHONY: lint-docker
lint-docker: ## Run hadolint on Dockerfiles
	@echo "$(BLUE)Running hadolint...$(NC)"
	@find . -name "Dockerfile*" -type f | xargs -r hadolint

.PHONY: lint-markdown
lint-markdown: ## Run markdownlint
	@echo "$(BLUE)Running markdownlint...$(NC)"
	@markdownlint "**/*.md" --ignore node_modules --ignore dist

.PHONY: lint-yaml
lint-yaml: ## Run yamllint
	@echo "$(BLUE)Running yamllint...$(NC)"
	@yamllint -c .yamllint.yaml . | grep -E "error" && exit 1 || true

.PHONY: scan
scan: scan-trivy scan-checkov scan-kube-score ## Run all security scans

.PHONY: scan-trivy
scan-trivy: ## Run Trivy filesystem and image scans
	@echo "$(BLUE)Running Trivy scans...$(NC)"
	@trivy fs --severity HIGH,CRITICAL --exit-code 1 .
	@if [ -n "$(IMAGES)" ]; then \
		for img in $(IMAGES); do \
			trivy image --severity HIGH,CRITICAL --exit-code 1 $$img; \
		done; \
	fi

.PHONY: scan-checkov
scan-checkov: ## Run Checkov policy scans
	@echo "$(BLUE)Running Checkov...$(NC)"
	@checkov -d . --framework kubernetes,helm,dockerfile --quiet --compact

# Ignore checks that are intentionally not applicable to vendored upstream subcharts
KUBESCORE_IGNORES := \
	--ignore-test container-resources \
	--ignore-test container-image-tag \
	--ignore-test container-image-pull-policy \
	--ignore-test container-ephemeral-storage-request-and-limit \
	--ignore-test container-security-context-user-group-id \
	--ignore-test container-security-context-readonlyrootfilesystem \
	--ignore-test container-security-context-privileged \
	--ignore-test pod-networkpolicy \
	--ignore-test pod-probes \
	--ignore-test statefulset-has-servicename \
	--ignore-test deployment-has-poddisruptionbudget

.PHONY: scan-kube-score
scan-kube-score: ## Run kube-score on rendered manifests
	@echo "$(BLUE)Running kube-score...$(NC)"
	@helm template test-release $(CHARTS_DIR) --namespace ztacore | kube-score score - $(KUBESCORE_IGNORES)

.PHONY: release
release: ## Create release (requires tag push, use goreleaser)
	@echo "$(BLUE)Creating release...$(NC)"
	@goreleaser release --clean

.PHONY: release-snapshot
release-snapshot: ## Create snapshot release (no push)
	@echo "$(BLUE)Creating snapshot release...$(NC)"
	@goreleaser release --snapshot --clean

.PHONY: evidence
evidence: ## Generate policy evidence (OSCAL component definition)
	@echo "$(BLUE)Generating policy evidence...$(NC)"
	@if [ -f "$(OPERATORS_DIR)/policy-evidence-collector/bin/manager" ]; then \
		$(OPERATORS_DIR)/policy-evidence-collector/bin/manager --output $(ROOT_DIR)/dist/evidence; \
	else \
		echo "$(YELLOW)Policy evidence collector not built, run 'make build-operators' first$(NC)"; \
	fi

.PHONY: clean
clean: ## Clean build artifacts
	@echo "$(BLUE)Cleaning...$(NC)"
	@rm -rf $(ROOT_DIR)/bin $(ROOT_DIR)/dist
	@for dir in $(OPERATORS_DIR)/*/; do \
		rm -rf $$dir/bin; \
	done
	@rm -rf $(CLI_DIR)/bin
	@go clean -cache -modcache -testcache

.PHONY: deps
deps: ## Download Go dependencies
	@echo "$(BLUE)Downloading dependencies...$(NC)"
	@go mod download
	@for dir in $(OPERATORS_DIR)/*/; do \
		if [ -f "$$dir/go.mod" ]; then \
			(cd $$dir && go mod download); \
		fi; \
	done
	@if [ -f "$(CLI_DIR)/go.mod" ]; then \
		(cd $(CLI_DIR) && go mod download); \
	fi

.PHONY: generate
generate: ## Generate code (CRDs, deepcopy, etc.)
	@echo "$(BLUE)Generating code...$(NC)"
	@for dir in $(OPERATORS_DIR)/*/; do \
		if [ -f "$$dir/go.mod" ]; then \
			(cd $$dir && go generate ./...); \
		fi; \
	done

.PHONY: audit-crypto
audit-crypto: ## Reject non-FIPS crypto imports in production Go code
	@echo "$(BLUE)Auditing crypto primitives...$(NC)"
	@bash scripts/audit-crypto.sh

.PHONY: verify-fips
verify-fips: build-fips ## Verify FIPS 140-3 builds link the pinned Go Cryptographic Module
	@echo "$(BLUE)Verifying FIPS 140-3 builds...$(NC)"
	@bash scripts/verify-fips.sh

.PHONY: verify
verify: lint test audit-crypto verify-fips scan ## Run full verification pipeline

.PHONY: install-tools
install-tools: ## Install development tools
	@echo "$(BLUE)Installing development tools...$(NC)"
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	@go install github.com/hadolint/hadolint@$(HADOLINT_VERSION)
	@go install github.com/zegl/kube-score/cmd/kube-score@$(KUBESCORE_VERSION)
	@go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest
	@go install github.com/goreleaser/goreleaser@$(GORELEASER_VERSION)
	@go install github.com/sigstore/cosign/v2/cmd/cosign@$(COSIGN_VERSION)
	@go install github.com/anchore/syft/cmd/syft@$(SYFT_VERSION)
	@curl -sSfL https://raw.githubusercontent.com/aquasecurity/trivy/main/contrib/install.sh | sh -s -- -b $$(go env GOPATH)/bin $(TRIVY_VERSION)
	@pip3 install checkov==$(CHECKOV_VERSION) yamllint markdownlint-cli

.PHONY: kind-create
kind-create: ## Create kind cluster for testing
	@echo "$(BLUE)Creating kind cluster...$(NC)"
	@kind create cluster --config $(DEMO_DIR)/kind-config.yaml --name ztacore-demo

.PHONY: kind-delete
kind-delete: ## Delete kind cluster
	@echo "$(BLUE)Deleting kind cluster...$(NC)"
	@kind delete cluster --name ztacore-demo

.PHONY: helm-deps
helm-deps: ## Update Helm chart dependencies
	@echo "$(BLUE)Updating Helm dependencies...$(NC)"
	@helm dependency update $(CHARTS_DIR)

.PHONY: helm-lint
helm-lint: ## Lint Helm chart
	@echo "$(BLUE)Linting Helm chart...$(NC)"
	@helm lint $(CHARTS_DIR)

.PHONY: helm-template
helm-template: ## Render Helm chart templates
	@helm template test-release $(CHARTS_DIR) --namespace ztacore