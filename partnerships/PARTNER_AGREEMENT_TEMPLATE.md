# ZTA Core Distro — Partner Agreement Template

**Version:** 1.0  
**Classification:** Legal/Confidential  
**Status:** Draft for Review

---

## 1. Partnership Program Overview

### 1.1 Partner Tiers

| Tier | Name | Target Partner | Annual Commitment | Revenue Share to ZTA Core |
|------|------|----------------|-------------------|---------------------------|
| **1** | **Strategic OEM** | Top-tier primes, major SIs, CSPs | $500K+ ARR | 25% |
| **2** | **Certified Reseller** | Regional SIs, boutique consultancies, MSSPs | $100K+ ARR | 20% |
| **3** | **Authorized Partner** | Specialized consultancies, training orgs | $25K+ ARR | 15% |
| **4** | **Referral Partner** | Any qualified referrer | None | 10% (Year 1 only) |

### 1.2 Partner Benefits by Tier

| Benefit | Strategic OEM | Certified Reseller | Authorized Partner | Referral Partner |
|---------|---------------|-------------------|-------------------|------------------|
| **Revenue Share** | 25% | 20% | 15% | 10% (Y1) |
| **Deal Registration** | 90-day protection | 60-day protection | 30-day protection | 14-day protection |
| **NFR Licenses** | Unlimited (all tiers) | 10 Enterprise + 5 Mission Critical | 5 Professional | 1 Professional |
| **Dedicated SE** | Yes (named) | Shared pool | On-request | No |
| **Roadmap Influence** | TSC observer seat | Quarterly advisory | Annual survey | No |
| **Co-Marketing Fund** | $50K/yr | $15K/yr | $5K/yr | No |
| **Partner Portal Access** | Full (deal reg, assets, training) | Full | Limited (assets, training) | Basic (referral form) |
| **Training/Certification** | Unlimited ZCCE seats | 10 ZCCE seats/yr | 3 ZCCE seats/yr | 1 ZCCE seat/yr |
| **Support Escalation** | Direct to ZTA Core T2/T3 | Via Partner Portal | Via Partner Portal | Community only |
| **Logo/Reference Use** | "Strategic OEM Partner" | "Certified Reseller" | "Authorized Partner" | "Referral Partner" |

---

## 2. Strategic OEM Agreement (Tier 1) — Key Terms

> **Use this section for Tier 1 negotiations. Attach as Exhibit A to MSA.**

### 2.1 Embedding Rights

**2.1.1 License Grant.** ZTA Core grants Partner a non-exclusive, worldwide, royalty-bearing license to:
- Embed ZTA Core Enterprise/Mission Critical Edition software ("Software") within Partner's proprietary platform/solution ("Partner Solution")
- Distribute Partner Solution containing Software to Partner's end customers ("End Users")
- Use ZTA Core trademarks solely as "Powered by ZTA Core" or "Built on ZTA Core" per Brand Guidelines (Exhibit B)

**2.1.2 Restrictions.** Partner shall not:
- Distribute Software standalone (must be embedded in Partner Solution)
- Reverse engineer, decompile, or modify Software except via approved extension APIs
- Remove or alter copyright, trademark, or proprietary notices
- Benchmark or publish performance comparisons without written consent

**2.1.3 White-Label Option.** Upon mutual written agreement, Partner may white-label Software (remove ZTA Core branding) subject to:
- Additional 5% revenue share (total 30%)
- Partner assumes Tier 1 support for End Users
- ZTA Core provides Tier 2/3 escalation only

### 2.2 Revenue & Reporting

**2.2.1 Revenue Share.** Partner pays ZTA Core 25% of Net Revenue from Partner Solution attributable to Software.
- "Net Revenue" = Gross fees from End User minus: taxes, refunds, third-party pass-through costs
- Attribution: If Software is < 50% of Partner Solution value, apply proportional allocation (agreed per deal)

**2.2.2 Reporting.** Partner provides quarterly revenue report within 30 days of quarter-end:
- End User name (or anonymized for classified)
- Contract value, term, Software attribution %
- Deployment environment (cluster count, classification level)
- Support tier sold

**2.2.3 Audit Rights.** ZTA Core may audit Partner's records annually with 30 days' notice.

