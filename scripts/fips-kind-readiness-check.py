#!/usr/bin/env python3
"""Read-only kernel-command-line observation for a FIPS kind smoke cluster.

This script never boots a kernel, creates a cluster, or claims FIPS validation.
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


def read_optional(path):
    try:
        return path.read_text(encoding="utf-8")
    except (OSError, UnicodeError):
        return None


def kernel_check(text):
    if text is None:
        return "not_observed", "missing kernel command line file"
    if "fips=1" in text.split():
        return "pass", "fips=1 token on host kernel command line"
    return "fail", "no fips=1 token on host kernel command line"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--proc-cmdline",
        default="/proc/cmdline",
        help="path to the host kernel command line (read-only)",
    )
    parser.add_argument("--output", required=True, help="JSON report path")
    args = parser.parse_args()

    path = Path(args.proc_cmdline)
    text = read_optional(path) if path.is_file() else None
    status, observed = kernel_check(text)
    checks = [
        {
            "id": "kind.host.kernel-fips-arg",
            "level": "L1",
            "expected": "fips=1 token on the host kernel command line",
            "observed": observed,
            "status": status,
        }
    ]
    report = {
        "schemaVersion": 1,
        "disclaimer": DISCLAIMER,
        "checks": checks,
        "summary": {
            name: sum(1 for check in checks if check["status"] == name)
            for name in STATUSES
        },
    }

    output = Path(args.output)
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    return 1 if report["summary"]["fail"] else 0


if __name__ == "__main__":
    sys.exit(main())
