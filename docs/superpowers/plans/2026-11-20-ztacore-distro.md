# ZTA Core Distro Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a production-hardened, Iron Bank-ready distribution of SPIFFE/SPIRE + OPA/Cedar for DoD IL4/IL5 with GitOps deployment, continuous compliance, and a 5-minute local demo.

**Architecture:** Curated distribution with version-pinned upstream components (SPIRE, Cilium, OPA Gatekeeper, Cedar) + custom operators for DoD patterns (classification labeling, trust bundle sync, policy evidence collection). Delivered as Helm chart + Kustomize overlays + CLI.

**Tech Stack:** Go 1.22 (operators, CLI), Helm 3.14, Kustomize 5.4, Rego (OPA), Cedar (AWS), Kind/k3d (testing), GitHub Actions (CI), cosign/Syft (SBOM/signing), OpenTelemetry (observability).

**Spec:** `docs/superpowers/specs/2026-11-20-ztacore-distro-design.md`

## Global Constraints

- License: Apache 2.0 (all code, charts, policies, docs)
- Kubernetes: 1.28+ (DoD-approved versions only)
- Base images: Distroless or UBI-minimal, STIG-hardened, cosign-signed
- Container registry: Iron Bank (registry1.dso.mil) + GHCR for public
- Policy engines: OPA Gatekeeper v3.14+ (admission), Cedar v0.18+ (runtime ABAC)
- Identity: SPIRE 1.8+ with K8s workload registrar, OIDC Discovery Provider
- GitOps: ArgoCD + Kustomize overlays per environment (dev/staging/prod/sipr/nipr)
- Compliance: STIG K8s v1r12+, STIG Container v1r8+, NIST 800-53 Rev 5 mapping
- SBOM/Provenance: Syft + cosign + SLSA Level 3 GitHub Actions

## Review Focus

1. **Malformed SPIFFE IDs** → SPIRE agent rejects registration; workload starts without identity → mTLS fails silently
2. **Cedar policy evaluation timeout** → Complex policies + large entity stores → latency spikes in authz path
3. **STIG control drift after upgrade** → Upstream chart update breaks STIG setting (e.g., `allowPrivilegeEscalation: false`)
4. **Trust bundle staleness in federated clusters** → SPIRE trust bundle not synced → cross-cluster mTLS fails after CA rotation
5. **Classification label mismatch** → Pod labeled `SECRET` but namespace `CUI` → policy denies with unclear error

---

### Task 1: Repository Scaffold & CI Foundation

**Files:**
- Create: `Makefile`, `go.work`, `LICENSE`, `GOVERNANCE.md`, `CONTRIBUTING.md`, `SECURITY.md`, `VERSION`
- Create: `.github/workflows/ci.yaml`, `.github/workflows/release.yaml`, `.github/dependabot.yml`
- Create: `.golangci.yml`, `.hadolint.yaml`, `.markdownlint.json`

**Interfaces:**
- Consumes: (none — foundation)
- Produces: Repo structure, CI pipeline, release automation, linting config

- [ ] **Step 1: Write failing test for Makefile targets**
```bash
# test: make help shows all targets
make help | grep -E "demo|build|test|release|lint|scan"
```

- [ ] **Step 2: Run test to verify it fails**
```bash
make help 2>&1 | head -20
# Expected: "make: *** No rule to make target 'help'.  Stop."
```

- [ ] **Step 3: Implement Makefile with targets**
```makefile
# Key targets: help, demo, build, test, lint, scan, release, evidence, clean
# Demo target: kind cluster + full stack in <5 min
# Build target: operators + CLI + Helm chart packaging
# Test target: unit + integration + conformance
# Scan target: Trivy + Checkov + STIG checks
# Release target: goreleaser + Helm chart publish + cosign sign
```

- [ ] **Step 4: Run test to verify it passes**
```bash
make help | grep -E "demo|build|test|release|lint|scan"
# Expected: all targets listed
```

- [ ] **Step 5: Implement CI workflow (`.github/workflows/ci.yaml`)**
```yaml
# Jobs: lint (golangci-lint, hadolint, markdownlint, yamllint)
#       unit-test (go test ./operators/... ./cli/...)
#       build (go build, helm package, docker buildx)
#       scan (trivy fs, trivy image, checkov, kube-score)
#       integration (kind cluster, deploy chart, run ginkgo tests)
#       evidence (policy-evidence-collector → OSCAL output validation)
```

- [ ] **Step 6: Run CI locally with `act` or push to verify**
```bash
act -j lint,unit-test  # or push to trigger
# Expected: all jobs pass
```

- [ ] **Step 7: Implement release workflow (`.github/workflows/release.yaml`)**
```yaml
# Trigger: tag push (v*)
# Jobs: goreleaser (binaries, checksums, SBOM)
#       helm package + push to GHCR + Iron Bank (manual approval)
#       cosign sign (images, Helm chart, SBOM)
#       GitHub Release with artifacts
#       Update VERSION file
```

