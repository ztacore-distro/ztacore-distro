# ZTA core Distro Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a production-hardened, Iron Bank-ready distribution of SPIFFE/SPIRE + OPA/Cedar for DoD IL4/IL5 with GitOps deployment, continuous compliance, and a 5-minute local demo.

**Architecture:** Curated distribution with version-pinned upstream components (SPIRE, Cilium, OPA Gatekeeper, Cedar) + custom operators for DoD patterns (classification labeling, trust bundle sync, policy evidence collection). Delivered as Helm chart + Kustomize overlays + CLI.

**Tech Stack:** Go 1.22 (operators, CLI), Helm 3.14, Kustomize 5.4, Rego (OPA), Cedar (aws), kind/k3d (testing), GitHub Actions (CI), cosign/Syft (SBOM/signing), OpenTelemetry (observability).

**Spec:** `docs/superpowers/specs/2026-11-20-ZTA core-distro-design.md`

## Global Constraints



-   License: Apache 2.0 (all code, charts, policies, docs)


-   kubernetes: 1.28+ (DoD-approved versions only)


-   Base images: distroless or ubi-minimal, STIG-hardened, cosign-signed


-   Container registry: Iron Bank (registry1.dso.mil) + GHCR for public


-   Policy engines: OPA Gatekeeper v3.14+ (admission), Cedar v0.18+ (runtime ABAC)


-   Identity: SPIRE 1.8+ with k8s workload registrar, OIDC Discovery Provider


-   GitOps: ArgoCD + Kustomize overlays per environment (dev/staging/prod/sipr/nipr)


-   Compliance: STIG k8s v1r12+, STIG Container v1r8+, NIST 800-53 Rev 5 mapping


-   SBOM/Provenance: Syft + cosign + SLSA Level 3 GitHub Actions

## Review Focus



1.  **Malformed SPIFFE IDs** → SPIRE agent rejects registration; workload starts without identity → mTLS fails silently


2.  **Cedar policy evaluation timeout** → Complex policies + large entity stores → latency spikes in authz path


3.  **STIG control drift after upgrade** → Upstream chart update breaks STIG setting (e.g., `allowPrivilegeEscalation: false`)


4.  **Trust bundle staleness in federated clusters** → SPIRE trust bundle not synced → cross-cluster mTLS fails after CA rotation


5.  **Classification label mismatch** → Pod labeled `SECRET` but namespace `CUI` → policy denies with unclear error

---

### Task 1: Repository Scaffold & CI Foundation

**Files:**


-   Create: `Makefile`, `Go.work`, `LICENSE`, `GOVERNANCE.md`, `CONTRIBUTING.md`, `SECURITY.md`, `VERSION`


-   Create: `.GitHub/workflows/ci.YAML`, `.GitHub/workflows/release.YAML`, `.GitHub/dependabot.yml`


-   Create: `.golangci.yml`, `.hadolint.YAML`, `.markdownlint.JSON`

**Interfaces:**


-   Consumes: (none — foundation)


-   Produces: Repo structure, CI pipeline, release automation, linting config



-   [ ] **Step 1: Write failing test for Makefile targets**

```Bash

# test: Make help shows all targets
Make help | grep -E "demo|build|test|release|lint|scan"

```text



-   [ ] **Step 2: Run test to verify it fails**

```Bash
Make help 2>&1 | head -20

# Expected: "Make: *** No rule to Make target 'help'.  Stop."

```text



-   [ ] **Step 3: Implement Makefile with targets**

```makefile

# Key targets: help, demo, build, test, lint, scan, release, evidence, clean

# Demo target: kind cluster + full stack in <5 min

# Build target: operators + CLI + Helm chart packaging

# Test target: unit + integration + conformance

# Scan target: Trivy + Checkov + STIG checks

# Release target: goreleaser + Helm chart publish + cosign sign

```text



-   [ ] **Step 4: Run test to verify it passes**

```Bash
Make help | grep -E "demo|build|test|release|lint|scan"

# Expected: all targets listed

```text



-   [ ] **Step 5: Implement CI workflow (`.GitHub/workflows/ci.YAML`)**

```YAML

# Jobs: lint (golangci-lint, hadolint, markdownlint, yamllint)

#       unit-test (Go test ./operators/... ./cli/...)

#       build (Go build, Helm package, Docker buildx)

#       scan (trivy fs, trivy image, checkov, kube-score)

#       integration (kind cluster, deploy chart, run ginkgo tests)

#       evidence (policy-evidence-collector → OSCAL output validation)

```text



-   [ ] **Step 6: Run CI locally with `act` or push to verify**

```Bash
act -j lint,unit-test  # or push to trigger

# Expected: all jobs pass

```text



-   [ ] **Step 7: Implement release workflow (`.GitHub/workflows/release.YAML`)**

```YAML

# Trigger: tag push (v*)

# Jobs: goreleaser (binaries, checksums, SBOM)

#       Helm package + push to GHCR + Iron Bank (manual approval)

#       cosign sign (images, Helm chart, SBOM)

#       GitHub Release with artifacts

#       Update VERSION file

```text



-   [ ] **Step 8: Commit**

```Bash
git add Makefile Go.work LICENSE GOVERNANCE.md CONTRIBUTING.md SECURITY.md VERSION
git add .GitHub/ .golangci.yml .hadolint.YAML .markdownlint.JSON
git commit -m "chore: scaffold repo with CI/CD foundation"

```text

---

### Task 2: Umbrella Helm Chart (ZTA core)

**Files:**


-   Create: `charts/ZTA core/Chart.YAML`, `charts/ZTA core/values.YAML`, `charts/ZTA core/values.schema.JSON`


