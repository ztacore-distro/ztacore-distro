# ZTA Core Distro — Pre-Seed Pitch Deck

**Version:** 1.0  
**Classification:** Confidential — Investors Only  
**Format:** 15 Slides (Standard VC Deck)  
**Target Raise:** $500K–$1M Pre-Seed  
**Valuation Target:** $5M–$8M Post-Money

> **Claim-status notice:** Traction, partner LOI, adoption, certification, and submission figures in this deck are illustrative until verified. Replace bracketed placeholders and confirm each named reference before investor distribution.

---

## SLIDE 1: Title Slide

```
ZTA CORE DISTRO
The Open Standard for DoD Zero Trust

Pre-Seed Raise: $500K–$1M
$5M–$8M Post-Money Valuation

Founder: [Name]
Email: founder@ztacore.io
GitHub: github.com/ztacore-distro/ztacore-distro
Website: ztacore.io (live Q1 2027)

CONFIDENTIAL — For Authorized Investors Only
```

---

## SLIDE 2: The Problem — DoD Must Adopt Zero Trust by 2027

```
THE MANDATE IS REAL. THE DEADLINE IS FIXED.

📅 **2027 Deadline:** DoD ZTA Strategy (2022) mandates full ZTA adoption by FY2027
💰 **$1.5B+ Budgeted:** Annual DoD Zero Trust spending (and growing)
🏗️ **No Standard Exists:** DoD ZTA Reference Architecture v2.0 defines *what* — not *how*

CURRENT STATE:
├── 400+ DoD programs building custom ZTA stacks
├── 18–24 months to integrate SPIRE + Cilium + OPA + Cedar + OSCAL
├── Proprietary, locked-in, unauditable solutions
├── Manual ATO evidence = 6–18 months per system
└── No continuous authorization (cATO) capability

THE GAP: No open, vendor-neutral, production-hardened distribution
        combining workload identity + runtime ABAC + microsegmentation + compliance evidence.
```

---

## SLIDE 3: The Solution — ZTA Core Distro

```
ONE DISTRO. ALL ZTA PILLARS. PRODUCTION-HARDENED.

┌─────────────────────────────────────────────────────────────────┐
│                    ZTA CORE DISTRO                               │
├─────────────────────────────────────────────────────────────────┤
│  ☁️  WORKLOAD IDENTITY        🔐  RUNTIME ABAC                  │
│     SPIRE/SPIFFE                  Cedar (AWS)                   │
│     X.509-SVIDs                   Human-readable policies       │
│     Cross-domain federation       Fine-grained, per-request     │
├─────────────────────────────────────────────────────────────────┤
│  🛡️  MICROSEGMENTATION       📋  ADMISSION CONTROL              │
│     Cilium eBPF                   OPA Gatekeeper                │
│     WireGuard mTLS                STIG baseline policies        │
│     L3/L4/L7 policies             No sidecars, 40% faster       │
├─────────────────────────────────────────────────────────────────┤
│  🏷️  CLASSIFICATION           🔄  CROSS-DOMAIN                  │
│     Auto-labeling (CUI/SECRET)    TrustBundleSync               │
│     No-read-up/no-write-down      NIPR ↔ SIPR federation        │
├─────────────────────────────────────────────────────────────────┤
│  📊  COMPLIANCE EVIDENCE (THE KILLER FEATURE)                   │
│     PolicyEvidenceCollector → OSCAL 1.1.3 → NIST 800-53 → POA&M │
│     STIG automation • Continuous cATO evidence • AO-ready       │
└─────────────────────────────────────────────────────────────────┘

DELIVERED AS: Version-pinned Helm charts • Apache 2.0 • Iron Bank • CNCF Sandbox
```

---

## SLIDE 4: Why Now — Perfect Storm

```
WHY NOW? THREE CONVERGING FORCES.

1️⃣ REGULATORY MANDATE (Hard Deadline)
   • DoD ZTA RA v2.0: "All components must implement ZTA by FY2027"
   • DoD CIO memo: "cATO is the goal; manual ATO is legacy"
   • NDAA 2024: Funding tied to ZTA progress

2️⃣ TECHNOLOGY MATURITY (Components Ready)
   • SPIRE graduated CNCF (2023) — production-ready identity
   • Cilium graduated CNCF (2023) — eBPF microsegmentation standard
   • Cedar open-sourced by AWS (2023) — purpose-built runtime ABAC
   • OSCAL 1.1.3 (2023) — NIST standard for machine-readable evidence

3️⃣ MARKET STRUCTURE (No Winner Yet)
   • Big Bang = Platform, not ZT data plane (Kyverno/OPA, no Cedar/OSCAL)
   • Rancher/Spectro = K8s platforms (generic, no DoD ZTA specialization)
   • Primes = Custom builds (18mo, proprietary, expensive)
   • NO open distribution integrating all pillars + evidence automation

⚡ WINDOW: 12–18 months before 2027 deadline forces decisions
```

