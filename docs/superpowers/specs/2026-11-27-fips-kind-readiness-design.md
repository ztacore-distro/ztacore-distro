# FIPS Kind Readiness — Design

**Date:** 2026-11-27
**Tracker row:** FP-22 (FIPS kind cluster setup, `fips=1` kernel)

## Intent

FP-19 points operators at a `kind` smoke profile, but nothing yet records whether the kernel precondition for a FIPS profile is actually met. `kind` node containers share the host kernel: no node image can supply `fips=1`. This slice adds a read-only readiness check and an honest runbook so FP-22 can be advanced without claiming a FIPS-capable cluster.

## Goals

- Publish `scripts/fips-kind-readiness-check.py`: reads a kernel command line (default `/proc/cmdline`, overridable for tests) and emits a one-check JSON report using `pass|fail|unknown|not_observed|not_applicable`; exits nonzero only on `fail`.
- Publish `docs/operations/fips-kind-cluster.md`: explains the shared-host-kernel constraint, the read-only check, and why image pulls stay `not_observed` until a real cluster exists.
- Guard the behavior with `scripts/test-fips-kind-readiness-check.py` (missing file → `not_observed`, file without `fips=1` → `fail`, file with `fips=1` → `pass`, report shape, and runbook anti-overclaim assertions).
- Wire the guard into `make test-fips-scripts`, link the runbook from the deployment guide and runtime runbook, and move FP-22 to `In Progress` with the unmet host-kernel blocker explicitly recorded.

## Non-goals / anti-goals

- No claim that a kind node image or this config provides `fips=1`; no system-FIPS claim.
- No host mutation, no kernel boot, no cluster creation, no image pulls, and no `make deploy-fips` target.
- No CAVP results and no change to FP-18/FP-20/FP-21 statuses.
- No change to the standard, non-FIPS build or chart values.

## Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer in both the checker report and the runbook: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go floor `1.26.12`; no forbidden crypto settings.
- Only commands that exist in the repo may be shown as runnable; pending work labeled pending.

## Approaches

1. **Config + actual cluster run** — impossible here: the host kernel has no `fips=1` and kind cannot boot its own kernel, so any `pass` would be false.
2. **Readiness checker + runbook + tracker `In Progress`** (chosen) — advances FP-22 with executable preconditions and explicit `not_observed` surfaces; honest in this environment.
3. **Docs only** — cheaper, but leaves no executable check for the precondition and invites an unverified `pass` later.

## Builder latitude

Exact JSON field names, check ID, and section order are the builder's calls as long as the status semantics, disclaimer, and no-overclaim assertions hold.