-   Create: `charts/ZTA core/templates/` (NOTES.txt, _helpers.tpl)


-   Create: `charts/ZTA core/charts/` (vendored dependencies via `Helm dependency update`)

**Interfaces:**


-   Consumes: Task 1 (CI for chart linting/test)


-   Produces: `ZTA core` Helm chart with version-pinned dependencies



-   [ ] **Step 1: Write failing test for chart structure**

```Bash
Helm lint charts/ZTA core
Helm template test-release charts/ZTA core --namespace ZTA core | grep -C "kind:"

# Expected: >0 resources rendered

```text



-   [ ] **Step 2: Run test to verify it fails**

```Bash
Helm lint charts/ZTA core 2>&1

# Expected: "Chart.YAML not found" or similar

```text



-   [ ] **Step 3: Implement `Chart.YAML` with dependencies**

```YAML

# Chart.YAML
apiVersion: v2
name: ZTA core
version: 0.1.0
appVersion: "0.1.0"
dependencies:


  -   name: SPIRE
    version: "1.8.0"
    repository: "<https://SPIFFE.GitHub.io/Helm-charts/">
    condition: SPIRE.enabled


  -   name: Cilium
    version: "1.15.0"
    repository: "<https://Helm.Cilium.io/">
    condition: Cilium.enabled


  -   name: Gatekeeper
    version: "3.14.0"
    repository: "<https://open-policy-agent.GitHub.io/Gatekeeper/charts">
    condition: Gatekeeper.enabled


  -   name: external-secrets
    version: "0.9.0"
    repository: "<https://charts.external-secrets.io">
    condition: externalSecrets.enabled


  -   name: cert-manager
    version: "1.13.0"
    repository: "<https://charts.jetstack.io">
    condition: certManager.enabled

```text



-   [ ] **Step 4: Implement `values.YAML` with DoD defaults**

```YAML

# values.YAML - key sections
global:
  classification: "CUI"  # CUI, SECRET, TS
  trustDomain: "example.mil"
  ironBank: true
  stigProfile: "k8s-v1r12"

SPIRE:
  enabled: true
  server:
    replicas: 2
    ha: true
    dataStorage: "sql"
  agent:
    nodeAttestor: "kubernetes_psat"
    workloadAttestor: "kubernetes"

Cilium:
  enabled: true
  encryption:
    enabled: true
    type: "WireGuard"
  hubble:
    enabled: true
    metrics:
      enabled: ["dns", "drop", "tcp", "flow", "port-distribution", "icmp", "http"]
  networkPolicy:
    enforcementMode: "Always"

Gatekeeper:
  enabled: true
  disablingDefaultConstraints: false
  auditInterval: 60
  constraintViolationLimit: 50

externalSecrets:
  enabled: true
  Vault:
    enabled: true

certManager:
  enabled: true

operators:
  classificationLabeler:
    enabled: true
  spireTrustBundleSync:
    enabled: true
  policyEvidenceCollector:
    enabled: true

```text



-   [ ] **Step 5: Run `Helm dependency update` and test render**

```Bash
Helm dependency update charts/ZTA core
Helm lint charts/ZTA core
Helm template test-release charts/ZTA core --namespace ZTA core --values charts/ZTA core/values.YAML | head -100

# Expected: no lint errors, resources render

```text



-   [ ] **Step 6: Implement Kustomize overlays structure**

```text

gitops/overlays/
├── base/
│   └── kustomization.YAML
├── dev/
│   ├── kustomization.YAML
│   └── values-dev.YAML
├── staging/
│   ├── kustomization.YAML
│   └── values-staging.YAML
├── prod/
│   ├── kustomization.YAML
│   └── values-prod.YAML
├── sipr/
│   ├── kustomization.YAML
│   └── values-sipr.YAML
└── nipr/
    ├── kustomization.YAML
    └── values-nipr.YAML

```text



-   [ ] **Step 7: Commit**

```Bash
git add charts/ZTA core/ gitops/overlays/
git commit -m "feat: add ZTA core umbrella Helm chart with DoD defaults"

```text

---

### Task 3: Classification Labeler Operator

**Files:**


-   Create: `operators/classification-labeler/` (full Go module)


  -   `Go.mod`, `Go.sum`


  -   `cmd/manager/main.Go`


  -   `api/v1alpha1/classificationpolicy_types.Go`


  -   `api/v1alpha1/classificationpolicy_controller.Go`


  -   `internal/controller/classificationpolicy_controller.Go`


  -   `internal/webhook/classification_validating_webhook.Go`


  -   `config/CRD/bases/ZTA core.io_classificationpolicies.YAML`


  -   `config/RBAC/role.YAML`, `config/RBAC/role_binding.YAML`


  -   `Dockerfile`, `Makefile`

**Interfaces:**


-   Consumes: Task 1 (CI), Task 2 (CRD installed via chart)


-   Produces: `ClassificationPolicy` CRD + controller + validating webhook



-   [ ] **Step 1: Write failing unit test for classification logic**

```Go
// operators/classification-labeler/internal/controller/classificationpolicy_controller_test.Go
func TestClassificationPolicy_Apply(t *testing.T) {
    policy := &v1alpha1.ClassificationPolicy{
        Spec: v1alpha1.ClassificationPolicySpec{
            DefaultClassification: "CUI",
            NamespaceSelectors: []metav1.LabelSelector{
                {MatchLabels: map[string]string{"classification": "SECRET"}},
            },
        },
    }
    ns := &corev1.Namespace{
        ObjectMeta: metav1.ObjectMeta{
            Name: "test-ns",
            Labels: map[string]string{"classification": "SECRET"},
        },
    }
    result := applyClassification(policy, ns)
    assert.Equal(t, "SECRET", result)
}

```text