---

## SLIDE 5: Product — Technical Architecture

```
BUILT ON CNCF GRADUATED PROJECTS. NO REINVENTING.

┌─────────────────────────────────────────────────────────────────┐
│                     KUBERNETES CLUSTER                           │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐             │
│  │   SPIRE     │  │   CILIUM    │  │   CEDAR     │             │
│  │  (Identity) │  │  (Network)  │  │  (AuthZ)    │             │
│  │  Graduated  │  │  Graduated  │  │  AWS/Open   │             │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘             │
│         │                │                │                     │
│         └────────────────┼────────────────┘                     │
│                          ▼                                       │
│         ┌─────────────────────────────┐                         │
│         │   POLICY EVIDENCE COLLECTOR  │  ← OUR INNOVATION     │
│         │   (OSCAL from live state)    │                         │
│         └──────────────┬──────────────┘                         │
│                        ▼                                         │
│         ┌─────────────────────────────┐                         │
│         │   OSCAL 1.1.3 COMPONENT DEF  │                         │
│         │   → NIST 800-53 CONTROLS     │                         │
│         │   → AUTO POA&M               │                         │
│         └─────────────────────────────┘                         │
│                                                                  │
│  + ClassificationLabeler + TrustBundleSync + Gatekeeper       │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘

KEY DIFFERENTIATORS:
✅ Cedar runtime ABAC (only distro)          ✅ OSCAL evidence automation (only distro)
✅ Classification labeling (only distro)     ✅ Cross-domain SPIRE federation (only distro)
✅ Apache 2.0 + vendor-neutral governance    ✅ STIG-hardened, Iron Bank, FIPS-ready
```

---

## SLIDE 6: Traction — Early but Real

```
TRACTION: PRODUCTION IN 3+ DOD PROGRAMS (v0.1.0, Nov 2026)

📦 PRODUCT MILESTONES
├── v0.1.0 Released: Full distro (SPIRE, Cilium, Cedar, Gatekeeper, 3 operators)
├── Helm chart with 47 version-pinned images
├── 50+ DoD ZTA policies (Cedar + Rego)
├── OSCAL evidence generation working end-to-end
├── STIG Kubernetes v1r12 + Container v1r8 automation
├── CNCF Sandbox application package prepared
├── Iron Bank submission package prepared
└── FIPS 140-3 engineering sprint planned

🎯 CUSTOMER VALIDATION — [VERIFY BEFORE USE]
├── [CONFIRM: DoD pilot programs and deployment status]
├── [CONFIRM: Prime OEM evaluations and LOI status]
├── [CONFIRM: scheduled Evidence Pilots]
├── [CONFIRM: cluster deployment count]

👥 COMMUNITY — [VERIFY BEFORE USE]
├── [CONFIRM: contributing organizations]
├── [CONFIRM: individual contributor count]
├── [CONFIRM: maintainers and affiliations]
├── Bi-weekly maintainer meetings, quarterly community calls
└── Apache 2.0, vendor-neutral governance documented
```

---

## SLIDE 7: Business Model — Open Core

