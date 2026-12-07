#!/usr/bin/env python3
"""Tests for the FIPS SPIRE readiness checker."""

import importlib.util
import json
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-spire-readiness-check.py"
spec = importlib.util.spec_from_file_location("fips_spire_readiness_check", CHECKER)
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)

RUNBOOK = ROOT / "docs" / "development" / "fips-spire-readiness.md"
DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)


class StatusTests(unittest.TestCase):
    def test_artifact_status_missing_empty_present(self):
        with tempfile.TemporaryDirectory() as tmp:
            dist = Path(tmp) / "dist"
            dist.mkdir()
            self.assertEqual(mod.artifact_check(dist / "fips-spire-svid-probe.json")[0], "not_observed")
            (dist / "fips-spire-svid-probe.json").write_text("  \n", encoding="utf-8")
            self.assertEqual(mod.artifact_check(dist / "fips-spire-svid-probe.json")[0], "fail")
            (dist / "fips-spire-svid-probe.json").write_text(json.dumps({"ok": True}), encoding="utf-8")
            self.assertEqual(mod.artifact_check(dist / "fips-spire-svid-probe.json")[0], "pass")

    def test_boundary_checks_are_never_pass(self):
        checks = mod.build_checks(("pass", {"observed": "local"}))
        by_id = {c["id"]: c["status"] for c in checks}
        self.assertEqual(by_id["spire.svid-probe.artifact"], "pass")
        self.assertEqual(by_id["spire.runtime.fips"], "not_observed")
        self.assertEqual(by_id["spire.caKeyType"], "not_observed")
        self.assertEqual(by_id["spire.workload-api.socket"], "not_observed")

    def test_report_vocabulary_and_disclaimer(self):
        report = mod.build_report(mod.build_checks(("not_observed", {})))
        self.assertEqual(report["disclaimer"], mod.DISCLAIMER)
        self.assertEqual(set(report["summary"]), set(mod.STATUSES))
        for check in report["checks"]:
            self.assertIn(check["status"], mod.STATUSES)


class CliTests(unittest.TestCase):
    def test_cli_writes_report_with_boundaries(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            dist = root / "dist"
            dist.mkdir()
            (dist / "fips-spire-svid-probe.json").write_text(json.dumps({"ok": True}), encoding="utf-8")
            out = root / "report.json"
            rc = mod.main(["--dist", str(dist), "--output", str(out)])
            report = json.loads(out.read_text(encoding="utf-8"))
        self.assertEqual(rc, 0)
        by_id = {c["id"]: c["status"] for c in report["checks"]}
        self.assertEqual(by_id["spire.svid-probe.artifact"], "pass")
        self.assertEqual(by_id["spire.runtime.fips"], "not_observed")
        self.assertEqual(by_id["spire.workload-api.socket"], "not_observed")

    def test_cli_exit_one_on_empty_artifact(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            dist = root / "dist"
            dist.mkdir()
            (dist / "fips-spire-svid-probe.json").write_text("  \n", encoding="utf-8")
            out = root / "report.json"
            rc = mod.main(["--dist", str(dist), "--output", str(out)])
        self.assertEqual(rc, 1)


class WiringTests(unittest.TestCase):
    def test_runbook_guards(self):
        self.assertTrue(RUNBOOK.is_file(), "missing SPIRE readiness runbook")
        text = RUNBOOK.read_text(encoding="utf-8")
        for phrase in (mod.DISCLAIMER, "not_observed", "SPIRE", "FP-06"):
            self.assertIn(phrase, text)
        for phrase in ("FIPS 140-3 certified system", "SPIRE runs in FIPS mode", "all SPIRE pods Ready"):
            self.assertNotIn(phrase, text)

    def test_wiring_guards(self):
        makefile = (ROOT / "Makefile").read_text(encoding="utf-8")
        self.assertIn("fips-spire-readiness:", makefile)
        self.assertIn("python3 scripts/test-fips-spire-readiness-check.py", makefile)


if __name__ == "__main__":
    unittest.main()
