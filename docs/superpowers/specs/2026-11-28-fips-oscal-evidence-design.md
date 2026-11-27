# FIPS OSCAL Evidence Wiring — Design

**Date:** 2026-11-28
**Tracker row:** FP-27 (OSCAL evidence in FIPS mode)

## Intent

FP-27 acceptance asks for `ztactl evidence` output that is valid OSCAL 1.1.3 and includes FIPS evidence. Today the CLI policy-evidence command has no FIPS input, the FIPS fragment generator is a separate subcommand, and four generators still write `oscal-version: 1.1.2`. This slice wires the FIPS fragment into `ztactl evidence` additively, aligns version fields to 1.1.3, and adds a read-only validator that fails on status overclaims.

## Goals

- Add `ztactl evidence --fips-input <fips-evidence.json>` that merges the FIPS OSCAL fragment into the policy component-definition without upgrading any status.
- Align `oscal-version` to `1.1.3` in `ztactl` policy evidence, the FIPS fragment generator, the Python converter, and the policy-evidence-collector generator, with tests updated.
- Add `scripts/fips-oscal-check.py` and tests: shape/version/disclaimer/status-vocabulary/no-overclaim checks, with the standard report vocabulary.
- Add a runbook, wire the guard into `make test-fips-scripts`, and update FP-27 notes while keeping the row `In Progress` (full live FIPS-stack validation remains pending).

## Non-goals / anti-goals

- No claim of full OSCAL 1.1.3 schema validation (no schema is bundled); the version field is aligned and structure is checked only.
- No cluster deployment, live `ztactl evidence` run against a FIPS stack, CAVP result, or lab claim.
- No change to the native Go FIPS build or standard build path.

## Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Merge is additive: existing policy components/props are preserved; FIPS components/props are appended verbatim.
- Invalid or out-of-vocabulary statuses fail the merge; no silent coercion.

## Approaches

1. **Full collector rewrite / live FIPS evidence run** — out of scope: needs a deployed FIPS stack and cluster observation.
2. **CLI merge + version alignment + read-only validator** (chosen) — closes the local wiring gap and makes overclaims fail loudly.
3. **Docs only** — no executable guard, leaves the CLI gap open.

## Builder latitude

Exact prop names, temp-file vs in-memory implementation, and check IDs are the builder's calls as long as the merge is additive, statuses are preserved, and the validator rejects overclaims.
