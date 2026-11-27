# FIPS Deploy Plan Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a render-only FIPS deploy plan for FP-23 that proves the FIPS overlay renders locally while recording cluster state as `not_observed`.

**Architecture:** A Python CLI inspects a rendered manifest and values file, always emitting a third check for the unobserved cluster state. A Make target renders the chart with `helm template` and invokes the CLI. Python unittests exercise the checker and guard the runbook.

**Tech Stack:** Python 3 standard library (`argparse`, `json`, `sys`, `pathlib`, `subprocess`, `tempfile`, `unittest`), Helm 4, GNU Make, Markdown.

**Spec:** `docs/superpowers/specs/2026-11-28-fips-deploy-plan-design.md`

## Global Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Cluster state check is always `not_observed`; no pod Ready, mTLS, or policy result is emitted.
- FP-23 stays `In Progress` with the FP-22 blocker; acceptance unchanged.

## Review Focus

- **Rendered plan read as a deployment** — runbook guard and ID naming reject readiness claims.
- **Empty/manifest missing inputs pass** — dedicated RED→GREEN tests pin `fail`/`not_observed`.
- **Cluster state upgraded** — explicit test asserts `not_observed` on every input combination.
- **Guard not run** — Task 2 wires it into `make test-fips-scripts`.

---

### Task 1: Checker and tests

**Files:**
- Create: `scripts/fips-deploy-plan-check.py`
- Create: `scripts/test-fips-deploy-plan.py`

**Interfaces:**
- Consumes: `scripts/fips-host-config-check.py` report shape (`schemaVersion`, `disclaimer`, `checks`, `summary`).
- Produces: `python3 scripts/fips-deploy-plan-check.py --manifest <path> --values <path> --output <path>`; exits 1 iff any status is `fail`.
- Produces: test runner consumed by Task 2's Make wiring.

- [ ] **Step 1: Write the failing tests**

Create `scripts/test-fips-deploy-plan.py` with `unittest`, `tempfile`, `pathlib`, `subprocess`, `sys`, `json`. Define `ROOT`, `CHECKER`, `RUNBOOK = ROOT / "docs/operations/fips-deploy-plan.md"`, `DISCLAIMER` verbatim, `STATUSES`. Helper `run_check(tmp, manifest=None, values="profile: fips\n")` writes each supplied file under `tmp`, runs `python3 CHECKER --manifest <tmp/manifest.yaml> --values <tmp/values.yaml> --output <tmp/report.json>`, and returns `(proc, report_or_None)`. Helper `status_of(report, check_id)`.

Write six test methods:

  - `test_missing_manifest_is_not_observed`: manifest `None`; exit `0`, `fips-deploy.manifest.rendered == "not_observed"`, `fips-deploy.cluster.state == "not_observed"`.
  - `test_empty_manifest_fails`: manifest `"\n  \n"`; exit `1`, manifest status `fail`.
  - `test_rendered_manifest_passes`: manifest `"apiVersion: v1\nkind: ConfigMap\n"`; exit `0`, manifest status `pass`, values status `pass`.
  - `test_missing_values_is_not_observed`: manifest rendered, values `None`; values status `not_observed`, exit `0`.
  - `test_cluster_state_is_always_not_observed`: for both rendered and missing manifests, assert `fips-deploy.cluster.state == "not_observed"` and no check id contains `pods`, `ready`, `mtls`, or `policy`.
  - `test_report_shape`: rendered manifest; assert `schemaVersion == 1`, `disclaimer == DISCLAIMER`, `set(summary) == set(STATUSES)`, and every check has keys `id/level/expected/observed/status`.

Run: `python3 scripts/test-fips-deploy-plan.py`
Expected: FAIL — checker does not exist.

- [ ] **Step 2: Write the checker**

Create `scripts/fips-deploy-plan-check.py`:

- Docstring: "Read-only observation of a rendered FIPS deploy plan. This script never deploys, starts pods, or claims a cluster result."
- `DISCLAIMER` verbatim; `STATUSES` tuple.
- `argparse`: required `--manifest`, `--values`, `--output`.
- Helper `file_check(path, expected, missing_observed)` → `not_observed` when file missing, `fail` when file has no non-whitespace content, `pass` otherwise; catch `(OSError, UnicodeError)` as `not_observed`.
- Checks, in order:
  1. `fips-deploy.manifest.rendered` — expected "non-empty rendered FIPS manifest".
  2. `fips-deploy.values.profile` — expected "existing FIPS values overlay".
  3. `fips-deploy.cluster.state` — expected "cluster observation supplied by a separate deploy run"; status always `not_observed`, observed "no deployment or cluster observation performed".
- Report shape mirrors `scripts/fips-host-config-check.py`; write JSON `indent=2` + newline with parent dirs created; return `1` iff any status `fail`.

