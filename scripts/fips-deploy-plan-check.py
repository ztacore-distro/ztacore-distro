#!/usr/bin/env python3
"""Read-only observation of a rendered FIPS deploy plan.

This script never deploys, starts pods, or claims a cluster result.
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


def file_check(path, present_observed, missing_observed):
    if not path.is_file():
        return "not_observed", missing_observed
    try:
        text = path.read_text(encoding="utf-8")
    except (OSError, UnicodeError):
        return "not_observed", missing_observed
    if not text.strip():
        return "fail", "file exists but is empty"
    return "pass", present_observed


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--manifest", required=True, help="path to the rendered manifest")
    parser.add_argument("--values", required=True, help="path to the FIPS values overlay")
    parser.add_argument("--output", required=True, help="JSON report path")
    args = parser.parse_args()

    definitions = [
        (
            "fips-deploy.manifest.rendered",
            "non-empty rendered FIPS manifest",
            *file_check(
                Path(args.manifest),
                "rendered manifest is non-empty",
                "no rendered manifest supplied",
            ),
        ),
        (
            "fips-deploy.values.profile",
            "existing FIPS values overlay",
            *file_check(
                Path(args.values),
                "FIPS values overlay is present",
                "no FIPS values overlay supplied",
            ),
        ),
        (
            "fips-deploy.cluster.state",
            "cluster observation supplied by a separate deploy run",
            "not_observed",
            "no deployment or cluster observation performed",
        ),
    ]
    checks = [
        {
            "id": name,
            "level": "L1",
            "expected": expected,
            "observed": observed,
            "status": status,
        }
        for name, expected, status, observed in definitions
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
