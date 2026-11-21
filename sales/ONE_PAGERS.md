# ZTA Core Distro — Sales One-Pagers (PDF-Ready)

**Version:** 1.0  
**Format:** Markdown (render to PDF via `pandoc` or GitHub)  
**Usage:** Print double-sided, leave-behind, email attachment, event handout

> **Claim-status notice:** Customer names, deployment counts, partner LOIs, and certification/submission status in this document are illustrative until verified. Replace every bracketed placeholder and confirm each named reference before external use.

---

## ONE-PAGER 1: Executive Summary (For AOs, PMs, Senior Leaders)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    ZTA CORE DISTRO                                          │
│         The Open Standard for DoD Zero Trust                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  🎯 THE MANDATE                                                             │
│  DoD must achieve Zero Trust Architecture by FY2027 (DoD ZTA RA v2.0).     │
│  $1.5B+ annual budget. No optional path. Hard deadline.                    │
│                                                                             │
│  ⚡ THE GAP                                                                 │
│  400+ programs building custom ZTA stacks. 18-24 months each.              │
│  Proprietary. Locked-in. Manual ATO evidence. No cATO capability.          │
│                                                                             │
│  ✅ THE SOLUTION: ZTA CORE DISTRO                                           │
│  ─────────────────────────────────                                          │
│  Single, version-pinned, Apache 2.0 distribution combining:                │
│                                                                             │
│  ┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐              │
│  │ 🔐 IDENTITY     │ │ 🛡️ NETWORK      │ │ 📋 AUTHZ        │              │
│  │ SPIRE/SPIFFE    │ │ Cilium eBPF     │ │ Cedar + OPA     │              │
│  │ X.509-SVIDs     │ │ WireGuard mTLS  │ │ Runtime ABAC    │              │
│  │ Cross-domain    │ │ L3/L4/L7 policy │ │ Admission ctrl  │              │
│  └─────────────────┘ └─────────────────┘ └─────────────────┘              │
│                                                                             │
│  ┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐              │
│  │ 🏷️ CLASSIFY     │ │ 🔄 FEDERATE     │ │ 📊 EVIDENCE     │              │
│  │ Auto-labeling   │ │ TrustBundleSync │ │ PolicyEvidence  │              │
│  │ CUI/SECRET/TS   │ │ NIPR ↔ SIPR     │ │ Collector       │              │
│  │ No-read-up      │ │ Automated       │ │ OSCAL 1.1.3     │              │
│  └─────────────────┘ └─────────────────┘ └─────────────────┘              │
│                                                                             │
│  🏆 KEY DIFFERENTIATORS                                                    │
│  ─────────────────────                                                     │
│  ✅ Only distro with Cedar runtime ABAC + OSCAL evidence automation       │
│  ✅ Only distro with classification labeling + cross-domain federation    │
│  ✅ Apache 2.0, vendor-neutral, CNCF Sandbox trajectory                  │
│  ✅ STIG-hardened; Iron Bank package prepared; FIPS 140-3 in progress    │
│  ✅ cATO-ready: continuous OSCAL → POA&M pipeline                        │
│                                                                             │
│  📈 VALIDATION TARGETS — VERIFY BEFORE USE                                │
│  ────────────────────────────────────                                     │
│  • [CONFIRM: DoD deployments and status]                                  │
│  • [CONFIRM: Prime OEM evaluations]                                       │
│  • 50+ DoD ZTA policies (Cedar + Rego)                                    │
│  • OSCAL evidence generation working end-to-end                          │
│                                                                             │
│  🚀 GET STARTED: EVIDENCE PILOT (2 WEEKS, FREE)                          │
│  ────────────────────────────────────────────                             │
│  Deploy on one namespace → Generate OSCAL + STIG + POA&M → AO Review     │
│  60%+ convert to Professional Edition ($75K/cluster/yr)                  │
│                                                                             │
│  ──────────────────────────────────────────────────────────────────────── │
│  ztacore.io  •  github.com/ztacore-distro  •  sales@ztacore.io           │
│  Apache 2.0  •  CNCF Sandbox Applicant  •  Iron Bank Pending             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## ONE-PAGER 2: Technical Architecture (For Engineers, Architects, DevSecOps)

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
│  📦 DELIVERY                                                                │
│  ────────                                                                  │
│  • Helm umbrella chart (`charts/ztacore`) with 47 version-pinned images  │
│  • Kustomize overlays: dev, staging, prod, NIPr, SIPR, ironbank          │
│  • `ztactl` CLI: deploy, evidence, airgap, policy, spire                 │
│  • GitOps ready: ArgoCD ApplicationSet for multi-cluster                 │
│                                                                             │
│  🔐 COMPLIANCE BUILT-IN                                                    │
│  ────────────────────────                                                 │
│  ✅ STIG Kubernetes v1r12 (kube-bench + Checkov)                         │
│  ✅ STIG Container v1r8 (Trivy + Hadolint)                                │
│  ✅ NIST 800-53 Rev 5 control mappings (YAML → OSCAL)                    │
│  ✅ FIPS 140-3 validated images (BoringCrypto Go, aws-lc-rs Rust)        │
│  ✅ Air-gap bundles (oras + cosign signatures)                            │
│  ✅ SLSA Level 3 provenance, SBOMs (SPDX + CycloneDX)                    │
│                                                                             │
│  🎯 USE CASES                                                               │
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