Run: `python3 scripts/test-fips-deploy-plan.py`
Expected: PASS — 6 tests.

- [ ] **Step 3: Commit**

```bash
git add scripts/fips-deploy-plan-check.py scripts/test-fips-deploy-plan.py
git commit -m "feat(fips): add read-only deploy plan checker"
```

---

### Task 2: Make target, runbook, wiring, and verification

**Files:**
- Create: `docs/operations/fips-deploy-plan.md`
- Modify: `Makefile`
- Modify: `docs/operations/fips-deployment-guide.md`
- Modify: `scripts/test-fips-deploy-plan.py`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

**Interfaces:**
- Consumes: checker and test from Task 1.
- Produces: `make fips-deploy-plan` renders locally; `make test-fips-scripts` runs the guard; FP-23 `In Progress`.

- [ ] **Step 1: Add the runbook guard test (RED)**

Add `test_runbook_guards` to `scripts/test-fips-deploy-plan.py`: assert `RUNBOOK.is_file()`, read text, assert `DISCLAIMER` and `"not_observed"` present, and assert none of `"pods are Ready"`, `"mTLS works"`, `"policies enforce"`, `"cluster is FIPS validated"` appears. Run the test; expect FAIL.

- [ ] **Step 2: Write the runbook**

Create `docs/operations/fips-deploy-plan.md` with level-2 sections `## Purpose`, `## Render the plan`, `## Report`, `## Limitations`. Content:

- Purpose: FP-23 requires a full FIPS deployment, which is not possible while FP-22's host-kernel precondition is unmet; this runbook renders the FIPS Helm profile locally and records no cluster result. Link `fips-deployment-guide.md` and `fips-kind-cluster.md`.
- Render the plan: show `make fips-deploy-plan`; explain it runs `helm template` with `charts/ztacore/values-fips.yaml` and writes `dist/fips-deploy-plan.yaml` and `dist/fips-deploy-plan.json`; it does not install or upgrade anything.
- Report: describe the three check IDs and all five statuses; state that `fips-deploy.cluster.state` is always `not_observed`.
- Limitations: no image pulls, pods, mTLS, policy enforcement, CAVP, or system-FIPS claim; include the verbatim disclaimer on its own line at the end.
- Avoid the exact phrases forbidden by the guard test.

Run: `python3 scripts/test-fips-deploy-plan.py`; expect all seven tests PASS.

- [ ] **Step 3: Add the Make target and wire the guard**

Add after `fips-evidence-oscal`:

```make
.PHONY: fips-deploy-plan
fips-deploy-plan: ## Render FIPS profile manifests without deploying
	@mkdir -p dist
	@helm template ztacore-fips $(CHARTS_DIR) --namespace ztacore-system -f $(CHARTS_DIR)/values-fips.yaml > dist/fips-deploy-plan.yaml
	@python3 scripts/fips-deploy-plan-check.py --manifest dist/fips-deploy-plan.yaml --values $(CHARTS_DIR)/values-fips.yaml --output dist/fips-deploy-plan.json
```

Add `@python3 scripts/test-fips-deploy-plan.py` to `test-fips-scripts` immediately after `@python3 scripts/test-fips-cavp-readiness-check.py`. In `docs/operations/fips-deployment-guide.md` section 4, add a sentence linking `fips-deploy-plan.md` as the render-only plan.

Verify: `make fips-deploy-plan` exits 0 and `python3 -c 'import json; d=json.load(open("dist/fips-deploy-plan.json")); assert all(c["status"]!="fail" for c in d["checks"]); assert any(c["id"]=="fips-deploy.cluster.state" and c["status"]=="not_observed" for c in d["checks"])'`.

- [ ] **Step 4: Update the tracker**

Change only the FP-23 row: status `In Progress`, Blocker `FP-22 host kernel fips=1 unmet; no FIPS cluster created`, acceptance cell unchanged, notes append `Render-only deploy plan added; cluster state remains not_observed; no pods/mTLS/policy claim`. Leave FP-22 and FP-24–FP-27 unchanged.

- [ ] **Step 5: Verify the whole branch**

Run: `bash -c 'python3 scripts/test-fips-deploy-plan.py && python3 scripts/test-fips-cavp-readiness-check.py && python3 scripts/test-fips-kind-readiness-check.py && python3 scripts/test-fips-deployment-guide.py && make test-fips-scripts && make test-unit && cargo test --manifest-path cedar-evaluator/Cargo.toml && python3 scripts/test-fips-image-inventory.py && python3 scripts/test-fips-evidence-report.py && git diff --check'`
Expected: all green.

- [ ] **Step 6: Commit**

```bash
git add docs/operations/fips-deploy-plan.md Makefile docs/operations/fips-deployment-guide.md scripts/test-fips-deploy-plan.py engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "feat(fips): add render-only deploy plan for FIPS profile"
```
