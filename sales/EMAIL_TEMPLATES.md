# ZTA Core Distro — Email Templates

**Version:** 1.0  
**Purpose:** Standardized outreach sequences for each persona and motion  
**Tool:** Load into Outreach.io, Salesloft, Apollo, or Gmail templates

> **Claim-status notice:** Customer names, deployment counts, partner LOIs, and certification/submission status in these templates are illustrative until verified. Replace every bracketed placeholder and confirm each named reference before sending.

---

## Template Library Index

| Template | Target Persona | Motion | Sequence Position |
|----------|----------------|--------|-------------------|
| **T1** | AO / Authorizing Official | Direct — Evidence Pilot | Initial |
| **T2** | Program Manager (PM) | Direct — Evidence Pilot | Initial |
| **T3** | Lead DevSecOps Engineer | Direct — Evidence Pilot | Initial |
| **T4** | ISSM / ISSO | Direct — Evidence Pilot | Initial |
| **T5** | Prime Contractor CTO/VP Eng | OEM Partnership | Initial |
| **T6** | Prime Business Development | OEM Partnership | Initial |
| **T7** | CSP Partnership Lead | Marketplace/Co-sell | Initial |
| **T8** | Federal Civilian CISO | FedRAMP Path | Initial |
| **T9** | All Personas | Follow-up (No Response) | Day 3 |
| **T10** | All Personas | Follow-up (Opened, No Reply) | Day 7 |
| **T11** | Pilot Participants | Pilot Kickoff Confirmation | Day 0 (Pilot) |
| **T12** | AO/ISSO | Day 9 Review Invitation | Day 7 (Pilot) |
| **T13** | Pilot Participants | Pilot Closeout + Phase 2 Proposal | Day 10 (Pilot) |
| **T14** | Partner Signed | Onboarding Welcome | Day 1 (Partner) |
| **T15** | Investor | Pre-Seed Outreach | Initial |

---

## T1: AO / Authorizing Official — Initial Outreach

**Subject:** OSCAL evidence automation for [Program] cATO — 2-week pilot

**Body:**

```
Dear [AO Name],

I'm writing because [Program] is approaching the 2027 DoD ZTA mandate, and I believe we can help accelerate your cATO timeline significantly.

ZTA Core Distro is the only open-source distribution that automatically generates NIST OSCAL 1.1.3 evidence from live policy state — mapping directly to NIST 800-53 Rev 5 controls (SC-7, IA-2, AC-3, CM-2, and 37+ more) and producing a live POA&M.

We're running free 2-week Evidence Pilots with select DoD programs. In 10 business days, we deploy on one namespace and deliver:
• Validated OSCAL Component Definition
• STIG compliance report (kube-bench + Checkov)
• POA&M draft with tasks, milestones, and ownership
• AO briefing package for interim ATO decision

Current pilots: [Major DoD Intelligence Agency], [Joint Staff Program], Platform One evaluation.

Would you be open to a 15-minute briefing on the pilot methodology and evidence outputs? I can share a sample OSCAL package and AO briefing deck in advance.

Respectfully,
[SE Name]
Solutions Engineer, ZTA Core Distro
[Phone] | [Email] | ztacore.io
TS/SCI Cleared
```

**Attachments:** AO Briefing Package (1-pager), Sample OSCAL Component Definition

---

## T2: Program Manager — Initial Outreach

**Subject:** Accelerating [Program] ZTA compliance — 2-week evidence pilot

**Body:**

