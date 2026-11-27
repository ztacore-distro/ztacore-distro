#!/usr/bin/env python3
"""Tests for the read-only host FIPS configuration checker."""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHECKER = ROOT / "scripts" / "fips-host-config-check.py"
DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
ALLOWED_STATUSES = {"pass", "fail", "unknown", "not_observed", "not_applicable"}


class FipsHostConfigCheckTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)

    def run_check(self, grub_path, openssl_path):
        output = self.root / "report.json"
        proc = subprocess.run(
            [
                sys.executable,
                str(CHECKER),
                "--grub",
                str(grub_path),
                "--openssl-config",
                str(openssl_path),
                "--output",
                str(output),
            ],
            text=True,
            capture_output=True,
        )
        self.assertTrue(output.exists(), f"checker did not write a report: {proc.stderr}")
        return proc, json.loads(output.read_text(encoding="utf-8"))

    def statuses(self, report):
        return {check["id"]: check["status"] for check in report["checks"]}

    def full_config(self):
        grub = self.root / "grub"
        grub.write_text('GRUB_CMDLINE_LINUX="quiet fips=1"\n', encoding="utf-8")
        openssl = self.root / "openssl.cnf"
        openssl.write_text(
            ".include /etc/ssl/fipsmodule.cnf\n"
            "openssl_conf = openssl_init\n\n"
            "[openssl_init]\n"
            "providers = provider_sect\n\n"
            "[provider_sect]\n"
            "fips = fips_sect\n\n"
            "[fips_sect]\n",
            encoding="utf-8",
        )
        return grub, openssl

    def test_missing_inputs_are_not_observed(self):
        proc, report = self.run_check(self.root / "no-grub", self.root / "no-openssl")
        self.assertEqual(proc.returncode, 0)
        self.assertEqual(
            self.statuses(report),
            {
                "host.kernel.fips-arg": "not_observed",
                "host.openssl.provider-include": "not_observed",
                "host.openssl.provider-activation": "not_observed",
            },
        )
        self.assertEqual(report["summary"]["not_observed"], 3)

    def test_partial_config_does_not_pass(self):
        grub = self.root / "grub"
        grub.write_text('GRUB_CMDLINE_LINUX="quiet fips=1"\n', encoding="utf-8")
        openssl = self.root / "openssl.cnf"
        openssl.write_text("# no provider configuration\n", encoding="utf-8")
        proc, report = self.run_check(grub, openssl)
        self.assertEqual(proc.returncode, 1)
        statuses = self.statuses(report)
        self.assertEqual(statuses["host.kernel.fips-arg"], "pass")
        self.assertEqual(statuses["host.openssl.provider-include"], "fail")
        self.assertEqual(statuses["host.openssl.provider-activation"], "fail")

    def test_fully_configured_host_passes(self):
        proc, report = self.run_check(*self.full_config())
        self.assertEqual(proc.returncode, 0)
        self.assertEqual(
            self.statuses(report),
            {
                "host.kernel.fips-arg": "pass",
                "host.openssl.provider-include": "pass",
                "host.openssl.provider-activation": "pass",
            },
        )
        self.assertEqual(report["summary"]["pass"], 3)

    def test_report_shape_and_vocabulary(self):
        _, report = self.run_check(*self.full_config())
        self.assertEqual(report["schemaVersion"], 1)
        self.assertEqual(report["disclaimer"], DISCLAIMER)
        self.assertTrue(report["checks"])
        self.assertTrue(all(c["status"] in ALLOWED_STATUSES for c in report["checks"]))
        self.assertTrue(all(c["level"] == "L1" for c in report["checks"]))


    def test_example_config_is_recognized(self):
        example = ROOT / "docs" / "examples" / "fips" / "openssl.cnf.example"
        proc, report = self.run_check(self.root / "no-grub", example)
        self.assertEqual(proc.returncode, 0)
        statuses = self.statuses(report)
        self.assertEqual(statuses["host.openssl.provider-include"], "pass")
        self.assertEqual(statuses["host.openssl.provider-activation"], "pass")
        self.assertEqual(statuses["host.kernel.fips-arg"], "not_observed")

    def test_missing_openssl_conf_does_not_pass(self):
        openssl = self.root / "openssl.cnf"
        openssl.write_text(
            ".include /etc/ssl/fipsmodule.cnf\n\n"
            "[openssl_init]\n"
            "providers = provider_sect\n\n"
            "[provider_sect]\n"
            "fips = fips_sect\n\n"
            "[fips_sect]\n",
            encoding="utf-8",
        )
        proc, report = self.run_check(self.root / "no-grub", openssl)
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(
            self.statuses(report)["host.openssl.provider-activation"], "fail"
        )

    def test_providers_outside_activated_section_does_not_pass(self):
        openssl = self.root / "openssl.cnf"
        openssl.write_text(
            ".include /etc/ssl/fipsmodule.cnf\n"
            "openssl_conf = openssl_init\n\n"
            "[wrong_section]\n"
            "providers = provider_sect\n\n"
            "[provider_sect]\n"
            "fips = fips_sect\n\n"
            "[fips_sect]\n",
            encoding="utf-8",
        )
        proc, report = self.run_check(self.root / "no-grub", openssl)
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(
            self.statuses(report)["host.openssl.provider-activation"], "fail"
        )

    def test_docs_contain_no_system_fips_claim(self):
        path = ROOT / "docs" / "operations" / "fips-host-configuration.md"
        self.assertTrue(path.is_file(), "missing host FIPS configuration guidance")
        doc = path.read_text(encoding="utf-8")
        self.assertIn(DISCLAIMER, doc)
        self.assertIn("fips=1", doc)
        self.assertIn("GRUB_CMDLINE_LINUX", doc)
        self.assertIn("fipsmodule.cnf", doc)
        self.assertIn("provider_sect", doc)
        for forbidden in (
            "system-FIPS certified",
            "FIPS 140-3 certified system",
            "images are FIPS validated",
        ):
            self.assertNotIn(forbidden, doc)


if __name__ == "__main__":
    unittest.main()
