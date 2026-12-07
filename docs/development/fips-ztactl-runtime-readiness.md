# FIPS ztactl Runtime Readiness

## Purpose

FP-08 calls for `ztactl` FIPS binary runtime markers and subcommand validation. This runbook records only locally observable readiness inputs: the presence and validity of the runtime smoke artifact. It does not observe `ztactl` subcommands, FIPS markers, module version reporting, or a live FIPS stack. For the ordered operator path, see the [FIPS deployment guide](../operations/fips-deployment-guide.md) and [FIPS runtime validation](../operations/fips-runtime-validation.md).

## Validate

```bash
make fips-ztactl-runtime-readiness
```

This writes `dist/fips-ztactl-runtime-readiness.json`. The report contains:

| Check | Meaning |
|-------|---------|
| `ztactl.runtime-smoke.artifact` | `dist/fips-runtime-smoke.json` exists with valid JSON |
| `ztactl.subcommands` | Always `not_observed`: no ztactl subcommand runtime observation was made |
| `ztactl.fips-marker` | Always `not_observed`: no ztactl FIPS runtime marker observation was made |
| `ztactl.module-version` | Always `not_observed`: no ztactl FIPS module version observation was made |

| Status | Meaning |
|--------|---------|
| `pass` | The named local artifact was observed as expected |
| `fail` | The artifact is present but empty or malformed |
| `unknown` | The artifact could not be verified |
| `not_observed` | No artifact or live observation was available |
| `not_applicable` | The check does not apply to this surface |

`unknown` and `not_observed` are never upgraded to `pass`. A `pass` on the runtime smoke artifact is a presence check only; it is not a ztactl runtime validation, marker observation, or FIPS claim.

## Limitations

- FP-08 remains in progress: no live ztactl subcommand, FIPS marker, or module version observation is claimed here.
- No FIPS cluster, `fips=1` host observation, CAVP result, lab validation, certificate, or complete-system FIPS claim is made.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.
- Nothing is packaged, published, or submitted to a customer or lab.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.