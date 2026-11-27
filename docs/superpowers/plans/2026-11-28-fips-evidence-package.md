# FIPS Evidence Package Readiness Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make FP-28's missing evidence machine-visible with a read-only artifact inventory and an honest runbook; never claim a complete package.

**Architecture:** A Python CLI inspects a `dist` directory for known evidence artifacts and emits absent-result checks for CAVP, FIPS-mode STIG, and the customer PDF. A Make target writes the report; Python unittests exercise every status path and guard the runbook.

**Tech Stack:** Python 3 standard library (`argparse`, `json`, `sys`, `pathlib`, `subprocess`, `tempfile`, `unittest`), GNU Make, Markdown.

**Spec:** `docs/superpowers/specs/2026-11-28-fips-evidence-package-design.md`

## Global Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- `package.cavp-results`, `package.stig-fips-scan`, and `package.customer-pdf` are always `not_observed`.
- FP-28 stays `In Progress`; no PDF, CAVP result, or STIG result claim.

## Review Focus

- **Artifact inventory read as package approval** — IDs and runbook guard reject completeness claims.
- **Malformed artifact passes** — RED→GREEN tests pin `fail`.
- **Missing results upgraded** — explicit test pins the three always-`not_observed` checks.
- **Guard not run** — Task 2 wires it into `make test-fips-scripts`.

---

### Task 1: Checker and tests

**Files:**
- Create: `scripts/fips-evidence-package-check.py`
- Create: `scripts/test-fips-evidence-package-check.py`

**Interfaces:**
- Consumes: `scripts/fips-host-config-check.py` report shape (`schemaVersion`, `disclaimer`, `checks`, `summary`).
- Produces: `python3 scripts/fips-evidence-package-check.py --dist <dir> --output <path>`; exits 1 iff any status is `fail`.
- Produces: test runner consumed by Task 2's Make wiring.

- [ ] **Step 1: Write the failing tests**

Create `scripts/test-fips-evidence-package-check.py` with `unittest`, `json`, `subprocess`, `sys`, `tempfile`, `pathlib`. Define `ROOT`, `CHECKER`, `RUNBOOK = ROOT / "docs/development/fips-evidence-package.md"`, `DISCLAIMER` verbatim, `STATUSES`, and `ABSENT = ("package.cavp-results", "package.stig-fips-scan", "package.customer-pdf")`. Helper `run_check(tmp, artifacts=None)` where `artifacts` maps relative dist paths to file text; write each file (creating parents), then call `python3 CHECKER --dist <tmp/dist> --output <tmp/report.json>`; return `(proc, report_or_None)`. Helper `status_of`.

Write six test methods:

  - `test_empty_dist_reports_not_observed`: no artifacts; exit `0`; every artifact check and every `ABSENT` check is `not_observed`.
  - `test_valid_artifact_passes`: `dist/fips-evidence.json` = `json.dumps({"ok": True})`; exit `0`; `package.artifact.fips-evidence.json` is `pass`.
  - `test_malformed_artifact_fails`: same path = `"{"`; exit `1`; that check is `fail`.
  - `test_empty_artifact_fails`: same path = `"  \n"`; exit `1`; that check is `fail`.
  - `test_absent_results_never_pass`: with a valid artifact and with no artifacts, each `ABSENT` id is `not_observed` and no id contains `result` outside the pinned three.
  - `test_report_shape`: valid artifact; assert `schemaVersion == 1`, `disclaimer == DISCLAIMER`, `set(summary) == set(STATUSES)`, and every check has keys `id/level/expected/observed/status`.

Run: `python3 scripts/test-fips-evidence-package-check.py`
Expected: FAIL — checker does not exist.

- [ ] **Step 2: Write the checker**

Create `scripts/fips-evidence-package-check.py`:

- Docstring: "Read-only inventory of FIPS evidence artifacts. This script never assembles a package or claims test results."
- `DISCLAIMER` verbatim; `STATUSES` tuple.
- `ARTIFACTS` tuple of relative paths: `fips-build-report.json`, `fips-image-inventory.json`, `fips-evidence.json`, `fips-evidence.oscal.json`, `fips-host-config-check.json`, `fips-kind-readiness.json`, `fips-cavp-readiness.json`, `fips-deploy-plan.json`, `fips-runtime-smoke.json`, `fips-spire-svid-probe.json`, `fips-tls-probe.json`.
- `ABSENT` tuple with reason strings: `package.cavp-results` ("no CAVP results produced in this repository"), `package.stig-fips-scan` ("no FIPS-mode STIG scan artifact"), `package.customer-pdf` ("no customer package PDF assembled").
- `argparse`: `--dist` default `dist`; `--output` required.
- Artifact evaluation: missing or unreadable file → `not_observed`; blank file or invalid JSON (including non-object JSON) → `fail`; valid JSON → `pass` with observed "artifact exists with valid JSON (contents not interpreted)".
- Checks: `level = "L1"`, `expected` describes presence/validity only for artifacts and explicitly "not available in this repository" for absent results.
- Report shape mirrors `scripts/fips-host-config-check.py`; write JSON `indent=2` + newline with parent dirs created; return `1` iff any status `fail`.

