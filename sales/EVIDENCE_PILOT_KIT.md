# ZTA Core Distro — Evidence Pilot Kit

**Version:** 1.0  
**Classification:** Sales/SE Confidential  
**Purpose:** Standardized 2-week pilot to generate AO-ready OSCAL evidence

---

## Pilot Overview

| Attribute | Detail |
|-----------|--------|
| **Duration** | 2 weeks (10 business days) |
| **Scope** | 1 namespace, 1 application, 1 classification (CUI recommended) |
| **Team** | 1 ZTA Core SE + 1 Customer Engineer |
| **Environment** | Customer's existing Kubernetes cluster (or kind for pre-deployment) |
| **Deliverable** | OSCAL Component Definition + STIG Report + POA&M Draft + AO Briefing |
| **Cost** | Free for qualified opportunities (Professional+ path) |

---

## Pilot Prerequisites (Customer Provides)

| Requirement | Detail | Verification |
|-------------|--------|--------------|
| **Kubernetes Cluster** | v1.28+; CNI compatible with Cilium (or bring own CNI) | `kubectl version`; `cilium preflight` |
| **Helm 3.x** | For chart deployment | `helm version` |
| **Container Registry Access** | Pull from GHCR (public) or Iron Bank (if listed) | `docker pull ghcr.io/ztacore/...` |
| **Namespace** | Dedicated namespace for pilot (e.g., `zta-pilot`) | `kubectl create ns zta-pilot` |
| **Sample Application** | 2-3 tier app (frontend, API, database) with manifests | YAML/Helm charts provided by customer |
| **Classification Target** | CUI (recommended) or SECRET | Label: `classification: cui` |
| **Engineer Access** | 1 engineer with cluster-admin or namespace-admin | Kubeconfig provided |
| **AO/ISSO Contact** | For evidence review (Week 2) | Intro email by Day 3 |

---

## Pilot Timeline (Day-by-Day)

### Week 1: Deploy & Configure

| Day | Activity | Owner | Artifact |
|-----|----------|-------|----------|
| **Day 1** | **Kickoff & Environment Validation** | SE + Cust Eng | Signed pilot charter; cluster access verified |
| | • Verify cluster meets prerequisites | | |
| | • Review sample application architecture | | |
| | • Define classification policy scope | | |
| | • Set up Slack channel for pilot comms | | |
| **Day 2** | **ZTA Core Deployment** | SE | Deployed stack; `ztactl status` green |
| | • `helm install zta-core charts/ztacore -n zta-system` | | |
| | • Configure SPIRE trust domain (e.g., `pilot.example.mil`) | | |
| | • Enable Cilium mTLS (tunnel mode) | | |
| | • Deploy Gatekeeper + Cedar sidecar | | |
| | • Deploy ClassificationLabeler | | |
| | • Verify all pods Ready | | |
| **Day 3** | **Workload Onboarding** | SE + Cust Eng | App deployed; SPIFFE IDs issued |
| | • Deploy sample app to `zta-pilot` namespace | | |
| | • Configure SPIRE registration entries for workloads | | |
| | • Verify workload X.509-SVID issuance | | |
| | • Test mTLS between tiers (frontend→API→DB) | | |
| **Day 4** | **Admission Control Policies** | SE | Gatekeeper constraints active |
| | • Deploy STIG baseline constraints (no-privileged, etc.) | | |
| | • Deploy classification constraints (no CUI→SECRET) | | |
| | • Test violations (blocked pods) | | |
| | • Document policy set for evidence | | |
| **Day 5** | **Runtime Authorization (Cedar)** | SE | Cedar policies active; decisions logged |
| | • Write Cedar policies for: | | |
| |   - Workload A (CUI) READ Workload B (CUI) → ALLOW | | |
| |   - Workload A (CUI) WRITE Workload B (CUI) → DENY | | |
| |   - Cross-namespace access control | | |
| | • Test allow/deny scenarios | | |
| | • Verify audit logging | | |

### Week 2: Evidence Generation & Review