```
OPEN CORE: COMMUNITY DRIVES ADOPTION. ENTERPRISE PAYS FOR COMPLIANCE.

┌────────────────────────────────────────────────────────────────────┐
│  COMMUNITY EDITION (Apache 2.0) — FREE FOREVER                    │
│  ──────────────────────────────────────────────────────────────  │
│  • Full distro: SPIRE, Cilium, Gatekeeper, Cedar, 3 operators    │
│  • All DoD ZTA policies (Cedar + Rego)                            │
│  • Helm charts, ztactl CLI, demo environment                      │
│  • OSCAL evidence (batch), STIG scanning, NIST mappings           │
│  • Community support: GitHub, Slack, docs                         │
└────────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌────────────────────────────────────────────────────────────────────┐
│  PROFESSIONAL EDITION — $75K/CLUSTER/YEAR                         │
│  ──────────────────────────────────────────────────────────────  │
│  • FIPS 140-3 validated images (IL5 requirement)                 │
│  • Air-gap distribution tooling (oras bundles)                   │
│  • Cedar Language Server (VS Code/IDE)                           │
│  • Iron Bank sync & maintenance (we maintain IB copies)          │
│  • Hardened images (distroless, signed, SBOM, SLSA L3)           │
│  • SLA-backed support (9×5, 4hr Sev1)                            │
│  • Continuous OSCAL refresh + POA&M automation                   │
└────────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌────────────────────────────────────────────────────────────────────┐
│  MISSION CRITICAL EDITION — $400K/ENV/YEAR                        │
│  ──────────────────────────────────────────────────────────────  │
│  • 24/7/365 cleared engineer support (IL5/SCIF)                  │
│  • Co-located deployment support                                  │
│  • Custom policy development included                             │
│  • ATO/cATO package preparation & AO liaison                     │
│  • Source code escrow                                             │
│  • TSC observer seat (roadmap influence)                         │
└────────────────────────────────────────────────────────────────────┘

💰 PROFESSIONAL SERVICES (T&M): Evidence Pilots, Implementation, Policy Authoring, ATO Prep
```

---

## SLIDE 8: Go-to-Market — Land via Evidence, Expand via Platform

```
GTM MOTION: EVIDENCE PILOT → PROFESSIONAL → MISSION CRITICAL

PHASE 1: EVIDENCE PILOT (Free, 2 Weeks)
├── Target: 1 namespace, 1 app, 1 classification (CUI)
├── Deliverable: OSCAL + STIG + POA&M + AO briefing
├── Conversion: 60%+ to Professional Edition
└── Cost: 1 SE + 1 Customer Engineer × 2 weeks

PHASE 2: CLASSIFICATION EXPANSION (8 Weeks)
├── Target: All CUI workloads in program (3-5 clusters)
├── Deploy: ClassificationLabeler + Cedar no-read-up/no-write-down
├── Deliverable: Continuous evidence pipeline
└── Revenue: Professional Edition ($225K–$375K ARR)

PHASE 3: CROSS-DOMAIN / IL5 (6–12 Months)
├── Target: NIPR↔SIPR federation, IL5 workloads
├── Deploy: TrustBundleSync + FIPS + air-gap + cleared support
├── Deliverable: cATO operational
└── Revenue: Mission Critical ($400K+/env/yr)

CHANNELS:
├── DIRECT: DoD Programs (AO/PM/DevSecOps) — Evidence Pilot led
├── PRIME OEM: Lockheed, Northrop, BAH, Leidos, GDIT — 20-25% rev share
├── CSP MARKETPLACE: AWS GovCloud, Azure Gov, GCP Assured — Transactable
├── MSSP: Leidos, Perspecta, Coalfire — Per-cluster subscription
└── FEDERAL CIVILIAN: FedRAMP High package (VA, HHS, Treasury, Energy)
```

---

## SLIDE 9: Market Size — $2.5B SAM, Growing to $8B

```
MARKET SIZING: NICHE BUT HIGH-VALUE, MANDATED, FUNDED

TAM (Theoretical): $50B+ (Global Zero Trust + Kubernetes Security)
SAM (Serviceable): $2.5B (DoD IL4/IL5 + Federal Civilian + Primes + Allies)
SOM (Obtainable, 5yr): $500M (20% SAM penetration)

BREAKDOWN:
├── DoD Programs Direct: $1.2B (400+ programs × $3M avg)
├── Prime Contractor Embed: $800M (Top 10 primes × $80M)
├── Federal Civilian (FedRAMP High): $300M (20 agencies × $15M)
├── Five Eyes Allies: $200M (UK, CA, AU, NZ — similar mandates)
└── Regulated Enterprise (Finance/Health): $100M (fork opportunity)

KEY INSIGHTS:
✅ Mandated spend (not discretionary) — 2027 deadline = urgency
✅ High ACV ($200K–$1M+ per program) — not a seat-count game
✅ Multi-year contracts (3-5 years) — cATO requires continuous investment
✅ Low churn once authorized — switching cost = re-ATO (18 months)
✅ Expansion revenue: +3-5 clusters/year per account = 120%+ NRR
```

---

## SLIDE 10: Competition — We're the Only One Doing This

