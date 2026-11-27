#!/usr/bin/env python3
"""Tests for the read-only FIPS deploy plan checker."""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-deploy-plan-check.py"
RUNBOOK = ROOT / "docs" / "operations" / "fips-deploy-plan.md"
DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")


def run_check(tmp, manifest=None, values="profile: fips\n"):
    manifest_path = Path(tmp) / "manifest.yaml"
    values_path = Path(tmp) / "values.yaml"
    if manifest is not None:
        manifest_path.write_text(manifest, encoding="utf-8")
    if values is not None:
        values_path.write_text(values, encoding="utf-8")
    report_path = Path(tmp) / "report.json"
    proc = subprocess.run(
        [
            sys.executable,
            str(CHECKER),
            "--manifest",
            str(manifest_path),
            "--values",
            str(values_path),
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


class FipsDeployPlanTests(unittest.TestCase):
    def test_missing_manifest_is_not_observed(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, manifest=None)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(status_of(report, "fips-deploy.manifest.rendered"), "not_observed")
        self.assertEqual(status_of(report, "fips-deploy.cluster.state"), "not_observed")

    def test_empty_manifest_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, manifest="\n  \n")
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "fips-deploy.manifest.rendered"), "fail")

    def test_rendered_manifest_passes(self):
        manifest = "apiVersion: v1\nkind: ConfigMap\n"
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, manifest=manifest)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(status_of(report, "fips-deploy.manifest.rendered"), "pass")
        self.assertEqual(status_of(report, "fips-deploy.values.profile"), "pass")

    def test_missing_values_is_not_observed(self):
        manifest = "apiVersion: v1\nkind: ConfigMap\n"
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, manifest=manifest, values=None)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(status_of(report, "fips-deploy.values.profile"), "not_observed")

    def test_cluster_state_is_always_not_observed(self):
        for manifest in (None, "apiVersion: v1\nkind: ConfigMap\n"):
            with tempfile.TemporaryDirectory() as tmp:
                proc, report = run_check(tmp, manifest=manifest)
            self.assertEqual(proc.returncode, 0, proc.stderr)
            self.assertEqual(status_of(report, "fips-deploy.cluster.state"), "not_observed")
            for check in report["checks"]:
                for word in ("pods", "ready", "mtls", "policy"):
                    self.assertNotIn(word, check["id"].lower())

    def test_runbook_guards(self):
        self.assertTrue(RUNBOOK.is_file(), "missing FIPS deploy plan runbook")
        text = RUNBOOK.read_text(encoding="utf-8")
        self.assertIn(DISCLAIMER, text)
        self.assertIn("not_observed", text)
        for phrase in (
            "pods are Ready",
            "mTLS works",
            "policies enforce",
            "cluster is FIPS validated",
        ):
            self.assertNotIn(phrase, text)

    def test_report_shape(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp, manifest="apiVersion: v1\nkind: ConfigMap\n")
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(report["schemaVersion"], 1)
        self.assertEqual(report["disclaimer"], DISCLAIMER)
        self.assertEqual(set(report["summary"]), set(STATUSES))
        for check in report["checks"]:
            self.assertEqual(set(check), {"id", "level", "expected", "observed", "status"})


if __name__ == "__main__":
    unittest.main()
