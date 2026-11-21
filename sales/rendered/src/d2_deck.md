---
marp: true
theme: default
paginate: true
size: 16:9
style: |
  section {
    font-family: "DejaVu Sans", sans-serif;
    font-size: 24px;
    color: #2c3e50;
    background: linear-gradient(135deg, #ffffff 0%, #f4f8fb 100%);
    padding: 48px 56px;
  }
  h1 { font-size: 34px; color: #2c3e50; border-bottom: 4px solid #3498db; padding-bottom: 10px; }
  pre {
    font-family: "DejaVu Sans Mono", "Liberation Mono", monospace;
    font-size: 17px;
    line-height: 1.35;
    white-space: pre-wrap;
    word-break: break-word;
    background: rgba(52, 152, 219, 0.07);
    border-left: 6px solid #3498db;
    border-radius: 4px;
    padding: 14px 18px;
  }
  code { font-family: inherit; }
  footer { color: #7f8c8d; font-size: 14px; }
---

# D2: Technical Deep-Dive — Engineers/Architects (12 Slides, 30 min)

_Presenter: [Name] · [Date]_

---

# Title + Agenda

```
ZTA CORE DISTRO — TECHNICAL ARCHITECTURE

Agenda:
1. Component architecture & data flows
2. SPIRE workload identity
3. Cilium eBPF microsegmentation
4. Cedar runtime ABAC
5. Gatekeeper admission control
6. Classification & cross-domain
7. OSCAL evidence generation
8. Deployment patterns (Helm, GitOps, air-gap, FIPS)
```

---

# Architecture Overview

```
┌─────────────────────────────────────────────────────┐
│                  KUBERNETES CLUSTER                   │
│                                                       │
│  ┌─────────┐    ┌─────────┐    ┌─────────┐         │
│  │  SPIRE  │◀──▶│ Cilium  │◀──▶│  Cedar  │         │
│  │(Identity)│    │(Network)│    │ (AuthZ) │         │
│  └────┬────┘    └────┬────┘    └────┬────┘         │
│       │              │              │               │
│       └──────────────┼──────────────┘               │
│                      ▼                               │
│          ┌───────────────────────────┐              │
│          │ PolicyEvidenceCollector   │              │
│          │ → OSCAL → NIST → POA&M    │              │
│          └───────────────────────────┘              │
│                                                       │
│  + ClassificationLabeler + TrustBundleSync           │
│  + OPA Gatekeeper + cert-manager + external-secrets  │
└─────────────────────────────────────────────────────┘
```

---

# SPIRE Workload Identity

```
WORKLOAD REGISTRATION & SVID ISSUANCE

Workload → SPIRE Agent (Workload API)
         → K8s PSAT node attestation
         → SPIRE Server validates node identity
         → Workload attestation (K8s SA token)
         → X.509-SVID + SPIFFE ID issued
         → SDS delivers SVID to workload

Key Points:
• SPIFFE ID format: spiffe://trust-domain/ns/namespace/sa/serviceaccount
• SVID TTL: 1 hour default (auto-rotation)
• Cross-domain: TrustBundleSync federates bundles NIPR↔SIPR
```

---

# Cilium eBPF mTLS

```
NO SIDECARS. WIREGUARD ENCRYPTION. L3/L4/L7 POLICY.

Client Workload → Cilium (client node)
                → WireGuard encrypted tunnel
                → Cilium (server node)
                → Server Workload

Benefits:
• 40% lower mTLS overhead vs. Istio sidecars
• FIPS-approved WireGuard encryption
• Identity-aware policies (SPIFFE IDs, not IPs)
• Hubble observability: flow logs, service map
```

---

# Cedar Runtime ABAC

```
HUMAN-READABLE POLICIES. FINE-GRAINED. PER-REQUEST.

// Cedar policy example
permit(
  principal is Workload,
  action == Action::"READ",
  resource is Database
)
when {
  principal.classification == resource.classification &&
  principal.trustDomain == resource.trustDomain
};

forbid(
  principal,
  action == Action::"WRITE",
  resource
)
when {
  principal.classification == "CUI" &&
  resource.classification == "SECRET"
};

Benefits:
• 60% fewer lines vs. equivalent Rego for ABAC
• Formal verification possible
• Human-readable → AO can review policy intent
• Integrated with SPIFFE identity + classification labels
```

---

# Gatekeeper Admission Control

```
PREVENT NON-COMPLIANT WORKLOADS AT DEPLOY TIME

User → kube-apiserver → Gatekeeper webhook → OPA/Rego evaluation
                                              │
                                    ┌─────────┴─────────┐
                                    ▼                   ▼
                              VIOLATION            COMPLIANT
                              Deny + Message       Allow

Pre-built ConstraintTemplates:
• No privileged containers
• No hostPath mounts
• Classification label required
• No-read-up/no-write-down enforcement
• STIG Kubernetes v1r12 baseline
• Resource limits required
```

---

# Classification & Cross-Domain

```
CLASSIFICATION ENFORCEMENT + TRUST FEDERATION

ClassificationLabeler:
• Auto-labels K8s resources by classification (CUI/SECRET/TS)
• Labels: pods, services, PVCs, namespaces
• Cedar policies enforce no-read-up/no-write-down

TrustBundleSync:
• Watches SPIRE Server bundle endpoints
• Exchanges bundles across trust domains (NIPR ↔ SIPR)
• Automated via K8s CRD (planned: ClusterSet)
• Enables cross-domain mTLS with CDS approval
```

---

# OSCAL Evidence Pipeline

```
POLICY STATE → OSCAL 1.1.3 → NIST 800-53 → POA&M

Watches: Gatekeeper Constraints, Cedar Policies, Cilium NetworkPolicies,
         SPIRE Registrations, STIG scan results
         │
         ▼
PolicyEvidenceCollector normalizes → generates:
• OSCAL Component Definition (JSON, 1.1.3)
• Control mapping (41+ controls: SC, IA, AC, CM, AU, SI)
• POA&M (OSCAL + Excel), auto-updated on finding changes
         │
         ▼
Continuous — not point-in-time. Every policy change triggers refresh.
```

---

# Deployment Patterns

```
FLEXIBLE DEPLOYMENT FOR ANY ENVIRONMENT

Helm (Standard):
  helm install zta-core charts/ztacore -n zta-system -f values-prod.yaml

GitOps (ArgoCD):
  ApplicationSet → multi-cluster overlays (dev/staging/prod/NIPR/SIPR)

Air-Gap (oras bundles):
  ztactl airgap pull --bundle=<digest> --registry=<airgap-reg>
  ztactl airgap verify --bundle=<digest>
  ztactl airgap deploy --overlay=prod

FIPS 140-3 (IL5):
  BoringCrypto Go + aws-lc-rs Rust + UBI 9 FIPS + fips=1 kernel
```

---

# Supply Chain Security

```
BUILT FOR DoD SUPPLY CHAIN REQUIREMENTS

• SLSA Level 3 provenance (slsa-github-generator)
• Cosign keyless signing (GitHub OIDC → Fulcio → Rekor)
• SBOMs: SPDX + CycloneDX (syft) for every image
• Pinned dependencies (Go/Rust/Helm) + Renovate automation
• Minimal base images: UBI 9 FIPS / distroless-fips
• Zero CVEs > Medium (Trivy gate in CI)
• Zero Checkov Critical/High (DoD policy pack)
```

---

# Comparison to Alternatives

```
COMPLEMENT, DON'T COMPETE

Platform One Big Bang:
  → Run ZTA Core INSIDE Big Bang for Cedar + OSCAL + Classification

Rancher Government / SUSE:
  → Rancher manages clusters; ZTA Core secures workloads

Spectro Cloud Palette:
  → Spectro for air-gap fleet; ZTA Core as "Zero Trust Pack"

Defense Primes:
  → Embed ZTA Core; focus on mission logic (18mo → weeks)
```

---

# Get Hands-On

```
DEPLOY IN 5 MINUTES

Prerequisites: Docker, kubectl, Helm, kind

  git clone https://github.com/ztacore-distro/ztacore-distro.git
  cd ztacore-distro
  make demo

Links:
• GitHub: github.com/ztacore-distro/ztacore-distro
• Docs: docs/ (architecture, operations, compliance)
• Slack: #ztacore on CNCF Slack
• Demo: make demo → kind cluster + 3-tier app + ZTA stack
```
