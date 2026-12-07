# FIPS Certification Readiness

## Purpose

This runbook summarizes the gated path from the current readiness-evidence state to a third-party FIPS 140-3 validation engagement. It does not certify the system, claim CAVP results, lab validation, or a complete-system FIPS claim. See the [certification readiness design](../superpowers/specs/2026-12-08-fips-certification-readiness-design.md) and [progress summary](fips-progress.md).

## Gates

| Gate | Status | Owner | Blocker |
|------|--------|-------|---------|
| 1. CI green runs | Blocked | DevOps | GitHub Actions account billing/spending limit |
| 2. Live FIPS cluster | Not started | DevOps | No FIPS-enabled kind or customer cluster |
| 3. Vendor attestation | Not started | SecEng | Cilium and Gatekeeper FIPS statements |
| 4. CAVP vector set and harness | Not started | SecEng | Vetted manifest and executable `acvp` harness |
| 5. FIPS-mode STIG scan | Not started | SecEng | No FIPS-mode scan performed |
| 6. mTLS/TLS observation | Not started | SecEng | No live negotiation evidence |
| 7. Operator and ztactl runtime markers | Not started | Backend | No live runtime observation |
| 8. Evidence package assembly | Not started | SecEng | Required artifacts absent |
| 9. Lab engagement Go/No-Go | No-Go | Leadership | Gates 1–8 incomplete |
| 10. GA release | Not started | Leadership | Completed validation or customer acceptance |

## Current status

All gates are open or blocked. No certification claim is made. FP-29 remains No-Go.

## Boundaries

- No FIPS 140-3 certification, CAVP result, lab validation, certificate, or complete-system FIPS claim.
- No upstream component marked FIPS-compliant without vetted vendor attestation.
- `unknown` and `not_observed` are never upgraded to `pass`.

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