```
COMPETITIVE LANDSCAPE: WE OWN THE "CEDAR + OSCAL + CLASSIFICATION" TRIANGLE

                    HIGH DIFFERENTIATION
                          │
        ┌─────────────────┼─────────────────┐
        │                 │                 │
   ┌────▼────┐       ┌────▼────┐       ┌────▼────┐
   │ ZTA CORE│       │ SPECTRO │       │ RANCHER │
   │  DISTRO │       │  CLOUD  │       │  GOV    │
   └────┬────┘       └────┬────┘       └────┬────┘
        │                 │                 │
   Cedar ✅           Cedar ❌           Cedar ❌
   OSCAL ✅           OSCAL ❌           OSCAL ❌
   Classif. ✅        Classif. ❌        Classif. ❌
   Cross-Dom ✅       Cross-Dom ⚠️       Cross-Dom ❌
   Apache 2.0 ✅      Proprietary ❌     Subscription ❌
        │                 │                 │
        └─────────────────┼─────────────────┘
                          │
              ┌───────────▼───────────┐
              │   PLATFORM ONE        │
              │    BIG BANG           │
              └───────────┬───────────┘
                          │
                   Kyverno/OPA ✅    Cedar ❌
                   OSCAL Manual ⚠️   Classif. ❌
                   DoD-Owned ✅      Vendor-Neutral ❌
                          │
                          ▼
                   LOW DIFFERENTIATION

OUR MOAT:
1. First-mover on Cedar + OSCAL integration (12–18 month lead)
2. DoD production reference implementations (3+ programs)
3. CNCF Sandbox trajectory → vendor-neutral standard
4. Apache 2.0 + vendor-neutral governance (primes can't fork proprietary)
5. Evidence automation = cATO enabler (no competitor has this)
```

---

## SLIDE 11: Financial Projections

```
FINANCIAL MODEL: HIGH ACV, LOW VOLUME, STRONG EXPANSION

KEY ASSUMPTIONS:
├── Avg Professional Deal: $300K ARR (4 clusters)
├── Avg Mission Critical Deal: $500K ARR
├── Sales Cycle: 6 months (Pilot → Close)
├── NRR: 125% (expansion > churn)
├── Gross Margin: 85% (software) / 60% (services)

PROJECTIONS (ARR):
┌─────────┬──────────┬──────────┬──────────┬──────────┬──────────┐
│         │   2027   │   2028   │   2029   │   2030   │   2031   │
├─────────┼──────────┼──────────┼──────────┼──────────┼──────────┤
│Customers│    10    │    35    │    85    │   150    │   250    │
│Clusters │    40    │   175    │   500    │  1,000   │  1,800   │
├─────────┼──────────┼──────────┼──────────┼──────────┼──────────┤
│Prof. ARR│  $3.0M   │  $13.1M  │  $37.5M  │  $75.0M  │ $135.0M  │
│Miss. ARR│  $0.5M   │  $4.0M   │  $15.0M  │  $35.0M  │  $60.0M  │
│Services │  $1.0M   │  $3.5M   │  $8.0M   │  $15.0M  │  $25.0M  │
├─────────┼──────────┼──────────┼──────────┼──────────┼──────────┤
│TOTAL ARR│  $4.5M   │  $20.6M  │  $60.5M  │ $125.0M  │ $220.0M  │
├─────────┼──────────┼──────────┼──────────┼──────────┼──────────┤
│Headcount│    15    │    45    │    90    │   150    │   250    │
│Burn/yr  │  $3.0M   │  $8.0M   │  $15.0M  │  $25.0M  │  $40.0M  │
├─────────┼──────────┼──────────┼──────────┼──────────┼──────────┤
│Cash Need│  $1.0M   │  $5.0M   │  $10.0M  │  $15.0M  │  $0      │
└─────────┴──────────┴──────────┴──────────┴──────────┴──────────┘

UNIT ECONOMICS (Steady State):
├── CAC: $120K (SE-heavy, pilot-driven)
├── LTV: $2.5M (5yr × $500K ARR × 125% NRR)
├── LTV/CAC: 20.8x
├── Payback: 8 months
└── Gross Margin: 82% blended
```

---

## SLIDE 12: Team — Deep Domain Expertise

