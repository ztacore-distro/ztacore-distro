#!/usr/bin/env python3
"""Tests for the FIPS STIG scan readiness checker."""

import importlib.util
import json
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


if __name__ == "__main__":
    unittest.main()