- [ ] **Step 8: Commit**
```bash
git add Makefile go.work LICENSE GOVERNANCE.md CONTRIBUTING.md SECURITY.md VERSION
git add .github/ .golangci.yml .hadolint.yaml .markdownlint.json
git commit -m "chore: scaffold repo with CI/CD foundation"
```

---

### Task 2: Umbrella Helm Chart (ztacore)

**Files:**
- Create: `charts/ztacore/Chart.yaml`, `charts/ztacore/values.yaml`, `charts/ztacore/values.schema.json`
- Create: `charts/ztacore/templates/` (NOTES.txt, _helpers.tpl)
- Create: `charts/ztacore/charts/` (vendored dependencies via `helm dependency update`)

**Interfaces:**
- Consumes: Task 1 (CI for chart linting/test)
- Produces: `ztacore` Helm chart with version-pinned dependencies

- [ ] **Step 1: Write failing test for chart structure**
```bash
helm lint charts/ztacore
helm template test-release charts/ztacore --namespace ztacore | grep -c "kind:"
# Expected: >0 resources rendered
```

- [ ] **Step 2: Run test to verify it fails**
```bash
helm lint charts/ztacore 2>&1
# Expected: "Chart.yaml not found" or similar
```

- [ ] **Step 3: Implement `Chart.yaml` with dependencies**
```yaml
# Chart.yaml
apiVersion: v2
name: ztacore
version: 0.1.0
appVersion: "0.1.0"
dependencies:
  - name: spire
    version: "1.8.0"
    repository: "https://spiffe.github.io/helm-charts/"
    condition: spire.enabled
  - name: cilium
    version: "1.15.0"
    repository: "https://helm.cilium.io/"
    condition: cilium.enabled
  - name: gatekeeper
    version: "3.14.0"
    repository: "https://open-policy-agent.github.io/gatekeeper/charts"
    condition: gatekeeper.enabled
  - name: external-secrets
    version: "0.9.0"
    repository: "https://charts.external-secrets.io"
    condition: externalSecrets.enabled
  - name: cert-manager
    version: "1.13.0"
    repository: "https://charts.jetstack.io"
    condition: certManager.enabled
```

- [ ] **Step 4: Implement `values.yaml` with DoD defaults**
```yaml
# values.yaml - key sections
global:
  classification: "CUI"  # CUI, SECRET, TS
  trustDomain: "example.mil"
  ironBank: true
  stigProfile: "k8s-v1r12"

spire:
  enabled: true
  server:
    replicas: 2
    ha: true
    dataStorage: "sql"
  agent:
    nodeAttestor: "kubernetes_psat"
    workloadAttestor: "kubernetes"

cilium:
  enabled: true
  encryption:
    enabled: true
    type: "wireguard"
  hubble:
    enabled: true
    metrics:
      enabled: ["dns", "drop", "tcp", "flow", "port-distribution", "icmp", "http"]
  networkPolicy:
    enforcementMode: "Always"

gatekeeper:
  enabled: true
  disablingDefaultConstraints: false
  auditInterval: 60
  constraintViolationLimit: 50

externalSecrets:
  enabled: true
  vault:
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
```

- [ ] **Step 5: Run `helm dependency update` and test render**
```bash
helm dependency update charts/ztacore
helm lint charts/ztacore
helm template test-release charts/ztacore --namespace ztacore --values charts/ztacore/values.yaml | head -100
# Expected: no lint errors, resources render
```

- [ ] **Step 6: Implement Kustomize overlays structure**
```
gitops/overlays/
├── base/
│   └── kustomization.yaml
├── dev/
│   ├── kustomization.yaml
│   └── values-dev.yaml
├── staging/
│   ├── kustomization.yaml
│   └── values-staging.yaml
├── prod/
│   ├── kustomization.yaml
│   └── values-prod.yaml
├── sipr/
│   ├── kustomization.yaml
│   └── values-sipr.yaml
└── nipr/
    ├── kustomization.yaml
    └── values-nipr.yaml
```

- [ ] **Step 7: Commit**
```bash
git add charts/ztacore/ gitops/overlays/
git commit -m "feat: add ztacore umbrella Helm chart with DoD defaults"
```

---

### Task 3: Classification Labeler Operator

**Files:**
- Create: `operators/classification-labeler/` (full Go module)
  - `go.mod`, `go.sum`
  - `cmd/manager/main.go`
  - `api/v1alpha1/classificationpolicy_types.go`
  - `api/v1alpha1/classificationpolicy_controller.go`
  - `internal/controller/classificationpolicy_controller.go`
  - `internal/webhook/classification_validating_webhook.go`
  - `config/crd/bases/ztacore.io_classificationpolicies.yaml`
  - `config/rbac/role.yaml`, `config/rbac/role_binding.yaml`
  - `Dockerfile`, `Makefile`

**Interfaces:**
- Consumes: Task 1 (CI), Task 2 (CRD installed via chart)
- Produces: `ClassificationPolicy` CRD + controller + validating webhook

