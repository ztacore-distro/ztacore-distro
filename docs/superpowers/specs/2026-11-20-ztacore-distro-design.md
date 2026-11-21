# ZTA Core Distro: SPIFFE/SPIRE + OPA/Cedar for DoD IL4/IL5

## Intent & Why

**Problem**: Every DoD program needs Zero Trust Architecture by 2027 (DoD ZTA RA v2.0). The building blocks exist (SPIRE, Istio, Cilium, OPA, Cedar) but **no production-hardened, STIG-compliant, Iron Bank-ready distribution** integrates them for DoD Impact Levels 4/5. Programs waste 6-12 months assembling, hardening, and accrediting the same stack.

**Solution**: An opinionated, version-pinned, continuously validated distribution that delivers:
- Workload identity (SPIFFE/SPIRE) → mTLS everywhere
- Fine-grained authorization (OPA/Rego + Cedar) → dynamic, context-aware policies
- GitOps deployment (ArgoCD/Flux) → auditable, reproducible
- STIG/SCAP automation → continuous compliance evidence (OSCAL-ready)

**Why now**: DoD ZTA 2027 deadline + Platform One / Iron Bank adoption curve + zero viable open source alternative at IL4/IL5.

---

## Goals

| Goal | Success Metric |
|------|----------------|
| **IL4/IL5 deployable** | Passes Iron Bank scan; runs on Platform One Big Bang |
| **5-minute demo** | `make demo` → workload identity + mTLS + policy decision in <5 min on kind/k3d |
| **Policy as Code** | Cedar policies for ABAC; Rego for admission control; both versioned in Git |
| **Continuous compliance** | STIG checks run in CI; OSCAL component definition generated |
| **CNCF Sandbox ready** | Governance, licensing, release process meet CNCF criteria |

---

## Non-Goals

- **Not a service mesh replacement** — integrates with Istio/Linkerd/Cilium, doesn't fork them
- **Not an identity provider** — SPIRE is the workload identity control plane; integrates with IdPs (Keycloak, Entra ID, PIV) via OIDC federation
- **Not a policy authoring UI** — policies are code (Cedar/Rego); Git is the source of truth
- **Not a commercial product** — Apache 2.0, community-governed, company-backed maintenance

---

## Anti-Goals (Failure Modes)

| Anti-Goal | Why It Fails |
|-----------|--------------|
| "Works on my cluster" | DoD requires reproducible, scanned, signed artifacts |
| "Policy in UI, not Git" | Breaks GitOps, audit trail, change control |
| "Latest upstream versions" | IL4/IL5 requires version pinning, CVE scanning, exception process |
| "Single-cluster only" | DoD demands multi-cluster, multi-classification (SIPR/NIPR) patterns |

---

## Constraints

| Constraint | Value |
|------------|-------|
| **License** | Apache 2.0 (all code, docs, Helm charts) |
| **Languages** | Go (controllers, operators), Rego (OPA), Cedar (AWS Cedar), Helm/Terraform (packaging) |
| **Kubernetes** | 1.28+ (DoD-approved versions only) |
| **Container registry** | Iron Bank (registry1.dso.mil), GHCR for public images |
| **Base images** | Distroless or UBI-minimal, STIG-hardened, signed with cosign |
| **Policy engine** | OPA Gatekeeper v3.14+ for admission; Cedar v0.18+ for runtime ABAC |
| **Identity** | SPIRE 1.8+ with Kubernetes workload registrar, OIDC Discovery Provider |
| **GitOps** | ArgoCD (Platform One default) + Kustomize overlays per environment |
| **Compliance** | STIG Kubernetes v1r12+, STIG Container v1r8+, NIST 800-53 Rev 5 control mapping |

---

## Approaches Considered

### Approach 1: Fork & Harden Upstream (Rejected)
Fork SPIRE, Istio, OPA, Cilium repos; apply patches; maintain forks.
- **Tradeoff**: Total control but unsustainable maintenance burden; upstream divergence; CNCF unlikely to accept forked components.

### Approach 2: Pure Helm/Kustomize Composition (Rejected)
Publish only Kustomize overlays and Helm values files for upstream charts.
- **Tradeoff**: Low maintenance but no integration testing, no version pinning guarantees, no custom operators for DoD patterns (e.g., classification labeling, cross-cluster SPIRE trust).

