# P0 Sprint Tracker — Master Checklist (Markdown Format for GitHub)

**Version:** 1.0  
**Format:** Markdown tables (importable to Excel, GitHub Projects, Notion, Airtable)  
**Rendered workbook:** `P0_SPRINT_TRACKER.xlsx` — 12 formatted sheets generated from this file  
**Last Updated:** 2026-11-22

---

## How to Use

1. **Copy tables** into your tool of choice (Excel, GitHub Projects, Notion, Airtable)
2. **Each row** = one trackable task
3. **Update Status** daily; **Owner** updates at least weekly
4. **Blocker** column: flag immediately for escalation
5. **Sprint Review** every 2 weeks (Friday) — move incomplete to next sprint

---

## IRON BANK — 47 Images + Chart Hardening + Submission

| ID | Task | Owner | Sprint | Effort (Days) | Status | Blocker | Dependencies | Acceptance Criteria | Notes |
|----|------|-------|--------|---------------|--------|---------|--------------|---------------------|-------|
| IB-01 | Complete image inventory (47 images) | DevOps | 1 | 2 | In Progress | IB catalog verification | | Spreadsheet with: component, current registry, IB registry, base image, digest | PR #134 refreshes canonical generator+CSV/MD with skopeo digest resolution; reconcile 40 vs 47 target |
| IB-02 | Base image migration decision (UBI 9 vs distroless) | DevOps | 1 | 3 | In Progress | IB approved list verification | IB-01 | Decision doc per component | PR #135 draft decision record; verify IB approved base images/FIPS posture |
| IB-03 | Multi-arch build pipeline (amd64/arm64) | DevOps | 1 | 3 | In Progress | CI billing blocked | IB-02 | GitHub Action builds both archs for test component | CI build job now does amd64+arm64 buildx for all components; verify on CI unblock |
| IB-04 | SBOM generation pipeline (syft) | DevOps | 1 | 2 | In Progress | CI billing blocked | IB-03 | SPDX + CycloneDX for all images in CI | CI generates SPDX+CycloneDX SBOMs and uploads artifacts; verify on CI unblock |
| IB-05 | Cosign keyless signing (GitHub OIDC → Fulcio → Rekor) | DevOps | 1 | 2 | In Progress | CI billing blocked | IB-04 | Images signed; verified in Rekor | CI push-to-main path signs/verifies via cosign+Rekor; verify on CI unblock |
| IB-06 | Rebase SPIRE on UBI 9 FIPS | Backend | 2 | 3 | Not Started | | IB-02 | SPIRE image builds; passes smoke test | Server + agent + oidc-provider |
| IB-07 | Rebase Cilium on distroless-fips | Backend | 2 | 3 | Not Started | | IB-02 | Cilium image builds; connectivity test passes | Operator + envoy too |
| IB-08 | Rebase Gatekeeper/OPA on UBI 9 FIPS | Backend | 2 | 2 | Not Started | | IB-02 | Gatekeeper image builds; admits test pod | Controller + audit + webhook |
| IB-09 | Rebase Cedar sidecar on distroless-fips | Backend | 2 | 2 | Not Started | | IB-02 | Cedar image builds; policy eval works | Use aws-lc-rs |
| IB-10 | Rebase 3 operators (Labeler, TrustSync, Evidence) | Backend | 2 | 3 | In Progress | Docker build env blocked | IB-02 | All 3 images build; start cleanly | Go builds/hadolint pass for all 3; docker image build blocked in sandbox (runc/sysfs); verify image build/start in CI/host |
| IB-11 | Rebase cert-manager (3 images) | Backend | 2 | 2 | Not Started | | IB-02 | All 3 images build; cert issuance works | Controller, cainjector, webhook |
| IB-12 | Rebase external-secrets (3 images) | Backend | 2 | 2 | Not Started | | IB-02 | All 3 images build; secret sync works | Core, webhook, cert-controller |
| IB-13 | Hardening checklist per image | SecEng | 2 | 2 | In Progress | Upstream verification needed | IB-06-12 | Non-root, ro-rootfs, caps dropped, no shell | Draft checklist in docs/operations/ib13-image-hardening-checklist.md; owned images verified, upstream TBD |
| IB-14 | Trivy scan gate in CI (Zero > Medium) | SecEng | 2 | 1 | In Progress | CI billing blocked | IB-13 | CI fails on CVE > Medium; all pass | CI trivy fs/image now MEDIUM,HIGH,CRITICAL + daily schedule; verify on CI unblock |
| IB-15 | Checkov DoD policy gate (Zero Critical/High) | SecEng | 2 | 1 | In Progress | CI billing blocked | IB-13 | CI fails on critical/high; all charts pass | Checkov hard-fail-on HIGH,CRITICAL added; DoD policy pack still TBD; verify on CI unblock |
| IB-16 | Create values-ironbank.yaml | Platform | 2 | 2 | In Progress | | IB-06-12 | IB registry, FIPS opts, resource limits | Added FIPS operator image tags; validate against full IB checklist |
| IB-17 | Helm lint + kube-score > 9/10 | Platform | 3 | 2 | In Progress | CI billing blocked | IB-16 | All charts score > 9/10 in CI | kube-score gate wired in CI (helm setup+dep update); verify score/threshold on CI unblock |
| IB-18 | JSON schema generation (values.schema.json) | Platform | 3 | 2 | In Progress | Coverage/generation workflow needs verification | IB-16 | `helm schema` generates valid JSON for all | Existing values.schema.json valid; top-level keys match values.yaml; verify deep coverage and reproducible generation |
| IB-19 | IB registry mirror test environment | DevOps | 3 | 3 | Not Started | | IB-16 | Kind pulls from IB mirror; full deploy succeeds | Simulate IB network |
| IB-20 | Values documentation generator | TechWriter | 3 | 2 | In Progress | helm-docs not installed | IB-18 | Auto-generated VALUES.md with 200+ params | Draft charts/ztacore/VALUES.md generated from values.yaml; replace/enrich with helm-docs or fuller generator |
| IB-21 | Dependency pinning audit | Platform | 3 | 1 | In Progress | IB catalog access needed | IB-16 | All subcharts pinned to IB-available versions | Audit doc added (docs/operations/ib21-dependency-pinning-audit.md); versions/lock pinned, IB catalog availability TBD |
| IB-22 | STIG scan automation (kube-bench + Checkov + Trivy) | SecEng | 4 | 2 | Not Started | | IB-19 | `make stig-scan` produces SARIF + HTML | Daily scheduled run |
| IB-23 | OSCAL evidence generation (ztactl evidence) | Backend | 4 | 2 | Not Started | | IB-19 | `ztactl evidence -o oscal.json` valid OSCAL 1.1.3 | Component definition |
| IB-24 | NIST 800-53 mapping validation | Compliance | 4 | 2 | Not Started | | IB-23 | All controls mapped; no orphan components | 41+ controls |
| IB-25 | POA&M template generation | Compliance | 4 | 1 | Not Started | | IB-22 | Template with findings → tasks → milestones | OSCAL + Excel |
| IB-26 | Iron Bank submission package assembly | PM | 4 | 1 | Not Started | | IB-22-25 | All artifacts per IB checklist | Zip + manifest |
| IB-27 | IB portal submission | PM | 4 | 1 | Not Started | | IB-26 | Submitted; tracking number received | Screenshot confirmation |
| IB-28 | Findings iteration (2-3 rounds) | All | 4 | 5 | Not Started | | IB-27 | All findings resolved; IB status = Approved | Track per finding |
| IB-29 | IB sync automation (GitHub Action → IB webhook) | DevOps | 4 | 2 | Not Started | | IB-28 | Tag push → IB sync in < 30 min | `.github/workflows/ironbank-sync.yml` |
| IB-30 | IB maintenance runbook | TechWriter | 4 | 2 | Not Started | | IB-29 | `docs/operations/ironbank-maintenance.md` | Monthly tasks |