**2.2.4 Payment Terms.** Net 45 from quarterly invoice. Late payments accrue 1.5%/month.

### 2.3 Technical Requirements

**2.3.1 Version Currency.** Partner must offer current ZTA Core version (N) and previous (N-1) within 90 days of GA.

**2.3.2 Security Updates.** Partner must distribute ZTA Core security patches within 14 days of availability (7 days for CVSS ≥ 7.0).

**2.3.3 Integration Testing.** Partner runs ZTA Core integration test suite against Partner Solution quarterly.

**2.3.4 FIPS/IL5 Compliance.** If Partner Solution targets IL5, Partner must use FIPS-validated ZTA Core images.

### 2.4 Go-to-Market Commitments

**2.4.1 Pipeline.** Partner maintains minimum $2M qualified pipeline at all times.

**2.4.2 Joint Marketing.** Partner participates in:
- 2 joint webinars/year
- 1 joint case study/year (End User permitting)
- 1 joint event (KubeCon Gov, DoDIIS, etc.)/year

**2.4.3 Sales Enablement.** Partner certifies minimum 2 sales engineers (ZCCE Level 2) within 6 months.

**2.4.4 Deal Registration.** Partner registers all opportunities > $50K via Partner Portal before first customer meeting.

### 2.5 Support & Escalation

**2.5.1 Support Tiers.**
- Partner provides Tier 1 (install, config, basic troubleshooting)
- ZTA Core provides Tier 2/3 (bug fixes, architecture, code-level)

**2.5.2 Escalation Path.** Partner → ZTA Core Dedicated SE → ZTA Core Engineering → ZTA Core CTO

**2.5.3 SLA.** Mission Critical End Users: 1-hour Sev1 response (ZTA Core); Partner mirrors.

### 2.6 Intellectual Property

**2.6.1 Ownership.** ZTA Core retains all right, title, interest in Software. Partner retains all rights in Partner Solution.

**2.6.2 Feedback.** Partner feedback on Software becomes ZTA Core property (royalty-free license back to Partner).

**2.6.3 Custom Development.** Any custom code developed by ZTA Core for Partner:
- Owned by ZTA Core (unless separate SOW says otherwise)
- Licensed to Partner for use in Partner Solution
- May be incorporated into ZTA Core roadmap (anonymized)

### 2.7 Term & Termination

**2.7.1 Term.** 2 years auto-renewing for 1-year terms.

**2.7.2 Termination for Convenience.** Either party: 90 days' written notice.

**2.7.3 Termination for Cause.** Material breach uncured for 30 days; bankruptcy; loss of DoD clearance (if required).

**2.7.4 Effect of Termination.**
- Partner may fulfill existing End User contracts (no new sales)
- Partner destroys all Software copies within 30 days (except for active End User support)
- Revenue share continues on existing contracts for their term

### 2.8 Government Terms (DoD-Specific)

**2.8.1 Data Rights.** Software delivered with "Unlimited Rights" per DFARS 252.227-7014 (Apache 2.0).

**2.8.2 Export Control.** Partner complies with ITAR/EAR. Software is EAR99 (open source).

**2.8.3 Security Clearance.** For IL5/SCIF deployments, Partner provides cleared personnel; ZTA Core provides uncleared engineering support only.

**2.8.4 Contract Vehicles.** Partner flows ZTA Core through their GSA/SEWP/OTA vehicles. ZTA Core cooperates with paperwork.

**2.8.5 CMMC.** Partner maintains CMMC Level 2+ for CUI environments.

---

## 3. Certified Reseller Agreement (Tier 2) — Key Terms

> **Simplified version for Tier 2. Attach as Exhibit A to MSA.**

### 3.1 Resale Rights

**3.1.1 License.** Non-exclusive right to resell ZTA Core Enterprise/Mission Critical subscriptions to End Users in Partner's territory.

**3.1.2 Territory.** Defined per agreement (e.g., "US Federal Civilian", "DoD Intelligence Community", "NATO Allies").

**3.1.3 Pricing.** Partner purchases at wholesale (list minus revenue share); sets End User price ≥ list.

### 3.2 Obligations

**3.2.1 Minimum Annual Revenue:** $100K ARR (Year 1), $250K (Year 2+).