### Approach 3: Curated Distribution with Operators (Selected) ✅
- **Core**: Version-pinned `Chart.yaml` dependencies + `kustomization.yaml` overlays
- **Integration**: Custom operators for DoD patterns (ClassificationLabeler, SPIRETrustBundleSync, PolicyEvidenceCollector)
- **Validation**: Kind/k3d CI pipeline with STIG scans, policy conformance tests, OSCAL generation
- **Distribution**: Helm chart in Iron Bank + OCI registry; CLI for `make demo`/`make deploy`
- **Why**: Balances maintainability (upstream tracking), DoD specificity (operators), and adoption path (standard Helm/Kustomize).

---

## Technical Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| **SPIRE deployment** | SPIRE Operator (custom) + SPIRE Controller Manager | Manages SPIRE Server/Agent as CRDs; handles trust domain federation across clusters |
| **mTLS data plane** | Cilium (preferred) / Istio (optional) | Cilium: eBPF, lower overhead, native NetworkPolicy, Platform One aligned |
| **Admission control** | OPA Gatekeeper + custom constraint templates | Mature, Kubernetes-native, constraint templates = policy as CRDs |
| **Runtime ABAC** | Cedar (AWS) + Cedar Go SDK | Purpose-built for ABAC, human-readable, formal verification, growing DoD adoption |
| **Policy authoring** | Rego for K8s admission; Cedar for application/runtime | Right tool per layer; Cedar for business logic, Rego for K8s structural |
| **Secret management** | External Secrets Operator + Vault (Iron Bank) | No secrets in Git; IRSA/Workload Identity for cloud; SPIFFE CSI driver for workloads |
| **Observability** | OpenTelemetry Collector → Tempo/Loki/Prometheus (Platform One stack) | Vendor-neutral; Platform One standard |
| **SBOM/Provenance** | Syft + cosign + SLSA Level 3 GitHub Actions | Iron Bank requirement; executive order compliance |
| **Testing** | Kind (CI), k3d (local demo), k3s (air-gap staging) | Lightweight, multi-arch, air-gap capable |

---

## Repository Structure

```
ztacore-distro/
├── .github/
│   ├── workflows/           # CI: build, test, scan, sign, release
│   └── dependabot.yml
├── charts/
│   └── ztacore/             # Umbrella Helm chart (Chart.yaml deps + values)
├── operators/
│   ├── classification-labeler/    # Auto-labels resources by classification (CUI//SP/TS)
│   ├── spire-trust-bundle-sync/   # Syncs SPIRE trust bundles across clusters
│   └── policy-evidence-collector/ # Generates OSCAL component-definition from policy state
├── policies/
│   ├── rego/                # Gatekeeper constraint templates & constraints
│   │   ├── templates/
│   │   └── constraints/
│   └── cedar/               # Cedar policies (schema + policies)
│       ├── schema.json
│       └── policies/
├── spire/
│   ├── config/              # SPIRE server/agent configs (ConfigMaps)
│   └── trust-domain/        # Trust domain federation configs
├── cilium/
│   ├── network-policies/    # CiliumNetworkPolicies for microsegmentation
│   └── configs/             # CiliumConfig for eBPF, encryption, Hubble
├── gitops/
│   ├── argocd/              # ArgoCD Applications, AppProjects, ApplicationSets
│   └── overlays/            # Kustomize overlays: dev, staging, prod, sipre, nipr
├── demo/
│   ├── Makefile             # `make demo` → kind cluster + full stack
│   ├── scripts/
│   └── workloads/           # Demo workloads (client/server with SPIFFE identity)
├── compliance/
│   ├── stig/                # STIG checklists, SCAP content, automation scripts
│   └── oscal/               # OSCAL component-definition, SSP templates
├── cli/
│   └── ztactl/              # Go CLI: `ztactl demo`, `ztactl deploy`, `ztactl evidence`
├── docs/
│   ├── architecture/        # ADRs, threat model, data flow diagrams
│   ├── operations/          # Runbooks, upgrade guides, troubleshooting
│   └── compliance/          # Control mappings, evidence guides
├── tests/
│   ├── integration/         # Kind-based integration tests (Ginkgo)
│   ├── conformance/         # Policy conformance tests
│   └── e2e/                 # End-to-end demo scenario tests
├── Makefile                 # Top-level: build, test, release, demo
├── go.work                  # Go workspace for operators + CLI
├── LICENSE                  # Apache 2.0
├── GOVERNANCE.md            # CNCF-style governance
├── CONTRIBUTING.md
├── SECURITY.md              # Vulnerability disclosure, SLSA attestation
└── VERSION                  # Semantic version (also in Chart.yaml)
```

---

## Key Interfaces (What Builders Need)

