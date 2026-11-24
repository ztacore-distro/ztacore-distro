# FIPS Values Profile and Evidence Report Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a `values-fips.yaml` Helm overlay for owned ZTA Core components and generate a machine-readable `fips-evidence.json` that combines FIPS build report data with deployment/image metadata for L0/L1 evidence.

**Architecture:** Keep FIPS deployment opt-in via an explicit values overlay. Generate evidence with a small Python script that consumes `dist/fips-build-report.json` and a deployment image inventory (JSON/YAML produced by `helm template` or a simple manifest scan) and emits `dist/fips-evidence.json` with explicit claim levels and limitations. Do not claim system certification.

**Tech Stack:** Helm values YAML, Bash, Python 3, GNU Make, GitHub Actions, Go build artifacts.

**Spec:** `docs/superpowers/specs/2026-11-22-fips-runtime-validation-design.md` (Sections 1, 2, 4, 5; rollout items 3 and 4).

**Status:** Implemented and verified on 2026-11-24. Core deliverables present (`charts/ztacore/values-fips.yaml`, `scripts/fips-image-inventory.py`, `scripts/fips-evidence-report.py`, `scripts/fips-evidence-to-oscal.py`, Makefile/CI wiring, `docs/development/fips-build.md`, `docs/operations/fips-runtime-validation.md`). Added `scripts/test-values-fips.sh` smoke test. Optional thin wrapper `scripts/fips-evidence-report.sh` not added (Python entrypoint used directly).

## Global Constraints

