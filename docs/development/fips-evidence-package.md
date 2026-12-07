# Customer FIPS Evidence Package Readiness

## Purpose

FP-28 calls for a customer-facing PDF with configuration, CAVP results, a STIG report, and OSCAL evidence. This runbook records which evidence artifacts exist in this repository and which do not. It does not assemble or publish a package. See the [FIPS evidence package manifest](fips-evidence-package-manifest.md), [FIPS deployment guide](../operations/fips-deployment-guide.md), and [CAVP input readiness](fips-cavp-readiness.md) for the related ordered paths.

## Current state

Build and evidence artifacts can be generated locally, but no CAVP results, no FIPS-mode STIG scan report, and no customer PDF exist here. At present no CAVP results are claimed or produced here. GitHub Actions remains blocked by an account billing/spending-limit issue, so CI-generated artifacts cannot be confirmed from a green run.

## Inventory check

```bash
make fips-evidence-package
```

This writes `dist/fips-evidence-package.json`. The report contains:

| Check | Meaning |
|-------|---------|
| `package.artifact.<name>` | `pass` when the named `dist/fips-*.json` artifact exists and contains valid JSON; `fail` when it exists but is empty or malformed; `not_observed` when it is missing |
| `package.cavp-results` | Always `not_observed`: no CAVP results were produced in this repository |
| `package.stig-fips-scan` | Always `not_observed`: no FIPS-mode STIG scan artifact exists |
| `package.customer-pdf` | Always `not_observed`: no customer PDF was assembled |
| `package.assembly` | Always `not_observed`: no customer package was assembled or published |

| Status | Meaning |
|--------|---------|
| `pass` | The named artifact was observed as expected; its contents are not interpreted |
| `fail` | The artifact was read and is empty or malformed |
| `unknown` | The artifact could not be verified |
| `not_observed` | No observation was available |
| `not_applicable` | The check does not apply to this surface |

`unknown` and `not_observed` are never upgraded to `pass`. A `pass` on an artifact is a presence check, not a test result or an approval of the package.

## Limitations

- FP-28 remains in progress; FP-26 FIPS-mode STIG scan and FP-27 full OSCAL integration are still pending. See [STIG scan readiness](fips-stig-scan-readiness.md) for the local inputs-only check; no FIPS-mode scan artifact is claimed.
- No lab engagement, certificate, or full-system FIPS claim is made.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.
- Nothing is packaged, published, or submitted to a customer or lab.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