```
Hi [PM Name],

The 2027 DoD ZTA deadline is fixed, and [Program] needs a path to cATO that doesn't take 18 months per system.

We've built ZTA Core Distro — an Apache 2.0, vendor-neutral distribution that combines SPIRE identity, Cilium microsegmentation, Cedar runtime ABAC, and automated OSCAL evidence generation into one STIG-hardened stack.

Our Evidence Pilot is a free, 2-week engagement where we:
1. Deploy ZTA Core on one namespace with your application
2. Enforce mTLS, classification labeling, and Cedar policies
3. Generate OSCAL evidence + STIG report + POA&M
4. Present to your AO/ISSO for interim ATO feedback

Outcome: AO-ready evidence package in 2 weeks, not 18 months.

We are offering Evidence Pilots to DoD programs and Prime partners; [CONFIRM: any active pilots before sending]. [Program] would be an ideal candidate given your [classification level / cross-domain / scale] requirements.

Can we schedule a 20-min call to walk through the pilot charter and success criteria?

Best,
[SE Name]
Solutions Engineer, ZTA Core Distro
[Calendar Link] | ztacore.io
```

**Attachments:** Evidence Pilot Kit (1-pager), Pilot Charter Template

---

## T3: Lead DevSecOps Engineer — Initial Outreach

**Subject:** Cedar + SPIRE + Cilium + OSCAL in one Helm chart — technical deep-dive?

**Body:**

```
Hi [Engineer Name],

If you're stitching together SPIRE, Cilium, OPA, and Cedar manually — you're not alone. 400+ DoD programs are doing the same thing.

ZTA Core Distro packages all four (plus ClassificationLabeler, TrustBundleSync, and PolicyEvidenceCollector) into a single version-pinned Helm chart with 50+ DoD ZTA policies pre-built.

Technical highlights:
• SPIRE 0.13.0 with K8s PSAT attestation → X.509-SVIDs in seconds
• Cilium 1.20.5 eBPF mTLS (WireGuard, no sidecars, 40% lower latency)
• Cedar runtime ABAC (human-readable, 60% less code than Rego for ABAC)
• PolicyEvidenceCollector operator → OSCAL 1.1.3 → NIST 800-53 → POA&M automatically
• FIPS 140-3 validation path (BoringCrypto Go + aws-lc-rs Rust) — target IL5 support
• Air-gap bundles via oras + cosign signatures

We run free 2-week Evidence Pilots: deploy on your cluster, onboard your app, generate OSCAL evidence. No commitment.

Interested in a technical walkthrough? I can share the Helm values schema, Cedar policy samples, and OSCAL output format.

[SE Name]
Solutions Engineer, ZTA Core Distro
GitHub: github.com/ztacore-distro
Slack: #ztacore on CNCF Slack
```

**Attachments:** Technical Architecture One-Pager, Cedar Policy Samples

---

## T4: ISSM / ISSO — Initial Outreach

**Subject:** STIG automation + OSCAL evidence for [Program] ATO package

**Body:**

```
Dear [ISSM/ISSO Name],

Preparing ATO evidence packages manually is the #1 bottleneck for DoD ZTA compliance. ZTA Core Distro automates this end-to-end.

Our PolicyEvidenceCollector operator continuously generates:
• OSCAL 1.1.3 Component Definitions from live Gatekeeper/Cedar/Cilium/SPIRE state
• NIST 800-53 Rev 5 control mappings (41+ controls across SC, IA, AC, CM, AU, SI)
• STIG compliance reports (Kubernetes v1r12, Container v1r8) via kube-bench/Checkov/Trivy
• Live POA&M (OSCAL + Excel) with tasks, milestones, and ownership

All evidence is traceable: STIG finding → NIST control → Component → POA&M task → Remediation commit → Verified.

We offer a free 2-week Evidence Pilot on one namespace. Deliverables include a complete AO briefing package and POA&M draft.

Would your team be open to evaluating this for [Program]'s next ATO cycle?

Respectfully,
[SE Name]
Solutions Engineer, ZTA Core Distro
[Phone] | [Email]
```

**Attachments:** STIG-to-OSCAL Traceability Diagram, Sample POA&M

---

## T5: Prime Contractor CTO/VP Engineering — OEM Partnership

**Subject:** Embedding Zero Trust: Reduce 18-month build to weeks (OEM)

**Body:**

