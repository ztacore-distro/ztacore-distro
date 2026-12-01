# FIPS 140-3 Deployment Guide

## Purpose and scope

This guide is the end-to-end operator path for building, deploying, and observing a ZTA Core FIPS profile. It records build, deployment, and runtime observations only. For detail behind each phase, see the [FIPS build and runtime markers guide](../development/fips-build.md), the [FIPS runtime validation runbook](fips-runtime-validation.md), and the [host-level FIPS configuration guide](fips-host-configuration.md).

Nothing here certifies the complete system. Host configuration is opt-in and separate from the Go binaries, which use the native cryptographic module only in the FIPS build. Upstream component FIPS capability stays `unknown` without vendor attestation.

## Prerequisites

- Go `1.26.12+` and the pinned cryptographic module `GOFIPS140=v1.26.0`.
- `python3`, `bash`, and `openssl` for evidence and host observation.
- Docker or Podman for image builds.
- `kubectl`, `helm`, and `kind` for the smoke path.

The standard, non-FIPS build is unchanged; only the dedicated FIPS build links the module.

## 1. Build and verify

```bash
make build-fips
make verify-fips
```

`verify-fips` checks the toolchain floor, the pinned module setting in each shipped FIPS binary, and a negative control on the standard binary.

## 2. Image inventory and build evidence

```bash
make fips-image-inventory
make fips-evidence-report
```

For a custom output path, the underlying merge step is:

```bash
python3 scripts/fips-evidence-report.py --build-report dist/fips-build-report.json --image-inventory dist/fips-image-inventory.json --output dist/fips-evidence.json
```

The inventory records image references and digests as configuration facts. Provenance is copied as an observation and does not establish FIPS capability.

## 3. Optional host configuration

On hosts you manage, follow the [host-level guide](fips-host-configuration.md) for kernel and OpenSSL settings, then record what the host actually configures:

```bash
python3 scripts/fips-host-config-check.py --grub /etc/default/grub --openssl-config /etc/ssl/openssl.cnf --output dist/fips-host-config-check.json
```

This check is read-only. It does not change host configuration and asserts no system-FIPS claim for images or binaries.

## 4. Deploy to a FIPS profile

For a local smoke cluster, the runtime runbook shows the kind profile and Helm overlay. Build and load the FIPS images as needed, then install with the FIPS values file:

```bash
kind create cluster --name ztacore-fips --config demo/kind-config.yaml
helm dependency update charts/ztacore
helm upgrade --install ztacore charts/ztacore \
  -n ztacore-system --create-namespace \
  -f charts/ztacore/values-fips.yaml \
  --wait --timeout 10m
```

Full-stack deployment remains pending FP-23. A render-only profile plan is available in the [FIPS deploy plan runbook](fips-deploy-plan.md); it does not deploy anything. Do not treat this smoke profile as a production deployment procedure. For the host-kernel precondition that kind cannot supply itself, see the [FIPS kind cluster readiness runbook](fips-kind-cluster.md).

## 5. Runtime observation

Run the smoke check against the owned operator pods in observe mode, then consult the runbook for TLS probes and upstream component checks:

```bash
make fips-runtime-smoke
```

Pass `MODE=strict` only when you are ready for any `fail` status to fail the check; collection still completes. Best-effort collection leaves unobserved surfaces as `not_observed`.

## 6. Evidence and OSCAL

Merge runtime observations into the evidence report and convert it to an OSCAL fragment:

```bash
python3 scripts/fips-evidence-report.py --build-report dist/fips-build-report.json --image-inventory dist/fips-image-inventory.json --output dist/fips-evidence.json --runtime-report dist/fips-runtime-smoke.json
make fips-evidence-oscal
```

Artifacts live under `dist/`: `fips-build-report.json`, `fips-image-inventory.json`, `fips-evidence.json`, `fips-evidence.oscal.json`, and `fips-runtime-smoke.json`.

## Interpreting statuses

| Status | Meaning |
|--------|---------|
| `pass` | The observed configuration or build check matched its expectation |
| `fail` | The observation was present and did not match |
| `unknown` | The input could not be verified, including missing vendor attestation |
| `not_observed` | No observation was available for this check |
| `not_applicable` | The check does not apply to this surface |

`unknown` and `not_applicable` are never upgraded to `pass`, and `not_observed` is never upgraded to `pass`. A status describes an observation, not a certification result.

## Pending work and limitations

- FP-18 CAVP test automation is not available in this repository; no CAVP results are claimed here. See [CAVP input readiness](../development/fips-cavp-readiness.md) for the inputs-only check and its blockers. See [customer FIPS evidence package readiness](../development/fips-evidence-package.md) for a read-only inventory of available artifacts; no package is assembled there. See [FIPS OSCAL evidence](../development/fips-oscal-evidence.md) for additive CLI merging and structural validation; schema validation is not claimed.
- FP-25 local Cedar/Rego test evidence is available; Gatekeeper admission and FIPS-cluster policy evaluation remain `not_observed`. See [policy eval readiness](../development/fips-policy-eval-readiness.md) for the local evidence check and its boundaries.
- FP-26 local STIG input and tool availability evidence is available; FIPS-mode scan results and FIPS-related findings remain `not_observed`. See [STIG scan readiness](../development/fips-stig-scan-readiness.md) for the readiness check and its boundaries.
- FP-20 third-party validation quote is budget-dependent.
- Upstream FIPS capability stays `unknown` without vetted vendor attestation; no upstream component is marked FIPS-compliant by this guide.
- Live endpoint cipher validation and full-stack verification remain outside this path.

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
