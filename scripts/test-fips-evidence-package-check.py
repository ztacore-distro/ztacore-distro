#!/usr/bin/env python3
"""Tests for the read-only FIPS evidence package inventory checker."""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-evidence-package-check.py"
RUNBOOK = ROOT / "docs" / "development" / "fips-evidence-package.md"
DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")
ABSENT = (
    "package.cavp-results",
    "package.stig-fips-scan",
    "package.customer-pdf",
)


def run_check(tmp, artifacts=None):
    dist = Path(tmp) / "dist"
    dist.mkdir(exist_ok=True)
    for name, text in (artifacts or {}).items():
        path = dist / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")
    report_path = Path(tmp) / "report.json"
    proc = subprocess.run(
        [
            sys.executable,
            str(CHECKER),
            "--dist",
            str(dist),
            "--output",
            str(report_path),
        ],
        capture_output=True,
        text=True,
    )
    report = json.loads(report_path.read_text(encoding="utf-8")) if report_path.is_file() else None
    return proc, report


def status_of(report, check_id):
    return next(check["status"] for check in report["checks"] if check["id"] == check_id)


class FipsEvidencePackageTests(unittest.TestCase):
    def test_empty_dist_reports_not_observed(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        for check in report["checks"]:
            self.assertEqual(check["status"], "not_observed", check["id"])

    def test_valid_artifact_passes(self):
        artifacts = {"fips-evidence.json": json.dumps({"ok": True})}
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, artifacts)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(status_of(report, "package.artifact.fips-evidence.json"), "pass")

    def test_malformed_artifact_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, {"fips-evidence.json": "{"})
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "package.artifact.fips-evidence.json"), "fail")

    def test_empty_artifact_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, {"fips-evidence.json": "  \n"})
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "package.artifact.fips-evidence.json"), "fail")

    def test_absent_results_never_pass(self):
        cases = ({}, {"fips-evidence.json": json.dumps({"ok": True})})
        for artifacts in cases:
            with tempfile.TemporaryDirectory() as tmp:
                proc, report = run_check(tmp, artifacts)
            self.assertEqual(proc.returncode, 0, proc.stderr)
            for check_id in ABSENT:
                self.assertEqual(status_of(report, check_id), "not_observed")
            for check in report["checks"]:
                if "result" in check["id"].lower():
                    self.assertIn(check["id"], ABSENT)

    def test_runbook_guards(self):
        self.assertTrue(RUNBOOK.is_file(), "missing FIPS evidence package runbook")
        text = RUNBOOK.read_text(encoding="utf-8")
        self.assertIn(DISCLAIMER, text)
        self.assertIn("no CAVP results are claimed or produced here", text)
        self.assertIn("billing", text)
        self.assertIn("not_observed", text)
        for phrase in (
            "complete package",
            "CAVP results included",
            "STIG scan passed",
            "customer package is ready",
            "FIPS 140-3 certified system",
        ):
            self.assertNotIn(phrase, text)

    def test_report_shape(self):
        artifacts = {"fips-evidence.json": json.dumps({"ok": True})}
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, artifacts)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(report["schemaVersion"], 1)
        self.assertEqual(report["disclaimer"], DISCLAIMER)
        self.assertEqual(set(report["summary"]), set(STATUSES))
        for check in report["checks"]:
            self.assertEqual(set(check), {"id", "level", "expected", "observed", "status"})


if __name__ == "__main__":
    unittest.main()
