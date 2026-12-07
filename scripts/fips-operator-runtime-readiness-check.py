#!/usr/bin/env python3
"""Inspect operator runtime readiness inputs without live FIPS claims."""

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

ABSENT = (
    ("operator.grpc.endpoints", "no operator gRPC endpoint observation"),
    ("operator.runtime.markers", "no operator FIPS runtime marker observation"),
    ("operator.tls.surfaces", "no operator TLS surface observation"),
)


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


def build_checks(runtime_smoke: tuple[str, dict]) -> list[dict]:
    return [
        {
            "id": "operator.runtime-smoke.artifact",
            "level": "L1",
            "expected": "runtime smoke artifact exists with valid JSON",
            "status": runtime_smoke[0],
            "observed": runtime_smoke[1],
        },
        *[
            {
                "id": check_id,
                "level": "L1",
                "expected": "operator runtime observation available",
                "status": "not_observed",
                "observed": None,
                "reason": reason,
            }
            for check_id, reason in ABSENT
        ],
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
    runtime_smoke = artifact_check(dist / "fips-runtime-smoke.json")
    checks = build_checks(runtime_smoke)
    report = build_report(checks)

    output = args.output
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    return 1 if report["summary"]["fail"] else 0


if __name__ == "__main__":
    sys.exit(main())
