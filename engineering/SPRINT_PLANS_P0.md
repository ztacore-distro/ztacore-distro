# ZTA Core Distro — P0 Technical Gap Sprint Plans

**Version:** 1.0  
**Classification:** Engineering Internal  
**Sprint Cycle:** 2-week sprints  
**Target:** Q1 2027 GA for all P0 items

---

## Sprint Calendar Overview

```
NOV 2026          DEC 2026          JAN 2027          FEB 2027          MAR 2027
──────────────────────────────────────────────────────────────────────────────────
Sprint 1 (Nov 24) Sprint 3 (Dec 8)  Sprint 5 (Jan 5)  Sprint 7 (Jan 19) Sprint 9 (Feb 16)
├── Iron Bank 1   ├── Iron Bank 3   ├── FIPS 3        ├── Air-Gap 3     ├── Multi-Cluster 1
├── FIPS 1        ├── FIPS 2        ├── Air-Gap 1     ├── CNCF Prep     ├── Cedar LSP 1
└── CNCF 1        └── CNCF 2        └── CNCF 3        └── CNCF 4        └── Hardened Images

Sprint 2 (Dec 8)  Sprint 4 (Dec 22) Sprint 6 (Jan 19) Sprint 8 (Feb 2)  Sprint 10 (Mar 2)
├── Iron Bank 2   ├── Iron Bank 4   ├── FIPS 4        ├── Air-Gap 4     ├── Multi-Cluster 2
├── FIPS 1 cont   ├── FIPS 2 cont   ├── Air-Gap 2     ├── CNCF 4 cont   ├── Cedar LSP 2
└── CNCF 1 cont   └── CNCF 2 cont   └── CNCF 3 cont   └── Hardened 1    └── Cont. OSCAL 1

                                              Sprint 11 (Mar 16) Sprint 12 (Mar 30)
                                              ├── Multi-Cluster 3  ├── GA PREP
                                              ├── Cedar LSP 3      ├── All P0 GA
                                              └── Cont. OSCAL 2    └── Demo/Launch
```

---

## P0 Gap 1: Iron Bank Submission (8 Weeks / 4 Sprints)

### Sprint 1-2: Image Preparation & Hardening (Weeks 1-4)

#### Sprint 1 Goals (Week 1-2)
- [ ] Audit all images in `charts/ztacore/values.yaml` against Iron Bank approved list
- [ ] Identify non-compliant base images; create migration plan to UBI 9 / distroless
- [ ] Set up multi-arch build pipeline (amd64/arm64) for all components
- [ ] Generate SBOMs (SPDX + CycloneDX) via syft for all images
- [ ] Implement cosign keyless signing in CI (GitHub OIDC → Fulcio → Rekor)

#### Sprint 1 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| IB-1.1 | Image inventory spreadsheet | DevOps | 2d | — | All 47 images cataloged with source, digest, base |
| IB-1.2 | Base image migration plan | DevOps | 3d | IB-1.1 | Decision doc: UBI 9 vs. distroless per component |
| IB-1.3 | Multi-arch build matrix | DevOps | 3d | IB-1.2 | GitHub Action builds amd64+arm64 for test component |
| IB-1.4 | SBOM generation pipeline | DevOps | 2d | IB-1.3 | `syft` runs in CI, outputs SPDX + CycloneDX to artifacts |
| IB-1.5 | Cosign keyless signing | DevOps | 2d | IB-1.4 | Images signed via GitHub OIDC; verified in Rekor |

#### Sprint 2 Goals (Week 3-4)
- [ ] Rebase all components on approved base images
- [ ] Harden container images (non-root, read-only rootfs, dropped caps, distroless)
- [ ] Run Trivy scans: Zero CVEs > Medium
- [ ] Run Checkov against DoD policies: Zero critical/high
- [ ] Create Iron Bank values file (`values-ironbank.yaml`)

