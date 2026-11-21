# ZTA Core Distro — AO Briefing Package

**Version:** 1.0  
**Classification:** For Authorizing Official Review  
**Purpose:** Enable AO to accept ZTA Core OSCAL evidence for interim ATO / cATO

> **Claim-status notice:** Customer, certification, and submission references in this package are illustrative until verified. Replace bracketed placeholders and confirm all named deployments before AO distribution.

---

## Executive Summary for AO

> **Bottom Line Up Front:** ZTA Core Distro generates **NIST OSCAL 1.1.3 compliant evidence** that maps directly to **NIST SP 800-53 Rev 5 controls** required for DoD ZTA. This package demonstrates how ZTA Core's automated evidence collection satisfies key control families (SC, IA, AC, CM) and produces a **live POA&M** — enabling transition from point-in-time ATO to **continuous ATO (cATO)**.

---

## 1. What is ZTA Core Distro?

ZTA Core Distro is an **open source (Apache 2.0), vendor-neutral distribution** that integrates the following DoD ZTA pillars into a single, version-pinned, STIG-hardened stack:

| ZTA Pillar | Component | Function |
|------------|-----------|----------|
| **Workload Identity** | SPIRE (SPIFFE) | Issues X.509-SVIDs to every workload; mutual TLS |
| **Microsegmentation** | Cilium (eBPF) | L3/L4/L7 network policies; encryption; no sidecars |
| **Admission Control** | OPA Gatekeeper (Rego) | Prevents non-compliant workloads from deploying |
| **Runtime ABAC** | Cedar | Fine-grained, human-readable authorization decisions |
| **Data Classification** | ClassificationLabeler | Labels all K8s resources by CUI/SECRET/TS |
| **Cross-Domain** | TrustBundleSync | Federates SPIRE trust bundles across NIPR/SIPR |
| **Compliance Evidence** | PolicyEvidenceCollector | **Generates OSCAL from live policy state** |

**Deployment:** Helm charts on any CNCF-certified Kubernetes (v1.28+). Iron Bank submission package prepared; listing not yet approved.

---

## 2. Evidence Generation Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    AUTOMATED EVIDENCE PIPELINE                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐   │
│  │ Gatekeeper   │  │ Cedar        │  │ Cilium       │  │ SPIRE        │   │
│  │ Constraints  │  │ Policies     │  │ NetworkPolicies│ │ Registration │   │
│  │ (Rego)       │  │ (Cedar)      │  │ (YAML)       │  │ Entries      │   │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘   │
│         │                 │                 │                 │            │
│         └─────────────────┼─────────────────┼─────────────────┘            │
│                           ▼                                                 │
│              ┌────────────────────────────┐                               │
│              │  PolicyEvidenceCollector   │                               │
│              │  (Kubernetes Operator)     │                               │
│              │  • Watches policy CRDs     │                               │
│              │  • Normalizes to OSCAL     │                               │
│              │  • Maps to NIST 800-53     │                               │
│              │  • Emits Component Def     │                               │
│              └──────────────┬─────────────┘                               │
│                             │                                             │
│              ┌──────────────┴──────────────┐                              │
│              │                             │                              │
│              ▼                             ▼                              │
│  ┌───────────────────────┐    ┌───────────────────────┐                 │
│  │ OSCAL Component       │    │ POA&M (OSCAL)         │                 │
│  │ Definition (JSON)     │    │ • Auto-generated      │                 │
│  │ • Components = policies│   │ • STIG findings       │                 │
│  │ • Controls = 800-53   │    │ • Policy drift        │                 │
│  │ • Implemented reqs    │    │ • Remediation tasks   │                 │
│  └───────────────────────┘    └───────────────────────┘                 │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

**Key Point:** Evidence is **not a point-in-time snapshot** — it's continuously refreshed as policies change, STIG scans run, or workloads are added/removed.

---

## 3. NIST SP 800-53 Rev 5 Control Coverage