-   [ ] **Step 2: Run test to verify it fails**

```Bash
cd operators/classification-labeler && Go test -v ./internal/controller/... -run TestClassificationPolicy_Apply

# Expected: FAIL - function not defined

```text



-   [ ] **Step 3: Implement controller + webhook**

```Go
// Controller: watches ClassificationPolicy + Namespace/Pod/Deployment
// On create/update: computes effective classification, applies labels
// Webhook: validates no conflicting labels (pod SECRET in CUI namespace)

```text



-   [ ] **Step 4: Run unit tests**

```Bash
cd operators/classification-labeler && Go test -v ./...

# Expected: PASS

```text



-   [ ] **Step 5: Build and test Docker image**

```Bash
cd operators/classification-labeler && Docker build -t classification-labeler:test .
Docker run --rm classification-labeler:test --help

# Expected: binary runs

```text



-   [ ] **Step 6: Commit**

```Bash
git add operators/classification-labeler/
git commit -m "feat: add classification-labeler operator with CRD and webhook"

```text

---

### Task 4: SPIRE Trust Bundle Sync Operator

**Files:**


-   Create: `operators/SPIRE-trust-bundle-sync/` (full Go module)


  -   `api/v1alpha1/trustbundlesync_types.Go`, `*_controller.Go`


  -   `internal/controller/trustbundlesync_controller.Go`


  -   `internal/sync/bundle_fetcher.Go`, `bundle_writer.Go`


  -   `config/CRD/bases/ZTA core.io_trustbundlesyncs.YAML`


  -   `Dockerfile`, `Makefile`

**Interfaces:**


-   Consumes: Task 1, Task 2 (SPIRE CRDs), SPIRE Server trust bundle API


-   Produces: `TrustBundleSync` CRD + controller for cross-cluster federation



-   [ ] **Step 1: Write failing test for bundle sync logic**

```Go
// Test: fetches bundle from source SPIRE, writes to target ConfigMap
func TestBundleSync_FetchAndWrite(t *testing.T) {
    sourceBundle := `{"trustDomain":"source.mil","x509Authorities":["..."]}`
    // mock HTTP server for SPIRE bundle endpoint
    // verify ConfigMap updated with correct bundle
}

```text



-   [ ] **Step 2: Run test to verify it fails**



-   [ ] **Step 3: Implement controller**

```Go
// Watches TrustBundleSync CR
// Spec: sourceCluster (kubeconfig secret), targetCluster (kubeconfig secret), trustDomain, interval
// Action: GET /bundle from source SPIRE Server → write to target ConfigMap (SPIRE-trust-bundle-<domain>)
// Handles: CA rotation detection, retry with backoff, status conditions

```text



-   [ ] **Step 4: Run unit + integration tests (kind with 2 clusters)**



-   [ ] **Step 5: Commit**

```Bash
git add operators/SPIRE-trust-bundle-sync/
git commit -m "feat: add SPIRE-trust-bundle-sync operator for cross-cluster federation"

```text

---

### Task 5: Policy Evidence Collector Operator

**Files:**


-   Create: `operators/policy-evidence-collector/` (full Go module)


  -   `api/v1alpha1/policyevidence_types.Go`, `*_controller.Go`


  -   `internal/controller/policyevidence_controller.Go`


  -   `internal/collector/gatekeeper_collector.Go`, `cedar_collector.Go`, `cilium_collector.Go`, `spire_collector.Go`


  -   `internal/OSCAL/generator.Go` (outputs OSCAL component-definition JSON)


  -   `config/CRD/bases/ZTA core.io_policyevidences.YAML`


  -   `Dockerfile`, `Makefile`

**Interfaces:**


-   Consumes: Task 1, Task 2, Gatekeeper audit logs, Cedar policy store, Cilium CNP status, SPIRE registration entries


-   Produces: `PolicyEvidence` CR + OSCAL component-definition JSON (ConfigMap/artifact)



-   [ ] **Step 1: Write failing test for OSCAL generation**

```Go
func TestOSCALGenerator_Generate(t *testing.T) {
    evidence := PolicyEvidence{
        GatekeeperConstraints: []Constraint{{Name: "no-privileged", ControlID: "SC-7"}},
        CedarPolicies: []CedarPolicy{{ID: "workload-read", Controls: []string{"IA-2", "AC-3"}}},
        CiliumPolicies: []CiliumPolicy{{Name: "microsegment", ControlID: "SC-7"}},
        SPIREEntries: []SPIREEntry{{SpiffeID: "SPIFFE://example.mil/ns/default/sa/app", ControlID: "IA-2"}},
    }
    OSCAL := GenerateComponentDefinition(evidence)
    assert.Contains(t, OSCAL, "SC-7")
    assert.Contains(t, OSCAL, "IA-2")
}

```text



-   [ ] **Step 2: Run test to verify it fails**



-   [ ] **Step 3: Implement collectors + OSCAL generator**

```Go
// GatekeeperCollector: lists Constraints + ConstraintTemplates → maps to NIST controls
// CedarCollector: reads policy store → extracts entity types, actions, control tags
// CiliumCollector: lists CiliumNetworkPolicies → maps to SC-7 (boundary protection)
// SPIRECollector: lists RegistrationEntries → maps to IA-2 (workload identity)
// OSCALGenerator: builds component-definition with implemented-requirements per control

```text



-   [ ] **Step 4: Run unit tests + integration test (kind with full stack)**



