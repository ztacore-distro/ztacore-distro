# Iron Bank Base Image Migration Decision

**Task:** IB-02 (Sprint 1)  
**Status:** Decision proposed — pending Iron Bank approved-list verification  
**Depends on:** [IB-01 image inventory](../operations/ironbank-image-inventory.md)  
**Applies to:** All 40 images in the ztacore Helm chart

## Decision

Adopt a **two-base strategy** for all images submitted to Iron Bank:

| Base image | Use for | Rationale |
|------------|---------|-----------|
| `registry.access.redhat.com/ubi9/ubi-minimal:latest` (FIPS mode) | Go static binaries and utility sidecars | `[CONFIRM: UBI 9 approved-list status and FIPS 140-3 validation with fips=1]`; provides a minimal attack surface. |
| `gcr.io/distroless/static-debian12:nonroot` (FIPS variant) | C/BPF datapath images (Cilium, Envoy, Hubble, ztunnel) and ztacore's own Go binaries | Distroless eliminates shells and package managers entirely. The FIPS variant provides validated crypto modules. Requires distroless-fips to appear on the IB approved list — **verify during IB-02 review**. |

### Current state of ztacore-owned images

The four ztacore-built images (`classification-labeler`,
`spire-trust-bundle-sync`, `policy-evidence-collector`, `ztactl`) already use a
digest-pinned `registry.access.redhat.com/ubi9/ubi-micro` runtime base with
`CGO_ENABLED=0` and `USER 1001`. `ubi-micro` has no shell or package manager,
so it satisfies the distroless-style attack-surface goal without depending on
distroless-fips being on the Iron Bank approved list. Because the binaries are
statically linked, the native Go FIPS module path (`GOFIPS140=v1.26.0`, Go >=
1.26.12, FP-02, `make build-fips`) applies to their builds, not the base image
itself. No system-FIPS claim is made for these images. The `distroless-fips`
row above therefore applies to third-party C/BPF datapath images only.

### Explicitly rejected options

- **Chainguard (`cgr.dev/chainguard/*`)** — currently used by vendored SPIRE
  charts. `[CONFIRM: Iron Bank approved-list status]`; treat as non-approved
  until verified and replace if required.
- **Alpine** — musl libc is not FIPS-validated; unsuitable for IL4/IL5.
- **Ubuntu/Debian full** — unnecessary package surface for static binaries.

## Per-family decisions

| Image family | Base | Build changes | Verification |
|--------------|------|---------------|--------------|
| ztacore operators + ztactl (4) | `ubi9/ubi-micro` (already in place) | Digest-pinned base, `CGO_ENABLED=0`, non-root `USER 1001`; native Go FIPS module via `make build-fips` | `make verify-fips` confirms module version and runtime probe |
| SPIRE server/agent/controller/CSI/OIDC (7) | `ubi9/fips` | Rebase upstream Dockerfiles to UBI 9; native Go FIPS-linked upstream builds where available (capability unknown pending vendor attestation) | SPIRE mTLS handshake with FIPS ciphers |
| Cilium family (cilium, operator, envoy, hubble, certgen, clustermesh, ztunnel) (9) | `distroless-fips` | Rebase Cilium build to distroless-fips; envoy needs static FIPS build | `cilium connectivity test` passes |
| Gatekeeper / OPA (3) | `ubi9/fips` | Rebase to UBI 9 minimal; Go static binary | Admission webhook admits/denies test pods |
| cert-manager (4) | `ubi9/fips` | Rebase to UBI 9 minimal | Certificate issuance works |
| external-secrets (2) | `ubi9/fips` | Rebase to UBI 9 minimal | Secret sync works |
| Utility sidecars (bash, wait-for-it, busybox, nginx, kubectl, curl, csi-node-driver, startup-script, tornjak) (11) | `ubi9-minimal/fips` | Replace Chainguard/Alpine variants with UBI 9 minimal equivalents | Sidecar command executes correctly |

## Risk: distroless-fips availability on Iron Bank

The distroless-fips base is **not yet confirmed** on the Iron Bank approved
list. Mitigation: if unavailable, fall back to `ubi9/ubi-minimal` with
`fips=1` kernel mode for all images. The fallback keeps the two-base strategy
but collapses to a single base. This decision must be finalized before IB-06
(Rebase SPIRE) begins.

## Validation checklist

- [ ] Confirm `ubi9/ubi-micro`, `ubi9/ubi-minimal`, and `ubi9/fips` are on the current IB approved list
- [ ] Confirm distroless-fips availability for third-party C/BPF images; otherwise apply fallback
- [ ] Verify each base image digest is pinned in Dockerfiles
- [ ] Verify all images run as UID > 10000 (IB hardening requirement)
- [ ] Verify read-only root filesystem compatibility per image
- [ ] Record final base image + digest in the CSV inventory `Status` column

## References

- `IRONBANK_SUBMISSION_CHECKLIST.md` §1.1–1.2
- `engineering/SPRINT_PLANS_P0.md` P0 Gap 2 (FIPS 140-3)
- `docs/operations/ironbank-image-inventory.csv`