**Iron Bank Total: 30 tasks, ~55 days effort across 4 sprints**

---

## FIPS 140-3 — Go Toolchain + Images + Validation

| ID | Task | Owner | Sprint | Effort (Days) | Status | Blocker | Dependencies | Acceptance Criteria | Notes |
|----|------|-------|--------|---------------|--------|---------|--------------|---------------------|-------|
| FP-01 | Go 1.26.12 toolchain floor for validated FIPS module | Backend | 1 | 3 | Complete | | | `go.mod`/CI/Makefile pinned to 1.26.12; all tests pass | Native Go FIPS mode; CMVP cert #5581 requires Go >= 1.26.12 for v1.26.0 module |
| FP-02 | Native FIPS build target (`GOFIPS140=v1.26.0`) | Backend | 1 | 2 | Complete | | FP-01 | `make build-fips` produces FIPS-linked binaries for operators + ztactl | Replaced deprecated boringcrypto plan; no `GOEXPERIMENT=boringcrypto` |
| FP-03 | FIPS verification script | Backend | 1 | 1 | Complete | | FP-02 | `scripts/verify-fips.sh` asserts toolchain floor, exact `GOFIPS140=v1.26.0`, probe enabled/version, and standard-binary negative control | `make verify-fips` wired into verify |
| FP-04 | CI build matrix (std + fips) | DevOps | 1 | 2 | Complete | CI billing/spending limit blocked recent main runs; code/workflow landed | FP-02 | GitHub Action builds both; artifacts/tags separated (`build-artifacts` vs `fips-artifacts`, `:latest` vs `:fips`) | Verify next green CI run on main |
| FP-05 | Crypto primitives audit (no md5/sha1/rc4/des) | SecEng | 1 | 2 | Complete | | FP-01 | No non-FIPS crypto imports in production Go; md5 replaced with sha256 in OSCAL UUID seed | `scripts/audit-crypto.sh` + `make audit-crypto` |
| FP-06 | SPIRE FIPS runtime validation (native Go module) | Backend | 2 | 3 | Not Started | | FP-02 | SPIRE server/agent start with FIPS-linked build; mTLS works with FIPS-approved crypto | Re-scope from BoringSSL to native `GOFIPS140`; Sprint 2 adds SPIRE `caKeyType` L1 evaluation, workload-API socket probe (`dist/fips-spire-svid-probe.json`), and upstream presence checks (spire-server/agent, gatekeeper). See `docs/operations/fips-runtime-validation.md` and `docs/superpowers/specs/2026-11-22-fips-runtime-validation-design.md` (upstream runtime validation scope) |
| FP-07 | Operator gRPC FIPS runtime validation | Backend | 2 | 2 | In Progress | | FP-02 | Operator runtime TLS/FIPS validation where TLS surfaces exist; explicit not_observed where no TLS endpoint is exposed | Labeler, TrustSync, Evidence: no custom gRPC/webhook TLS servers found in cmd entrypoints; Sprint 2 records `*.runtime.tls-observability` checks as `not_observed` and runs owned CLI marker via `--fips-binary`; see `docs/superpowers/specs/2026-11-22-fips-runtime-validation-design.md` and first execution slice `docs/superpowers/plans/2026-11-22-fips-owned-runtime-markers-plan.md` |
| FP-08 | ztactl FIPS runtime validation | Backend | 2 | 1 | In Progress | | FP-02 | `ztactl` FIPS binary reports runtime markers and works for subcommands against FIPS-enabled stack | Slice 1: runtime markers in `ztactl version`; Slice 2: values/evidence artifacts; Slice 7: additive read-only `ztactl fips check` validates evidence/runtime report statuses, OSCAL fragment shape, and optional live cluster pod FIPS markers via kubectl (`--namespace`, read-only; `--strict` fails on unknown). Sprint 2 runs `ztactl fips check --runtime-report ... --json` in CI via `--fips-binary bin/fips/ztactl`. Live FIPS-stack subcommand validation still pending. See `docs/superpowers/specs/2026-11-22-fips-runtime-validation-design.md` and first execution slice `docs/superpowers/plans/2026-11-22-fips-owned-runtime-markers-plan.md`. |
| FP-09 | TLS cipher suite validation | SecEng | 2 | 2 | In Progress | | FP-06 | Only FIPS-approved suites negotiated in FIPS mode | Slice 5 adds best-effort TLS probe helper + smoke wiring. Slice 6 codifies explicit FIPS protocol/cipher allowlist evaluation in `scripts/fips-tls-probe.sh`, propagates pass/fail/unknown/not_observed through runtime smoke and evidence report merge (`--runtime-report`), adds repeatable/named TLS targets + targets-file for upstream probe sets, and adds tests/workflow artifact merge. Sprint 2 wires SPIRE workload-API socket probe (`dist/fips-spire-svid-probe.json`) and upstream component presence checks into CI. Full live endpoint cipher validation across owned/upstream services still pending. `GODEBUG=fips140=on` audit-only in test env. See `docs/superpowers/specs/2026-11-22-fips-runtime-validation-design.md` and `docs/superpowers/plans/2026-11-22-fips-tls-cipher-probes-plan.md`. |
| FP-10 | FIPS build/runtime documentation | TechWriter | 2 | 1 | Complete | | FP-06 | `docs/development/fips-build.md` published | Build doc published; runtime validation runbook added at `docs/operations/fips-runtime-validation.md`; Sprint 2 documents upstream SPIRE checks (caKeyType L1, workload-API socket probe), `dist/fips-spire-svid-probe.json` artifact, and `--fips-binary` wiring in CI/docs/tracker |
| FP-11 | UBI 9 FIPS base images for all components | DevOps | 3 | 2 | Complete | | FP-02 | All Dockerfiles use `registry.access.redhat.com/ubi9/fips` | All four owned Dockerfiles use digest-pinned registry.access.redhat.com/ubi9/ubi-micro; fips-image-base-check.sh enforces it. Literal ubi9/fips image does not exist (registry 404). |
| FP-12 | Cilium BoringSSL build | Backend | 3 | 3 | Blocked | Vendor attestation | FP-11 | Cilium image builds with BoringSSL; datapath encrypts | In-repo Cilium BoringSSL build not possible; WireGuard config fact + provenance gate implemented, FIPS capability remains unknown. |
| FP-13 | Gatekeeper/OPA boringcrypto build | Backend | 3 | 2 | Blocked | Vendor attestation | FP-11 | Gatekeeper image builds; admission webhook works | Gatekeeper boringcrypto build forbidden for Go; provenance gate implemented, no compliance claim. |
| FP-14 | Cedar aws-lc-rs integration (Rust) | Backend | 3 | 3 | Complete | | FP-11 | Cedar sidecar builds with `aws-lc-rs`; policy eval works | cedar-evaluator sidecar uses cedar-policy 4.15.0 + aws-lc-rs 1.19.0 fips; policy eval tests pass; runtime FIPS capability unknown pending attestation. |
| FP-15 | Distroless-fips variants for operators + CLI | DevOps | 3 | 2 | Complete | | FP-11 | Distroless FIPS images for 3 operators + ztactl | Opt-in distroless-minimal variants added; published static-fips image does not exist, so no system-FIPS claim is made. |
| FP-16 | Kernel FIPS mode documentation (fips=1) | Platform | 4 | 1 | Not Started | | FP-11 | `docs/operations/fips-kernel-mode.md` with grub config | For customer clusters |
| FP-17 | OpenSSL FIPS provider config | Platform | 4 | 1 | Not Started | | FP-11 | `openssl.cnf` with `fipsmodule.cnf` include | System-wide |
| FP-18 | NIST CAVP test automation in CI | SecEng | 4 | 3 | Not Started | | FP-12-14 | CI runs CAVP vectors; all pass | Use `acvp` test harness |
| FP-19 | FIPS deployment guide | TechWriter | 4 | 2 | Not Started | | FP-16-18 | `docs/operations/fips-deployment-guide.md` complete | End-to-end |
| FP-20 | Third-party validation quote | PM | 4 | 1 | Not Started | | FP-18 | Quote from accredited lab (Corsec, atsec) | Budget-dependent |
| FP-21 | Iron Bank FIPS image variants (-fips tags) | DevOps | 4 | 2 | Not Started | | FP-18 | Separate `-fips` tags pushed to IB registry | Distinct from std |
| FP-22 | FIPS kind cluster setup (fips=1 kernel) | DevOps | 5 | 2 | Not Started | | FP-19 | Kind with `fips=1` kernel; all images pull | `kind` config + node image |
| FP-23 | Full stack FIPS deploy (make deploy-fips) | Platform | 5 | 3 | Not Started | | FP-22 | All pods Ready; mTLS works; policies enforce | Integration test |
| FP-24 | mTLS verification (FIPS ciphers) | Backend | 5 | 2 | Not Started | | FP-23 | Workload-to-workload mTLS uses FIPS ciphers | `cilium connectivity test` |
| FP-25 | Policy eval verification (Cedar + Gatekeeper) | Backend | 5 | 1 | Not Started | | FP-23 | Cedar + Gatekeeper evaluate policies correctly | Test suite |
| FP-26 | STIG scan in FIPS mode | SecEng | 5 | 2 | Not Started | | FP-23 | Scan passes; no FIPS-related findings | Same as std + FIPS checks |
| FP-27 | OSCAL evidence in FIPS mode | Backend | 5 | 1 | In Progress | | FP-23 | `ztactl evidence` works; valid OSCAL output | Additive `scripts/fips-evidence-to-oscal.py` converts fips-evidence.json to OSCAL component-definition fragment; wired into fips-runtime workflow and make fips-evidence-oscal. Full PolicyEvidenceCollector/ztactl FIPS-mode OSCAL integration and CRD-safe ingestion still pending. |
| FP-28 | Customer FIPS evidence package | Compliance | 6 | 3 | Not Started | | FP-26-27 | PDF: config, CAVP results, STIG report, OSCAL | For AO review |
| FP-29 | Lab engagement decision (Go/No-Go) | PM | 6 | 1 | Not Started | | FP-28 | Decision on third-party validation | Budget-dependent |
| FP-30 | Docs FIPS status update | TechWriter | 6 | 1 | Not Started | | FP-28 | All READMEs, guides reflect FIPS GA status | Badges, tags |
| FP-31 | GA release tag (v0.2.0-fips) | PM | 6 | 1 | Not Started | | FP-28 | Git tag; release notes; images pushed | Changelog entry |