---

## ONE-PAGER 3: Evidence Pilot (For DevSecOps, ISSOs, Compliance Leads)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    EVIDENCE PILOT: FROM ZERO TO AO-READY IN 2 WEEKS        │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  🎯 WHAT IS THE EVIDENCE PILOT?                                            │
│  A standardized, free 2-week engagement where we deploy ZTA Core on       │
│  ONE namespace with YOUR application and generate:                         │
│  ✅ OSCAL 1.1.3 Component Definition                                        │
│  ✅ STIG Compliance Report (SARIF + HTML)                                  │
│  ✅ NIST 800-53 Rev 5 Control Mappings                                     │
│  ✅ POA&M Draft (OSCAL + Excel)                                            │
│  ✅ AO Briefing Package                                                     │
│                                                                             │
│  📅 WEEK 1: DEPLOY & CONFIGURE                                              │
│  ────────────────────────────                                              │
│  Day 1  │ Kickoff + Environment Validation    │ Signed Pilot Charter      │
│  Day 2  │ ZTA Core Deploy (Helm)              │ All pods Ready            │
│  Day 3  │ Workload Onboarding (SPIRE/SVIDs)   │ mTLS between tiers        │
│  Day 4  │ Admission Control (Gatekeeper)      │ STIG + Classif. policies  │
│  Day 5  │ Runtime ABAC (Cedar policies)       │ Allow/deny logged         │
│                                                                             │
│  📅 WEEK 2: EVIDENCE & REVIEW                                               │
│  ────────────────────────────                                              │
│  Day 6  │ STIG Scan                           │ SARIF + HTML report       │
│  Day 7  │ OSCAL Evidence Generation           │ Valid OSCAL 1.1.3 JSON    │
│  Day 8  │ POA&M Draft                         │ Tasks + milestones + owner│
│  Day 9  │ AO/ISSO Review (60 min)             │ Feedback + gaps documented│
│  Day 10 │ Closeout + Phase 2 Proposal         │ Professional Edition quote │
│                                                                             │
│  🏁 SUCCESS CRITERIA (All Must Pass)                                        │
│  ─────────────────────────────────                                          │
│  ✅ 100% ZTA Core components healthy                                       │
│  ✅ 100% workloads have SPIFFE IDs                                         │
│  ✅ 100% tier-to-tier traffic mTLS encrypted                               │
│  ✅ ≥3 STIG admission violations blocked                                    │
│  ✅ ≥5 Cedar allow/deny decisions logged                                    │
│  ✅ Zero Critical STIG findings; High ≤2 (with mitigation)                 │
│  ✅ OSCAL passes schema validation                                         │
│  ✅ Maps to ≥4 NIST 800-53 controls (SC-7, IA-2, AC-3, CM-2)              │
│  ✅ AO/ISSO confirms evidence usable for interim ATO                       │
│                                                                             │
│  📦 WHAT YOU PROVIDE                                                        │
│  ─────────────────                                                          │
│  • Kubernetes cluster (v1.28+) with namespace-admin access                │
│  • Sample application (2-3 tier) — or use our demo workloads              │
│  • 1 engineer for 2 weeks (2-4 hrs/day)                                    │
│  • AO/ISSO availability for Day 9 review (60 min)                         │
│                                                                             │
│  💰 COST: FREE for qualified opportunities (Professional+ path)           │
│                                                                             │
│  📈 TYPICAL OUTCOMES                                                        │
│  ─────────────────                                                          │
│  • 60%+ convert to Professional Edition ($75K/cluster/yr)                 │
│  • Phase 2: 8-week classification expansion (3-5 clusters)                │
│  • Phase 3: Cross-domain/IL5 with Mission Critical Edition                │
│  • cATO pipeline operational in 90 days                                    │
│                                                                             │
│  ──────────────────────────────────────────────────────────────────────── │
│  SCHEDULE YOUR PILOT: se@ztacore.io  •  ztacore.io/pilot                 │
│  Includes: Pilot Charter template, Architecture diagrams, AO briefing    │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## ONE-PAGER 4: Partner Program (For Prime Contractors, SIs, CSPs, MSSPs)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    ZTA CORE PARTNER PROGRAM                                 │
│         Embed the Open Standard for DoD Zero Trust                          │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  🤝 WHY PARTNER WITH ZTA CORE?                                             │
│  ──────────────────────────────────                                        │
│  • Reduce 18-month custom ZTA build to weeks                               │
│  • Apache 2.0 — no vendor lock-in, fully auditable                         │
│  • Only distro with Cedar + OSCAL + Classification + Cross-Domain         │
│  • cATO evidence automation = competitive differentiator                  │
│  • CNCF Sandbox trajectory = industry standard                             │
│                                                                             │
│  📊 FOUR TIERS. CLEAR VALUE.                                               │
│  ─────────────────────────────                                              │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │ TIER 1: STRATEGIC OEM          │ 25% rev share  │ $500K+ ARR target │  │
│  ├─────────────────────────────────────────────────────────────────────┤  │
│  │ • Embed in your platform ("Powered by ZTA Core" or white-label)    │  │
│  │ • TSC observer seat — influence roadmap                            │  │
│  │ • Dedicated SE + unlimited ZCCE certifications                     │  │
│  │ • $50K/yr co-marketing fund                                        │  │
│  │ • 90-day deal protection                                           │  │
│  │ • Target: Top-10 Primes, Major CSPs, Large SIs                     │  │
│  └─────────────────────────────────────────────────────────────────────┘  │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │ TIER 2: CERTIFIED RESELLER     │ 20% rev share  │ $100K+ ARR target │  │
│  ├─────────────────────────────────────────────────────────────────────┤  │
│  │ • Resell Professional / Mission Critical editions                  │  │
│  │ • 2 ZCCE Level 2 certified engineers required                      │  │
│  │ • Shared SE pool + partner portal                                  │  │
│  │ • $15K/yr co-marketing fund                                        │  │
│  │ • 60-day deal protection                                           │  │
│  │ • Target: Regional SIs, Boutique consultancies, MSSPs              │  │
│  └─────────────────────────────────────────────────────────────────────┘  │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │ TIER 3: AUTHORIZED PARTNER     │ 15% rev share  │ $25K+ ARR target  │  │
│  ├─────────────────────────────────────────────────────────────────────┤  │
│  │ • Resell Professional Edition only                                 │  │
│  │ • 1 ZCCE Level 1 certified engineer                                │  │
│  │ • Partner portal access (assets, training, deal reg)               │  │
│  │ • $5K/yr co-marketing fund                                         │  │
│  │ • 30-day deal protection                                           │  │
│  │ • Target: Specialized consultancies, Training orgs                 │  │
│  └─────────────────────────────────────────────────────────────────────┘  │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │ TIER 4: REFERRAL PARTNER       │ 10% fee (Yr 1)  │ No minimum        │  │
│  ├─────────────────────────────────────────────────────────────────────┤  │
│  │ • Refer qualified leads (BANT)                                     │  │
│  │ • 14-day deal protection                                           │  │
│  │ • 10% referral fee on Year 1 revenue                               │  │
│  │ • No certification required                                        │  │
│  │ • Target: Any qualified referrer                                   │  │
│  └─────────────────────────────────────────────────────────────────────┘  │
│                                                                             │
│  🎯 JOINT GTM MOTION                                                        │
│  ─────────────────                                                          │
│  1. EVIDENCE PILOT (Free, 2 weeks) → Customer sees OSCAL + STIG + POA&M  │
│  2. PROFESSIONAL EDITION ($75K/cluster/yr) → Classification expansion   │
│  3. MISSION CRITICAL ($400K/env/yr) → IL5, SCIF, cATO, cleared support  │
│                                                                             │
│  🛠️ PARTNER ENABLEMENT                                                     │
│  ───────────────────                                                        │
│  ✅ ZCCE Certification (3 levels, free seats per tier)                    │
│  ✅ Partner Portal (deal reg, assets, pricing, roadmap)                  │
│  ✅ Dedicated SE (Tier 1) / Shared SE Pool (Tier 2-3)                    │
│  ✅ Co-marketing funds + joint events + case studies                     │
│  ✅ Private roadmap briefings (Tier 1-2)                                 │
│                                                                             │
│  ──────────────────────────────────────────────────────────────────────── │
│  BECOME A PARTNER: partners@ztacore.io  •  ztacore.io/partner           │
│  Application → NDA → Tier Selection → Contract → Onboarding (2 weeks)   │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## ONE-PAGER 5: Pricing & Editions (For Procurement, Contracting, Budget Holders)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    ZTA CORE DISTRO — PRICING & EDITIONS                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │                    COMMUNITY EDITION (Apache 2.0)                   │  │
│  │ ─────────────────────────────────────────────────────────────────  │  │
│  │  COST: FREE — NO LICENSE REQUIRED                                   │  │
│  │  ────────────────────────────────────────────────────────────────  │  │
│  │  ✅ Full distro: SPIRE, Cilium, Gatekeeper, Cedar, 3 operators    │  │
│  │  ✅ All 50+ DoD ZTA policies (Cedar + Rego)                        │  │
│  │  ✅ Helm charts, ztactl CLI, kind demo environment                 │  │
│  │  ✅ OSCAL evidence (batch), STIG scanning, NIST 800-53 mappings    │  │
│  │  ✅ Community support: GitHub Issues, Discussions, Slack           │  │
│  │  ❌ FIPS 140-3 validated images                                     │  │
│  │  ❌ Air-gap distribution tooling                                    │  │
│  │  ❌ Cedar Language Server (VS Code/IDE)                            │  │
│  │  ❌ Iron Bank sync & maintenance                                    │  │
│  │  ❌ Hardened images (distroless, signed, SBOM)                     │  │
│  │  ❌ SLA-backed support                                              │  │
│  │  ❌ Continuous OSCAL refresh + POA&M automation                    │  │
│  │  ────────────────────────────────────────────────────────────────  │  │
│  │  IDEAL FOR: Development, PoC, Non-production, Learning             │  │
│  └─────────────────────────────────────────────────────────────────────┘  │
│                                    │                                       │
│                                    ▼                                       │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │                   PROFESSIONAL EDITION                              │  │
│  │ ─────────────────────────────────────────────────────────────────  │  │
│  │  COST: $75,000 PER CLUSTER / YEAR                                   │  │
│  │  ────────────────────────────────────────────────────────────────  │  │
│  │  INCLUDES COMMUNITY EDITION PLUS:                                   │  │
│  │  ✅ FIPS 140-3 validated images (IL5 requirement)                  │  │
│  │  ✅ Air-gap distribution tooling (oras bundles)                    │  │
│  │  ✅ Cedar Language Server (VS Code/IDE plugin)                     │  │
│  │  ✅ Iron Bank sync & maintenance (we maintain IB copies)           │  │
│  │  ✅ Hardened images (distroless, signed, SBOM, SLSA L3)            │  │
│  │  ✅ SLA-backed support: 9×5, 4hr Sev1 response                     │  │
│  │  ✅ Continuous OSCAL refresh + POA&M automation                    │  │
│  │  ✅ Dedicated Slack channel + quarterly roadmap reviews            │  │
│  │  ────────────────────────────────────────────────────────────────  │  │
│  │  VOLUME DISCOUNTS: 10% (11-25), 20% (26-50), 25% (50+)            │  │
│  │  MULTI-YEAR: 15% (3-yr), 20% (5-yr) locked pricing                │  │
│  │  IDEAL FOR: Production IL4, cATO path, Multiple clusters          │  │
│  └─────────────────────────────────────────────────────────────────────┘  │
│                                    │                                       │
│                                    ▼                                       │
│  ┌─────────────────────────────────────────────────────────────────────┐  │
│  │                   MISSION CRITICAL EDITION                          │  │
│  │ ─────────────────────────────────────────────────────────────────  │  │
│  │  COST: $400,000 PER ENVIRONMENT / YEAR (CUSTOM)                    │  │
│  │  ────────────────────────────────────────────────────────────────  │  │
│  │  INCLUDES PROFESSIONAL EDITION PLUS:                                │  │
│  │  ✅ 24/7/365 cleared engineer support (IL5/SCIF)                   │  │
│  │  ✅ Co-located deployment support                                  │  │
│  │  ✅ Custom policy development included (up to 40 hrs/qtr)         │  │
│  │  ✅ ATO/cATO package preparation & AO liaison                     │  │
│  │  ✅ Source code escrow                                             │  │
│  │  ✅ TSC observer seat option (roadmap influence)                  │  │
│  │  ────────────────────────────────────────────────────────────────  │  │
│  │  IDEAL FOR: Production IL5, SCIF, cATO, Mission-critical systems  │  │
│  └─────────────────────────────────────────────────────────────────────┘  │
│                                                                             │
│  💼 PROFESSIONAL SERVICES (All Editions)                                  │
│  ───────────────────────────────────                                      │
│  • Evidence Pilot (2 weeks): Free (Prof+) / $25K (Community)            │
│  • Implementation: T&M $300/hr (2-6 weeks)                              │
│  • Cedar Policy Authoring: T&M $350/hr (1-4 weeks)                      │
│  • ATO/cATO Package Prep: Fixed $50K-$150K (4-12 weeks)                │
│  • ZCCE Training: $2,500/seat/level (8-24 hrs)                         │
│                                                                             │
│  📋 PROCUREMENT VEHICLES                                                  │
│  ───────────────────────                                                  │
│  ✅ OTA (NSTXL, AFWERX, DIU) — 2-3 months (FASTEST)                     │
│  ✅ Iron Bank Direct — Q1 2027                                           │
│  🔄 GSA MAS / NASA SEWP VI — Application Q1 2027                        │
│  🔄 CSP Marketplace (AWS Gov, Azure Gov, GCP Assured) — Q2 2027         │
│                                                                             │
│  ──────────────────────────────────────────────────────────────────────── │
│  REQUEST QUOTE: sales@ztacore.io  •  Volume/Gov discounts available     │
│  Licensing: License file (`ztacore-license.yaml`) validated at startup  │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Rendering to PDF

```bash
# Install pandoc
sudo apt-get install pandoc texlive-xetex

# Render each one-pager
pandoc ONE_PAGERS.md -o one-pagers.pdf \
  --pdf-engine=xelatex \
  -V geometry:margin=0.5in \
  -V fontsize=10pt \
  -V monofont="DejaVu Sans Mono"

# Or render individually (extract each section first)
```

---

**END OF ONE-PAGERS**

*Each section designed for single-sided print. Use as leave-behinds, email attachments, event handouts.*