# FIPS OSCAL Standalone ID Gate Design

## Intent

The FP-27 CRD-safe ID gate currently protects `ztactl evidence --fips-input`, but review found two ungated producers: `ztactl evidence fips generate` (which also silently rewrites an empty ID to `check`) and `scripts/fips-evidence-to-oscal.py` used by `make fips-evidence-oscal`. This slice closes that gap with one shared rule across all three paths. It is an input-safety gate only; it is not CRD schema validation, live cluster ingestion, or live FIPS evidence.

## Goals

- Apply the existing ID rule (`non-empty`, `<=128` bytes/characters, `^[A-Za-z0-9][A-Za-z0-9._-]*$`) to `fipsOscalBytes`, so standalone `ztactl evidence fips generate` rejects before building OSCAL props.
- Remove the silent empty-ID rewrite to `check` in `fipsOscalBytes`.
- Apply the same rule in `scripts/fips-evidence-to-oscal.py`, rejecting before writing output.
- Keep status vocabulary verbatim: `unknown`/`not_observed` are never upgraded.
- Document that all three OSCAL paths now reject malformed IDs while FP-27 remains `In Progress`.

## Non-goals / anti-goals

- No CRD schema validation, live cluster ingestion, or full OSCAL conformance claim.
- No live FIPS-stack evidence, mTLS, CAVP, lab engagement, certificate, or complete-system FIPS claim.
- No upstream component marked FIPS-compliant without vetted vendor attestation.
- No sanitization, truncation, trimming, or rewriting of IDs.

## Constraints

- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go floor `1.26.12`; no `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- Go side uses only the existing stdlib `regexp` validator already introduced in `fips_evidence_merge.go`.
- Python side uses only stdlib (`re`, `sys`).
- OSCAL version stays `1.1.3`; status vocabulary stays exactly `pass|fail|unknown|not_observed|not_applicable`.
- Error text must name the offending ID and state that it is not CRD-safe.
- Rejection must occur before output is written; source evidence files are not mutated.

## Approaches

1. **Go gate inside `fipsOscalBytes` plus Python parity (chosen).** One rule covers merge, standalone CLI, and Python converter. Cost: merge path validates twice (harmless read-only duplication).
2. **Gate only `generateFipsOscal` (rejected).** Leaves `make fips-evidence-oscal` able to emit unsafe props.
3. **Sanitize all IDs at emission (rejected).** Hides malformed evidence and breaks traceability.
4. **Full CRD schema validation (deferred).** No in-repo schema contract and no live cluster; claiming it would overreach.

## Decisions

- Files: `cli/ztactl/cmd/ztactl/fips_evidence_oscal.go`, `cli/ztactl/cmd/ztactl/fips_evidence_oscal_test.go`, `scripts/fips-evidence-to-oscal.py`, `scripts/test-fips-evidence-to-oscal.py`, `docs/development/fips-oscal-evidence.md`, `engineering/P0_SPRINT_TRACKER.xlsx.md`.
- Go: call `validateFipsEvidenceStatuses(inputPath)` at the start of `fipsOscalBytes`; delete `if cid == "" { cid = "check" }`.
- Python: validate each `checks[].id` with `re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", cid)` plus `len(cid) <= 128`; raise/return error before writing.
- Tests: standalone Go and Python rejection of empty/overlong/slash/colon/space/leading-punctuation IDs, valid boundary acceptance, and no output on rejection.
- Runbook states the gate covers three OSCAL paths and only ID shape; FP-27 stays `In Progress` with a note-only tracker update.

## What's left to the builder

TDD implementation, runbook/tracker note, fresh verification, fresh-eyes review, and the established push/merge flow.
