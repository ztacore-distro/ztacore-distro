#!/usr/bin/env python3
"""Tests for the read-only FIPS kind readiness checker."""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-kind-readiness-check.py"
RUNBOOK = ROOT / "docs" / "operations" / "fips-kind-cluster.md"
DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")


def run_checker(cmdline, tmp):
    cmdline_path = Path(tmp) / "cmdline"
    if isinstance(cmdline, bytes):
        cmdline_path.write_bytes(cmdline)
    elif cmdline is not None:
        cmdline_path.write_text(cmdline, encoding="utf-8")
    report_path = Path(tmp) / "report.json"
    proc = subprocess.run(
        [
            sys.executable,
            str(CHECKER),
            "--proc-cmdline",
            str(cmdline_path),
            "--output",
            str(report_path),
        ],
        capture_output=True,
        text=True,
    )
    report = json.loads(report_path.read_text(encoding="utf-8")) if report_path.is_file() else None
    return proc, report


class FipsKindReadinessTests(unittest.TestCase):
    def test_missing_cmdline_is_not_observed(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker(None, tmp)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(report["checks"][0]["status"], "not_observed")
        self.assertEqual(report["summary"]["not_observed"], 1)

    def test_unreadable_cmdline_is_not_observed(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker(b"\xff\xfe\x00", tmp)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(report["checks"][0]["status"], "not_observed")
        self.assertEqual(report["summary"]["not_observed"], 1)

    def test_no_fips_arg_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker("BOOT_IMAGE=/vmlinuz root=/dev/sda1 quiet\n", tmp)
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(report["checks"][0]["status"], "fail")
        self.assertIn("fips=1", report["checks"][0]["observed"])

    def test_fips_arg_passes(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker("BOOT_IMAGE=/vmlinuz root=/dev/sda1 quiet fips=1\n", tmp)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(report["checks"][0]["status"], "pass")

    def test_fips_arg_token_boundary(self):
        cmdline = "BOOT_IMAGE=/vmlinuz no_fips=1 fips=10 somelabel=fips=1\n"
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker(cmdline, tmp)
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(report["checks"][0]["status"], "fail")

    def test_runbook_guards(self):
        self.assertTrue(RUNBOOK.is_file(), "missing FIPS kind runbook")
        text = RUNBOOK.read_text(encoding="utf-8")
        self.assertIn(DISCLAIMER, text)
        self.assertIn("fips=1", text)
        self.assertIn("not_observed", text)
        for phrase in (
            "kind provides a FIPS kernel",
            "kind node image provides fips=1",
            "all images pull",
            "cluster is FIPS validated",
        ):
            self.assertNotIn(phrase, text)

    def test_report_shape_and_status_vocabulary(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_checker("quiet fips=1\n", tmp)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(report["schemaVersion"], 1)
        self.assertEqual(report["disclaimer"], DISCLAIMER)
        check = report["checks"][0]
        self.assertEqual(set(check), {"id", "level", "expected", "observed", "status"})
        self.assertEqual(check["id"], "kind.host.kernel-fips-arg")
        self.assertEqual(set(report["summary"]), set(STATUSES))


if __name__ == "__main__":
    unittest.main()
