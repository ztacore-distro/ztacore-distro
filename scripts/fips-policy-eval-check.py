#!/usr/bin/env python3
"""Observe local Cedar/Rego policy tests without making cluster or FIPS claims."""

from __future__ import annotations

import re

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


def build_checks(
    cedar: tuple[str, dict], rego: tuple[str, dict]
) -> list[dict]:
    checks = [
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


if __name__ == "__main__":
    print("Use --output via the CLI in the next task.", file=__import__("sys").stderr)
    raise SystemExit(2)
