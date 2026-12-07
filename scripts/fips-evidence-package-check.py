#!/usr/bin/env python3
"""Read-only inventory of FIPS evidence artifacts.

This script never assembles a package or claims test results.
"""

import argparse
import json
import sys
from pathlib import Path

DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")

ARTIFACTS = (
    "fips-build-report.json",
    "fips-image-inventory.json",
    "fips-evidence.json",
    "fips-evidence.oscal.json",
    "fips-host-config-check.json",
    "fips-kind-readiness.json",
    "fips-cavp-readiness.json",
    "fips-deploy-plan.json",
    "fips-runtime-smoke.json",
    "fips-spire-svid-probe.json",
    "fips-tls-probe.json",
)

ABSENT = (
    ("package.cavp-results", "no CAVP results produced in this repository"),
    ("package.stig-fips-scan", "no FIPS-mode STIG scan artifact"),
    ("package.customer-pdf", "no customer package PDF assembled"),
    ("package.assembly", "no customer package assembled or published"),
)


def artifact_check(path):
    if not path.is_file():
        return "not_observed", "artifact not present"
    try:
        text = path.read_text(encoding="utf-8")
    except (OSError, UnicodeError):
        return "not_observed", "artifact could not be read"
    if not text.strip():
        return "fail", "artifact exists but is empty"
    try:
        data = json.loads(text)
    except json.JSONDecodeError:
        return "fail", "artifact is not valid JSON"
    if not isinstance(data, dict):
        return "fail", "artifact JSON is not an object"
    return "pass", "artifact exists with valid JSON (contents not interpreted)"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--dist", default="dist", help="directory containing evidence artifacts")
    parser.add_argument("--output", required=True, help="JSON report path")
    args = parser.parse_args()

    dist = Path(args.dist)
    definitions = [
        (
            f"package.artifact.{name}",
            "artifact present with valid JSON (contents not interpreted)",
            *artifact_check(dist / name),
        )
        for name in ARTIFACTS
    ]
    definitions.extend(
        (
            check_id,
            "not available in this repository",
            "not_observed",
            reason,
        )
        for check_id, reason in ABSENT
    )
    checks = [
        {
            "id": check_id,
            "level": "L1",
            "expected": expected,
            "observed": observed,
            "status": status,
        }
        for check_id, expected, status, observed in definitions
    ]
    report = {
        "schemaVersion": 1,
        "disclaimer": DISCLAIMER,
        "checks": checks,
        "summary": {
            status: sum(1 for check in checks if check["status"] == status)
            for status in STATUSES
        },
    }

    output = Path(args.output)
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    return 1 if report["summary"]["fail"] else 0


if __name__ == "__main__":
    sys.exit(main())