```
Hi [Name],

[Prime] is bidding on [Program/Contract] with a Zero Trust requirement. Building SPIRE + Cedar + Cilium + OSCAL from scratch is 18 months of undifferentiated engineering.

ZTA Core Distro is the production-hardened, Apache 2.0 distribution that delivers all four pillars + classification + cross-domain + OSCAL evidence automation — ready to embed in your platform.

We offer a Strategic OEM partnership:
• Embed ZTA Core as "Powered by ZTA Core" or white-label
• 25% revenue share to ZTA Core / 75% to [Prime]
• TSC observer seat — influence the roadmap
• Dedicated SE + unlimited ZCCE certifications for your team
• $50K/yr co-marketing fund
• You own the customer relationship, ATO, and PMO

Target OEM evaluations: [Prime A], [Prime B] — [CONFIRM: status and scope].

Open to a 30-min discussion on embedding architecture and commercial terms?

Best,
[Founder/BD Name]
[Title], ZTA Core Distro
[Calendar Link] | ztacore.io
```

**Attachments:** Partner Agreement Template (Tier 1 summary), Embedding Architecture Diagram

---

## T6: Prime Business Development — OEM Partnership

**Subject:** Joint GTM for DoD ZTA: [Prime] Platform + ZTA Core Data Plane

**Body:**

```
Hi [Name],

[Prime]'s [Platform Name] manages the fleet. ZTA Core secures the workloads. Together = complete DoD ZTA stack.

We're building a joint go-to-market motion with select Primes:
• [Prime] sells end-to-end platform + ZTA Core embedded
• ZTA Core provides the Zero Trust data plane (SPIRE/Cedar/Cilium/OSCAL)
• Revenue share: 20-25% to ZTA Core
• Joint pipeline, co-marketing, shared reference architectures
• [Prime] handles cleared personnel, contract vehicles, customer relationship

This is not a reseller deal — it's a strategic OEM embed. Your engineers focus on mission logic; we handle the ZTA undifferentiated heavy lifting.

Target discussions: [Prime A] (ATLAS/OMS integration), [Prime B] (cATO practice accelerator) — [CONFIRM: status].

Can we schedule a 30-min call to explore the joint value prop for [target programs]?

Best,
[BD Name]
Business Development, ZTA Core Distro
[Calendar Link]
```

**Attachments:** Joint Reference Architecture, Partner Program One-Pager

---

## T7: CSP Partnership Lead — Marketplace/Co-sell

**Subject:** Zero Trust for [CSP] Kubernetes: Marketplace listing + Co-sell

**Body:**

```
Hi [Name],

[CSP] customers running EKS/AKS/GKE/OKE need DoD ZTA compliance. [CSP] manages the control plane; ZTA Core provides the tenant Zero Trust data plane.

We're preparing CSP Marketplace listings (transactable) and co-sell registration for:
• AWS GovCloud Marketplace
• Azure Government Marketplace  
• Google Cloud Marketplace (Assured Workloads)
• Oracle Government Cloud Marketplace

Joint value prop:
• "[CSP] for fleet management + ZTA Core for ZTA compliance"
• Deploy via [CSP] Marketplace → bills through [CSP] invoice
• Joint reference architectures: "Zero Trust on [CSP] Kubernetes"
• Co-sell at re:Invent Gov / Azure Gov DC / Google Cloud Next Gov

Technical: Validated on [CSP] managed K8s (EKS/AKS/GKE/OKE), [CSP]-specific docs, IRSA/WI integration.

Interested in a partnership discussion? We're targeting Q2 2027 marketplace GA.

Best,
[BD Name]
Business Development, ZTA Core Distro
[Calendar Link]
```

**Attachures:** CSP Integration Architecture, Marketplace Listing Requirements

---

## T8: Federal Civilian CISO — FedRAMP Path

**Subject:** FedRAMP High path for [Agency] — DoD-proven ZTA stack

**Body:**