- Toolchain floor: Go **1.26.12** — Go Cryptographic Module v1.26.0 (CMVP cert #5581) is only complete from that release; earlier 1.26.x links an earlier iteration.
- FIPS module version pinned verbatim to `v1.26.0`; no `latest`, `inprocess`, or `certified` aliases.
- `GOFIPS140` is a **build-time** setting. Do not add `GODEBUG=fips140=on` to production images; it is only for audit testing.
- `GODEBUG=fips140=only` is a **test-only** mode (crashes by design) and must never reach a shipped image.
- The legacy `-tags=boringcrypto` / `GOEXPERIMENT=boringcrypto` path is unsupported and incompatible with native mode; do not introduce it.
- Standard builds must remain standard: no FIPS build settings in `bin/manager`, `bin/ztactl`, or their CI artifacts.
- Evidence must be honest: report observed facts only; never claim whole-system FIPS 140-3 certification.

## Review Focus

- **Standard values unchanged** — `values.yaml` default behavior must remain unchanged; FIPS only enabled via explicit overlay. Test: render/template with default values has no `:fips` owned image tags introduced by this plan.
- **Owned images pinned/identified clearly** — FIPS overlay must set owned operator images to FIPS variants (tag or digest strategy) without mutating upstream component images silently. Test: template with `values-fips.yaml` shows owned operator images with `fips` tag/digest and others unchanged except intentional fips-safe settings.
- **Evidence claim boundaries** — `fips-evidence.json` must include claim level and "not a certification" statement/field; unknown/not-observable states must be explicit. Test: generated report contains `certificationClaim`/`disclaimer` and status enum allows `pass|fail|unknown|not_observed|not_applicable`.
- **Missing inputs fail clearly** — evidence generator should fail with actionable error when required build report/inventory is missing or malformed. Test: run script without input and assert nonzero + message.
- **No secret/private material in evidence** — report includes digests, paths, versions, checks; no kubeconfig secrets, tokens, private keys. Test: report schema has no secret fields and script does not read env secrets.

---

### Task 1: `values-fips.yaml` overlay for owned components

**Files:**
- Create: `charts/ztacore/values-fips.yaml`
- Test: `scripts/test-values-fips.sh` (lightweight shell smoke test) or Makefile smoke target

**Interfaces:**
- Consumes: existing chart values structure in `charts/ztacore/values.yaml`.
- Produces: Helm overlay file setting owned operator images to FIPS-tagged images (`ghcr.io/ztacore-distro/<component>:fips` by default) and documenting digest-pinning override; standard values remain untouched.

- [ ] **Step 1: Write the failing smoke test**

Create `scripts/test-values-fips.sh` that runs `helm template` (or `yq`/`python` fallback if helm unavailable in unit env; prefer helm if present, else static YAML checks) and asserts:
- default values output does not contain `classification-labeler:fips`
- overlay output contains `ghcr.io/ztacore-distro/classification-labeler:fips`, `spire-trust-bundle-sync:fips`, `policy-evidence-collector:fips`

- [ ] **Step 2: Run test to verify it fails**

Run: `bash scripts/test-values-fips.sh`
Expected: FAIL because `charts/ztacore/values-fips.yaml` missing.

- [ ] **Step 3: Implement `values-fips.yaml`**

Add overlay with owned operator image tags set to `fips` and `pullPolicy: IfNotPresent` preserved where appropriate. Include comments: FIPS images are GOFIPS140=v1.26.0 builds; pin digests in release environments; overlay is opt-in.

- [ ] **Step 4: Run test to verify it passes**

Run: `bash scripts/test-values-fips.sh`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add charts/ztacore/values-fips.yaml scripts/test-values-fips.sh
git commit -m "feat(chart): add FIPS values overlay for owned components"
```

### Task 2: FIPS evidence report generator

**Files:**
- Create: `scripts/fips-evidence-report.py`
- Create: `scripts/fips-evidence-report.sh` (thin wrapper, optional; can be just python)
- Test: `scripts/test-fips-evidence-report.py` or shell smoke test

**Interfaces:**
- Consumes: `dist/fips-build-report.json` (schemaVersion 1 from Slice 1), optional image inventory JSON path, git SHA, chart version.
- Produces: `dist/fips-evidence.json` with `schemaVersion`, `generatedAt`, `gitSha`, `profile`, `disclaimer`, `components[]`, `checks[]`, `summary`.

- [ ] **Step 1: Write the failing test**

Create a Python unittest that feeds a minimal build report fixture and image inventory fixture; expects output JSON with required keys, `disclaimer` containing "does not constitute FIPS 140-3 certification", owned components with L0/L1 checks, and unknown upstream components marked `unknown`.

- [ ] **Step 2: Run test to verify it fails**

Run: `python3 -m unittest scripts/test-fips-evidence-report.py -v`
Expected: FAIL because generator missing.

- [ ] **Step 3: Implement generator**

Implement `scripts/fips-evidence-report.py` with argparse: `--build-report`, `--image-inventory`, `--output`, `--profile`, `--chart-version`. Validate inputs; emit stable sorted JSON. Status enum: `pass|fail|unknown|not_observed|not_applicable`. Claim levels L0-L3 as strings/ints per design. Do not read secrets.

- [ ] **Step 4: Run test to verify it passes**

Run: `python3 -m unittest scripts/test-fips-evidence-report.py -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add scripts/fips-evidence-report.py scripts/test-fips-evidence-report.py
git commit -m "feat: generate machine-readable FIPS evidence report"
```

### Task 3: Makefile and CI wiring

**Files:**
- Modify: `Makefile`
- Modify: `.github/workflows/ci.yaml`

**Interfaces:**
- Consumes: `fips-build-report` target and `scripts/fips-evidence-report.py`.
- Produces: `make fips-evidence-report` target; CI build-fips job generates and uploads `dist/fips-evidence.json`.

- [ ] **Step 1: Write failing check**

Run: `make fips-evidence-report` before target exists.
Expected: FAIL with "No rule to make target".

- [ ] **Step 2: Implement Makefile/CI wiring**

Add `fips-evidence-report` target depending on `fips-build-report` and generating image inventory from chart template where possible (or a minimal owned-components inventory file). In CI build-fips job, generate evidence report and include `dist/fips-evidence.json` in `fips-artifacts`.

- [ ] **Step 3: Verify**

Run: `make build-fips && bash scripts/fips-build-report.sh dist/fips-build-report.json && python3 scripts/fips-evidence-report.py --build-report dist/fips-build-report.json --image-inventory charts/ztacore/values-fips.yaml --output dist/fips-evidence.json --profile fips --chart-version 0.1.8-gtm`
Expected: `dist/fips-evidence.json` created with required keys.

- [ ] **Step 4: Commit**

```bash
git add Makefile .github/workflows/ci.yaml
git commit -m "ci: generate and upload FIPS evidence report"
```

### Task 4: Docs and tracker update

**Files:**
- Modify: `docs/development/fips-build.md`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

**Interfaces:**
- Consumes: implemented values-fips overlay and evidence generator.
- Produces: doc section for values-fips/evidence report; tracker notes for FP-06/07/08/09 pointing at Slice 2.

- [ ] **Step 1: Update docs**

Add how to render/deploy with `values-fips.yaml` and generate `fips-evidence.json`; restate not-a-certification disclaimer.

- [ ] **Step 2: Update tracker**

Mark FP-08 progress notes if appropriate, and add Slice 2 references for FP-06-09 runtime/evidence work.

- [ ] **Step 3: Verify**

Run: `git diff --check`
Expected: clean.

- [ ] **Step 4: Commit**

```bash
git add docs/development/fips-build.md engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "docs: add FIPS values profile and evidence workflow"
```