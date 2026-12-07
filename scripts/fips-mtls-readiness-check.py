#!/usr/bin/env python3
"""Inspect local mTLS readiness inputs without live FIPS cipher claims."""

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

INPUT_FILES = ("scripts/fips-upstream-tls-targets.example",)
ARTIFACTS = ("fips-tls-probe.json", "fips-runtime-smoke.json")
ABSENT = (
    ("mtls.fips-ciphers", "no live mTLS FIPS cipher observation"),
    ("mtls.workload-to-workload", "no workload-to-workload mTLS observation"),
)


def inspect_inputs(root: Path) -> tuple[str, dict]:
    files = []
    for rel in INPUT_FILES:
        path = root / rel
        exists = path.is_file()
        size = path.stat().st_size if exists else None
        files.append({"path": rel, "exists": exists, "size": size})

    observed = {"files": files}
    if any(not item["exists"] for item in files):
        observed["reason"] = "at least one mTLS input artifact is missing"
        return "not_observed", observed
    if any(item["size"] == 0 for item in files):
        observed["reason"] = "at least one mTLS input artifact is empty"
        return "fail", observed
    return "pass", observed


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


def allowlist_check(root: Path) -> tuple[str, dict]:
    path = root / "scripts" / "fips-tls-probe.sh"
    if not path.is_file():
        return "not_observed", {"path": str(path), "reason": "TLS probe script not present"}
    try:
        text = path.read_text(encoding="utf-8")
    except (OSError, UnicodeError):
        return "not_observed", {"path": str(path), "reason": "TLS probe script could not be read"}
    if "ALLOWED_CIPHERS" not in text or "TLSv1.3" not in text:
        return "fail", {"path": str(path), "reason": "TLS probe script is missing the codified allowlist"}
    return "pass", {"path": str(path), "reason": "codified FIPS TLS allowlist is present"}


def build_checks(
    inputs: tuple[str, dict],
    allowlist: tuple[str, dict],
    probe: tuple[str, dict],
    smoke: tuple[str, dict],
) -> list[dict]:
    return [
        {
            "id": "mtls.target.inventory",
            "level": "L0",
            "expected": "local mTLS target inventory inputs exist and are non-empty",
            "status": inputs[0],
            "observed": inputs[1],
        },
        {
            "id": "mtls.cipher-allowlist",
            "level": "L0",
            "expected": "codified FIPS TLS allowlist is present in the probe script",
            "status": allowlist[0],
            "observed": allowlist[1],
        },
        {
            "id": "mtls.tls-probe.artifact",
            "level": "L1",
            "expected": "TLS probe artifact exists with valid JSON",
            "status": probe[0],
            "observed": probe[1],
        },
        {
            "id": "mtls.runtime-smoke.artifact",
            "level": "L1",
            "expected": "runtime smoke artifact exists with valid JSON",
            "status": smoke[0],
            "observed": smoke[1],
        },
        *[
            {
                "id": check_id,
                "level": "L1",
                "expected": "mTLS observation available",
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
    parser.add_argument(
        "--root",
        type=Path,
        default=Path(__file__).resolve().parent.parent,
        help="repository root containing mTLS readiness inputs",
    )
    parser.add_argument("--dist", type=Path, default=Path("dist"), help="directory containing runtime artifacts")
    parser.add_argument("--output", required=True, type=Path, help="JSON report path")
    args = parser.parse_args(argv)

    root = args.root
    dist = args.dist if args.dist.is_absolute() else root / args.dist
    inputs = inspect_inputs(root)
    allowlist = allowlist_check(root)
    probe = artifact_check(dist / "fips-tls-probe.json")
    smoke = artifact_check(dist / "fips-runtime-smoke.json")
    checks = build_checks(inputs, allowlist, probe, smoke)
    report = build_report(checks)

    output = args.output
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    return 1 if report["summary"]["fail"] else 0


if __name__ == "__main__":
    sys.exit(main())