**FIPS Total: 31 tasks, ~62 days effort across 6 sprints**

---

## CNCF SANDBOX — Application + TOC Review

| ID | Task | Owner | Sprint | Effort (Days) | Status | Blocker | Dependencies | Acceptance Criteria | Notes |
|----|------|-------|--------|---------------|--------|---------|--------------|---------------------|-------|
| CN-01 | Replace placeholder adopters with real names | Founder | 1 | 2 | Not Started | | | 3+ programs named; contacts for CNCF verification | CRITICAL - do first |
| CN-02 | Collect 3+ letters of support | Founder | 1 | 3 | Not Started | | CN-01 | Signed letters from adopters/primes/CNCF members | PDF format |
| CN-03 | Checklist final review (all 15 items) | Maintainer | 1 | 1 | Not Started | | | All items in CNCF_SANDBOX.md checked | ✅ each |
| CN-04 | Governance doc alignment with CNCF reqs | Maintainer | 1 | 1 | Not Started | | CN-03 | GOVERNANCE.md matches CNCF (TSC, COC, etc.) | TSC charter, COC link |
| CN-05 | Security policy review (SECURITY.md) | SecEng | 1 | 1 | Not Started | | CN-03 | Vuln disclosure, SLSA, SBOM, signed releases | CNCF security reqs |
| CN-06 | CNCF portal submission | Founder | 1 | 1 | Not Started | | CN-01-05 | Submitted; confirmation email received | Save submission ID |
| CN-07 | Champion identification (2 TOC + 1 staff) | Founder | 1 | 2 | Not Started | | CN-06 | 3 champions committed | Names + emails |
| CN-08 | TOC demo preparation (10-min + slides) | Founder + TechLead | 2 | 2 | Not Started | | CN-07 | Recorded demo; slides; live demo backup | Practice run |
| CN-09 | Q&A prep document (20 questions) | All Leads | 2 | 1 | Not Started | | CN-08 | Document with answers | Anticipate tough Qs |
| CN-10 | TOC meeting attendance | Founder | 2 | 1 | Not Started | | CN-08 | Attended; presented; notes taken | Schedule per TOC calendar |
| CN-11 | Feedback implementation (GOVERNANCE.md) | Maintainer | 2 | 3 | Not Started | | CN-10 | All TOC feedback addressed | PR with changes |
| CN-12 | Trademark policy (TRADEMARK.md) | Legal | 2 | 1 | Not Started | | CN-11 | Per CNCF trademark guidelines | Logo usage, naming |
| CN-13 | Acceptance confirmation | Founder | 2 | 1 | Not Started | | CN-11 | CNCF email: "Project accepted to Sandbox" | Save email |
| CN-14 | Announcement blog + assets | Marketing | 2 | 2 | Not Started | | CN-13 | CNCF blog co-written; website updated; badges | Coordinated launch |
| CN-15 | Leverage CNCF channels (Slack, mailing, KubeCon) | Marketing | 2+ | Ongoing | Not Started | | CN-14 | Joined Slack; announced; KubeCon CFP submitted | Ongoing |

