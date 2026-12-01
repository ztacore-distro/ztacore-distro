#!/usr/bin/env python3
"""Inspect local STIG readiness inputs without making scan or FIPS claims."""

from __future__ import annotations

import argparse
import json
import shutil
import sys
from pathlib import Path

DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")

INPUT_FILES = (
    "compliance/stig/kubernetes-v1r12/kube-bench-config.yaml",
    "compliance/stig/kubernetes-v1r12/checkov-policies/k8s-stig-policies.yaml",
    "compliance/stig/container-v1r8/trivy-policies.yaml",
    "compliance/stig/container-v1r8/hadolint-rules.yaml",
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
        observed["reason"] = "at least one required STIG input artifact is missing"
        return "not_observed", observed
    if any(item["size"] == 0 for item in files):
        observed["reason"] = "at least one required STIG input artifact is empty"
        return "fail", observed
    return "pass", observed


def tool_status(
    executable: str, path_dir: Path | None = None
) -> tuple[str, dict]:
    found = shutil.which(executable, path=str(path_dir) if path_dir else None)
    if not found:
        return "not_observed", {
            "executable": executable,
            "reason": "scanner binary not found",
        }
    return "pass", {"executable": executable, "path": found}


def build_checks(
    inputs: tuple[str, dict],
    checkov: tuple[str, dict],
    trivy: tuple[str, dict],
    kube_bench: tuple[str, dict],
) -> list[dict]:
    return [
        {
            "id": "stig.input.artifacts",
            "level": "L0",
            "expected": "all required local STIG input artifacts exist and are non-empty",
            "status": inputs[0],
            "observed": inputs[1],
        },
        {
            "id": "stig.tool.checkov",
            "level": "L0",
            "expected": "checkov binary is available locally",
            "status": checkov[0],
            "observed": checkov[1],
        },
        {
            "id": "stig.tool.trivy",
            "level": "L0",
            "expected": "trivy binary is available locally",
            "status": trivy[0],
            "observed": trivy[1],
        },
        {
            "id": "stig.tool.kube-bench",
            "level": "L0",
            "expected": "kube-bench binary is available locally",
            "status": kube_bench[0],
            "observed": kube_bench[1],
        },
        {
            "id": "stig.scan.fips-mode",
            "level": "L1",
            "expected": "STIG scan observed on a FIPS-mode cluster",
            "status": "not_observed",
            "observed": None,
            "reason": "No FIPS cluster, fips=1 host, or FIPS-mode STIG scan artifact was observed.",
        },
        {
            "id": "stig.findings.fips-related",
            "level": "L1",
            "expected": "FIPS-related STIG findings observed and evaluated",
            "status": "not_observed",
            "observed": None,
            "reason": "No FIPS-mode STIG findings were produced in this slice.",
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
    parser.add_argument(
        "--root",
        type=Path,
        default=Path(__file__).resolve().parent.parent,
        help="repository root containing the STIG input artifacts",
    )
    parser.add_argument("--output", required=True, type=Path, help="JSON report path")
    parser.add_argument(
        "--path-dir",
        type=Path,
        help="optional PATH directory used only for scanner availability checks",
    )
    args = parser.parse_args(argv)

    path_dir = args.path_dir
    inputs = inspect_inputs(args.root)
    checkov = tool_status("checkov", path_dir)
    trivy = tool_status("trivy", path_dir)
    kube_bench = tool_status("kube-bench", path_dir)
    report = build_report(build_checks(inputs, checkov, trivy, kube_bench))

    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    return 1 if report["summary"]["fail"] else 0


if __name__ == "__main__":
    sys.exit(main())
