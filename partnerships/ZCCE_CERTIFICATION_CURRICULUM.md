# ZTA Core Certified Engineer (ZCCE) — Certification Curriculum

**Version:** 1.0  
**Classification:** Partner Enablement / Public  
**Program Launch:** Q1 2027 (with Professional Edition GA)

---

## Certification Overview

| Level | Name | Target Audience | Duration | Format | Exam | Prereqs |
|-------|------|-----------------|----------|--------|------|---------|
| **1** | **ZTA Core Fundamentals** | All partners, SEs, customers | 8 hrs | Virtual ILT + Self-paced | 50 MCQ, 80% pass | None |
| **2** | **Policy Authoring (Cedar/Rego)** | SEs, Policy Engineers, DevSecOps | 16 hrs | Virtual ILT + Labs | Practical + Written | Level 1 |
| **3** | **Advanced Operations** | Platform Engineers, SREs, Architects | 24 hrs | In-person (SCIF avail) | Scenario-based | Level 2 |

**Recertification:** Annual (delta training for new version)  
**Cost:** $2,500/level (waived for Tier 1-2 partners per allocation)  
**Delivery:** ZTA Core Training Portal (LMS) + Scheduled cohorts

---

## Level 1: ZTA Core Fundamentals (8 Hours)

### Learning Objectives
By the end of this level, candidates can:
- Explain ZTA Core architecture and component interactions
- Deploy ZTA Core via Helm on a Kubernetes cluster
- Configure SPIRE trust domains and workload registration
- Enable Cilium mTLS and basic network policies
- Describe Cedar vs. Rego use cases
- Generate OSCAL evidence via `ztactl`
- Navigate STIG compliance reports

### Module Breakdown

| Module | Duration | Topics | Lab |
|--------|----------|--------|-----|
| **1.1** ZTA Core Architecture | 1 hr | DoD ZTA RA v2.0 mapping; component overview; data flows; trust domains | — |
| **1.2** Deployment & Configuration | 1.5 hrs | Helm chart structure; values.yaml; overlays (dev/staging/prod); `ztactl deploy` | Deploy on kind |
| **1.3** SPIRE Workload Identity | 1.5 hrs | SPIFFE IDs; X.509-SVIDs; K8s attestation; trust domain federation; `spire-server/agent` ops | Register workload |
| **1.4** Cilium Microsegmentation | 1.5 hrs | eBPF datapath; WireGuard encryption; L3/L4/L7 policies; Hubble observability | mTLS + policy test |
| **1.5** Admission Control (Gatekeeper) | 1 hr | ConstraintTemplates; Constraints; STIG baseline; mutation vs. validation | Deploy constraint |
| **1.6** Runtime ABAC (Cedar) | 1 hr | Cedar policy language; entities/actions/resources; context; sidecar architecture | Write basic policy |
| **1.7** Classification & Cross-Domain | 0.5 hrs | ClassificationLabeler; TrustBundleSync; NIPR/SIPR federation | — |

### Lab Environment
- **Platform:** Kind cluster (pre-provisioned via GitHub Codespaces or local)
- **Access:** `ztactl` CLI, `kubectl`, `cilium`, `spire` CLI
- **Sample Workload:** 3-tier app (frontend, API, PostgreSQL)

### Exam: ZCCE-100
- **Format:** 50 multiple-choice questions
- **Duration:** 60 minutes
- **Passing Score:** 80% (40/50)
- **Domains:**
  - Architecture & Components: 20%
  - Deployment & Configuration: 20%
  - SPIRE Identity: 15%
  - Cilium Networking: 15%
  - Policy (Gatekeeper + Cedar): 15%
  - Compliance & Evidence: 15%

### Sample Questions
1. Which component issues X.509-SVIDs to workloads? (SPIRE Server)
2. What is the default Cilium encryption protocol? (WireGuard)
3. Cedar policies are evaluated at: (Runtime, per-request)
4. Gatekeeper Constraints enforce policy at: (Admission time)
5. `ztactl evidence` generates what format? (OSCAL 1.1.3 Component Definition)

---

## Level 2: Policy Authoring (Cedar/Rego) (16 Hours)

### Learning Objectives
By the end of this level, candidates can:
- Write Cedar policies for DoD ZTA use cases (classification, need-to-know, time-based)
- Write Rego policies for Gatekeeper admission control (STIG, resource limits)
- Debug policy evaluation (allow/deny) using audit logs
- Design policy hierarchies (organizational → system → application)
- Implement classification enforcement (no-read-up, no-write-down)
- Test policies in CI/CD pipeline
- Migrate from Rego to Cedar for runtime ABAC

### Module Breakdown