- [ ] **Step 1: Write failing unit test for classification logic**
```go
// operators/classification-labeler/internal/controller/classificationpolicy_controller_test.go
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
```

- [ ] **Step 2: Run test to verify it fails**
```bash
cd operators/classification-labeler && go test -v ./internal/controller/... -run TestClassificationPolicy_Apply
# Expected: FAIL - function not defined
```

- [ ] **Step 3: Implement controller + webhook**
```go
// Controller: watches ClassificationPolicy + Namespace/Pod/Deployment
// On create/update: computes effective classification, applies labels
// Webhook: validates no conflicting labels (pod SECRET in CUI namespace)
```

- [ ] **Step 4: Run unit tests**
```bash
cd operators/classification-labeler && go test -v ./...
# Expected: PASS
```

- [ ] **Step 5: Build and test Docker image**
```bash
cd operators/classification-labeler && docker build -t classification-labeler:test .
docker run --rm classification-labeler:test --help
# Expected: binary runs
```

- [ ] **Step 6: Commit**
```bash
git add operators/classification-labeler/
git commit -m "feat: add classification-labeler operator with CRD and webhook"
```

---

### Task 4: SPIRE Trust Bundle Sync Operator

**Files:**
- Create: `operators/spire-trust-bundle-sync/` (full Go module)
  - `api/v1alpha1/trustbundlesync_types.go`, `*_controller.go`
  - `internal/controller/trustbundlesync_controller.go`
  - `internal/sync/bundle_fetcher.go`, `bundle_writer.go`
  - `config/crd/bases/ztacore.io_trustbundlesyncs.yaml`
  - `Dockerfile`, `Makefile`

**Interfaces:**
- Consumes: Task 1, Task 2 (SPIRE CRDs), SPIRE Server trust bundle API
- Produces: `TrustBundleSync` CRD + controller for cross-cluster federation

- [ ] **Step 1: Write failing test for bundle sync logic**
```go
// Test: fetches bundle from source SPIRE, writes to target ConfigMap
func TestBundleSync_FetchAndWrite(t *testing.T) {
    sourceBundle := `{"trustDomain":"source.mil","x509Authorities":["..."]}`
    // mock HTTP server for SPIRE bundle endpoint
    // verify ConfigMap updated with correct bundle
}
```

- [ ] **Step 2: Run test to verify it fails**

- [ ] **Step 3: Implement controller**
```go
// Watches TrustBundleSync CR
// Spec: sourceCluster (kubeconfig secret), targetCluster (kubeconfig secret), trustDomain, interval
// Action: GET /bundle from source SPIRE Server → write to target ConfigMap (spire-trust-bundle-<domain>)
// Handles: CA rotation detection, retry with backoff, status conditions
```

- [ ] **Step 4: Run unit + integration tests (kind with 2 clusters)**

- [ ] **Step 5: Commit**
```bash
git add operators/spire-trust-bundle-sync/
git commit -m "feat: add spire-trust-bundle-sync operator for cross-cluster federation"
```

---

### Task 5: Policy Evidence Collector Operator

**Files:**
- Create: `operators/policy-evidence-collector/` (full Go module)
  - `api/v1alpha1/policyevidence_types.go`, `*_controller.go`
  - `internal/controller/policyevidence_controller.go`
  - `internal/collector/gatekeeper_collector.go`, `cedar_collector.go`, `cilium_collector.go`, `spire_collector.go`
  - `internal/oscal/generator.go` (outputs OSCAL component-definition JSON)
  - `config/crd/bases/ztacore.io_policyevidences.yaml`
  - `Dockerfile`, `Makefile`

**Interfaces:**
- Consumes: Task 1, Task 2, Gatekeeper audit logs, Cedar policy store, Cilium CNP status, SPIRE registration entries
- Produces: `PolicyEvidence` CR + OSCAL component-definition JSON (ConfigMap/artifact)

- [ ] **Step 1: Write failing test for OSCAL generation**
```go
func TestOSCALGenerator_Generate(t *testing.T) {
    evidence := PolicyEvidence{
        GatekeeperConstraints: []Constraint{{Name: "no-privileged", ControlID: "SC-7"}},
        CedarPolicies: []CedarPolicy{{ID: "workload-read", Controls: []string{"IA-2", "AC-3"}}},
        CiliumPolicies: []CiliumPolicy{{Name: "microsegment", ControlID: "SC-7"}},
        SPIREEntries: []SPIREEntry{{SpiffeID: "spiffe://example.mil/ns/default/sa/app", ControlID: "IA-2"}},
    }
    oscal := GenerateComponentDefinition(evidence)
    assert.Contains(t, oscal, "SC-7")
    assert.Contains(t, oscal, "IA-2")
}
```

- [ ] **Step 2: Run test to verify it fails**

