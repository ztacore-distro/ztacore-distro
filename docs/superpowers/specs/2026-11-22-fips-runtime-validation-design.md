# FIPS Runtime Validation and Evidence Design

**Date:** 2026-11-22  
**Status:** Draft (dive-in default; not reviewed)  
**Scope:** FP-06–FP-09 re-scope, with broader upstream coverage for SPIRE, Cilium, Gatekeeper, and related chart dependencies

## Intent

Sprint 1 delivered build-time FIPS 140-3 compliance for ZTA Core-owned Go binaries (`ztactl`, three operators) using native Go FIPS mode (`GOFIPS140=v1.26.0`, Go >= 1.26.12). The next gap is proving that FIPS-compliant builds are actually deployed and operating as expected at runtime, and producing auditable evidence for both owned and upstream components.

This design defines how ZTA Core validates and evidences FIPS runtime posture for:

- **Owned components:** `cli/ztactl`, `operators/classification-labeler`, `operators/policy-evidence-collector`, `operators/spire-trust-bundle-sync`.
- **Upstream chart dependencies:** SPIRE, Cilium, Gatekeeper (primary FP-06+ focus), plus cert-manager, external-secrets, and Cedar/runtime dependencies where relevant.

## Goals

- Provide a repeatable validation path that distinguishes **build-time FIPS linkage**, **deployment-time FIPS configuration**, and **runtime FIPS behavior**.
- Validate owned components in CI and in-cluster smoke/integration tests.
- Define a defensible validation model for upstream components we do not compile: image provenance/digest, FIPS-capable image selection, configuration checks, and runtime crypto/TLS observations where possible.
- Produce machine-readable evidence artifacts tied to exact image digests, chart versions, config, and test results.
- Keep standard (non-FIPS) builds/deployments working unchanged.

## Non-goals

- Replacing upstream SPIRE/Cilium/Gatekeeper with forked implementations in this repo.
- Claiming CMVP/FIPS certification for the whole distro because Go binaries are FIPS-linked.
- Implementing kernel `fips=1`, CAVP lab validation, or third-party certification (FP-16+ / FP-18+ / FP-20+).
- Adding `GODEBUG=fips140=on` or `GODEBUG=fips140=only` to production deployments.

## Constraints

- **Native Go FIPS mode only:** `GOFIPS140=v1.26.0` build-time; no `GOEXPERIMENT=boringcrypto` or `-tags=boringcrypto`.
- **Ownership boundary:** ZTA Core owns Go source and chart values; upstream components are consumed as chart dependencies/images. We can verify what we deploy and observe, not rewrite upstream crypto internals.
- **Evidence must be honest:** evidence records observed facts (digest, build setting, config, test output). It must not assert "FIPS certified" unless backed by an actual certification artifact.
- **No production behavior change by default:** FIPS validation runs in FIPS-targeted CI/jobs/clusters; standard path remains default.
- **Existing chart surface:** `charts/ztacore` already has `values.yaml` and `values-ironbank.yaml`; FIPS should fit as explicit values/profile, not hidden defaults.

## Current State

- Sprint 1 complete: `make build-fips`, `scripts/verify-fips.sh`, `scripts/audit-crypto.sh`, CI `build-fips` job, FIPS Docker build args.
- `ztactl` and operators are controller-runtime/CLI binaries; no custom gRPC servers were found in operator command entrypoints.
- Chart dependencies include SPIRE, Cilium, Gatekeeper, cert-manager, external-secrets.
- `values-ironbank.yaml` sets Iron Bank registry/security posture but does not define FIPS runtime validation.
- `PolicyEvidenceCollector` generates OSCAL and already collects Gatekeeper/Cedar/Cilium/SPIRE evidence flags, but no FIPS-specific evidence.

## Approaches Considered

### A. Docs-only validation checklist

Document manual commands for checking FIPS images, TLS ciphers, and build settings.

**Pros:** fast, low code risk.  
**Cons:** not repeatable, no machine evidence, easy to drift, weak for auditor/customer claims.

### B. CI-only artifact validation

Validate FIPS build settings, image labels/SBOMs, and chart rendering in CI; no in-cluster runtime checks.

**Pros:** easy to automate, stable.  
**Cons:** misses runtime reality (wrong image deployed, wrong TLS config, upstream component not actually FIPS-capable).

### C. Layered validation + evidence pipeline (recommended)

Combine build/artifact validation, chart/profile validation, in-cluster runtime probes, and machine-readable evidence generation. Owned components get deep checks; upstream components get provenance/config/runtime-observation checks with explicit confidence levels.

**Pros:** defensible, automatable, scales from CI to customer evidence.  
**Cons:** more work; requires careful claim boundaries.

**Decision:** Approach C. It matches the repo's compliance posture (OSCAL/STIG/Iron Bank) and avoids overclaiming.

## Design

### 1. Validation Model

Every FIPS claim is classified into one of four levels:

