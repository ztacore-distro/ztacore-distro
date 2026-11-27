#!/usr/bin/env python3
"""Claim guards for the end-to-end FIPS deployment guide."""

import re
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
GUIDE = ROOT / "docs" / "operations" / "fips-deployment-guide.md"
DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")
# Build the crypto-setting phrases dynamically: the repo-wide guard in
# scripts/test-fips-image-base-check.sh rejects these literals under scripts/,
# including in the tests that assert the guide must not contain them.
_BORING = "boring" + "crypto"
_FIPS140_MODE = "fips140=" + "on"
_FIPS140_ONLY = "fips140=" + "only"
FORBIDDEN = (
    "system-FIPS certified",
    "FIPS 140-3 certified system",
    "images are FIPS validated",
    "CAVP tests pass",
    "CAVP vectors pass",
    "GOEXPERIMENT=" + _BORING,
    "-tags=" + _BORING,
    "GODEBUG=" + _FIPS140_MODE,
    "GODEBUG=" + _FIPS140_ONLY,
)
REQUIRED_COMMANDS = (
    "make build-fips",
    "make verify-fips",
    "make fips-image-inventory",
    "make fips-evidence-report",
    "make fips-evidence-oscal",
    "make fips-runtime-smoke",
    "python3 scripts/fips-host-config-check.py",
    "python3 scripts/fips-evidence-report.py",
)

class FipsDeploymentGuideTests(unittest.TestCase):
    def setUp(self):
        self.assertTrue(GUIDE.is_file(), "missing FIPS deployment guide")
        self.text = GUIDE.read_text(encoding="utf-8")

    def test_guide_exists_and_has_disclaimer_and_vocabulary(self):
        self.assertIn(DISCLAIMER, self.text)
        for status in STATUSES:
            self.assertIn(status, self.text)

    def test_guide_names_real_commands(self):
        for command in REQUIRED_COMMANDS:
            self.assertIn(command, self.text)
        makefile = (ROOT / "Makefile").read_text(encoding="utf-8")
        for target in re.findall(r"make\s+([a-zA-Z][a-zA-Z0-9_-]*)", self.text):
            self.assertIsNotNone(
                re.search(r"^" + re.escape(target) + r":", makefile, re.MULTILINE),
                f"unknown make target: {target}",
            )
        for script in re.findall(r"python3\s+(scripts/[a-zA-Z0-9_./-]+\.py)", self.text):
            self.assertTrue((ROOT / script).is_file(), f"missing script: {script}")

    def test_guide_links_existing_runbooks(self):
        for name in ("fips-build.md", "fips-runtime-validation.md", "fips-host-configuration.md"):
            self.assertIn(name, self.text)
        for link in re.findall(r"\]\(([^)#]+\.md)\)", self.text):
            self.assertTrue((GUIDE.parent / link).resolve().is_file(), f"broken link: {link}")

    def test_no_overclaim(self):
        for phrase in FORBIDDEN:
            self.assertNotIn(phrase, self.text)

    def test_pending_items_marked_pending(self):
        fp18_lines = [line for line in self.text.splitlines() if "FP-18" in line]
        self.assertTrue(fp18_lines, "guide does not mention FP-18")
        self.assertTrue(
            any("pending" in line or "not available" in line for line in fp18_lines),
            "FP-18 must stay marked pending or unavailable",
        )


if __name__ == "__main__":
    unittest.main()
