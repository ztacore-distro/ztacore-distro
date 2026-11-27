# FIPS Kind Cluster Readiness

## Purpose

`kind` node containers share the host kernel. Neither a kind configuration file nor a node image can boot a FIPS kernel, so a "FIPS kind cluster" is possible only when the host itself was booted with `fips=1`. This runbook records that precondition read-only; it does not change hosts, boot kernels, create clusters, or claim FIPS validation. For host settings, see [host-level FIPS configuration](fips-host-configuration.md); for the ordered operator path, see the [FIPS deployment guide](fips-deployment-guide.md).

## Kernel precondition

Before treating a kind cluster as a FIPS profile, confirm the host kernel command line contains a `fips=1` token. If it does not, the host is not in kernel FIPS mode and no in-cluster observation should be reported as a FIPS result. Apply host kernel arguments only through your own approved host-change process; this document does not modify `/etc/default/grub`, GRUB configuration, or `/proc/cmdline`.

## Readiness check

```bash
python3 scripts/fips-kind-readiness-check.py --proc-cmdline /proc/cmdline --output dist/fips-kind-readiness.json
```

The report contains one check, `kind.host.kernel-fips-arg`:

| Status | Meaning |
|--------|---------|
| `pass` | A `fips=1` token was observed on the supplied host kernel command line |
| `fail` | The command line was read and no such token was present |
| `not_observed` | The command line file could not be read |
| `unknown` | Reserved for inputs that cannot be verified |
| `not_applicable` | Reserved for surfaces this check does not cover |

`pass` records only the presence of the token. It does not prove that a FIPS module is active or that workloads use approved cryptography. A `not_observed` or `unknown` result is never upgraded to `pass`.

## Image pulls and cluster state

No FIPS-profile cluster was created as part of this slice, so image-pull results are `not_observed` and no image is claimed to have been pulled successfully. The existing local smoke profile in the [FIPS runtime validation runbook](fips-runtime-validation.md) shows the kind and Helm steps for an operator to run against an appropriately booted host; those steps are not executed or verified here.

## Limitations

- FP-22 remains in progress: the host-kernel precondition is not met in this environment and no FIPS cluster was created.
- FP-23 full-stack deployment is pending; no pods, mTLS, or policy enforcement results are claimed.
- No CAVP vectors were run, and no upstream component is marked FIPS-compliant without vendor attestation.
- No claim is made that images, binaries, a kind node image, or the complete system are system-FIPS validated.

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