| Level | Meaning | Example | Evidence |
|---|---|---:|---|
| L0 Build-linked | Binary/image built with FIPS module/settings | `go version -m` shows `GOFIPS140=v1.26.0` | build log, verify-fips output, artifact metadata |
| L1 Deployed-FIPS | Deployment uses FIPS-profiled image/config | image digest/tag, Helm values, env/config | rendered manifest, image digest inventory |
| L2 Runtime-observed | Runtime behavior consistent with FIPS mode | TLS cipher negotiation, FIPS endpoint/probe, process/env checks where safe | test report, probe output |
| L3 Certified/external | Vendor/lab certification artifact | CMVP cert, vendor FIPS attestation | external artifact reference/hash |

ZTA Core can produce L0-L2 directly; L3 is referenced, not fabricated.

### 2. Owned Components (ztactl, operators)

#### Build/L0 (already mostly done)
- Keep `make build-fips`, `make verify-fips`, `make audit-crypto`.
- Add image metadata labels/annotations for FIPS images: `io.ztacore.fips=true`, `io.ztacore.gofips140=v1.26.0`, `io.ztacore.go.version=<go version>`, source revision.
- Emit a machine-readable FIPS build report (`dist/fips-build-report.json`) containing binary paths, checksums, `go version -m` GOFIPS140 values, toolchain version, git SHA.

#### Deploy/L1
- Add `values-fips.yaml` (or `profiles.fips.enabled` in values schema; prefer explicit file first to avoid chart complexity).
- FIPS profile sets owned operator/ztactl images to `:fips` (or digest-pinned FIPS tags in release) and adds required FIPS-safe defaults.
- `ztactl` gets a `ztactl fips check` (or `ztactl evidence fips`) command that inspects deployment manifests/pods for FIPS profile expectations. Read-only.

#### Runtime/L2
- **Operators:** add a startup/self-check log or status condition that records `crypto/fips140.Enabled()` and `fips140.Version()` for FIPS builds. Do not fail standard builds. In FIPS profile, optionally gate readiness on `Enabled()==true` via an explicit config flag (`fips.required=true`) so mis-deployed standard images are caught.
- **ztactl:** `ztactl version --json` includes FIPS fields (`fipsEnabled`, `fipsVersion`, `goVersion`, `goFips140` build setting when present).
- **Controller-runtime TLS:** where webhooks/metrics TLS is configured by us, enforce FIPS-approved TLS 1.2+ cipher suites/min version through Go's FIPS mode behavior; document that native FIPS mode constrains crypto. Avoid custom cipher lists unless required; prefer defaults under FIPS mode and test observed negotiation.
- **Integration test:** kind/k3s smoke job deploys FIPS profile, checks pod image digests/tags, reads operator status/log markers, and runs `ztactl` FIPS checks.

### 3. Upstream Components (SPIRE, Cilium, Gatekeeper, others)

#### SPIRE (FP-06 re-scope)
- **L1:** FIPS values profile pins SPIRE images to vetted FIPS-capable tags/digests. Default remains upstream standard images. Iron Bank profile maps to Iron Bank SPIRE images where available.
- **L2:** Runtime validation checks:
  - SPIRE server/agent pods running with expected FIPS image digests.
  - SPIRE server config includes FIPS-approved key types (`jwt_issuer_key_type`, `ca_key_type` already EC_P384 in values; validate rendered config).
  - Workload API socket exists; basic SVID issuance smoke test passes in FIPS cluster.
  - TLS/cipher observation: use `openssl s_client`/`kubectl exec` probe against SPIRE server endpoints where exposed internally; record negotiated protocol/cipher. If endpoint not directly probeable, record as "not observable" with rationale, not pass.
- **L3:** record upstream SPIRE/vendor FIPS certification references as evidence metadata only when provided by image vendor.

#### Cilium (broader upstream)
- **L1:** pin Cilium images/digests in FIPS profile; document whether selected image is FIPS-capable (upstream/vendor/Iron Bank). If no vetted FIPS image is available, mark L1 as "not satisfied" in evidence.
- **L2:** validate Cilium agent/operator running, encryption/mTLS-related config as applicable, and capture `cilium status`/connectivity test output. Cipher-level validation only for endpoints Cilium exposes and supports probing; otherwise record limitation.
- **L3:** attach vendor attestation/cert reference if used.

#### Gatekeeper (broader upstream)
- **L1:** pin Gatekeeper image digests in FIPS profile; prefer Iron Bank/vetted FIPS build.
- **L2:** webhook health/readiness, policy enforcement smoke test, TLS cert/cipher probe on webhook service where feasible. Record Kubernetes API server -> webhook TLS behavior limitations (not fully observable from inside cluster without privileged access).
- **L3:** vendor/cert reference if available.

#### cert-manager / external-secrets / Cedar
- Treat as dependencies with same L0-L3 model. Cedar is especially important if used for runtime ABAC; if Cedar image/build is in scope, require explicit FIPS-capable build evidence or mark gap.

### 4. Evidence Model

#### Evidence artifact
Produce `dist/fips-evidence.json` (and optionally OSCAL component/assessment-results fragment) with:

- `schemaVersion`, `generatedAt`, `gitSha`, `chartVersion`, `profile`.
- `components[]`: name, type (owned/upstream), image repository/tag/digest, source/chart, build FIPS metadata, runtime checks, claim level, status, limitations.
- `checks[]`: id, component, level, command/probe, expected, observed, pass/fail/skip/unknown, stdout/stderr artifact refs.
- `certifications[]`: external references (CMVP cert number, vendor doc URL/hash) - optional.
- `summary`: counts by level/status; overall "FIPS posture" as **not a certification claim**.

#### Storage/publishing
- CI uploads evidence JSON, probe logs, rendered manifests, and build report as artifacts.
- Release attaches evidence artifact alongside SBOMs.
- PolicyEvidenceCollector can be extended later to ingest FIPS evidence into OSCAL ConfigMap; initial implementation can generate file/CI artifact first to avoid CRD churn.

#### Claim language
All generated reports include:

> "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."

### 5. CI / Test Workflow

- **ci.yaml (existing build-fips job):** add FIPS build report artifact and image metadata assertions.
- **New workflow `fips-runtime.yaml` (nightly/manual, and optional on release tags):**
  1. Build/load FIPS images for owned components.
  2. Create kind cluster (standard kernel first; kernel-fips=1 tracked separately by FP-22).
  3. Install chart with `values-fips.yaml` (and optionally `values-ironbank.yaml` overlay).
  4. Run runtime probes and smoke tests.
  5. Collect evidence JSON/logs; fail on L0/L1 checks for owned components, warn or fail-by-policy for upstream depending on profile strictness.
- **Strictness modes:**
  - `fips-profile=strict`: fail if any required component lacks L1 or required L2 checks fail.
  - `fips-profile=observe`: record unknown/not-observable, fail only on owned-component regressions.

### 6. Documentation

- `docs/development/fips-build.md`: build-time GOFIPS140, verify/audit scripts, local workflow.
- `docs/operations/fips-runtime-validation.md`: deploy FIPS profile, run probes, interpret evidence, limitations.
- `docs/operations/fips-deployment-guide.md` (FP-19): end-to-end customer guide; references runtime validation evidence.

## Validation Matrix (initial)

| Component | L0 | L1 | L2 | Initial owner |
|---|---:|---:|---:|---|
| ztactl | build report + go version -m | image digest/profile | `ztactl version --json` reports FIPS, smoke command | Backend/Platform |
| classification-labeler | same | same | startup/status FIPS marker, readiness in strict mode | Backend |
| policy-evidence-collector | same | same | startup/status FIPS marker, evidence generation works | Backend |
| spire-trust-bundle-sync | same | same | startup/status FIPS marker | Backend |
| SPIRE server/agent | N/A (upstream) | digest+config checks | SVID issuance smoke, TLS probe where possible | Platform/SecEng |
| Cilium | N/A | digest/config checks | cilium status/connectivity, probe limits documented | Platform/SecEng |
| Gatekeeper | N/A | digest/config checks | webhook/policy smoke, TLS probe where possible | Platform/SecEng |
| cert-manager/ESO/Cedar | N/A | digest/config checks | health smoke; Cedar crypto evidence required if in ABAC path | Platform |

## Risks and Mitigations

- **Upstream images may not be FIPS-capable.** Mitigation: evidence marks `not satisfied/unknown`; strict profile fails; do not imply compliance.
- **Runtime TLS probing may be limited by service exposure/RBAC.** Mitigation: define allowed probe methods; record `not observable` explicitly.
- **False confidence from "FIPS image" tag.** Mitigation: require digest pinning and build/provenance metadata; tag alone insufficient.
- **CRD churn in evidence collector.** Mitigation: start with file/CI evidence artifact; extend CRD in a later, deliberate change.
- **Kernel-dependent checks on standard CI runners.** Mitigation: separate kernel-fips cluster validation (FP-22+) from initial runtime checks.

## Rollout

1. **Doc + tracker alignment** - land this design, update FP-06-09 descriptions to reference it.
2. **Owned-component runtime markers** - add FIPS status/version to operators and ztactl.
3. **FIPS profile values** - add `values-fips.yaml` and schema/docs; wire owned images.
4. **Evidence report generator** - produce `fips-evidence.json` from build + deploy + probe inputs.
5. **Runtime CI workflow** - kind smoke with strict/observe modes.
6. **Upstream probes** - SPIRE/Cilium/Gatekeeper checks with explicit observability limits.
7. **OSCAL integration** - extend PolicyEvidenceCollector/ztactl evidence to include FIPS evidence.

## Acceptance Criteria

- A reviewer can run a documented command/workflow and get a machine-readable report showing, per component: image digest, FIPS claim level, checks run, pass/fail/unknown, and limitations.
- Owned components fail CI if FIPS-linked build markers are missing or runtime FIPS marker disagrees in strict mode.
- Upstream components are never marked FIPS-compliant without evidence; unknown/unsupported states are explicit.
- Standard build/deploy path remains unaffected.