ZTA Core's OSCAL Component Definition maps to the following control families. **Bold** = directly implemented by ZTA Core components.

| Control Family | Controls Addressed | ZTA Core Component | Evidence Type |
|----------------|-------------------|-------------------|---------------|
| **SC — System & Communications Protection** | | | |
| | **SC-7** Boundary Protection | Cilium NetworkPolicies | Component + Implementation |
| | **SC-7(3)** Access Points | Cilium + Gatekeeper | Component + Implementation |
| | **SC-7(4)** External Telecommunications | Cilium + TrustBundleSync | Component |
| | **SC-7(5)** Deny by Default | Cilium (default deny) | Component |
| | **SC-8** Transmission Confidentiality | Cilium mTLS (WireGuard) | Component |
| | **SC-8(1)** Cryptographic Protection | Cilium + SPIRE (FIPS) | Component |
| | **SC-13** Cryptographic Protection | SPIRE X.509-SVIDs | Component |
| | **SC-23** Session Authenticity | SPIRE mTLS | Component |
| **IA — Identification & Authentication** | | | |
| | **IA-2** Identification & Auth (Org) | SPIRE Workload Identity | Component + Implementation |
| | **IA-2(1)** Network Access to Privileged | SPIRE + Cedar | Component |
| | **IA-2(2)** Network Access to Non-Privileged | SPIRE + Cedar | Component |
| | **IA-2(8)** Access to Accounts / Replay Resistance | SPIRE SVID rotation | Component |
| | **IA-3** Device Identification | SPIRE Node Attestation | Component |
| | **IA-5** Authenticator Management | SPIRE SVID lifecycle | Component |
| | **IA-5(2)** PKI-Based Authentication | SPIRE (SPIFFE) | Component |
| **AC — Access Control** | | | |
| | **AC-1** Policy & Procedures | Cedar + Rego policies | Component |
| | **AC-2** Account Management | SPIRE Registration Entries | Component |
| | **AC-3** Access Enforcement | Cedar (runtime) + Gatekeeper (admission) | Component + Implementation |
| | **AC-3(7)** Role-Based Access Control | Cedar policies | Component |
| | **AC-3(10)** Attribute-Based Access Control | **Cedar (native ABAC)** | Component |
| | **AC-4** Information Flow Enforcement | Cilium + Cedar + Labeler | Component + Implementation |
| | **AC-4(8)** Security Policy Filters | ClassificationLabeler | Component |
| | **AC-4(21)** Cross-Domain Policy Enforcement | TrustBundleSync + Cedar | Component |
| | **AC-6** Least Privilege | Cedar + Gatekeeper | Component |
| | **AC-16** Security Attributes | ClassificationLabeler | Component + Implementation |
| | **AC-16(1)** Dynamic Attribute Association | Labeler (auto-label) | Component |
| | **AC-21** Information Sharing | TrustBundleSync | Component |
| **CM — Configuration Management** | | | |
| | **CM-2** Baseline Configuration | Helm charts + GitOps | Component |
| | **CM-2(2)** Automation Support | PolicyEvidenceCollector | Component |
| | **CM-3** Configuration Change Control | GitOps (ArgoCD) + Gatekeeper | Component |
| | **CM-6** Configuration Settings | STIG baseline + Helm values | Component |
| | **CM-6(1)** Automated Mgmt / Verification | STIG scan + Checkov | Component |
| | **CM-8** System Component Inventory | SPIRE Registration Entries | Component |
| | **CM-11** User-Installed Software | Gatekeeper admission | Component |
| **AU — Audit & Accountability** | | | |
| | **AU-2** Event Logging | Cedar audit logs + Gatekeeper | Component |
| | **AU-3** Content of Audit Records | Structured JSONL | Component |
| | **AU-6** Audit Review & Analysis | PolicyEvidenceCollector | Component |
| | **AU-12** Audit Generation | All components | Component |
| **SI — System & Information Integrity** | | | |
| | **SI-4** System Monitoring | Cilium Hubble + Cedar logs | Component |
| | **SI-4(1)** System-Wide Monitoring | Hubble + PolicyEvidenceCollector | Component |
| | **SI-7** Software Integrity | Cosign signatures + SBOM | Component |

