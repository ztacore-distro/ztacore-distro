# FIPS Policy-Eval Readiness Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a read-only, evidence-shaped report for locally observable Cedar and Rego policy tests while keeping Gatekeeper/FIPS-cluster claims explicitly unobserved.

**Architecture:** A single Python checker runs the two existing local suites, parses their summaries into the five-value status vocabulary, and emits a JSON report with constant boundary checks. Tests pin parsing, status mapping, runner behavior, and the report shape; a runbook and Make target expose the result without changing FP-25 status.

**Tech Stack:** Python 3 stdlib, `unittest`, `opa test`, `cargo test`, Make.

**Spec:** `docs/superpowers/specs/2026-12-01-fips-policy-eval-readiness-design.md`

## Global Constraints

- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go >= 1.26.12. No `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`.
- Never upgrade `unknown` or `not_observed` to `pass`.
- Verbatim disclaimer in code and runbook: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- No Gatekeeper admission, FIPS cluster, mTLS, CAVP, lab, certificate, or full-system FIPS claim.
- No upstream component marked FIPS-compliant without vetted vendor attestation.
- Source files are not mutated; the checker writes only its `--output` path.
- FP-25 remains `Not Started`; only its tracker note changes.

## Review Focus

- OPA prints `PASS: 0/0`: must be `not_observed`, never `pass` — `test_suite_status_mapping` (Task 1).
- Cargo prints several `test result:` lines including 0-test doc-tests: must sum passed/failed and still pass — `test_parse_cargo_summary_sums_binaries` (Task 1).
- Missing `opa`/`cargo` binary: must be `not_observed`, not `fail` — `test_missing_tool_is_not_observed` (Task 2).
- Local suites pass but no cluster exists: Gatekeeper and FIPS-cluster checks must stay `not_observed` — `test_boundary_checks_are_never_pass` (Task 1) and `test_cli_keeps_boundaries_when_local_suites_pass` (Task 2).
- Tool exits 0 but output is unparseable: must be `unknown`, never `pass` — `test_suite_status_mapping` (Task 1).
- Runbook drift or overclaim: must carry the verbatim disclaimer and avoid forbidden phrases — `test_runbook_guards` (Task 3).

---

### Task 1: Parsers, status mapping, and report shape

**Files:**
- Create: `scripts/fips-policy-eval-check.py`
- Test: `scripts/test-fips-policy-eval-check.py`

**Interfaces:**
- Consumes: nothing from earlier tasks.
- Produces: `parse_opa_summary(text) -> tuple[int,int,str] | None`, `parse_cargo_summary(text) -> tuple[int,int,str] | None`, `suite_status(exit_code, parsed, suite) -> tuple[str,dict]`, `build_checks(cedar, rego) -> list[dict]`, `build_report(checks) -> dict`, all importable from `scripts/fips-policy-eval-check.py`.

- [ ] **Step 1: Write the failing tests for parsers and status mapping**