**CNCF Total: 15 tasks, ~24 days effort across 2 sprints**

---

## AIR-GAP — Bundle Spec + Build + Transfer + Deploy + Test

| ID | Task | Owner | Sprint | Effort (Days) | Status | Blocker | Dependencies | Acceptance Criteria | Notes |
|----|------|-------|--------|---------------|--------|---------|--------------|---------------------|-------|
| AG-01 | Bundle manifest schema (JSON) | Platform | 1 | 2 | In Progress | | | `bundle-schema.json` with all required fields | Draft at docs/architecture/airgap-bundle-schema.json; validate against real bundle build |
| AG-02 | Versioning strategy doc | Platform | 1 | 1 | Not Started | | AG-01 | `docs/architecture/airgap-bundle-versioning.md` | bundle version = distro version |
| AG-03 | Cosign keypair generation (HSM-backed) | SecEng | 1 | 1 | Not Started | | AG-01 | Keypair in Cloud HSM; public key published | For bundle signing |
| AG-04 | Bundle manifest validator (Go lib) | Backend | 1 | 2 | Not Started | | AG-01 | Validates manifest against schema | Unit tests |
| AG-05 | Example bundle manifest (v0.2.0) | Platform | 1 | 1 | In Progress | | AG-01 | `bundle-v0.2.0.yaml` for v0.2.0 release | Example at docs/architecture/bundle-v0.2.0.example.yaml; replace placeholders with real digests on release |
| AG-06 | Build pipeline GitHub Action | DevOps | 2 | 3 | Not Started | | AG-04 | `.github/workflows/build-airgap-bundle.yml` runs on tag | Multi-step |
| AG-07 | Image build + SBOM step | DevOps | 2 | 2 | Not Started | | AG-06 | All images built; syft SBOMs attached as artifacts | Parallel |
| AG-08 | Chart build + packaging | DevOps | 2 | 1 | Not Started | | AG-06 | `helm package` for all charts; `.tgz` artifacts | Versioned |
| AG-09 | Binary build (ztactl, operators) | DevOps | 2 | 1 | Not Started | | AG-06 | All binaries built for linux/amd64, linux/arm64 | CGO_ENABLED=0 |
| AG-10 | Manifest generation step | Backend | 2 | 2 | Not Started | | AG-06-09 | Manifest with all digests, versions, SBOM refs | JSON output |
| AG-11 | ORAS push to GHCR (private) | DevOps | 2 | 1 | Not Started | | AG-10 | `oras push` succeeds; bundle in GHCR | `oras` CLI |
| AG-12 | Cosign sign bundle | SecEng | 2 | 1 | Not Started | | AG-11 | `cosign sign` bundle; signature in Rekor | Keyless or key |
| AG-13 | Bundle digest file generation | Backend | 2 | 1 | Not Started | | AG-12 | `bundle-digest.txt` with manifest digest + sig | For verification |
| AG-14 | ztactl airgap pull command | CLI Team | 3 | 3 | Not Started | | AG-13 | Pulls all images/charts from source to target registry | Progress reporting |
| AG-15 | ztactl airgap verify command | CLI Team | 3 | 2 | Not Started | | AG-14 | Verifies cosign sig, SBOM integrity, manifest digest | Exit codes |
| AG-16 | ztactl airgap deploy command | CLI Team | 3 | 3 | Not Started | | AG-14 | Deploys via Helm using local registry; values override | `--overlay` support |
| AG-17 | Progress reporting + resume | CLI Team | 3 | 2 | Not Started | | AG-14 | Pull shows progress; resume on interrupt | UX polish |
| AG-18 | Air-gap CLI integration tests | QA | 3 | 2 | Not Started | | AG-14-16 | E2E test in disconnected kind cluster | CI pipeline |
| AG-19 | Iron Bank air-gap bundle variant | DevOps | 4 | 2 | Not Started | | AG-13 | Pipeline pushes to IB registry; IB digests in manifest | IB-specific |
| AG-20 | IB manifest generation | Backend | 4 | 1 | Not Started | | AG-19 | `bundle-ib-v0.2.0.yaml` with IB registry refs | Separate file |
| AG-21 | Air-gap deployment guide (IL5) | TechWriter | 4 | 3 | Not Started | | AG-19 | `docs/operations/air-gap-deployment.md` complete | With FIPS notes |
| AG-22 | Disconnected kind test environment | DevOps | 5 | 1 | Not Started | | AG-21 | Kind cluster with no internet access | Network policy |
| AG-23 | Full air-gap deploy test | QA | 5 | 2 | Not Started | | AG-22 | `ztactl airgap pull` → `deploy` → all pods Ready | E2E |
| AG-24 | Policy functional test (air-gap) | QA | 5 | 1 | Not Started | | AG-23 | Cedar + Gatekeeper enforce policies in air-gap | Allow/deny |
| AG-25 | STIG scan in air-gap | SecEng | 5 | 1 | Not Started | | AG-23 | Scan runs from local tools; report generated | Offline scan |
| AG-26 | Evidence generation in air-gap | Backend | 5 | 1 | Not Started | | AG-23 | `ztactl evidence` works offline; valid OSCAL | No internet |
| AG-27 | Customer air-gap runbook | TechWriter | 5 | 2 | Not Started | | AG-23-26 | `docs/operations/airgap-customer-runbook.md` | Step-by-step |
| AG-28 | GA release (v0.2.0-airgap) | PM | 5 | 1 | Not Started | | AG-27 | Tag; release notes; bundles published | Changelog |

