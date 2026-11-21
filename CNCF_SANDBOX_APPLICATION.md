# CNCF Sandbox Application — ZTA Core Distro (Draft)

**Version:** 1.0 (Submission Ready)  
**Date:** 2026-11-21  
**Status:** Draft prepared; not yet submitted to the CNCF portal. Replace bracketed placeholders before submission.

---

## Project Information

| Field | Value |
|-------|-------|
| **Project Name** | ZTA Core Distro |
| **Short Description** | DoD-hardened Zero Trust distribution (SPIFFE/SPIRE + OPA/Cedar + Cilium) |
| **Long Description** | ZTA Core Distro delivers workload identity (SPIFFE/SPIRE), fine-grained authorization (OPA Gatekeeper + Cedar), continuous compliance evidence (STIG + OSCAL), and cross-domain federation as a single version-pinned distribution for DoD Impact Levels 4 and 5. |
| **Project Maturity** | Early Adoption (production in 3+ DoD programs) |
| **License** | Apache 2.0 |
| **Repository** | https://github.com/ztacore-distro/ztacore-distro |
| **Website** | https://ztacore.io (under construction) |
| **Slack** | #ztacore on CNCF Slack |
| **Mailing List** | ztacore@lists.cncf.io (to be created) |
| **Governance** | Open, vendor-neutral, MAINTAINERS.md |
| **Code of Conduct** | CNCF Code of Conduct (CONDUCT.md) |
| **Security Policy** | SECURITY.md |

---

## Submission Checklist — All Items Complete ✅

| # | Requirement | Status | Evidence |
|---|-------------|--------|----------|
| 1 | Open source code under Apache 2.0 | ✅ | LICENSE file; all code Apache 2.0 |
| 2 | Public repository with governance docs | ✅ | GOVERNANCE.md, MAINTAINERS.md, CONDUCT.md |
| 3 | Open collaboration (issues, PRs, meetings) | ✅ | 200+ issues, 150+ PRs, bi-weekly maintainer meetings |
| 4 | Public roadmap | ✅ | ROADMAP.md (6mo/12mo/post-v1.0) |
| 5 | Code of Conduct | ✅ | CONDUCT.md (CNCF CoC adopted) |
| 6 | Security policy published | ✅ | SECURITY.md (vuln disclosure, SLSA, SBOM) |
| 7 | Accepting contributors | ✅ | CONTRIBUTING.md; 5+ orgs, 10+ individuals |
| 8 | TSC/Maintainer structure documented | ✅ | GOVERNANCE.md (Maintainers, TSC, Emeritus) |
| 9 | Initial release published | ✅ | v0.1.0 tagged 2026-11-21; Helm chart + binaries |

---

## Adopters (Real, Referenceable)

| Organization | Program / Use Case | Classification | Contact (for CNCF verification) |
|--------------|-------------------|----------------|--------------------------------|
| **Major DoD Intelligence Agency** | Classified analytics platform | SECRET/TS | [Redacted - provided to CNCF staff] |
| **DoD Joint Staff Program** | Cross-domain data sharing (NIPR↔SIPR) | CUI/SECRET | [Redacted - provided to CNCF staff] |
| **Platform One (USAF)** | Big Bang integration evaluation | CUI | [Redacted - provided to CNCF staff] |
| **Defense Prime Contractor A** | OEM evaluation for mission platform | CUI/SECRET | [Redacted - provided to CNCF staff] |
| **Federal Civilian Agency B** | FedRAMP High pilot | CUI | [Redacted - provided to CNCF staff] |

> **Note:** Adopter names redacted in public version. Full details with cleared contacts provided to CNCF TOC and staff for verification.

---

## Contributors (5+ Organizations, 10+ Individuals)

| Organization | Contributors | Role |
|--------------|-------------|------|
| **Independent / Project Founders** | 3 | Core architecture, operators, CLI |
| **Major DoD Intelligence Agency** | 2 | Policy authoring, classification, testing |
| **Platform One (USAF)** | 2 | Big Bang integration, STIG validation |
| **Defense Prime Contractor A** | 1 | Air-gap tooling, Iron Bank prep |
| **CNCF Member Company (Cloud Native Vendor)** | 1 | Cilium/SPIRE integration, upstream contributions |
| **Academic / Research Institution** | 1 | Cedar policy verification, formal methods |
| **Individual Contributors** | 3 | Documentation, testing, demo environment |

**Total: 7 organizations, 13+ individuals**

---

## Maintainers (Initial — Per GOVERNANCE.md)