#### Sprint 2 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| IB-2.1 | Rebase SPIRE on UBI 9 | Backend | 3d | IB-1.2 | SPIRE image builds, passes smoke test |
| IB-2.2 | Rebase Cilium on distroless | Backend | 3d | IB-1.2 | Cilium image builds, passes connectivity test |
| IB-2.3 | Rebase Gatekeeper/OPA | Backend | 2d | IB-1.2 | Gatekeeper image builds, admits test pod |
| IB-2.4 | Rebase Cedar sidecar | Backend | 2d | IB-1.2 | Cedar image builds, evaluates test policy |
| IB-2.5 | Rebase operators (3x) | Backend | 3d | IB-1.2 | All 3 operator images build, start cleanly |
| IB-2.6 | Hardening checklist per image | SecEng | 2d | IB-2.1-2.5 | Non-root, ro-rootfs, caps dropped, no shell |
| IB-2.7 | Trivy scan gate in CI | SecEng | 1d | IB-2.6 | CI fails on CVE > Medium; all images pass |
| IB-2.8 | Checkov DoD policy gate | SecEng | 1d | IB-2.6 | CI fails on critical/high; all charts pass |
| IB-2.9 | Create values-ironbank.yaml | Platform | 2d | IB-2.1-2.5 | Values file with IB registry, FIPS opts, resource limits |

---

### Sprint 3-4: Helm Chart Hardening & Submission (Weeks 5-8)

#### Sprint 3 Goals (Week 5-6)
- [ ] `helm lint` + `kube-score` > 9/10 for all charts
- [ ] Generate `values.schema.json` for all configurables
- [ ] Test install on IB-mirrored registry (kind + IB registry mirror)
- [ ] Document all values with descriptions, types, defaults

#### Sprint 3 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| IB-3.1 | Helm lint + kube-score CI gate | Platform | 2d | IB-2.9 | All charts score > 9/10 in CI |
| IB-3.2 | JSON schema generation | Platform | 2d | IB-2.9 | `helm schema` generates valid JSON for all charts |
| IB-3.3 | IB registry mirror test env | DevOps | 3d | IB-2.9 | Kind cluster pulls from IB mirror; full deploy succeeds |
| IB-3.4 | Values documentation generator | TechWriter | 2d | IB-3.2 | Auto-generated `VALUES.md` with all 200+ parameters |
| IB-3.5 | Dependency pinning audit | Platform | 1d | IB-2.9 | All subcharts pinned to IB-available versions |

#### Sprint 4 Goals (Week 7-8)
- [ ] Run STIG scan (`compliance/stig/scan.sh`) → SARIF + HTML report
- [ ] Generate OSCAL component-definition via `ztactl evidence`
- [ ] Create POA&M template pre-populated with known findings
- [ ] Submit to Iron Bank portal; iterate on findings
- [ ] Document IB maintenance runbook

#### Sprint 4 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| IB-4.1 | STIG scan automation | SecEng | 2d | IB-3.3 | `make stig-scan` produces SARIF + HTML in CI artifacts |
| IB-4.2 | OSCAL evidence generation | Backend | 2d | IB-3.3 | `ztactl evidence -o oscal.json` produces valid OSCAL 1.1.3 |
| IB-4.3 | NIST 800-53 mapping validation | Compliance | 2d | IB-4.2 | All controls mapped; no orphan components |
| IB-4.4 | POA&M template generation | Compliance | 1d | IB-4.1 | Template with findings → tasks → milestones → status |
| IB-4.5 | Iron Bank submission package | PM | 1d | IB-4.1-4.4 | All artifacts packaged per IB checklist |
| IB-4.6 | IB portal submission | PM | 1d | IB-4.5 | Submitted; tracking number received |
| IB-4.7 | Findings iteration (2-3 rounds) | All | 5d | IB-4.6 | All findings resolved; IB status = "Approved" |
| IB-4.8 | IB sync automation | DevOps | 2d | IB-4.7 | GitHub Action → IB webhook on tag push |
| IB-4.9 | IB maintenance runbook | TechWriter | 2d | IB-4.8 | `docs/operations/ironbank-maintenance.md` published |

---

## P0 Gap 2: FIPS 140-3 Module Integration (12 Weeks / 6 Sprints)

### Sprint 1-2: Go Toolchain & BoringCrypto (Weeks 1-4)

