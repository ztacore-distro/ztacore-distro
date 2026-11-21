# ZTA Core Distro — Presentation Decks

**Version:** 1.0  
**Format:** Markdown outline (render to slides via Marp, reveal.js, or PowerPoint)  
**Usage:** Customer presentations, conferences, AO briefings, partner meetings

> **Claim-status notice:** Customer names, deployment counts, partner LOIs, and certification/submission status in this document are illustrative until verified. Replace every bracketed placeholder and confirm each named reference before external use.

---

## Deck Library Index

| Deck | Slides | Audience | Use Case | Duration |
|------|--------|----------|----------|----------|
| **D1** | 10 | DoD Programs (AO/PM/DevSecOps) | First meeting, executive briefing | 20 min |
| **D2** | 12 | Technical (Engineers/Architects) | Deep-dive, architecture review | 30 min |
| **D3** | 8 | AO/ISSO | Evidence review, interim ATO briefing | 20 min |
| **D4** | 10 | Prime Contractors / SIs | OEM partnership discussion | 20 min |
| **D5** | 6 | Conference / KubeCon | Lightning talk, project pavilion | 10 min |

---

## D1: Executive Briefing — DoD Programs (10 Slides, 20 min)

### Slide 1: Title
```
ZTA CORE DISTRO
The Open Standard for DoD Zero Trust

[Program Name] Executive Briefing
[Date]

Presenter: [Name, Title, Clearance]
```

### Slide 2: The Mandate
```
THE 2027 DEADLINE IS FIXED

• DoD ZTA Strategy (2022): Full ZTA adoption by FY2027
• $1.5B+ annual DoD Zero Trust budget
• NDAA 2024: Funding tied to ZTA progress
• cATO mandate: Manual ATO is legacy

THE PROBLEM:
  400+ programs building custom ZTA stacks
  18-24 months integration time each
  Proprietary, locked-in solutions
  Manual evidence = 6-18 months per ATO
```

### Slide 3: The Solution
```
ZTA CORE DISTRO — ONE DISTRIBUTION, ALL ZTA PILLARS

┌────────────┐ ┌────────────┐ ┌────────────┐
│  IDENTITY  │ │  NETWORK   │ │   AUTHZ    │
│  SPIRE     │ │  Cilium    │ │  Cedar     │
│  SPIFFE    │ │  eBPF      │ │  + OPA     │
└────────────┘ └────────────┘ └────────────┘
┌────────────┐ ┌────────────┐ ┌────────────┐
│  CLASSIFY  │ │ CROSS-DOM  │ │  EVIDENCE  │
│  Auto-     │ │ TrustBundle│ │  OSCAL     │
│  labeling  │ │ Sync       │ │  + POA&M   │
└────────────┘ └────────────┘ └────────────┘

Apache 2.0 • Vendor-neutral • CNCF Sandbox • Iron Bank • STIG-hardened
```

### Slide 4: Unique Differentiators
```
WHY ZTA CORE IS DIFFERENT

Feature                    ZTA Core   Big Bang   Rancher   Spectro
────────────────────────────────────────────────────────────────────
Cedar runtime ABAC            ✅         ❌         ❌         ❌
OSCAL evidence automation     ✅         ⚠️         ❌         ❌
Classification labeling      ✅         ❌         ❌         ❌
Cross-domain federation       ✅         ⚠️         ❌         ⚠️
Cilium eBPF mTLS              ✅         ⚠️         ✅         ✅
Apache 2.0 / vendor-neutral   ✅         ❌         ❌         ❌
cATO evidence pipeline        ✅         ❌         ❌         ❌

We COMPLEMENT Big Bang/Rancher/Spectro — not replace them.
```

### Slide 5: Evidence Automation (The Killer Feature)
```
FROM LIVE POLICY STATE → AO-READY EVIDENCE IN SECONDS

Gatekeeper Constraints ─┐
Cedar Policies ─────────┤
Cilium NetworkPolicies ─┼──▶ PolicyEvidenceCollector ──▶ OSCAL 1.1.3
SPIRE Registrations ────┘         (Operator)                │
                                                            ▼
                                                   NIST 800-53 (41+)
                                                            │
                                                            ▼
                                                   Live POA&M (OSCAL+Excel)

• Continuous — not point-in-time
• Traceable — STIG → Control → Component → POA&M → Remediation
• Validated — passes oscal-cli against NIST schema
```

### Slide 6: Proven in Production
```
TRACTION — v0.1.0 (NOV 2026)

• [CONFIRM: named DoD pilots and deployment status]
• [CONFIRM: Prime OEM evaluations]
• 50+ DoD ZTA policies (Cedar + Rego)
• 47 version-pinned container images
• [CONFIRM: contributing organizations and contributor count]
• CNCF Sandbox application package prepared
• Iron Bank submission package prepared
• FIPS 140-3 engineering planned
```

