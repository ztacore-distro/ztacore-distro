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

# D3: AO/ISSO Evidence Review (8 Slides, 20 min)

_Presenter: [Name] · [Date]_

---

# Title

```
ZTA CORE DISTRO — EVIDENCE REVIEW
[Program Name] — [Classification] — [Date]

Purpose: Demonstrate evidence package supports interim ATO / cATO
Presenter: [SE Name]
```

---

# Bottom Line Up Front

```
EVIDENCE PACKAGE READY FOR REVIEW

• OSCAL 1.1.3 Component Definition — validated
• 41+ NIST 800-53 Rev 5 controls mapped
• STIG reports — Kubernetes v1r12 + Container v1r8
• Live POA&M — tasks, milestones, ownership
• Fully traceable: STIG → Control → Component → POA&M → Remediation

ASK: Confirm evidence supports interim ATO for pilot namespace
```

---

# Architecture & Scope

```
PILOT ENVIRONMENT

Namespace: [namespace]
Classification: [CUI/SECRET]
Application: [App Name — 3-tier]
Components deployed: SPIRE, Cilium, Cedar, Gatekeeper, ClassificationLabeler

[Architecture Diagram]
```

---

# Identity & Encryption

```
WORKLOAD IDENTITY + mTLS VERIFICATION

OK All workloads have SPIFFE IDs
   Verify: spire-agent api fetch x509svid

OK All tier-to-tier traffic mTLS encrypted
   Verify: cilium connectivity test

OK Certificate rotation active (1hr TTL)
OK FIPS mode validated (if IL5)
```

---

# Policy Enforcement

```
ADMISSION + RUNTIME + CLASSIFICATION

Gatekeeper (Admission):
  OK STIG baseline constraints active
  OK 3+ test violations blocked at deploy

Cedar (Runtime):
  OK 5+ allow/deny decisions logged (show audit log)
  OK Human-readable policy syntax (show policy file)

Classification:
  OK All resources labeled (CUI/SECRET/TS)
  OK No-read-up/no-write-down enforced
```

---

# OSCAL Evidence

```
OSCAL 1.1.3 COMPONENT DEFINITION

Demonstration:
  $ oscal-cli validate dist/evidence/oscal-component-definition.json
  OK Valid

Control Coverage:
  SC: 8 controls | IA: 7 controls | AC: 12 controls
  CM: 7 controls | AU: 4 controls | SI: 3 controls

Generated from LIVE Kubernetes state — not a static document.
```

---

# STIG + POA&M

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

---

# Determination & Next Steps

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