-   [ ] **Step 5: Commit**

```Bash
git add operators/policy-evidence-collector/
git commit -m "feat: add policy-evidence-collector operator with OSCAL output"

```text

---

### Task 6: Rego Policies (Gatekeeper Constraints)

**Files:**


-   Create: `policies/rego/templates/` (ConstraintTemplates)


-   Create: `policies/rego/constraints/` (Constraints per environment)


-   Create: `policies/rego/test/` (OPA test files)

**Interfaces:**


-   Consumes: Task 2 (Gatekeeper installed), Classification labels from Task 3


-   Produces: Admission-time enforcement + audit violations



-   [ ] **Step 1: Write failing test for constraint template**

```rego

# policies/rego/test/no_privileged_test.rego
package test

import data.lib.result

test_no_privileged_container {
    input := {"spec": {"template": {"spec": {"containers": [{"name": "test", "securityContext": {"privileged": true}}]}}}}
    result := data.ZTA core.noprivileged.validate(input)
    count(result.violations) == 1
}

```text



-   [ ] **Step 2: Run test to verify it fails**

```Bash
OPA test policies/rego/ -v

# Expected: template not found

```text



-   [ ] **Step 3: Implement core ConstraintTemplates**

```rego

# policies/rego/templates/no_privileged.YAML

# - No privileged containers

# - No hostPath volumes

# - No hostNetwork/hostPID/hostIPC

# - Require non-root user

# - Require read-only root filesystem

# - Require drop ALL capabilities

# - Require seccomp profile (RuntimeDefault)

# - Classification enforcement: pod classification <= namespace classification

# - SPIFFE ID required on all pods (annotation or label)

# - mTLS required for service-to-service (Cilium/ServiceMesh)

```text



-   [ ] **Step 4: Implement Constraints per environment**

```text

policies/rego/constraints/
├── dev/
│   ├── no-privileged.YAML
│   └── ...
├── staging/
├── prod/
├── sipr/
└── nipr/

```text



-   [ ] **Step 5: Run OPA tests**

```Bash
OPA test policies/rego/ -v

# Expected: all tests pass

```text



-   [ ] **Step 6: Commit**

```Bash
git add policies/rego/
git commit -m "feat: add Gatekeeper Rego policies for DoD STIG compliance"

```text

---

### Task 7: Cedar Policies (Runtime ABAC)

**Files:**


-   Create: `policies/Cedar/schema.JSON` (entity types)


-   Create: `policies/Cedar/policies/` (`.Cedar` policy files)


-   Create: `policies/Cedar/test/` (Cedar test files)

**Interfaces:**


-   Consumes: Task 2 (Cedar SDK in workloads), SPIFFE IDs from Task 3/4, Classification labels


-   Produces: Runtime authorization decisions (allow/deny) with audit log



-   [ ] **Step 1: Write failing test for Cedar policy**

```JSON
// policies/Cedar/test/basic_test.Cedar
// Test: workload with SPIFFE ID SPIFFE://example.mil/ns/prod/sa/api can Read resource type=Database classification=CUI

```text



-   [ ] **Step 2: Run test to verify it fails**

```Bash
Cedar test policies/Cedar/  # or use Cedar Go SDK test harness

# Expected: schema/policies not found

```text



-   [ ] **Step 3: Implement Cedar schema**

```JSON
// policies/Cedar/schema.JSON
{
  "entityTypes": {
    "Workload": { "shape": { "type": "Record", "attributes": { "spiffeID": {"type": "String"}, "namespace": {"type": "String"}, "classification": {"type": "String"}, "trustDomain": {"type": "String"} } } },
    "Resource": { "shape": { "type": "Record", "attributes": { "type": {"type": "String"}, "classification": {"type": "String"}, "owner": {"type": "String"} } } },
    "Action": { "shape": { "type": "Record", "attributes": { "name": {"type": "String"} } } }
  },
  "actions": ["Read", "Write", "Admin", "Deploy", "Evidence"]
}

```text



-   [ ] **Step 4: Implement core policies**

```text

policies/Cedar/policies/
├── 01-workload-read-own-namespace.Cedar
├── 02-workload-write-own-namespace.Cedar
├── 03-classification-no-read-up.Cedar
├── 04-classification-no-write-down.Cedar
├── 05-admin-full-access.Cedar
├── 06-deploy-requires-evidence.Cedar
└── 07-cross-trust-domain-deny.Cedar

```text



-   [ ] **Step 5: Run Cedar tests**

```Bash
Cedar test policies/Cedar/

# Expected: all tests pass

```text



-   [ ] **Step 6: Commit**

```Bash
git add policies/Cedar/
git commit -m "feat: add Cedar policies for runtime ABAC with classification controls"

```text

---

### Task 8: Cilium Network Policies (Microsegmentation)

**Files:**


-   Create: `Cilium/network-policies/` (CiliumNetworkPolicy + CiliumClusterwideNetworkPolicy)


-   Create: `Cilium/configs/` (CiliumConfig for encryption, Hubble)

**Interfaces:**


-   Consumes: Task 2 (Cilium installed), Classification labels, SPIFFE identity (via Cilium identity)


-   Produces: L3/L4/L7 network segmentation, encryption, observability



-   [ ] **Step 1: Write failing test for policy structure**

```Bash

# Test: policy renders with correct selectors
Cilium policy validate Cilium/network-policies/

# Expected: validation error (files don't exist)

```text



-   [ ] **Step 2: Run test to verify it fails**



-   [ ] **Step 3: Implement core policies**

