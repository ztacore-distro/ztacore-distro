# FIPS mTLS Readiness

## Purpose

FP-24 calls for workload-to-workload mTLS using FIPS ciphers. This runbook records only locally observable readiness inputs: the target inventory example, the codified TLS allowlist, and generated TLS/runtime-smoke artifacts. It does not observe a live cluster, negotiate TLS, or claim that any connection uses FIPS ciphers. For the ordered operator path, see the [FIPS deployment guide](../operations/fips-deployment-guide.md).

## Validate

```bash
make fips-mtls-readiness
```

This writes `dist/fips-mtls-readiness.json`. The report contains:

| Check | Meaning |
|-------|---------|
| `mtls.target.inventory` | Local mTLS target inventory inputs exist and are non-empty |
| `mtls.cipher-allowlist` | The codified FIPS TLS allowlist is present in `scripts/fips-tls-probe.sh` |
| `mtls.tls-probe.artifact` | `dist/fips-tls-probe.json` exists with valid JSON |
| `mtls.runtime-smoke.artifact` | `dist/fips-runtime-smoke.json` exists with valid JSON |
| `mtls.fips-ciphers` | Always `not_observed`: no live mTLS FIPS cipher observation was made |
| `mtls.workload-to-workload` | Always `not_observed`: no workload-to-workload mTLS observation was made |

| Status | Meaning |
|--------|---------|
| `pass` | The named local input or artifact was observed as expected |
| `fail` | A required input or artifact is present but empty or malformed |
| `unknown` | The input could not be verified |
| `not_observed` | The input is missing, the tool is absent, or no live observation was available |
| `not_applicable` | The check does not apply to this surface |

`unknown` and `not_observed` are never upgraded to `pass`. A `pass` on a local input or artifact is a presence check, not a TLS negotiation result, cipher observation, or approval of the connection.

## Limitations

- FP-24 remains Not Started. Full acceptance requires a live FIPS-mode workload-to-workload mTLS observation with negotiated FIPS ciphers, which is not available in this slice.
- No FIPS cluster, `fips=1` host observation, CAVP result, lab validation, certificate, or complete-system FIPS claim is made.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.
- Nothing is packaged, published, or submitted to a customer or lab.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.