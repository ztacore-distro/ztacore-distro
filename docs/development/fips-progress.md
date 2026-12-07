# FIPS Progress Summary

## Purpose

This summary aligns the public documentation with the current FIPS readiness work. It records completed local readiness and evidence work, in-progress items, and blockers. It does not claim FIPS 140-3 certification, GA status, CAVP results, lab validation, or a complete-system FIPS claim.

## Completed local readiness and evidence surfaces

- Native Go FIPS build target and verification: `GOFIPS140=v1.26.0`, Go floor `1.26.12`.
- Crypto primitive audit and FIPS build/runtime documentation.
- UBI 9 FIPS base image and distroless variants.
- Host configuration and OpenSSL provider documentation and read-only checks.
- FIPS deployment guide and kind cluster readiness checks.
- CAVP input readiness checks.
- Render-only deploy plan.
- Evidence report, OSCAL evidence, and CRD-safe check-ID validation across all three OSCAL paths.
- Customer evidence package inventory and manifest.
- Documentation claim audit.
- Policy-eval, STIG, mTLS, TLS, SPIRE, operator runtime, and ztactl runtime readiness checkers.
- Lab engagement No-Go decision memo.
- Release notes draft without GA claim.

See also [FIPS certification readiness](fips-certification-readiness.md).

## In progress

- SPIRE runtime validation.
- Operator gRPC/runtime validation.
- ztactl runtime validation.
- TLS cipher suite validation.
- mTLS verification.
- Policy evaluation.
- STIG scan readiness.
- OSCAL evidence.
- Customer evidence package.
- Kind cluster and full-stack deploy readiness.

## Blocked

- Cilium and Gatekeeper FIPS capability: vendor attestation.
- CAVP automation: vetted vector set, `acvp` harness, and usable CI.
- Third-party lab engagement and Iron Bank variants: FP-18 and budget.
- Full-stack deploy and mTLS: live FIPS cluster and `fips=1` host observation.
- GA release tag: FP-28 completion and external approvals.

## Boundaries

- `unknown` and `not_observed` are never upgraded to `pass`.
- Readiness checkers are presence and structural checks only.
- No FIPS cluster, CAVP result, lab validation, certificate, or complete-system FIPS claim is made.

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.