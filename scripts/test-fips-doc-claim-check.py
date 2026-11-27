#!/usr/bin/env python3
"""Tests for the read-only FIPS documentation claim audit."""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-doc-claim-check.py"
RUNBOOK = ROOT / "docs" / "development" / "fips-doc-claim-audit.md"
DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")


def make_root(tmp, docs):
    root = Path(tmp)
    for rel, text in docs.items():
        path = root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")
    return root


def run_check(root):
    report_path = Path(root) / "report.json"
    proc = subprocess.run(
        [sys.executable, str(CHECKER), "--root", str(root), "--output", str(report_path)],
        capture_output=True,
        text=True,
    )
    report = json.loads(report_path.read_text(encoding="utf-8")) if report_path.is_file() else None
    return proc, report


def status_of(report, check_id):
    return next(check["status"] for check in report["checks"] if check["id"] == check_id)


class FipsDocClaimCheckTests(unittest.TestCase):
    def test_clean_docs_pass(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = make_root(
                tmp,
                {
                    "README.md": "No upstream component is marked FIPS-compliant without vendor attestation.",
                    "docs/development/fips-build.md": (
                        "Do not use deprecated `GOEXPERIMENT=boringcrypto`; use `GOFIPS140=v1.26.0`.\n"
                        + DISCLAIMER
                        + "\n"
                    ),
                },
            )
            proc, report = run_check(root)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertNotIn("fail", [check["status"] for check in report["checks"]])

    def test_overclaim_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = make_root(tmp, {"README.md": "FIPS 140-3 certified system"})
            proc, report = run_check(root)
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "docs.claims.overclaim"), "fail")

    def test_stale_boringcrypto_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = make_root(
                tmp,
                {
                    "docs/architecture/ironbank-base-image-decisions.md": (
                        "add `GOEXPERIMENT=boringcrypto` in FP-02"
                    )
                },
            )
            proc, report = run_check(root)
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "docs.crypto.deprecated-guidance"), "fail")

    def test_prohibition_context_allowed(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = make_root(
                tmp,
                {
                    "docs/development/fips-build.md": (
                        "Never ship `GODEBUG=fips140=only`.\n" + DISCLAIMER + "\n"
                    )
                },
            )
            proc, report = run_check(root)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertNotEqual(status_of(report, "docs.crypto.deprecated-guidance"), "fail")

    def test_missing_disclaimer_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = make_root(
                tmp,
                {
                    "docs/operations/fips-kind-cluster.md": (
                        "They do not constitute FIPS 140-3 certification of the complete system."
                    )
                },
            )
            proc, report = run_check(root)
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "docs.disclaimer.fips-runbooks"), "fail")

    def test_invalid_status_in_doc_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = make_root(
                tmp,
                {
                    "docs/operations/fips-deploy-plan.md": (
                        '```json\n{"checks": [{"status": "green"}]}\n```\n' + DISCLAIMER + "\n"
                    )
                },
            )
            proc, report = run_check(root)
        self.assertEqual(proc.returncode, 1, proc.stderr)
        self.assertEqual(status_of(report, "docs.status.vocabulary"), "fail")

    def test_report_shape(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = make_root(tmp, {"README.md": "FIPS build guidance"})
            proc, report = run_check(root)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(report["schemaVersion"], 1)
        self.assertEqual(report["disclaimer"], DISCLAIMER)
        self.assertEqual(set(report["summary"]), set(STATUSES))
        for check in report["checks"]:
            self.assertEqual(set(check), {"id", "level", "expected", "observed", "status"})

    def test_runbook_guards(self):
        self.assertTrue(RUNBOOK.is_file(), "missing documentation claim audit runbook")
        text = RUNBOOK.read_text(encoding="utf-8")
        for phrase in (DISCLAIMER, "not_observed", "boringcrypto"):
            self.assertIn(phrase, text)
        for phrase in ("FIPS 140-3 certified system", "STIG scan passed"):
            self.assertNotIn(phrase, text)

    def test_missing_root_is_not_observed(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc, report = run_check(tmp)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(status_of(report, "docs.coverage.present"), "not_observed")
        self.assertNotIn("pass", [check["status"] for check in report["checks"]])


if __name__ == "__main__":
    unittest.main()