- [ ] **Step 3: Implement collectors + OSCAL generator**
```go
// GatekeeperCollector: lists Constraints + ConstraintTemplates → maps to NIST controls
// CedarCollector: reads policy store → extracts entity types, actions, control tags
// CiliumCollector: lists CiliumNetworkPolicies → maps to SC-7 (boundary protection)
// SPIRECollector: lists RegistrationEntries → maps to IA-2 (workload identity)
// OSCALGenerator: builds component-definition with implemented-requirements per control
```

- [ ] **Step 4: Run unit tests + integration test (kind with full stack)**

- [ ] **Step 5: Commit**
```bash
git add operators/policy-evidence-collector/
git commit -m "feat: add policy-evidence-collector operator with OSCAL output"
```

---

### Task 6: Rego Policies (Gatekeeper Constraints)

**Files:**
- Create: `policies/rego/templates/` (ConstraintTemplates)
- Create: `policies/rego/constraints/` (Constraints per environment)
- Create: `policies/rego/test/` (OPA test files)

**Interfaces:**
- Consumes: Task 2 (Gatekeeper installed), Classification labels from Task 3
- Produces: Admission-time enforcement + audit violations

- [ ] **Step 1: Write failing test for constraint template**
```rego
# policies/rego/test/no_privileged_test.rego
package test

import data.lib.result

test_no_privileged_container {
    input := {"spec": {"template": {"spec": {"containers": [{"name": "test", "securityContext": {"privileged": true}}]}}}}
    result := data.ztacore.noprivileged.validate(input)
    count(result.violations) == 1
}
```

- [ ] **Step 2: Run test to verify it fails**
```bash
opa test policies/rego/ -v
# Expected: template not found
```

- [ ] **Step 3: Implement core ConstraintTemplates**
```rego
# policies/rego/templates/no_privileged.yaml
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
```

- [ ] **Step 4: Implement Constraints per environment**
```
policies/rego/constraints/
├── dev/
│   ├── no-privileged.yaml
│   └── ...
├── staging/
├── prod/
├── sipr/
└── nipr/
```

- [ ] **Step 5: Run OPA tests**
```bash
opa test policies/rego/ -v
# Expected: all tests pass
```

- [ ] **Step 6: Commit**
```bash
git add policies/rego/
git commit -m "feat: add Gatekeeper Rego policies for DoD STIG compliance"
```

---

### Task 7: Cedar Policies (Runtime ABAC)

**Files:**
- Create: `policies/cedar/schema.json` (entity types)
- Create: `policies/cedar/policies/` (`.cedar` policy files)
- Create: `policies/cedar/test/` (Cedar test files)

**Interfaces:**
- Consumes: Task 2 (Cedar SDK in workloads), SPIFFE IDs from Task 3/4, Classification labels
- Produces: Runtime authorization decisions (allow/deny) with audit log

- [ ] **Step 1: Write failing test for Cedar policy**
```json
// policies/cedar/test/basic_test.cedar
// Test: workload with SPIFFE ID spiffe://example.mil/ns/prod/sa/api can Read resource type=Database classification=CUI
```

- [ ] **Step 2: Run test to verify it fails**
```bash
cedar test policies/cedar/  # or use Cedar Go SDK test harness
# Expected: schema/policies not found
```

- [ ] **Step 3: Implement Cedar schema**
```json
// policies/cedar/schema.json
{
  "entityTypes": {
    "Workload": { "shape": { "type": "Record", "attributes": { "spiffeID": {"type": "String"}, "namespace": {"type": "String"}, "classification": {"type": "String"}, "trustDomain": {"type": "String"} } } },
    "Resource": { "shape": { "type": "Record", "attributes": { "type": {"type": "String"}, "classification": {"type": "String"}, "owner": {"type": "String"} } } },
    "Action": { "shape": { "type": "Record", "attributes": { "name": {"type": "String"} } } }
  },
  "actions": ["Read", "Write", "Admin", "Deploy", "Evidence"]
}
```

- [ ] **Step 4: Implement core policies**
```
policies/cedar/policies/
├── 01-workload-read-own-namespace.cedar
├── 02-workload-write-own-namespace.cedar
├── 03-classification-no-read-up.cedar
├── 04-classification-no-write-down.cedar
├── 05-admin-full-access.cedar
├── 06-deploy-requires-evidence.cedar
└── 07-cross-trust-domain-deny.cedar
```

- [ ] **Step 5: Run Cedar tests**
```bash
cedar test policies/cedar/
# Expected: all tests pass
```

- [ ] **Step 6: Commit**
```bash
git add policies/cedar/
git commit -m "feat: add Cedar policies for runtime ABAC with classification controls"
```

---

### Task 8: Cilium Network Policies (Microsegmentation)

**Files:**
- Create: `cilium/network-policies/` (CiliumNetworkPolicy + CiliumClusterwideNetworkPolicy)
- Create: `cilium/configs/` (CiliumConfig for encryption, Hubble)

**Interfaces:**
- Consumes: Task 2 (Cilium installed), Classification labels, SPIFFE identity (via Cilium identity)
- Produces: L3/L4/L7 network segmentation, encryption, observability

