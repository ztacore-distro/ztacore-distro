# CAVP Input Readiness — Design

**Date:** 2026-11-28
**Tracker row:** FP-18 (NIST CAVP test automation in CI)

## Intent

FP-18 asks CI to run CAVP vectors and pass. This repository has no CAVP vector set, no `acvp` harness, and GitHub Actions is blocked by an account billing limit. This slice adds a read-only readiness check for the *inputs* only, so the gap is machine-visible without ever claiming a CAVP result.

## Goals

- Publish `scripts/fips-cavp-readiness-check.py`: reports manifest and harness presence using `pass|fail|unknown|not_observed|not_applicable`; never emits a check about CAVP test outcomes.
- Publish `scripts/test-fips-cavp-readiness-check.py`: missing manifest → `not_observed`, malformed manifest → `fail`, unvetted/empty manifest → `unknown`, vetted manifest with vectors → `pass` for **input readiness only**, harness path present and executable → `pass`, plus report-shape and no-result-claim guards.
- Publish `docs/development/fips-cavp-readiness.md`: states no vectors/harness exist, CI remains blocked, and FP-18 stays in progress; includes the verbatim disclaimer.
- Wire the guard into `make test-fips-scripts`; link from the deployment guide; set FP-18 `In Progress` with explicit blockers.

## Non-goals / anti-goals

- No CAVP vector execution and no claim that CAVP vectors or tests pass.
- No lab engagement, certificate, or system-FIPS claim.
- No change to FP-20/FP-21 statuses or the standard/native-Go FIPS build path.
- No host or CI mutation; no attempt to work around the Actions billing block.

## Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; `unknown`/`not_observed` never upgraded to `pass`.
- Verbatim disclaimer in checker report and runbook: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Check IDs must name inputs (`cavp.inputs.*`), never results.
- Native Go FIPS only; no forbidden crypto settings in scripts or docs.

## Approaches

1. **Add real CAVP vectors and run them** — impossible here: no vetted vector set or harness exists, and CI cannot run; any `pass` would be false.
2. **Input readiness checker + honest runbook + tracker blocker** (chosen) — makes the blocker machine-visible while keeping result statuses unclaimed.
3. **Docs only** — cheaper, but leaves no executable guard against a future unverified `pass`.

## Builder latitude

Manifest field names, exact check IDs, and section order are the builder's calls as long as inputs-only semantics, status rules, and no-result-claim guards hold.