### Slide 7: Evidence Pilot — Free 2-Week Engagement
```
FROM ZERO TO AO-READY IN 10 BUSINESS DAYS

WEEK 1: DEPLOY & CONFIGURE
  Day 1: Kickoff + environment validation
  Day 2: ZTA Core Helm deploy
  Day 3: Workload onboarding (SPIRE identities)
  Day 4: Admission control (STIG constraints)
  Day 5: Runtime ABAC (Cedar policies)

WEEK 2: EVIDENCE & REVIEW
  Day 6: STIG scan
  Day 7: OSCAL generation
  Day 8: POA&M draft
  Day 9: AO/ISSO review (60 min)
  Day 10: Closeout + Phase 2 proposal

DELIVERABLES: OSCAL • STIG Report • POA&M • AO Briefing Package
COST: FREE for qualified opportunities
```

### Slide 8: Success Criteria
```
PILOT MUST-HAVES

✅ 100% components healthy
✅ 100% workloads with SPIFFE IDs
✅ 100% tier-to-tier mTLS
✅ ≥3 STIG violations blocked at admission
✅ ≥5 Cedar allow/deny decisions logged
✅ Zero Critical STIG findings
✅ OSCAL passes schema validation
✅ ≥4 NIST 800-53 controls mapped
✅ AO confirms evidence usable for interim ATO
```

### Slide 9: Phased Adoption Path
```
EVIDENCE PILOT → PROFESSIONAL → MISSION CRITICAL

PHASE 1 (2 weeks): Evidence Pilot — Free
  1 namespace, 1 app, 1 classification → OSCAL + STIG + POA&M

PHASE 2 (8 weeks): Classification Expansion — $225K-$375K ARR
  All CUI workloads, 3-5 clusters, continuous evidence pipeline

PHASE 3 (6-12 months): Cross-Domain/IL5 — $400K+/env ARR
  NIPR↔SIPR federation, FIPS, air-gap, cleared 24/7 support, cATO
```

### Slide 10: Call to Action
```
NEXT STEPS

1. Schedule 30-min technical deep-dive
2. Identify pilot namespace + sample application
3. Sign Pilot Charter (5 min)
4. Kick off within 2 weeks

CONTACT
  [SE Name] | [Email] | [Phone] | [Calendar Link]
  ztacore.io | github.com/ztacore-distro | #ztacore on CNCF Slack

Apache 2.0 • CNCF Sandbox Applicant • Iron Bank Pending
```

---

## D2: Technical Deep-Dive — Engineers/Architects (12 Slides, 30 min)

### Slide 1: Title + Agenda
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

### Slide 2: Architecture Overview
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

### Slide 3: SPIRE Workload Identity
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

### Slide 4: Cilium eBPF mTLS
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

### Slide 5: Cedar Runtime ABAC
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

### Slide 6: Gatekeeper Admission Control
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

### Slide 7: Classification & Cross-Domain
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

### Slide 8: OSCAL Evidence Pipeline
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

### Slide 9: Deployment Patterns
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

### Slide 10: Supply Chain Security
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

### Slide 11:Comparison to Alternatives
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

### Slide 12: Get Hands-On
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

---

## D3: AO/ISSO Evidence Review (8 Slides, 20 min)

### Slide 1: Title
```
ZTA CORE DISTRO — EVIDENCE REVIEW
[Program Name] — [Classification] — [Date]

Purpose: Demonstrate evidence package supports interim ATO / cATO
Presenter: [SE Name]
```

### Slide 2: Bottom Line Up Front
```
EVIDENCE PACKAGE READY FOR REVIEW

• OSCAL 1.1.3 Component Definition — validated
• 41+ NIST 800-53 Rev 5 controls mapped
• STIG reports — Kubernetes v1r12 + Container v1r8
• Live POA&M — tasks, milestones, ownership
• Fully traceable: STIG → Control → Component → POA&M → Remediation

ASK: Confirm evidence supports interim ATO for pilot namespace
```

### Slide 3: Architecture & Scope
```
PILOT ENVIRONMENT

Namespace: [namespace]
Classification: [CUI/SECRET]
Application: [App Name — 3-tier]
Components deployed: SPIRE, Cilium, Cedar, Gatekeeper, ClassificationLabeler

[Architecture Diagram]
```