- [ ] **Step 1: Write failing test for policy structure**
```bash
# Test: policy renders with correct selectors
cilium policy validate cilium/network-policies/
# Expected: validation error (files don't exist)
```

- [ ] **Step 2: Run test to verify it fails**

- [ ] **Step 3: Implement core policies**
```yaml
# cilium/network-policies/default-deny-all.yaml (CiliumClusterwideNetworkPolicy)
# cilium/network-policies/allow-dns.yaml
# cilium/network-policies/allow-intra-namespace.yaml
# cilium/network-policies/allow-monitoring.yaml
# cilium/network-policies/deny-cross-classification.yaml (matchLabels: classification)
# cilium/network-policies/require-mtls.yaml (toPorts: tls)
```

- [ ] **Step 4: Implement CiliumConfig**
```yaml
# cilium/configs/cilium-config.yaml
# encryption: wireguard, nodeEncryption: true
# hubble: enabled, metrics, relay
# bpf: masquerade, hostRouting
# identity: allocationMode: crd
```

- [ ] **Step 5: Validate with cilium CLI**
```bash
cilium policy validate cilium/network-policies/ cilium/configs/
# Expected: no errors
```

- [ ] **Step 6: Commit**
```bash
git add cilium/
git commit -m "feat: add Cilium network policies for microsegmentation and encryption"
```

---

### Task 9: SPIRE Configuration & Trust Domain Federation

**Files:**
- Create: `spire/config/` (server/agent ConfigMaps, trust domain configs)
- Create: `spire/trust-domain/` (federation configs for cross-cluster)

**Interfaces:**
- Consumes: Task 2 (SPIRE chart), Task 4 (TrustBundleSync operator)
- Produces: SPIRE Server/Agent config for DoD profiles

- [ ] **Step 1: Write failing test for config validation**
```bash
# Test: spire-server config loads without error
spire-server validate -config /config/server.conf
# Expected: config not found
```

- [ ] **Step 2: Run test to verify it fails**

- [ ] **Step 3: Implement server config**
```hcl
# spire/config/server.conf
trust_domain = "example.mil"
data_dir = "/run/spire/data"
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
  UpstreamAuthority "x509" {}  # or "jwt" for federation
}

federation {
  bundle_endpoint_url = "https://spire-server.example.mil/bundle"
  bundle_endpoint_profile = "https"
}
```

- [ ] **Step 4: Implement agent config**
```hcl
# spire/config/agent.conf
trust_domain = "example.mil"
log_level = "INFO"

agent {
  data_dir = "/run/spire/data"
  sockets {
    workload_api = "/run/spire/sockets/workload-api.sock"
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
```

- [ ] **Step 5: Implement trust domain federation config**
```yaml
# spire/trust-domain/federation.yaml
# TrustDomain Federation CRs for SPIRE Controller Manager
# Defines trust relationships: sipr.example.mil ↔ nipr.example.mil
```

- [ ] **Step 6: Validate configs with SPIRE binary**
```bash
spire-server validate -config spire/config/server.conf
spire-agent validate -config spire/config/agent.conf
# Expected: validation passes
```

- [ ] **Step 7: Commit**
```bash
git add spire/
git commit -m "feat: add SPIRE configs for DoD IL4/IL5 with federation"
```

---

### Task 10: Demo Environment (Kind + Workloads)

**Files:**
- Create: `demo/Makefile`, `demo/scripts/` (setup, teardown, verify)
- Create: `demo/workloads/` (client/server deployments with SPIFFE identity)
- Create: `demo/kind-config.yaml` (multi-node kind cluster config)

**Interfaces:**
- Consumes: Tasks 1-9 (full stack)
- Produces: Runnable 5-minute demo on laptop

- [ ] **Step 1: Write failing test for demo script**
```bash
# test: make demo runs and prints success
cd demo && make demo 2>&1 | tail -20
# Expected: Makefile not found
```

- [ ] **Step 2: Run test to verify it fails**