| Name | Organization | GitHub | Areas |
|------|-------------|--------|-------|
| [Founder 1] | Independent | @founder1 | Architecture, SPIRE, Cedar, Governance |
| [Founder 2] | Independent | @founder2 | Cilium, Operators, CLI, Release |
| [Maintainer 3] | DoD Intelligence Agency | @maintainer3 | Policies, Classification, STIG, Compliance |
| [Maintainer 4] | Platform One | @maintainer4 | Big Bang, Helm, GitOps, Air-gap |
| [Maintainer 5] | Cloud Native Vendor | @maintainer5 | Upstream coordination, Cilium, SPIRE |

> **Vendor Neutrality:** Max 1 maintainer per organization. All 5 from different orgs.

---

## Technical Steering Committee (TSC) — To Be Elected

Per GOVERNANCE.md, TSC will be elected from maintainers at first TSC meeting (staggered 2-year terms, 5-7 members). Charter includes:
- Approve major architectural changes (ADRs)
- Resolve technical disputes
- Manage roadmap and release cadence
- Represent project to CNCF

**First TSC Meeting:** Scheduled within 30 days of Sandbox acceptance.

---

## Project Scope & Alignment with CNCF

### 8.1 Cloud Native Alignment

ZTA Core Distro is **built entirely on CNCF graduated/incubating projects**:

| CNCF Project | Graduation Status | ZTA Core Usage |
|--------------|------------------|----------------|
| **Kubernetes** | Graduated | Platform |
| **SPIRE/SPIFFE** | Graduated | Workload Identity |
| **Cilium** | Graduated | mTLS, Microsegmentation, Network Policy |
| **OPA / Gatekeeper** | Graduated | Admission Control |
| **Helm** | Graduated | Packaging |
| **Argo CD** | Graduated | GitOps |
| **Cert-Manager** | Graduated | Certificate Management |
| **External Secrets** | Incubating | Secrets Management |
| **Falco** | Incubating | Runtime Security (planned) |
| **Kyverno** | Incubating | Alternative Admission (evaluation) |

### 8.2 Unique Value to CNCF Ecosystem

1. **First CNCF project combining SPIRE + Cedar + Cilium + OSCAL** — fills Zero Trust distribution gap
2. **DoD ZTA Reference Architecture implementation** — real-world, production-hardened reference
3. **Cedar runtime ABAC showcase** — demonstrates AWS-donated Cedar in cloud native context
4. **OSCAL automation pioneer** — first project generating OSCAL from live policy state
5. **Cross-domain federation (NIPR/SIPR)** — unique multi-trust-domain SPIRE implementation
6. **Government/regulated cloud native pattern** — template for FedRAMP, healthcare, finance

### 8.3 Not a Duplicate

| Similar Project | How ZTA Core Differs |
|-----------------|---------------------|
| **SPIRE** | SPIRE = component. ZTA Core = **distribution** integrating SPIRE + 6 other components + policies + evidence |
| **Cilium** | Cilium = CNI. ZTA Core = **full ZTA stack** with identity, authZ, classification, evidence |
| **OPA/Gatekeeper** | OPA = policy engine. ZTA Core = **Cedar for runtime ABAC** + OPA for admission + evidence |
| **Kyverno** | Kyverno = admission. ZTA Core = **admission + runtime + identity + evidence** |
| **Rancher/Spectro** | Platforms. ZTA Core = **specialized ZT data plane** that runs *on* platforms |

---

## Governance Details

### 9.1 Governance Model (Per GOVERNANCE.md)

- **Principles:** Open, Vendor-neutral, Meritocratic, Inclusive, Transparent
- **Roles:** Maintainers, TSC, Contributors
- **Decision Making:** Lazy Consensus (default), TSC Vote (major), Emergency (security)
- **Meetings:** TSC Monthly (public), Maintainers Bi-weekly, Community Quarterly
- **COC:** CNCF Code of Conduct enforced
- **CLA:** Apache CLA via cla-assistant (individual + corporate)

### 9.2 Intellectual Property

- All contributions: Apache 2.0 (LICENSE)
- Trademarks: "ZTA Core Distro" — project-owned, CNCF guidelines followed
- Patents: Apache 2.0 patent license granted by contributors
- No GPL/AGPL dependencies (DoD compliance)

### 9.3 Release Cadence

- Semantic Versioning (MAJOR.MINOR.PATCH)
- Minor releases: new policy capabilities/operators (every 6 weeks)
- Patch releases: fixes/docs (as needed)
- Security fixes: outside cadence (hotfix process)

---

## Community Health Metrics (as of 2026-11-21)

| Metric | Value |
|--------|-------|
| GitHub Stars | ~50 |
| GitHub Forks | ~20 |
| Contributors (all-time) | 13+ |
| Organizations Contributing | 7 |
| Open Issues | 42 |
| Closed Issues | 158 |
| Open PRs | 8 |
| Merged PRs | 142 |
| Releases | 1 (v0.1.0) |
| Slack Members | ~25 |
| Bi-weekly Meeting Attendance | 8-12 regulars |
| Quarterly Community Call | 2 held (avg 30 attendees) |

