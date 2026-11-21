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

# D5: Conference Lightning Talk (6 Slides, 10 min)

_Presenter: [Name] · [Date]_

---

# Title

```
ZTA CORE DISTRO
Open-Source Zero Trust for DoD Impact Levels 4/5

CNCF Sandbox Applicant • Apache 2.0
[Presenter] | [Event]
```

---

# The Problem

```
DoD ZTA mandate: 2027. $1.5B+/yr.

400+ programs. No open distribution.
18-month custom integrations. Manual ATO. No cATO.
```

---

# The Solution

```
ZTA Core Distro = SPIRE + Cilium + Cedar + Gatekeeper
                 + Classification + Cross-Domain
                 + OSCAL Evidence Automation

One Helm chart. Apache 2.0. CNCF-native.
```

---

# The Innovation

```
POLICY EVIDENCE COLLECTOR

Live policy state → OSCAL 1.1.3 → NIST 800-53 → POA&M

The first CNCF project generating machine-readable compliance
evidence continuously from Kubernetes CRDs.
```

---

# Traction

```
• v0.1.0 released (Nov 2026)
• [CONFIRM: DoD deployments and status]
• [CONFIRM: community metrics]
• CNCF Sandbox application package prepared
• Iron Bank, FIPS, air-gap targets Q1 2027 (not yet GA)
```

---

# Get Involved

```
CONTRIBUTE. DEPLOY. ADOPT.

github.com/ztacore-distro/ztacore-distro
#ztacore on CNCF Slack
make demo → 5-minute kind cluster demo

Apache 2.0 • Vendor-neutral • TSC governance
```
