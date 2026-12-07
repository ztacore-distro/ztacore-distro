# FIPS Release Notes Draft

## Purpose

FP-31 calls for a GA release tag and release notes. This draft records the current FIPS readiness state for a future release. It is documentation only and does not create a tag, publish images, or claim GA or certification.

## Draft release notes

- Native Go FIPS build target uses `GOFIPS140=v1.26.0` with Go floor `1.26.12`.
- No deprecated BoringCrypto experiment, boringcrypto build tags, or shipped GODEBUG fips140 modes are used.
- Build, image, evidence, policy, STIG, TLS, mTLS, SPIRE, operator, and ztactl readiness checkers are available.
- OSCAL evidence generation rejects unsafe check IDs in all three generation paths.
- Read-only readiness reports use `pass`, `fail`, `unknown`, `not_observed`, and `not_applicable`; `unknown` and `not_observed` are never upgraded to `pass`.
- Every FIPS runbook carries the verbatim disclaimer.

## Not claimed

- No FIPS 140-3 certification of the complete system.
- No CAVP results, lab validation, certificate, or full-system FIPS claim.
- No FIPS-mode STIG scan, mTLS observation, or workload-to-workload verification.
- No FIPS cluster, `fips=1` host observation, or live runtime validation.
- No GA status or release tag is created by this draft.

## Blockers before release

- FP-18 CAVP automation remains blocked on a vetted vector set, `acvp` harness, and usable CI.
- FP-28 has no customer evidence package, CAVP result set, or customer PDF.
- FP-29 remains No-Go for third-party lab engagement.
- FP-22 and FP-23 remain pending live cluster observations.
- GitHub Actions remains blocked by an account billing/spending-limit issue.

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.