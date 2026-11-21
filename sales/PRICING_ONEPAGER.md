# ZTA Core Distro — Pricing & Packaging One-Pager

**Version:** 1.0  
**Classification:** Sales Confidential  
**Effective:** Q1 2027 (GA)

> **Claim-status notice:** Certification, submission, and support commitments below are planned unless explicitly stated otherwise. Confirm status before sending externally.

---

## At a Glance

| Edition | Target | Pricing Model | Key Differentiator |
|---------|--------|---------------|-------------------|
| **Community** | Dev, PoC, Non-prod, Learning | **Free (Apache 2.0)** | Full distro, no feature limits |
| **Professional** | Production IL4, cATO path | **$75K/cluster/yr** | FIPS 140-3 path planned, air-gap tooling, Cedar LSP, Iron Bank sync |
| **Mission Critical** | Production IL5, SCIF, 24/7 | **$400K/env/yr** | Cleared support, co-located deployment, ATO services |

> **Volume Discounts:** 10% (11-25 clusters), 20% (26-50), 25% (50+)
> **Multi-Year:** 15% (3-yr), 20% (5-yr) — locked pricing

---

## What's Included by Edition

| Capability | Community | Professional | Mission Critical |
|------------|-----------|--------------|------------------|
| **Core Distro** (SPIRE, Cilium, Gatekeeper, Cedar, Labeler, TrustSync, Evidence) | ✅ | ✅ | ✅ |
| **DoD ZTA Policies** (Rego + Cedar, STIG-mapped) | ✅ | ✅ | ✅ |
| **Helm Charts + ztactl CLI** | ✅ | ✅ | ✅ |
| **OSCAL Evidence Generation** | ✅ Batch | ✅ Continuous | ✅ Continuous + POA&M auto |
| **STIG Scanning + NIST 800-53 Mappings** | ✅ | ✅ | ✅ |
| **Community Support** (GitHub, Slack) | ✅ | ✅ | ✅ |
| **FIPS 140-3 Validated Images** | ❌ | ✅ | ✅ |
| **Air-Gap Distribution Tooling** (oras bundles) | ❌ | ✅ | ✅ |
| **Cedar Language Server (VS Code/IDE)** | ❌ | ✅ | ✅ |
| **Iron Bank Sync & Maintenance** | ❌ | ✅ | ✅ |
| **Hardened Images** (distroless, signed, SBOM) | ❌ | ✅ | ✅ |
| **SLA-Backed Support** | ❌ | 9×5, 4hr Sev1 | 24×7×365, 1hr Sev1 |
| **Dedicated Slack Channel** | ❌ | ✅ | ✅ + Phone |
| **Quarterly Roadmap Reviews** | ❌ | ✅ | ✅ + Influence |
| **Cleared Engineering Support** (IL5/SCIF) | ❌ | ❌ | ✅ |
| **Co-Located Deployment Support** | ❌ | ❌ | ✅ |
| **Custom Policy Development** | ❌ | T&M | ✅ Included (up to 40 hrs/qtr) |
| **ATO/cATO Package Preparation** | ❌ | T&M | ✅ Included |
| **Source Code Escrow** | ❌ | ❌ | ✅ |
| **TSC Observer Seat Option** | ❌ | ❌ | ✅ |

---

## Support Tier Details

| Metric | Professional | Mission Critical |
|--------|--------------|------------------|
| **Coverage** | Business hours (9×5, ET) | 24×7×365 |
| **Sev1 Response** | 4 hours | 1 hour |
| **Sev2 Response** | 8 hours | 2 hours |
| **Sev3 Response** | 2 business days | 4 hours |
| **Channel** | Slack + Email + Phone | Dedicated Slack + Phone + On-site |
| **Escalation** | Duty Engineer → Engineering Lead | Dedicated SE → CTO → CEO |
| **Root Cause Analysis** | Included (Sev1/2) | Included (all Sev) |
| **Preventive Health Checks** | Quarterly | Monthly |
| **Upgrade Assistance** | Remote guidance | On-site (if cleared) |

---

## Professional Services (All Editions)

