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

# ONE-PAGER 5: Pricing & Editions (For Procurement, Contracting, Budget Holders)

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
│  │  OK Full distro: SPIRE, Cilium, Gatekeeper, Cedar, 3 operators    │  │
│  │  OK All 50+ DoD ZTA policies (Cedar + Rego)                        │  │
│  │  OK Helm charts, ztactl CLI, kind demo environment                 │  │
│  │  OK OSCAL evidence (batch), STIG scanning, NIST 800-53 mappings    │  │
│  │  OK Community support: GitHub Issues, Discussions, Slack           │  │
│  │  XX FIPS 140-3 validated images                                     │  │
│  │  XX Air-gap distribution tooling                                    │  │
│  │  XX Cedar Language Server (VS Code/IDE)                            │  │
│  │  XX Iron Bank sync & maintenance                                    │  │
│  │  XX Hardened images (distroless, signed, SBOM)                     │  │
│  │  XX SLA-backed support                                              │  │
│  │  XX Continuous OSCAL refresh + POA&M automation                    │  │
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
│  │  OK FIPS 140-3 validated images (IL5 requirement)                  │  │
│  │  OK Air-gap distribution tooling (oras bundles)                    │  │
│  │  OK Cedar Language Server (VS Code/IDE plugin)                     │  │
│  │  OK Iron Bank sync & maintenance (we maintain IB copies)           │  │
│  │  OK Hardened images (distroless, signed, SBOM, SLSA L3)            │  │
│  │  OK SLA-backed support: 9×5, 4hr Sev1 response                     │  │
│  │  OK Continuous OSCAL refresh + POA&M automation                    │  │
│  │  OK Dedicated Slack channel + quarterly roadmap reviews            │  │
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
│  │  OK 24/7/365 cleared engineer support (IL5/SCIF)                   │  │
│  │  OK Co-located deployment support                                  │  │
│  │  OK Custom policy development included (up to 40 hrs/qtr)         │  │
│  │  OK ATO/cATO package preparation & AO liaison                     │  │
│  │  OK Source code escrow                                             │  │
│  │  OK TSC observer seat option (roadmap influence)                  │  │
│  │  ────────────────────────────────────────────────────────────────  │  │
│  │  IDEAL FOR: Production IL5, SCIF, cATO, Mission-critical systems  │  │
│  └─────────────────────────────────────────────────────────────────────┘  │
│                                                                             │
│  [] PROFESSIONAL SERVICES (All Editions)                                  │
│  ───────────────────────────────────                                      │
│  • Evidence Pilot (2 weeks): Free (Prof+) / $25K (Community)            │
│  • Implementation: T&M $300/hr (2-6 weeks)                              │
│  • Cedar Policy Authoring: T&M $350/hr (1-4 weeks)                      │
│  • ATO/cATO Package Prep: Fixed $50K-$150K (4-12 weeks)                │
│  • ZCCE Training: $2,500/seat/level (8-24 hrs)                         │
│                                                                             │
│  == PROCUREMENT VEHICLES                                                  │
│  ───────────────────────                                                  │
│  OK OTA (NSTXL, AFWERX, DIU) — 2-3 months (FASTEST)                     │
│  OK Iron Bank Direct — Q1 2027                                           │
│  <> GSA MAS / NASA SEWP VI — Application Q1 2027                        │
│  <> CSP Marketplace (AWS Gov, Azure Gov, GCP Assured) — Q2 2027         │
│                                                                             │
│  ──────────────────────────────────────────────────────────────────────── │
│  REQUEST QUOTE: sales@ztacore.io  •  Volume/Gov discounts available     │
│  Licensing: License file (`ztacore-license.yaml`) validated at startup  │
└─────────────────────────────────────────────────────────────────────────────┘
```