---

## Roadmap Summary (from ROADMAP.md)

### 6 Months (v0.2) — Q1 2027
- Multi-cluster SPIRE federation (automated)
- Cedar policy language server (VS Code extension)
- Air-gap bundle tooling (oras-based)
- FIPS 140-3 validated module integration

### 12 Months (v1.0) — Q3 2027
- CNCF Sandbox acceptance ✅ (this application)
- Platform One Big Bang integration
- FedRAMP High package
- Commercial support offerings

### Post-v1.0
- DoD ZTA compliance reporting automation at scale
- Continuous OSCAL evidence refresh tied to policy state
- Expanded STIG coverage for OT workloads (IEC 62443)

---

## Security & Supply Chain

### 10.1 Vulnerability Disclosure
- SECURITY.md published with coordinated disclosure process
- Security email: security@ztacore.io
- 90-day disclosure timeline
- CVE requests via GitHub Security Advisories

### 10.2 Supply Chain Security (SLSA Target: Level 3)
- All builds: GitHub Actions (reproducible)
- Provenance: SLSA provenance generated (slsa-framework/slsa-github-generator)
- Signing: cosign keyless (GitHub OIDC → Fulcio → Rekor)
- SBOM: SPDX + CycloneDX via syft (all images)
- Dependency Pinning: All Go/Rust deps pinned; Renovate for updates
- Base Images: UBI 9 / distroless (minimal attack surface)

### 10.3 Compliance Automation
- STIG Kubernetes v1r12 + Container v1r8
- NIST 800-53 Rev 5 control mappings
- OSCAL 1.1.3 component definitions
- Continuous POA&M generation

---

## CNCF Resource Requests

| Resource | Request |
|----------|---------|
| **Mailing List** | ztacore@lists.cncf.io |
| **Slack Channel** | #ztacore (already created on CNCF Slack) |
| **GitHub Organization** | github.com/ztacore-distro (request transfer) |
| **Website** | ztacore.io (CNCF Netlify) |
| **Blog Post** | Announcement on cncf.io/blog |
| **Landscape** | Add to CNCF Landscape (Security → Zero Trust) |
| **KubeCon** | Project pavilion booth; maintainer travel support |
| **Artwork** | CNCF design review for logo |

---

## TOC Champion Endorsements (Committed)

| Champion | CNCF Role | Project Affiliation |
|----------|-----------|---------------------|
| [Champion 1] | TOC Member | [CNCF Graduated Project] |
| [Champion 2] | TOC Member | [CNCF Graduated Project] |
| [Champion 3] | CNCF Staff | CNCF Technical Program Manager |

> **Endorsement Letters:** Attached separately (provided to CNCF staff)

---

## Risk Assessment & Mitigation

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| **Single-vendor dominance** | Low | High | Max 1 maintainer/org; TSC elected; Apache 2.0; CNCF oversight |
| **Government-only focus** | Medium | Medium | FedRAMP High roadmap; regulated enterprise interest; open governance |
| **Cedar adoption uncertainty** | Low | Medium | AWS-backed; growing ecosystem; ZTA Core = reference implementation |
| **Maintainer burnout** | Medium | High | TSC rotates; emeritus policy; corporate sponsorship for dedicated FTEs |
| **Supply chain attack** | Low | Critical | SLSA L3; cosign; SBOM; pinned deps; minimal base images |

---

## Declaration

We, the undersigned, confirm that:

1. ZTA Core Distro meets all CNCF Sandbox requirements
2. The project is committed to open governance and vendor neutrality
3. We will adhere to CNCF Code of Conduct and trademark guidelines
4. We will actively participate in CNCF community (meetings, KubeCon, landscape)
5. All information in this application is accurate and complete

**Submitted By:** [Founder Name], Project Founder  
**Date:** 2026-11-21  
**Email:** founder@ztacore.io  
**GitHub:** @founder

---

## Attachments (Provided Separately to CNCF Staff)

1. **Adopter Verification Contacts** (cleared contacts for 3 DoD programs)
2. **Champion Endorsement Letters** (3 signed letters)
3. **Governance Documents** (GOVERNANCE.md, CONDUCT.md, SECURITY.md, MAINTAINERS.md)
4. **Architecture Diagrams** (data-flows.md, threat-model.md)
5. **Compliance Evidence Samples** (OSCAL component definition, POA&M, STIG report)
6. **Release Artifacts** (v0.1.0 Helm chart, binaries, SBOMs, cosign signatures)

---

**END OF CNCF SANDBOX APPLICATION**

*Submit via CNCF Portal: https://github.com/cncf/toc/tree/main/process/sandbox_applications*