```YAML

# Cilium/network-policies/default-deny-all.YAML (CiliumClusterwideNetworkPolicy)

# Cilium/network-policies/allow-dns.YAML

# Cilium/network-policies/allow-intra-namespace.YAML

# Cilium/network-policies/allow-monitoring.YAML

# Cilium/network-policies/deny-cross-classification.YAML (matchLabels: classification)

# Cilium/network-policies/require-mtls.YAML (toPorts: TLS)

```text



-   [ ] **Step 4: Implement CiliumConfig**

```YAML

# Cilium/configs/Cilium-config.YAML

# encryption: WireGuard, nodeEncryption: true

# hubble: enabled, metrics, relay

# bpf: masquerade, hostRouting

# identity: allocationMode: CRD

```text



-   [ ] **Step 5: Validate with Cilium CLI**

```Bash
Cilium policy validate Cilium/network-policies/ Cilium/configs/

# Expected: no errors

```text



-   [ ] **Step 6: Commit**

```Bash
git add Cilium/
git commit -m "feat: add Cilium network policies for microsegmentation and encryption"

```text

---

### Task 9: SPIRE Configuration & Trust Domain Federation

**Files:**


-   Create: `SPIRE/config/` (server/agent ConfigMaps, trust domain configs)


-   Create: `SPIRE/trust-domain/` (federation configs for cross-cluster)

**Interfaces:**


-   Consumes: Task 2 (SPIRE chart), Task 4 (TrustBundleSync operator)


-   Produces: SPIRE Server/Agent config for DoD profiles



-   [ ] **Step 1: Write failing test for config validation**

```Bash

# Test: SPIRE-server config loads without error
SPIRE-server validate -config /config/server.conf

# Expected: config not found

```text



-   [ ] **Step 2: Run test to verify it fails**



-   [ ] **Step 3: Implement server config**

```hcl

# SPIRE/config/server.conf
trust_domain = "example.mil"
data_dir = "/run/SPIRE/data"
log_level = "INFO"

server {
  bind_address = "0.0.0.0"
  bind_port = 8081
  ca_ttl = "365d"
  ca_key_type = "EC_P384"  # FIPS-approved
}

plugins {
  DataStore "sql" {
    plugin_data {
      database_type = "postgres"
      connection_string = "postgres://..."
    }
  }
  NodeAttestor "k8s_psat" {}
  KeyManager "disk" {}
  UpstreamAuthority "x509" {}  # or "JWT" for federation
}

federation {
  bundle_endpoint_url = "<https://SPIRE-server.example.mil/bundle">
  bundle_endpoint_profile = "https"
}

```text



-   [ ] **Step 4: Implement agent config**

```hcl

# SPIRE/config/agent.conf
trust_domain = "example.mil"
log_level = "INFO"

agent {
  data_dir = "/run/SPIRE/data"
  sockets {
    workload_api = "/run/SPIRE/sockets/workload-api.sock"
  }
}

plugins {
  NodeAttestor "k8s_psat" {}
  WorkloadAttestor "k8s" {
    plugin_data {
      kubelet_read_only_port = 10255
    }
  }
  KeyManager "memory" {}
}

```text



-   [ ] **Step 5: Implement trust domain federation config**

```YAML

# SPIRE/trust-domain/federation.YAML

# TrustDomain Federation CRs for SPIRE Controller Manager

# Defines trust relationships: sipr.example.mil ↔ nipr.example.mil

```text



-   [ ] **Step 6: Validate configs with SPIRE binary**

```Bash
SPIRE-server validate -config SPIRE/config/server.conf
SPIRE-agent validate -config SPIRE/config/agent.conf

# Expected: validation passes

```text



-   [ ] **Step 7: Commit**

```Bash
git add SPIRE/
git commit -m "feat: add SPIRE configs for DoD IL4/IL5 with federation"

```text

---

### Task 10: Demo Environment (kind + Workloads)

**Files:**


-   Create: `demo/Makefile`, `demo/scripts/` (setup, teardown, verify)


-   Create: `demo/workloads/` (client/server deployments with SPIFFE identity)


-   Create: `demo/kind-config.YAML` (multi-node kind cluster config)

**Interfaces:**


-   Consumes: Tasks 1-9 (full stack)


-   Produces: Runnable 5-minute demo on laptop



-   [ ] **Step 1: Write failing test for demo script**

```Bash

# test: Make demo runs and prints success
cd demo && Make demo 2>&1 | tail -20

# Expected: Makefile not found

```text



-   [ ] **Step 2: Run test to verify it fails**



-   [ ] **Step 3: Implement demo Makefile**