> **Total: 30+ controls** with direct component-to-control traceability in OSCAL.

---

## 4. OSCAL Component Definition — Sample Output

```json
{
  "component-definition": {
    "metadata": {
      "title": "ZTA Core Distro Component Definition",
      "version": "0.1.0",
      "last-modified": "2026-11-21T14:30:00Z",
      "oscal-version": "1.1.3",
      "parties": [
        {
          "uuid": "ztacore-org",
          "type": "organization",
          "name": "ZTA Core Distro Project"
        }
      ]
    },
    "components": [
      {
        "uuid": "cilium-mtls",
        "type": "software",
        "title": "Cilium eBPF mTLS Microsegmentation",
        "description": "Provides L3/L4/L7 network policies with WireGuard encryption...",
        "control-implementations": [
          {
            "source": "nist-800-53-r5",
            "implemented-requirements": [
              {
                "uuid": "sc-7-cilium",
                "control-id": "SC-7",
                "statements": [
                  {
                    "statement-id": "sc-7_smt.a",
                    "description": "Cilium enforces default-deny network policies...",
                    "by-components": ["cilium-mtls"]
                  }
                ]
              },
              {
                "uuid": "sc-8-cilium",
                "control-id": "SC-8",
                "statements": [
                  {
                    "statement-id": "sc-8_smt.a",
                    "description": "WireGuard encryption (FIPS-approved) for all pod-to-pod traffic...",
                    "by-components": ["cilium-mtls"]
                  }
                ]
              }
            ]
          }
        ]
      },
      {
        "uuid": "spire-identity",
        "type": "software",
        "title": "SPIRE Workload Identity (SPIFFE)",
        "description": "Issues X.509-SVIDs to workloads via Kubernetes attestation...",
        "control-implementations": [
          {
            "source": "nist-800-53-r5",
            "implemented-requirements": [
              {
                "uuid": "ia-2-spire",
                "control-id": "IA-2",
                "statements": [
                  {
                    "statement-id": "ia-2_smt.a",
                    "description": "Every workload receives a SPIFFE ID and X.509-SVID...",
                    "by-components": ["spire-identity"]
                  }
                ]
              }
            ]
          }
        ]
      },
      {
        "uuid": "cedar-abac",
        "type": "software",
        "title": "Cedar Runtime Attribute-Based Access Control",
        "description": "Human-readable policies evaluated at runtime per request...",
        "control-implementations": [
          {
            "source": "nist-800-53-r5",
            "implemented-requirements": [
              {
                "uuid": "ac-3-cedar",
                "control-id": "AC-3",
                "statements": [
                  {
                    "statement-id": "ac-3_smt.a",
                    "description": "Cedar enforces fine-grained authorization decisions...",
                    "by-components": ["cedar-abac"]
                  }
                ]
              },
              {
                "uuid": "ac-4-cedar",
                "control-id": "AC-4",
                "statements": [
                  {
                    "statement-id": "ac-4(21)_smt.a",
                    "description": "Cross-domain policies enforced via Cedar + TrustBundleSync...",
                    "by-components": ["cedar-abac", "trust-bundle-sync"]
                  }
                ]
              }
            ]
          }
        ]
      },
      {
        "uuid": "classification-labeler",
        "type": "software",
        "title": "ClassificationLabeler Operator",
        "description": "Automatically labels K8s resources by DoD classification...",
        "control-implementations": [
          {
            "source": "nist-800-53-r5",
            "implemented-requirements": [
              {
                "uuid": "ac-16-labeler",
                "control-id": "AC-16",
                "statements": [
                  {
                    "statement-id": "ac-16_smt.a",
                    "description": "All resources labeled with classification (CUI/SECRET/TS)...",
                    "by-components": ["classification-labeler"]
                  }
                ]
              }
            ]
          }
        ]
      },
      {
        "uuid": "gatekeeper-admission",
        "type": "software",
        "title": "OPA Gatekeeper Admission Control",
        "description": "Rego policies prevent non-compliant workloads at deploy time...",
        "control-implementations": [
          {
            "source": "nist-800-53-r5",
            "implemented-requirements": [
              {
                "uuid": "cm-11-gatekeeper",
                "control-id": "CM-11",
                "statements": [
                  {
                    "statement-id": "cm-11_smt.a",
                    "description": "Prevents privileged containers, hostPath, etc. at admission...",
                    "by-components": ["gatekeeper-admission"]
                  }
                ]
              }
            ]
          }
        ]
      },
      {
        "uuid": "trust-bundle-sync",
        "type": "software",
        "title": "SPIRE Trust Bundle Sync Operator",
        "description": "Federates SPIRE trust bundles across trust domains (NIPR/SIPR)...",
        "control-implementations": [
          {
            "source": "nist-800-53-r5",
            "implemented-requirements": [
              {
                "uuid": "ac-21-tbs",
                "control-id": "AC-21",
                "statements": [
                  {
                    "statement-id": "ac-21_smt.a",
                    "description": "Automated trust bundle exchange enables cross-domain mTLS...",
                    "by-components": ["trust-bundle-sync"]
                  }
                ]
              }
            ]
          }
        ]
      }
    ],
    "back-matter": {
      "resources": [
        {
          "uuid": "nist-800-53-r5",
          "title": "NIST SP 800-53 Revision 5",
          "href": "https://csrc.nist.gov/publications/detail/sp/800-53/rev-5/final"
        }
      ]
    }
  }
}
```

