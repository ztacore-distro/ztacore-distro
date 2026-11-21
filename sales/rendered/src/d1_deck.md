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

# D1: Executive Briefing — DoD Programs (10 Slides, 20 min)

_Presenter: [Name] · [Date]_

---

# Title

```
ZTA CORE DISTRO
The Open Standard for DoD Zero Trust

[Program Name] Executive Briefing
[Date]

Presenter: [Name, Title, Clearance]
```

---

# The Mandate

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

---

# The Solution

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

---

# Unique Differentiators

```
WHY ZTA CORE IS DIFFERENT

Feature                    ZTA Core   Big Bang   Rancher   Spectro
────────────────────────────────────────────────────────────────────
Cedar runtime ABAC            OK         XX         XX         XX
OSCAL evidence automation     OK         !!         XX         XX
Classification labeling      OK         XX         XX         XX
Cross-domain federation       OK         !!         XX         !!
Cilium eBPF mTLS              OK         !!         OK         OK
Apache 2.0 / vendor-neutral   OK         XX         XX         XX
cATO evidence pipeline        OK         XX         XX         XX

We COMPLEMENT Big Bang/Rancher/Spectro — not replace them.
```

---

# Evidence Automation (The Killer Feature)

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

---

# Proven in Production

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

---

# Evidence Pilot — Free 2-Week Engagement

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

---

# Success Criteria

```
PILOT MUST-HAVES

OK 100% components healthy
OK 100% workloads with SPIFFE IDs
OK 100% tier-to-tier mTLS
OK ≥3 STIG violations blocked at admission
OK ≥5 Cedar allow/deny decisions logged
OK Zero Critical STIG findings
OK OSCAL passes schema validation
OK ≥4 NIST 800-53 controls mapped
OK AO confirms evidence usable for interim ATO
```

---

# Phased Adoption Path

```
EVIDENCE PILOT → PROFESSIONAL → MISSION CRITICAL

PHASE 1 (2 weeks): Evidence Pilot — Free
  1 namespace, 1 app, 1 classification → OSCAL + STIG + POA&M

PHASE 2 (8 weeks): Classification Expansion — $225K-$375K ARR
  All CUI workloads, 3-5 clusters, continuous evidence pipeline

PHASE 3 (6-12 months): Cross-Domain/IL5 — $400K+/env ARR
  NIPR↔SIPR federation, FIPS, air-gap, cleared 24/7 support, cATO
```

---

# Call to Action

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