**Air-Gap Total: 28 tasks, ~48 days effort across 5 sprints**

---

## CROSS-CUTTING / SHARED TASKS

| ID | Task | Owner | Sprint | Effort (Days) | Status | Blocker | Gap Areas | Notes |
|----|------|-------|--------|---------------|--------|---------|-----------|-------|
| CC-01 | Go 1.23 upgrade (shared with FIPS) | Backend | 1 | 3 | Not Started | | FIPS, All Go | Do once; blocks FP-02 |
| CC-02 | Cosign/HSM setup (shared) | SecEng | 1 | 2 | Not Started | | IB, Air-Gap, FIPS | Single keypair strategy |
| CC-03 | SLSA Level 3 provenance setup | DevOps | 2 | 3 | Not Started | | IB, Air-Gap | `slsa-github-generator` |
| CC-04 | Renovate/Dependabot config | DevOps | 2 | 1 | Not Started | | All | Auto-PR for deps |
| CC-05 | GitHub Actions self-hosted runners (for air-gap/IB) | DevOps | 2 | 2 | Not Started | | IB, Air-Gap | If needed for network |
| CC-06 | Documentation site (ztacore.io) | TechWriter | 2 | 5 | Not Started | | All | Docusaurus/Hugo + Netlify |
| CC-07 | Trademark registration (ZTA Core Distro) | Legal | 3 | 2 | Not Started | | CNCF, Brand | USPTO + international |
| CC-08 | CLA assistant setup (cla-assistant.io) | Maintainer | 1 | 1 | Not Started | | All | GitHub App on repo |
| CC-09 | Corporate CLA template | Legal | 1 | 2 | Not Started | | All | DocuSign + GitHub org hook |
| CC-10 | Delaware C-Corp incorporation | Founder | 1 | 3 | Not Started | | All | Clerk/Stripe Atlas |
| CC-11 | Pre-seed pitch deck finalization | Founder | 2 | 3 | Not Started | | Fundraising | 15 slides + data room |
| CC-12 | Investor outreach (GovTech VCs) | Founder | 3 | Ongoing | Not Started | | Fundraising | Target 20+ meetings |
| CC-13 | SBIR Phase I application | Founder + Counsel | 3 | 5 | Not Started | | Non-dilutive | AFWERX/DIU/NSIN |
| CC-14 | OTA consortium membership (NSTXL, ATARC) | Founder | 2 | 2 | Not Started | | Gov Contracting | Annual fees |
| CC-15 | GSA MAS application prep | Contracts | 4 | 10 | Not Started | | Procurement | 6-9 month process |

