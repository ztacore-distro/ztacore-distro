# FIPS SPIRE Runtime Readiness

## Purpose

FP-06 calls for SPIRE server/agent runtime validation with native Go FIPS. This runbook records only locally observable readiness inputs: the presence and validity of the SPIRE SVID probe artifact. It does not observe a live SPIRE deployment, CA key type, workload API socket, or FIPS-mode runtime. For the ordered operator path, see the [FIPS deployment guide](../operations/fips-deployment-guide.md) and [FIPS runtime validation](../operations/fips-runtime-validation.md).

## Validate

```bash
make fips-spire-readiness
```

This writes `dist/fips-spire-readiness.json`. The report contains:

| Check | Meaning |
|-------|---------|
| `spire.svid-probe.artifact` | `dist/fips-spire-svid-probe.json` exists with valid JSON |
| `spire.runtime.fips` | Always `not_observed`: no SPIRE runtime FIPS observation was made |
| `spire.caKeyType` | Always `not_observed`: no SPIRE CA key type observation was made |
| `spire.workload-api.socket` | Always `not_observed`: no SPIRE agent workload API socket observation was made |

| Status | Meaning |
|--------|---------|
| `pass` | The named local artifact was observed as expected |
| `fail` | The artifact is present but empty or malformed |
| `unknown` | The artifact could not be verified |
| `not_observed` | No artifact or live observation was available |
| `not_applicable` | The check does not apply to this surface |

`unknown` and `not_observed` are never upgraded to `pass`. A `pass` on the probe artifact is a presence check only; it is not a SPIRE runtime validation, CA key observation, or FIPS claim.

## Limitations

- FP-06 remains in progress: no live SPIRE runtime, CA key type, or workload API socket observation is claimed here.
- No FIPS cluster, `fips=1` host observation, CAVP result, lab validation, certificate, or complete-system FIPS claim is made.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.
- Nothing is packaged, published, or submitted to a customer or lab.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.