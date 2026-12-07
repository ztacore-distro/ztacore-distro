# CAVP Input Readiness

## Purpose

FP-18 calls for NIST CAVP vectors to run in CI. This runbook records only whether the *inputs* for that work exist: a vetted vector manifest and an executable `acvp` harness. It produces no test outcomes. For the ordered operator path, see the [FIPS deployment guide](../operations/fips-deployment-guide.md).

## Current state

This repository has no vetted CAVP vector set and no `acvp` harness, and GitHub Actions is blocked by an account billing/spending-limit issue. At present no CAVP results are claimed or produced here. A `pass` from the readiness check describes input readiness only; it does not mean vectors were executed or that a lab validated the system.

## Readiness check

```bash
python3 scripts/fips-cavp-readiness-check.py --manifest config/fips-cavp-manifest.json --output dist/fips-cavp-readiness.json
```

The report contains two input checks:

| Check | `pass` means |
|-------|--------------|
| `cavp.inputs.vector-manifest` | The manifest is valid, marked vetted, and lists at least one vector set |
| `cavp.inputs.acvp-harness` | An executable harness path was supplied and found |
| `cavp.results` | Always `not_observed`: no CAVP vectors were executed |

| Status | Meaning |
|--------|---------|
| `pass` | The input named by the check is present and structured as expected |
| `fail` | The input was read and is invalid |
| `unknown` | The input exists but lacks vetted provenance or vector sets |
| `not_observed` | No input was available to inspect |
| `not_applicable` | The check does not apply to this surface |

`unknown` and `not_observed` are never upgraded to `pass`. No check reports a CAVP outcome.

## Limitations

- FP-18 remains in progress: no vector set, no harness, and no usable CI run exist here.
- FP-20 third-party quote and FP-21 Iron Bank FIPS variants remain blocked by FP-18.
- No lab engagement, certificate, or full-system FIPS claim is made.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
