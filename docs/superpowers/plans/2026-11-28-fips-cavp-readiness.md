# CAVP Input Readiness Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make FP-18's missing inputs machine-visible with an inputs-only readiness checker and an honest runbook; do not claim CAVP results.

**Architecture:** A Python CLI reads an optional manifest (default `config/fips-cavp-manifest.json`) and an optional `acvp` executable path, emitting two checks named under `cavp.inputs.*`. A Python unittest exercises each status path and guards the docs against result claims. Nothing executes vectors, changes CI, or mutates hosts.

**Tech Stack:** Python 3 standard library (`argparse`, `json`, `os`, `sys`, `pathlib`, `subprocess`, `tempfile`, `unittest`), Markdown, GNU Make.

**Spec:** `docs/superpowers/specs/2026-11-28-fips-cavp-readiness-design.md`

## Global Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Check IDs describe inputs only (`cavp.inputs.vector-manifest`, `cavp.inputs.acvp-harness`); no result status is emitted.
- FP-18 stays `In Progress` with no vector set, no harness, and the CI billing blocker recorded.

## Review Focus

- **A `pass` could be read as CAVP success** — report-shape test pins IDs to `cavp.inputs.*` and forbids result wording.
- **Malformed or unvetted manifest passes** — dedicated RED→GREEN tests pin `fail`/`unknown`.
- **Doc claims vectors ran** — doc guard test rejects the exact overclaim phrases.
- **Guard not run** — Task 2 wires it into `make test-fips-scripts`.

---

### Task 1: Checker and tests

**Files:**
- Create: `scripts/fips-cavp-readiness-check.py`
- Create: `scripts/test-fips-cavp-readiness-check.py`

**Interfaces:**
- Consumes: `scripts/fips-host-config-check.py` report shape (`schemaVersion`, `disclaimer`, `checks`, `summary`).
- Produces: `python3 scripts/fips-cavp-readiness-check.py --manifest <path> [--acvp <path>] --output <path>`; exits 1 iff any status is `fail`.
- Produces: test runner consumed by Task 2's Make wiring.

- [ ] **Step 1: Write the failing tests**

Create `scripts/test-fips-cavp-readiness-check.py` with `unittest`, `json`, `os`, `subprocess`, `sys`, `tempfile`, `pathlib`. Define `ROOT`, `CHECKER`, `DOC = ROOT / "docs/development/fips-cavp-readiness.md"`, `DISCLAIMER` verbatim, `STATUSES` tuple. Helper `run_checker(tmp, manifest=None, acvp=None)`: write manifest bytes/text when supplied (skip file when `None`), optionally create an executable file at `tmp/acvp` with mode `0o755` when `acvp=True`, then call `python3 CHECKER --manifest <tmp/manifest.json> [--acvp <tmp/acvp>] --output <tmp/report.json>`; return `(proc, report_or_None)`.

Write six test methods:

  - `test_missing_manifest_is_not_observed`: manifest `None`, acvp `None`; assert exit `0`, both checks `not_observed`, `summary["not_observed"] == 2`.
  - `test_malformed_manifest_fails`: manifest `"{"`; assert exit `1`, manifest check `fail`.
  - `test_unvetted_manifest_is_unknown`: manifest `json.dumps({"vetted": False, "vectors": [{"algorithm": "AES"}]})`; assert exit `0`, manifest check `unknown`.
  - `test_vetted_manifest_passes_inputs_only`: manifest `json.dumps({"vetted": True, "vectors": [{"algorithm": "AES"}]})`; assert exit `0`, manifest check `pass`, harness check `not_observed`.
  - `test_executable_harness_passes`: vetted manifest plus `acvp=True`; assert harness check `pass`.
  - `test_report_shape_and_no_result_claim`: vetted manifest; assert `schemaVersion == 1`, `disclaimer == DISCLAIMER`, `set(summary) == set(STATUSES)`, every check has keys `id/level/expected/observed/status`, every id starts with `"cavp.inputs."`, no id contains `"result"`, and neither `"CAVP tests pass"` nor `"CAVP vectors pass"` appears in the JSON text.

Run: `python3 scripts/test-fips-cavp-readiness-check.py`
Expected: FAIL — checker does not exist.

- [ ] **Step 2: Write the checker**

Create `scripts/fips-cavp-readiness-check.py`:

- Docstring: "Read-only readiness observation for CAVP inputs. This script never executes vectors, runs a lab test, or claims CAVP results."
- `DISCLAIMER` verbatim; `STATUSES` tuple.
- `argparse`: `--manifest` default `config/fips-cavp-manifest.json`; `--acvp` optional path; `--output` required.
- Manifest evaluation: missing/unreadable file → `not_observed` with reason; invalid JSON → `fail`; parsed JSON without `vetted is True` or with an empty/non-list `vectors` → `unknown`; `vetted is True` with a non-empty `vectors` list → `pass` with observed text stating the number of vector sets. Wrap reads in `try/except (OSError, UnicodeError, json.JSONDecodeError)` with distinct reasons.
- Harness evaluation: `--acvp` omitted or path not an executable file → `not_observed`; executable file (`Path.is_file()` and `os.access(path, os.X_OK)`) → `pass`; never `fail`.
- Checks: `id` values exactly `cavp.inputs.vector-manifest` and `cavp.inputs.acvp-harness`, `level = "L1"`, `expected` describing inputs only. Report shape mirrors `scripts/fips-host-config-check.py`; write JSON `indent=2` plus newline, create parent dir; return `1` iff any status `fail`.

Run: `python3 scripts/test-fips-cavp-readiness-check.py`
Expected: PASS — 6 tests.

- [ ] **Step 3: Commit**

```bash
git add scripts/fips-cavp-readiness-check.py scripts/test-fips-cavp-readiness-check.py
git commit -m "feat(fips): add inputs-only CAVP readiness checker"
```

---

### Task 2: Runbook, wiring, tracker, and verification

**Files:**
- Create: `docs/development/fips-cavp-readiness.md`
- Modify: `Makefile`
- Modify: `docs/operations/fips-deployment-guide.md`
- Modify: `scripts/test-fips-cavp-readiness-check.py`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

**Interfaces:**
- Consumes: checker and test from Task 1.
- Produces: `make test-fips-scripts` runs the guard; FP-18 `In Progress` with blockers; no result claim.

- [ ] **Step 1: Add the doc guard test (RED)**

Add `test_doc_guards` to `scripts/test-fips-cavp-readiness-check.py`: assert `DOC.is_file()`, read text, assert `DISCLAIMER in text`, assert `"no CAVP results"` and `"billing"` appear, and assert none of `"CAVP tests pass"`, `"CAVP vectors pass"`, `"FIPS 140-3 certified system"` appears. Run the test; expect FAIL on the new method.

- [ ] **Step 2: Write the runbook**

Create `docs/development/fips-cavp-readiness.md` with level-2 sections `## Purpose`, `## Current state`, `## Readiness check`, `## Limitations`. Content:

- Purpose: FP-18 requires CAVP vectors in CI; this runbook records input readiness only and produces no CAVP results. Link `../operations/fips-deployment-guide.md`.
- Current state: no vetted vector set and no `acvp` harness exist in the repo; GitHub Actions is blocked by an account billing/spending-limit issue. State explicitly "no CAVP results are claimed or produced" (the test requires that exact lowercase phrase).
- Readiness check: show `python3 scripts/fips-cavp-readiness-check.py --manifest config/fips-cavp-manifest.json --output dist/fips-cavp-readiness.json`; describe the two `cavp.inputs.*` checks and all five statuses; state `pass` means inputs are present/structured, not that vectors ran.
- Limitations: FP-18 remains in progress; FP-20 and FP-21 remain blocked; no lab/certification claim; include the verbatim disclaimer on its own line at the end.

Run: `python3 scripts/test-fips-cavp-readiness-check.py`; expect all seven tests PASS.

- [ ] **Step 3: Wire and link**

Add `@python3 scripts/test-fips-cavp-readiness-check.py` to `test-fips-scripts` in `Makefile` immediately after `@python3 scripts/test-fips-kind-readiness-check.py`. In `docs/operations/fips-deployment-guide.md` `## Pending work and limitations`, add a sentence linking `../development/fips-cavp-readiness.md` for input readiness.

- [ ] **Step 4: Update the tracker**

Change only the FP-18 row: status `In Progress`, Blocker `No vetted CAVP vector set or acvp harness; GitHub Actions billing/spending-limit block`, acceptance cell unchanged, notes append `Inputs-only readiness checker and runbook added; no CAVP results claimed; FP-20/FP-21 remain blocked`. Leave FP-12/FP-13/FP-20/FP-21 statuses unchanged.

- [ ] **Step 5: Verify the whole branch**

Run: `bash -c 'python3 scripts/test-fips-cavp-readiness-check.py && python3 scripts/test-fips-kind-readiness-check.py && python3 scripts/test-fips-deployment-guide.py && python3 scripts/test-fips-host-config-check.py && make test-fips-scripts && make test-unit && cargo test --manifest-path cedar-evaluator/Cargo.toml && python3 scripts/test-fips-image-inventory.py && python3 scripts/test-fips-evidence-report.py && git diff --check'`
Expected: all green; no forbidden crypto setting introduced.

- [ ] **Step 6: Commit**

```bash
git add docs/development/fips-cavp-readiness.md Makefile docs/operations/fips-deployment-guide.md scripts/test-fips-cavp-readiness-check.py engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "docs(fips): add CAVP input readiness runbook and wire guard"
```