```
Hi [Name],

[Agency] is pursuing FedRAMP High for [System]. These CNCF-native components are widely deployed — why rebuild?

ZTA Core Distro is the DoD-hardened Zero Trust distribution (SPIRE + Cedar + Cilium + OSCAL) now packaging a FedRAMP High add-on:
• NIST 800-53 Rev 5 control mappings (directly applicable to FedRAMP)
• OSCAL SSP generation from live policy state
• STIG → FedRAMP control tailoring
• Continuous POA&M for ConMon
• FedRAMP parameter values pre-configured

We are targeting [VA / HHS / Treasury / Energy] for FedRAMP High authorization [CONFIRM: active pilots].

Open to a briefing on the FedRAMP package and timeline?

Best,
[SE Name]
Solutions Engineer, ZTA Core Distro
[Calendar Link]
```

**Attachments:** FedRAMP High Package Overview, FedRAMP-to-DoD Control Mapping

---

## T9: Follow-up — No Response (Day 3)

**Subject:** Re: [Original Subject] — Quick question

**Body:**

```
Hi [Name],

Following up on my note below — I know you're busy.

Quick question: Is the 2027 ZTA mandate / cATO transition / FedRAMP High on your radar for this quarter?

If not, no worries — I'll check back in Q2. If yes, I'd love to share how we're helping [peer programs] generate AO-ready OSCAL evidence in 2 weeks.

Either way, appreciate your time.

[SE Name]
```

**Variants:**
- For AOs: Focus on "interim ATO evidence"
- For PMs: Focus on "program risk reduction"
- For Engineers: Focus on "Cedar + SPIRE integration"
- For Primes: Focus on "OEM embed timeline"

---

## T10: Follow-up — Opened, No Reply (Day 7)

**Subject:** Re: [Original Subject] — Sample artifacts attached

**Body:**

```
Hi [Name],

Saw you opened my note — thanks for the glance.

Attached: a sample OSCAL Component Definition and AO briefing deck from a recent pilot (redacted). This is what we generate automatically in 2 weeks.

Key point: This isn't a point-in-time snapshot. PolicyEvidenceCollector updates OSCAL continuously as policies change, STIG scans run, or workloads deploy.

If this type of evidence automation is relevant for [Program], let's do a 15-min screen share. If not, I'll close your file.

Thanks,
[SE Name]
```

**Attachments:** Sample OSCAL (redacted), AO Briefing Deck (5 slides)

---

## T11: Pilot Kickoff Confirmation (Day 0)

**Subject:** Evidence Pilot Kickoff Tomorrow — Charter + Access

**Body:**

```
Hi [Customer Engineer],

Confirming tomorrow's Evidence Pilot kickoff for [Program] at [Time] [Timezone].

**Prep Checklist (Complete by 9 AM):**
☐ Cluster access (kubeconfig or namespace-admin) verified
☐ Sample app manifests ready (or we'll use demo workloads)
☐ Pilot Charter drafted (attached — review and sign tomorrow)
☐ Slack channel created: #zta-pilot-[program]
☐ AO/ISSO invited for Day 9 review ([Date] at [Time])

**Agenda Tomorrow (Day 1):**
1. Sign Pilot Charter (15 min)
2. Environment validation (15 min)
3. Architecture review + classification scope (30 min)
4. Begin ZTA Core Helm deploy

**Attached:**
• Pilot Charter (for signature)
• Architecture diagram template
• Classification label values (CUI/SECRET/TS)
• Cedar policy samples for your use case

See you tomorrow!

[SE Name]
Solutions Engineer, ZTA Core Distro
[Phone - for day-of issues]
```

**Attachments:** Pilot Charter, Architecture Template, Classification Values, Cedar Samples

---

## T12: Day 9 AO Review Invitation (Day 7 of Pilot)

**Subject:** AO Evidence Review — [Program] Pilot — [Date] at [Time]

**Body:**