| Day | Activity | Owner | Artifact |
|-----|----------|-------|----------|
| **Day 6** | **STIG Compliance Scan** | SE | STIG Report (SARIF + HTML) |
| | • Run `make stig-scan` against pilot namespace | | |
| | • Review findings; categorize (false positive, risk accept, remediate) | | |
| | • Generate remediation plan for high/medium | | |
| **Day 7** | **OSCAL Evidence Generation** | SE | OSCAL Component Definition (JSON) |
| | • Run `ztactl evidence -o oscal-pilot.json` | | |
| | • Validate OSCAL 1.1.3 schema compliance | | |
| | • Map components to NIST 800-53 Rev 5 controls | | |
| |   - SC-7 (Boundary Protection) | | |
| |   - IA-2 (Identification & Authentication) | | |
| |   - AC-3 (Access Enforcement) | | |
| |   - CM-2 (Baseline Configuration) | | |
| **Day 8** | **POA&M Draft Generation** | SE + Cust Eng | POA&M (OSCAL + Excel) |
| | • Auto-generate POA&M from STIG findings + OSCAL gaps | | |
| | • Assign: Task, Responsible, Milestone, Status | | |
| | • Prioritize: Critical → High → Medium → Low | | |
| | • Review with ISSO for accuracy | | |
| **Day 9** | **AO/ISSO Evidence Review** | SE + AO/ISSO | Review Meeting Notes; Sign-off Email |
| | • 60-min walkthrough with AO/ISSO | | |
| | • Present: Architecture, Policies, STIG, OSCAL, POA&M | | |
| | • Address questions: "Is this sufficient for interim ATO?" | | |
| | • Document feedback & gaps | | |
| **Day 10** | **Pilot Closeout & Next Steps** | SE + PM | Pilot Report; Proposal for Professional Edition |
| | • Compile Pilot Report (all artifacts + lessons learned) | | |
| | • Present Professional Edition proposal (3-5 clusters) | | |
| | • Define Phase 2 scope (classification expansion) | | |
| | • Capture customer testimonial (with permission) | | |

---

## Pilot Artifacts Checklist

| Artifact | Format | Description | AO-Relevant? |
|----------|--------|-------------|--------------|
| **Pilot Charter** | PDF | Scope, timeline, success criteria, contacts | ✅ |
| **Architecture Diagram** | Draw.io/PDF | Pilot namespace with ZTA Core components | ✅ |
| **SPIRE Registration Entries** | YAML | Workload identities, trust domain | ✅ |
| **Cilium Network Policies** | YAML | mTLS, L3/L4/L7 policies | ✅ |
| **Gatekeeper Constraints** | YAML | STIG + Classification admission policies | ✅ |
| **Cedar Policies** | Cedar | Runtime ABAC policies (human-readable) | ✅ |
| **Classification Labels** | YAML | Resource labels applied by Labeler | ✅ |
| **STIG Scan Report** | SARIF + HTML | kube-bench + Checkov + Trivy results | ✅ |
| **OSCAL Component Definition** | JSON | `oscal-pilot.json` — valid OSCAL 1.1.3 | ✅ |
| **NIST 800-53 Control Mapping** | YAML/Excel | Component → Control traceability | ✅ |
| **POA&M** | OSCAL + Excel | Plan of Action & Milestones | ✅ |
| **Cedar Audit Logs** | JSONL | Allow/deny decisions with context | ✅ |
| **AO Review Meeting Notes** | PDF | Questions, decisions, gaps | ✅ |
| **Pilot Closeout Report** | PDF | Summary, metrics, next steps, proposal | ✅ |

---

## Success Criteria (Must-Have for Pilot Win)

| Criterion | Measurement | Target |
|-----------|-------------|--------|
| **Deployment Success** | All ZTA Core components Ready | 100% |
| **Workload Identity** | All pilot workloads have SPIFFE IDs | 100% |
| **mTLS Operational** | All tier-to-tier traffic encrypted | 100% |
| **Admission Control** | STIG violations blocked at deploy | ≥ 3 test cases |
| **Runtime ABAC** | Cedar allow/deny decisions logged | ≥ 5 test cases |
| **Classification Enforcement** | No-read-up/no-write-down enforced | 100% |
| **STIG Scan** | Zero Critical findings; High ≤ 2 (with mitigation) | ✅ |
| **OSCAL Validity** | Passes OSCAL 1.1.3 schema validation | ✅ |
| **Control Coverage** | Maps to ≥ 4 NIST 800-53 controls | ✅ |
| **AO Acceptance** | AO/ISSO confirms evidence usable for interim ATO | ✅ |
| **Customer Satisfaction** | Pilot team rates ≥ 4/5 | ✅ |