---

## 5. POA&M Automation

### 5.1 How It Works

```
STIG Scan Findings  +  Policy Drift  +  OSCAL Gaps
        │                    │                │
        └────────────────────┼────────────────┘
                             ▼
              ┌─────────────────────────┐
              │ PolicyEvidenceCollector │
              │   (Continuous Mode)     │
              └───────────┬─────────────┘
                          ▼
              ┌─────────────────────────┐
              │   OSCAL POA&M (JSON)    │
              │  • Task per finding     │
              │  • Auto-assignment      │
              │  • Milestone tracking   │
              │  • Status updates       │
              └───────────┬─────────────┘
                          ▼
        ┌─────────────────┼─────────────────┐
        ▼                 ▼                 ▼
   Excel Export      Dashboard          AO Review
   (for PMO)         (Grafana)          (Quarterly)
```

### 5.2 Sample POA&M Entry (OSCAL)

```json
{
  "poam": {
    "uuid": "poam-2026-001",
    "title": "Cilium Default-Denylist Policy Gap",
    "description": "Namespace 'zta-pilot' missing default-deny NetworkPolicy for ingress",
    "origin": "STIG Scan - K8S-STIG-0042",
    "risk-id": "RISK-2026-001",
    "security-control": ["SC-7", "SC-7(5)"],
    "point-of-contact": [
      {
        "role": "system-owner",
        "party-uuid": "program-pm"
      },
      {
        "role": "technical-lead",
        "party-uuid": "devsecops-lead"
      }
    ],
    "tasks": [
      {
        "uuid": "task-001",
        "title": "Deploy default-deny NetworkPolicy to zta-pilot",
        "description": "Apply CiliumNetworkPolicy with default deny ingress/egress",
        "status": "not-started",
        "target-completion": "2026-11-28",
        "assigned-to": "devsecops-lead"
      },
      {
        "uuid": "task-002",
        "title": "Validate policy enforcement",
        "description": "Test ingress/egress blocked without explicit allow",
        "status": "not-started",
        "target-completion": "2026-11-30",
        "assigned-to": "devsecops-lead"
      }
    ],
    "milestones": [
      {
        "uuid": "ms-001",
        "title": "Policy Deployed",
        "description": "Default-deny policy active in namespace",
        "date": "2026-11-28"
      },
      {
        "uuid": "ms-002",
        "title": "Validation Complete",
        "description": "STIG scan passes K8S-STIG-0042",
        "date": "2026-11-30"
      }
    ],
    "status": "open"
  }
}
```

