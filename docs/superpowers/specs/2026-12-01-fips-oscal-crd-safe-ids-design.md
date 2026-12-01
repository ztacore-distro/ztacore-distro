# FIPS OSCAL CRD-Safe ID Design

## Intent

FP-27 asks for OSCAL evidence in FIPS mode. `ztactl evidence --fips-input` already merges a FIPS OSCAL fragment additively, but check IDs are copied directly into OSCAL property names as `check:<id>:status`. An ID containing spaces, slashes, colons, leading punctuation, or excessive length could produce a property name that is unsafe for Kubernetes CRD-style ingestion. This slice adds a local Go validation gate before the merge. It is an input-safety gate, not CRD schema validation or live FIPS evidence.

## Goals

- Reject FIPS evidence check IDs that are empty, longer than 128 characters, or outside `[A-Za-z0-9][A-Za-z0-9._-]*`.
- Apply the gate inside `validateFipsEvidenceStatuses`, so every `mergeFipsEvidenceIntoOscal` caller is covered.
- Preserve all existing status vocabulary behavior: `unknown` and `not_observed` are never upgraded.
- Document the gate and its boundaries in the OSCAL runbook; leave FP-27 `In Progress` with a note only.

## Non-goals / anti-goals

- No claim that the merged document is CRD-schema-valid or ingestible by a live cluster.
- No live FIPS-stack evidence, mTLS, CAVP, lab, certificate, or complete-system FIPS claim.
- No upstream component marked FIPS-compliant without vetted attestation.
- No rewrite or sanitization of IDs; malformed input is rejected, not hidden.

## Constraints

- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go floor `1.26.12`; no `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- Use only the Go standard library (`regexp`).
- Existing OSCAL version stays `1.1.3`; existing status vocabulary stays exactly `pass|fail|unknown|not_observed|not_applicable`.
- Source files are not mutated by validation; the merge writes only its requested output.

## Approaches

1. **Go validation gate in the merge path (chosen).** Validate check IDs in `validateFipsEvidenceStatuses` before OSCAL props are built. Cost: inputs that previously produced odd prop names now fail early.
2. **Python pre-check wrapper (rejected).** It would duplicate logic outside the CLI and could be bypassed by direct `ztactl` use.
3. **Sanitize IDs in `fipsOscalBytes` (rejected).** Rewriting IDs would hide malformed evidence and break traceability back to the source check.
4. **Full CRD schema validation (deferred).** No in-repo CRD-safe schema contract exists, and no live cluster is available; claiming it would overreach.

## Decisions

- Files: `cli/ztactl/cmd/ztactl/fips_evidence_merge.go`, `cli/ztactl/cmd/ztactl/fips_evidence_merge_test.go`, `docs/development/fips-oscal-evidence.md`, and `engineering/P0_SPRINT_TRACKER.xlsx.md`.
- Rule: a check ID must be non-empty, at most 128 characters, and fully match `^[A-Za-z0-9][A-Za-z0-9._-]*$`.
- Error text must name the offending ID and state that it is not CRD-safe.
- The runbook states that the gate covers ID shape only; live FIPS-stack evidence and full CRD-safe ingestion remain `not_observed`/pending.
- FP-27 remains `In Progress`; the tracker receives a note only.

## What's left to the builder

TDD implementation of the Go validation and tests, runbook/tracker note, fresh verification, fresh-eyes review, and the established push/merge flow.