---

## Pilot Charter Template

```
# ZTA Core Evidence Pilot Charter

**Program:** [Program Name]
**Classification:** [CUI / SECRET / TOP SECRET]
**Pilot Namespace:** [namespace]
**Target Application:** [App Name / Description]
**Pilot Dates:** [Start] - [End] (10 business days)

## Success Criteria
☐ Deploy ZTA Core stack in pilot namespace
☐ Onboard target application with SPIFFE identities
☐ Enforce mTLS between all application tiers
☐ Deploy STIG + Classification admission policies
☐ Author and test Cedar runtime ABAC policies
☐ Generate STIG compliance report
☐ Generate OSCAL component definition
☐ Map to NIST 800-53 controls (SC-7, IA-2, AC-3, CM-2 minimum)
☐ Produce POA&M draft
☐ AO/ISSO review confirms evidence usability

## Team
**ZTA Core SE:** [Name, Email, Slack]
**Customer Engineer:** [Name, Email, Slack]
**AO/ISSO Contact:** [Name, Email] (for Day 9 review)
**Program Manager:** [Name, Email] (for Day 10 closeout)

## Environment
**Cluster:** [Name/URL]
**K8s Version:** [v1.xx]
**CNI:** [Current CNI / Plan for Cilium]
**Registry Access:** [GHCR / Iron Bank / Private]
**Sample App:** [Description + Manifest Location]

## Risks & Mitigations
| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| CNI conflict with Cilium | Medium | High | Pre-flight check Day 1; fallback: Cilium chaining mode |
| SPIRE registration failures | Low | High | Pre-validate K8s SA tokens; debug Day 2 |
| AO unavailable Day 9 | Medium | Medium | Schedule Day 3; have backup reviewer |
| STIG findings overwhelming | Low | Medium | Pre-scan baseline Day 0; focus on pilot namespace only |

## Signatures
**ZTA Core SE:** _________________________ Date: ________
**Customer Engineer:** _________________________ Date: ________
**Program Manager:** _________________________ Date: ________
```

---

## Common Pilot Scenarios (Pick One)

| Scenario | Application Profile | Classification | Key Policies to Demo |
|----------|-------------------|----------------|---------------------|
| **Scenario A: Microservices Mesh** | 5+ services, gRPC/REST, PostgreSQL | CUI | Service-to-service mTLS; Cedar: `READ` allow, `WRITE` deny by classification |
| **Scenario B: Data Pipeline** | Ingest → Transform → Store (Kafka, Spark, S3) | CUI | Namespace isolation; classification labeling on PVCs; cross-namespace deny |
| **Scenario C: Legacy Lift-and-Shift** | Single monolith + sidecar proxy | SECRET | Privileged container denial; SPIRE identity for legacy app; mTLS to DB |
| **Scenario C: Cross-Domain (NIPR→SIPR)** | Two namespaces simulating NIPR/SIPR | CUI + SECRET | TrustBundleSync; Cedar cross-domain policy; CDS approval simulation |

---

## SE Pilot Prep Checklist (Day -1)

- [ ] Confirm cluster access (kubeconfig test)
- [ ] Verify GHCR/Iron Bank pull permissions
- [ ] Pre-pull all ZTA Core images to local registry (air-gap ready)
- [ ] Prepare sample Cedar policies for customer's use case
- [ ] Prepare classification label values (CUI, SECRET, TS, etc.)
- [ ] Set up Slack channel (`#zta-pilot-[program]`)
- [ ] Schedule Day 9 AO review (calendar invite sent by Day 3)
- [ ] Print Pilot Charter (2 copies) for signatures Day 1
- [ ] Verify `ztactl` binary on laptop (latest release)
- [ ] Prepare OSCAL validation script (`oscal-cli validate`)