| Service | Rate Model | Typical Engagement |
|---------|------------|-------------------|
| **Evidence Pilot** (2 weeks, 1 namespace) | **Free** (Professional+) / $25K (Community) | OSCAL + STIG + POA&M for interim ATO |
| **Implementation** (deploy, config, integrate) | T&M: $300/hr | 2-6 weeks |
| **Cedar Policy Authoring** | T&M: $350/hr | 1-4 weeks (5-20 policies) |
| **Classification Policy Design** | T&M: $350/hr | 2-4 weeks |
| **Cross-Domain Federation Setup** | T&M: $300/hr | 2-3 weeks |
| **ATO/cATO Package Preparation** | Fixed: $50K-$150K | 4-12 weeks |
| **FIPS Validation Support** | Fixed: $75K | 8-12 weeks |
| **Training (ZCCE)** | Per seat: $2,500/level | 8-24 hrs per level |
| **Architecture Review** | Fixed: $15K | 1 week |

> **Note:** Professional Edition includes 20 hrs/qtr implementation credits. Mission Critical includes 40 hrs/qtr policy/ATO credits.

---

## Licensing Mechanics

### Community Edition
- **No license required** — download and run
- Apache 2.0 — modify, redistribute, embed freely
- No feature gates, no telemetry, no expiration

### Professional / Mission Critical
- **License file** (`ztacore-license.yaml`) validated at operator startup
- License contains: edition, customer ID, expiration, cluster limits, feature flags, support tier
- **Enforcement:** Operators (PolicyEvidenceCollector, TrustBundleSync, ClassificationLabeler) check license on startup; `ztactl license verify` for manual validation
- **Offline validation:** License signed with cosign; verified via embedded public key (no internet required)

```yaml
# Example License File
apiVersion: ztacore.io/v1alpha1
kind: License
metadata:
  name: enterprise-license
spec:
  edition: "professional"
  customerId: "dod-program-xyz"
  issuedAt: "2027-01-15"
  expiresAt: "2028-01-15"
  clusters:
    maxCount: 10
    allowedLabels:
      - "environment=prod"
      - "classification=cui"
  features:
    fipsModules: true
    airGapTooling: true
    cedarLSP: true
    continuousEvidence: true
    ironBankSync: true
  supportTier: "professional"
  signature: "cosign-signed-blob"
```

---

## Procurement Vehicles (DoD/Federal)

| Vehicle | Status | Best For | Timeline |
|---------|--------|----------|----------|
| **GSA MAS (IT Schedule 70)** | Application Q1 2027 | Most DoD buys | 6-9 months |
| **NASA SEWP VI** | Application Q1 2027 | Fast procurement | 4-6 months |
| **Army ITES-SW2** | Planning | Army programs | 6 months |
| **AFNET / AFWAY** | Planning | Air Force | 6 months |
| **OTA (NSTXL, AFWERX, DIU)** | **Active** | **Fastest path** | **2-3 months** |
| **SBIR Phase III** | **Pursuing** | **If Phase II done** | **3-6 months** |
| **Iron Bank Direct** | **In Progress** | **IL4/IL5 deploy** | **Q1 2027** |
| **CSP Marketplace** (AWS Gov, Azure Gov, GCP Assured) | Planning Q2 2027 | Cloud-native buys | 6-9 months |

> **Recommendation:** Lead with **OTA** or **Iron Bank Direct** for speed. GSA/SEWP for program of record.

---

## Example Deal Structures

### Deal 1: DoD Program — Evidence Pilot → Professional Edition
| Component | Qty | Unit Price | Extended |
|-----------|-----|------------|----------|
| Evidence Pilot (2 weeks) | 1 | Free | $0 |
| Professional Edition (3 clusters, IL4) | 3 | $75K/yr | $225K/yr |
| Implementation Services | 40 hrs | $300/hr | $12K |
| ZCCE Level 1 Training | 4 seats | $2,500 | $10K |
| **Year 1 Total** | | | **$247K** |

### Deal 2: Prime OEM — Strategic Embed (50 clusters)
| Component | Qty | Unit Price | Extended |
|-----------|-----|------------|----------|
| Mission Critical Edition (unlimited clusters) | 1 env | $400K/yr | $400K/yr |
| Revenue Share (25% to ZTA Core) | — | — | ($100K/yr) |
| **Net to ZTA Core** | | | **$300K/yr** |
| Co-Marketing Fund | | | $50K/yr (ZTA Core contributes) |

