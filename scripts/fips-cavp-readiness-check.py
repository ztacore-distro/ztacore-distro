#!/usr/bin/env python3
"""Read-only readiness observation for CAVP inputs.

This script never executes vectors, runs a lab test, or claims CAVP results.
"""

import argparse
import json
import os
import sys
from pathlib import Path

DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")


def manifest_check(path):
    if not path.is_file():
        return "not_observed", "missing CAVP vector manifest"
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, UnicodeError, json.JSONDecodeError):
        return "fail", "invalid CAVP vector manifest"
    if not isinstance(data, dict):
        return "fail", "invalid CAVP vector manifest"
    vectors = data.get("vectors")
    if data.get("vetted") is True and isinstance(vectors, list) and vectors:
        return "pass", f"vetted manifest with {len(vectors)} vector set(s)"
    return "unknown", "manifest lacks vetted provenance or vector sets"


def harness_check(value):
    if not value:
        return "not_observed", "no acvp harness path supplied"
    path = Path(value)
    if path.is_file() and os.access(path, os.X_OK):
        return "pass", "executable acvp harness at supplied path"
    return "not_observed", "no executable acvp harness at supplied path"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--manifest",
        default="config/fips-cavp-manifest.json",
        help="path to an optional CAVP vector manifest (read-only)",
    )
    parser.add_argument("--acvp", help="optional path to an acvp harness executable")
    parser.add_argument("--output", required=True, help="JSON report path")
    args = parser.parse_args()

    definitions = [
        (
            "cavp.inputs.vector-manifest",
            "vetted manifest with at least one CAVP vector set (inputs only)",
            *manifest_check(Path(args.manifest)),
        ),
        (
            "cavp.inputs.acvp-harness",
            "executable acvp harness path (inputs only)",
            *harness_check(args.acvp),
        ),
        (
            "cavp.results",
            "CAVP test results observed",
            "not_observed",
            "No CAVP vectors were executed in this repository.",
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