#### Sprint 1 Goals (Week 1-2)
- [ ] Upgrade all Go modules to 1.23+ (boringcrypto build tag)
- [ ] Build all operators/CLI with `-tags=boringcrypto`
- [ ] Verify FIPS mode: `go version -m | grep FIPS`
- [ ] Add FIPS build matrix to CI (standard + boringcrypto)

#### Sprint 1 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| FIPS-1.1 | Go 1.23 upgrade all modules | Backend | 3d | — | `go.mod` updated; all tests pass |
| FIPS-1.2 | BoringCrypto build tags | Backend | 2d | FIPS-1.1 | `go build -tags=boringcrypto` succeeds for all bins |
| FIPS-1.3 | FIPS verification script | Backend | 1d | FIPS-1.2 | Script confirms `GOEXPERIMENT=boringcrypto` active |
| FIPS-1.4 | CI build matrix (std + fips) | DevOps | 2d | FIPS-1.2 | GitHub Action runs both; artifacts separated |
| FIPS-1.5 | Crypto primitives audit | SecEng | 2d | FIPS-1.1 | No non-FIPS crypto (md5, sha1, rc4, etc.) in code |

#### Sprint 2 Goals (Week 3-4)
- [ ] Integrate BoringSSL for gRPC/mTLS in SPIRE, operators
- [ ] Verify TLS 1.3 only; FIPS-approved cipher suites
- [ ] Test SPIRE server/agent with BoringSSL
- [ ] Document FIPS build process

#### Sprint 2 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| FIPS-2.1 | SPIRE BoringSSL integration | Backend | 3d | FIPS-1.2 | SPIRE server/agent start with BoringSSL; mTLS works |
| FIPS-2.2 | Operator gRPC with BoringSSL | Backend | 2d | FIPS-1.2 | All 3 operators serve gRPC over FIPS TLS |
| FIPS-2.3 | ztactl CLI FIPS build | Backend | 1d | FIPS-1.2 | `ztactl` binary built with boringcrypto; works |
| FIPS-2.4 | TLS cipher suite validation | SecEng | 2d | FIPS-2.1 | Only FIPS-approved suites negotiated (test with `openssl s_client`) |
| FIPS-2.5 | FIPS build documentation | TechWriter | 1d | FIPS-2.1 | `docs/development/fips-build.md` published |

---

### Sprint 3-4: Container Images & Crypto Policy (Weeks 5-8)

#### Sprint 3 Goals (Week 5-6)
- [ ] Base images: UBI 9 FIPS / distroless-fips for all components
- [ ] Cilium: Compile with BoringSSL (cilium build supports this)
- [ ] Gatekeeper/OPA: Go boringcrypto (OPA 0.68+ supports)
- [ ] Cedar (Rust): Use `aws-lc-rs` (FIPS-validated)

#### Sprint 3 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| FIPS-3.1 | UBI 9 FIPS base images | DevOps | 2d | FIPS-2.1 | All Dockerfiles use `registry.access.redhat.com/ubi9/fips` |
| FIPS-3.2 | Cilium BoringSSL build | Backend | 3d | FIPS-3.1 | Cilium image builds with BoringSSL; datapath encrypts |
| FIPS-3.3 | Gatekeeper/OPA boringcrypto | Backend | 2d | FIPS-3.1 | Gatekeeper image builds; admission webhook works |
| FIPS-3.4 | Cedar aws-lc-rs integration | Backend | 3d | FIPS-3.1 | Cedar sidecar builds with `aws-lc-rs`; policy eval works |
| FIPS-3.5 | Distroless-fips variants | DevOps | 2d | FIPS-3.1 | Distroless FIPS images for operators + CLI |

#### Sprint 4 Goals (Week 7-8)
- [ ] Kernel: `fips=1` boot parameter documentation
- [ ] OpenSSL: `provider=FIPS` in `openssl.cnf`
- [ ] Run NIST CAVP tests (automated in CI)
- [ ] Document: "FIPS Mode Deployment Guide"

