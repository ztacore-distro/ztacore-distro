# FIPS STIG Scan Readiness Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a read-only local checker that reports STIG input artifacts and scanner availability while keeping FIPS-mode STIG scan results explicitly unobserved.

**Architecture:** One Python checker inspects four existing STIG config/policy files and probes `checkov`, `trivy`, and `kube-bench` via `PATH`. It emits a JSON report with six checks; scan-result checks are constants that cannot become `pass`. A runbook, Make target/wiring, documentation links, and a tracker note explain the boundary without changing FP-26 status.

**Tech Stack:** Python 3 (`unittest`, `argparse`, `shutil`, `json`), GNU Make, existing repository docs/tracker.

**Spec:** `docs/superpowers/specs/2026-12-01-fips-stig-scan-readiness-design.md`

## Global Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`.
- Verbatim disclaimer: `This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.`
- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go floor `1.26.12`; no `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- Never upgrade `unknown` or `not_observed` to `pass`.
- No FIPS cluster, FIPS-mode STIG scan, FIPS-related finding, mTLS, CAVP, lab, certificate, or complete-system FIPS claim.
- FP-26 remains `Not Started`; tracker receives a note only.
- Source files are not mutated; the checker writes only its `--output` path.

## Review Focus

- Missing STIG input artifact must be `not_observed`, never `pass` — Task 1 `test_artifact_status_missing_empty_present`.
- Present-but-empty STIG input artifact must be `fail` — Task 1 `test_artifact_status_missing_empty_present`.
- Absent scanner binary must be `not_observed`, not `fail` — Task 1 `test_tool_status_uses_path` and Task 2 `test_cli_missing_tools_are_not_observed`.
- Local scanner presence must not turn FIPS-mode scan or findings into `pass` — Task 1 `test_boundary_checks_are_never_pass` and Task 2 `test_cli_writes_report_with_boundaries`.
- A local `pass` must not change FP-26 status — Task 3 `test_wiring_guards`.

---

### Task 1: Artifact/tool status and report shape

**Files:**
- Create: `scripts/fips-stig-scan-readiness-check.py`
- Test: `scripts/test-fips-stig-scan-readiness-check.py`

**Interfaces:**
- Consumes: nothing from earlier tasks.
- Produces: `DISCLAIMER`, `STATUSES`, `INPUT_FILES`, `inspect_inputs(root: Path) -> tuple[str, dict]`, `tool_status(executable: str, path_dir: Path | None = None) -> tuple[str, dict]`, `build_checks(inputs: tuple[str, dict], checkov: tuple[str, dict], trivy: tuple[str, dict], kube_bench: tuple[str, dict]) -> list[dict]`, and `build_report(checks: list[dict]) -> dict`, all importable from `scripts/fips-stig-scan-readiness-check.py`.

- [ ] **Step 1: Write the failing tests**

```python
import importlib.util
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-stig-scan-readiness-check.py"
spec = importlib.util.spec_from_file_location("fips_stig_scan_readiness_check", CHECKER)
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)