```makefile

# demo/Makefile
.PHONY: demo setup verify teardown

demo: setup verify
	@echo "=== ZTA core Distro Demo ==="
	@echo "1. SPIRE workload identity registered"
	@echo "2. mTLS established between client/server"
	@echo "3. Gatekeeper admission policy enforced"
	@echo "4. Cedar runtime ABAC decision logged"
	@echo "5. Cilium NetworkPolicy microsegmentation active"
	@echo "6. Classification labeling applied"
	@echo "7. Policy evidence collected (OSCAL)"
	@echo "=== Demo complete ==="

setup:
	kind create cluster --config kind-config.YAML
	Helm dependency update ../charts/ZTA core
	Helm install ZTA core ../charts/ZTA core -n ZTA core --create-namespace \
	  --set global.classification=CUI \
	  --set global.trustDomain=demo.mil
	kubectl wait --for=condition=ready pod -l app=SPIRE-server -n ZTA core --timeout=120s
	kubectl wait --for=condition=ready pod -l app=SPIRE-agent -n ZTA core --timeout=120s
	kubectl apply -f workloads/

verify:
	# 1. Check SPIRE registration entries
	kubectl exec -n ZTA core SPIRE-server-0 -- SPIRE-server entry show -socketPath /run/SPIRE/sockets/server.sock
	# 2. Test mTLS between client/server
	kubectl exec -n demo client -- curl -s --cacert /run/SPIRE/certs/CA.crt <https://server.demo.svc:8443/health>
	# 3. Test Gatekeeper denial (privileged pod)
	kubectl apply -f workloads/privileged-pod.YAML 2>&1 | grep -q "forbidden" && echo "Gatekeeper: PASS"
	# 4. Test Cedar decision (via sidecar log)
	kubectl logs -n demo server -C Cedar-sidecar | grep -q "allow" && echo "Cedar: PASS"
	# 5. Test Cilium policy
	Cilium policy get -n demo
	# 6. Test Classification labeling
	kubectl get ns demo -o jsonpath='{.metadata.labels.classification}'
	# 7. Test Policy Evidence Collector
	kubectl get configmap policy-evidence -n ZTA core -o jsonpath='{.data.component-definition\.JSON}' | jq .

teardown:
	kind delete cluster

```text



-   [ ] **Step 4: Implement demo workloads**

```YAML

# demo/workloads/client.YAML, server.YAML

# - SPIFFE CSI driver volume for certs

# - Cedar sidecar for runtime authz

# - Classification labels

# - Annotations for SPIRE workload registration

```text



-   [ ] **Step 5: Run demo locally**

```Bash
cd demo && Make demo

# Expected: all 7 verification steps pass in <5 min

```text



-   [ ] **Step 6: Commit**

```Bash
git add demo/
git commit -m "feat: add kind-based demo environment with 7 verification steps"

```text

---

### Task 11: CLI Tool (ztactl)

**Files:**


-   Create: `cli/ztactl/` (full Go module with Cobra)


  -   `cmd/ztactl/` (root, demo, deploy, evidence, version commands)


  -   `internal/` (kubeconfig, Helm, SPIRE, policy clients)


  -   `Go.mod`, `Go.sum`, `Dockerfile`, `Makefile`

**Interfaces:**


-   Consumes: Tasks 1-10 (all components)


-   Produces: Single binary for operators: `ztactl demo`, `ztactl deploy`, `ztactl evidence`



-   [ ] **Step 1: Write failing test for CLI command**

```Bash

# test: ztactl demo --help
Go run ./cli/ztactl demo --help

# Expected: command not found

```text



-   [ ] **Step 2: Run test to verify it fails**



-   [ ] **Step 3: Implement CLI commands**

```Go
// demo: runs kind demo (wraps demo/Makefile)
// deploy: Helm install ZTA core with values file + Kustomize overlay
// evidence: triggers PolicyEvidenceCollector, outputs OSCAL JSON
// version: prints version + git commit + build date

```text



-   [ ] **Step 4: Build and test binary**

```Bash
cd cli/ztactl && Go build -o ztactl .
./ztactl demo --help
./ztactl deploy --help
./ztactl evidence --help

# Expected: help text for each

```text



-   [ ] **Step 5: Commit**

```Bash
git add cli/ztactl/
git commit -m "feat: add ztactl CLI for demo, deploy, and evidence collection"

```text

---

### Task 12: Compliance Automation (STIG + OSCAL)

**Files:**


-   Create: `compliance/STIG/` (checklists, SCAP, automation scripts)


-   Create: `compliance/OSCAL/` (component-definition template, SSP template)


-   Create: `.GitHub/workflows/compliance.YAML` (scheduled STIG scans)

**Interfaces:**


-   Consumes: Task 2 (chart values), Task 5 (evidence collector), Task 10 (demo)


-   Produces: STIG compliance reports, OSCAL artifacts for ATO package



-   [ ] **Step 1: Write failing test for STIG check**

```Bash

# test: kube-bench runs against kind cluster
kube-bench run --targets policies --policy-dir compliance/STIG/

# Expected: kube-bench not configured

```text



-   [ ] **Step 2: Run test to verify it fails**



-   [ ] **Step 3: Implement STIG automation**

```text

compliance/STIG/
├── kubernetes-v1r12/
│   ├── checkov-policies/       # Checkov custom policies for k8s STIG
│   ├── kube-bench-config.YAML  # kube-bench config for DoD profile
│   └── remediation.YAML        # Kyverno policies for auto-remediation
├── container-v1r8/
│   ├── hadolint-rules.YAML
│   └── trivy-policies/
└── scan.sh                     # Runs all scans, outputs SARIF

```text



-   [ ] **Step 4: Implement OSCAL templates**

```text

compliance/OSCAL/
├── component-definition-template.JSON  # Base for evidence collector
├── ssp-template.md                     # System Security Plan template
├── poam-template.JSON                  # Plan of Action & Milestones
└── control-mappings/
    ├── NIST-800-53-rev5.YAML           # Control → component mapping
    └── DoD-ZTA-capabilities.YAML       # DoD ZTA capability → component

```text



-   [ ] **Step 5: Add compliance CI workflow**

```YAML

# .GitHub/workflows/compliance.YAML

# Schedule: daily + on chart dependency update

# Jobs: STIG-scan (kube-bench, checkov, kube-score)

#       OSCAL-validate (OSCAL-cli validate)

#       evidence-verify (policy-evidence-collector output matches template)

```text



-   [ ] **Step 6: Run compliance scan on demo cluster**

```Bash
cd demo && Make setup
./compliance/STIG/scan.sh

# Expected: STIG report generated, OSCAL valid

```text



-   [ ] **Step 7: Commit**

