# IB-02 Base Image Migration Decision (Draft)

**Status:** Draft — 2026-11-23  
**Depends on:** IB-01 image inventory (`engineering/IB-01_IMAGE_INVENTORY.csv`)  
**Acceptance criteria:** Decision doc per component; check IB approved list first.

> **Draft / not final.** Iron Bank approved base image availability must be verified before finalizing. This document records current state, candidates, and open decisions.

## Decision Summary

| Component type | Current baseline | Proposed target | FIPS path | Status |
|---|---|---|---|---|
| Owned Go operators (classification-labeler, spire-trust-bundle-sync, policy-evidence-collector) | `ubi9/ubi-micro` runtime, `golang:1.26-alpine` builder | **UBI 9 minimal/micro (IB-approved)** runtime; IB-approved Go builder | `GOFIPS140=v1.26.0` build arg + FIPS-approved crypto boundary; validate with FP-02/FP-08 evidence | Draft |
| ztactl CLI | `ubi9/ubi-micro` runtime, `golang:1.26-alpine` builder | **UBI 9 minimal/micro (IB-approved)** runtime or distroless-fips if no shell needed; confirm CLI packaging | `GOFIPS140=v1.26.0` build arg | Draft |
| Upstream SPIRE images | Upstream SPIFFE images (chart defaults) | Follow upstream FIPS/IB availability; prefer IB-hardened SPIRE when available | Upstream/native FIPS support required | TBD |
| Upstream Cilium images | Upstream Cilium/quay images | Follow upstream/IB hardened Cilium path; evaluate distroless-fips constraints for agent/envoy | Component-specific; high risk | TBD |
| Upstream Gatekeeper | `openpolicyagent/gatekeeper*` | IB-approved Gatekeeper/OPA image or UBI9 rebuild | Verify Go FIPS/build constraints | TBD |
| Upstream cert-manager | `quay.io/jetstack/cert-manager-*` | IB-approved cert-manager or UBI9 rebuild | Verify Go FIPS/build constraints | TBD |
| Upstream external-secrets | `ghcr.io/external-secrets/external-secrets` | IB-approved ESO or UBI9 rebuild | Verify Go FIPS/build constraints | TBD |

## Owned Components (current)

All owned Dockerfiles currently use:

- **Builder:** `golang:1.26-alpine` (build stage)
- **Runtime:** `registry.access.redhat.com/ubi9/ubi-micro:latest@sha256:dbd325b96bcd432dd42816d31412bdf1dc0fb973b79ed310344bc23c76c068db`
- **Build flags:** `CGO_ENABLED=0`, `GOFIPS140` build arg (default `off`, FIPS sets `v1.26.0`)
- **User:** non-root (`1001`)
- **Healthchecks:** handled by Kubernetes probes (Dockerfile checkov skip)

This is a good starting point for IB hardening: minimal runtime, non-root, no shell expected in ubi-micro, digest-pinned base.

## Candidate Base Images

| Candidate | Pros | Cons / Risks | Use for |
|---|---|---|---|
| Red Hat UBI 9 Micro | Small, RHEL-compatible, familiar in DoD/IB contexts, no package manager in runtime | Not distroless; verify IB-approved tag/digest and FIPS crypto module posture | Owned Go operators/CLI default |
| Red Hat UBI 9 Minimal | Small, package manager available for build-time needs | Slightly larger; shell/package manager increase attack surface | Only where runtime tooling is required |
| Distroless/static FIPS | Minimal attack surface, no shell | Harder debugging; FIPS-compliant variant availability and IB acceptance must be verified; glibc/libc constraints | Possible for statically linked Go binaries if IB-approved |
| Iron Bank hardened upstream image | Least rebuild work, may already be hardened | Availability/version lag; may not match required chart/app versions; FIPS claims must be verified | Upstream components where available |

## Per-Component Decision Records

### classification-labeler (owned)
- **Current:** ubi9-micro runtime, golang alpine builder.
- **Decision:** Prefer IB-approved UBI9 micro/minimal runtime; keep static Go binary.
- **FIPS:** Preserve `GOFIPS140` build arg; verify runtime with `ztactl fips check`/evidence.
- **Open:** Confirm Iron Bank base image/tag; decide builder image source (IB Go image vs approved build stage).

### spire-trust-bundle-sync (owned)
- **Current:** ubi9-micro runtime, golang alpine builder.
- **Decision:** Same as classification-labeler.
- **Open:** Same as above.

### policy-evidence-collector (owned)
- **Current:** ubi9-micro runtime, golang alpine builder.
- **Decision:** Same as classification-labeler.
- **Open:** Same as above; confirm any runtime CA/cert needs.

### ztactl (owned CLI)
- **Current:** ubi9-micro runtime, golang alpine builder.
- **Decision:** Prefer IB-approved minimal base; distroless possible if no shell/debug needed.
- **Open:** Determine if distributed as container image, binary, or both; confirm user/entrypoint expectations.

### SPIRE (upstream)
- **Decision:** TBD pending IB availability and SPIRE FIPS/runtime constraints.
- **Open:** Check IB hardened SPIRE images; confirm compatibility with chart v0.13.0 / app 1.7.2.

### Cilium (upstream)
- **Decision:** TBD. High complexity (agent, envoy, operator, hubble, init scripts).
- **Open:** Evaluate IB Cilium images; identify components requiring shell/init capabilities.

### Gatekeeper (upstream)
- **Decision:** TBD. Likely UBI9 rebuild or IB image if version-compatible.
- **Open:** Check IB Gatekeeper image for v3.23.x.

### cert-manager (upstream)
- **Decision:** TBD.
- **Open:** Check IB cert-manager images for v1.21.x; confirm all 3+ components.

### external-secrets (upstream)
- **Decision:** TBD.
- **Open:** Check IB ESO images for v2.15.x; include bitwarden-sdk-server if used.

## Required Checks Before Finalizing

- [ ] Verify Iron Bank approved base image list for UBI9 micro/minimal/distroless-fips and Go builders.
- [ ] Confirm FIPS posture for selected base images (crypto modules, certification claims, boundary docs).
- [ ] Confirm each owned Dockerfile can build on IB-approved builder image.
- [ ] Confirm runtime user, filesystem, CA certs, timezone data, and shell/debug requirements per component.
- [ ] Record final decision per component in tracker IB-02 and link evidence.
- [ ] Align with `values-ironbank.yaml` (IB-16) and hardening checklist (IB-13).

## References

- `engineering/IB-01_IMAGE_INVENTORY.csv`
- `engineering/IB-01_IMAGE_INVENTORY_DRAFT.md`
- `docs/development/fips-build.md`
- `engineering/P0_SPRINT_TRACKER.xlsx.md` (IB-02)
