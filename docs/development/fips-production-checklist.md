# FIPS Production Checklist

## Purpose

This checklist consolidates the gates required before any FIPS-related production claim, customer-facing evidence package, or GA release. It is a planning document only; it does not certify the system. For the gated path, see [FIPS certification readiness](fips-certification-readiness.md) and [FIPS progress summary](fips-progress.md).

## Build and toolchain

- [ ] Go toolchain floor `1.26.12+` pinned in `go.mod`, CI, and Makefile.
- [ ] Native FIPS build target uses `GOFIPS140=v1.26.0`.
- [ ] No deprecated BoringCrypto experiment, boringcrypto build tags, or shipped GODEBUG fips140 modes.
- [ ] `make verify-fips` passes on a clean checkout.
- [ ] `make build-fips` produces FIPS-linked binaries for all operators and `ztactl`.
- [ ] `dist/fips-build-report.json` generated and valid.

## Images

- [ ] UBI 9 FIPS base image used for all FIPS variants.
- [ ] Distroless FIPS variants built and tagged separately (`:fips`).
- [ ] Image inventory produced (`dist/fips-image-inventory.json`).
- [ ] No non-FIPS crypto primitives in production Go (md5/sha1/rc4/des audit clean).

## Host and cluster

- [ ] Host kernel and OpenSSL FIPS configuration documented and verified.
- [ ] Kind or customer cluster with `fips=1` host available.
- [ ] FIPS-enabled nodes observed (`fips=1`).
- [ ] `make fips-kind-readiness` passes with all checks `pass` or documented `not_observed`.

## Runtime validation

- [ ] SPIRE runtime markers observed (CA key type, SVID socket probe).
- [ ] Operator gRPC/runtime markers observed.
- [ ] `ztactl` FIPS marker and module version observed.
- [ ] mTLS negotiation observed with FIPS ciphers.
- [ ] TLS cipher suite observation completed.
- [ ] Cedar/Rego policy tests pass locally.
- [ ] Gatekeeper admission observed in FIPS cluster.
- [ ] STIG scan performed in FIPS mode with findings triaged.

## CAVP and evidence

- [ ] Vetted CAVP vector manifest present.
- [ ] Executable `acvp` harness available.
- [ ] CAVP results produced and recorded.
- [ ] Evidence report merged (`dist/fips-evidence.json`).
- [ ] OSCAL evidence generated (`dist/fips-evidence.oscal.json`).
- [ ] CRD-safe check IDs validated across all three generation paths.

## Packaging

- [ ] Customer evidence package assembled.
- [ ] Customer PDF generated.
- [ ] All required artifacts present and valid (`make fips-evidence-package`).
- [ ] Evidence package manifest complete.

## Documentation and claims

- [ ] All FIPS runbooks carry the verbatim disclaimer.
- [ ] Doc-claim audit passes (`python3 scripts/fips-doc-claim-check.py`).
- [ ] No overclaim phrases in any FIPS document.
- [ ] No deprecated crypto guidance in any FIPS document.
- [ ] Release notes drafted without GA or certification claim.

## CI and automation

- [ ] GitHub Actions billing/spending limit resolved.
- [ ] Green build/test run on `main`.
- [ ] All readiness checkers wired into `make test-fips-scripts`.
- [ ] `git diff --check` clean.

## Certification and release

- [ ] Lab engagement Go/No-Go re-evaluated (currently No-Go).
- [ ] Third-party validation completed or explicitly deferred with documented reason.
- [ ] GA release tag created only after completed validation or customer acceptance.
- [ ] No FIPS 140-3 certification, CAVP result, lab validation, certificate, or complete-system FIPS claim made before validation completes.

## Verification commands

```bash
make verify-fips
make build-fips
make test-fips-scripts
python3 scripts/fips-doc-claim-check.py
python3 scripts/fips-evidence-package-check.py --dist dist --output dist/fips-evidence-package.json
git diff --check
```

## Boundaries

- `unknown` and `not_observed` are never upgraded to `pass`.
- Readiness checkers are presence and structural checks only.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.
- No certification, CAVP result, lab validation, certificate, or complete-system FIPS claim is made by this checklist.

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
