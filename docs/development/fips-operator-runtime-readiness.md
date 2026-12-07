# FIPS Operator Runtime Readiness

## Purpose

FP-07 calls for operator gRPC/runtime validation where TLS surfaces exist. This runbook records only locally observable readiness inputs: the presence and validity of the runtime smoke artifact. It does not observe operator pods, gRPC endpoints, TLS surfaces, or FIPS runtime markers. For the ordered operator path, see the [FIPS deployment guide](../operations/fips-deployment-guide.md) and [FIPS runtime validation](../operations/fips-runtime-validation.md).

## Validate

```bash
make fips-operator-runtime-readiness
```

This writes `dist/fips-operator-runtime-readiness.json`. The report contains:

| Check | Meaning |
|-------|---------|
| `operator.runtime-smoke.artifact` | `dist/fips-runtime-smoke.json` exists with valid JSON |
| `operator.grpc.endpoints` | Always `not_observed`: no operator gRPC endpoint observation was made |
| `operator.runtime.markers` | Always `not_observed`: no operator FIPS runtime marker observation was made |
| `operator.tls.surfaces` | Always `not_observed`: no operator TLS surface observation was made |

| Status | Meaning |
|--------|---------|
| `pass` | The named local artifact was observed as expected |
| `fail` | The artifact is present but empty or malformed |
| `unknown` | The artifact could not be verified |
| `not_observed` | No artifact or live observation was available |
| `not_applicable` | The check does not apply to this surface |

`unknown` and `not_observed` are never upgraded to `pass`. A `pass` on the runtime smoke artifact is a presence check only; it is not an operator runtime validation, gRPC observation, or FIPS claim.

## Limitations

- FP-07 remains in progress: no live operator gRPC, runtime marker, or TLS surface observation is claimed here.
- No FIPS cluster, `fips=1` host observation, CAVP result, lab validation, certificate, or complete-system FIPS claim is made.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.
- Nothing is packaged, published, or submitted to a customer or lab.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.