```Bash
git add compliance/ .GitHub/workflows/compliance.YAML
git commit -m "feat: add STIG automation and OSCAL templates for continuous compliance"

```text

---

### Task 13: Documentation & Architecture

**Files:**


-   Create: `docs/architecture/` (ADRs, threat model, data flows)


-   Create: `docs/operations/` (runbooks, upgrade guide, troubleshooting)


-   Create: `docs/compliance/` (control mappings, evidence guide)


-   Create: `README.md`, `CONTRIBUTING.md` updates

**Interfaces:**


-   Consumes: All previous tasks


-   Produces: Complete documentation for users, operators, auditors



-   [ ] **Step 1: Write ADRs for key decisions**

```text

docs/architecture/
├── 001-use-Cilium-over-Istio.md
├── 002-Cedar-for-runtime-ABAC.md
├── 003-SPIRE-trust-domain-federation.md
├── 004-classification-labeling-model.md
├── 005-OSCAL-evidence-generation.md
└── 006-air-gap-distribution.md

```text



-   [ ] **Step 2: Write threat model (STRIDE)**

```markdown

# docs/architecture/threat-model.md

# Assets: SPIRE keys, trust bundles, policy definitions, classification labels

# Threats: Spoofing (workload identity), Tampering (policy), Repudiation (audit), Info Disclosure (cross-classification), DoS (SPIRE), Elevation (privileged containers)

# Mitigations: mTLS, GitOps, signed artifacts, classification enforcement, HA SPIRE, Gatekeeper

```text



-   [ ] **Step 3: Write data flow diagrams (Mermaid)**

```mermaid

# docs/architecture/data-flows.md

# 1. Workload registration → SPIRE → X.509-SVID

# 2. mTLS handshake → Cilium → encrypted traffic

# 3. Admission request → Gatekeeper → Rego policy → allow/deny

# 4. Runtime request → Cedar sidecar → Cedar policy → allow/deny + audit

# 5. Evidence collection → PolicyEvidenceCollector → OSCAL

```text



-   [ ] **Step 4: Write operations runbooks**

```text

docs/operations/
├── SPIRE-CA-rotation.md
├── trust-bundle-sync-failure.md
├── Gatekeeper-constraint-debugging.md
├── Cedar-policy-debugging.md
├── Cilium-policy-troubleshooting.md
├── classification-label-conflict.md
├── upgrade-procedure.md
└── air-gap-deployment.md

```text



-   [ ] **Step 5: Update README with quickstart**

```markdown

# README.md

# ZTA core Distro

# Quickstart: Make demo

# Deploy: ztactl deploy -f values-prod.YAML

# Evidence: ztactl evidence -o OSCAL.JSON

```text



-   [ ] **Step 6: Commit**

```Bash
git add docs/ README.md
git commit -m "docs: add architecture, operations, and compliance documentation"

```text

---

### Task 14: Iron Bank Hardening & Release Prep

**Files:**


-   Modify: `charts/ZTA core/values.YAML` (Iron Bank overrides)


-   Create: `charts/ZTA core/values-ironbank.YAML`


-   Create: `.GitHub/workflows/ironbank.YAML`


-   Create: `IRONBANK.md` (submission checklist)

**Interfaces:**


-   Consumes: Tasks 1-13 (complete distro)


-   Produces: Iron Bank submission package



-   [ ] **Step 1: Write failing test for Iron Bank values**

```Bash

# test: Helm template with ironbank values renders no privileged containers
Helm template test charts/ZTA core -f charts/ZTA core/values-ironbank.YAML | grep -C "privileged: true"

# Expected: 0

```text



-   [ ] **Step 2: Run test to verify it fails**



-   [ ] **Step 3: Implement Iron Bank values**

```YAML

# values-ironbank.YAML
global:
  ironBank: true
  imageRegistry: "registry1.dso.mil/ironbank"
  imagePullSecrets: ["ironbank-credentials"]

# All images: pinned to Iron Bank digests

# All security contexts: runAsNonRoot, readOnlyRootFilesystem, dropCapabilities: ALL

# No hostPath, hostNetwork, hostPID, hostIPC

# Resource limits/requirements on all containers

# NetworkPolicies on all namespaces

```text



-   [ ] **Step 4: Implement Iron Bank CI workflow**

```YAML

# .GitHub/workflows/ironbank.YAML

# Trigger: release published

# Jobs: validate-ironbank-values

#       build-ironbank-images (if not in IB)

#       scan-ironbank-images (trivy, checkov)

#       generate-SBOM (syft)

#       sign-artifacts (cosign)

#       prepare-submission (Helm chart + values + SBOM + attestations)

```text



-   [ ] **Step 5: Create Iron Bank submission checklist**

```markdown

# IRONBANK.md

# - [ ] All images in Iron Bank (or approved external)

# - [ ] Helm chart passes `Helm lint` + `kube-score`

# - [ ] No CVEs > Medium in Trivy scan

# - [ ] Checkov passes all DoD policies

# - [ ] SBOM generated (SPDX/CycloneDX)

# - [ ] All artifacts cosign-signed

# - [ ] OSCAL component-definition included

# - [ ] STIG compliance report attached

# - [ ] Documentation: README, values schema, upgrade guide

```text



-   [ ] **Step 6: Validate full stack with Iron Bank values on kind**

```Bash
cd demo && Make setup VALUES_FILE=../charts/ZTA core/values-ironbank.YAML
./compliance/STIG/scan.sh

# Expected: zero STIG violations, all scans pass

```text



-   [ ] **Step 7: Commit**