```python
import importlib.util
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-policy-eval-check.py"
spec = importlib.util.spec_from_file_location("fips_policy_eval_check", CHECKER)
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)


class ParserTests(unittest.TestCase):
    def test_parse_opa_summary_pass_and_fail(self):
        self.assertEqual(mod.parse_opa_summary("data.test.x: PASS (1ms)\nPASS: 1/1\n"), (1, 0, "PASS: 1/1"))
        self.assertEqual(mod.parse_opa_summary("FAIL: 0/1\n"), (0, 1, "FAIL: 0/1"))
        self.assertIsNone(mod.parse_opa_summary("no summary here"))

    def test_parse_cargo_summary_sums_binaries(self):
        text = (
            "test result: ok. 3 passed; 0 failed; 0 ignored\n"
            "test result: ok. 0 passed; 0 failed; 0 ignored\n"
        )
        self.assertEqual(mod.parse_cargo_summary(text), (3, 0, "test result: ok. 3 passed; 0 failed; 0 ignored | test result: ok. 0 passed; 0 failed; 0 ignored"))
        self.assertIsNone(mod.parse_cargo_summary("no results"))

    def test_suite_status_mapping(self):
        self.assertEqual(mod.suite_status(0, (3, 0, "ok"), "cedar")[0], "pass")
        self.assertEqual(mod.suite_status(0, (0, 0, "PASS: 0/0"), "rego")[0], "not_observed")
        self.assertEqual(mod.suite_status(0, None, "rego")[0], "unknown")
        self.assertEqual(mod.suite_status(1, (0, 1, "FAIL: 0/1"), "rego")[0], "fail")
        self.assertEqual(mod.suite_status(None, None, "cedar")[0], "not_observed")

    def test_boundary_checks_are_never_pass(self):
        cedar = ("pass", {"suite": "cedar"})
        rego = ("pass", {"suite": "rego"})
        checks = mod.build_checks(cedar, rego)
        by_id = {c["id"]: c for c in checks}
        self.assertEqual(by_id["policy.eval.gatekeeper-admission"]["status"], "not_observed")
        self.assertEqual(by_id["policy.eval.fips-cluster"]["status"], "not_observed")
        self.assertEqual(by_id["policy.eval.cedar-crypto-capability"]["status"], "unknown")
        self.assertEqual(checks[0]["status"], "pass")
        self.assertEqual(checks[1]["status"], "pass")

    def test_report_vocabulary_and_disclaimer(self):
        checks = mod.build_checks(("pass", {}), ("unknown", {}))
        report = mod.build_report(checks)
        self.assertEqual(report["disclaimer"], mod.DISCLAIMER)
        self.assertEqual(set(report["summary"]), set(mod.STATUSES))
        for check in report["checks"]:
            self.assertIn(check["status"], mod.STATUSES)
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `python3 scripts/test-fips-policy-eval-check.py`
Expected: FAIL because the module and functions do not exist.

- [ ] **Step 3: Implement the parsers, status mapping, and report shape**

In `scripts/fips-policy-eval-check.py`, define:
- `DISCLAIMER` and `STATUSES` exactly as in Global Constraints.
- `parse_opa_summary(text: str) -> tuple[int, int, str] | None`: find the last `(PASS|FAIL): (\d+)/(\d+)` line; return `(passed, total - passed, matched_line)`; return `None` when absent.
- `parse_cargo_summary(text: str) -> tuple[int, int, str] | None`: find all `test result: (ok|FAILED)\. (\d+) passed; (\d+) failed` lines; return summed `(passed, failed, " | ".join(matched_lines))`; return `None` when absent.
- `suite_status(exit_code: int | None, parsed: tuple[int,int,str] | None, suite: str) -> tuple[str, dict]`: apply the Review Focus mapping; observed dict keys are `suite`, `exitCode`, `passed`, `failed`, `summary`.
- `build_checks(cedar: tuple[str,dict], rego: tuple[str,dict]) -> list[dict]`: five checks in order `policy.eval.cedar-local`, `policy.eval.rego-local`, `policy.eval.gatekeeper-admission` (`not_observed`), `policy.eval.fips-cluster` (`not_observed`), `policy.eval.cedar-crypto-capability` (`unknown`); each with `id`, `level`, `expected`, `observed`, `status`, and `reason` for the three constant checks.
- `build_report(checks: list[dict]) -> dict`: `schemaVersion` 1, `disclaimer`, `checks`, and `summary` counting every status in `STATUSES`.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `python3 scripts/test-fips-policy-eval-check.py`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add scripts/fips-policy-eval-check.py scripts/test-fips-policy-eval-check.py
git commit -m "feat(fips): parse local policy test evidence"
```

---

### Task 2: Local runner and CLI

**Files:**
- Modify: `scripts/fips-policy-eval-check.py`
- Modify: `scripts/test-fips-policy-eval-check.py`

