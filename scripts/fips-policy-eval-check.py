#!/usr/bin/env python3
"""Observe local Cedar/Rego policy tests without making cluster or FIPS claims."""

from __future__ import annotations

import argparse
import json
import re
import shutil
import subprocess
import sys
from pathlib import Path

DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")

OPA_SUMMARY = re.compile(r"(PASS|FAIL): (\d+)/(\d+)")
CARGO_SUMMARY = re.compile(
    r"test result: (ok|FAILED)\. (\d+) passed; (\d+) failed[^\n]*", re.MULTILINE
)


def parse_opa_summary(text: str) -> tuple[int, int, str] | None:
    matches = OPA_SUMMARY.findall(text)
    if not matches:
        return None
    kind, passed_text, total_text = matches[-1]
    passed, total = int(passed_text), int(total_text)
    return passed, max(total - passed, 0), f"{kind}: {passed}/{total}"


def parse_cargo_summary(text: str) -> tuple[int, int, str] | None:
    matches = list(CARGO_SUMMARY.finditer(text))
    if not matches:
        return None
    passed = sum(int(match.group(2)) for match in matches)
    failed = sum(int(match.group(3)) for match in matches)
    summary = " | ".join(match.group(0) for match in matches)
    return passed, failed, summary


def suite_status(
    exit_code: int | None, parsed: tuple[int, int, str] | None, suite: str
) -> tuple[str, dict]:
    observed = {
        "suite": suite,
        "exitCode": exit_code,
        "passed": None,
        "failed": None,
        "summary": "",
    }
    if exit_code is None:
        observed["reason"] = "tool unavailable"
        return "not_observed", observed
    if parsed is None:
        return "unknown", observed
    passed, failed, summary = parsed
    observed.update(passed=passed, failed=failed, summary=summary)
    if exit_code != 0 or failed > 0:
        return "fail", observed
    if passed <= 0:
        return "not_observed", observed
    return "pass", observed


def inspect_inputs(root: Path) -> tuple[str, dict]:
    cedar_files = sorted((root / "policies" / "cedar" / "policies").glob("*.cedar"))
    rego_files = sorted((root / "policies" / "rego" / "policies").glob("*.rego"))
    observed = {
        "cedarFiles": [path.relative_to(root).as_posix() for path in cedar_files],
        "regoFiles": [path.relative_to(root).as_posix() for path in rego_files],
    }
    if not cedar_files or not rego_files:
        observed["reason"] = "at least one Cedar or Rego policy file is missing"
        return "not_observed", observed
    if any(path.stat().st_size == 0 for path in cedar_files + rego_files):
        observed["reason"] = "at least one policy file is empty"
        return "fail", observed
    return "pass", observed


def build_checks(
    inputs: tuple[str, dict], cedar: tuple[str, dict], rego: tuple[str, dict]
) -> list[dict]:
    checks = [
        {
            "id": "policy.eval.inputs",
            "level": "L0",
            "expected": "Cedar and Rego policy files exist and are non-empty",
            "observed": inputs[1],
            "status": inputs[0],
        },
        {
            "id": "policy.eval.cedar-local",
            "level": "L0",
            "expected": "local Cedar evaluator tests pass with at least one test",
            "observed": cedar[1],
            "status": cedar[0],
        },
        {
            "id": "policy.eval.rego-local",
            "level": "L0",
            "expected": "local OPA Rego unit tests pass with at least one test",
            "observed": rego[1],
            "status": rego[0],
        },
        {
            "id": "policy.eval.gatekeeper-admission",
            "level": "L1",
            "expected": "live Gatekeeper admission decision observed",
            "observed": None,
            "status": "not_observed",
            "reason": "No Gatekeeper webhook or admission decision was observed in this slice.",
        },
        {
            "id": "policy.eval.fips-cluster",
            "level": "L1",
            "expected": "policy evaluation observed on a FIPS-mode cluster",
            "observed": None,
            "status": "not_observed",
            "reason": "No FIPS cluster or fips=1 host observation was available.",
        },
        {
            "id": "policy.eval.cedar-crypto-capability",
            "level": "L1",
            "expected": "vetted vendor FIPS validation of the aws-lc-rs module",
            "observed": None,
            "status": "unknown",
            "reason": "No vendor attestation for the aws-lc-rs FIPS module; capability not claimed.",
        },
    ]
    return checks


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


def run_suite(
    root: Path,
    executable: str,
    args: list[str],
    parser,
    path_dir: Path | None = None,
) -> tuple[str, dict]:
    found = shutil.which(executable, path=str(path_dir) if path_dir else None)
    if not found:
        return "not_observed", {"suite": executable, "reason": "tool unavailable"}
    try:
        proc = subprocess.run(
            [found, *args],
            cwd=root,
            capture_output=True,
            text=True,
            check=False,
        )
    except OSError:
        return "not_observed", {"suite": executable, "reason": "tool unavailable"}
    output = f"{proc.stdout}\n{proc.stderr}".strip()
    return suite_status(proc.returncode, parser(output), executable)


def main(argv=None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--root",
        type=Path,
        default=Path(__file__).resolve().parent.parent,
        help="repository root used as the working directory for local suites",
    )
    parser.add_argument("--output", required=True, type=Path, help="JSON report path")
    parser.add_argument("--skip-cedar", action="store_true", help="skip the Cargo suite")
    parser.add_argument("--skip-rego", action="store_true", help="skip the OPA suite")
    args = parser.parse_args(argv)

    cedar = (
        ("not_observed", {"suite": "cargo", "reason": "skipped"})
        if args.skip_cedar
        else run_suite(
            args.root,
            "cargo",
            ["test", "--manifest-path", "cedar-evaluator/Cargo.toml"],
            parse_cargo_summary,
        )
    )
    rego = (
        ("not_observed", {"suite": "opa", "reason": "skipped"})
        if args.skip_rego
        else run_suite(args.root, "opa", ["test", "policies/rego/", "-v"], parse_opa_summary)
    )

    inputs = inspect_inputs(args.root)
    report = build_report(build_checks(inputs, cedar, rego))
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    return 1 if report["summary"]["fail"] else 0


if __name__ == "__main__":
    sys.exit(main())
