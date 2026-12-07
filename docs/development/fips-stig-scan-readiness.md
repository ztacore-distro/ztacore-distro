# FIPS STIG Scan Readiness

## Purpose

FP-26 calls for a STIG scan in FIPS mode with no FIPS-related findings. This runbook records only locally observable readiness inputs: the STIG configuration/policy files in `compliance/stig/` and the availability of local scanner binaries. It does not run a scan or observe a FIPS cluster. For the ordered operator path, see the [FIPS deployment guide](../operations/fips-deployment-guide.md).

## Validate

```bash
make fips-stig-scan-readiness
```

This writes `dist/fips-stig-scan-readiness.json`. The report contains:

| Check | Meaning |
|-------|---------|
| `stig.input.artifacts` | All four required local STIG input artifacts exist and are non-empty |
| `stig.tool.checkov` | `checkov` binary is available locally |
| `stig.tool.trivy` | `trivy` binary is available locally |
| `stig.tool.kube-bench` | `kube-bench` binary is available locally |
| `stig.scan.fips-mode` | Always `not_observed`: no FIPS-mode STIG scan artifact was observed |
| `stig.findings.fips-related` | Always `not_observed`: no FIPS-related findings were produced |

| Status | Meaning |
|--------|---------|
| `pass` | The named local input or tool was observed as expected |
| `fail` | A required input artifact is present but empty |
| `unknown` | The input could not be verified |
| `not_observed` | The input is missing, the tool is absent, or no FIPS-mode observation was available |
| `not_applicable` | The check does not apply to this surface |

`unknown` and `not_observed` are never upgraded to `pass`. A `pass` on file presence or tool availability does not mean a STIG scan ran, that any control passed, or that the system operates in FIPS mode.

## Limitations

- FP-26 remains Not Started. Full acceptance requires a real FIPS-mode STIG scan, which is not available in this slice.
- No FIPS cluster, `fips=1` host observation, or FIPS-related finding is claimed.
- No CAVP result, lab validation, certificate, or complete-system FIPS claim is made.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.
- Nothing is packaged, published, or submitted to a customer or lab.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