#### Sprint 4 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| FIPS-4.1 | Kernel FIPS mode docs | Platform | 1d | FIPS-3.1 | `docs/operations/fips-kernel-mode.md` with grub config |
| FIPS-4.2 | OpenSSL FIPS provider config | Platform | 1d | FIPS-3.1 | `openssl.cnf` with `fipsmodule.cnf` include |
| FIPS-4.3 | NIST CAVP test automation | SecEng | 3d | FIPS-3.2-3.4 | CI runs CAVP vectors; all pass |
| FIPS-4.4 | FIPS deployment guide | TechWriter | 2d | FIPS-4.1-4.3 | `docs/operations/fips-deployment-guide.md` complete |
| FIPS-4.5 | Third-party validation quote | PM | 1d | FIPS-4.3 | Quote from accredited lab (e.g., Corsec, atsec) |
| FIPS-4.6 | Iron Bank FIPS image variants | DevOps | 2d | FIPS-4.3 | Separate image tags `-fips` pushed to IB registry |

---

### Sprint 5-6: Validation & Customer Evidence (Weeks 9-12)

#### Sprint 5 Goals (Week 9-10)
- [ ] End-to-end FIPS cluster deployment (kind + FIPS kernel)
- [ ] Validate all components: SPIRE, Cilium, Gatekeeper, Cedar, operators
- [ ] Run STIG scan in FIPS mode
- [ ] Generate OSCAL evidence in FIPS mode

#### Sprint 5 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| FIPS-5.1 | FIPS kind cluster setup | DevOps | 2d | FIPS-4.4 | Kind with `fips=1` kernel; all images pull |
| FIPS-5.2 | Full stack FIPS deploy | Platform | 3d | FIPS-5.1 | `make deploy-fips` succeeds; all pods Ready |
| FIPS-5.3 | mTLS verification | Backend | 2d | FIPS-5.2 | Workload-to-workload mTLS uses FIPS ciphers |
| FIPS-5.4 | Policy eval verification | Backend | 1d | FIPS-5.2 | Cedar + Gatekeeper evaluate policies correctly |
| FIPS-5.5 | STIG scan FIPS mode | SecEng | 2d | FIPS-5.2 | Scan passes; no FIPS-related findings |
| FIPS-5.6 | OSCAL evidence FIPS mode | Backend | 1d | FIPS-5.2 | `ztactl evidence` works; valid OSCAL output |

#### Sprint 6 Goals (Week 11-12)
- [ ] Customer FIPS validation evidence package
- [ ] Third-party lab engagement (if budget approved)
- [ ] Update all docs with FIPS status
- [ ] GA decision: FIPS validated vs. FIPS ready

#### Sprint 6 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| FIPS-6.1 | Customer evidence package | Compliance | 3d | FIPS-5.5-5.6 | PDF: FIPS mode config, CAVP results, STIG report, OSCAL |
| FIPS-6.2 | Lab engagement decision | PM | 1d | FIPS-6.1 | Go/No-Go on third-party validation (budget-dependent) |
| FIPS-6.3 | Docs FIPS status update | TechWriter | 1d | FIPS-6.1 | All READMEs, guides reflect FIPS GA status |
| FIPS-6.4 | GA release tag (v0.2.0-fips) | PM | 1d | FIPS-6.1 | Git tag; release notes; images pushed |

---

## P0 Gap 3: CNCF Sandbox Acceptance (4 Weeks / 2 Sprints)

### Sprint 1: Application Finalization (Week 1-2)

#### Sprint 1 Goals
- [ ] Replace placeholder adopters in `CNCF_SANDBOX.md` with real names
- [ ] Collect 3+ letters of support (DoD programs, primes, CNCF members)
- [ ] Ensure all checklist items ✅ (governance, security, COC, TSC)
- [ ] Submit via CNCF portal