**3.2.2 Certified Engineers:** 2 ZCCE Level 2 within 6 months; maintain 2 certified at all times.

**3.2.3 Deal Registration:** 60-day protection via Partner Portal.

**3.2.4 Marketing:** 1 joint activity/quarter (webinar, blog, event).

### 3.3 Support

**3.3.1 Tier 1:** Partner handles (install, config, basic troubleshooting).

**3.3.2 Tier 2/3:** Via Partner Portal → ZTA Core Shared SE Pool (4-hour Sev1 response).

**3.3.3 Escalation:** Partner Portal → ZTA Core Duty Engineer → ZTA Core Engineering.

### 3.4 Reporting & Payment

**3.3.1 Monthly** revenue report (simplified vs. Tier 1).

**3.3.2 Net 30** payment from monthly invoice.

---

## 4. Authorized Partner Agreement (Tier 3) — Key Terms

> **Lightweight agreement. Click-through + email confirmation acceptable.**

### 4.1 Rights

- Resell ZTA Core Professional Edition only
- Access to Partner Portal (assets, training, deal reg)
- 30-day deal registration protection

### 4.2 Obligations

- $25K minimum ARR
- 1 ZCCE Level 1 certified engineer
- Annual business planning session

### 4.3 Economics

- 15% revenue share (Partner buys at 85% of list)
- Net 30 payment
- Quarterly reporting

---

## 5. Referral Partner Agreement (Tier 4) — Key Terms

> **Simplest agreement. Online form + DocuSign.**

### 5.1 Rights

- Refer qualified leads via Partner Portal
- 14-day deal registration protection
- 10% referral fee on Year 1 revenue only

### 5.2 Obligations

- No minimum revenue
- No certification required
- Qualified lead = verified budget, authority, need, timeline (BANT)

### 5.3 Payment

- Referral fee paid 30 days after End User contract signed
- Paid via ACH/PayPal
- 1099 issued annually

---

## 6. Exhibits (Reference)

| Exhibit | Description | Applicable Tiers |
|---------|-------------|------------------|
| **Exhibit A** | Partner Tier Addendum (this document) | All |
| **Exhibit B** | Brand Guidelines & Trademark Usage | All |
| **Exhibit C** | Product Pricing & Packaging (Confidential) | Tiers 1-3 |
| **Exhibit D** | Support Policy & SLA Definitions | All |
| **Exhibit E** | ZCCE Certification Program Details | Tiers 1-3 |
| **Exhibit F** | Government Terms & Data Rights | Tiers 1-2 (DoD) |
| **Exhibit G** | Deal Registration Rules | All |
| **Exhibit H** | Co-Marketing Fund Guidelines | Tiers 1-2 |

---

## 7. Master Services Agreement (MSA) — Key Clauses

> **Separate document signed by all tiers. This summarizes key clauses.**

### 7.1 Confidentiality
- Mutual NDA incorporated by reference
- "Confidential Information" includes: pricing, roadmaps, customer names, technical architecture
- Term: 3 years post-termination

### 7.2 Limitation of Liability
- **Cap:** 12 months' fees paid/payable (except: IP infringement, confidentiality, government compliance)
- **Exclusions:** No consequential, indirect, punitive damages

### 7.3 Indemnification
- **ZTA Core indemnifies:** IP infringement claims (Software)
- **Partner indemnifies:** Partner Solution claims, End User data, regulatory violations

### 7.4 Insurance
- Partner maintains: General Liability $1M, Professional E&O $2M, Cyber $2M
- ZTA Core maintains: General Liability $1M, Professional E&O $2M, Cyber $2M

### 7.5 Force Majeure
- Standard clause; pandemic, government action, cyberattack included

### 7.6 Governing Law
- Delaware law (corporate); Federal law (government contracts)
- Venue: Delaware Chancery Court (commercial); Court of Federal Claims (government)

### 7.7 Assignment
- Neither party assigns without consent (except: affiliate, acquisition)
- Government contracts: novation per FAR 42.12

---

## 8. Partner Onboarding Checklist

