# FIPS Policy-Eval Readiness Design

## Intent

FP-25 asks for Cedar + Gatekeeper policy-evaluation verification in FIPS mode. This slice records only what can be observed locally: Cedar evaluator tests and Rego unit tests. It produces an evidence-shaped JSON report while leaving Gatekeeper admission and FIPS-cluster observation explicitly unobserved. It is a readiness artifact, not FP-25 acceptance.

## Goals

- Emit a JSON report whose checks use exactly `pass|fail|unknown|not_observed|not_applicable`.
- Mark local Cedar and Rego suites `pass` only when a tool ran, a summary was parsed, at least one test passed, and no failures occurred.
- Keep Gatekeeper admission and FIPS-cluster policy evaluation `not_observed`; keep aws-lc-rs FIPS capability `unknown` without vendor attestation.
- Carry the verbatim disclaimer in the script and runbook.
- Leave FP-25 `Not Started` and add only a tracker note.

## Non-goals / anti-goals

- No claim that Gatekeeper admitted or denied a request, that a FIPS cluster exists, that mTLS used FIPS ciphers, or that policies enforce in production.
- No CAVP result, lab validation, certificate, or full-system FIPS claim.
- No upstream component marked FIPS-compliant without vetted attestation.
- No change to the standard non-FIPS path and no shipped `fipsmodule.cnf` or host mutation.

## Constraints

- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go >= 1.26.12. No `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- `opa` and `cargo` are installed locally; `make test-conformance` already invokes both. The checker must not duplicate that work inside `make test-fips-scripts`.
- Source files are not mutated; the script writes only its JSON output path.

## Approaches

1. **Local evidence producer + checker (chosen).** One Python script runs the two local suites, parses their summaries, and emits a status report with explicit boundaries. It reuses installed tools and existing tests, and makes the limits visible in the same artifact. Cost: local unit-test results are not admission-control evidence.
2. **Input-only checker (rejected).** Would mirror the CAVP readiness pattern and require callers to pre-generate report files. It would add no new observation and would leave FP-25 entirely dependent on manual inputs.
3. **Extend `fips-evidence-report.py` (rejected).** That shared aggregator is broad; adding process execution there raises regression risk and couples local test runs to build inventory. A separate checker matches prior bounded slices.
4. **FP-26 FIPS-mode STIG readiness (deferred).** It overlaps `fips-evidence-package-check.py` and cannot observe a FIPS-mode scan without a FIPS cluster.

## Decisions

- Files: `scripts/fips-policy-eval-check.py`, `scripts/test-fips-policy-eval-check.py`, `docs/development/fips-policy-eval-readiness.md`, `Makefile`, `engineering/P0_SPRINT_TRACKER.xlsx.md`, and a link from the FIPS deployment guide.
- Status mapping: missing tool -> `not_observed`; zero tests -> `not_observed`; unparseable output -> `unknown`; nonzero exit or reported failures -> `fail`; parsed `passed > 0` and `failed == 0` with exit 0 -> `pass`.
- Constant boundary checks: Gatekeeper admission `not_observed`, FIPS-cluster eval `not_observed`, Cedar crypto capability `unknown`.
- Exit code is 1 only when any check is `fail`; `unknown` and `not_observed` are never upgraded to `pass` and never break the build.

## What's left to the builder

TDD implementation of the checker and tests, runbook and Make wiring, tracker note, fresh verification, fresh-eyes review, and the established push/merge flow.