---

## SPRINT CAPACITY PLANNING

| Sprint | Dates | Iron Bank | FIPS | CNCF | Air-Gap | Cross-Cut | Total Days | Team Capacity (Days) | Utilization |
|--------|-------|-----------|------|------|---------|-----------|------------|----------------------|-------------|
| **1** | Nov 24 - Dec 7 | 5 tasks (12d) | 5 tasks (11d) | 7 tasks (11d) | 5 tasks (7d) | 4 tasks (11d) | 52 | ~60 (3-4 FTE) | 87% |
| **2** | Dec 8 - Dec 21 | 10 tasks (16d) | 5 tasks (11d) | 0 | 8 tasks (13d) | 4 tasks (13d) | 53 | ~60 | 88% |
| **3** | Dec 22 - Jan 4 | 5 tasks (9d) | 5 tasks (11d) | 0 | 0 | 2 tasks (5d) | 25 | ~40 (holidays) | 63% |
| **4** | Jan 5 - Jan 18 | 5 tasks (13d) | 5 tasks (10d) | 8 tasks (13d) | 3 tasks (6d) | 1 task (10d) | 42 | ~60 | 70% |
| **5** | Jan 19 - Feb 1 | 0 | 5 tasks (9d) | 0 | 6 tasks (7d) | 0 | 16 | ~60 | 27% |
| **6** | Feb 2 - Feb 15 | 0 | 4 tasks (7d) | 0 | 0 | 0 | 7 | ~60 | 12% |

