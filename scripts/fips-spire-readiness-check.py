#!/usr/bin/env python3
"""Inspect SPIRE FIPS runtime readiness inputs without live claims."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")


def artifact_check(path: Path) -> tuple[str, dict]:
    if not path.is_file():
        return "not_observed", {"artifact": str(path), "reason": "artifact not present"}
    try:
        text = path.read_text(encoding="utf-8")
    except (OSError, UnicodeError):
        return "not_observed", {"artifact": str(path), "reason": "artifact could not be read"}
    if not text.strip():
        return "fail", {"artifact": str(path), "reason": "artifact exists but is empty"}
    try:
        data = json.loads(text)
    except json.JSONDecodeError:
        return "fail", {"artifact": str(path), "reason": "artifact is not valid JSON"}
    if not isinstance(data, dict):
        return "fail", {"artifact": str(path), "reason": "artifact JSON is not an object"}
    return "pass", {"artifact": str(path), "reason": "artifact exists with valid JSON (contents not interpreted)"}


def build_checks(probe: tuple[str, dict]) -> list[dict]:
    return [
        {
            "id": "spire.svid-probe.artifact",
            "level": "L1",
            "expected": "SPIRE SVID probe artifact exists with valid JSON",
            "status": probe[0],
            "observed": probe[1],
        },
        {
            "id": "spire.runtime.fips",
            "level": "L1",
            "expected": "SPIRE runtime observed in FIPS mode",
            "status": "not_observed",
            "observed": None,
            "reason": "No SPIRE server/agent runtime or FIPS-mode observation was made.",
        },
        {
            "id": "spire.caKeyType",
            "level": "L1",
            "expected": "SPIRE CA key type observed and evaluated",
            "status": "not_observed",
            "observed": None,
            "reason": "No SPIRE CA key type observation was made.",
        },
        {
            "id": "spire.workload-api.socket",
            "level": "L2",
            "expected": "SPIRE agent workload API socket observed",
            "status": "not_observed",
            "observed": None,
            "reason": "No SPIRE agent workload API socket observation was made.",
        },
    ]


def build_report(checks: list[dict]) -> dict:
    return {
        "schemaVersion": 1,
        "disclaimer": DISCLAIMER,
        "checks": checks,
        "summary": {
            status: sum(1 for check in checks if check["status"] == status)
            for status in STATUSES
        },
    }


def main(argv=None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--dist", type=Path, default=Path("dist"), help="directory containing runtime artifacts")
    parser.add_argument("--output", required=True, type=Path, help="JSON report path")
    args = parser.parse_args(argv)

    root = Path(__file__).resolve().parent.parent
    dist = args.dist if args.dist.is_absolute() else root / args.dist
    probe = artifact_check(dist / "fips-spire-svid-probe.json")
    checks = build_checks(probe)
    report = build_report(checks)

    output = args.output
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    return 1 if report["summary"]["fail"] else 0


if __name__ == "__main__":
    sys.exit(main())