### 1. SPIRE Operator CRD
```yaml
apiVersion: ztacore.io/v1alpha1
kind: SPIREServer
metadata:
  name: spire-server
  namespace: spire
spec:
  trustDomain: "example.mil"
  replicas: 2
  ha: true
  upstreamAuthority:
    type: "X509"  # or "JWT" for federation
  dataStorage:
    type: "sql"  # postgres CR for HA
---
apiVersion: ztacore.io/v1alpha1
kind: SPIREAgent
metadata:
  name: spire-agent
  namespace: spire
spec:
  serverAddress: "spire-server.spire.svc"
  nodeAttestors:
    - kubernetes_psat: {}
  workloadAttestors:
    - kubernetes: {}
```

### 2. Classification Labeler
```yaml
apiVersion: ztacore.io/v1alpha1
kind: ClassificationPolicy
metadata:
  name: default-classification
spec:
  defaultClassification: "CUI"
  namespaceSelectors:
    - matchLabels:
        classification: "CUI"
  podLabelSelectors:
    - matchLabels:
        app: "sensitive-workload"
        classification: "SECRET//SP"
```

### 3. Cedar Policy Schema
```json
{
  "entityTypes": {
    "Workload": {
      "shape": {
        "type": "Record",
        "attributes": {
          "spiffeID": { "type": "String" },
          "namespace": { "type": "String" },
          "classification": { "type": "String" },
          "trustDomain": { "type": "String" }
        }
      }
    },
    "Action": { "shape": { "type": "Record", "attributes": { "name": { "type": "String" } } } },
    "Resource": {
      "shape": {
        "type": "Record",
        "attributes": {
          "type": { "type": "String" },
          "classification": { "type": "String" },
          "owner": { "type": "String" }
        }
      }
    }
  },
  "actions": ["Read", "Write", "Admin", "Deploy"]
}
```

### 4. Policy Evidence Collector Output (OSCAL Component)
```json
{
  "component": {
    "type": "software",
    "title": "ZTA Core Distro Policy Configuration",
    "props": [
      { "name": "policy-engine", "value": "OPA Gatekeeper + Cedar" },
      { "name": "policy-count", "value": "47" }
    ],
    "controls": [
      {
        "id": "SC-7",
        "title": "Boundary Protection",
        "params": [{ "name": "microsegmentation", "value": "CiliumNetworkPolicy" }]
      },
      {
        "id": "IA-2",
        "title": "Identification and Authentication",
        "params": [{ "name": "workload-identity", "value": "SPIFFE/SPIRE" }]
      }
    ],
    "implementedRequirements": [
      { "controlId": "SC-7", "statements": [{ "statementId": "a", "description": "Cilium enforces L3/L4/L7 policies..." }] }
    ]
  }
}
```

---

## What's Left to the Builder

| Area | Decision Needed |
|------|-----------------|
| **Trust domain naming** | Convention: `org.mil` vs `program.env.mil` vs `cluster.env.mil` |
| **Cross-classification federation** | SIPR ↔ NIPR trust: manual bundle exchange or automated via CDS? |
| **Cedar vs Rego split** | Which policies live where? Recommendation: K8s structural → Rego; business ABAC → Cedar |
| **Air-gap bundle format** | Single tar.gz? OCI image with `oras`? Iron Bank sync tooling? |
| **Multi-tenancy model** | Shared SPIRE server per cluster? Per namespace? Per tenant? |
| **Policy testing framework** | OPA test + Cedar test in CI? Property-based testing for Cedar? |

---

## Review Focus (Inputs Most Likely to Bite)

1. **Malformed SPIFFE IDs in workload annotations** → SPIRE agent rejects registration; workload starts without identity → mTLS fails silently. *Test: negative SPIFFE ID patterns in integration tests.*

2. **Cedar policy evaluation timeout** → Complex policies + large entity stores → latency spikes in authz path. *Test: p99 latency < 5ms under 10k entities in conformance tests.*

3. **STIG control drift after upgrade** → Upstream chart update breaks STIG setting (e.g., `allowPrivilegeEscalation: false`). *Test: STIG scan in CI on every dependency update.*

4. **Trust bundle staleness in federated clusters** → SPIRE trust bundle not synced → cross-cluster mTLS fails after CA rotation. *Test: chaos test killing SPIRE server + verify bundle sync.*

5. **Classification label mismatch** → Pod labeled `SECRET` but namespace `CUI` → policy denies but error message unclear. *Test: validation webhook rejects conflicting labels at admission.*