### Deal 3: Federal Civilian — FedRAMP High Path
| Component | Qty | Unit Price | Extended |
|-----------|-----|------------|----------|
| Professional Edition (5 clusters) | 5 | $75K/yr | $375K/yr |
| FedRAMP High Package Add-on | 1 | $100K/yr | $100K/yr |
| ATO Package Preparation | 1 | Fixed | $100K |
| **Year 1 Total** | | | **$575K** |

### Deal 4: Commercial (Regulated) — Community + Support
| Component | Qty | Unit Price | Extended |
|-----------|-----|------------|----------|
| Community Edition | Unlimited | Free | $0 |
| Professional Support (9×5) | 10 clusters | $15K/cluster/yr | $150K/yr |
| Cedar LSP (per developer) | 20 seats | $500/yr | $10K/yr |
| **Year 1 Total** | | | **$160K** |

---

## Discounting Authority

| Discount Level | Approval Required | Max |
|----------------|-------------------|-----|
| **0-10%** | Sales Rep + SE | Standard volume/multi-year |
| **11-20%** | Sales Director + VP Eng | Strategic accounts, competitive displacement |
| **21-30%** | CEO + CFO | Must-win, landmark, multi-year + services |
| **>30%** | Board Approval | Exceptional circumstances only |

**Prohibited:** Discounting below cost; bundling free services to mask discount; side letters.

---

## Renewal & Expansion

| Metric | Target |
|--------|--------|
| **Gross Renewal Rate** | > 95% |
| **Net Revenue Retention** | > 120% (expansion > churn) |
| **Expansion Motion** | Evidence Pilot → Professional → Mission Critical |
| **Typical Expansion** | +3-5 clusters/year per account |
| **Upsell Triggers** | IL5 requirement, cATO mandate, cross-domain need, FIPS mandate |

---

## Competitive Pricing Context

| Vendor | Model | Estimated Annual Cost (10 clusters) | Notes |
|--------|-------|-------------------------------------|-------|
| **ZTA Core Professional** | Per cluster | **$750K** | Open source core; pay for FIPS, air-gap, support |
| **Rancher Gov / SUSE** | Per node | $1.2M - $2M | Includes platform; ZTA = add-on |
| **Spectro Cloud** | Per cluster | $800K - $1.5M | Platform + packs; ZTA = custom |
| **Prime Custom** | T&M / CPFF | $3M - $10M+ | 18-24 month build; proprietary |
| **Big Bang** | Taxpayer-funded | "Free" | Platform only; ZTA gaps remain |

---

## FAQ for Prospects

**Q: "Why pay for Professional when Community is free?"**
> A: Community = full distro, no feature limits. Professional adds: **FIPS-validated images** (required for IL5), **air-gap tooling** (required for disconnected), **Cedar LSP** (developer productivity), **Iron Bank sync** (we maintain IB copies), **hardened images** (distroless, signed, SBOM), and **SLA-backed support** (4hr Sev1). You're paying for compliance readiness and operational risk reduction.

**Q: "Can we start Community and upgrade later?"**
> A: Yes. Same images, same Helm charts. License file unlocks Enterprise features. No re-deployment needed.

**Q: "What's the difference between Professional and Mission Critical?"**
> A: Mission Critical = **cleared engineers** (IL5/SCIF), **24/7/365** support, **co-located deployment**, **ATO services included**, **custom policy development included**, **source code escrow**, **TSC observer seat**. Professional = business hours, remote support, T&M for services.

**Q: "Do you offer per-node pricing?"**
> A: No. Per-cluster pricing aligns with Kubernetes architecture and DoD program structures. Simpler, predictable, scales with mission not infrastructure.

**Q: "Can we buy through our Prime / GSA / SEWP?"**
> A: Yes. We support Prime OEM/resell (20-25% revenue share), GSA MAS (applying Q1 2027), NASA SEWP (applying Q1 2027), and OTA vehicles (active now).

---

## Contact for Pricing Questions

| Role | Name | Email | Phone |
|------|------|-------|-------|
| **VP Sales** | [TBD] | sales@ztacore.io | [TBD] |
| **Sales Engineering** | [TBD] | se@ztacore.io | [TBD] |
| **Partner Program** | [TBD] | partners@ztacore.io | [TBD] |
| **Government Contracts** | [TBD] | contracts@ztacore.io | [TBD] |

---

**END OF PRICING ONE-PAGER**

*Update quarterly. Share with sales, SEs, partners, and finance only. Not for public distribution.*