| Module | Duration | Topics | Lab |
|--------|----------|--------|-----|
| **2.1** Cedar Language Deep Dive | 3 hrs | Syntax; entities; attributes; conditions; sets; functions; extensions; policy sets; testing | Write 10 policies |
| **2.2** Cedar for DoD ZTA | 3 hrs | Classification policies; cross-domain; time-based; obligation; error handling; best practices | Classification lab |
| **2.3** Rego for Gatekeeper | 3 hrs | ConstraintTemplate design; Rego patterns; STIG rules; mutation; testing with OPA | STIG constraint lab |
| **2.4** Policy Integration Patterns | 2 hrs | Cedar + Gatekeeper division; admission vs. runtime; policy distribution; versioning | Integration lab |
| **2.5** Classification Enforcement | 2 hrs | Labeler automation; Cedar classification checks; no-read-up/no-write-down; cross-namespace | Classification lab |
| **2.6** Policy Testing & CI/CD | 2 hrs | Cedar CLI testing; Rego unit tests; policy-as-code; GitOps integration; breaking change detection | Pipeline lab |
| **2.7** Debugging & Observability | 1 hr | Cedar audit logs; Gatekeeper audit; decision tracing; common pitfalls | Debug lab |

### Lab Environment
- **Platform:** Dedicated Kubernetes cluster per student (cloud or local)
- **Tools:** `cedar` CLI, `opa` CLI, `gatekeeper` CLI, `ztactl policy`, VS Code + Cedar LSP
- **Scenarios:** 15 pre-built policy scenarios covering DoD ZTA use cases

### Exam: ZCCE-200
**Part A: Written (60 min, 30 questions, 80% pass)**
- Cedar syntax, semantics, best practices
- Rego patterns for Gatekeeper
- Policy architecture decisions

**Part B: Practical (90 min, 5 scenarios, 80% pass)**
| Scenario | Task | Time |
|----------|------|------|
| 1 | Write Cedar policy: "CUI workloads CANNOT write to SECRET resources" | 15 min |
| 2 | Write Cedar policy: "Time-based access: 0600-1800 local only" | 15 min |
| 3 | Write Rego ConstraintTemplate: "No privileged containers" | 20 min |
| 4 | Debug: "Cedar deny on legitimate request — find root cause" | 20 min |
| 5 | Design: "Policy hierarchy for 3-tier app with classification boundaries" | 20 min |

**Grading:** Automated for Cedar/Rego syntax + functional test; manual for design scenario.

---

## Level 3: Advanced Operations (24 Hours)

### Learning Objectives
By the end of this level, candidates can:
- Deploy and operate ZTA Core in production (IL4/IL5)
- Implement multi-cluster SPIRE federation (automated)
- Configure air-gap deployment and Iron Bank synchronization
- Enable FIPS 140-3 mode end-to-end
- Design and operate continuous OSCAL evidence pipeline
- Troubleshoot complex issues (mTLS, policy conflicts, federation)
- Perform upgrades and disaster recovery
- Prepare for and support ATO/cATO assessments

### Module Breakdown

| Module | Duration | Topics | Lab |
|--------|----------|--------|-----|
| **3.1** Production Deployment Patterns | 3 hrs | GitOps (ArgoCD); overlays; secrets management; external-secrets; cert-manager; HA; DR | Prod deploy |
| **3.2** Multi-Cluster Federation | 3 hrs | TrustBundleSync operator; ClusterSet; automated bundle exchange; cross-domain mTLS; CDS integration | 3-cluster lab |
| **3.3** Air-Gap & Iron Bank Operations | 3 hrs | oras bundles; `ztactl airgap`; IB registry sync; disconnected STIG scan; evidence generation | Air-gap deploy |
| **3.4** FIPS 140-3 End-to-End | 3 hrs | BoringCrypto Go; aws-lc-rs Rust; kernel FIPS mode; OpenSSL provider; validation; troubleshooting | FIPS cluster |
| **3.5** Continuous Evidence & cATO | 3 hrs | PolicyEvidenceCollector webhook mode; POA&M automation; OSCAL refresh; Grafana dashboard; AO briefing | Evidence pipeline |
| **3.6** Advanced Troubleshooting | 3 hrs | mTLS failures; SPIRE registration issues; Cedar policy conflicts; Cilium policy debug; Hubble analysis | 5 debug scenarios |
| **3.7** Upgrades & Lifecycle | 3 hrs | Helm upgrade strategy; CRD migration; data migration; rollback; version skew policy; testing | Upgrade drill |
| **3.8** ATO/cATO Support | 3 hrs | Evidence package prep; AO walkthrough; risk acceptance; POA&M management; continuous monitoring | Mock AO review |

### Lab Environment
- **Platform:** 3-cluster environment (NIPR, SIPR, Management) — cloud or bare metal
- **Classification:** CUI + SECRET namespaces
- **Air-Gap:** Fully disconnected network segment
- **FIPS:** Kernel with `fips=1` boot parameter
- **Tools:** Full ZTA Core stack + `ztactl` + observability stack (Grafana, Loki, Tempo)

### Exam: ZCCE-300
**Scenario-Based Practical Exam (4 hours, 6 scenarios, 80% pass)**