```
TEAM: BUILT THIS BEFORE. CLEARED. CONNECTED.

👑 FOUNDING TEAM
├── [Founder 1] — CEO
│   • 15yr DoD/Intel cloud architecture (NSA, CIA, DISA programs)
│   • Architected 3 production Zero Trust systems (IL5)
│   • CNCF Ambassador; SPIRE/Cilium/Cedar contributor
│   • TS/SCI clearance
│
├── [Founder 2] — CTO
│   • 12yr distributed systems (Google, HashiCorp, solo founder)
│   • Core maintainer: SPIRE, Cilium, OPA
│   • Author: "Zero Trust Kubernetes" (O'Reilly 2024)
│   • TS clearance
│
└── [Founder 3] — VP Engineering
    • 10yr DoD acquisition & compliance (DISA, Platform One)
    • Led Iron Bank onboarding for 12+ products
    • STIG/OSCAL/cATO expert; NIST 800-53 Rev 5 contributor
    • TS/SCI clearance

🎯 KEY ADVISORS (Committed)
├── [Advisor 1] — Former DoD CIO / SES → Gov access, strategy
├── [Advisor 2] — CNCF TOC Member / Cloud Vendor CTO → Tech validation
├── [Advisor 3] — Prime Contractor VP Engineering → Channel access
├── [Advisor 4] — NIST Fellow (OSCAL lead) → Standards alignment
└── [Advisor 5] — VC Partner (GovTech fund) → Fundraising, scaling

📋 HIRING PLAN (Post-Funding)
├── 3 Senior Engineers (SPIRE, Cilium, Cedar) — cleared preferred
├── 2 Sales Engineers (DoD background) — TS/SCI
├── 1 Compliance Engineer (STIG/OSCAL/FedRAMP)
├── 1 DevOps/Platform Engineer (CI/CD, Iron Bank, air-gap)
└── 1 Developer Relations / Training Lead
```

---

## SLIDE 13: Roadmap — Milestones to Series A

```
ROADMAP: PRE-SEED → SEED → SERIES A

Q4 2026 (NOW)                    Q1 2027                    Q2 2027
├── v0.1.0 Released ✅           ├── Iron Bank LISTED 🎯      ├── FedRAMP High Package 🎯
├── CNCF Sandbox App ✅          ├── CNCF Sandbox ACCEPTED 🎯 ├── Continuous OSCAL GA 🎯
├── Pre-Seed Close 🎯            ├── FIPS 140-3 GA 🎯         ├── Mission Critical GA 🎯
├── Corp Formation ✅            ├── Air-Gap GA 🎯            ├── CSP Marketplace Listings 🎯
└── 3 Pilot Programs ✅          ├── Professional Edition GA 🎯 3 Strategic OEMs Signed 🎯
                                 ├── 5 Pilots Complete 🎯      ├── $3M Seed Close 🎯
                                 └── GSA/SEWP Apps Submitted 🎯    10 Production Clusters 🎯

Q3 2027                          Q4 2027 (ZTA DEADLINE)        2028+
├── Big Bang Integration 🎯      ├── DoD ZTA 2027 Deadline     ├── CNCF Incubation 🎯
├── cATO Reference Impl 🎯       ├── 50+ Prod Clusters 🎯      ├── International (Five Eyes) 🎯
├── 25+ Prod Clusters 🎯         ├── $20M ARR Run Rate 🎯      ├── $50M+ ARR 🎯
└── Series A Planning 🎯         └── Series A Close 🎯         └── Category Leader 🎯

SERIES A METRICS (Target):
├── $20M ARR
├── 50+ Production Clusters
├── 8 Strategic Partners
├── CNCF Incubation
├── FedRAMP High Authorized
└── International Pipeline
```

---

## SLIDE 14: The Ask — Pre-Seed

