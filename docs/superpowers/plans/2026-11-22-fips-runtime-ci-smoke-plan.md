# FIPS Runtime CI Smoke Workflow Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Add a `fips-runtime.yaml` GitHub Actions workflow that deploys ZTA Core with the FIPS values overlay on kind, runs owned-component FIPS runtime smoke checks, and uploads machine-readable evidence artifacts.

**Architecture:** Reuse existing kind/helm patterns from `ci.yaml` but keep FIPS runtime validation separate (manual/nightly) to avoid slowing the default PR path. Validate L0/L1/L2-lite owned-component signals: FIPS image tags/digests, operator startup FIPS markers, and `ztactl version --json` FIPS fields. Record unknown/not-observed for upstream components.

**Tech Stack:** GitHub Actions, kind, kubectl, Helm, Bash, Python 3, existing FIPS scripts.

**Spec:** `docs/superpowers/specs/2026-11-22-fips-runtime-validation-design.md` (Sections 2, 4, 5; rollout item 5).

**Status:** Implemented and verified on 2026-11-24. Core deliverables exist (`scripts/fips-runtime-smoke.sh`, `scripts/test-fips-runtime-smoke.sh`, `.github/workflows/fips-runtime.yaml`, `docs/operations/fips-runtime-validation.md`) and have evolved beyond the original minimal scope (TLS targets/files, evidence merge, OSCAL export).

## Global Constraints

- Toolchain floor: Go **1.26.12** — Go Cryptographic Module v1.26.0 (CMVP cert #5581) is only complete from that release; earlier 1.26.x links an earlier iteration.
- FIPS module version pinned verbatim to `v1.26.0`; no `latest`, `inprocess`, or `certified` aliases.
- `GOFIPS140` is a **build-time** setting. Do not add `GODEBUG=fips140=on` to production images; it is only for audit testing.
- `GODEBUG=fips140=only` is a **test-only** mode (crashes by design) and must never reach a shipped image.
- The legacy `-tags=boringcrypto` / `GOEXPERIMENT=boringcrypto` path is unsupported and incompatible with native mode; do not introduce it.
- Standard builds must remain standard: no FIPS build settings in `bin/manager`, `bin/ztactl`, or their CI artifacts.
- Evidence must be honest: report observed facts only; never claim whole-system FIPS 140-3 certification.

## Review Focus

- **No production FIPS-only toggles** — workflow/scripts must not set `GODEBUG=fips140=only` in deployed manifests; `fips140=on` only in explicit audit test steps if used. Test: grep workflow for `fips140=only`.
- **Owned-component strictness** — strict mode should fail if owned FIPS markers are missing or wrong; upstream unknowns should be recorded, not silently passed. Test: smoke script unit/fixture test covers pass/fail/unknown.
- **Cluster cleanup** — kind cluster must be deleted even on failure. Test: workflow has `if: always()` cleanup.
- **No secret leakage** — logs/artifacts must not dump kubeconfigs/tokens/secrets. Test: artifact list is explicit.
- **Standard CI unaffected** — new workflow is separate from `ci.yaml` PR path.

---

### Task 1: Runtime smoke check script

**Files:**
- Create: `scripts/fips-runtime-smoke.sh`
- Create: `scripts/test-fips-runtime-smoke.sh`

**Interfaces:**
- Consumes: `kubectl` context, namespace list, expected FIPS module `v1.26.0`, mode `strict|observe`.
- Produces: `dist/fips-runtime-smoke.json` with component checks/statuses; exit 0 when owned checks pass (or observe-mode non-blocking), exit nonzero on owned strict failures.

- [x] **Step 1: Write failing smoke test**

Create `scripts/test-fips-runtime-smoke.sh` that runs script with `--help` or a fixture mode and asserts JSON keys exist; include a negative case where missing markers cause nonzero in strict mode.

- [x] **Step 2: Run test to verify it fails**

Run: `bash scripts/test-fips-runtime-smoke.sh`
Expected: FAIL because script missing.

- [x] **Step 3: Implement `scripts/fips-runtime-smoke.sh`**

Check owned operator deployments/pods are Ready; inspect logs for `FIPS runtime status` and `fips.enabled`; if `ztactl` image/pod available, run `ztactl version --json` and assert `fipsEnabled`/`fipsVersion`. Emit JSON summary with `pass|fail|unknown|not_observed`.

- [x] **Step 4: Run test to verify it passes**

Run: `bash scripts/test-fips-runtime-smoke.sh`
Expected: PASS.

- [x] **Step 5: Commit**

```bash
git add scripts/fips-runtime-smoke.sh scripts/test-fips-runtime-smoke.sh
git commit -m "test: add FIPS runtime smoke checks"
```

### Task 2: `fips-runtime.yaml` workflow

**Files:**
- Create: `.github/workflows/fips-runtime.yaml`

**Interfaces:**
- Consumes: `make build-fips`, `charts/ztacore/values-fips.yaml`, smoke script.
- Produces: workflow_dispatch/schedule workflow that creates kind cluster, loads FIPS images, installs chart with values-fips, runs smoke checks, uploads `dist/fips-runtime-smoke.json` and evidence artifacts, deletes cluster with `if: always()`.

- [x] **Step 1: Create workflow skeleton**

Add `workflow_dispatch` inputs: `profile` (`strict|observe`, default strict). Add nightly schedule.

- [x] **Step 2: Add build/deploy/smoke steps**

Reuse ci.yaml kind pattern: setup Go/kubectl/helm/kind, build-fips images, load into kind, helm install with `-f charts/ztacore/values-fips.yaml`, run smoke script.

- [x] **Step 3: Validate YAML**

Run: `python3 -c 'import yaml,sys; yaml.safe_load(open(sys.argv[1]))' .github/workflows/fips-runtime.yaml`
Expected: exit 0.

- [x] **Step 4: Verify no unsafe FIPS debug flags**

Run: `grep -n "fips140=only" .github/workflows/fips-runtime.yaml && exit 1 || echo OK`
Expected: OK.

- [x] **Step 5: Commit**

```bash
git add .github/workflows/fips-runtime.yaml
git commit -m "ci: add FIPS runtime smoke workflow"
```

### Task 3: Docs and tracker

**Files:**
- Modify: `docs/development/fips-build.md` or create `docs/operations/fips-runtime-validation.md`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

- [x] **Step 1: Document workflow usage and strict/observe modes**
- [x] **Step 2: Update tracker FP-09/related notes**
- [x] **Step 3: `git diff --check`**
- [x] **Step 4: Commit**