**Interfaces:**
- Consumes: functions from Task 1.
- Produces: `run_suite(root, executable, args, parser, path_dir=None) -> tuple[str,dict]`, `main(argv=None) -> int`, and CLI flags `--root`, `--output`, `--skip-cedar`, `--skip-rego`.

- [ ] **Step 1: Write the failing runner and CLI tests**

```python
    def test_run_suite_uses_stub_executable(self):
        with tempfile.TemporaryDirectory() as tmp:
            bindir = Path(tmp) / "bin"
            bindir.mkdir()
            stub = bindir / "opa"
            stub.write_text('#!/bin/sh\necho "PASS: 1/1"\n', encoding="utf-8")
            stub.chmod(0o755)
            status, observed = mod.run_suite(Path(tmp), "opa", ["test"], mod.parse_opa_summary, bindir)
        self.assertEqual(status, "pass")
        self.assertEqual(observed["passed"], 1)
        self.assertEqual(observed["failed"], 0)

    def test_missing_tool_is_not_observed(self):
        with tempfile.TemporaryDirectory() as tmp:
            bindir = Path(tmp) / "empty-bin"
            bindir.mkdir()
            status, _ = mod.run_suite(Path(tmp), "opa", ["test"], mod.parse_opa_summary, bindir)
        self.assertEqual(status, "not_observed")

    def test_cli_keeps_boundaries_when_local_suites_pass(self):
        original = mod.run_suite
        mod.run_suite = lambda root, executable, args, parser, path_dir=None: ("pass", {"suite": executable})
        try:
            with tempfile.TemporaryDirectory() as tmp:
                out = Path(tmp) / "report.json"
                rc = mod.main(["--root", tmp, "--output", str(out)])
                report = json.loads(out.read_text(encoding="utf-8"))
        finally:
            mod.run_suite = original
        self.assertEqual(rc, 0)
        by_id = {c["id"]: c["status"] for c in report["checks"]}
        self.assertEqual(by_id["policy.eval.cedar-local"], "pass")
        self.assertEqual(by_id["policy.eval.rego-local"], "pass")
        self.assertEqual(by_id["policy.eval.gatekeeper-admission"], "not_observed")
        self.assertEqual(by_id["policy.eval.fips-cluster"], "not_observed")
        self.assertEqual(by_id["policy.eval.cedar-crypto-capability"], "unknown")

    def test_cli_exits_one_on_failed_suite(self):
        original = mod.run_suite
        mod.run_suite = lambda root, executable, args, parser, path_dir=None: ("fail", {"suite": executable})
        try:
            with tempfile.TemporaryDirectory() as tmp:
                out = Path(tmp) / "report.json"
                rc = mod.main(["--root", tmp, "--output", str(out)])
        finally:
            mod.run_suite = original
        self.assertEqual(rc, 1)
```

Add `import json` and `import tempfile` to the test file header.

- [ ] **Step 2: Run the tests to verify they fail**

Run: `python3 scripts/test-fips-policy-eval-check.py`
Expected: FAIL on the four new tests.

- [ ] **Step 3: Implement the runner and CLI**

In `scripts/fips-policy-eval-check.py`, add:
- `run_suite(root: Path, executable: str, args: list[str], parser, path_dir: Path | None = None) -> tuple[str,dict]`: resolve the executable with `shutil.which(executable, path=str(path_dir) if path_dir else None)`; return `("not_observed", {"suite": executable, "reason": "tool unavailable"})` when missing; otherwise run `subprocess.run([executable, *args], cwd=root, capture_output=True, text=True, check=False)`, combine stdout and stderr, parse with `parser`, and call `suite_status` with the exit code. On `OSError`, return `not_observed`.
- `main(argv=None) -> int`: parse `--root` (default `Path(__file__).resolve().parent.parent`), required `--output`, `--skip-cedar`, `--skip-rego`; build cedar/rego results via `run_suite` with `["cargo","test","--manifest-path","cedar-evaluator/Cargo.toml"]` and `["opa","test","policies/rego/","-v"]`, or `("not_observed", {"suite": ..., "reason": "skipped"})` when skipped; write `build_report(build_checks(cedar, rego))` as JSON to `--output` (creating parents); return `1` only when any check is `fail`.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `python3 scripts/test-fips-policy-eval-check.py`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add scripts/fips-policy-eval-check.py scripts/test-fips-policy-eval-check.py
git commit -m "feat(fips): run local policy eval checks"
```

---

### Task 3: Runbook, Make wiring, tracker, and verification

**Files:**
- Create: `docs/development/fips-policy-eval-readiness.md`
- Modify: `docs/operations/fips-deployment-guide.md`
- Modify: `Makefile`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`
- Test: `scripts/test-fips-policy-eval-check.py`