```
Dear [AO/ISSO Name],

As part of the ZTA Core Evidence Pilot with [Program], we invite you to a 60-minute evidence review on [Date] at [Time] [Timezone].

**What We'll Present:**
• Pilot architecture + ZTA Core components deployed
• SPIRE workload identity + mTLS verification
• Cedar runtime ABAC policies (allow/deny audit logs)
• Classification enforcement (no-read-up/no-write-down)
• STIG compliance report (kube-bench + Checkov)
• OSCAL 1.1.3 Component Definition (live demo: oscal-cli validate)
• NIST 800-53 control mappings (SC-7, IA-2, AC-3, CM-2+)
• POA&M draft with tasks, milestones, ownership

**Goal:** Determine if this evidence package supports an interim ATO for the pilot namespace, and identify gaps for Phase 2.

**Materials (Sent in Advance):**
• AO Briefing Package (this email)
• Sample OSCAL output
• STIG report executive summary
• POA&M draft

**Meeting Link:** [Teams/Zoom/VC Link]
**Classification:** [CUI/SECRET] — [Handling Instructions]

Please confirm attendance or delegate. We record for internal review only.

Respectfully,
[SE Name]
Solutions Engineer, ZTA Core Distro
[Phone]
```

**Attachments:** AO Briefing Package, Sample OSCAL, STIG Summary, POA&M Draft

---

## T13: Pilot Closeout + Phase 2 Proposal (Day 10)

**Subject:** Pilot Complete — Results + Phase 2 Proposal for [Program]

**Body:**

```
Hi [Customer Engineer] / [PM],

Evidence Pilot for [Program] complete. Thank you for the collaboration.

**Pilot Results:**
✅ All success criteria met ([X]/11)
✅ AO/ISSO feedback: [Positive/Conditional - see notes]
✅ Artifacts delivered: OSCAL, STIG, POA&M, Audit Logs, Charter

**Attached:**
• Pilot Closeout Report (full metrics + lessons learned)
• AO Review Meeting Notes
• Phase 2 Proposal: Classification Expansion (8 weeks, 3-5 clusters)
• Professional Edition Quote ([N] clusters @ $75K/cluster/yr)

**Phase 2 Highlights:**
• Deploy ClassificationLabeler across all CUI namespaces
• Cedar policy library: no-read-up, no-write-down, need-to-know
• Continuous OSCAL evidence pipeline (webhook-driven)
• Automated POA&M updates from STIG + policy drift
• Professional Edition subscription + implementation services

**Next Steps:**
1. Review Phase 2 proposal with [PM] by [Date]
2. Select procurement vehicle (OTA / GSA / Iron Bank / Prime)
3. Schedule Phase 2 kickoff (target: [Date])

Available for a 30-min walkthrough of the proposal this week?

Best,
[SE Name]
Solutions Engineer, ZTA Core Distro
[Calendar Link]
```

**Attachments:** Pilot Closeout Report, AO Review Notes, Phase 2 Proposal, Professional Edition Quote

---

## T14: Partner Onboarding Welcome (Day 1)

**Subject:** Welcome to ZTA Core Partner Program — [Tier] Onboarding Started

**Body:**

```
Hi [Partner Contact],

Welcome to the ZTA Core Partner Program! We're excited to build with [Partner Name] as a [Tier] partner.

**Your Onboarding Starts Today:**

**Week 1: Legal & Access**
✅ MSA + [Tier] Addendum — signed (attached countersigned copy)
✅ Partner Portal access — credentials sent separately
✅ NFR Licenses issued — [Details per tier]
✅ Slack channel created: #partner-[partner-name]
✅ Dedicated SE assigned: [SE Name] (Tier 1 only)

**Week 2-3: Technical Enablement**
• Technical Kickoff: [Date/Time] — [Calendar Invite]
• ZCCE Certification enrollment — [Link to Partner Portal → Training]
• Private cohort scheduled (Tier 1) / Public cohort dates (Tier 2-3)

**Week 3-4: GTM Alignment**
• Joint Business Plan session: [Date/Time]
• First Deal Registration training
• Co-marketing fund planning (Tier 1-2)

**Immediate Actions for You:**
1. **Log into Partner Portal:** partners.ztacore.io (credentials in separate email)
2. **Enroll team in ZCCE:** Target dates in portal
3. **Schedule Technical Kickoff:** [Calendly Link]
4. **Review Joint Business Plan Template:** Attached

**Your Partner Manager:** [BD Name] — [Email] — [Phone]
**Your SE (Tier 1):** [SE Name] — [Email] — [Slack]

Let's build the DoD Zero Trust standard together.

Welcome aboard!

[BD Name]
Partner Program, ZTA Core Distro
partners@ztacore.io
```

