# Customer FIPS Evidence Package Readiness — Design

**Date:** 2026-11-28
**Tracker row:** FP-28 (customer FIPS evidence package)

## Intent

FP-28 calls for a customer-facing PDF package containing configuration, CAVP results, a STIG report, and OSCAL evidence. This repository has no CAVP results, no FIPS-mode STIG report, and no package PDF. This slice adds a read-only inventory of the evidence artifacts that do exist, and explicitly records the missing ones as `not_observed` so the package is never presented as ready.

## Goals

- Publish `scripts/fips-evidence-package-check.py`: checks known `dist/fips-*.json` artifacts for presence and valid JSON, and emits always-`not_observed` checks for CAVP results, a FIPS-mode STIG scan, and a customer PDF.
- Publish `scripts/test-fips-evidence-package-check.py`: empty directory, valid artifact, malformed/empty artifact, always-not-observed guards, runbook anti-overclaim guards, and report shape.
- Publish `docs/development/fips-evidence-package.md`: states the package is incomplete, lists what is and is not available, and includes the verbatim disclaimer.
- Wire the guard into `make test-fips-scripts`, add `make fips-evidence-package`, link from the deployment guide, and set FP-28 `In Progress` with explicit blockers.

## Non-goals / anti-goals

- No PDF generation, no package assembly, and no claim that a complete package exists.
- No CAVP result, STIG result, lab, or system-FIPS claim.
- No change to the FIPS build, native Go module, or standard build path.

## Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; `unknown`/`not_observed` never upgraded to `pass`.
- Verbatim disclaimer in report and runbook: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Artifact checks describe only presence and JSON validity; no check reports a test outcome.
- Only repo-local commands and paths may be shown as runnable.

## Approaches

1. **Assemble the customer PDF** — impossible here: CAVP results and a FIPS-mode STIG report do not exist, and CI cannot run.
2. **Read-only package inventory + honest runbook + tracker blocker** (chosen) — makes the gap machine-visible without claiming package completeness.
3. **Docs only** — cheaper, but no executable guard against a future overclaim.

## Builder latitude

Artifact list order and exact check IDs are the builder's calls as long as missing artifacts stay `not_observed`, the three result-style checks stay `not_observed`, and no readiness claim is emitted.