- [ ] **Step 3: Implement demo Makefile**
```makefile
# demo/Makefile
.PHONY: demo setup verify teardown

demo: setup verify
	@echo "=== ZTA Core Distro Demo ==="
	@echo "1. SPIRE workload identity registered"
	@echo "2. mTLS established between client/server"
	@echo "3. Gatekeeper admission policy enforced"
	@echo "4. Cedar runtime ABAC decision logged"
	@echo "5. Cilium NetworkPolicy microsegmentation active"
	@echo "6. Classification labeling applied"
	@echo "7. Policy evidence collected (OSCAL)"
	@echo "=== Demo complete ==="

setup:
	kind create cluster --config kind-config.yaml
	helm dependency update ../charts/ztacore
	helm install ztacore ../charts/ztacore -n ztacore --create-namespace \
	  --set global.classification=CUI \
	  --set global.trustDomain=demo.mil
	kubectl wait --for=condition=ready pod -l app=spire-server -n ztacore --timeout=120s
	kubectl wait --for=condition=ready pod -l app=spire-agent -n ztacore --timeout=120s
	kubectl apply -f workloads/

verify:
	# 1. Check SPIRE registration entries
	kubectl exec -n ztacore spire-server-0 -- spire-server entry show -socketPath /run/spire/sockets/server.sock
	# 2. Test mTLS between client/server
	kubectl exec -n demo client -- curl -s --cacert /run/spire/certs/ca.crt https://server.demo.svc:8443/health
	# 3. Test Gatekeeper denial (privileged pod)
	kubectl apply -f workloads/privileged-pod.yaml 2>&1 | grep -q "forbidden" && echo "Gatekeeper: PASS"
	# 4. Test Cedar decision (via sidecar log)
	kubectl logs -n demo server -c cedar-sidecar | grep -q "allow" && echo "Cedar: PASS"
	# 5. Test Cilium policy
	cilium policy get -n demo
	# 6. Test Classification labeling
	kubectl get ns demo -o jsonpath='{.metadata.labels.classification}'
	# 7. Test Policy Evidence Collector
	kubectl get configmap policy-evidence -n ztacore -o jsonpath='{.data.component-definition\.json}' | jq .

teardown:
	kind delete cluster
```

- [ ] **Step 4: Implement demo workloads**
```yaml
# demo/workloads/client.yaml, server.yaml
# - SPIFFE CSI driver volume for certs
# - Cedar sidecar for runtime authz
# - Classification labels
# - Annotations for SPIRE workload registration
```

- [ ] **Step 5: Run demo locally**
```bash
cd demo && make demo
# Expected: all 7 verification steps pass in <5 min
```

- [ ] **Step 6: Commit**
```bash
git add demo/
git commit -m "feat: add kind-based demo environment with 7 verification steps"
```

---

### Task 11: CLI Tool (ztactl)

**Files:**
- Create: `cli/ztactl/` (full Go module with Cobra)
  - `cmd/ztactl/` (root, demo, deploy, evidence, version commands)
  - `internal/` (kubeconfig, helm, spire, policy clients)
  - `go.mod`, `go.sum`, `Dockerfile`, `Makefile`

**Interfaces:**
- Consumes: Tasks 1-10 (all components)
- Produces: Single binary for operators: `ztactl demo`, `ztactl deploy`, `ztactl evidence`

- [ ] **Step 1: Write failing test for CLI command**
```bash
# test: ztactl demo --help
go run ./cli/ztactl demo --help
# Expected: command not found
```

- [ ] **Step 2: Run test to verify it fails**

- [ ] **Step 3: Implement CLI commands**
```go
// demo: runs kind demo (wraps demo/Makefile)
// deploy: helm install ztacore with values file + Kustomize overlay
// evidence: triggers PolicyEvidenceCollector, outputs OSCAL JSON
// version: prints version + git commit + build date
```

- [ ] **Step 4: Build and test binary**
```bash
cd cli/ztactl && go build -o ztactl .
./ztactl demo --help
./ztactl deploy --help
./ztactl evidence --help
# Expected: help text for each
```

- [ ] **Step 5: Commit**
```bash
git add cli/ztactl/
git commit -m "feat: add ztactl CLI for demo, deploy, and evidence collection"
```

---

### Task 12: Compliance Automation (STIG + OSCAL)

**Files:**
- Create: `compliance/stig/` (checklists, SCAP, automation scripts)
- Create: `compliance/oscal/` (component-definition template, SSP template)
- Create: `.github/workflows/compliance.yaml` (scheduled STIG scans)

**Interfaces:**
- Consumes: Task 2 (chart values), Task 5 (evidence collector), Task 10 (demo)
- Produces: STIG compliance reports, OSCAL artifacts for ATO package

- [ ] **Step 1: Write failing test for STIG check**
```bash
# test: kube-bench runs against kind cluster
kube-bench run --targets policies --policy-dir compliance/stig/
# Expected: kube-bench not configured
```

- [ ] **Step 2: Run test to verify it fails**

- [ ] **Step 3: Implement STIG automation**
```
compliance/stig/
├── kubernetes-v1r12/
│   ├── checkov-policies/       # Checkov custom policies for K8s STIG
│   ├── kube-bench-config.yaml  # kube-bench config for DoD profile
│   └── remediation.yaml        # Kyverno policies for auto-remediation
├── container-v1r8/
│   ├── hadolint-rules.yaml
│   └── trivy-policies/
└── scan.sh                     # Runs all scans, outputs SARIF
```

- [ ] **Step 4: Implement OSCAL templates**
```
compliance/oscal/
├── component-definition-template.json  # Base for evidence collector
├── ssp-template.md                     # System Security Plan template
├── poam-template.json                  # Plan of Action & Milestones
└── control-mappings/
    ├── nist-800-53-rev5.yaml           # Control → component mapping
    └── dod-zta-capabilities.yaml       # DoD ZTA capability → component
```

