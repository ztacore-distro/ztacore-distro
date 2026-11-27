# Host-Level FIPS Configuration Guidance — Design

**Date:** 2026-11-27
**Tracker rows:** FP-16 (kernel FIPS mode documentation), FP-17 (OpenSSL FIPS provider config)

## Intent

Give customers a safe, opt-in way to enable FIPS mode on hosts that run ZTA Core workloads, and give operators a read-only checker that records what a host actually configures. This is the next FIPS slice after Sprint 3 and unblocks FP-19 (deployment guide).

## Goals

- Document GRUB `fips=1` setup for customer-managed hosts (FP-16).
- Document OpenSSL FIPS provider setup, including a host-generated `fipsmodule.cnf` and an example `openssl.cnf` with the include directive (FP-17).
- Provide a read-only checker that emits evidence-shaped JSON with the project's status vocabulary.
- Keep every statement scoped to host configuration observations.

## Non-goals / anti-goals

- No claim that ZTA Core images, binaries, or the complete system are system-FIPS validated.
- No change to the native Go FIPS path (`GOFIPS140=v1.26.0`) or the standard, non-FIPS path.
- No script that modifies GRUB, OpenSSL, or any host configuration; no shipped `fipsmodule.cnf` (it is generated on the target host by `openssl fipsinstall`).
- No vendor attestation, CAVP vector execution, or certification claim.

## Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; missing inputs are `not_observed`, never `pass`.
- Verbatim disclaimer in every report: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Native Go FIPS only; no `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- Default chart values and standard builds remain unchanged.

## Approaches

1. **Docs only** — cheapest, but nothing verifies the example config or guards against overclaiming.
2. **Docs + example config + read-only checker** (chosen) — the checker consumes host files plus the shipped example and emits evidence-shaped JSON, so the guidance is testable without touching a host. Costs one Python script and its tests.
3. **Host configuration automation** — would mutate GRUB/OpenSSL and make unverified system-FIPS claims; ruled out.

## Builder latitude

Exact GRUB/openssl command text, doc layout, and checker flag names are the builder's calls as long as the interfaces in the plan and the constraints above hold.