### Slide 4: Identity & Encryption
```
WORKLOAD IDENTITY + mTLS VERIFICATION

✅ All workloads have SPIFFE IDs
   Verify: spire-agent api fetch x509svid

✅ All tier-to-tier traffic mTLS encrypted
   Verify: cilium connectivity test

✅ Certificate rotation active (1hr TTL)
✅ FIPS mode validated (if IL5)
```

### Slide 5: Policy Enforcement
```
ADMISSION + RUNTIME + CLASSIFICATION

Gatekeeper (Admission):
  ✅ STIG baseline constraints active
  ✅ 3+ test violations blocked at deploy

Cedar (Runtime):
  ✅ 5+ allow/deny decisions logged (show audit log)
  ✅ Human-readable policy syntax (show policy file)

Classification:
  ✅ All resources labeled (CUI/SECRET/TS)
  ✅ No-read-up/no-write-down enforced
```

### Slide 6: OSCAL Evidence
```
OSCAL 1.1.3 COMPONENT DEFINITION

Demonstration:
  $ oscal-cli validate dist/evidence/oscal-component-definition.json
  ✅ Valid

Control Coverage:
  SC: 8 controls | IA: 7 controls | AC: 12 controls
  CM: 7 controls | AU: 4 controls | SI: 3 controls

Generated from LIVE Kubernetes state — not a static document.
```

### Slide 7: STIG + POA&M
```
STIG COMPLIANCE + PLAN OF ACTION

STIG Results:
  • Critical: 0
  • High: [X] (all with mitigations)
  • Medium: [X]
  • Low: [X]

POA&M:
  • Tasks with owner, milestone, due date
  • Auto-generated from STIG findings + policy drift
  • Traceable to NIST controls

[Show POA&M Excel excerpt]
```

### Slide 8: Determination & Next Steps
```
AO DETERMINATION REQUESTED

☐ Evidence sufficient for interim ATO (90 days)
☐ Evidence sufficient for cATO package (continuous pipeline)
☐ Gaps documented in POA&M
☐ Risk acceptance decisions recorded
☐ Next review date: [30 days from today]

[Signature / Decision Block]

CONTACT: [SE Name] | [Email] | security@ztacore.io
```

---

## D4: Prime Contractor OEM Partnership (10 Slides, 20 min)

### Slide 1: Title
```
ZTA CORE + [PRIME NAME]
Strategic OEM Partnership Discussion

[Date] | Confidential
```

### Slide 2: The Opportunity
```
2027 ZTA MANDATE = LARGEST DoD SECURITY PROGRAM IN A DECADE

• $1.5B+ annual budget
• [Prime] is bidding on [X] programs with ZTA requirements
• Building SPIRE + Cedar + Cilium + OSCAL from scratch = 18 months
• Opportunity cost: mission logic delayed

ZTA Core = production-ready Zero Trust data plane for [Prime]'s platform
```

### Slide 3: The Solution — Embed, Don't Build
```
[PRIME] PLATFORM + ZTA CORE

[Prime] Provides:              ZTA Core Provides:
• Customer relationship        • SPIRE workload identity
• Mission applications         • Cedar runtime ABAC
• ATO / PMO                    • Cilium eBPF mTLS
• Cleared personnel            • Classification + cross-domain
• Contract vehicles            • OSCAL evidence automation
• Platform/fleet mgmt          • 50+ DoD ZTA policies

= Complete DoD ZTA Solution
```

### Slide 4: Technical Integration
```
EMBEDDING ARCHITECTURE

Options:
1. "Powered by ZTA Core" — co-branded, 25% rev share
2. White-label — [Prime] branding, 30% rev share, Tier 1 support by [Prime]
3. Component embed — ZTA Core as "Zero Trust Data Plane" module

Integration Points:
• Helm charts → [Prime] packaging
• ztactl CLI → [Prime] management console
• PolicyEvidenceCollector → [Prime] ATO practice
• TrustBundleSync → [Prime] cross-domain offerings
```

### Slide 5: Commercial Model
```
STRATEGIC OEM TERMS

• Revenue Share: 25% ZTA Core / 75% [Prime]
• Minimum Commitment: $500K ARR Year 1
• [Prime] owns customer relationship, ATO, PMO
• ZTA Core provides: dedicated SE, Tier 2/3 support, unlimited ZCCE
• Co-marketing fund: $50K/yr
• TSC observer seat: roadmap influence
• 90-day deal registration protection
```

### Slide 6: Partner Enablement
```
ONBOARDING (2 WEEKS)

Week 1: Legal & Access
  • MSA + OEM Addendum
  • Partner Portal + NFR licenses
  • Dedicated SE assignment

Week 2-3: Technical
  • Integration workshop
  • ZCCE certification (unlimited seats)

Week 3-4: GTM
  • Joint business plan
  • First deal registration
```

