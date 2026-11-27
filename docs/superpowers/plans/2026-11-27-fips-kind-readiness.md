# FIPS Kind Readiness Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Advance FP-22 with a read-only kernel-precondition checker and an honest runbook; record `not_observed` for image pulls and keep the tracker `In Progress`.

**Architecture:** One Python CLI reads a kernel command line and emits a JSON report shaped like `scripts/fips-host-config-check.py`; a Python unittest exercises the checker with temporary files and guards the runbook against overclaims. Nothing creates clusters, mutates hosts, or changes build/values.

**Tech Stack:** Python 3 standard library (`argparse`, `json`, `re`, `sys`, `pathlib`, `unittest`, `tempfile`), Markdown, GNU Make.

**Spec:** `docs/superpowers/specs/2026-11-27-fips-kind-readiness-design.md`

## Global Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- No claim that kind, a node image, or this repo provides a FIPS kernel; no system-FIPS claim.
- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go floor `1.26.12`; no forbidden crypto settings.
- FP-22 stays `In Progress` with the unmet host-kernel blocker; acceptance ("kind with fips=1 kernel; all images pull") is not met.

## Review Focus

- **False `pass` for a non-FIPS host** — a reasonable operator would trust a green readiness signal; `test_no_fips_arg_fails` and the token-boundary regex pin this down.
- **Missing evidence upgraded to pass** — `test_missing_cmdline_is_not_observed` pins this down.
- **Runbook claims kind supplies the FIPS kernel** — `test_runbook_guards` rejects the exact overclaim phrases.
- **Guard not actually run** — Task 2 wires the test into `make test-fips-scripts` and verifies it runs.

---

### Task 1: Checker and tests

**Files:**
- Create: `scripts/fips-kind-readiness-check.py`
- Create: `scripts/test-fips-kind-readiness-check.py`

**Interfaces:**
- Consumes: `scripts/fips-host-config-check.py` report shape (schemaVersion, disclaimer, checks, summary).
- Produces: `python3 scripts/fips-kind-readiness-check.py --proc-cmdline <path> --output <path>` — exits 1 iff any check has status `fail`.
- Produces: test runner consumed by Task 2's Make wiring.

- [ ] **Step 1: Write the failing test**

Create `scripts/test-fips-kind-readiness-check.py` with `unittest`, `json`, `subprocess`, `sys`, `tempfile`, and `pathlib`. Define `ROOT = Path(__file__).resolve().parent.parent`, `CHECKER = ROOT / "scripts" / "fips-kind-readiness-check.py"`, `RUNBOOK = ROOT / "docs/operations/fips-kind-cluster.md"`, and `DISCLAIMER` as the verbatim string. Write a helper `run_checker(cmdline, tmp)` that writes `cmdline` (or omits the file when `None`) under `tmp`, runs `python3 CHECKER --proc-cmdline <path> --output <tmp>/report.json`, and returns `(completed_process, report_or_None)`.

Write five test methods:

  - `test_missing_cmdline_is_not_observed`: with `cmdline=None`, assert returncode `0`, `report["checks"][0]["status"] == "not_observed"`, and `report["summary"]["not_observed"] == 1`.
  - `test_no_fips_arg_fails`: with `cmdline="BOOT_IMAGE=/vmlinuz root=/dev/sda1 quiet\n"`, assert returncode `1`, status `fail`, and observed text mentions the missing `fips=1`.
  - `test_fips_arg_passes`: with `cmdline="BOOT_IMAGE=/vmlinuz root=/dev/sda1 quiet fips=1\n"`, assert returncode `0` and status `pass`.
  - `test_fips_arg_token_boundary`: with `cmdline="BOOT_IMAGE=/vmlinuz no_fips=1 fips=10 somelabel=fips=1\n"`, assert returncode `1` and status `fail` (the checker must not match substrings of other tokens).
  - `test_report_shape_and_status_vocabulary`: with a passing cmdline, assert `report["schemaVersion"] == 1`, `report["disclaimer"] == DISCLAIMER`, the single check has keys `id`, `level`, `expected`, `observed`, `status`, its `id == "kind.host.kernel-fips-arg"`, and `set(report["summary"]) == {"pass", "fail", "unknown", "not_observed", "not_applicable"}`.

Run: `python3 scripts/test-fips-kind-readiness-check.py`
Expected: FAIL — checker and runbook do not exist yet.

- [ ] **Step 2: Write the checker**

Create `scripts/fips-kind-readiness-check.py` mirroring `scripts/fips-host-config-check.py`:

- Module docstring: "Read-only observation of the host kernel command line for a FIPS kind smoke cluster. This script never boots a kernel, creates a cluster, or claims FIPS validation."
- `DISCLAIMER` as the verbatim string; `STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")`.
- `argparse` with `--proc-cmdline` default `/proc/cmdline` and required `--output`.
- Read the path with `Path.read_text()` only when `is_file()`; otherwise `None`.
- Kernel evaluation: `pass` when a whitespace-delimited token exactly equals `fips=1`; `fail` when the file exists without that token; `not_observed` when the file is missing. Use `text.split()` and `token == "fips=1"` (not substring matching) so `no_fips=1` and `fips=10` never pass.
- Emit one check: `id = "kind.host.kernel-fips-arg"`, `level = "L1"`, `expected` describing a `fips=1` token on the host kernel command line, and `status`/`observed` from the evaluation. Report shape: `schemaVersion: 1`, `disclaimer`, `checks`, `summary` counting all five statuses.
- Create the output parent directory, write JSON with `indent=2` plus trailing newline, and `return 1 if fail count else 0`.

