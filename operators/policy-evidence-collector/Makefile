# Policy Evidence Collector Operator Makefile
# Simplified operator Makefile for the policy-evidence-collector

# Image URL to use all building/pushing image targets
IMG ?= ghcr.io/ztacore-distro/policy-evidence-collector:latest

# Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
GOBIN ?= $(shell go env GOPATH)/bin

# Setting SHELL to bash allows bash commands to be executed in recipes.
SHELL = /bin/bash -o pipefail

.PHONY: all
all: build

##@ General

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  \033[36m%-30s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: vet
vet: ## Run go vet.
	@go vet ./...

.PHONY: fmt
fmt: ## Run go fmt.
	@go fmt ./...

.PHONY: test
test: ## Run tests.
	@go test ./... -coverprofile cover.out

##@ Development

.PHONY: dev
dev: ## Run the operator in development mode.
	@go run ./cmd/manager

##@ Build

.PHONY: build
build: ## Build the manager binary.
	@go build -ldflags="-s -w" -o bin/manager ./cmd/manager

.PHONY: run
run: ## Run the manager locally.
	@go run ./cmd/manager

##@ Generate

.PHONY: manifests
manifests: ##Generate CRD manifests, RBAC manifests etc.
	@echo "Generating manifests..."

##@ Docker

.PHONY: docker-build
docker-build: ##Build the docker image
	docker build -t ${IMG} .

.PHONY: docker-push
docker-push: ##Push the docker image
	docker push ${IMG}

##@ Helm

.PHONY: helm-install
helm-install: ##Install via Helm
	helm install ztacore ../../charts/ztacore -n ztacore --create-namespace

.PHONY: helm-uninstall
helm-uninstall: ##Uninstall via Helm
	helm uninstall ztacore -n ztacore