class StatusTests(unittest.TestCase):
    def test_artifact_status_missing_empty_present(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.assertEqual(mod.inspect_inputs(root)[0], "not_observed")
            for rel in mod.INPUT_FILES:
                path = root / rel
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text("", encoding="utf-8")
            self.assertEqual(mod.inspect_inputs(root)[0], "fail")
            for rel in mod.INPUT_FILES:
                (root / rel).write_text("rule: present\n", encoding="utf-8")
            status, observed = mod.inspect_inputs(root)
            self.assertEqual(status, "pass")
            self.assertEqual(len(observed["files"]), len(mod.INPUT_FILES))

    def test_tool_status_uses_path(self):
        with tempfile.TemporaryDirectory() as tmp:
            bindir = Path(tmp) / "bin"
            bindir.mkdir()
            stub = bindir / "checkov"
            stub.write_text("#!/bin/sh\nexit 0\n", encoding="utf-8")
            stub.chmod(0o755)
            self.assertEqual(mod.tool_status("checkov", bindir)[0], "pass")
            self.assertEqual(mod.tool_status("trivy", bindir)[0], "not_observed")

    def test_boundary_checks_are_never_pass(self):
        local = ("pass", {"observed": "local"})
        checks = mod.build_checks(local, local, local, local)
        by_id = {c["id"]: c["status"] for c in checks}
        self.assertEqual(by_id["stig.input.artifacts"], "pass")
        self.assertEqual(by_id["stig.tool.checkov"], "pass")
        self.assertEqual(by_id["stig.tool.trivy"], "pass")
        self.assertEqual(by_id["stig.tool.kube-bench"], "pass")
        self.assertEqual(by_id["stig.scan.fips-mode"], "not_observed")
        self.assertEqual(by_id["stig.findings.fips-related"], "not_observed")

    def test_report_vocabulary_and_disclaimer(self):
        report = mod.build_report(mod.build_checks(("not_observed", {}), ("not_observed", {}), ("not_observed", {}), ("not_observed", {})))
        self.assertEqual(report["disclaimer"], mod.DISCLAIMER)
        self.assertEqual(set(report["summary"]), set(mod.STATUSES))
        for check in report["checks"]:
            self.assertIn(check["status"], mod.STATUSES)
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `python3 scripts/test-fips-stig-scan-readiness-check.py`
Expected: FAIL with `module ... has no attribute 'inspect_inputs'` (and related missing attributes).

- [ ] **Step 3: Implement the checker core**

In `scripts/fips-stig-scan-readiness-check.py`, define `DISCLAIMER` and `STATUSES` verbatim, `INPUT_FILES` as the four design-doc paths, and the four functions from the Interfaces block. `inspect_inputs` returns `not_observed` when any file is missing, `fail` when any present file has zero bytes, otherwise `pass`; its `observed` dict contains a `files` list with `path`, `exists`, and `size` for every input. `tool_status` uses `shutil.which(executable, path=str(path_dir) if path_dir else None)` and returns `not_observed` when absent. `build_checks` returns six checks in this order: `stig.input.artifacts`, `stig.tool.checkov`, `stig.tool.trivy`, `stig.tool.kube-bench`, `stig.scan.fips-mode`, `stig.findings.fips-related`; the last two are constants with `status` `not_observed` and a reason naming the missing FIPS-mode observation. `build_report` returns `schemaVersion`, `disclaimer`, `checks`, and a `summary` count for every status in `STATUSES`.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `python3 scripts/test-fips-stig-scan-readiness-check.py`
Expected: PASS with `Ran 4 tests` and `OK`.

- [ ] **Step 5: Commit**

```bash
git add scripts/fips-stig-scan-readiness-check.py scripts/test-fips-stig-scan-readiness-check.py
git commit -m "feat(fips): inspect STIG readiness inputs"
```

---

### Task 2: CLI report writer

**Files:**
- Modify: `scripts/fips-stig-scan-readiness-check.py`
- Modify: `scripts/test-fips-stig-scan-readiness-check.py`

**Interfaces:**
- Consumes: all Task 1 functions.
- Produces: `main(argv=None) -> int` and CLI flags `--root`, `--output`, `--path-dir`.

- [ ] **Step 1: Write the failing CLI tests**

Append to `scripts/test-fips-stig-scan-readiness-check.py`:

```python
import json

class CliTests(unittest.TestCase):
    def _seed(self, tmp, empty=None):
        root = Path(tmp)
        for rel in mod.INPUT_FILES:
            path = root / rel
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text("" if rel == empty else "rule: present\n", encoding="utf-8")
        bindir = root / "bin"
        bindir.mkdir()
        for name in ("checkov", "trivy", "kube-bench"):
            stub = bindir / name
            stub.write_text("#!/bin/sh\nexit 0\n", encoding="utf-8")
            stub.chmod(0o755)
        return root, bindir

    def test_cli_writes_report_with_boundaries(self):
        with tempfile.TemporaryDirectory() as tmp:
            root, bindir = self._seed(tmp)
            out = root / "report.json"
            rc = mod.main(["--root", str(root), "--path-dir", str(bindir), "--output", str(out)])
            report = json.loads(out.read_text(encoding="utf-8"))
        self.assertEqual(rc, 0)
        by_id = {c["id"]: c["status"] for c in report["checks"]}
        self.assertEqual(by_id["stig.input.artifacts"], "pass")
        self.assertEqual(by_id["stig.tool.kube-bench"], "pass")
        self.assertEqual(by_id["stig.scan.fips-mode"], "not_observed")
        self.assertEqual(by_id["stig.findings.fips-related"], "not_observed")

    def test_cli_exit_one_on_empty_artifact(self):
        with tempfile.TemporaryDirectory() as tmp:
            root, bindir = self._seed(tmp, empty=mod.INPUT_FILES[0])
            out = root / "report.json"
            rc = mod.main(["--root", str(root), "--path-dir", str(bindir), "--output", str(out)])
        self.assertEqual(rc, 1)

    def test_cli_missing_tools_are_not_observed(self):
        with tempfile.TemporaryDirectory() as tmp:
            root, bindir = self._seed(tmp)
            for name in ("checkov", "trivy", "kube-bench"):
                (bindir / name).unlink()
            out = root / "report.json"
            rc = mod.main(["--root", str(root), "--path-dir", str(bindir), "--output", str(out)])
            report = json.loads(out.read_text(encoding="utf-8"))
        self.assertEqual(rc, 0)
        by_id = {c["id"]: c["status"] for c in report["checks"]}
        for check_id in ("stig.tool.checkov", "stig.tool.trivy", "stig.tool.kube-bench"):
            self.assertEqual(by_id[check_id], "not_observed")
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `python3 scripts/test-fips-stig-scan-readiness-check.py`
Expected: FAIL with `module ... has no attribute 'main'`.

- [ ] **Step 3: Implement `main(argv=None) -> int`**

Use `argparse` with `--root` (default: parent of `scripts/`), `--output` (required), and `--path-dir` (optional directory used only for `tool_status`). Call `inspect_inputs`, then `tool_status` for `checkov`, `trivy`, and `kube-bench`; pass the four tuples into `build_checks`; create the output parent directory and write `json.dumps(report, indent=2) + "\n"`. Return 1 only when `report["summary"]["fail"]` is nonzero, otherwise 0. Add the `if __name__ == "__main__": sys.exit(main())` entrypoint.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `python3 scripts/test-fips-stig-scan-readiness-check.py`
Expected: PASS with `Ran 7 tests` and `OK`.

- [ ] **Step 5: Commit**

```bash
git add scripts/fips-stig-scan-readiness-check.py scripts/test-fips-stig-scan-readiness-check.py
git commit -m "feat(fips): write STIG readiness report"
```

---

### Task 3: Runbook, Make wiring, tracker note, and verification

**Files:**
- Create: `docs/development/fips-stig-scan-readiness.md`
- Modify: `docs/operations/fips-deployment-guide.md`
- Modify: `docs/development/fips-evidence-package.md`
- Modify: `Makefile`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`
- Test: `scripts/test-fips-stig-scan-readiness-check.py`

**Interfaces:**
- Consumes: checker CLI from Tasks 1–2.
- Produces: `make fips-stig-scan-readiness` writes `dist/fips-stig-scan-readiness.json`; `make test-fips-scripts` runs the checker tests; FP-26 remains `Not Started`.

- [ ] **Step 1: Write the failing wiring tests**

Append to `scripts/test-fips-stig-scan-readiness-check.py`:

```python
class WiringTests(unittest.TestCase):
    def test_runbook_guards(self):
        runbook = ROOT / "docs" / "development" / "fips-stig-scan-readiness.md"
        self.assertTrue(runbook.is_file(), "missing STIG scan readiness runbook")
        text = runbook.read_text(encoding="utf-8")
        for phrase in (mod.DISCLAIMER, "not_observed", "FP-26", "checkov", "trivy", "kube-bench"):
            self.assertIn(phrase, text)
        for phrase in ("FIPS 140-3 certified system", "STIG scan passed", "all FIPS findings resolved"):
            self.assertNotIn(phrase, text)

    def test_wiring_guards(self):
        makefile = (ROOT / "Makefile").read_text(encoding="utf-8")
        self.assertIn("fips-stig-scan-readiness:", makefile)
        self.assertIn("python3 scripts/test-fips-stig-scan-readiness-check.py", makefile)
        row = next(line for line in (ROOT / "engineering" / "P0_SPRINT_TRACKER.xlsx.md").read_text(encoding="utf-8").splitlines() if line.startswith("| FP-26 "))
        self.assertIn("Not Started", row)
        self.assertIn("not_observed", row)
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `python3 scripts/test-fips-stig-scan-readiness-check.py`
Expected: FAIL with `missing STIG scan readiness runbook`.

- [ ] **Step 3: Add the runbook, Make wiring, links, and tracker note**

Create `docs/development/fips-stig-scan-readiness.md` with: purpose (FP-26 readiness inputs only), `make fips-stig-scan-readiness` command, a table of the six check IDs and meanings, the five-value status table, limitations stating FP-26 remains Not Started and no FIPS-mode scan/finding claim is made, and the verbatim disclaimer. Add `fips-stig-scan-readiness` to the Makefile next to `fips-policy-eval-check`, wire `python3 scripts/test-fips-stig-scan-readiness-check.py` into `test-fips-scripts`, add a link from the pending-work section of `docs/operations/fips-deployment-guide.md`, add a link from the limitations of `docs/development/fips-evidence-package.md`, and append a note only to the FP-26 tracker row keeping `Not Started`.

- [ ] **Step 4: Run focused verification**

Run: `python3 scripts/test-fips-stig-scan-readiness-check.py`
Expected: PASS with `Ran 9 tests` and `OK`.

- [ ] **Step 5: Run full verification**

Run:

```bash
python3 scripts/test-fips-stig-scan-readiness-check.py
make fips-stig-scan-readiness
make test-fips-scripts
make test-unit
python3 scripts/fips-doc-claim-check.py --output /tmp/opencode/fp26-doc-claim.json
git diff --check
```

Expected: every command exits 0; `dist/fips-stig-scan-readiness.json` has `stig.scan.fips-mode` and `stig.findings.fips-related` as `not_observed`; doc-claim audit has no overclaim or disclaimer failures.

- [ ] **Step 6: Commit**

```bash
git add docs/development/fips-stig-scan-readiness.md docs/operations/fips-deployment-guide.md docs/development/fips-evidence-package.md Makefile engineering/P0_SPRINT_TRACKER.xlsx.md scripts/test-fips-stig-scan-readiness-check.py
git commit -m "docs(fips): add STIG scan readiness runbook and wiring"
```