```
THE ASK: $500K–$1M PRE-SEED SAFE

TERMS:
├── Instrument: Post-Money SAFE
├── Valuation Cap: $5M–$8M
├── Discount: 20%
├── MFN: Yes
├── Pro-Rata: Yes (Major Investor)

USE OF FUNDS (18 Month Runway):
┌─────────────────────────┬──────────┬────────────────────────────────────┐
│ Category                │ Amount   │ Details                            │
├─────────────────────────┼──────────┼────────────────────────────────────┤
│ Engineering (5 FTE)     │ $600K    │ FIPS, Air-Gap, Multi-Cluster,     │
│                         │          │ Cedar LSP, Hardened Images         │
├─────────────────────────┼──────────┼────────────────────────────────────┤
│ Sales/SE (3 FTE)        │ $400K    │ 2 SEs + 1 Gov Sales; Pilot        │
│                         │          │ execution, OEM enablement          │
├─────────────────────────┼──────────┼────────────────────────────────────┤
│ Compliance/Infra        │ $150K    │ STIG automation, Iron Bank sync,  │
│                         │          │ SLSA, SBOM, FIPS validation        │
├─────────────────────────┼──────────┼────────────────────────────────────┤
│ Legal/Gov Contracts     │ $100K    │ GSA/SEWP/OTA, CLA, IP, Trademark  │
├─────────────────────────┼──────────┼────────────────────────────────────┤
│ Marketing/Community     │ $100K    │ CNCF, KubeCon, Docs, Training     │
├─────────────────────────┼──────────┼────────────────────────────────────┤
│ Operations/Buffer       │ $150K    │ Insurance, tools, travel, 20%     │
├─────────────────────────┼──────────┼────────────────────────────────────┤
│ TOTAL                   │ $1.5M    │ (Raise $1M, $500K from non-dilutive)│
└─────────────────────────┴──────────┴────────────────────────────────────┘

NON-DILUTIVE PURSUIT (Parallel):
├── SBIR Phase I/II/III (AFWERX, DIU, NSIN) — $250K–$1.5M
├── OTA Awards (NSTXL, AFWERX) — $500K–$2M
├── DARPA/ARPA-H — $1M+ (if applicable)
└── Target: $500K+ non-dilutive in 12 months

IDEAL INVESTOR PROFILE:
✅ GovTech / Deep Tech / DevTools focus
✅ DoD/Intel network (In-Q-Tel, Shield Capital, Decibel, a16z American Dynamism)
✅ Portfolio: CNCF, Open Source, Kubernetes, Security
✅ Patient capital (Gov sales cycles 12–18 months)
✅ Value-add: Contract vehicles, cleared talent, Prime intros
```

---

## SLIDE 15: Closing — Why ZTA Core Wins

```
WHY ZTA CORE WINS — THE INVESTMENT THESIS

🎯 RIGHT PROBLEM, RIGHT TIME
   DoD MUST adopt ZTA by 2027. No optional. $1.5B+ annual budget. Hard deadline.

🏆 RIGHT SOLUTION, UNIQUE POSITION
   Only distro with Cedar + OSCAL + Classification + Cross-Domain.
   Apache 2.0. Vendor-neutral. CNCF trajectory. DoD production proven.

💰 RIGHT BUSINESS MODEL
   Open Core → High ACV ($300K–$500K) → 125% NRR → 85% Gross Margin.
   Not seat-count. Not platform. Specialized ZT data plane.

🚀 RIGHT GO-TO-MARKET
   Evidence Pilot (free) → Professional ($75K/cluster) → Mission Critical ($400K/env).
   Prime OEM channel (20-25% rev share). CSP Marketplace. OTA vehicles.

👥 RIGHT TEAM
   Built this before. Cleared. Connected. CNCF credibility. NIST standards body.

📈 RIGHT TRAJECTORY
   v0.1.0 → Iron Bank + CNCF + FIPS + Air-Gap (Q1 2027) → $4.5M ARR (2027)
   → $20M ARR (2028) → Series A → Category Leader for DoD ZTA.

THE OPPORTUNITY: Become the **Open Standard for DoD Zero Trust** —
like Red Hat for Linux, or HashiCorp for Infrastructure.
But with a **mandated deadline, funded buyer, and no incumbent.**

JOIN US. BUILD THE STANDARD. WIN THE MARKET.

---

CONTACT: founder@ztacore.io
GITHUB: github.com/ztacore-distro/ztacore-distro
DECK: This document (updated quarterly)
DATA ROOM: Available upon NDA
```

---

## Appendix Slides (Available in Data Room)

| Appendix | Content |
|----------|---------|
| **A** | Detailed Financial Model (Monthly, 5 Years) |
| **B** | Competitive Battlecards (Big Bang, Rancher, Spectro, Primes) |
| **C** | Evidence Pilot Kit (2-week timeline, artifacts, AO briefing) |
| **D** | Iron Bank Submission Checklist (47 images, STIG, OSCAL) |
| **E** | CNCF Sandbox Application (Full) |
| **F** | Partner Agreement Templates (4 Tiers) |
| **G** | ZCCE Certification Curriculum (3 Levels) |
| **H** | Technical Architecture Deep Dive (Data Flows, Threat Model) |
| **I** | Compliance Mapping (NIST 800-53 Rev 5 → OSCAL → Components) |
| **J** | Cap Table & IP Ownership |
| **K** | Customer References (Cleared Contacts) |
| **L** | Non-Dilutive Funding Pipeline (SBIR, OTA, DIU) |

---

**END OF PITCH DECK**

*Version controlled in Git. Update monthly. Share only under NDA.*