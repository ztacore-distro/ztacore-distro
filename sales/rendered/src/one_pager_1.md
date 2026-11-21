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

# ONE-PAGER 1: Executive Summary (For AOs, PMs, Senior Leaders)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    ZTA CORE DISTRO                                          │
│         The Open Standard for DoD Zero Trust                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  >> THE MANDATE                                                             │
│  DoD must achieve Zero Trust Architecture by FY2027 (DoD ZTA RA v2.0).     │
│  $1.5B+ annual budget. No optional path. Hard deadline.                    │
│                                                                             │
│  // THE GAP                                                                 │
│  400+ programs building custom ZTA stacks. 18-24 months each.              │
│  Proprietary. Locked-in. Manual ATO evidence. No cATO capability.          │
│                                                                             │
│  OK THE SOLUTION: ZTA CORE DISTRO                                           │
│  ─────────────────────────────────                                          │
│  Single, version-pinned, Apache 2.0 distribution combining:                │
│                                                                             │
│  ┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐              │
│  │ [] IDENTITY     │ │ [] NETWORK      │ │ == AUTHZ        │              │
│  │ SPIRE/SPIFFE    │ │ Cilium eBPF     │ │ Cedar + OPA     │              │
│  │ X.509-SVIDs     │ │ WireGuard mTLS  │ │ Runtime ABAC    │              │
│  │ Cross-domain    │ │ L3/L4/L7 policy │ │ Admission ctrl  │              │
│  └─────────────────┘ └─────────────────┘ └─────────────────┘              │
│                                                                             │
│  ┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐              │
│  │ [] CLASSIFY     │ │ <> FEDERATE     │ │ ## EVIDENCE     │              │
│  │ Auto-labeling   │ │ TrustBundleSync │ │ PolicyEvidence  │              │
│  │ CUI/SECRET/TS   │ │ NIPR ↔ SIPR     │ │ Collector       │              │
│  │ No-read-up      │ │ Automated       │ │ OSCAL 1.1.3     │              │
│  └─────────────────┘ └─────────────────┘ └─────────────────┘              │
│                                                                             │
│  ** KEY DIFFERENTIATORS                                                    │
│  ─────────────────────                                                     │
│  OK Only distro with Cedar runtime ABAC + OSCAL evidence automation       │
│  OK Only distro with classification labeling + cross-domain federation    │
│  OK Apache 2.0, vendor-neutral, CNCF Sandbox trajectory                  │
│  OK STIG-hardened; Iron Bank package prepared; FIPS 140-3 in progress    │
│  OK cATO-ready: continuous OSCAL → POA&M pipeline                        │
│                                                                             │
│  ^^ VALIDATION TARGETS — VERIFY BEFORE USE                                │
│  ────────────────────────────────────                                     │
│  • [CONFIRM: DoD deployments and status]                                  │
│  • [CONFIRM: Prime OEM evaluations]                                       │
│  • 50+ DoD ZTA policies (Cedar + Rego)                                    │
│  • OSCAL evidence generation working end-to-end                          │
│                                                                             │
│  -> GET STARTED: EVIDENCE PILOT (2 WEEKS, FREE)                          │
│  ────────────────────────────────────────────                             │
│  Deploy on one namespace → Generate OSCAL + STIG + POA&M → AO Review     │
│  60%+ convert to Professional Edition ($75K/cluster/yr)                  │
│                                                                             │
│  ──────────────────────────────────────────────────────────────────────── │
│  ztacore.io  •  github.com/ztacore-distro  •  sales@ztacore.io           │
│  Apache 2.0  •  CNCF Sandbox Applicant  •  Iron Bank Pending             │
└─────────────────────────────────────────────────────────────────────────────┘
```
