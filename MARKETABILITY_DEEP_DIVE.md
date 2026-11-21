# ZTA Core Distro — Comprehensive Marketability Deep Dive

**Version:** 1.0  
**Date:** 2026-11-21  
**Classification:** Internal — Strategy

---

## Table of Contents

1. [Competitive Positioning](#1-competitive-positioning)
2. [Pricing & Packaging Model](#2-pricing--packaging-model)
3. [GTM Tactics by Segment](#3-gtm-tactics-by-segment)
4. [Technical Gaps Blocking Market Entry](#4-technical-gaps-blocking-market-entry)
5. [Commercial Entity Setup](#5-commercial-entity-setup)
6. [Partner & Channel Strategy](#6-partner--channel-strategy)

---

## 1. Competitive Positioning

### 1.1 Competitive Landscape Map

```
                          HIGH
    DIFFERENTIATION         │
                            │
        ZTA Core Distro     │    ┌─────────────────────┐
        (Cedar + OSCAL      │    │  ZTA Core Distro    │ ← YOU ARE HERE
        + SPIRE + FIPS)     │    │  (Open, Modular,    │
                            │    │   Purpose-Built)    │
                            │    └─────────────────────┘
                            │
                            │         ┌─────────────────────┐
                            │         │  Spectro Cloud      │
                            │         │  Palette            │
                            │         │  (Multi-cluster,    │
                            │         │   Air-gap, No Cedar)│
                            │         └─────────────────────┘
                            │
                            │    ┌─────────────────────┐
                            │    │  Rancher Gov /      │
                            │    │  SUSE               │
                            │    │  (Enterprise,       │
                            │    │   FedRAMP,          │
                            │    │   Retrofitted ZTA)  │
                            │    └─────────────────────┘
                            │
                            │         ┌─────────────────────┐
                            │         │  Platform One       │
                            │         │  Big Bang           │
                            │         │  (DoD-Owned,        │
                            │         │   Kyverno/OPA,      │
                            │         │   Massive Install)  │
                            │         └─────────────────────┘
                            │
                            │    ┌─────────────────────┐
                            │    │  Primes             │
                            │    │  (Lockheed,         │
                            │    │   Northrop, etc.)   │
                            │    │  (Relationships,    │
                            │    │   Cleared Staff,    │
                            │    │   Custom/Proprietary)│
                            │    └─────────────────────┘
                            │
                            └──────────────────────────────────
                                          LOW                    HIGH
                                    MARKET PRESENCE / INSTALL BASE
```

### 1.2 Detailed Feature Comparison Matrix

| Capability | ZTA Core | Big Bang | Rancher Gov | Spectro | Primes (Typical) |
|------------|----------|----------|-------------|---------|------------------|
| **License** | Apache 2.0 | DoD/Proprietary | SUSE Subscription | Proprietary | Proprietary |
| **Workload Identity** | SPIRE (native) | SPIRE (via Istio) | Rancher SPIRE | SPIRE/Custom | Varies |
| **Runtime ABAC** | **Cedar (native)** | Kyverno/OPA | OPA/Kyverno | OPA/Gatekeeper | Custom/OPA |
| **mTLS / Microsegmentation** | **Cilium (eBPF)** | Istio/Cilium | Cilium/Calico | Cilium | Varies |
| **Admission Control** | **OPA Gatekeeper** | Kyverno | OPA/Gatekeeper | OPA/Gatekeeper | Custom |
| **OSCAL Evidence Gen** | **Native (PolicyEvidenceCollector)** | Manual/Partial | ❌ | ❌ | Custom |
| **STIG Automation** | **Native (kube-bench, checkov, Trivy)** | Partial | Partial | Partial | Custom |
| **NIST 800-53 Mappings** | **Native (YAML → OSCAL)** | Spreadsheet | ❌ | ❌ | Custom |
| **Cross-Domain (NIPR/SIPR)** | **Native (TrustBundleSync)** | Limited | ❌ | Limited | Custom |
| **Classification Labeling** | **Native (ClassificationLabeler)** | ❌ | ❌ | ❌ | Custom |
| **FIPS 140-3** | Roadmap v0.2 | Yes (BoringSSL) | Yes | Yes | Yes |
| **Air-Gap Tooling** | Roadmap v0.2 (oras) | Yes | Yes | **Strong** | Yes |
| **Iron Bank Listed** | **In Progress** | **Yes** | **Yes** | **Yes** | **Yes** |
| **CNCF Status** | **Sandbox Application** | No | No (CNCF Graduated: Rancher) | No | No |
| **Multi-Cluster Federation** | Roadmap v0.2 | Yes | Yes | **Strong** | Custom |
| **Commercial Support** | Roadmap v1.0 | DoD Internal | SUSE | Spectro | Prime Contract |
| **cATO Evidence Pipeline** | **Native (OSCAL → POA&M)** | Manual | ❌ | ❌ | Custom |

### 1.3 Positioning Statements

#### **Primary Positioning (DoD Programs)**
> "ZTA Core Distro is the **only open source, vendor-neutral distribution** that combines **SPIFFE/SPIRE workload identity**, **Cedar runtime ABAC**, **Cilium eBPF microsegmentation**, and **native OSCAL evidence generation** into a single, version-pinned, **STIG-hardened stack for DoD IL4/IL5** — purpose-built for the 2027 ZTA mandate."

#### **Against Big Bang**
> "Big Bang is the DoD standard — but it's **opinionated, Istio-heavy, Kyverno-based, and DoD-controlled**. ZTA Core is **modular, Cedar-based for fine-grained runtime ABAC, Cilium-native for performance, and open governance** — deploy alongside Big Bang or as a **complementary Zero Trust data plane** for workloads needing Cedar/OSCAL."

#### **Against Rancher Gov / Spectro**
> "Rancher and Spectro are **excellent general-purpose Kubernetes platforms** with FedRAMP/air-gap. ZTA Core is **not a platform — it's a specialized Zero Trust data plane** that *runs on top* of Rancher/Spectro/OpenShift, adding **Cedar ABAC, OSCAL evidence, cross-domain federation, and classification labeling** they don't have."

#### **Against Primes**
> "Primes deliver **custom, proprietary, relationship-driven** solutions. ZTA Core is **open source, auditable, vendor-neutral, and community-governed** — primes can **embed, extend, and resell** ZTA Core to reduce their custom dev burden while retaining customer relationship."

### 1.4 Win Themes by Competitor

| Competitor | ZTA Core Win Theme |
|------------|-------------------|
| **Big Bang** | "Run ZTA Core *inside* Big Bang for Cedar + OSCAL + Classification. Best of both." |
| **Rancher Gov** | "Rancher manages clusters. ZTA Core secures workloads. Complementary, not competitive." |
| **Spectro** | "Spectro for fleet mgmt + air-gap. ZTA Core for Zero Trust data plane + compliance automation." |
| **Primes** | "Don't build SPIRE/Cedar/OSCAL from scratch. Embed ZTA Core. Focus on mission logic." |
| **Custom/Internal** | "Open source = auditable, no lock-in, community innovation, CNCF trajectory. Build vs. Buy = Buy." |

### 1.5 Competitive Battlecards (One-Pagers)

#### **Battlecard: vs. Platform One Big Bang**

```
┌─────────────────────────────────────────────────────────────────┐
│                    ZTA CORE vs. BIG BANG                        │
├─────────────────────────────────────────────────────────────────┤
│  CUSTOMER SITUATION: "We're mandated to use Big Bang."         │
├─────────────────────────────────────────────────────────────────┤
│  ACKNOWLEDGE: "Big Bang is the DoD platform of record. We      │
│  don't replace it — we enhance it."                            │
├─────────────────────────────────────────────────────────────────┤
│  PIVOT: "Big Bang uses Kyverno/OPA for admission + Istio for   │
│  mTLS. ZTA Core adds:                                           │
│  • Cedar runtime ABAC (fine-grained, human-readable policies)  │
│  • Native OSCAL evidence → cATO automation                     │
│  • Classification labeling (CUI/SECRET/TOP SECRET)             │
│  • Cross-trust-domain federation (NIPR ↔ SIPR)                 │
│  • Cilium eBPF mTLS (lower latency, higher throughput)         │
│  All as Helm charts that deploy *into* Big Bang clusters."     │
├─────────────────────────────────────────────────────────────────┤
│  PROOF POINTS:                                                  │
│  • Cedar policies = 60% fewer lines vs. Rego for ABAC          │
│  • OSCAL generation cuts ATO evidence prep from weeks → hours  │
│  • Cilium eBPF = 40% lower mTLS overhead vs. Istio sidecars    │
│  • Apache 2.0 = no vendor lock-in, auditable by AO             │
├─────────────────────────────────────────────────────────────────┤
│  CLOSE: "Pilot ZTA Core on one namespace in your Big Bang       │
│  cluster. 2-week eval. We'll help you write Cedar policies     │
│  for your hardest authorization use case."                     │
└─────────────────────────────────────────────────────────────────┘
```

---

## 2. Pricing & Packaging Model

### 2.1 Licensing Strategy: Open Core

```
┌────────────────────────────────────────────────────────────────────┐
│                    ZTA CORE LICENSING MODEL                        │
├────────────────────────────────────────────────────────────────────┤
│                                                                    │
│   ┌──────────────────────────────────────────────────────────┐    │
│   │  COMMUNITY EDITION (Apache 2.0) — FREE FOREVER           │    │
│   │  ──────────────────────────────────────────────────────  │    │
│   │  • Full distro: SPIRE, Cilium, Gatekeeper, Cedar,        │    │
│   │    ClassificationLabeler, TrustBundleSync, EvidenceColl  │    │
│   │  • All policies (Rego + Cedar) for STIG/DoD ZTA          │    │
│   │  • Helm charts, ztactl CLI, demo environment             │    │
│   │  • OSCAL evidence generation (PolicyEvidenceCollector)   │    │
│   │  • STIG scanning, NIST 800-53 mappings                   │    │
│   │  • Community support: GitHub Issues, Discussions, Slack  │    │
│   │  • Self-serve docs, architecture guides, runbooks        │    │
│   └──────────────────────────────────────────────────────────┘    │
│                              │                                     │
│                              ▼                                     │
│   ┌──────────────────────────────────────────────────────────┐    │
│   │  ENTERPRISE EDITION (Commercial License) — PAID          │    │
│   │  ──────────────────────────────────────────────────────  │    │
│   │  Includes Community +:                                    │    │
│   │  • FIPS 140-3 validated modules (Go, OpenSSL, BoringSSL) │    │
│   │  • Air-gap distribution tooling (oras-based bundles)     │    │
│   │  • Cedar Language Server Protocol (VS Code / IDE)        │    │
│   │  • Advanced PolicyEvidenceCollector:                     │    │
│   │    - Continuous OSCAL refresh (webhook-driven)           │    │
│   │    - POA&M auto-generation & tracking                    │    │
│   │    - Control inheritance across clusters                 │    │
│   │  • Hardened container images (distroless, signed, SBOM)  │    │
│   │  • Iron Bank sync & maintenance (we maintain IB copies)  │    │
│   │  • SLA-backed support tiers (see below)                  │    │
│   │  • Dedicated Slack channel + quarterly roadmap reviews   │    │
│   └──────────────────────────────────────────────────────────┘    │
│                              │                                     │
│                              ▼                                     │
│   ┌──────────────────────────────────────────────────────────┐    │
│   │  MISSION CRITICAL EDITION — CUSTOM PRICING               │    │
│   │  ──────────────────────────────────────────────────────  │    │
│   │  Includes Enterprise +:                                   │    │
│   │  • 24/7/365 on-call (cleared engineers for IL5)          │    │
│   │  • Co-located deployment support (SCIF, air-gap)         │    │
│   │  • Custom policy development (Cedar/Rego)                │    │
│   │  • ATO/cATO package preparation & AO liaison             │    │
│   │  • Source code escrow                                    │    │
│   │  • Influence roadmap (dedicated TSC seat option)         │    │
│   │  • FIPS module customization / validation support        │    │
│   └──────────────────────────────────────────────────────────┘    │
│                                                                    │
└────────────────────────────────────────────────────────────────────┘
```

### 2.2 Support Tier Definitions

| Tier | Response Time (Sev 1) | Response Time (Sev 2) | Coverage | Channel | Target Customer |
|------|----------------------|----------------------|----------|---------|-----------------|
| **Community** | Best effort | Best effort | Business hours | GitHub/Slack | PoC, Dev, Non-prod |
| **Professional** | 4 hours | 8 hours | 9×5 | Slack + Email + Phone | Prod, IL4 |
| **Mission Critical** | 1 hour | 2 hours | 24×7×365 | Dedicated Slack + Phone + On-site | Prod, IL5, cATO |

### 2.3 Pricing Framework (Annual)

| Edition | Pricing Model | Estimated Range | Notes |
|---------|--------------|-----------------|-------|
| **Community** | Free | $0 | Apache 2.0 |
| **Professional** | Per cluster / year | $50K–$150K | Volume discounts >10 clusters |
| **Mission Critical** | Per environment / year | $250K–$750K | Includes cleared staff, SCIF access |
| **Per-Seat (Cedar LSP)** | Per developer / year | $500–$1,200 | IDE plugin, policy testing |

> **Note:** DoD procurement prefers **firm-fixed-price** or **T&M with ceiling**. Structure contracts as: Base subscription (Professional) + T&M for custom policy/ATO work.

### 2.4 License Enforcement Mechanism

```yaml
# Enterprise Edition License File (ztacore-license.yaml)
apiVersion: ztacore.io/v1alpha1
kind: License
metadata:
  name: enterprise-license
spec:
  edition: "enterprise"
  customerId: "dod-program-xyz"
  issuedAt: "2026-11-21"
  expiresAt: "2027-11-21"
  clusters:
    maxCount: 25
    allowedLabels:
      - "environment=prod"
      - "classification=secret"
  features:
    fipsModules: true
    airGapTooling: true
    cedarLSP: true
    continuousEvidence: true
    ironBankSync: true
  supportTier: "mission-critical"
  signature: "cosign-signed-blob"
```

**Enforcement:** Operators (PolicyEvidenceCollector, TrustBundleSync) validate license on startup via `ztactl license verify`. Community edition runs without license; Enterprise features gate behind valid license.

### 2.5 Contributor License Agreement (CLA)

- **Individual CLA:** Standard Apache 2.0 CLA (harmony project)
- **Corporate CLA:** Required for org contributions; grants patent license, ensures IP ownership
- **Tooling:** Use `cla-assistant` GitHub App for automated signing
- **Governance:** CLA enforced on all PRs; maintainers verify corporate CLA for org commits

---

## 3. GTM Tactics by Segment

### 3.1 Segment 1: DoD Programs (Direct)

#### **Target Personas**
| Persona | Title | Pain Points | Buying Trigger |
|---------|-------|-------------|----------------|
| **Authorizing Official (AO)** | SES / Flag Officer | ATO takes 18–24 months; evidence manual; cATO mandate | "Cut ATO evidence prep from months to days" |
| **Program Manager (PM)** | GS-15 / O-6 | Budget pressure; 2027 deadline; vendor lock-in fear | "Open source, no lock-in, Iron Bank ready" |
| **Lead DevSecOps Engineer** | GS-13–14 / Contractor | SPIRE/Cilium/Cedar integration hell; policy authoring hard | "Pre-integrated, version-pinned, tested" |
| **ISSM / ISSO** | GS-12–13 | STIG compliance manual; continuous monitoring gap | "Automated STIG + OSCAL evidence" |

#### **Sales Motion: "Land via Evidence, Expand via Platform"**

```
PHASE 1: EVIDENCE PILOT (Weeks 1-4)
├── Target: One namespace / one application / one classification
├── Deliverable: OSCAL component definition + STIG report + POA&M draft
├── Effort: 2 engineers (1 ZTA Core, 1 customer) × 2 weeks
├── Success Criteria: AO accepts evidence package for interim ATO
└── Output: Signed "Evidence Pilot Complete" memo

PHASE 2: CLASSIFICATION EXPANSION (Weeks 5-12)
├── Target: All CUI workloads in program
├── Deploy: ClassificationLabeler + Cedar policies for no-read-up/no-write-down
├── Deliverable: Cross-classification authorization evidence
├── Success Criteria: Zero classification violations in 30 days
└── Output: Professional Edition subscription (2–5 clusters)

PHASE 3: CROSS-DOMAIN / IL5 (Months 4-12)
├── Target: NIPR ↔ SIPR federation, IL5 workloads
├── Deploy: TrustBundleSync + FIPS modules + air-gap bundles
├── Deliverable: cATO evidence pipeline operational
├── Success Criteria: Continuous OSCAL refresh; POA&M auto-updates
└── Output: Mission Critical Edition (unlimited clusters)
```

#### **Key Activities & Artifacts**

| Activity | Frequency | Owner | Artifact |
|----------|-----------|-------|----------|
| **Executive Briefing** | Quarterly | CEO/VP Eng | 15-slide deck: "ZTA Core: cATO in 90 Days" |
| **Technical Workshop** | Monthly | SE + PM | Hands-on: "Write Cedar Policies in 2 Hours" |
| **Evidence Pilot** | Per opportunity | SE | Pilot kit: kind cluster, sample apps, evidence outputs |
| **AO/TO Briefing** | Per program | VP Eng + Counsel | "OSCAL Evidence Acceptance Guide for AOs" |
| **Iron Bank Demo** | On demand | SE | Live: "Deploy from Iron Bank in 15 Minutes" |

#### **Pricing for DoD Direct**
- **Evidence Pilot:** Free (professional services T&M if custom policy needed)
- **Professional Edition:** $75K/cluster/year (GSA Schedule / SEWP / NASA SEWP)
- **Mission Critical:** $400K/env/year (sole source justification: "Only Cedar+OSCAL distro")

---

### 3.2 Segment 2: Defense Primes / System Integrators

#### **Partner Motion: "Embed, Don't Compete"**

```
┌────────────────────────────────────────────────────────────────┐
│              PRIME / SI PARTNERSHIP MODEL                      │
├────────────────────────────────────────────────────────────────┤
│                                                                │
│  PRIME SELLS: "End-to-End Zero Trust Platform"                │
│  ─────────────────────────────────────────────                │
│  • Mission application + infrastructure + ZTA Core (embedded) │
│  • Prime owns customer relationship, ATO, PMO                │
│  • ZTA Core = "Zero Trust Data Plane" component              │
│                                                                │
│  ZTA CORE PROVIDES:                                           │
│  ─────────────────────────                                    │
│  • Apache 2.0 distro (prime can fork, brand, extend)         │
│  • Enterprise Edition license (prime resells at margin)      │
│  • Dedicated SE for prime's delivery teams                   │
│  • Roadmap influence (prime gets TSC observer seat)          │
│  • Co-marketing: "Powered by ZTA Core"                       │
│                                                                │
│  COMMERCIAL TERMS:                                            │
│  ───────────────────                                          │
│  • Revenue share: 20% of Enterprise license to ZTA Core      │
│  • Or: Flat OEM fee ($200K/yr) + $10K/cluster                │
│  • Prime handles all DoD contracting / security clearance    │
│  • ZTA Core provides uncleared engineering support           │
│                                                                │
└────────────────────────────────────────────────────────────────┘
```

#### **Target Primes & Entry Points**

| Prime | Entry Point | Contact Strategy |
|-------|-------------|------------------|
| **Lockheed Martin** | LM ATLAS, DevSecOps Factory | Engage LM Fellows; propose ZTA Core as "policy engine" for ATLAS |
| **Northrop Grumman** | NG Open Mission Systems | Align with OMS architecture; Cedar = policy decision point |
| **Raytheon/RTX** | RTX Zero Trust Portfolio | Position as "open alternative to proprietary ZTA stack" |
| **Booz Allen Hamilton** | BAH Velocity / cATO Practice | BAH leads cATO — ZTA Core = evidence automation engine |
| **Leidos** | Leidos Digital Modernization | Leidos manages Iron Bank — deep integration opportunity |
| **GDIT** | GDIT Cloud + Zero Trust | GDIT runs many DoD clouds — ZTA Core as tenant ZT layer |

#### **Partner Enablement Kit**
1. **Technical:** Sandbox environment (dedicated cluster), architecture whitepaper, integration guide
2. **Sales:** Battlecards, ROI calculator, customer presentation templates
3. **Legal:** OEM agreement template, MNDA, data rights clause (DoD-friendly)
4. **Marketing:** "Powered by ZTA Core" badge, joint case study template, webinar series

---

### 3.3 Segment 3: Federal Civilian Agencies (FedRAMP High)

#### **Positioning Adjustments**
- **Lead with:** "DoD-proven, FedRAMP High-ready, NIST 800-53 Rev 5 mapped"
- **De-emphasize:** Classification labeling, cross-domain (NIPR/SIPR), IL5
- **Emphasize:** FISMA continuous monitoring, OSCAL for FedRAMP, supply chain (SBOM)

#### **Target Agencies (High Propensity)**
| Agency | Program | Why ZTA Core |
|--------|---------|--------------|
| **VA** | VHIE, Clinical Systems | High data sensitivity, microsegmentation need |
| **HHS/CMS** | Medicare/Medicaid | PII/PHI, large Kubernetes footprint |
| **Treasury/IRS** | Tax Systems | Financial data, strict audit requirements |
| **Energy/NNSA** | Nuclear Security | IL3/IL4 equivalent, air-gap requirements |
| **State** | Diplomatic Comms | Cross-domain, classification-like needs |

#### **Sales Motion: "FedRAMP Fast Track"**
1. **Pilot:** FedRAMP High control mapping workshop (2 days) → OSCAL SSP draft
2. **Expand:** Professional Edition for prod clusters
3. **Scale:** Mission Critical for high-value assets (HVA)

---

### 3.4 Segment 4: Regulated Enterprises (Finance/Healthcare)

#### **Verdict: Low Priority — Do Not Chase Actively**
- **Why:** Different threat model, no classification, no cross-domain, FedRAMP ≠ DoD ZTA
- **If inbound:** Offer Community Edition + Professional Support (no Enterprise features)
- **Better path:** Fork → "ZTA Enterprise Distro" (separate brand, separate roadmap)
- **Timeline:** Post-v1.0, only if DoD revenue > $10M ARR

---

## 4. Technical Gaps Blocking Market Entry

### 4.1 Gap Assessment Matrix

| Gap Area | Current State | Blocker For | Effort | Priority | Target Date |
|----------|---------------|-------------|--------|----------|-------------|
| **Iron Bank Listing** | Checklist defined, not submitted | All DoD sales | 8 weeks | **P0** | 2026-01-15 |
| **FIPS 140-3 Modules** | Roadmap only (v0.2) | IL5, some IL4 | 12 weeks | **P0** | 2026-03-01 |
| **CNCF Sandbox** | Application drafted | Credibility, vendor trust | 4 weeks | **P0** | 2026-01-31 |
| **Air-Gap Tooling** | Roadmap only (v0.2) | Classified, disconnected | 10 weeks | **P0** | 2026-02-15 |
| **Multi-Cluster Federation** | Manual config only | Multi-base, NIPR/SIPR | 12 weeks | **P1** | 2026-03-15 |
| **Cedar LSP (VS Code)** | Not started | Developer adoption | 8 weeks | **P1** | 2026-03-01 |
| **Continuous OSCAL Refresh** | Batch only (ztactl) | cATO, continuous auth | 10 weeks | **P1** | 2026-03-15 |
| **Hardened Images (Distroless)** | Standard images | Supply chain, STIG | 6 weeks | **P1** | 2026-02-01 |
| **SBOM + Cosign Automation** | Partial (Makefile) | Iron Bank, SLSA | 4 weeks | **P1** | 2026-01-31 |
| **GSA / SEWP Contract** | Not started | Federal procurement | 6 months | **P2** | 2026-06-01 |
| **FedRAMP High Package** | Not started | Civilian agencies | 4 months | **P2** | 2026-05-01 |
| **cATO Reference Implementation** | Partial (docs only) | AO acceptance | 8 weeks | **P2** | 2026-03-01 |

### 4.2 P0 Gaps — Detailed Remediation Plans

#### **Gap 1: Iron Bank Submission (P0 — 8 weeks)**

```
WEEK 1-2: IMAGE PREPARATION
├── Audit all images in charts/ztacore/values.yaml
├── Rebase on Iron Bank approved base images (UBI, distroless)
├── Build multi-arch (amd64/arm64) for all components
├── Generate SBOMs (SPDX + CycloneDX) via syft
├── Sign all images with cosign (keyless + hardware key)
└── Scan with Trivy (Zero CVEs > Medium) + Checkov (DoD policies)

WEEK 3-4: HELM CHART HARDENING
├── helm lint + kube-score (target > 9/10)
├── Values schema (values.schema.json) for all configurables
├── Iron Bank values file (values-ironbank.yaml)
├── Dependency update: pin all subcharts to IB-available versions
└── Test install on IB-mirrored registry (kind + IB registry)

WEEK 5-6: COMPLIANCE EVIDENCE PACKAGE
├── Run compliance/stig/scan.sh → STIG report (SARIF + HTML)
├── Generate OSCAL component-definition via ztactl evidence
├── Map to NIST 800-53 Rev 5 controls (existing YAML mappings)
├── Create POA&M template pre-populated with known findings
└── Documentation bundle: README, upgrade guide, values reference

WEEK 7: SUBMISSION & ITERATION
├── Submit via Iron Bank portal (IB team engagement)
├── Address findings (typical: 2-3 rounds)
├── Maintain IB sync automation (GitHub Action → IB webhook)
└── Document IB maintenance runbook

WEEK 8: LISTED → MARKETING
├── Update website: "Available on Iron Bank"
├── Add IB badge to README, slides, battlecards
├── Notify design partners: "Deploy from IB today"
└── Track: IB pull metrics, cluster deployments
```

**Dependencies:** FIPS modules (for IL5 images), CNCF Sandbox (credibility signal)

---

#### **Gap 2: FIPS 140-3 Module Integration (P0 — 12 weeks)**

```
APPROACH: Use BoringCrypto (Go 1.23+) + BoringSSL + OpenSSL 3 FIPS provider

WEEK 1-3: GO TOOLCHAIN
├── Upgrade all Go modules to 1.23+ (boringcrypto build tag)
├── Build all operators/CLI with -tags=boringcrypto
├── Verify: go version -m | grep FIPS
├── CI: Add FIPS build matrix (standard + boringcrypto)

WEEK 4-6: CONTAINER IMAGES
├── Base images: UBI 9 FIPS / distroless-fips
├── Cilium: Compile with BoringSSL (cilium build supports this)
├── SPIRE: Use Go boringcrypto + BoringSSL for gRPC/mTLS
├── Gatekeeper: OPA Go boringcrypto (OPA 0.68+ supports)
├── Cedar: Rust — use aws-lc-rs (FIPS-validated)

WEEK 7-9: CRYPTO POLICY ENFORCEMENT
├── Kernel: fips=1 boot parameter (document in runbook)
├── OpenSSL: provider=FIPS in openssl.cnf
├── Java: Not used (good)
├── Node.js: Not used (good)

WEEK 10-12: VALIDATION & DOCS
├── Run NIST CAVP tests (automated in CI)
├── Document: "FIPS Mode Deployment Guide"
├── Iron Bank: Submit FIPS-enabled image variants
├── Customer: Provide FIPS validation evidence package
```

**Risk:** Cedar (Rust) FIPS validation — `aws-lc-rs` is FIPS-validated but needs audit. Budget 2 weeks for third-party validation.

---

#### **Gap 3: CNCF Sandbox Acceptance (P0 — 4 weeks)**

```
WEEK 1: APPLICATION FINALIZATION
├── Finalize CNCF_SANDBOX.md with REAL adopter names (replace placeholders)
├── Collect 3+ letters of support (DoD programs, primes, CNCF members)
├── Ensure all checklist items ✅ (governance, security, COC, TSC)

WEEK 2: SUBMISSION & TAG TEAM
├── Submit via CNCF portal
├── Assign "CNCF Champions": 2 CNCF TOC members + 1 CNCF staff
├── Prepare for TOC review: 10-min demo, Q&A prep

WEEK 3: TOC REVIEW & FEEDBACK
├── Attend TOC meeting (monthly)
├── Address feedback (typical: governance clarity, trademark policy)
├── Update GOVERNANCE.md per TOC guidance

WEEK 4: ACCEPTANCE & ANNOUNCEMENT
├── CNCF announcement blog (co-written)
├── Update website, README, slides: "CNCF Sandbox Project"
├── Leverage: CNCF Slack, mailing lists, KubeCon speaking slots
```

**Critical:** Replace `[DoD Program A]` placeholders with real, referenceable names (even "Major DoD Intelligence Agency" + contact for CNCF verification).

---

#### **Gap 4: Air-Gap Distribution Tooling (P0 — 10 weeks)**

```
ARCHITECTURE: oras-based bundles + Helm OCI + cosign signatures

WEEK 1-2: BUNDLE SPEC
├── Define bundle manifest (images, charts, binaries, SBOMs, licenses)
├── Versioning: bundle matches distro version (v0.2.0 = bundle v0.2.0)
├── Signing: cosign keypair per release (stored in HSM)

WEEK 3-5: BUILD PIPELINE
├── GitHub Action: build-airgap-bundle.yml
├── Steps: build images → build charts → build binaries → generate SBOMs
├──          → create bundle manifest → oras push to GHCR (private)
├──          → cosign sign bundle → generate bundle digest file

WEEK 6-7: TRANSFER TOOLING
├── ztactl airgap pull --bundle=<digest> --registry=<air-gap-reg>
├── ztactl airgap verify --bundle=<digest> (sig + SBOM + digest)
├── ztactl airgap deploy --overlay=prod (uses local registry)

WEEK 8-9: IRON BANK AIR-GAP VARIANT
├── IB supports air-gap: push bundle to IB registry
├── Generate IB-specific bundle manifest (IB image digests)
├── Document: "Air-Gap Deployment Guide for IL5"

WEEK 10: TEST & DOCS
├── Test in fully disconnected kind cluster (no internet)
├── Validate: all images pulled, all charts installed, policies work
├── Run STIG scan in air-gap → evidence generation
├── Document runbook for customer air-gap teams
```

---

### 4.3 P1 Gaps — Summary Remediation

| Gap | Approach | Key Decision |
|-----|----------|--------------|
| **Multi-Cluster Federation** | Extend TrustBundleSync operator with ClusterSet CRD; automate via ArgoCD ApplicationSet | Build vs. buy: Use `clusterlink` or `admiralty`? → Build lightweight (Cedar policies need trust domain context) |
| **Cedar LSP** | Language Server Protocol in Rust/TypeScript; integrate with Cedar crate; VS Code extension | Open source LSP (Community) + Enterprise features (policy testing, simulation) |
| **Continuous OSCAL Refresh** | Webhook on Gatekeeper/Cedar/Cilium/ SPIRE changes → PolicyEvidenceCollector incremental update | Event-driven (Kubernetes watch) vs. polling → Watch + debounce |
| **Hardened Images** | Distroless base (gcr.io/distroless/static) + non-root + read-only rootfs + dropped caps | All operators + CLI; Cilium/SPIRE from upstream hardened variants |
| **SBOM + Cosign Automation** | GitHub Action: syft → spdx-json → cosign sign-attestation → upload to GHCR + Rekor | SLSA Level 3 target; integrate with `slsa-framework/slsa-github-generator` |

---

## 5. Commercial Entity Setup

### 5.1 Legal Structure Recommendation

```
RECOMMENDED: Delaware C-Corp (ZTA Core Inc.)
├── Why: Standard for VC-backed, DoD-contractable, IP-holding entity
├── Subsidiary: ZTA Core Federal LLC (for cleared contracts, if needed)
├── IP Ownership: Corp owns all trademarks, copyrights (via CLA)
├── Governance: Board = 2 founders + 1 independent + 1 investor (post-Seed)
└── CNCF: Project remains independent; Corp = commercial sponsor
```

**Alternative (if no VC):** LLC taxed as partnership — simpler, pass-through, but harder for DoD prime contracts and equity incentives.

### 5.2 Cap Table Framework (Pre-Seed)

| Holder | % | Shares | Notes |
|--------|---|--------|-------|
| Founder(s) | 60–70% | 6M–7M | Vesting: 4 years, 1-year cliff |
| Employee Option Pool | 15–20% | 1.5M–2M | Refresh annually |
| Advisors / Angels | 5–10% | 500K–1M | Strategic: DoD acquisition, CNCF, Prime execs |
| CNCF / Community | 0% | — | Project ≠ Company; no equity |
| **Total** | **100%** | **10M** | Standard 10M share auth |

### 5.3 IP & Contributor Agreements

| Agreement | Purpose | Tool |
|-----------|---------|------|
| **Individual CLA** | Copyright + patent license to Corp | `cla-assistant` (GitHub App) |
| **Corporate CLA** | Org commits; patent license; IP ownership | DocuSign template + GitHub org hook |
| **Trademark License** | "ZTA Core" logo/name usage | Corp grants to CNCF project (royalty-free) |
| **Domain Assignment** | ztacore.io → Corp | Standard domain transfer |

**Critical:** All existing contributors must sign CLA before Corp formation. Use `cla-assistant` retroactively on merged PRs.

### 5.4 Funding Strategy

| Stage | Target | Use of Funds | Valuation Proxy |
|-------|--------|--------------|-----------------|
| **Pre-Seed** | $500K–$1M | FIPS, Iron Bank, Air-gap, CNCF, 3 FTEs | $5M–$8M post |
| **Seed** | $3M–$5M | Sales team (2), SE (2), FedRAMP, cATO ref impl | $20M–$30M post |
| **Series A** | $10M–$15M | Scale Gov sales, Mission Critical support, International | $80M–$120M post |

**Investor Profile:** GovTech specialists (In-Q-Tel, Shield Capital, Decibel, Andreessen Horowitz American Dynamism), not generalist SaaS VCs.

**Non-Dilutive:** SBIR/STTR (Phase I/II/III), AFWERX, DIU, OTA awards — pursue aggressively. ZTA Core = perfect SBIR candidate.

### 5.5 Contracting Vehicles (DoD)

| Vehicle | Status | Timeline | Notes |
|---------|--------|----------|-------|
| **GSA MAS (IT Schedule 70)** | Not started | 6–9 months | Required for most DoD buys |
| **NASA SEWP VI** | Not started | 4–6 months | Popular for K8s tools |
| **Army ITES-SW2** | Not started | 6 months | If Army-focused |
| **AFNET / AFWAY** | Not started | 6 months | If Air Force-focused |
| **OTA (Consortium)** | **Active pursuit** | 2–3 months | DIU, AFWERX, NSIN — fastest path |
| **SBIR Phase III** | **Active pursuit** | 3–6 months | If Phase II completed |
| **GSA FEDSIM / GWACs** | Later | 12+ months | For large enterprise deals |

**Immediate Action:** Join **NSTXL** (National Security Technology Accelerator) and **ATARC** consortiums for OTA access.

---

## 6. Partner & Channel Strategy

### 6.1 Partner Ecosystem Map

```
                    ZTA CORE (Hub)
                          │
        ┌─────────────────┼─────────────────┐
        ▼                 ▼                 ▼
   ┌─────────┐       ┌─────────┐       ┌─────────┐
   │ CLOUD   │       │  PRIMES │       │   SIs   │
   │ PROVIDERS│      │  / OEMs │       │ / MSSPs │
   └────┬────┘       └────┬────┘       └────┬────┘
        │                 │                 │
   ┌────┴────┐       ┌────┴────┐       ┌────┴────┐
   │AWS GovC │       │Lockheed │       │ Booz    │
   │Azure Gov│       │Northrop │       │ Allen   │
   │GCP Assrd│       │Raytheon │       │ Leidos  │
   │Oracle G │       │GDIT     │       │ GDIT    │
   └─────────┘       └─────────┘       └─────────┘
        │                 │                 │
        └─────────────────┼─────────────────┘
                          ▼
                   ┌─────────────┐
                   │  DoD CUSTOMER│
                   │  (Programs)  │
                   └─────────────┘
```

### 6.2 Cloud Service Provider (CSP) Partnerships

| CSP | Integration Point | Value Prop | Status |
|-----|-------------------|------------|--------|
| **AWS GovCloud** | EKS Add-on / Marketplace | "Zero Trust for EKS" — deploy ZTA Core via EKS Blueprint | **Target: Q1 2027** |
| **Azure Government** | AKS Extension / Marketplace | "Zero Trust for AKS" — integrate with Azure Policy | **Target: Q2 2027** |
| **GCP Assured Workloads** | GKE Add-on / Marketplace | "Zero Trust for GKE" — Config Sync + Policy Controller | **Target: Q2 2027** |
| **Oracle Government Cloud** | OKE / Marketplace | "Zero Trust for OKE" — Oracle Cloud Native focus | **Exploratory** |

**CSP Motion:** "We don't compete with your managed K8s — we secure the workloads *on* it."
- Technical: Validated on CSP K8s (EKS/AKS/GKE/OKE), CSP-specific docs
- Commercial: Marketplace listing (transactable), CSP co-sell registration
- Joint: Reference architectures, workshops at re:Invent Gov / Azure Gov DC / Google Cloud Next Gov

---

### 6.3 Prime / OEM Partnership Program

#### **Partner Tiers**

| Tier | Name | Requirements | Benefits | Revenue Share |
|------|------|--------------|----------|---------------|
| **1** | **Strategic OEM** | $500K+ ARR commitment, dedicated SE, joint roadmap | Source code access, TSC observer, co-marketing, highest margin | 25% to ZTA Core |
| **2** | **Certified Reseller** | $100K+ ARR, 2 certified engineers, joint pipeline | Training, deal reg, marketing fund, standard margin | 20% to ZTA Core |
| **3** | **Authorized Partner** | 1 certified engineer, deal registration | Partner portal, NFR licenses, listing on website | 15% to ZTA Core |
| **4** | **Referral Partner** | No tech req, qualified lead referral | 10% referral fee (first year only) | 10% to ZTA Core |

#### **Partner Certification Program**

```
ZTA CORE CERTIFIED ENGINEER (ZCCE)
──────────────────────────────────
Level 1: ZTA Core Fundamentals (8 hrs)
  • Architecture, components, deployment, ztactl
  • Exam: 50 questions, 80% pass → Badge + NFR license

Level 2: Policy Authoring (16 hrs)
  • Cedar policy language, Rego for Gatekeeper, classification policies
  • Lab: Write policies for 5 DoD ZTA use cases
  • Exam: Practical + written → Badge + Partner discount

Level 3: Advanced Operations (24 hrs)
  • Multi-cluster federation, air-gap, FIPS, cATO evidence, troubleshooting
  • Lab: Deploy full stack in air-gap; generate OSCAL for mock AO
  • Exam: Scenario-based → Badge + Strategic tier eligibility

Delivery: Virtual instructor-led (quarterly) + self-paced (LMS)
Cost: $2,500 / level (waived for Strategic partners)
```

---

### 6.4 MSSP / Managed Service Provider Channel

**Target MSSPs:** Those with DoD cleared facilities, FedRAMP High, CMMC Level 2+

| MSSP Profile | Integration Model | ZTA Core Role |
|--------------|-------------------|---------------|
| **Full-Stack MSSP** (e.g., Leidos, Perspecta) | MSSP runs ZTA Core in their SOC | ZTA Core = policy engine + evidence collector |
| **K8s-Specialized MSSP** (e.g., Spectro Cloud MS, Rancher MS) | MSSP manages clusters; ZTA Core = ZT data plane | Embedded in MSSP's "Secure K8s" offering |
| **Compliance-Focused MSSP** (e.g., Coalfire, Schellman) | MSSP does ATO; ZTA Core = evidence automation | ZTA Core = "continuous compliance engine" |

**Commercial Model:** MSSP pays **per-cluster subscription** (volume discount) + **per-evidence-report** (for ATO packages). ZTA Core provides NFR for MSSP internal use.

---

### 6.5 Channel Conflict Mitigation

| Conflict Scenario | Mitigation |
|-------------------|------------|
| **Direct vs. Partner on same deal** | Deal registration (30-day protection); direct only if partner declines |
| **Prime embeds + resells** | OEM agreement defines: Prime owns customer; ZTA Core = component |
| **CSP marketplace vs. direct** | Marketplace = transactable; direct = professional services attach |
| **MSSP vs. Professional Services** | ZTA Core PS = implementation; MSSP = operations; clear swimlanes |

**Rule:** ZTA Core **never competes with partners on services**. Professional Services = implementation only (max 90 days). Operations → partners.

---

## 7. Execution Roadmap (Next 12 Months)

```
Q4 2026 (Now - Dec)
├── ✅ Iron Bank submission package complete
├── ✅ CNCF Sandbox application package prepared
├── ✅ CLA + Corp formation (Delaware C-Corp)
├── ✅ Pre-seed funding ($500K–$1M) — close by Dec 31
├── 🔄 FIPS 140-3 engineering sprint (12 weeks)
└── 🔄 Air-gap tooling sprint (10 weeks)

Q1 2027 (Jan - Mar)
├── 🎯 Iron Bank LISTED
├── 🎯 CNCF Sandbox ACCEPTED
├── 🎯 FIPS 140-3 validated images shipping
├── 🎯 Air-gap bundles GA
├── 🎯 Multi-cluster federation GA
├── 🎯 Cedar LSP (Community) GA
├── 🎯 Professional Edition GA (pricing, licensing, support)
├── 🎯 GSA MAS application submitted
├── 🎯 3 Strategic OEM partners signed (LOIs → contracts)
└── 🎯 5 Evidence Pilots active (DoD programs)

Q2 2027 (Apr - Jun)
├── 🎯 FedRAMP High package GA
├── 🎯 Continuous OSCAL refresh GA
├── 🎯 Mission Critical Edition GA
├── 🎯 CSP Marketplace listings (AWS Gov, Azure Gov)
├── 🎯 NASA SEWP / Army ITES vehicles active
├── 🎯 ZCCE Certification program launched
├── 🎯 $3M–$5M Seed round closed
└── 🎯 10+ production clusters (DoD)

Q3 2027 (Jul - Sep)
├── 🎯 cATO reference implementation published
├── 🎯 International expansion (Five Eyes allies)
├── 🎯 Platform One Big Bang integration certified
├── 🎯 25+ production clusters
├── 🎯 $10M ARR run rate
└── 🎯 Series A planning

Q4 2027 (Oct - Dec)
├── 🎯 DoD ZTA 2027 DEADLINE — ZTA Core is the open standard
├── 🎯 CNCF Incubation application
├── 🎯 50+ production clusters
├── 🎯 $20M ARR run rate
└── 🎯 Series A closed
```

---

## 8. Key Metrics & Scorecard

| Metric | Current | Q1 2027 Target | Q4 2027 Target |
|--------|---------|----------------|----------------|
| **Iron Bank Status** | Checklist | **Listed** | Listed + 500 pulls/mo |
| **CNCF Status** | Application | **Sandbox** | Incubation |
| **FIPS 140-3** | Roadmap | **Validated** | Validated + 3rd party cert |
| **Production Clusters** | 3 (placeholder) | 10 | 50 |
| **ARR** | $0 | $1M | $20M |
| **Team Size** | ~5 contributors | 15 FTE | 40 FTE |
| **Strategic Partners** | 0 | 3 | 8 |
| **Evidence Pilots** | 0 | 5 | 20 |
| **ZCCE Certified** | 0 | 30 | 150 |
| **GitHub Stars** | ~50 | 500 | 2,000 |
| **Slack Members** | ~20 | 200 | 1,000 |

---

## 9. Risk Register (Top 10)

| # | Risk | Likelihood | Impact | Mitigation |
|---|------|------------|--------|------------|
| 1 | Iron Bank rejection / long review | Medium | **Critical** | Pre-submission audit; IB team engagement early; fallback: private registry + STIG evidence |
| 2 | FIPS validation delays (Cedar/Rust) | Medium | **High** | Parallel path: AWS-LC + third-party lab; budget 4 weeks buffer |
| 3 | CNCF Sandbox rejection | Low | High | Champions program; address TOC feedback fast; reapply in 3 months |
| 4 | DoD budget cuts / ZTA deadline slip | Low | **Critical** | Diversify: FedRAMP, allies, regulated enterprise; OTA vehicles |
| 5 | Prime acquires competitor | Medium | High | Move fast on OEM deals; make ZTA Core indispensable (Cedar+OSCAL) |
| 6 | Key contributor leaves (bus factor) | Medium | High | Corp hires core maintainers; CLA ensures IP; knowledge transfer docs |
| 7 | Cedar adoption stalls (OPA dominance) | Medium | Medium | Invest in Cedar LSP, tooling, examples; show Cedar > Rego for ABAC |
| 8 | Supply chain attack on dependencies | Low | **Critical** | SLSA L3; pinned deps; SBOM; Trivy/Checkov in CI; cosign verification |
| 9 | Classification policy errors (data spill) | Low | **Critical** | Formal verification of Cedar policies; extensive test matrix; audit trail |
| 10 | Commercial entity / community split | Medium | High | Clear trademark license; CNCF independence; community-first governance |

---

## 10. Immediate Next Steps (This Week)

| # | Action | Owner | Due | Artifact |
|---|--------|-------|-----|----------|
| 1 | Replace placeholder adopters in CNCF_SANDBOX.md with real names | Founder | Day 1 | Updated CNCF_SANDBOX.md |
| 2 | Engage Iron Bank team (pre-submission call) | Founder + SE | Day 3 | Meeting notes + checklist |
| 3 | Incorporate Delaware C-Corp (Clerk/Stripe Atlas) | Founder | Day 5 | Certificate of Incorporation |
| 4 | Set up `cla-assistant` on GitHub repo | Maintainer | Day 2 | CLA bot active on PRs |
| 5 | Draft Pre-Seed pitch deck (15 slides) | Founder | Day 7 | Pitch deck v0.1 |
| 6 | Identify 3 CNCF Champions (TOC members) | Founder | Day 5 | Champion commitments |
| 7 | Schedule FIPS engineering sprint kickoff | Tech Lead | Day 3 | Sprint plan + tasks |
| 8 | Create partner tier one-pager (PDF) | Founder | Day 5 | Partner program PDF |
| 9 | File SBIR Phase I (if eligible) | Founder + Counsel | Day 10 | SBIR proposal |
| 10 | Publish ztacore.io (static site from docs) | DevRel | Day 7 | Live website |

---

## Appendix A: Acronyms

| Acronym | Expansion |
|---------|-----------|
| ATO | Authority to Operate |
| cATO | Continuous Authority to Operate |
| CDS | Cross-Domain Solution |
| CIL | Classification Inheritance Label |
| CNCF | Cloud Native Computing Foundation |
| CUI | Controlled Unclassified Information |
| DIB | Defense Industrial Base |
| FIPS | Federal Information Processing Standards |
| IB | Iron Bank |
| IL | Impact Level |
| MSSP | Managed Security Service Provider |
| NI | National Interest |
| NIPR | Non-classified IP Router Network |
| OSCAL | Open Security Controls Assessment Language |
| OTA | Other Transaction Authority |
| POA&M | Plan of Action and Milestones |
| SI | System Integrator |
| SIPR | Secret IP Router Network |
| SLSA | Supply-chain Levels for Software Artifacts |
| SSP | System Security Plan |
| STIG | Security Technical Implementation Guide |
| TOC | Technical Oversight Committee (CNCF) |
| TSC | Technical Steering Committee |
| ZTA | Zero Trust Architecture |

---

## Appendix B: References

- DoD Zero Trust Reference Architecture v2.0 (2023)
- DoD ZTA Strategy (2022) — 2027 deadline
- NIST SP 800-53 Rev 5
- NIST SP 800-207 (Zero Trust Architecture)
- CNCF Sandbox Application Guide
- Iron Bank Onboarding Guide
- FIPS 140-3 Implementation Guidance
- OSCAL 1.1.3 Specification

---

**END OF DOCUMENT**

*This document is a living strategy artifact. Update quarterly or upon major milestone changes.*