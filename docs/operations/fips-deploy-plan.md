# FIPS Deploy Plan (Render Only)

## Purpose

FP-23 calls for a full-stack FIPS deployment with all pods Ready, working mTLS, and enforced policies. That integration is not possible while FP-22's host-kernel precondition is unmet and no FIPS cluster exists. This runbook renders the FIPS Helm profile locally and records no cluster result. For the ordered operator path, see the [FIPS deployment guide](fips-deployment-guide.md); for the kernel precondition, see [FIPS kind cluster readiness](fips-kind-cluster.md).

## Render the plan

```bash
make fips-deploy-plan
```

This runs `helm template` against `charts/ztacore` with `charts/ztacore/values-fips.yaml` and writes `dist/fips-deploy-plan.yaml` plus `dist/fips-deploy-plan.json`. It does not install or upgrade a release, pull images, start pods, or change a cluster.

## Report

| Check | Meaning |
|-------|---------|
| `fips-deploy.manifest.rendered` | `pass` when a non-empty rendered manifest exists; `fail` when the file exists but is empty; `not_observed` when it is missing |
| `fips-deploy.values.profile` | `pass` when the FIPS values overlay exists; `not_observed` when it is missing |
| `fips-deploy.cluster.state` | Always `not_observed`: no deployment or cluster observation was performed |

| Status | Meaning |
|--------|---------|
| `pass` | The named input was observed as expected |
| `fail` | The input was read and did not match |
| `unknown` | The input could not be verified |
| `not_observed` | No observation was available |
| `not_applicable` | The check does not apply to this surface |

`unknown` and `not_observed` are never upgraded to `pass`. A rendered manifest is a plan, not a deployed system.

## Limitations

- FP-23 remains in progress: no cluster was created and no integration test was run.
- Pod readiness, mTLS verification, and policy evaluation remain pending under FP-23–FP-25.
- No CAVP results, lab engagement, or full-system FIPS claim is made.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