---

## Pilot Objection Handling

| Objection | Response |
|-----------|----------|
| **"We can't give cluster-admin"** | "Namespace-admin is sufficient. We only deploy to pilot namespace + `zta-system` (cluster-scoped CRDs). We can provide manifests for your team to apply." |
| **"Our CNI isn't Cilium-compatible"** | "Cilium runs in chaining mode alongside most CNIs (Calico, Flannel, AWS VPC, Azure CNI). We'll validate Day 1." |
| **"We don't have a sample app ready"** | "We provide demo workloads (`demo/workloads/demo-apps.yaml`) — 3-tier app with manifests. Takes 10 min to deploy." |
| **"AO won't attend Day 9"** | "We'll record the walkthrough and send artifacts. ISSO or delegate works. Goal: get feedback, not formal sign-off." |
| **"2 weeks is too long"** | "We can compress to 1 week if engineering time is blocked. Standard is 2 weeks for thorough evidence." |
| **"We're air-gapped"** | "We bring air-gap bundle (oras) on USB/hardened laptop. Same process, no internet needed." |
| **"We need SECRET classification"** | "Pilot works at any classification. CUI recommended for speed (fewer CDS approvals). SECRET adds 2 days for cross-domain setup." |

---

## Post-Pilot: Phase 2 Proposal Template

```
# Phase 2: Classification Expansion Proposal

**Based on Pilot Results:** [Program Name] - [Date]

## Pilot Outcomes
- ✅ [List all success criteria met]
- 📊 Metrics: [STIG findings, OSCAL controls, Cedar decisions, etc.]
- 💬 AO Feedback: "[Quote or summary]"

## Phase 2 Scope: Full CUI Enclave
**Target:** All CUI workloads in [Program] (~[X] namespaces, [Y] clusters)
**Timeline:** 8 weeks (Weeks 1-2: Foundation, Weeks 3-6: Migration, Weeks 7-8: Validation)

### Deliverables
1. **ClassificationLabeler** deployment across all CUI namespaces
2. **Cedar Policy Library** for CUI: no-read-up, no-write-down, need-to-know
3. **Continuous OSCAL Evidence** pipeline (PolicyEvidenceCollector webhook-driven)
4. **Automated POA&M** updates from STIG + policy drift
5. **Professional Edition** subscription ([N] clusters)

### Investment
| Component | Qty | Unit | Extended |
|-----------|-----|------|----------|
| Professional Edition | [N] | $75K/cluster/yr | $XXXK/yr |
| Implementation Services | 1 | Fixed | $XXK |
| ZCCE Training | [M] seats | $2,500 | $XXK |
| **Year 1 Total** | | | **$XXXK** |

### Success Metrics (90 Days)
- Zero classification violations across CUI enclave
- OSCAL evidence refresh < 1 hour after policy change
- STIG compliance > 95% (automated remediation for known patterns)
- AO accepts continuous evidence for cATO package

### Next Steps
1. Execute Professional Edition order (via [Vehicle: OTA/GSA/Iron Bank])
2. Schedule Phase 2 kickoff (target: [Date])
3. Assign dedicated SE for 8-week engagement
```

---

## Pilot Metrics Dashboard (Internal Tracking)

| Metric | Target | Actual | Program 1 | Program 2 | Program 3 |
|--------|--------|--------|-----------|-----------|-----------|
| **Pilots Initiated** | 5/Qtr | — | | | |
| **Pilots Completed** | 100% | — | | | |
| **AO Acceptance Rate** | > 80% | — | | | |
| **Conversion to Professional** | > 60% | — | | | |
| **Avg Pilot Duration** | 10 days | — | | | |
| **Avg Clusters in Phase 2** | 3-5 | — | | | |
| **Avg Phase 2 ARR** | $225K | — | | | |
| **Customer NPS (Pilot)** | > 50 | — | | | |

---

**END OF EVIDENCE PILOT KIT**

*This kit is the primary "land" motion. Every SE should be certified to run it. Update per pilot learnings.*