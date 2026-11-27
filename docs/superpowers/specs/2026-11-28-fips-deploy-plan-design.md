# FIPS Deploy Plan — Design

**Date:** 2026-11-28
**Tracker row:** FP-23 (full stack FIPS deploy)

## Intent

FP-23 requires all pods Ready, mTLS, and policy enforcement, but FP-22's host-kernel precondition is unmet and no FIPS cluster exists. A render-only deploy plan lets operators verify the FIPS Helm profile locally without claiming a deployment happened.

## Goals

- Add `scripts/fips-deploy-plan-check.py`: evaluates a rendered manifest and the FIPS values file, always records cluster state as `not_observed`, and emits the standard JSON report.
- Add `make fips-deploy-plan`: renders `charts/ztacore` with `values-fips.yaml` via `helm template` into `dist/fips-deploy-plan.yaml` and writes `dist/fips-deploy-plan.json`.
- Add `scripts/test-fips-deploy-plan.py`: missing/empty/rendered manifest, values presence, cluster-state guard, report shape, and runbook anti-overclaim tests.
- Add `docs/operations/fips-deploy-plan.md` and link it from the deployment guide; set FP-23 `In Progress` with the FP-22 blocker.

## Non-goals / anti-goals

- No cluster creation, `helm upgrade`, image pulls, pods Ready, mTLS, or policy-enforcement claim.
- No CAVP result, lab, or full-system FIPS claim.
- No change to standard chart values or the native Go FIPS build path.

## Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer in report and runbook: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Check IDs describe render inputs and the unobserved cluster state only; no result-style IDs.
- Only commands present in the repo may be shown as runnable.

## Approaches

1. **Run `make deploy-fips`** — impossible here: no FIPS kernel, no cluster, no target; any Ready/mTLS claim would be false.
2. **Render-only plan with explicit `not_observed` cluster state** (chosen) — verifies the profile locally and keeps integration claims unclaimed.
3. **Docs only** — cheaper, but leaves no executable check that the FIPS overlay renders.

## Builder latitude

Exact check IDs and doc section order are the builder's calls as long as the cluster state is always `not_observed` and no readiness claim is emitted.