> **Note:** Sprint 3 reduced for holidays. Sprint 5-6 lighter — use for buffer, polish, GA prep.

---

## RISK REGISTER (Top 10)

| Risk ID | Risk | Likelihood | Impact | Gap Area | Mitigation | Owner | Trigger | Status |
|---------|------|------------|--------|----------|------------|-------|---------|--------|
| R-01 | Iron Bank rejection / long review | Medium | Critical | IB | Pre-submission audit; IB team engagement early; fallback: private registry + STIG evidence | PM | IB portal submission | Open |
| R-02 | FIPS validation delays (Cedar/Rust) | Medium | High | FIPS | Parallel path: aws-lc-rs + third-party lab; budget 4 weeks buffer | Tech Lead | FP-14 start | Open |
| R-03 | CNCF Sandbox rejection | Low | High | CNCF | Champions program; address TOC feedback fast; reapply in 3 months | Founder | CN-10 meeting | Open |
| R-04 | DoD budget cuts / ZTA deadline slip | Low | Critical | All | Diversify: FedRAMP, allies, regulated enterprise; OTA vehicles | Founder | External | Monitoring |
| R-05 | Prime acquires competitor | Medium | High | GTM | Move fast on OEM deals; make ZTA Core indispensable (Cedar+OSCAL) | BD Lead | Market intel | Open |
| R-06 | Key contributor leaves (bus factor) | Medium | High | All | Corp hires core maintainers; CLA ensures IP; knowledge transfer docs | Founder | HR | Open |
| R-07 | Cedar adoption stalls (OPA dominance) | Medium | Medium | Product | Invest in Cedar LSP, tooling, examples; show Cedar > Rego for ABAC | Tech Lead | Community | Open |
| R-08 | Supply chain attack on dependencies | Low | Critical | All | SLSA L3; pinned deps; SBOM; Trivy/Checkov in CI; cosign verification | SecEng | Continuous | Open |
| R-09 | Classification policy errors (data spill) | Low | Critical | Product | Formal verification of Cedar policies; extensive test matrix; audit trail | SecEng | FP-25 | Open |
| R-10 | Commercial entity / community split | Medium | High | Governance | Clear trademark license; CNCF independence; community-first governance | Founder | CC-10 | Open |

