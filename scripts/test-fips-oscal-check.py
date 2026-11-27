#!/usr/bin/env python3
"""Tests for the read-only OSCAL evidence validator."""

import copy
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-oscal-check.py"
RUNBOOK = ROOT / "docs" / "development" / "fips-oscal-evidence.md"
DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")


def valid_doc():
    return {
        "component-definition": {
            "uuid": "test-uuid",
            "metadata": {
                "title": "ZTA Core FIPS Evidence",
                "oscal-version": "1.1.3",
                "props": [{"name": "fips-evidence-disclaimer", "value": DISCLAIMER}],
            },
            "components": [
                {
                    "uuid": "component-uuid",
                    "title": "tls-endpoint",
                    "type": "software",
                    "props": [
                        {"name": "fips-status", "value": "not_observed"},
                        {"name": "check:tls.probe:status", "value": "not_observed"},
                    ],
                }
            ],
        }
    }


def run_check(tmp, doc=None, raw=None):
    input_path = Path(tmp) / "oscal.json"
    if raw is not None:
        input_path.write_text(raw, encoding="utf-8")
    elif doc is not None:
        input_path.write_text(json.dumps(doc), encoding="utf-8")
    report_path = Path(tmp) / "report.json"
    proc = subprocess.run(
        [sys.executable, str(CHECKER), "--input", str(input_path), "--output", str(report_path)],
        capture_output=True,
        text=True,
    )
    report = json.loads(report_path.read_text(encoding="utf-8")) if report_path.is_file() else None
    return proc, report


def status_of(report, check_id):
    return next(check["status"] for check in report["checks"] if check["id"] == check_id)


class FipsOscalCheckTests(unittest.TestCase):
    def test_valid_doc_passes(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, doc=valid_doc())
        self.assertEqual(proc.returncode, 0, proc.stderr)
        for check in report["checks"]:
            self.assertEqual(check["status"], "pass", check["id"])

    def test_missing_input_is_not_observed(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(status_of(report, "oscal.shape.document"), "not_observed")

    def test_malformed_input_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, raw="{")
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "oscal.shape.document"), "fail")

    def test_wrong_oscal_version_fails(self):
        doc = valid_doc()
        doc["component-definition"]["metadata"]["oscal-version"] = "1.1.2"
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, doc=doc)
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "oscal.version.declared"), "fail")

    def test_missing_disclaimer_fails(self):
        doc = valid_doc()
        doc["component-definition"]["metadata"]["props"] = []
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, doc=doc)
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "oscal.disclaimer.present"), "fail")

    def test_unknown_status_fails(self):
        doc = valid_doc()
        doc["component-definition"]["components"][0]["props"][0]["value"] = "definitely-pass"
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, doc=doc)
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "oscal.status.vocabulary"), "fail")

    def test_overclaim_fails(self):
        doc = copy.deepcopy(valid_doc())
        doc["component-definition"]["metadata"]["props"].append(
            {"name": "summary:claim", "value": "FIPS 140-3 certified system"}
        )
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, doc=doc)
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "oscal.claims.overclaim"), "fail")

    def test_runbook_guards(self):
        self.assertTrue(RUNBOOK.is_file(), "missing OSCAL evidence runbook")
        text = RUNBOOK.read_text(encoding="utf-8")
        for phrase in (DISCLAIMER, "1.1.3", "not_observed", "schema"):
            self.assertIn(phrase, text)
        for phrase in (
            "FIPS 140-3 certified system",
            "CAVP tests pass",
            "all pods Ready",
            "schema validated",
        ):
            self.assertNotIn(phrase, text)

    def test_report_shape(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, doc=valid_doc())
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(report["schemaVersion"], 1)
        self.assertEqual(report["disclaimer"], DISCLAIMER)
        self.assertEqual(set(report["summary"]), set(STATUSES))
        for check in report["checks"]:
            self.assertEqual(set(check), {"id", "level", "expected", "observed", "status"})


if __name__ == "__main__":
    unittest.main()
