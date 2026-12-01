#!/usr/bin/env python3
"""Tests for the local policy evaluation evidence checker."""

import importlib.util
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-policy-eval-check.py"
spec = importlib.util.spec_from_file_location("fips_policy_eval_check", CHECKER)
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)


class ParserTests(unittest.TestCase):
    def test_parse_opa_summary_pass_and_fail(self):
        self.assertEqual(mod.parse_opa_summary("data.test.x: PASS (1ms)\nPASS: 1/1\n"), (1, 0, "PASS: 1/1"))
        self.assertEqual(mod.parse_opa_summary("FAIL: 0/1\n"), (0, 1, "FAIL: 0/1"))
        self.assertIsNone(mod.parse_opa_summary("no summary here"))

    def test_parse_cargo_summary_sums_binaries(self):
        text = (
            "test result: ok. 3 passed; 0 failed; 0 ignored\n"
            "test result: ok. 0 passed; 0 failed; 0 ignored\n"
        )
        self.assertEqual(mod.parse_cargo_summary(text), (3, 0, "test result: ok. 3 passed; 0 failed; 0 ignored | test result: ok. 0 passed; 0 failed; 0 ignored"))
        self.assertIsNone(mod.parse_cargo_summary("no results"))

    def test_suite_status_mapping(self):
        self.assertEqual(mod.suite_status(0, (3, 0, "ok"), "cedar")[0], "pass")
        self.assertEqual(mod.suite_status(0, (0, 0, "PASS: 0/0"), "rego")[0], "not_observed")
        self.assertEqual(mod.suite_status(0, None, "rego")[0], "unknown")
        self.assertEqual(mod.suite_status(1, (0, 1, "FAIL: 0/1"), "rego")[0], "fail")
        self.assertEqual(mod.suite_status(None, None, "cedar")[0], "not_observed")

    def test_boundary_checks_are_never_pass(self):
        cedar = ("pass", {"suite": "cedar"})
        rego = ("pass", {"suite": "rego"})
        checks = mod.build_checks(cedar, rego)
        by_id = {c["id"]: c for c in checks}
        self.assertEqual(by_id["policy.eval.gatekeeper-admission"]["status"], "not_observed")
        self.assertEqual(by_id["policy.eval.fips-cluster"]["status"], "not_observed")
        self.assertEqual(by_id["policy.eval.cedar-crypto-capability"]["status"], "unknown")
        self.assertEqual(checks[0]["status"], "pass")
        self.assertEqual(checks[1]["status"], "pass")

    def test_report_vocabulary_and_disclaimer(self):
        checks = mod.build_checks(("pass", {}), ("unknown", {}))
        report = mod.build_report(checks)
        self.assertEqual(report["disclaimer"], mod.DISCLAIMER)
        self.assertEqual(set(report["summary"]), set(mod.STATUSES))
        for check in report["checks"]:
            self.assertIn(check["status"], mod.STATUSES)


if __name__ == "__main__":
    unittest.main()