### 5.3 POA&M Lifecycle

| Event | POA&M Action | Frequency |
|-------|-------------|-----------|
| STIG scan runs | New findings → tasks; resolved findings → close tasks | Daily (scheduled) |
| Policy changed (GitOps) | Drift detected → new task; compliance restored → close | Continuous (webhook) |
| New workload deployed | Classification check → task if unlabeled | Per deployment |
| Cedar policy added | Control coverage updated → OSCAL refreshed | Per policy |
| Monthly review | PMO updates status, milestones, risk acceptance | Monthly |
| Quarterly AO review | AO reviews open risks, accepts/residual | Quarterly |

---

## 6. STIG Compliance Evidence

### 6.1 STIG Baselines Covered

| STIG | Version | Tool | Controls |
|------|---------|------|----------|
| **Kubernetes** | v1r12 | kube-bench + Checkov | 120+ rules |
| **Container** | v1r8 | Trivy + Hadolint | 80+ rules |
| **Network (Cilium)** | Custom | Checkov + Cilium lint | 40+ rules |
| **SPIRE** | Custom | Checkov | 20+ rules |

### 6.2 Sample STIG Finding (SARIF)

```json
{
  "runs": [{
    "tool": {
      "driver": {
        "name": "kube-bench",
        "version": "0.6.0",
        "informationUri": "https://github.com/aquasecurity/kube-bench"
      }
    },
    "results": [{
      "ruleId": "K8S-STIG-0042",
      "level": "error",
      "message": {
        "text": "Default namespace missing default-deny NetworkPolicy"
      },
      "locations": [{
        "physicalLocation": {
          "artifactLocation": {
            "uri": "kubernetes/manifests/namespace/zta-pilot.yaml"
          }
        }
      }],
      "properties": {
        "stig-id": "K8S-STIG-0042",
        "severity": "high",
        "nist-controls": ["SC-7", "SC-7(5)"],
        "remediation": "Apply CiliumNetworkPolicy with default deny"
      }
    }]
  }]
}
```

### 6.3 STIG → OSCAL → POA&M Traceability

```
K8S-STIG-0042 (High)
    │
    ├── OSCAL Component: cilium-mtls
    │       └── Implements: SC-7, SC-7(5)
    │
    ├── POA&M Task: task-001 (Deploy default-deny)
    │       └── Assigned: devsecops-lead
    │       └── Due: 2026-11-28
    │
    └── Remediation: CiliumNetworkPolicy manifest (GitOps)
            └── Verified: Next STIG scan
```

**Every finding has a complete audit trail from STIG rule → NIST control → Component → POA&M task → Remediation → Verification.**

---

## 7. Continuous Authorization (cATO) Readiness

### 7.1 cATO Evidence Package (Delivered Quarterly)

| Artifact | Format | Source | Frequency |
|----------|--------|--------|-----------|
| **System Security Plan (SSP)** | OSCAL SSP (JSON) | Template + auto-populated | Quarterly |
| **Component Definition** | OSCAL Component (JSON) | PolicyEvidenceCollector | Continuous |
| **POA&M** | OSCAL POA&M (JSON) | PolicyEvidenceCollector | Continuous |
| **STIG Scan Reports** | SARIF + HTML | kube-bench/Checkov/Trivy | Daily |
| **Cedar Audit Logs** | JSONL | Cedar sidecars | Continuous |
| **Gatekeeper Audit Logs** | JSONL | Gatekeeper | Continuous |
| **SPIRE Audit Logs** | JSONL | SPIRE Server | Continuous |
| **Cilium Policy Diff** | YAML diff | GitOps (ArgoCD) | Per change |
| **Risk Acceptance Memos** | PDF | PMO/ISSO | As needed |