| Step | Action | Owner | Timeline | Tier 1 | Tier 2 | Tier 3 | Tier 4 |
|------|--------|-------|----------|--------|--------|--------|--------|
| 1 | Execute MSA + Tier Addendum | Legal | Day 1 | ✅ | ✅ | ✅ | ✅ |
| 2 | Partner Portal provisioning | Partner Ops | Day 2 | ✅ | ✅ | ✅ | ✅ |
| 3 | NFR license issuance | Partner Ops | Day 2 | ✅ | ✅ | ✅ | ✅ |
| 4 | Dedicated SE assignment | Partner Ops | Day 5 | ✅ | ❌ | ❌ | ❌ |
| 5 | ZCCE training enrollment | Enablement | Week 1 | ✅ | ✅ | ✅ | Optional |
| 6 | Joint business plan | Partner Mgr | Week 2 | ✅ | ✅ | ✅ | ❌ |
| 7 | First deal registration | Partner | Week 2 | ✅ | ✅ | ✅ | ✅ |
| 8 | Co-marketing plan | Marketing | Month 1 | ✅ | ✅ | Optional | ❌ |
| 9 | Technical integration workshop | SE | Month 1 | ✅ | Optional | Optional | ❌ |
| 10 | Quarterly business review (QBR) | Partner Mgr | Quarterly | ✅ | ✅ | Semi-annual | Annual |

---

## 9. Deal Registration Rules (Exhibit G Summary)

| Rule | Tier 1 | Tier 2 | Tier 3 | Tier 4 |
|------|--------|--------|--------|--------|
| **Registration Trigger** | Before 1st customer meeting | Before 1st customer meeting | Before proposal | Before referral submit |
| **Protection Period** | 90 days | 60 days | 30 days | 14 days |
| **Extension** | +90 days with activity | +60 days with activity | +30 days with activity | No extension |
| **Required Fields** | Customer, opp value, close date, ZTA Core products, competitor | Same | Same | Customer, contact, need |
| **Conflict Resolution** | ZTA Core decides (favor registerer) | ZTA Core decides | ZTA Core decides | First-come |
| **Direct Sales Override** | Only if Partner declines | Only if Partner declines | ZTA Core may engage direct | ZTA Core may engage direct |
| **Commission Protection** | Full revenue share protected | Full revenue share protected | Full revenue share protected | Referral fee protected |

---

## 10. Co-Marketing Fund Guidelines (Exhibit H Summary)

| Tier | Annual Fund | Eligible Activities | Approval Process |
|------|-------------|---------------------|------------------|
| **Strategic OEM** | $50K | Events, webinars, content, ads, swag, analyst relations | Pre-approval by ZTA Core Marketing; receipts within 30 days |
| **Certified Reseller** | $15K | Events, webinars, content, local meetups | Pre-approval; receipts within 30 days |
| **Authorized Partner** | $5K | Webinars, content, local meetups | Email approval; receipts within 60 days |
| **Referral Partner** | $0 | N/A | N/A |

**Matching:** ZTA Core matches 1:1 for pre-approved activities (up to fund limit).

**Reporting:** Quarterly fund utilization report required for renewal.

---

## 11. ZCCE Certification Program (Exhibit E Summary)

| Level | Name | Duration | Format | Exam | Tier Requirement |
|-------|------|----------|--------|------|------------------|
| **1** | ZTA Core Fundamentals | 8 hrs | Virtual ILT + Self-paced | 50 questions, 80% pass | Tier 3+, Referral (optional) |
| **2** | Policy Authoring (Cedar/Rego) | 16 hrs | Virtual ILT + Labs | Practical + Written | Tier 2+ |
| **3** | Advanced Operations | 24 hrs | In-person (SCIF avail) | Scenario-based | Tier 1 (2 engineers) |

**Cost:** $2,500/level (waived for Tier 1-2 per allocation).

**Recertification:** Annual (new version = delta training).

**Partner Portal:** Tracks certifications, expiration, badge verification.

---

## 12. Signature Block

**ZTA CORE INC.**

By: _______________________________________
Name: _____________________________________
Title: _____________________________________
Date: _____________________________________

**PARTNER: [PARTNER LEGAL ENTITY NAME]**

By: _______________________________________
Name: _____________________________________
Title: _____________________________________
Date: _____________________________________

---

**END OF TEMPLATE**

*Legal review required before execution. This template covers commercial terms; government-specific clauses (FAR/DFARS) require separate review for each contract vehicle.*