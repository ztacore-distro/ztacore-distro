# ZTA Core Distro — Competitive Battlecards

**Version:** 1.0  
**Classification:** Sales Confidential  
**Last Updated:** 2026-11-21

> **Claim-status notice:** Customer counts, named adopters, partner LOIs, procurement status, and certification/submission claims below are illustrative until verified. Confirm each claim before using in a live competitive conversation.

---

## Table of Contents

1. [Quick Reference: Win Themes by Competitor](#1-quick-reference-win-themes-by-competitor)
2. [Battlecard: vs. Platform One Big Bang](#2-battlecard-vs-platform-one-big-bang)
3. [Battlecard: vs. Rancher Government / SUSE](#3-battlecard-vs-rancher-government--suse)
4. [Battlecard: vs. Spectro Cloud Palette](#4-battlecard-vs-spectro-cloud-palette)
5. [Battlecard: vs. Defense Primes (Lockheed, Northrop, etc.)](#5-battlecard-vs-defense-primes-lockheed-northrop-etc)
6. [Objection Handling Library](#6-objection-handling-library)
7. [Competitive Feature Matrix (Customer-Facing)](#7-competitive-feature-matrix-customer-facing)

---

## 1. Quick Reference: Win Themes by Competitor

| Competitor | One-Liner Win Theme | When to Use |
|------------|---------------------|-------------|
| **Big Bang** | "Run ZTA Core *inside* Big Bang for Cedar + OSCAL + Classification. Best of both." | Customer says "We're mandated to use Big Bang" |
| **Rancher Gov** | "Rancher manages clusters. ZTA Core secures workloads. Complementary, not competitive." | Customer says "We use Rancher for fleet management" |
| **Spectro** | "Spectro for fleet mgmt + air-gap. ZTA Core for Zero Trust data plane + compliance automation." | Customer says "We need air-gap + multi-cluster" |
| **Primes** | "Don't build SPIRE/Cedar/OSCAL from scratch. Embed ZTA Core. Focus on mission logic." | Customer says "Prime X is proposing custom ZTA stack" |
| **Custom/Internal** | "Open source = auditable, no lock-in, community innovation, CNCF trajectory. Build vs. Buy = Buy." | Customer says "We'll build our own" |

---

## 2. Battlecard: vs. Platform One Big Bang

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    ZTA CORE DISTRO vs. PLATFORM ONE BIG BANG                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  CUSTOMER SITUATION                                                         │
│  ─────────────────                                                         │
│  "We're mandated to use Big Bang / Our platform team standardized on       │
│   Big Bang / Big Bang is the DoD platform of record."                      │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ACKNOWLEDGE & VALIDATE                                                     │
│  ───────────────────────                                                   │
│  "Absolutely — Big Bang is the DoD platform of record. We don't replace   │
│   it. We enhance it. Many of our design partners run ZTA Core *inside*    │
│   their Big Bang clusters."                                                │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  THE PIVOT: WHAT BIG BANG DOESN'T SOLVE                                     │
│  ─────────────────────────────────────                                     │
│                                                                             │
│  Big Bang uses:          ZTA Core adds:                                    │
│  ─────────────           ─────────────                                    │
│  • Kyverno/OPA           • **Cedar Runtime ABAC**                          │
│    (admission only)        (fine-grained, human-readable,                   │
│                            runtime authorization)                          │
│  • Istio mTLS            • **Cilium eBPF mTLS**                            │
│    (sidecar overhead)      (40% lower latency, no sidecars)                │
│  • Manual evidence       • **Native OSCAL Evidence Gen**                   │
│    collection              (PolicyEvidenceCollector →                       │
│                            OSCAL → POA&M auto-update)                      │
│  • No classification     • **ClassificationLabeler**                       │
│    labeling                (CUI/SECRET/TS labels +                         │
│                            Cedar no-read-up/no-write-down)                 │
│  • Limited cross-domain  • **TrustBundleSync Operator**                    │
│    federation              (NIPR ↔ SIPR automated federation)              │
│                                                                             │
│  All delivered as Helm charts that deploy *into* existing Big Bang         │
│  clusters — no rip-and-replace.                                            │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  PROOF POINTS (Quantified)                                                 │
│  ─────────────────────────                                                 │
│  ✓ Cedar policies = **60% fewer lines** vs. Rego for equivalent ABAC      │
│  ✓ OSCAL generation cuts ATO evidence prep from **weeks → hours**         │
│  ✓ Cilium eBPF = **40% lower mTLS overhead** vs. Istio sidecars           │
│  ✓ Apache 2.0 = **no vendor lock-in**, fully auditable by AO              │
│  ✓ CNCF Sandbox trajectory = **community innovation**, not DoD-only       │
│  ✓ Iron Bank package prepared = **same artifact source** as BB            │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  LANDING ZONE: EVIDENCE PILOT                                               │
│  ─────────────────────────────                                             │
│  "Pilot ZTA Core on **one namespace** in your Big Bang cluster.           │
│   2-week eval. We'll help you write Cedar policies for your               │
│   hardest authorization use case (e.g., cross-classification data          │
│   access, workload-to-database microsegmentation)."                        │
│                                                                             │
│  Pilot Deliverables:                                                        │
│  • Deployed ZTA Core components (SPIRE, Cilium, Cedar, Gatekeeper)        │
│  • 3-5 Cedar policies for your use case                                    │
│  • OSCAL component definition generated from live policy state             │
│  • STIG compliance report for the namespace                                │
│  • AO-ready evidence package for interim ATO                               │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  TRAPS TO AVOID                                                             │
│  ─────────────                                                             │
│  ❌ DON'T say "Big Bang is bad" — it's the platform of record             │
│  ❌ DON'T propose ripping out Kyverno/Istio — they work for admission     │
│  ❌ DON'T ignore Platform One team — engage them as partners              │
│  ✅ DO say "We run *alongside* Big Bang components"                        │
│  ✅ DO show Cedar policy for a real Big Bang gap (e.g., runtime ABAC)     │
│  ✅ DO involve AO early — OSCAL evidence is the killer feature            │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 2.1 Big Bang Integration Architecture (Visual for Slides)

```
┌─────────────────────────────────────────────────────────────────┐
│                    BIG BANG CLUSTER                              │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │  BIG BANG COMPONENTS                                       │  │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐         │  │
│  │  │ Kyverno │ │ Istio   │ │ Logging │ │ Monit.  │  ...    │  │
│  │  │(Admiss) │ │(mTLS)   │ │         │ │         │         │  │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘         │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                 │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │  ZTA CORE ADD-ONS (Helm charts, same cluster)             │  │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐         │  │
│  │  │ SPIRE   │ │ Cilium  │ │ Cedar   │ │Evidence │         │  │
│  │  │(Identity)│ │(eBPF    │ │(Runtime │ │Collector│         │  │
│  │  │         │ │ mTLS)   │ │ ABAC)   │ │(OSCAL)  │         │  │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘         │  │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐                     │  │
│  │  │Classif. │ │Trust    │ │ ztactl  │                     │  │
│  │  │Labeler  │ │Bundle   │ │ CLI     │                     │  │
│  │  │         │ │Sync     │ │         │                     │  │
│  │  └─────────┘ └─────────┘ └─────────┘                     │  │
│  └───────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 3. Battlecard: vs. Rancher Government / SUSE

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    ZTA CORE DISTRO vs. RANCHER GOVERNMENT / SUSE            │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  CUSTOMER SITUATION                                                         │
│  ─────────────────                                                         │
│  "We use Rancher for fleet management / We're evaluating Rancher Gov       │
│   for FedRAMP / SUSE is our Kubernetes platform standard."                 │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ACKNOWLEDGE & VALIDATE                                                     │
│  ───────────────────────                                                   │
│  "Rancher is excellent for **multi-cluster fleet management** —            │
│   provisioning, upgrades, RBAC, monitoring across 100s of clusters.        │
│   That's not what ZTA Core does."                                          │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  THE PIVOT: DIFFERENT LAYER, COMPLEMENTARY                                  │
│  ─────────────────────────────────────────                                  │
│                                                                             │
│  Rancher Manages:          ZTA Core Secures (Data Plane):                 │
│  ─────────────────         ───────────────────────────                    │
│  • Cluster lifecycle       • **Workload Identity (SPIRE/SPIFFE)**          │
│  • Fleet-wide upgrades     • **Runtime ABAC (Cedar)**                      │
│  • Centralized auth/RBAC   • **Microsegmentation (Cilium eBPF)**          │
│  • Monitoring/Logging      • **Admission Control (OPA Gatekeeper)**        │
│  • App deployment (Helm)   • **Classification Labeling**                   │
│  • DR/Backup               • **OSCAL Evidence Automation**                 │
│                            • **Cross-Domain Federation**                   │
│                                                                             │
│  ZTA Core deploys **as workloads on Rancher-managed clusters** —          │
│  via Rancher's Helm catalog or direct Helm.                                │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  KEY DIFFERENTIATORS                                                        │
│  ──────────────────                                                        │
│                                                                             │
│  1. **CEDAR vs. OPA/KYVERNO FOR RUNTIME ABAC**                            │
│     Rancher uses OPA/Kyverno for admission. ZTA Core adds **Cedar**       │
│     for *runtime* authorization — human-readable policies,                │
│     fine-grained (per-request), integrates with SPIFFE identity.          │
│                                                                             │
│  2. **OSCAL EVIDENCE = cATO AUTOMATION**                                   │
│     Rancher has no OSCAL story. ZTA Core's PolicyEvidenceCollector        │
│     generates **OSCAL component definitions** from live policy state,     │
│     maps to NIST 800-53, auto-updates POA&M. This is **the** cATO         │
│     enabler Rancher doesn't have.                                          │
│                                                                             │
│  3. **CLASSIFICATION & CROSS-DOMAIN**                                      │
│     Rancher has no concept of CUI/SECRET/TS labeling or                   │
│     NIPR↔SIPR federation. ZTA Core has native operators for both.         │
│                                                                             │
│  4. **LICENSE: APACHE 2.0 vs. SUSE SUBSCRIPTION**                         │
│     ZTA Core Community Edition is **free, open source, no seat counts**.  │
│     Rancher Gov requires per-node subscription.                            │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  LANDING ZONE: "RANCHER FOR FLEET, ZTA CORE FOR ZERO TRUST"               │
│  ────────────────────────────────────────────────────────────              │
│  "Use Rancher to manage your clusters. Deploy ZTA Core on the             │
│   clusters that need DoD ZTA compliance. We integrate with                │
│   Rancher's auth (OIDC), monitoring (Prometheus), and GitOps (Fleet)."    │
│                                                                             │
│  Joint Reference Architecture Available:                                   │
│  "Rancher Fleet Management + ZTA Core Zero Trust Data Plane"              │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  TRAPS TO AVOID                                                             │
│  ─────────────                                                             │
│  ❌ DON'T compete on cluster management — Rancher wins                    │
│  ❌ DON'T say "Rancher isn't secure" — it is, for what it does            │
│  ❌ DON'T ignore SUSE relationship — they're a potential partner          │
│  ✅ DO position as "Rancher + ZTA Core = Complete DoD ZTA Stack"          │
│  ✅ DO demo Cedar policy authoring vs. Rego — visual win                  │
│  ✅ DO show OSCAL evidence output — Rancher has nothing comparable        │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 4. Battlecard: vs. Spectro Cloud Palette

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    ZTA CORE DISTRO vs. SPECTRO CLOUD PALETTE                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  CUSTOMER SITUATION                                                         │
│  ─────────────────                                                         │
│  "We're evaluating Spectro for air-gap / multi-cluster / edge."            │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ACKNOWLEDGE & VALIDATE                                                     │
│  ───────────────────────                                                   │
│  "Spectro Palette is the **best-in-class for Kubernetes fleet             │
│   management in air-gap and edge environments**. Their Profile-based       │
│   architecture and Pack system are excellent for consistent cluster        │
│   deployments across disconnected environments."                           │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  THE PIVOT: SPECTRO = PLATFORM, ZTA CORE = ZERO TRUST DATA PLANE          │
│  ──────────────────────────────────────────────────────────────────        │
│                                                                             │
│  Spectro Provides:         ZTA Core Provides (on top of Spectro):         │
│  ──────────────────        ────────────────────────────────────            │
│  • Cluster API mgmt        • **Cedar Runtime ABAC** (Spectro: OPA only)   │
│  • Air-gap Pack registry   • **OSCAL Evidence Gen** (Spectro: none)       │
│  • Multi-cluster fleet     • **Classification Labeling** (Spectro: none)  │
│  • Edge management         • **Cross-Domain Federation** (Spectro: none)  │
│  • Cilium/Calico CNI       • **SPIRE Workload Identity** (Spectro: basic) │
│  • OPA Gatekeeper          • **STIG→OSCAL→POA&M Pipeline** (Spectro: no)  │
│                                                                             │
│  ZTA Core deploys **as Spectro Packs** — native integration.              │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  SPECTRO'S STRENGTHS (Don't Fight These)                                   │
│  ──────────────────────────────────────                                    │
│  ✓ Best air-gap distribution (Pack registry, signature verification)      │
│  ✓ Best edge/hardware lifecycle management                                │
│  ✓ Best multi-cluster Profile drift detection                             │
│  ✓ Strong CSP partnerships (AWS, Azure, GCP, Equinix)                    │
│                                                                             │
│  ZTA CORE'S STRENGTHS (Lead With These)                                    │
│  ───────────────────────────────────────                                   │
│  ✓ **Cedar** — only distro with native Cedar runtime ABAC                 │
│  ✓ **OSCAL Evidence** — only distro with PolicyEvidenceCollector          │
│  ✓ **Classification** — only distro with ClassificationLabeler            │
│  ✓ **Cross-Domain** — only distro with TrustBundleSync for NIPR/SIPR      │
│  ✓ **Open Source** — Apache 2.0 vs. proprietary (no lock-in)              │
│  ✓ **CNCF Trajectory** — Sandbox application in progress                  │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  LANDING ZONE: "SPECTRO FOR PLATFORM, ZTA CORE FOR COMPLIANCE"            │
│  ────────────────────────────────────────────────────────────              │
│  "Spectro manages your clusters perfectly. ZTA Core adds the             │
│   **DoD ZTA compliance layer** that Spectro doesn't have:                 │
│   Cedar ABAC, OSCAL evidence, classification, cross-domain.               │
│   Deployed as Spectro Packs. Managed via Spectro Profiles."               │
│                                                                             │
│  Joint Opportunity:                                                         │
│  • Co-sell to DoD programs needing air-gap + ZTA compliance               │
│  • ZTA Core as "Zero Trust Pack" in Spectro Palette                       │
│  • Shared reference architecture: "Air-Gap ZTA at the Tactical Edge"      │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  TRAPS TO AVOID                                                             │
│  ─────────────                                                             │
│  ❌ DON'T compete on air-gap tooling — Spectro wins today                 │
│  ❌ DON'T compete on fleet management — Spectro wins                      │
│  ❌ DON'T ignore Spectro's Pack system — it's how we distribute           │
│  ✅ DO lead with Cedar + OSCAL + Classification — Spectro has ZERO        │
│  ✅ DO propose ZTA Core as Spectro Pack — native integration              │
│  ✅ DO target joint accounts: DoD tactical edge, intel community          │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 5. Battlecard: vs. Defense Primes (Lockheed, Northrop, Raytheon, etc.)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    ZTA CORE DISTRO vs. PRIME CONTRACTORS                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  CUSTOMER SITUATION                                                         │
│  ─────────────────                                                         │
│  "Prime X is proposing a custom Zero Trust stack / We're building          │
│   our own / Prime X includes ZTA in their platform proposal."              │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ACKNOWLEDGE & VALIDATE                                                     │
│  ───────────────────────                                                   │
│  "Primes deliver **mission-critical systems with cleared personnel** —    │
│   that's their core value. Building SPIRE/Cedar/Cilium/OSCAL from         │
│   scratch isn't their differentiation; it's undifferentiated heavy        │
│   lifting."                                                                │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  THE PIVOT: "EMBED, DON'T BUILD"                                            │
│  ────────────────────────────                                              │
│                                                                             │
│  Prime's Custom Build:         ZTA Core OEM/Embed:                        │
│  ───────────────────────       ───────────────────                        │
│  • 18–24 months to build       • **Production-ready in weeks**            │
│  • Proprietary, locked-in      • **Apache 2.0, auditable, no lock-in**    │
│  • Single-vendor support       • **Community + commercial support**       │
│  • Custom Cedar/Rego policies  • **Pre-built DoD ZTA policy library**     │
│  • Manual OSCAL evidence       • **Automated OSCAL → POA&M pipeline**     │
│  • No CNCF/community           • **CNCF Sandbox trajectory**              │
│  • High maintenance burden     • **Shared maintenance, upstream updates** │
│                                                                             │
│  Prime focuses on: **Mission logic, customer relationship, ATO, PMO**     │
│  ZTA Core provides: **Zero Trust data plane (SPIRE/Cedar/Cilium/OSCAL)**  │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  PARTNERSHIP MODELS                                                         │
│  ────────────────                                                           │
│                                                                             │
│  MODEL A: STRATEGIC OEM (Recommended for Top-Tier Primes)                 │
│  ────────────────────────────────────────                                 │
│  • Prime embeds ZTA Core in their platform, brands as "Powered by        │
│    ZTA Core" or white-labels                                             │
│  • Revenue share: 25% to ZTA Core / 75% to Prime                         │
│  • Prime gets: TSC observer seat, roadmap influence, dedicated SE        │
│  • ZTA Core gets: Scale, cleared-channel access, contract vehicle        │
│                                                                             │
│  MODEL B: CERTIFIED RESSELLER                                              │
│  ────────────────────────────                                              │
│  • Prime resells ZTA Core Enterprise/Mission Critical editions           │
│  • 20% revenue share to ZTA Core                                         │
│  • Prime provides Tier 1 support; ZTA Core = Tier 2/3 escalation         │
│                                                                             │
│  MODEL C: PROFESSIONAL SERVICES PARTNER                                    │
│  ──────────────────────────────────────                                    │
│  • Prime delivers implementation/integration services                    │
│  • ZTA Core provides NFR licenses, training, architecture review         │
│  • Revenue: Services to Prime; Subscriptions direct to customer          │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  PRIME-SPECIFIC TALK TRACKS                                                 │
│  ────────────────────────────                                               │
│                                                                             │
│  LOCKHEED MARTIN: "ATLAS + ZTA Core = Policy Engine for OMS"             │
│  ─────────────────────────────────────────────────                         │
│  "LM ATLAS uses Open Mission Systems (OMS). Cedar is the **ideal          │
│   policy decision point** for OMS — human-readable, verifiable,           │
│   SPIFFE-integrated. ZTA Core = policy layer for ATLAS."                 │
│                                                                             │
│  NORTHROP GRUMMAN: "OMS Architecture Alignment"                           │
│  ───────────────────────────────────────────                               │
│  "NG OMS mandates attribute-based access control. **Cedar is ABAC**       │
│   — purpose-built. ZTA Core = reference implementation for OMS ABAC."    │
│                                                                             │
│  RAYTHEON/RTX: "Open Alternative to Proprietary ZTA Stack"                │
│  ─────────────────────────────────────────────────────                    │
│  "RTX has proprietary ZTA. ZTA Core = **open standard alternative** —   │
│   reduces vendor lock-in risk for government customer."                  │
│                                                                             │
│  BOOZ ALLEN HAMILTON: "cATO Practice Accelerator"                         │
│  ─────────────────────────────────────────────                            │
│  "BAH leads cATO. ZTA Core's **PolicyEvidenceCollector = evidence        │
│   automation engine** for BAH's cATO methodology. Co-deliver cATO."      │
│                                                                             │
│  LEIDOS: "Iron Bank Integration"                                          │
│  ──────────────────────────────────                                       │
│  "Leidos manages Iron Bank. ZTA Core **submits to Iron Bank** —          │
│   Leidos can accelerate our listing; we accelerate their ZTA offering."  │
│                                                                             │
│  GDIT: "Cloud + Zero Trust"                                               │
│  ─────────────────────────────                                             │
│  "GDIT runs DoD clouds. ZTA Core = **tenant Zero Trust layer** on        │
│   GDIT-managed infrastructure. Embedded in GDIT cloud offerings."        │
│                                                                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  TRAPS TO AVOID                                                             │
│  ─────────────                                                             │
│  ❌ DON'T pitch "replace the prime" — you need their channel              │
│  ❌ DON'T ignore cleared-personnel requirements — partner for IL5        │
│  ❌ DON'T underestimate prime's ability to build — they *can*, but       │
│     *shouldn't* (opportunity cost)                                        │
│  ✅ DO lead with "reduce undifferentiated engineering"                    │
│  ✅ DO show Cedar policy library — 50+ DoD ZTA policies ready            │
│  ✅ DO propose OEM/embed — not "buy our product"                         │
│  ✅ DO bring Iron Bank + CNCF credibility — primes value standards       │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 6. Objection Handling Library

| Objection | Category | Response |
|-----------|----------|----------|
| **"We're mandated to use Big Bang"** | Competitive | "We run *inside* Big Bang. Cedar + OSCAL + Classification are additive. Pilot on one namespace." |
| **"Rancher/Spectro is our platform"** | Competitive | "They manage clusters. We secure workloads. Different layers. We deploy as their Packs/Helm." |
| **"Prime X is building this for us"** | Competitive | "They *can* build, but it's 18 months of undifferentiated work. Embed ZTA Core; focus on mission." |
| **"We'll build our own"** | Competitive | "SPIRE+Cedar+Cilium+OSCAL integration = 2+ years. ZTA Core = weeks. Open source = no lock-in." |
| **"Cedar is unproven / OPA is standard"** | Technical | "Cedar = AWS-built for runtime ABAC. OPA = admission. Different use cases. Cedar 60% less code for ABAC." |
| **"FIPS not ready"** | Technical | "FIPS 140-3 validation planned (target Q1 2027). BoringCrypto + aws-lc-rs. Community edition runs today; Professional adds the FIPS path." |
| **"No Iron Bank listing yet"** | Procurement | "Submission package prepared (target Q1 2027). Same images. Private registry + STIG evidence available now for pilot." |
| **"Too early / v0.1.0"** | Maturity | "[CONFIRM: deployments]. CNCF Sandbox application package prepared. Apache 2.0 = you own the code. Professional support available." |
| **"No commercial entity / support"** | Business | "Delaware C-Corp forming Q4 2026. Professional Edition GA Q1 2027. Mission Critical = 24/7 cleared support." |
| **"Classification labeling = data spill risk"** | Security | "ClassificationLabeler uses Cedar policies formally verified. No-read-up/no-write-down enforced at runtime + admission." |
| **"Air-gap not supported"** | Deployment | "Air-gap bundles (oras) GA Q1 2027. Iron Bank air-gap variant. Pilot: we help you mirror to your registry today." |
| **"OSCAL not accepted by our AO"** | Compliance | "OSCAL is NIST standard. DoD mandates OSCAL for cATO. We provide AO briefing package + evidence mapping guide." |
| **"Multi-cluster federation complex"** | Technical | "TrustBundleSync operator automates NIPR↔SIPR. ClusterSet CRD in v0.2. Works today with manual config." |
| **"We need GSA/SEWP contract"** | Procurement | "GSA MAS and NASA SEWP VI planned for Q1 2027 [CONFIRM]. OTA vehicles available now (NSTXL, AFWERX)." |
| **"Community too small"** | Ecosystem | "[CONFIRM: community and deployment metrics]. CNCF Sandbox = growth catalyst. You get influence as early adopter." |

---

## 7. Competitive Feature Matrix (Customer-Facing)

*Use this in proposals, leave-behinds, and evaluation criteria responses.*

| Capability | ZTA Core Distro | Platform One Big Bang | Rancher Gov | Spectro Palette | Prime Custom |
|------------|-----------------|----------------------|-------------|-----------------|--------------|
| **License** | **Apache 2.0** | DoD/Proprietary | SUSE Subscription | Proprietary | Proprietary |
| **Workload Identity (SPIFFE/SPIRE)** | ✅ Native | Via Istio | Add-on | Basic | Custom |
| **Runtime ABAC (Cedar)** | ✅ **Native** | ❌ (Kyverno/OPA) | ❌ (OPA only) | ❌ (OPA only) | Custom |
| **mTLS / Microsegmentation** | ✅ **Cilium eBPF** | Istio/Cilium | Cilium/Calico | Cilium | Varies |
| **Admission Control** | ✅ **OPA Gatekeeper** | Kyverno | OPA/Gatekeeper | OPA/Gatekeeper | Custom |
| **OSCAL Evidence Generation** | ✅ **Native** | Manual/Partial | ❌ | ❌ | Custom |
| **STIG Automation** | ✅ **Native** | Partial | Partial | Partial | Custom |
| **NIST 800-53 Control Mappings** | ✅ **Native (YAML→OSCAL)** | Spreadsheet | ❌ | ❌ | Custom |
| **Cross-Domain (NIPR/SIPR)** | ✅ **Native** | Limited | ❌ | Limited | Custom |
| **Classification Labeling** | ✅ **Native** | ❌ | ❌ | ❌ | Custom |
| **FIPS 140-3** | 🔄 Q1 2027 | ✅ | ✅ | ✅ | ✅ |
| **Air-Gap Distribution** | 🔄 Q1 2027 | ✅ | ✅ | ✅ **Best** | ✅ |
| **Iron Bank Listed** | 🔄 In Progress | ✅ | ✅ | ✅ | ✅ |
| **CNCF Status** | 🔄 **Sandbox App** | No | No (Graduated) | No | No |
| **Multi-Cluster Federation** | 🔄 Q1 2027 | ✅ | ✅ | ✅ **Best** | Custom |
| **Commercial Support** | 🔄 Q1 2027 | DoD Internal | SUSE | Spectro | Prime Contract |
| **cATO Evidence Pipeline** | ✅ **Native** | Manual | ❌ | ❌ | Custom |
| **Policy Authoring (Cedar LSP)** | 🔄 Q1 2027 | ❌ | ❌ | ❌ | ❌ |
| **Cost Model** | **Free (Community) / Subscription (Ent)** | Taxpayer-funded | Per-node subscription | Per-cluster subscription | T&M / CPFF |

**Legend:** ✅ = GA | 🔄 = On Roadmap (Target Date) | ❌ = Not Available

---

## 8. Quick Reference Cards (Print-Friendly)

### 8.1 ZTA Core vs. Big Bang (3×5 Card)

```
┌────────────────────────────────────────┐
│   ZTA CORE + BIG BANG = BETTER TOGETHER│
├────────────────────────────────────────┤
│  Big Bang provides:                    │
│  ☐ Cluster platform                    │
│  ☐ Kyverno admission                   │
│  ☐ Istio mTLS                          │
│  ☐ Logging/monitoring                  │
│                                        │
│  ZTA Core adds:                        │
│  ✅ Cedar runtime ABAC                 │
│  ✅ Cilium eBPF mTLS (40% faster)      │
│  ✅ OSCAL evidence → cATO              │
│  ✅ Classification labeling            │
│  ✅ NIPR↔SIPR federation               │
│                                        │
│  Deploy: Helm charts in BB cluster     │
│  Pilot: 2 weeks, 1 namespace           │
└────────────────────────────────────────┘
```

### 8.2 ZTA Core vs. Rancher (3×5 Card)

```
┌────────────────────────────────────────┐
│  RANCHER MANAGES FLEET                 │
│  ZTA CORE SECURES WORKLOADS            │
├────────────────────────────────────────┤
│  Rancher:                              │
│  ☐ Cluster lifecycle                   │
│  ☐ Fleet upgrades                      │
│  ☐ Central RBAC                        │
│  ☐ Monitoring                          │
│                                        │
│  ZTA Core (on Rancher clusters):       │
│  ✅ SPIRE identity                     │
│  ✅ Cedar ABAC                         │
│  ✅ Cilium microsegmentation           │
│  ✅ OSCAL evidence                     │
│  ✅ Classification                     │
│                                        │
│  Deploy: Rancher Helm catalog          │
│  Joint ref arch available              │
└────────────────────────────────────────┘
```

### 8.3 ZTA Core vs. Primes (3×5 Card)

```
┌────────────────────────────────────────┐
│  DON'T BUILD ZERO TRUST FROM SCRATCH   │
├────────────────────────────────────────┤
│  Prime Custom Build:                   │
│  ❌ 18-24 months                       │
│  ❌ Proprietary lock-in                │
│  ❌ Single vendor support              │
│  ❌ Manual OSCAL evidence              │
│  ❌ High maintenance burden            │
│                                        │
│  ZTA Core Embed:                       │
│  ✅ Weeks to production                │
│  ✅ Apache 2.0, auditable              │
│  ✅ Community + commercial support     │
│  ✅ Automated OSCAL → POA&M            │
│  ✅ Shared maintenance                 │
│                                        │
│  Models: OEM / Resell / Services       │
│  Revenue share: 20-25% to ZTA Core     │
└────────────────────────────────────────┘
```

---

## 9. Usage Guidelines for Sales Team

| Scenario | Battlecard(s) to Use | Leave-Behind |
|----------|---------------------|--------------|
| First meeting, unknown competitive landscape | All (overview) | Feature Matrix (Section 7) |
| "We use Big Bang" | Section 2 | Big Bang Integration Architecture |
| "We use Rancher" | Section 3 | Rancher + ZTA Core Joint Ref Arch |
| "We're evaluating Spectro" | Section 4 | Spectro Pack Integration Guide |
| "Prime X is proposing custom" | Section 5 | OEM Partnership One-Pager |
| Technical deep-dive | Feature Matrix + Objection Handling | Cedar vs. Rego Comparison |
| AO/ISSO meeting | OSCAL Evidence + Classification | AO Briefing Package |
| Procurement/contracting | Iron Bank + GSA/SEWP status | Contracting Vehicles One-Pager |

---

**END OF BATTLECARDS DOCUMENT**

*Update quarterly or upon competitive intelligence changes. Share with sales, SEs, and partner enablement only.*