**Interfaces:**
- Consumes: checker and tests from Tasks 1–2.
- Produces: `make fips-policy-eval-check` writes `dist/fips-policy-eval.json`; `make test-fips-scripts` runs the checker tests; FP-25 remains `Not Started`.

- [ ] **Step 1: Write the failing runbook guard test**

```python
    def test_runbook_guards(self):
        runbook = ROOT / "docs" / "development" / "fips-policy-eval-readiness.md"
        self.assertTrue(runbook.is_file(), "missing policy eval readiness runbook")
        text = runbook.read_text(encoding="utf-8")
        for phrase in (mod.DISCLAIMER, "not_observed", "Gatekeeper", "Rego", "Cedar"):
            self.assertIn(phrase, text)
        for phrase in ("FIPS 140-3 certified system", "STIG scan passed"):
            self.assertNotIn(phrase, text)
```

Run: `python3 scripts/test-fips-policy-eval-check.py`
Expected: FAIL on "missing policy eval readiness runbook".

- [ ] **Step 2: Write the runbook and wire the Make targets**

Create `docs/development/fips-policy-eval-readiness.md` with: purpose (FP-25 local evidence only), validate command `make fips-policy-eval-check`, a table of the five check IDs and their meaning, the five-value status table, limitations stating that Gatekeeper admission, FIPS-cluster eval, mTLS, CAVP, lab, and full-system claims are not made, and the verbatim disclaimer.

Add to the FIPS deployment guide limitations a link to the new runbook. Add to `Makefile`:

```make
.PHONY: fips-policy-eval-check
fips-policy-eval-check: ## Observe local Cedar/Rego policy tests without cluster claims
	@python3 scripts/fips-policy-eval-check.py --output dist/fips-policy-eval.json
```

and add `@python3 scripts/test-fips-policy-eval-check.py` to `test-fips-scripts` beside the other FIPS script tests.

- [ ] **Step 3: Update the tracker note only**

Change only the FP-25 row's final note field to: `Local Cedar/Rego test evidence checker added; Gatekeeper admission and FIPS-cluster evaluation remain not_observed; local tests pass but full acceptance unmet`. Keep status `Not Started` and dependencies unchanged.

- [ ] **Step 4: Verify the whole branch**

Run:

```bash
python3 scripts/test-fips-policy-eval-check.py
make fips-policy-eval-check
make test-fips-scripts
make test-unit
cargo test --manifest-path cedar-evaluator/Cargo.toml
opa test policies/rego/ -v
python3 scripts/fips-doc-claim-check.py --output /tmp/opencode/fp25-doc-claim.json
git diff --check
```

Expected: all commands exit 0; `dist/fips-policy-eval.json` has `policy.eval.cedar-local: pass`, `policy.eval.rego-local: pass`, and the three boundary checks `not_observed`/`not_observed`/`unknown`; the doc-claim audit stays green.

- [ ] **Step 5: Commit**

```bash
git add docs/development/fips-policy-eval-readiness.md docs/operations/fips-deployment-guide.md Makefile engineering/P0_SPRINT_TRACKER.xlsx.md scripts/test-fips-policy-eval-check.py
git commit -m "docs(fips): add policy eval readiness runbook and wiring"
```
