#!/usr/bin/env python3
"""Inspect local STIG readiness inputs without making scan or FIPS claims."""

from __future__ import annotations

import shutil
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