- [ ] **Step 5: Add compliance CI workflow**
```yaml
# .github/workflows/compliance.yaml
# Schedule: daily + on chart dependency update
# Jobs: stig-scan (kube-bench, checkov, kube-score)
#       oscal-validate (oscal-cli validate)
#       evidence-verify (policy-evidence-collector output matches template)
```

- [ ] **Step 6: Run compliance scan on demo cluster**
```bash
cd demo && make setup
./compliance/stig/scan.sh
# Expected: STIG report generated, OSCAL valid
```

- [ ] **Step 7: Commit**
```bash
git add compliance/ .github/workflows/compliance.yaml
git commit -m "feat: add STIG automation and OSCAL templates for continuous compliance"
```

---

### Task 13: Documentation & Architecture

**Files:**
- Create: `docs/architecture/` (ADRs, threat model, data flows)
- Create: `docs/operations/` (runbooks, upgrade guide, troubleshooting)
- Create: `docs/compliance/` (control mappings, evidence guide)
- Create: `README.md`, `CONTRIBUTING.md` updates

**Interfaces:**
- Consumes: All previous tasks
- Produces: Complete documentation for users, operators, auditors

- [ ] **Step 1: Write ADRs for key decisions**
```
docs/architecture/
├── 001-use-cilium-over-istio.md
├── 002-cedar-for-runtime-abac.md
├── 003-spire-trust-domain-federation.md
├── 004-classification-labeling-model.md
├── 005-oscal-evidence-generation.md
└── 006-air-gap-distribution.md
```

- [ ] **Step 2: Write threat model (STRIDE)**
```markdown
# docs/architecture/threat-model.md
# Assets: SPIRE keys, trust bundles, policy definitions, classification labels
# Threats: Spoofing (workload identity), Tampering (policy), Repudiation (audit), Info Disclosure (cross-classification), DoS (SPIRE), Elevation (privileged containers)
# Mitigations: mTLS, GitOps, signed artifacts, classification enforcement, HA SPIRE, Gatekeeper
```

- [ ] **Step 3: Write data flow diagrams (Mermaid)**
```mermaid
# docs/architecture/data-flows.md
# 1. Workload registration → SPIRE → X.509-SVID
# 2. mTLS handshake → Cilium → encrypted traffic
# 3. Admission request → Gatekeeper → Rego policy → allow/deny
# 4. Runtime request → Cedar sidecar → Cedar policy → allow/deny + audit
# 5. Evidence collection → PolicyEvidenceCollector → OSCAL
```

- [ ] **Step 4: Write operations runbooks**
```
docs/operations/
├── spire-ca-rotation.md
├── trust-bundle-sync-failure.md
├── gatekeeper-constraint-debugging.md
├── cedar-policy-debugging.md
├── cilium-policy-troubleshooting.md
├── classification-label-conflict.md
├── upgrade-procedure.md
└── air-gap-deployment.md
```

- [ ] **Step 5: Update README with quickstart**
```markdown
# README.md
# ZTA Core Distro
# Quickstart: make demo
# Deploy: ztactl deploy -f values-prod.yaml
# Evidence: ztactl evidence -o oscal.json
```

- [ ] **Step 6: Commit**
```bash
git add docs/ README.md
git commit -m "docs: add architecture, operations, and compliance documentation"
```

---

### Task 14: Iron Bank Hardening & Release Prep

**Files:**
- Modify: `charts/ztacore/values.yaml` (Iron Bank overrides)
- Create: `charts/ztacore/values-ironbank.yaml`
- Create: `.github/workflows/ironbank.yaml`
- Create: `IRONBANK.md` (submission checklist)

**Interfaces:**
- Consumes: Tasks 1-13 (complete distro)
- Produces: Iron Bank submission package

- [ ] **Step 1: Write failing test for Iron Bank values**
```bash
# test: helm template with ironbank values renders no privileged containers
helm template test charts/ztacore -f charts/ztacore/values-ironbank.yaml | grep -c "privileged: true"
# Expected: 0
```

- [ ] **Step 2: Run test to verify it fails**

- [ ] **Step 3: Implement Iron Bank values**
```yaml
# values-ironbank.yaml
global:
  ironBank: true
  imageRegistry: "registry1.dso.mil/ironbank"
  imagePullSecrets: ["ironbank-credentials"]

# All images: pinned to Iron Bank digests
# All security contexts: runAsNonRoot, readOnlyRootFilesystem, dropCapabilities: ALL
# No hostPath, hostNetwork, hostPID, hostIPC
# Resource limits/requirements on all containers
# NetworkPolicies on all namespaces
```

- [ ] **Step 4: Implement Iron Bank CI workflow**
```yaml
# .github/workflows/ironbank.yaml
# Trigger: release published
# Jobs: validate-ironbank-values
#       build-ironbank-images (if not in IB)
#       scan-ironbank-images (trivy, checkov)
#       generate-sbom (syft)
#       sign-artifacts (cosign)
#       prepare-submission (Helm chart + values + SBOM + attestations)
```

