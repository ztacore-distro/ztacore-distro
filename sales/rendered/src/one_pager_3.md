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

# ONE-PAGER 3: Evidence Pilot (For DevSecOps, ISSOs, Compliance Leads)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    EVIDENCE PILOT: FROM ZERO TO AO-READY IN 2 WEEKS        │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  >> WHAT IS THE EVIDENCE PILOT?                                            │
│  A standardized, free 2-week engagement where we deploy ZTA Core on       │
│  ONE namespace with YOUR application and generate:                         │
│  OK OSCAL 1.1.3 Component Definition                                        │
│  OK STIG Compliance Report (SARIF + HTML)                                  │
│  OK NIST 800-53 Rev 5 Control Mappings                                     │
│  OK POA&M Draft (OSCAL + Excel)                                            │
│  OK AO Briefing Package                                                     │
│                                                                             │
│  -- WEEK 1: DEPLOY & CONFIGURE                                              │
│  ────────────────────────────                                              │
│  Day 1  │ Kickoff + Environment Validation    │ Signed Pilot Charter      │
│  Day 2  │ ZTA Core Deploy (Helm)              │ All pods Ready            │
│  Day 3  │ Workload Onboarding (SPIRE/SVIDs)   │ mTLS between tiers        │
│  Day 4  │ Admission Control (Gatekeeper)      │ STIG + Classif. policies  │
│  Day 5  │ Runtime ABAC (Cedar policies)       │ Allow/deny logged         │
│                                                                             │
│  -- WEEK 2: EVIDENCE & REVIEW                                               │
│  ────────────────────────────                                              │
│  Day 6  │ STIG Scan                           │ SARIF + HTML report       │
│  Day 7  │ OSCAL Evidence Generation           │ Valid OSCAL 1.1.3 JSON    │
│  Day 8  │ POA&M Draft                         │ Tasks + milestones + owner│
│  Day 9  │ AO/ISSO Review (60 min)             │ Feedback + gaps documented│
│  Day 10 │ Closeout + Phase 2 Proposal         │ Professional Edition quote │
│                                                                             │
│   SUCCESS CRITERIA (All Must Pass)                                        │
│  ─────────────────────────────────                                          │
│  OK 100% ZTA Core components healthy                                       │
│  OK 100% workloads have SPIFFE IDs                                         │
│  OK 100% tier-to-tier traffic mTLS encrypted                               │
│  OK ≥3 STIG admission violations blocked                                    │
│  OK ≥5 Cedar allow/deny decisions logged                                    │
│  OK Zero Critical STIG findings; High ≤2 (with mitigation)                 │
│  OK OSCAL passes schema validation                                         │
│  OK Maps to ≥4 NIST 800-53 controls (SC-7, IA-2, AC-3, CM-2)              │
│  OK AO/ISSO confirms evidence usable for interim ATO                       │
│                                                                             │
│  [] WHAT YOU PROVIDE                                                        │
│  ─────────────────                                                          │
│  • Kubernetes cluster (v1.28+) with namespace-admin access                │
│  • Sample application (2-3 tier) — or use our demo workloads              │
│  • 1 engineer for 2 weeks (2-4 hrs/day)                                    │
│  • AO/ISSO availability for Day 9 review (60 min)                         │
│                                                                             │
│  $$ COST: FREE for qualified opportunities (Professional+ path)           │
│                                                                             │
│  ^^ TYPICAL OUTCOMES                                                        │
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