Run: `python3 scripts/test-fips-evidence-package-check.py`
Expected: PASS — 6 tests.

- [ ] **Step 3: Commit**

```bash
git add scripts/fips-evidence-package-check.py scripts/test-fips-evidence-package-check.py
git commit -m "feat(fips): add read-only evidence package inventory checker"
```

---

### Task 2: Runbook, Make target, wiring, and verification

**Files:**
- Create: `docs/development/fips-evidence-package.md`
- Modify: `Makefile`
- Modify: `docs/operations/fips-deployment-guide.md`
- Modify: `scripts/test-fips-evidence-package-check.py`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

**Interfaces:**
- Consumes: checker and test from Task 1.
- Produces: `make fips-evidence-package` writes `dist/fips-evidence-package.json`; `make test-fips-scripts` runs the guard; FP-28 `In Progress`.

- [ ] **Step 1: Add the runbook guard test (RED)**

Add `test_runbook_guards`: assert `RUNBOOK.is_file()`, read text, assert `DISCLAIMER` and `"no CAVP results"` and `"not_observed"` are present, and assert none of `"complete package"`, `"CAVP results included"`, `"STIG scan passed"`, `"customer package is ready"`, `"FIPS 140-3 certified system"` appears. Run the test; expect FAIL.

- [ ] **Step 2: Write the runbook**

Create `docs/development/fips-evidence-package.md` with level-2 sections `## Purpose`, `## Current state`, `## Inventory check`, `## Limitations`. Content:

- Purpose: FP-28 requires a customer PDF; this runbook records which artifacts exist and which do not, without producing a package. Link `../operations/fips-deployment-guide.md` and `fips-cavp-readiness.md`.
- Current state: build/evidence artifacts can be generated locally; no CAVP results, no FIPS-mode STIG scan, and no PDF exist. State exactly "no CAVP results are claimed or produced here" and use the word `billing` for the CI blocker.
- Inventory check: show `make fips-evidence-package`; explain it writes `dist/fips-evidence-package.json`; describe artifact checks and the three always-`not_observed` checks; state all five statuses and that `unknown`/`not_observed` are never upgraded to `pass`.
- Limitations: FP-28 in progress; FP-26/FP-27 dependencies; no lab, certificate, or system-FIPS claim; verbatim disclaimer on its own line at the end.
- Avoid all phrases forbidden by the guard test.

Run: `python3 scripts/test-fips-evidence-package-check.py`; expect all seven tests PASS.

- [ ] **Step 3: Add the Make target and wire the guard**

Add after `fips-deploy-plan`:

```make
.PHONY: fips-evidence-package
fips-evidence-package: ## Inventory available FIPS evidence artifacts without assembling a package
	@mkdir -p dist
	@python3 scripts/fips-evidence-package-check.py --dist dist --output dist/fips-evidence-package.json
```

Add `@python3 scripts/test-fips-evidence-package-check.py` to `test-fips-scripts` immediately after `@python3 scripts/test-fips-deploy-plan.py`. In `docs/operations/fips-deployment-guide.md` `## Pending work and limitations`, add a sentence linking `../development/fips-evidence-package.md`.

Verify: `make fips-evidence-package` exits 0 and the report has `package.cavp-results`, `package.stig-fips-scan`, and `package.customer-pdf` all `not_observed`.

- [ ] **Step 4: Update the tracker**

Change only the FP-28 row: status `In Progress`, Blocker `No CAVP results; no FIPS-mode STIG scan; GitHub Actions billing/spending-limit block`, acceptance cell unchanged, notes append `Read-only evidence inventory and runbook added; no package assembled; CAVP/STIG/PDF remain not_observed`. Leave FP-26/FP-27 statuses unchanged.

- [ ] **Step 5: Verify the whole branch**

Run: `bash -c 'python3 scripts/test-fips-evidence-package-check.py && python3 scripts/test-fips-deploy-plan.py && python3 scripts/test-fips-cavp-readiness-check.py && python3 scripts/test-fips-kind-readiness-check.py && python3 scripts/test-fips-deployment-guide.py && make test-fips-scripts && make test-unit && cargo test --manifest-path cedar-evaluator/Cargo.toml && python3 scripts/test-fips-image-inventory.py && python3 scripts/test-fips-evidence-report.py && git diff --check'`
Expected: all green.

- [ ] **Step 6: Commit**

```bash
git add docs/development/fips-evidence-package.md Makefile docs/operations/fips-deployment-guide.md scripts/test-fips-evidence-package-check.py engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "docs(fips): add evidence package readiness runbook and wire guard"
```
