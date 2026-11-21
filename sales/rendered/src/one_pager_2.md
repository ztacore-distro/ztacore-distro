---
marp: true
theme: default
pageless: true
size: A4 landscape
style: |
  section {
    font-family: "DejaVu Sans", sans-serif;
    font-size: 16px;
    padding: 28px 36px;
    background: #ffffff;
  }
  h1 { font-size: 26px; color: #2c3e50; border-bottom: 3px solid #3498db; padding-bottom: 6px; }
  pre {
    font-family: "DejaVu Sans Mono", "Liberation Mono", monospace;
    font-size: 12.5px;
    line-height: 1.22;
    white-space: pre;
    background: #f8f9fa;
    border: 1px solid #dfe6ec;
    border-radius: 6px;
    padding: 10px;
  }
  code { font-family: inherit; }
---

# ONE-PAGER 2: Technical Architecture (For Engineers, Architects, DevSecOps)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    ZTA CORE DISTRO — TECHNICAL ARCHITECTURE                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                      KUBERNETES CLUSTER (v1.28+)                    │   │
│  │                                                                       │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐              │   │
│  │  │   SPIRE      │  │   CILIUM     │  │   CEDAR      │              │   │
│  │  │  Server/Agent│  │  (CNI +      │  │  Sidecar     │              │   │
│  │  │  OIDC Disc.  │  │   Operator)  │  │  (AuthZ)     │              │   │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘              │   │
│  │         │                 │                 │                       │   │
│  │         └─────────────────┼─────────────────┘                       │   │
│  │                           ▼                                         │   │
│  │  ┌──────────────────────────────────────────────────────────────┐  │   │
│  │  │              POLICY EVIDENCE COLLECTOR (Operator)            │  │   │
│  │  │  • Watches: Gatekeeper Constraints, Cedar Policies,         │  │   │
│  │  │            Cilium NetworkPolicies, SPIRE RegistrationEntries │  │   │
│  │  │  • Normalizes to OSCAL 1.1.3 Component Definition           │  │   │
│  │  │  • Maps to NIST 800-53 Rev 5 (41+ controls)                │  │   │
│  │  │  • Emits continuous POA&M (OSCAL + Excel)                   │  │   │
│  │  └──────────────────────────────────────────────────────────────┘  │   │
│  │                                                                       │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐              │   │
│  │  │CLASSIF.      │  │TRUST BUNDLE  │  │  GATEKEEPER  │              │   │
│  │  │LABELER       │  │SYNC          │  │  (OPA/Rego)  │              │   │
│  │  │(Auto-label)  │  │(NIPR↔SIPR)   │  │  Admission   │              │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘              │   │
│  │                                                                       │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  [] DELIVERY                                                                │
│  ────────                                                                  │
│  • Helm umbrella chart (`charts/ztacore`) with 47 version-pinned images  │
│  • Kustomize overlays: dev, staging, prod, NIPr, SIPR, ironbank          │
│  • `ztactl` CLI: deploy, evidence, airgap, policy, spire                 │
│  • GitOps ready: ArgoCD ApplicationSet for multi-cluster                 │
│                                                                             │
│  [] COMPLIANCE BUILT-IN                                                    │
│  ────────────────────────                                                 │
│  OK STIG Kubernetes v1r12 (kube-bench + Checkov)                         │
│  OK STIG Container v1r8 (Trivy + Hadolint)                                │
│  OK NIST 800-53 Rev 5 control mappings (YAML → OSCAL)                    │
│  OK FIPS 140-3 validated images (BoringCrypto Go, aws-lc-rs Rust)        │
│  OK Air-gap bundles (oras + cosign signatures)                            │
│  OK SLSA Level 3 provenance, SBOMs (SPDX + CycloneDX)                    │
│                                                                             │
│  >> USE CASES                                                               │
│  ──────────                                                                 │
│  1. DoD IL4/IL5 workloads requiring ZTA compliance                        │
│  2. Cross-domain (NIPR↔SIPR) data sharing with CDS approval              │
│  3. cATO programs needing continuous evidence                            │
│  4. Classification enforcement (no-read-up/no-write-down)                │
│  5. Prime contractor OEM embedding                                        │
│  6. Federal Civilian FedRAMP High                                         │
│                                                                             │
│  ──────────────────────────────────────────────────────────────────────── │
│  DEPLOY: `ztactl deploy -f values-prod.yaml --overlay prod`              │
│  EVIDENCE: `ztactl evidence -o oscal.json`                               │
│  AIR-GAP: `ztactl airgap pull --bundle=... && ztactl airgap deploy`      │
└─────────────────────────────────────────────────────────────────────────────┘
```