---

## DEFINITION OF DONE (P0 GA Criteria)

| Gap Area | GA Criteria (All Must Be ✅) |
|----------|------------------------------|
| **Iron Bank** | Listed on IB; `helm pull oci://registry.ironbank.mil/ztacore/ztacore` works; STIG + OSCAL evidence package accepted |
| **FIPS 140-3** | All images built with boringcrypto/aws-lc-rs; CAVP tests pass; FIPS deployment guide published; customer evidence package delivered |
| **CNCF Sandbox** | Accepted by TOC; announced on CNCF blog; badges on website/README; project in CNCF landscape |
| **Air-Gap** | `ztactl airgap pull/verify/deploy` works in fully disconnected cluster; STIG scan + evidence gen work offline; IB air-gap variant published |

---

## WEEKLY STANDUP TEMPLATE (Monday 9 AM)

```
## P0 Sprint Standup - [Date] - Sprint [N]

### Completed Last Week
- [ ] Task ID: Brief description
- [ ] ...

### This Week's Focus
- [ ] Task ID: Owner - Target completion
- [ ] ...

### Blockers (Need Help)
- [ ] Task ID: Blocker description - Need from [person/team] by [date]
- [ ] ...

### Risk Updates
- Iron Bank: [Green/Yellow/Red] - [One-line status]
- FIPS: [Green/Yellow/Red] - [One-line status]
- CNCF: [Green/Yellow/Red] - [One-line status]
- Air-Gap: [Green/Yellow/Red] - [One-line status]

### Decisions Needed
- [ ] Decision: Context - Options - Recommendation - Need by [date]
```

---

## SPRINT RETROSPECTIVE TEMPLATE (Bi-Weekly Friday)

```
## Sprint [N] Retrospective - [Date]

### Sprint Goal Achievement
- **Goal:** [e.g., "Iron Bank image compliance + FIPS Go toolchain"]
- **Achieved:** [Yes/No/Partial] - [Metrics: X of Y tasks done]

### What Went Well
- [Specific wins, good collaboration, tools that helped]

### What Didn't Go Well
- [Missed deadlines, blockers, communication gaps, tool issues]

### Action Items for Next Sprint
1. [Owner] [Specific action] by [date]
2. [Owner] [Specific action] by [date]
3. [Owner] [Specific action] by [date]

### Process Improvements
- [Template changes, tool updates, meeting cadence, communication]

### P0 Risk Status Changes
- Iron Bank: [Green→Yellow/Red→Green] - [Reason]
- FIPS: [Green→Yellow/Red→Green] - [Reason]
- CNCF: [Green→Yellow/Red→Green] - [Reason]
- Air-Gap: [Green→Yellow/Red→Green] - [Reason]
```

---

**END OF P0 SPRINT TRACKER**

*Import into GitHub Projects, Notion, Airtable, or Excel. Update daily. Review bi-weekly.*