### 7.2 cATO Dashboard (Grafana)

```
┌─────────────────────────────────────────────────────────────────┐
│                    ZTA Core cATO Dashboard                      │
├─────────────────────────────────────────────────────────────────┤
│  OVERALL POSTURE:  ████████████░░░░░░░░  85% (Target: >90%)    │
├─────────────────────────────────────────────────────────────────┤
│  CONTROL FAMILY COMPLIANCE                                      │
│  SC (System Protection):     ████████████████░░  92%           │
│  IA (Identity & Auth):       █████████████████░  95%           │
│  AC (Access Control):        ████████████████░░  90%           │
│  CM (Config Mgmt):           ██████████████░░░░  85%           │
│  AU (Audit):                 ████████████░░░░░░  80%           │
│  SI (Integrity):             ███████████████░░░  88%           │
├─────────────────────────────────────────────────────────────────┤
│  OPEN POA&M ITEMS: 12 (Critical: 0, High: 3, Medium: 5, Low: 4)│
│  STIG FINDINGS (30-day trend): ████░░░░░░░░░░░░░░░░░░░░░░░  -40%│
│  POLICY DRIFT EVENTS (30-day): 3 (all auto-remediated)         │
│  CEDAR DECISIONS (24hr): 147,823 (Allow: 94%, Deny: 6%)        │
│  GATEKEEPER ADMISSIONS (24hr): 234 (Denied: 12 - all STIG)     │
└─────────────────────────────────────────────────────────────────┘
```

---

## 8. Common AO Questions & Answers

| Question | Answer |
|----------|--------|
| **"Is OSCAL output validated?"** | Yes — `oscal-cli validate` passes against NIST 1.1.3 schema. We include validation report in every evidence package. |
| **"How do I know evidence isn't fabricated?"** | Evidence is generated **from live Kubernetes state** (CRDs, API server) by the PolicyEvidenceCollector operator. We provide the operator's source code (Apache 2.0) and build provenance (SLSA L3, cosign signatures). |
| **"What if a policy changes between scans?"** | PolicyEvidenceCollector watches Kubernetes CRDs in real-time. OSCAL Component Definition updates within **seconds** of policy change. POA&M tasks auto-create for drift. |
| **"How are STIG findings verified as fixed?"** | Next STIG scan (daily) validates remediation. POA&M task auto-closes when finding disappears. Audit trail shows: finding → task → remediation commit → scan pass → task close. |
| **"Can we customize control mappings?"** | Yes — mappings are YAML files in `compliance/oscal/control-mappings/`. You can add program-specific controls or overlay mappings. |
| **"What about supply chain / SBOM?"** | Every image has SPDX + CycloneDX SBOM (syft), cosign signatures (keyless + hardware), and SLSA L3 provenance. Included in OSCAL component metadata. |
| **"How does this work in air-gap / IL5?"** | Air-gap bundles (oras) include all images, charts, binaries, SBOMs, and evidence tools. `ztactl evidence` runs fully offline. FIPS-validated images available for IL5. |
| **"What's the audit burden on my team?"** | **Near zero for continuous evidence.** PolicyEvidenceCollector runs as a cluster operator. Your team reviews: quarterly POA&M, monthly risk acceptance, annual SSP refresh. |
| **"Can we use this for FedRAMP / civilian?"** | Yes — NIST 800-53 Rev 5 mappings are standard. FedRAMP High package adds FedRAMP-specific parameter values and SSP templates. |
| **"What if we need a control ZTA Core doesn't cover?"** | OSCAL Component Definition is extensible. Add custom components for non-ZTA controls (e.g., physical, personnel). ZTA Core covers the **technical/implementation** controls. |