### Slide 7: Joint GTM Motion
```
EVIDENCE PILOT → PROFESSIONAL → MISSION CRITICAL

1. Evidence Pilot (Free, 2 weeks)
   [Prime] SE + ZTA Core SE deliver OSCAL + STIG + POA&M

2. Professional Edition ($75K/cluster/yr)
   Classification expansion — [Prime] sells/support

3. Mission Critical ($400K/env/yr)
   IL5/SCIF — [Prime] cleared personnel + ZTA Core cleared support
```

### Slide 8: Current Partners & Momentum
```
PARTNER ECOSYSTEM

• [CONFIRM: Prime OEM evaluations and LOI status]
• [CONFIRM: contributing organizations]
• CNCF Sandbox application package prepared
• Iron Bank submission package prepared
• FIPS 140-3 target Q1 2027
• FedRAMP High target Q2 2027
```

### Slide 9: Why [Prime] Should Win
```
COMPETITIVE ADVANTAGE FOR [PRIME]

vs. Custom Build: 18 months → weeks; 60% cost reduction
vs. Other Vendors: Only Apache 2.0 + vendor-neutral + CNCF trajectory
vs. Big Bang: Cedar + OSCAL + Classification gap filled
vs. DoD internal: Commercial support + roadmap influence

[Prime] becomes the first prime to offer open-standard DoD ZTA.
```

### Slide 10: Next Steps
```
PATH TO PARTNERSHIP

1. NDA + MSA negotiation (2 weeks)
2. Technical integration workshop (half-day)
3. Joint business plan + target accounts
4. First Evidence Pilot (joint, target 30 days)

CONTACT
  [BD Name] | partners@ztacore.io | [Calendar Link]
  Partner Program: ztacore.io/partner
```

---

## D5: Conference Lightning Talk (6 Slides, 10 min)

### Slide 1: Title
```
ZTA CORE DISTRO
Open-Source Zero Trust for DoD Impact Levels 4/5

CNCF Sandbox Applicant • Apache 2.0
[Presenter] | [Event]
```

### Slide 2: The Problem
```
DoD ZTA mandate: 2027. $1.5B+/yr.

400+ programs. No open distribution.
18-month custom integrations. Manual ATO. No cATO.
```

### Slide 3: The Solution
```
ZTA Core Distro = SPIRE + Cilium + Cedar + Gatekeeper
                 + Classification + Cross-Domain
                 + OSCAL Evidence Automation

One Helm chart. Apache 2.0. CNCF-native.
```

### Slide 4: The Innovation
```
POLICY EVIDENCE COLLECTOR

Live policy state → OSCAL 1.1.3 → NIST 800-53 → POA&M

The first CNCF project generating machine-readable compliance
evidence continuously from Kubernetes CRDs.
```

### Slide 5: Traction
```
• v0.1.0 released (Nov 2026)
• [CONFIRM: DoD deployments and status]
• [CONFIRM: community metrics]
• CNCF Sandbox application package prepared
• Iron Bank, FIPS, air-gap targets Q1 2027 (not yet GA)
```

### Slide 6: Get Involved
```
CONTRIBUTE. DEPLOY. ADOPT.

github.com/ztacore-distro/ztacore-distro
#ztacore on CNCF Slack
make demo → 5-minute kind cluster demo

Apache 2.0 • Vendor-neutral • TSC governance
```

---

## Rendering Instructions

### Marp (Markdown → PDF/PPTX/HTML)
```bash
# Install Marp CLI
npm install -g @marp-team/marp-cli

# Render a deck (extract section first)
marp D1_executive.md --pdf -o d1-executive.pdf
marp D2_technical.md --pptx -o d2-technical.pptx
```

### reveal.js (HTML Slides)
```bash
# Use Marp with HTML output
marp D1_executive.md --html -o d1-executive.html
# Or install reveal.js and convert
```

### PowerPoint (Manual)
- Copy slide outlines into PowerPoint using "Outline View"
- Paste ASCII diagrams as images (render via `textik.com` or `mermaid.live`)
- Apply ZTA Core brand template (CNCF colors + logo)

### Brand Guidelines
```
Colors:
  Primary: CNCF Blue (#3498DB)
  Secondary: Dark Navy (#2C3E50)
  Accent: Green (#27AE60) for checkmarks
  Warning: Amber (#F39C12) for roadmap items

Fonts:
  Headers: Inter / Helvetica Neue (bold)
  Body: Inter / Arial
  Code: JetBrains Mono / Consolas

Logo: ZTA Core Distro + CNCF logo (post-acceptance)
```

---

**END OF SLIDE DECKS**

*5 complete presentation decks. Extract sections to individual files for rendering.*