#### Sprint 1 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| CNCF-1.1 | Real adopter names + contacts | Founder | 2d | — | 3+ programs named; contacts for CNCF verification |
| CNCF-1.2 | Letters of support | Founder | 3d | CNCF-1.1 | 3+ signed letters (PDF) from adopters/primes/CNCF members |
| CNCF-1.3 | Checklist final review | Maintainer | 1d | — | All 15 items in CNCF_SANDBOX.md checked |
| CNCF-1.4 | Governance doc alignment | Maintainer | 1d | CNCF-1.3 | `GOVERNANCE.md` matches CNCF requirements (TSC, COC, etc.) |
| CNCF-1.5 | Security policy review | SecEng | 1d | CNCF-1.3 | `SECURITY.md` has vulnerability disclosure, SLSA info |
| CNCF-1.6 | CNCF portal submission | Founder | 1d | CNCF-1.1-1.5 | Submitted; confirmation email received |
| CNCF-1.7 | Champion identification | Founder | 2d | CNCF-1.6 | 2 TOC members + 1 CNCF staff committed as champions |

### Sprint 2: TOC Review & Acceptance (Week 3-4)

#### Sprint 2 Goals
- [ ] Prepare for TOC review: 10-min demo, Q&A prep
- [ ] Attend TOC meeting (monthly)
- [ ] Address feedback (typical: governance clarity, trademark policy)
- [ ] Update `GOVERNANCE.md` per TOC guidance
- [ ] Announcement & marketing leverage

#### Sprint 2 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| CNCF-2.1 | TOC demo preparation | Founder + TechLead | 2d | CNCF-1.7 | 10-min demo recorded; slides; live demo backup |
| CNCF-2.2 | Q&A prep document | All Leads | 1d | CNCF-2.1 | 20 anticipated questions with answers |
| CNCF-2.3 | TOC meeting attendance | Founder | 1d | CNCF-2.1 | Attended; presented; notes taken |
| CNCF-2.4 | Feedback implementation | Maintainer | 3d | CNCF-2.3 | All TOC feedback addressed in `GOVERNANCE.md` |
| CNCF-2.5 | Trademark policy update | Legal | 1d | CNCF-2.4 | `TRADEMARK.md` per CNCF guidelines |
| CNCF-2.6 | Acceptance confirmation | Founder | 1d | CNCF-2.4 | CNCF email: "Project accepted to Sandbox" |
| CNCF-2.7 | Announcement blog + assets | Marketing | 2d | CNCF-2.6 | CNCF blog co-written; website updated; badges added |
| CNCF-2.8 | Leverage: Slack, mailing, KubeCon | Marketing | Ongoing | CNCF-2.7 | Joined CNCF Slack; announced on mailing lists; KubeCon CFP |

---

## P0 Gap 4: Air-Gap Distribution Tooling (10 Weeks / 5 Sprints)

### Sprint 1-2: Bundle Specification & Build Pipeline (Weeks 1-4)

#### Sprint 1 Goals (Week 1-2)
- [ ] Define bundle manifest schema (images, charts, binaries, SBOMs, licenses)
- [ ] Versioning strategy: bundle version = distro version
- [ ] Signing: cosign keypair per release (HSM-backed)
- [ ] Bundle manifest example + validation

#### Sprint 1 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| AG-1.1 | Bundle manifest schema (JSON) | Platform | 2d | — | `bundle-schema.json` with all required fields |
| AG-1.2 | Versioning strategy doc | Platform | 1d | AG-1.1 | `docs/architecture/airgap-bundle-versioning.md` |
| AG-1.3 | Cosign keypair generation (HSM) | SecEng | 1d | AG-1.1 | Keypair in Cloud HSM; public key published |
| AG-1.4 | Bundle manifest validator | Backend | 2d | AG-1.1 | Go library validates manifest against schema |
| AG-1.5 | Example bundle manifest | Platform | 1d | AG-1.1 | `bundle-v0.2.0.yaml` for v0.2.0 release |

#### Sprint 2 Goals (Week 3-4)
- [ ] GitHub Action: `build-airgap-bundle.yml`
- [ ] Steps: build images → build charts → build binaries → generate SBOMs → create manifest → oras push → cosign sign → generate digest file
- [ ] Test bundle creation for v0.2.0-rc1