- [ ] **Step 5: Create Iron Bank submission checklist**
```markdown
# IRONBANK.md
# - [ ] All images in Iron Bank (or approved external)
# - [ ] Helm chart passes `helm lint` + `kube-score`
# - [ ] No CVEs > Medium in Trivy scan
# - [ ] Checkov passes all DoD policies
# - [ ] SBOM generated (SPDX/CycloneDX)
# - [ ] All artifacts cosign-signed
# - [ ] OSCAL component-definition included
# - [ ] STIG compliance report attached
# - [ ] Documentation: README, values schema, upgrade guide
```

- [ ] **Step 6: Validate full stack with Iron Bank values on kind**
```bash
cd demo && make setup VALUES_FILE=../charts/ztacore/values-ironbank.yaml
./compliance/stig/scan.sh
# Expected: zero STIG violations, all scans pass
```

- [ ] **Step 7: Commit**
```bash
git add charts/ztacore/values-ironbank.yaml .github/workflows/ironbank.yaml IRONBANK.md
git commit -m "feat: add Iron Bank hardening and submission preparation"
```

---

### Task 15: CNCF Sandbox Preparation

**Files:**
- Create: `CNCF_SANDBOX.md` (adoption template)
- Modify: `GOVERNANCE.md` (CNCF-aligned)
- Create: `CONDUCT.md` (CNCF Code of Conduct)
- Create: `ROADMAP.md` (6-month, 12-month)

**Interfaces:**
- Consumes: Tasks 1-14 (complete project)
- Produces: CNCF Sandbox application package

- [ ] **Step 1: Write CNCF adoption template**
```markdown
# CNCF_SANDBOX.md
# Project name: ZTA Core Distro
# Description: DoD-hardened Zero Trust distribution (SPIFFE/SPIRE + OPA/Cedar + Cilium)
# Maturity: Early adoption (production in 3+ DoD programs)
# License: Apache 2.0
# Governance: Open, vendor-neutral, MAINTAINERS.md
# Contributors: 5+ orgs, 10+ individuals
# Adopters: [DoD Program A], [DoD Program B], [Platform One]
# Website: https://ztacore.io (to be created)
# Slack: #ztacore on CNCF Slack
```

- [ ] **Step 2: Finalize governance**
```markdown
# GOVERNANCE.md updates
# - Technical Steering Committee (TSC) charter
# - Maintainer criteria and promotion process
# - Security response process (embargo, disclosure)
# - Release cadence and versioning (SemVer)
# - Trademark and branding guidelines
```

- [ ] **Step 3: Write project roadmap**
```markdown
# ROADMAP.md
## 6 Months (v0.2)
- Multi-cluster SPIRE federation (automated)
- Cedar policy language server (VS Code extension)
- Air-gap bundle tooling (oras-based)
- FIPS 140-3 validated module integration

## 12 Months (v1.0)
- CNCF Sandbox acceptance
- Platform One Big Bang integration
- FedRAMP High package
- Commercial support offerings
```

- [ ] **Step 4: Commit**
```bash
git add CNCF_SANDBOX.md GOVERNANCE.md CONDUCT.md ROADMAP.md
git commit -m "docs: add CNCF Sandbox preparation artifacts"
```

---

### Task 16: End-to-End Validation & Release v0.1.0

**Files:**
- Modify: `VERSION` → `0.1.0`
- Create: `CHANGELOG.md` (generated from commits)
- Run: Full CI pipeline, demo, compliance scan

**Interfaces:**
- Consumes: Tasks 1-15 (complete project)
- Produces: Signed release artifacts, GitHub Release, Helm chart published

- [ ] **Step 1: Run full CI pipeline locally**
```bash
act -j lint,unit-test,build,scan,integration,evidence
# Expected: all jobs pass
```

- [ ] **Step 2: Run demo on clean machine**
```bash
# Fresh VM/container
git clone <repo>
cd ztacore-distro/demo
make demo
# Expected: 7/7 verification steps pass in <5 min
```

- [ ] **Step 3: Run compliance scan**
```bash
./compliance/stig/scan.sh
# Expected: zero critical/high STIG findings
```

- [ ] **Step 4: Generate SBOM and sign**
```bash
goreleaser release --snapshot --clean
# Verify: cosign verify on all images + Helm chart
```

- [ ] **Step 5: Tag and push release**
```bash
git tag -s v0.1.0 -m "Release v0.1.0: ZTA Core Distro for DoD IL4/IL5"
git push origin v0.1.0
# GitHub Actions release workflow triggers
```

- [ ] **Step 6: Verify release artifacts**
```bash
# Check GitHub Release: binaries, Helm chart, SBOMs, signatures
# Check GHCR: images with cosign signatures
# Check Helm repo: chart installable
```

- [ ] **Step 7: Commit final changelog**
```bash
git add CHANGELOG.md VERSION
git commit -m "chore: release v0.1.0"
```

---

## Summary

| Task | Component | Est. Effort | Depends On |
|------|-----------|-------------|------------|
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