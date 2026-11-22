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
- Operator managers log `FIPS runtime status` with `fips.enabled` and `fips.version` at startup.

These are observations from `crypto/fips140`; they do not certify the full deployment.

## GODEBUG modes

- `GODEBUG=fips140=on` is **audit/test only**. Do not set in production images/manifests.
- `GODEBUG=fips140=only` is **test only** and may crash on non-approved crypto. Never ship it.

## CI artifacts

The CI `build-fips` job produces `fips-artifacts` containing:

- `bin/fips/`
- `operators/*/bin/fips/`
- `dist/fips-build-report.json`

The build report includes schema version, git SHA, Go version, FIPS module version, and per-binary SHA256/GOFIPS140 values.