```Bash
git add charts/ZTA core/values-ironbank.YAML .GitHub/workflows/ironbank.YAML IRONBANK.md
git commit -m "feat: add Iron Bank hardening and submission preparation"

```text

---

### Task 15: CNCF Sandbox Preparation

**Files:**


-   Create: `CNCF_SANDBOX.md` (adoption template)


-   Modify: `GOVERNANCE.md` (CNCF-aligned)


-   Create: `CONDUCT.md` (CNCF Code of Conduct)


-   Create: `ROADMAP.md` (6-month, 12-month)

**Interfaces:**


-   Consumes: Tasks 1-14 (complete project)


-   Produces: CNCF Sandbox application package



-   [ ] **Step 1: Write CNCF adoption template**

```markdown

# CNCF_SANDBOX.md

# Project name: ZTA core Distro

# Description: DoD-hardened Zero Trust distribution (SPIFFE/SPIRE + OPA/Cedar + Cilium)

# Maturity: Early adoption (production in 3+ DoD programs)

# License: Apache 2.0

# Governance: Open, vendor-neutral, MAINTAINERS.md

# Contributors: 5+ orgs, 10+ individuals

# Adopters: [DoD Program A], [DoD Program B], [Platform One]

# Website: <https://ZTA> core.io (to be created)

# Slack: #ZTA core on CNCF Slack

```text



-   [ ] **Step 2: Finalize governance**

```markdown

# GOVERNANCE.md updates

# - Technical Steering Committee (TSC) charter

# - Maintainer criteria and promotion process

# - Security response process (embargo, disclosure)

# - Release cadence and versioning (SemVer)

# - Trademark and branding guidelines

```text



-   [ ] **Step 3: Write project roadmap**

```markdown

# ROADMAP.md

## 6 Months (v0.2)


-   Multi-cluster SPIRE federation (automated)


-   Cedar policy language server (VS Code extension)


-   Air-gap bundle tooling (oras-based)


-   FIPS 140-3 validated module integration

## 12 Months (v1.0)


-   CNCF Sandbox acceptance


-   Platform One Big Bang integration


-   FedRAMP High package


-   Commercial support offerings

```text



-   [ ] **Step 4: Commit**

```Bash
git add CNCF_SANDBOX.md GOVERNANCE.md CONDUCT.md ROADMAP.md
git commit -m "docs: add CNCF Sandbox preparation artifacts"

```text

---

### Task 16: End-to-End Validation & Release v0.1.0

**Files:**


-   Modify: `VERSION` → `0.1.0`


-   Create: `CHANGELOG.md` (generated from commits)


-   Run: Full CI pipeline, demo, compliance scan

**Interfaces:**


-   Consumes: Tasks 1-15 (complete project)


-   Produces: Signed release artifacts, GitHub Release, Helm chart published



-   [ ] **Step 1: Run full CI pipeline locally**

```Bash
act -j lint,unit-test,build,scan,integration,evidence

# Expected: all jobs pass

```text



-   [ ] **Step 2: Run demo on clean machine**

```Bash

# Fresh VM/container
git clone <repo>
cd ZTA core-distro/demo
Make demo

# Expected: 7/7 verification steps pass in <5 min

```text



-   [ ] **Step 3: Run compliance scan**

```Bash
./compliance/STIG/scan.sh

# Expected: zero critical/high STIG findings

```text



-   [ ] **Step 4: Generate SBOM and sign**

```Bash
goreleaser release --snapshot --clean

# Verify: cosign verify on all images + Helm chart

```text



-   [ ] **Step 5: Tag and push release**

```Bash
git tag -s v0.1.0 -m "Release v0.1.0: ZTA core Distro for DoD IL4/IL5"
git push origin v0.1.0

# GitHub Actions release workflow triggers

```text



-   [ ] **Step 6: Verify release artifacts**

```Bash

# Check GitHub Release: binaries, Helm chart, SBOMs, signatures

# Check GHCR: images with cosign signatures

# Check Helm repo: chart installable

```text



-   [ ] **Step 7: Commit final changelog**

```Bash
git add CHANGELOG.md VERSION
git commit -m "chore: release v0.1.0"

```text

---

## Summary

| Task | Component | Est. Effort | Depends On |

| ------ | ----------- | ------------- | ------------ |

| 1 | Repo scaffold + CI | 2 days | — |

| 2 | Umbrella Helm chart | 3 days | 1 |

| 3 | Classification Labeler | 5 days | 1, 2 |

| 4 | SPIRE Trust Bundle Sync | 5 days | 1, 2 |

| 5 | Policy Evidence Collector | 5 days | 1, 2 |

| 6 | Rego Policies | 3 days | 2 |

| 7 | Cedar Policies | 3 days | 2 |

| 8 | Cilium Network Policies | 3 days | 2 |

| 9 | SPIRE Config + Federation | 2 days | 2 |

| 10 | Demo Environment | 3 days | 2-9 |

| 11 | CLI Tool (ztactl) | 3 days | 2-9 |

| 12 | Compliance Automation | 3 days | 2, 5, 10 |

| 13 | Documentation | 3 days | 1-12 |

| 14 | Iron Bank Hardening | 2 days | 1-13 |

| 15 | CNCF Sandbox Prep | 1 day | 1-14 |

| 16 | E2E Validation + Release | 2 days | 1-15 |

**Total: ~48 days (single engineer) or ~12 days (4-person team with parallel tasks)**

**Critical Path:** Tasks 1→2→3,4,5,6,7,8,9→10→12→14→16
**Parallelizable:** Tasks 3-9 can run in parallel after Task 2; Tasks 11, 13, 15 can run anytime after Task 2.
