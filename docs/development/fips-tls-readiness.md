# FIPS TLS Readiness

## Purpose

FP-09 calls for TLS cipher suite validation in FIPS mode. This runbook records only locally observable readiness inputs: the target inventory example, the codified FIPS TLS allowlist, and generated TLS/runtime-smoke artifacts. It does not observe a live endpoint, negotiate TLS, or claim that any connection uses FIPS ciphers. For the ordered operator path, see the [FIPS deployment guide](../operations/fips-deployment-guide.md) and [FIPS runtime validation](../operations/fips-runtime-validation.md).

## Validate

```bash
make fips-tls-readiness
```

This writes `dist/fips-tls-readiness.json`. The report contains:

| Check | Meaning |
|-------|---------|
| `tls.target.inventory` | Local TLS target inventory inputs exist and are non-empty |
| `tls.cipher-allowlist` | The codified FIPS TLS allowlist is present in `scripts/fips-tls-probe.sh` |
| `tls.probe.artifact` | `dist/fips-tls-probe.json` exists with valid JSON |
| `tls.runtime-smoke.artifact` | `dist/fips-runtime-smoke.json` exists with valid JSON |
| `tls.fips-ciphers` | Always `not_observed`: no live TLS FIPS cipher observation was made |
| `tls.endpoints` | Always `not_observed`: no TLS endpoint negotiation observation was made |

| Status | Meaning |
|--------|---------|
| `pass` | The named local input or artifact was observed as expected |
| `fail` | A required input or artifact is present but empty or malformed |
| `unknown` | The input could not be verified |
| `not_observed` | The input is missing, the tool is absent, or no live observation was available |
| `not_applicable` | The check does not apply to this surface |

`unknown` and `not_observed` are never upgraded to `pass`. A `pass` on a local input or artifact is a presence check only; it is not a TLS negotiation result, cipher observation, or approval of an endpoint.

## Limitations

- FP-09 remains in progress: full live endpoint cipher validation across owned and upstream services is still pending.
- No FIPS cluster, `fips=1` host observation, CAVP result, lab validation, certificate, or complete-system FIPS claim is made.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.
- Nothing is packaged, published, or submitted to a customer or lab.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.