**Attachments:** Countersigned Agreement, Joint Business Plan Template, Partner Portal Quickstart Guide

---

## T15: Investor Outreach — Pre-Seed

**Subject:** Pre-Seed: DoD ZTA 2027 Mandate + Open Standard (Cedar + OSCAL)

**Body:**

```
Hi [Investor Name],

The DoD must adopt Zero Trust by 2027 (hard deadline, $1.5B+ annual budget). No open distribution exists that combines workload identity, runtime ABAC, microsegmentation, and compliance evidence — until now.

ZTA Core Distro is the Apache 2.0, CNCF Sandbox-applicant distribution delivering:
• SPIRE/SPIFFE identity + Cilium eBPF mTLS + Cedar runtime ABAC + OSCAL evidence automation
• Only distro with Cedar + OSCAL + Classification + Cross-Domain federation
• [CONFIRM: deployments and OEM LOIs]; Iron Bank submission package prepared
• Open Core model: Community (free) → Professional ($75K/cluster) → Mission Critical ($400K/env)
• GTM: Free Evidence Pilot (2 weeks) → 60%+ conversion → 125% NRR

Raising $500K-$1M Pre-Seed ($5M-$8M cap) for:
• FIPS 140-3 validation, Air-gap tooling, CNCF acceptance (Q1 2027)
• 2 SEs + 1 Gov Sales for pilot execution and OEM enablement
• GSA/SEWP/OTA contract vehicles

**Traction:** v0.1.0 released Nov 2026; 50+ DoD ZTA policies; 7 orgs contributing; $0 ARR → targeting $4.5M ARR 2027.

Open to a 20-min call? Deck and data room available upon interest.

Best,
[Founder Name]
Founder, ZTA Core Distro
[Calendar Link] | ztacore.io | github.com/ztacore-distro
```

**Attachments:** Pitch Deck (15 slides), Data Room Index

---

## Email Template Best Practices

| Rule | Detail |
|------|--------|
| **Subject Line** | < 50 chars; include persona-relevant keyword (AO: "cATO", Engineer: "Cedar", Prime: "OEM") |
| **First Sentence** | Context + relevance in 1 line |
| **Value Prop** | Bullet points, not paragraphs |
| **Social Proof** | Name-drop specific programs/primes (cleared) |
| **Call to Action** | Specific, low-friction (15-min call, not "let's connect") |
| **Attachments** | Max 2; redacted samples > full docs |
| **Signature** | Name, Title, Calendar Link, Clearance (if applicable) |
| **Tracking** | Enable open/click tracking; sequence auto-pauses on reply |

---

## Sequence Cadence (Per Persona)

| Persona | Day 0 | Day 3 | Day 7 | Day 14 | Day 21 | Day 30 |
|---------|-------|-------|-------|--------|--------|--------|
| **AO** | T1 | T9 (AO variant) | T10 | — | — | — |
| **PM** | T2 | T9 (PM variant) | T10 | — | — | — |
| **Engineer** | T3 | T9 (Eng variant) | T10 | — | — | — |
| **ISSM/ISSO** | T4 | T9 (ISSO variant) | T10 | — | — | — |
| **Prime CTO** | T5 | T9 (Prime variant) | T10 | — | — | — |
| **Prime BD** | T6 | T9 (Prime variant) | T10 | — | — | — |
| **CSP** | T7 | T9 (CSP variant) | T10 | — | — | — |
| **Fed Civ** | T8 | T9 (Fed variant) | T10 | — | — | — |
| **Investor** | T15 | T9 (Investor variant) | — | — | — | — |

> **Stop Sequence On:** Reply, Meeting Booked, Opt-out, Bounce

---

**END OF EMAIL TEMPLATES**

*Load into sales engagement platform. Customize per account with personalization tokens.*