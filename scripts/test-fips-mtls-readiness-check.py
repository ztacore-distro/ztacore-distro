#!/usr/bin/env python3
"""Tests for the FIPS mTLS readiness checker."""

import importlib.util
import json
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-mtls-readiness-check.py"
spec = importlib.util.spec_from_file_location("fips_mtls_readiness_check", CHECKER)
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)

RUNBOOK = ROOT / "docs" / "development" / "fips-mtls-readiness.md"
DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)


class StatusTests(unittest.TestCase):
    def test_input_status_missing_empty_present(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.assertEqual(mod.inspect_inputs(root)[0], "not_observed")
            for rel in mod.INPUT_FILES:
                path = root / rel
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text("", encoding="utf-8")
            self.assertEqual(mod.inspect_inputs(root)[0], "fail")
            for rel in mod.INPUT_FILES:
                (root / rel).write_text("target: present\n", encoding="utf-8")
            status, observed = mod.inspect_inputs(root)
            self.assertEqual(status, "pass")
            self.assertEqual(len(observed["files"]), len(mod.INPUT_FILES))

    def test_allowlist_status(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.assertEqual(mod.allowlist_check(root)[0], "not_observed")
            script = root / "scripts" / "fips-tls-probe.sh"
            script.parent.mkdir(parents=True, exist_ok=True)
            script.write_text("ALLOWED_CIPHERS=(x)\nTLSv1.3\n", encoding="utf-8")
            self.assertEqual(mod.allowlist_check(root)[0], "pass")
            script.write_text("TLSv1.3 only\n", encoding="utf-8")
            self.assertEqual(mod.allowlist_check(root)[0], "fail")

    def test_artifact_status_missing_empty_present(self):
        with tempfile.TemporaryDirectory() as tmp:
            dist = Path(tmp) / "dist"
            dist.mkdir()
            self.assertEqual(mod.artifact_check(dist / "fips-tls-probe.json")[0], "not_observed")
            (dist / "fips-tls-probe.json").write_text("  \n", encoding="utf-8")
            self.assertEqual(mod.artifact_check(dist / "fips-tls-probe.json")[0], "fail")
            (dist / "fips-tls-probe.json").write_text(json.dumps({"ok": True}), encoding="utf-8")
            self.assertEqual(mod.artifact_check(dist / "fips-tls-probe.json")[0], "pass")

    def test_boundary_checks_are_never_pass(self):
        checks = mod.build_checks(
            ("pass", {"observed": "local"}),
            ("pass", {"observed": "local"}),
            ("pass", {"observed": "local"}),
            ("pass", {"observed": "local"}),
        )
        by_id = {c["id"]: c["status"] for c in checks}
        self.assertEqual(by_id["mtls.target.inventory"], "pass")
        self.assertEqual(by_id["mtls.cipher-allowlist"], "pass")
        self.assertEqual(by_id["mtls.tls-probe.artifact"], "pass")
        self.assertEqual(by_id["mtls.runtime-smoke.artifact"], "pass")
        self.assertEqual(by_id["mtls.fips-ciphers"], "not_observed")
        self.assertEqual(by_id["mtls.workload-to-workload"], "not_observed")

    def test_report_vocabulary_and_disclaimer(self):
        report = mod.build_report(mod.build_checks(
            ("not_observed", {}), ("not_observed", {}), ("not_observed", {}), ("not_observed", {})
        ))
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
            path.write_text("" if rel == empty else "target: present\n", encoding="utf-8")
        script = root / "scripts" / "fips-tls-probe.sh"
        script.parent.mkdir(parents=True, exist_ok=True)
        script.write_text("ALLOWED_CIPHERS=(x)\nTLSv1.3\n", encoding="utf-8")
        dist = root / "dist"
        dist.mkdir(exist_ok=True)
        (dist / "fips-tls-probe.json").write_text(json.dumps({"ok": True}), encoding="utf-8")
        (dist / "fips-runtime-smoke.json").write_text(json.dumps({"ok": True}), encoding="utf-8")
        return root, dist

    def test_cli_writes_report_with_boundaries(self):
        with tempfile.TemporaryDirectory() as tmp:
            root, dist = self._seed(tmp)
            out = root / "report.json"
            rc = mod.main(["--root", str(root), "--dist", str(dist), "--output", str(out)])
            report = json.loads(out.read_text(encoding="utf-8"))
        self.assertEqual(rc, 0)
        by_id = {c["id"]: c["status"] for c in report["checks"]}
        self.assertEqual(by_id["mtls.target.inventory"], "pass")
        self.assertEqual(by_id["mtls.cipher-allowlist"], "pass")
        self.assertEqual(by_id["mtls.tls-probe.artifact"], "pass")
        self.assertEqual(by_id["mtls.fips-ciphers"], "not_observed")
        self.assertEqual(by_id["mtls.workload-to-workload"], "not_observed")

    def test_cli_exit_one_on_empty_artifact(self):
        with tempfile.TemporaryDirectory() as tmp:
            root, dist = self._seed(tmp, empty=mod.INPUT_FILES[0])
            out = root / "report.json"
            rc = mod.main(["--root", str(root), "--dist", str(dist), "--output", str(out)])
        self.assertEqual(rc, 1)

    def test_cli_missing_artifacts_are_not_observed(self):
        with tempfile.TemporaryDirectory() as tmp:
            root, dist = self._seed(tmp)
            (dist / "fips-tls-probe.json").unlink()
            (dist / "fips-runtime-smoke.json").unlink()
            out = root / "report.json"
            rc = mod.main(["--root", str(root), "--dist", str(dist), "--output", str(out)])
            report = json.loads(out.read_text(encoding="utf-8"))
        self.assertEqual(rc, 0)
        by_id = {c["id"]: c["status"] for c in report["checks"]}
        self.assertEqual(by_id["mtls.tls-probe.artifact"], "not_observed")
        self.assertEqual(by_id["mtls.runtime-smoke.artifact"], "not_observed")


class WiringTests(unittest.TestCase):
    def test_runbook_guards(self):
        self.assertTrue(RUNBOOK.is_file(), "missing mTLS readiness runbook")
        text = RUNBOOK.read_text(encoding="utf-8")
        for phrase in (mod.DISCLAIMER, "not_observed", "FP-24", "mTLS", "FIPS"):
            self.assertIn(phrase, text)
        for phrase in ("FIPS 140-3 certified system", "mTLS uses FIPS ciphers", "all mTLS connections verified"):
            self.assertNotIn(phrase, text)

    def test_wiring_guards(self):
        makefile = (ROOT / "Makefile").read_text(encoding="utf-8")
        self.assertIn("fips-mtls-readiness:", makefile)
        self.assertIn("python3 scripts/test-fips-mtls-readiness-check.py", makefile)
        row = next(line for line in (ROOT / "engineering" / "P0_SPRINT_TRACKER.xlsx.md").read_text(encoding="utf-8").splitlines() if line.startswith("| FP-24 "))
        self.assertIn("Not Started", row)
        self.assertIn("not_observed", row)


if __name__ == "__main__":
    unittest.main()
