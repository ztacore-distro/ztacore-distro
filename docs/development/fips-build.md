# FIPS 140-3 Build and Runtime Markers

This document describes how ZTA Core builds and verifies FIPS 140-3 artifacts using native Go FIPS mode.

## Scope

This covers ZTA Core-owned Go components:

- `cli/ztactl`
- `operators/classification-labeler`
- `operators/policy-evidence-collector`
- `operators/spire-trust-bundle-sync`

It does **not** claim FIPS 140-3 certification for the complete system. It records build/runtime observations for owned components.

## Build-time FIPS mode

ZTA Core uses native Go FIPS mode:

- Go toolchain floor: **1.26.12** (Go Cryptographic Module v1.26.0, CMVP cert #5581).
- FIPS module version: **`v1.26.0`** (pinned; no `latest`/`inprocess` aliases).
- Build setting: `GOFIPS140=v1.26.0` (build-time).

Do not use deprecated `GOEXPERIMENT=boringcrypto` or `-tags=boringcrypto`.

## Commands

```bash
# Standard build (no FIPS module linked)
make build

# FIPS-linked build
make build-fips

# Verify FIPS-linked binaries and standard negative control
make verify-fips

# Audit production Go code for non-FIPS crypto imports
make audit-crypto

# Generate machine-readable FIPS build report
bash scripts/fips-build-report.sh dist/fips-build-report.json
```

`make verify-fips` asserts:

1. Go toolchain is >= 1.26.12.
2. A FIPS probe builds with `GOFIPS140=v1.26.0`.
3. Probe build settings contain `GOFIPS140=v1.26.0`.
4. Probe reports `enabled=true version=v1.26.0`.
5. FIPS binaries contain `GOFIPS140=v1.26.0`.
6. Standard `bin/ztactl` does **not** contain `GOFIPS140`.

## Runtime markers

Owned components expose additive FIPS runtime markers:

- `ztactl version --json` includes `goVersion`, `fipsEnabled`, and `fipsVersion`.
- `ztactl version` human output includes an additive `fips: ...` line.
- `ztactl fips check --evidence <file> [--runtime-report <file>] [--oscal <file>] [--namespace <ns> --expected-version v1.26.0] [--strict] [--json]` performs read-only validation of FIPS evidence/runtime report statuses, OSCAL fragment shape, and (optionally) live cluster pod FIPS markers via kubectl (fails on `fail`; `--strict` also fails on `unknown`).
- Operator managers log `FIPS runtime status` with `fips.enabled` and `fips.version` at startup.
- Operator managers accept `--fips-required`; when set, they exit before startup if `crypto/fips140` is not enabled (opt-in strict deployment guard).

These are observations from `crypto/fips140`; they do not certify the full deployment.

## GODEBUG modes

- `GODEBUG=fips140=on` is **audit/test only**. Do not set in production images/manifests.
- `GODEBUG=fips140=only` is **test only** and may crash on non-approved crypto. Never ship it.

## CI artifacts

The CI `build-fips` job produces `fips-artifacts` containing:

- `bin/fips/`
- `operators/*/bin/fips/`
- `dist/fips-build-report.json`
- `dist/fips-image-inventory.json`
- `dist/fips-evidence.json`
- `dist/fips-spire-svid-probe.json` (SPIRE workload-API probe, merged into runtime smoke)

The build report includes schema version, git SHA, Go version, FIPS module version, and per-binary SHA256/GOFIPS140 values.

## FIPS values overlay (Slice 2)

Use the opt-in overlay to deploy owned FIPS images:

```bash
helm template ztacore charts/ztacore -f charts/ztacore/values-fips.yaml
```

`charts/ztacore/values-fips.yaml` sets owned operator images to `:fips` tags. Pin digests in release environments.

## FIPS evidence report

Generate L0/L1 evidence artifacts:

```bash
make fips-build-report
python3 scripts/fips-image-inventory.py --values charts/ztacore/values-fips.yaml --output dist/fips-image-inventory.json
python3 scripts/fips-evidence-report.py --build-report dist/fips-build-report.json --image-inventory dist/fips-image-inventory.json --output dist/fips-evidence.json --profile fips --chart-version $(helm show chart charts/ztacore | awk '/^version:/{print $2}')
# or: make fips-evidence-report
```

`dist/fips-evidence.json` includes claim levels, per-check statuses (`pass|fail|unknown|not_observed|not_applicable`), and a disclaimer that it does not constitute FIPS 140-3 certification of the complete system.

Convert the evidence report to an additive OSCAL component-definition fragment (best-effort, not a certification claim):

```bash
python3 scripts/fips-evidence-to-oscal.py --input dist/fips-evidence.json --output dist/fips-evidence.oscal.json
# or: make fips-evidence-oscal
```

## FIPS runtime smoke workflow (Slice 3)

`.github/workflows/fips-runtime.yaml` runs a manual/nightly kind smoke test:

- Builds FIPS binaries/images and evidence artifacts
- Creates a kind cluster, installs chart with `charts/ztacore/values-fips.yaml`
- Runs `scripts/fips-runtime-smoke.sh` in `strict` or `observe` mode
- Passes `--fips-binary bin/fips/ztactl` to record the owned CLI FIPS marker check (`ztactl.runtime.fips`)
- Uploads runtime/evidence artifacts and always deletes the kind cluster

Run manually from GitHub Actions with `profile=strict` or `profile=observe`.

## TLS/cipher probes

`scripts/fips-tls-probe.sh` performs a best-effort read-only `openssl s_client` probe and evaluates the observed protocol/cipher against an explicit FIPS allowlist (TLS 1.2/1.3 + approved AES-GCM/ECDHE cipher suites aligned with Go Cryptographic Module / NIST SP 800-52r2 policy).

Output is JSON with `protocol`, `cipher`, `status`, `reason`, and `policy`. Statuses are honest:

- `pass`: protocol and cipher are both in the configured allowlist
- `fail`: observed protocol/cipher outside configured allowlist
- `unknown`: incomplete observation (e.g. protocol seen but cipher missing)
- `not_observed`: tool/endpoint unavailable or no TLS protocol/cipher observed

`fips-runtime-smoke.sh` accepts repeatable `--tls-target [name=]host:port` arguments, repeatable `--tls-targets-file` (newline-delimited, `#` comments allowed), comma-separated targets in the `fips-runtime.yaml` workflow input (`tls_target`), or a repo targets file (`tls_targets_file`), and includes TLS checks in `dist/fips-runtime-smoke.json`. For multiple targets, per-target probe artifacts are written as `dist/fips-tls-probe-<host>_<port>.json`. `fips-evidence-report.py` accepts `--runtime-report` (repeatable) to merge runtime/probe checks into `dist/fips-evidence.json`.

For in-cluster services, use port-forward targets: `[name=]pf:ns/svc:port` (requires `kubectl`; best-effort). See `scripts/fips-upstream-tls-targets.example` for commented examples and `scripts/fips-upstream-tls-targets.kind-fips` for chart-derived kind smoke defaults (SPIRE/Gatekeeper; Hubble Relay commented pending TLS enablement). Verify service names/ports/namespaces against deployed chart values; unreachable or non-TLS endpoints must be reported as `not_observed`/`unknown`, never `pass`.

The probe is best-effort and does not constitute FIPS 140-3 certification.

## Runtime validation

For in-cluster runtime smoke, TLS/cipher probes, and evidence interpretation, see [FIPS Runtime Validation Runbook](../operations/fips-runtime-validation.md).