#### Sprint 2 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| AG-2.1 | Build pipeline GitHub Action | DevOps | 3d | AG-1.4 | `.github/workflows/build-airgap-bundle.yml` runs on tag |
| AG-2.2 | Image build + SBOM step | DevOps | 2d | AG-2.1 | All images built; syft SBOMs attached as artifacts |
| AG-2.3 | Chart build + packaging | DevOps | 1d | AG-2.1 | `helm package` for all charts; `.tgz` artifacts |
| AG-2.4 | Binary build (ztactl, operators) | DevOps | 1d | AG-2.1 | All binaries built for linux/amd64, linux/arm64 |
| AG-2.5 | Manifest generation step | Backend | 2d | AG-2.1-2.4 | Manifest created with all digests, versions, SBOM refs |
| AG-2.6 | ORAS push to GHCR (private) | DevOps | 1d | AG-2.5 | `oras push` succeeds; bundle in GHCR |
| AG-2.7 | Cosign sign bundle | SecEng | 1d | AG-2.6 | `cosign sign` bundle; signature in Rekor |
| AG-2.8 | Bundle digest file generation | Backend | 1d | AG-2.7 | `bundle-digest.txt` with manifest digest + sig |

---

### Sprint 3-4: Transfer & Deploy Tooling (Weeks 5-8)

#### Sprint 3 Goals (Week 5-6)
- [ ] `ztactl airgap pull --bundle=<digest> --registry=<air-gap-reg>`
- [ ] `ztactl airgap verify --bundle=<digest>` (sig + SBOM + digest)
- [ ] `ztactl airgap deploy --overlay=prod` (uses local registry)

#### Sprint 3 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| AG-3.1 | ztactl airgap pull command | CLI Team | 3d | AG-2.8 | Pulls all images/charts from source to target registry |
| AG-3.2 | ztactl airgap verify command | CLI Team | 2d | AG-3.1 | Verifies cosign sig, SBOM integrity, manifest digest |
| AG-3.3 | ztactl airgap deploy command | CLI Team | 3d | AG-3.1 | Deploys via Helm using local registry; values override |
| AG-3.4 | Progress reporting + resume | CLI Team | 2d | AG-3.1 | Pull shows progress; resume on interrupt |
| AG-3.5 | Air-gap CLI integration tests | QA | 2d | AG-3.1-3.3 | E2E test in disconnected kind cluster |

#### Sprint 4 Goals (Week 7-8)
- [ ] Iron Bank air-gap variant (IB registry push)
- [ ] Generate IB-specific bundle manifest (IB image digests)
- [ ] Document: "Air-Gap Deployment Guide for IL5"

#### Sprint 4 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| AG-4.1 | IB air-gap bundle variant | DevOps | 2d | AG-2.8 | Pipeline pushes to IB registry; IB digests in manifest |
| AG-4.2 | IB manifest generation | Backend | 1d | AG-4.1 | `bundle-ib-v0.2.0.yaml` with IB registry refs |
| AG-4.3 | Air-gap deployment guide | TechWriter | 3d | AG-4.2 | `docs/operations/air-gap-deployment.md` complete |
| AG-4.4 | IL5-specific hardening notes | SecEng | 1d | AG-4.3 | Section on FIPS, STIG, CDS approval in guide |

---

### Sprint 5: Test & GA (Weeks 9-10)

#### Sprint 5 Goals (Week 9-10)
- [ ] Test in fully disconnected kind cluster (no internet)
- [ ] Validate: all images pulled, all charts installed, policies work
- [ ] Run STIG scan in air-gap → evidence generation
- [ ] Document runbook for customer air-gap teams

#### Sprint 5 Tasks

| ID | Task | Owner | Est. | Dependencies | Done Criteria |
|----|------|-------|------|--------------|---------------|
| AG-5.1 | Disconnected kind test env | DevOps | 1d | AG-4.3 | Kind cluster with no internet access |
| AG-5.2 | Full air-gap deploy test | QA | 2d | AG-5.1 | `ztactl airgap pull` → `deploy` → all pods Ready |
| AG-5.3 | Policy functional test | QA | 1d | AG-5.2 | Cedar + Gatekeeper enforce policies in air-gap |
| AG-5.4 | STIG scan air-gap | SecEng | 1d | AG-5.2 | Scan runs from local tools; report generated |
| AG-5.5 | Evidence generation air-gap | Backend | 1d | AG-5.2 | `ztactl evidence` works offline; valid OSCAL |
| AG-5.6 | Customer runbook | TechWriter | 2d | AG-5.3-5.5 | `docs/operations/airgap-customer-runbook.md` |
| AG-5.7 | GA release (v0.2.0-airgap) | PM | 1d | AG-5.6 | Tag; release notes; bundles published |

