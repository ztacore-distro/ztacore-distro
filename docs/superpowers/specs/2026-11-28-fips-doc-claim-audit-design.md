# FIPS Documentation Claim Audit — Design

**Date:** 2026-11-28
**Tracker row:** FP-30 (Docs FIPS status update), readiness-only

## Intent

The FIPS tracker depends on honest, evidence-only status reporting, but nothing currently guards the user-facing documentation surface. Recon found three stale `GOEXPERIMENT=boringcrypto` prescriptions in `docs/architecture/ironbank-base-image-decisions.md` that contradict the native-Go-FIPS decision (FP-02). This slice adds a read-only audit of docs/README claims and crypto-guidance drift, fixes the stale arch doc, and emits the standard five-status report. It does not update docs to a FIPS GA status, because that status has not been achieved.

## Goals

- Add `scripts/fips-doc-claim-check.py`: scans a bounded set of user-facing Markdown (README plus `docs/` excluding `docs/superpowers/`) for forbidden overclaim phrases and deprecated crypto guidance; checks that FIPS runbooks carry the verbatim disclaimer and use the allowed status vocabulary.
- Add Python tests covering clean docs, overclaim detection, stale boringcrypto detection, missing disclaimers, status vocabulary, report shape, and runbook guards.
- Fix `docs/architecture/ironbank-base-image-decisions.md` so its FIPS guidance matches the native Go FIPS decision; leave its Iron Bank `[CONFIRM]` placeholders and non-FIPS decisions untouched.
- Wire the checker into `make test-fips-scripts`; add a runbook; update only the FP-30 tracker note while keeping the row `Not Started` (GA status still depends on FP-28).

## Non-goals / anti-goals

- No FIPS GA, certification, CAVP, lab, full-system, or cluster-readiness claim.
- No blanket "boringcrypto never mentioned" rule: files that *prohibit* it (for example `docs/development/fips-build.md`) remain valid. The checker targets prescriptive stale guidance, using narrow phrase patterns rather than a bare word ban, and a documented allowlist for prohibition contexts.
- No rewriting of unrelated architecture or Iron Bank decisions.

## Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Exit 1 only when a check is `fail`; `unknown` and `not_observed` never fail the guard.
- Read-only: the checker writes only its JSON report.

## Approaches

1. **Full docs rewrite to FIPS GA status** — rejected: no GA status exists; would overclaim and contradict FP-28.
2. **Read-only claim/drift audit + targeted arch-doc fix** (chosen) — closes a real honesty gap locally without touching cluster/lab evidence.
3. **Rely on existing per-runbook claim guards** — rejected: they cover individual runbooks, not the broader docs surface where the stale guidance lives.

## Builder latitude

Exact check IDs, phrase patterns, and which files count as "FIPS runbooks" are the builder's calls, provided the checker distinguishes prohibition from prescription and does not fail on honest negative statements.
