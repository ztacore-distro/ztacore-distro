#!/usr/bin/env python3
"""Tests for the inputs-only CAVP readiness checker."""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-cavp-readiness-check.py"
DOC = ROOT / "docs" / "development" / "fips-cavp-readiness.md"
DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")


def run_checker(tmp, manifest=None, acvp=None):
    manifest_path = Path(tmp) / "manifest.json"
    if manifest is not None:
        manifest_path.write_text(manifest, encoding="utf-8")
    command = [sys.executable, str(CHECKER), "--manifest", str(manifest_path)]
    if acvp:
        harness = Path(tmp) / "acvp"
        harness.write_text("#!/bin/sh\nexit 0\n", encoding="utf-8")
        harness.chmod(0o755)
        command.extend(["--acvp", str(harness)])
    report_path = Path(tmp) / "report.json"
    command.extend(["--output", str(report_path)])
    proc = subprocess.run(command, capture_output=True, text=True)
    report = json.loads(report_path.read_text(encoding="utf-8")) if report_path.is_file() else None
    return proc, report


def status_of(report, check_id):
    return next(check["status"] for check in report["checks"] if check["id"] == check_id)


class FipsCavpReadinessTests(unittest.TestCase):
    def test_missing_manifest_is_not_observed(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker(tmp)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(status_of(report, "cavp.inputs.vector-manifest"), "not_observed")
        self.assertEqual(status_of(report, "cavp.inputs.acvp-harness"), "not_observed")
        self.assertEqual(report["summary"]["not_observed"], 3)

    def test_malformed_manifest_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker(tmp, manifest="{")
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "cavp.inputs.vector-manifest"), "fail")

    def test_non_object_manifest_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker(tmp, manifest="[]")
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "cavp.inputs.vector-manifest"), "fail")

    def test_unvetted_manifest_is_unknown(self):
        manifest = json.dumps({"vetted": False, "vectors": [{"algorithm": "AES"}]})
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker(tmp, manifest=manifest)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(status_of(report, "cavp.inputs.vector-manifest"), "unknown")

    def test_vetted_manifest_passes_inputs_only(self):
        manifest = json.dumps({"vetted": True, "vectors": [{"algorithm": "AES"}]})
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker(tmp, manifest=manifest)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(status_of(report, "cavp.inputs.vector-manifest"), "pass")
        self.assertEqual(status_of(report, "cavp.inputs.acvp-harness"), "not_observed")

    def test_executable_harness_passes(self):
        manifest = json.dumps({"vetted": True, "vectors": [{"algorithm": "AES"}]})
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker(tmp, manifest=manifest, acvp=True)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(status_of(report, "cavp.inputs.acvp-harness"), "pass")

    def test_doc_guards(self):
        self.assertTrue(DOC.is_file(), "missing CAVP readiness runbook")
        text = DOC.read_text(encoding="utf-8")
        self.assertIn(DISCLAIMER, text)
        self.assertIn("no CAVP results", text)
        self.assertIn("billing", text)
        for phrase in (
            "CAVP tests pass",
            "CAVP vectors pass",
            "FIPS 140-3 certified system",
        ):
            self.assertNotIn(phrase, text)

    def test_report_shape_and_no_result_claim(self):
        manifest = json.dumps({"vetted": True, "vectors": [{"algorithm": "AES"}]})
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker(tmp, manifest=manifest)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(report["schemaVersion"], 1)
        self.assertEqual(report["disclaimer"], DISCLAIMER)
        self.assertEqual(set(report["summary"]), set(STATUSES))
        for check in report["checks"]:
            self.assertEqual(set(check), {"id", "level", "expected", "observed", "status"})
            self.assertTrue(check["id"].startswith("cavp."))
            if check["id"] != "cavp.results":
                self.assertTrue(check["id"].startswith("cavp.inputs."))
        text = json.dumps(report)
        self.assertNotIn("CAVP tests pass", text)
        self.assertNotIn("CAVP vectors pass", text)


if __name__ == "__main__":
    unittest.main()