---

## 9. Pilot Evidence Review Checklist (Day 9)

*Use this during the AO/ISSO review meeting.*

### 9.1 Architecture & Scope
- [ ] Pilot namespace architecture matches production pattern
- [ ] Classification level (CUI/SECRET) matches target environment
- [ ] All ZTA Core components deployed and healthy
- [ ] Sample application representative of production workloads

### 9.2 Identity & Encryption
- [ ] All workloads have SPIFFE IDs (verify: `spire-agent api fetch x509svid`)
- [ ] mTLS verified between all tiers (verify: `cilium connectivity test`)
- [ ] Certificate rotation observed (SPIRE TTL = 1hr default)
- [ ] FIPS mode validated (if IL5 pilot)

### 9.3 Admission Control
- [ ] STIG baseline constraints deployed (Gatekeeper)
- [ ] Classification constraints deployed (no-read-up/no-write-down)
- [ ] Test violations blocked at admission (show rejected pods)
- [ ] Constraint templates match DoD STIG requirements

### 9.4 Runtime Authorization
- [ ] Cedar policies authored for pilot use cases
- [ ] Allow/deny decisions logged (show audit log entries)
- [ ] Classification enforcement demonstrated (cross-classification deny)
- [ ] Policy syntax human-readable (show Cedar policy file)

### 9.5 Classification & Cross-Domain
- [ ] ClassificationLabeler applied labels to all resources
- [ ] Labels visible on pods, services, PVCs, namespaces
- [ ] TrustBundleSync configured (if cross-domain pilot)
- [ ] Cross-domain mTLS tested (if applicable)

### 9.6 Evidence Artifacts
- [ ] STIG scan report reviewed (SARIF + HTML)
- [ ] OSCAL Component Definition validated (oscal-cli)
- [ ] NIST 800-53 control mappings verified (SC-7, IA-2, AC-3, CM-2 minimum)
- [ ] POA&M draft reviewed (tasks, milestones, assignments)
- [ ] All artifacts traceable: STIG → Control → Component → POA&M

### 9.7 AO Determination
- [ ] Evidence sufficient for **interim ATO** (90 days)
- [ ] Evidence sufficient for **cATO package** (with continuous pipeline)
- [ ] Gaps identified → documented in POA&M
- [ ] Risk acceptance decisions recorded
- [ ] Next review date set (recommend: 30 days)

---

## 10. Contact for AO Follow-Up

| Role | Name | Email | Phone | Clearance |
|------|------|-------|-------|-----------|
| **Chief Security Officer** | [TBD] | security@ztacore.io | [TBD] | TS/SCI |
| **Compliance Lead** | [TBD] | compliance@ztacore.io | [TBD] | TS/SCI |
| **Lead Engineer (Evidence)** | [TBD] | evidence@ztacore.io | [TBD] | Secret |
| **Program Liaison** | [TBD] | programs@ztacore.io | [TBD] | Secret |

---

## Appendix A: Acronyms

| Acronym | Expansion |
|---------|-----------|
| ATO | Authority to Operate |
| cATO | Continuous Authority to Operate |
| CNCF | Cloud Native Computing Foundation |
| CUI | Controlled Unclassified Information |
| FIPS | Federal Information Processing Standards |
| OSCAL | Open Security Controls Assessment Language |
| POA&M | Plan of Action and Milestones |
| SARIF | Static Analysis Results Interchange Format |
| SSP | System Security Plan |
| STIG | Security Technical Implementation Guide |
| SPIFFE | Secure Production Identity Framework For Everyone |
| SPIRE | SPIFFE Runtime Environment |
| ZTA | Zero Trust Architecture |

---

**END OF AO BRIEFING PACKAGE**

*This package is provided to AOs/ISSOs during pilot Day 9 review. Update per pilot feedback.*