#!/usr/bin/env python3
"""Tests for the FIPS STIG scan readiness checker."""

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


if __name__ == "__main__":
    unittest.main()
