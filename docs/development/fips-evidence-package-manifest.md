# FIPS Evidence Package Manifest

## Purpose

FP-28 calls for a customer-facing FIPS evidence package. This manifest records the evidence artifacts that such a package would reference, their current observed status in this repository, and the blockers that prevent assembly. It does not assemble, publish, or submit a package. For the read-only inventory, see [Customer FIPS Evidence Package Readiness](fips-evidence-package.md).

## Required and observed artifacts

| Artifact | Source / producer | Current status | Notes |
|----------|-------------------|----------------|-------|
| `dist/fips-build-report.json` | `make fips-build-report` | Not observed unless generated locally | Build and toolchain evidence |
| `dist/fips-image-inventory.json` | `make fips-image-inventory` | Not observed unless generated locally | Image inventory and provenance observations |
| `dist/fips-evidence.json` | `make fips-evidence-report` | Not observed unless generated locally | Merged machine-readable FIPS evidence |
| `dist/fips-evidence.oscal.json` | `make fips-evidence-oscal` | Not observed unless generated locally | OSCAL component-definition fragment |
| `dist/fips-host-config-check.json` | `python3 scripts/fips-host-config-check.py` | Not observed unless generated locally | Host configuration observations |
| `dist/fips-kind-readiness.json` | `python3 scripts/fips-kind-readiness-check.py` | Not observed unless generated locally | Kind and host readiness observations |
| `dist/fips-cavp-readiness.json` | `python3 scripts/fips-cavp-readiness-check.py` | Not observed unless generated locally | CAVP input readiness only |
| `dist/fips-deploy-plan.json` | `make fips-deploy-plan` | Not observed unless generated locally | Render-only deployment plan |
| `dist/fips-runtime-smoke.json` | `make fips-runtime-smoke` | Not observed unless generated locally | Best-effort runtime smoke |
| `dist/fips-spire-svid-probe.json` | `bash scripts/fips-spire-svid-probe.sh` | Not observed unless generated locally | SPIRE SVID socket probe |
| `dist/fips-tls-probe.json` | `bash scripts/fips-tls-probe.sh` | Not observed unless generated locally | Best-effort TLS probe |
| `dist/fips-stig-scan-readiness.json` | `make fips-stig-scan-readiness` | Not observed unless generated locally | STIG input/tool readiness only |
| `dist/fips-policy-eval.json` | `make fips-policy-eval-check` | Not observed unless generated locally | Local Cedar/Rego policy evidence |
| `dist/fips-mtls-readiness.json` | `make fips-mtls-readiness` | Not observed unless generated locally | mTLS input readiness only |
| `dist/fips-tls-readiness.json` | `make fips-tls-readiness` | Not observed unless generated locally | TLS input readiness only |
| `dist/fips-spire-readiness.json` | `make fips-spire-readiness` | Not observed unless generated locally | SPIRE input readiness only |
| `dist/fips-operator-runtime-readiness.json` | `make fips-operator-runtime-readiness` | Not observed unless generated locally | Operator runtime input readiness only |
| `dist/fips-ztactl-runtime-readiness.json` | `make fips-ztactl-runtime-readiness` | Not observed unless generated locally | ztactl runtime input readiness only |
| `dist/fips-evidence-package.json` | `make fips-evidence-package` | Not observed unless generated locally | Read-only artifact inventory |

## Absent artifacts

| Artifact | Status | Blocker |
|----------|--------|---------|
| CAVP result set | `not_observed` | No vetted vector set or `acvp` harness |
| FIPS-mode STIG scan report | `not_observed` | No FIPS-mode scan performed |
| Customer package PDF | `not_observed` | No package assembled or published |
| Package assembly | `not_observed` | No customer package assembled or published |
| Live FIPS cluster observations | `not_observed` | No FIPS cluster or `fips=1` host observation |

## Boundaries

- This manifest is documentation only; it does not assemble, publish, or submit a package.
- A `pass` on an artifact is a presence and structural check, not a test result or approval.
- `unknown` and `not_observed` are never upgraded to `pass`.
- No CAVP, STIG, mTLS, CAVP, lab, certificate, or complete-system FIPS claim is made.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.