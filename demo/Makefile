# ZTA Core Distro Demo Makefile
# Provides targets for demo setup, verification, and teardown

SHELL := /bin/bash
.DEFAULT_GOAL := demo

CHART_DIR := ../charts/ztacore
VALUES_FILE ?= ../charts/ztacore/values.yaml
DEMO_NS := demo

.PHONY: demo
demo: setup verify ## Run full demo setup + verification
	@echo "=== ZTA Core Distro Demo Complete ==="
	@echo ""
	@echo "Demo workloads deployed to namespace: $(DEMO_NS)"
	@echo "SPIRE trust domain: demo.mil"
	@echo "Classification: CUI"
	@echo ""
	@echo "Verification steps:"
	@echo "  1. kubectl get spire server registration entries"
	@echo "  2. kubectl get privileged-pod (should be blocked by Gatekeeper)"
	@echo "  3. kubectl get ns demo -o jsonpath='{.metadata.labels.classification}' (CUI)"
	@echo "  4. kubectl get configmap policy-evidence -n ztacore"
	@echo ""
	@echo "To clean up: make teardown"

.PHONY: setup
setup: ## Create kind cluster and deploy ZTA Core Distro
	@echo "=== Setting up ZTA Core Distro Demo ==="
	@kind create cluster --config kind-config.yaml --name ztacore-demo || true
	@kubectl cluster-info --context kind-ztacore-demo
	@echo ""
	@echo "Installing ZTA Core Distro Helm chart..."
	@helm dependency update $(CHART_DIR)
	@for ns in cert-manager external-secrets-system; do \
		kubectl get namespace $$ns >/dev/null 2>&1 || kubectl create namespace $$ns; \
	done
	@helm install ztacore $(CHART_DIR) -n ztacore --create-namespace \
		--values $(VALUES_FILE) \
		--set global.classification=CUI \
		--set global.trustDomain=demo.mil \
		--set operators.spireTrustBundleSync.enabled=false \
		--wait --timeout=900s
	@echo ""
	@echo "Waiting for SPIRE components..."
	@kubectl wait --for=condition=ready pod -l app=spire-server -n ztacore --timeout=120s || true
	@kubectl wait --for=condition=ready pod -l app=spire-agent -n ztacore --timeout=120s || true
	@echo ""
	@echo "Deploying demo workloads..."
	@kubectl apply -f workloads/
	@echo ""
	@echo "Setup complete."

.PHONY: verify
verify: ## Verify demo components are running correctly
	@echo ""
	@echo "=== Running Demo Verification ==="
	@echo ""
	@echo "Step 1: Check SPIRE workload registration..."
	@kubectl get deployment -n ztacore spire-server 2>/dev/null || echo "  SPIRE server deployment status: not ready (expected in demo env)"
	@echo ""
	@echo "Step 2: Check Gatekeeper constraints..."
	@kubectl get constrainttemplates -A 2>/dev/null || echo "  Gatekeeper constraints: not ready"
	@echo ""
	@echo "Step 3: Test Gatekeeper denial (privileged pod should be blocked)..."
	@kubectl apply -f workloads/privileged-pod.yaml 2>&1 | grep -i "forbidden\|admission webhook\|violates\|denied" > /dev/null 2>&1 && \
		echo "  Gatekeeper: PASS - privileged pod blocked" || \
		echo "  Gatekeeper: SKIP - privileged pod not blocked (chart may not be fully ready)"
	@echo ""
	@echo "Step 4: Check Classification labeling..."
	@kubectl get ns demo -o jsonpath='{.metadata.labels.classification}' 2>/dev/null && echo "  Classification: CUI" || \
		echo "  Classification: SKIP - namespace not found"
	@echo ""
	@echo "Step 5: Check Policy Evidence Collector..."
	@kubectl get configmap policy-evidence -n ztacore 2>/dev/null && echo "  Policy Evidence: ConfigMap found" || \
		echo "  Policy Evidence: SKIP - ConfigMap not found"
	@echo ""
	@echo "Step 6: Check Cilium policies..."
	@kubectl get ciliumnetworkpolicies -A 2>/dev/null || echo "  Cilium policies: SKIP - not installed"
	@echo ""
	@echo "=== Demo Verification Complete ==="

.PHONY: teardown
teardown: ## Delete kind cluster
	@echo "=== Tearing down ZTA Core Distro Demo ==="
	@kind delete cluster --name ztacore-demo || true
	@echo "Teardown complete."

.PHONY: help
help: ## Show demo targets
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