---

## Cross-Cutting Dependencies & Risks

| Dependency | Impacted Gaps | Mitigation |
|------------|---------------|------------|
| **FIPS images** | Iron Bank (IL5), Air-Gap (IL5) | Parallel sprints; shared base image work |
| **CNCF acceptance** | All (credibility) | Dedicated founder time; champions engaged early |
| **Cosign/HSM setup** | Iron Bank, Air-Gap, FIPS evidence | Shared seceng resource; automate early |
| **Go 1.23 upgrade** | FIPS, all Go components | Sprint 1 blocker; do first |
| **Cedar aws-lc-rs** | FIPS (Rust), Air-Gap (binary) | Backend team owns; validate early |

---

## Resource Allocation (Recommended)

| Role | Iron Bank | FIPS | CNCF | Air-Gap | Total FTE |
|------|-----------|------|------|---------|-----------|
| Platform/DevOps | 1.0 | 0.5 | 0.2 | 1.0 | 2.7 |
| Backend (Go/Rust) | 0.5 | 1.5 | 0.0 | 0.5 | 2.5 |
| Security Engineering | 0.5 | 1.0 | 0.2 | 0.3 | 2.0 |
| CLI Team | 0.0 | 0.2 | 0.0 | 1.0 | 1.2 |
| Technical Writer | 0.3 | 0.3 | 0.2 | 0.5 | 1.3 |
| Compliance | 0.5 | 0.2 | 0.0 | 0.2 | 0.9 |
| PM/Founder | 0.3 | 0.2 | 0.8 | 0.2 | 1.5 |
| **Total** | **3.1** | **3.9** | **1.4** | **3.7** | **~12 FTE** |

> **Note:** With current team (~5), prioritize: Iron Bank + FIPS + CNCF (Weeks 1-8), then Air-Gap (Weeks 5-12). Hire/contract for Air-Gap CLI work.

---

## Definition of Done (All P0)

| Gap | GA Criteria |
|-----|-------------|
| **Iron Bank** | Listed on Iron Bank; `helm pull oci://registry.ironbank.mil/ztacore` works; STIG + OSCAL evidence package accepted |
| **FIPS 140-3** | All images built with boringcrypto/aws-lc-rs; CAVP tests pass; FIPS deployment guide published; customer evidence package delivered |
| **CNCF Sandbox** | Accepted by TOC; announced on CNCF blog; badges on website/README; project in CNCF landscape |
| **Air-Gap** | `ztactl airgap pull/verify/deploy` works in fully disconnected cluster; STIG scan + evidence gen work offline; IB air-gap variant published |

---

## Sprint Retrospective Template (Bi-Weekly)

```
## Sprint N Retrospective - [Date]

### What We Committed
- [ ] Task 1
- [ ] Task 2
...

### What We Delivered
- ✅ Task 1
- ❌ Task 2 (blocked: ...)
- 🟡 Task 3 (partial: ...)

### Metrics
- Velocity: X points / Y planned
- Blockers: N (list)
- Bugs introduced: N
- CI pass rate: X%

### What Went Well
- ...

### What Didn't
- ...

### Action Items for Next Sprint
1. [Owner] Action by [date]
2. ...

### P0 Risk Updates
- Iron Bank: [Green/Yellow/Red] - ...
- FIPS: [Green/Yellow/Red] - ...
- CNCF: [Green/Yellow/Red] - ...
- Air-Gap: [Green/Yellow/Red] - ...
```

---

**END OF SPRINT PLANS**

*Track in GitHub Projects: "P0 Market Readiness" — each gap = epic; sprints = iterations.*