Run: `python3 scripts/test-fips-kind-readiness-check.py`
Expected: first four check methods PASS; the report-shape method also PASS; all five PASS.

- [ ] **Step 3: Commit**

```bash
git add scripts/fips-kind-readiness-check.py scripts/test-fips-kind-readiness-check.py
git commit -m "feat(fips): add read-only kind kernel readiness checker"
```

---

### Task 2: Runbook, wiring, tracker, and verification

**Files:**
- Create: `docs/operations/fips-kind-cluster.md`
- Modify: `Makefile`
- Modify: `docs/operations/fips-deployment-guide.md`
- Modify: `docs/operations/fips-runtime-validation.md`
- Modify: `scripts/test-fips-kind-readiness-check.py`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

**Interfaces:**
- Consumes: checker and test from Task 1.
- Produces: `make test-fips-scripts` runs the new guard; FP-22 `In Progress` with unmet blocker; no acceptance claim.

- [ ] **Step 1: Add the runbook overclaim test (RED)**

Add `test_runbook_guards` to `scripts/test-fips-kind-readiness-check.py`: assert `RUNBOOK.is_file()`, read its text, assert the verbatim disclaimer is present, assert `fips=1` and `not_observed` are present, and assert none of these phrases appear: `"kind provides a FIPS kernel"`, `"kind node image provides fips=1"`, `"all images pull"`, `"cluster is FIPS validated"`. Run `python3 scripts/test-fips-kind-readiness-check.py`; expect FAIL on the new test.

- [ ] **Step 2: Write the runbook**

Create `docs/operations/fips-kind-cluster.md` with these level-2 sections in order: `## Purpose`, `## Kernel precondition`, `## Readiness check`, `## Image pulls and cluster state`, `## Limitations`. Content requirements:

- Purpose: kind node containers share the host kernel; no kind config or node image can provide `fips=1`; link `fips-host-configuration.md` and `fips-deployment-guide.md` with relative Markdown links.
- Kernel precondition: host must be booted with `fips=1` before any FIPS-profile claim; this document does not boot hosts or change kernel arguments.
- Readiness check: show `python3 scripts/fips-kind-readiness-check.py --proc-cmdline /proc/cmdline --output dist/fips-kind-readiness.json`; explain the single check ID and that `fail` means the host token is absent, `not_observed` means the file could not be read, and `pass` only records the token on the command line — not that a FIPS module is active.
- Image pulls and cluster state: state that "all images pull" remains `not_observed` here because no FIPS cluster was created; link to the existing kind profile in `fips-runtime-validation.md` for the local smoke steps; do not write the literal phrase forbidden by the test.
- Limitations: FP-22 remains in progress; FP-23 full-stack deploy is pending; no CAVP results or system-FIPS claim; include the verbatim disclaimer on its own line at the end.

Run: `python3 scripts/test-fips-kind-readiness-check.py`; expect all six tests PASS.

- [ ] **Step 3: Wire and link**

Add `@python3 scripts/test-fips-kind-readiness-check.py` to `test-fips-scripts` in `Makefile` immediately after `@python3 scripts/test-fips-deployment-guide.py`. In `docs/operations/fips-deployment-guide.md` section 4, add a sentence linking `fips-kind-cluster.md` as the kernel-precondition runbook. In `docs/operations/fips-runtime-validation.md`, add a sentence under `## Scope` (or near the kernel FIPS note) linking `fips-kind-cluster.md`.

- [ ] **Step 4: Update the tracker**

Change only the FP-22 row: status `In Progress`, Blocker `Host kernel fips=1 not present on this host; image-pull observation requires a running cluster`, acceptance cell unchanged, notes append `Read-only readiness checker and runbook added; no FIPS kernel or cluster claim; FP-23 still pending`. Leave FP-18/FP-20/FP-21/FP-23 statuses unchanged.

- [ ] **Step 5: Verify the whole branch**

Run: `bash -c 'python3 scripts/test-fips-kind-readiness-check.py && python3 scripts/test-fips-deployment-guide.py && python3 scripts/test-fips-host-config-check.py && make test-fips-scripts && make test-unit && cargo test --manifest-path cedar-evaluator/Cargo.toml && python3 scripts/test-fips-image-inventory.py && python3 scripts/test-fips-evidence-report.py && git diff --check'`
Expected: all green; no forbidden crypto setting introduced.

- [ ] **Step 6: Commit**

```bash
git add docs/operations/fips-kind-cluster.md Makefile docs/operations/fips-deployment-guide.md docs/operations/fips-runtime-validation.md scripts/test-fips-kind-readiness-check.py engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "docs(fips): add kind kernel readiness runbook and wire guard"
```