| Scenario | Description | Time |
|----------|-------------|------|
| **1** | **Multi-Cluster Federation Failure:** Trust bundles not syncing between NIPR/SIPR. Diagnose and fix. | 40 min |
| **2** | **Air-Gap Deployment:** Deploy ZTA Core v0.3.0 to disconnected cluster using oras bundle. Validate all components. | 40 min |
| **3** | **FIPS Mode Issue:** Workload mTLS failing in FIPS cluster. Identify crypto mismatch and resolve. | 40 min |
| **4** | **Policy Conflict:** Cedar deny blocking legitimate cross-namespace access. Trace, debug, write fix. | 40 min |
| **5** | **Evidence Pipeline Break:** PolicyEvidenceCollector not updating OSCAL after Gatekeeper change. Fix webhook. | 40 min |
| **6** | **AO Review Simulation:** Present 30-min evidence walkthrough to instructor (role-playing AO). Answer questions. | 40 min |

**Grading:** Instructor-evaluated rubric (technical accuracy, process, communication, time management).

---

## Certification Administration

### Registration & Scheduling
- **Portal:** `training.ztacore.io` (LMS)
- **Cohorts:** Monthly for Level 1; Quarterly for Level 2-3
- **Private Cohorts:** Available for Tier 1-2 partners (min 8 students)
- **Waitlist:** Auto-notification when seats open

### Pricing
| Tier | Level 1 | Level 2 | Level 3 | Recertification |
|------|---------|---------|---------|-----------------|
| **Public** | $2,500 | $2,500 | $2,500 | $1,000 |
| **Tier 3 Partner** | 3 seats free | 2 seats free | 1 seat free | 50% off |
| **Tier 2 Partner** | 10 seats free | 5 seats free | 2 seats free | Free |
| **Tier 1 Partner** | Unlimited | Unlimited | Unlimited | Free |

### Digital Badges & Verification
- **Platform:** Credly / Open Badges 2.0
- **Badge Metadata:** Level, issue date, expiration, verification URL
- **Verification:** `verify.ztacore.io/badge/<badge-id>`
- **LinkedIn Integration:** One-click badge sharing

### Recertification Requirements
| Level | Requirement | Frequency |
|-------|-------------|-----------|
| **1** | Delta training (2 hrs) + exam (20 questions) | Annual |
| **2** | Delta training (4 hrs) + practical (2 scenarios) | Annual |
| **3** | Delta training (8 hrs) + scenario (1 new scenario) | Annual |

**Delta Content:** New features, policy changes, CLI updates, compliance updates.

---

## Instructor Requirements

| Level | Instructor Qualifications |
|-------|---------------------------|
| **1** | ZCCE Level 2+; 2+ ZTA Core deployments; teaching experience |
| **2** | ZCCE Level 3; 5+ production deployments; Cedar/Rego expertise |
| **3** | ZCCE Level 3; 10+ IL4/IL5 deployments; AO support experience; cleared (for SCIF labs) |

**Instructor Certification:** Annual train-the-trainer (16 hrs) + audit teach.

---

## Partner Enablement Integration

| Partner Tier | Level 1 | Level 2 | Level 3 | Train-the-Trainer |
|--------------|---------|---------|---------|-------------------|
| **Strategic OEM** | ✅ Unlimited | ✅ Unlimited | ✅ Unlimited | ✅ 2 seats/yr |
| **Certified Reseller** | ✅ 10 seats/yr | ✅ 5 seats/yr | ✅ 2 seats/yr | ✅ 1 seat/yr |
| **Authorized Partner** | ✅ 3 seats/yr | ✅ 1 seat/yr | ❌ | ❌ |
| **Referral Partner** | ✅ 1 seat/yr | ❌ | ❌ | ❌ |

**Partner Portal:** Tracks team certifications, expiration, training credits.

---

## Curriculum Development Roadmap

| Quarter | Milestone |
|---------|-----------|
| **Q1 2027** | Level 1 GA (public + partner cohorts) |
| **Q2 2027** | Level 2 GA; Level 1 recertification v0.2 |
| **Q3 2027** | Level 3 GA (SCIF-capable); Instructor certification |
| **Q4 2027** | Specialization tracks: "Cedar Expert", "Air-Gap Ops", "cATO Engineer" |
| **2028** | University partnership; DoD 8140 mapping; International localization |

---

## Sample Marketing Copy

> **Become a ZTA Core Certified Engineer**
> 
> The DoD's 2027 Zero Trust mandate is creating unprecedented demand for engineers who can deploy, operate, and authorize cloud-native Zero Trust architectures. ZCCE validates your expertise on the only open-source distribution that combines SPIRE identity, Cedar runtime ABAC, Cilium microsegmentation, and automated OSCAL evidence — all in one STIG-hardened stack.
> 
> **Three Levels. Real Skills. DoD-Recognized.**
> - **Level 1:** Deploy and configure the full stack
> - **Level 2:** Author Cedar/Rego policies for classification and compliance
> - **Level 3:** Operate at IL5, air-gap, FIPS, and cATO readiness
> 
> **Partners:** Get free seats with Tier 2+ partnership. Build your practice on the standard the DoD is adopting.

---

**END OF ZCCE CERTIFICATION CURRICULUM**

*Update per version release. Coordinate with partner program for seat allocations.*