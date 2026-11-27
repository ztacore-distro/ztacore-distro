# FIPS Deployment Guide — Design

**Date:** 2026-11-27
**Tracker row:** FP-19 (FIPS deployment guide)

## Intent

Give an operator one end-to-end path from a clean checkout to FIPS-linked artifacts, evidence, and a documented runtime observation. Today that knowledge is spread across `docs/development/fips-build.md`, `docs/operations/fips-runtime-validation.md`, and `docs/operations/fips-host-configuration.md`; FP-19 asks for a single deployment guide.

## Goals

- Publish `docs/operations/fips-deployment-guide.md` with the ordered phases: prerequisites → build/verify → image inventory → optional host config → deploy → runtime smoke → evidence/OSCAL → interpretation.
- Name the exact commands and artifacts for each phase so an operator can follow it without reading three runbooks first, while linking to them for detail.
- State plainly that NIST CAVP automation (FP-18) is not available yet and that upstream FIPS capability remains `unknown` without vendor attestation.
- Include the verbatim disclaimer and the exact status vocabulary.

## Non-goals / anti-goals

- No CAVP vector execution, lab quote, or certification claim.
- No claim that ZTA Core images, binaries, or the complete system are system-FIPS validated; no system-FIPS claim for the optional host configuration.
- No change to the native Go FIPS path, standard build, or default chart values.
- No new automation; this slice is documentation plus a test that guards the doc's claims.

## Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; `not_observed`/`unknown` are never upgraded to `pass`.
- Verbatim disclaimer: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go floor `1.26.12`; no `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- Every command in the guide must exist in the repo today; pending work is described as pending, not as a runnable step.

## Approaches

1. **Docs only** — cheapest, but nothing stops an overclaim from creeping into the guide.
2. **Guide + claim-guard test** (chosen) — a small Python test asserts the required sections, commands, disclaimer, vocabulary, and absence of overclaim phrases, so the guide stays honest without new runtime automation.
3. **Generated guide assembled from the three runbooks** — avoids duplication but needs a templating step and would obscure the end-to-end narrative; not worth it for one document.

## Builder latitude

Section order, prose, and which commands are shown inline versus linked are the builder's calls, as long as every named command exists, the constraints hold, and the claim-guard test covers the stated goals.
