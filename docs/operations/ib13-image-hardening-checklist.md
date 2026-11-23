# IB-13 Image Hardening Checklist

**Status:** Draft — 2026-11-23  
**Source:** `docs/operations/ironbank-image-inventory.csv`, owned Dockerfiles, chart inspection  
**Acceptance:** Non-root, read-only root filesystem, capabilities dropped, no shell — documented per image.

> **Draft.** Owned images verified from Dockerfiles in-repo. Upstream images require verification against upstream Dockerfiles/manifests and Iron Bank hardened images. Deployment-time controls (ro rootfs, caps drop, seccomp, NetworkPolicy) must be enforced in chart values/manifests.

## Checklist Legend

| Value | Meaning |
|---|---|
| yes | Verified from current Dockerfile/manifest |
| chart | Enforced by chart/K8s securityContext (verify) |
| TBD | Not yet verified |
| N/A | Not applicable / verify exception |

## Per-Image Checklist

| # | Component | Owner | Base image (current/proposed) | Non-root | RO rootfs | Caps dropped | No shell | Privileged/host | Notes |
|---:|---|---|---|:---:|:---:|:---:|:---:|:---:|---|
| 1 | `bash` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 2 | `bitwarden-sdk-server` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 3 | `busybox` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 4 | `cert-manager-cainjector` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 5 | `cert-manager-controller` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 6 | `cert-manager-startupapicheck` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 7 | `cert-manager-webhook` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 8 | `certgen` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 9 | `cilium` | upstream | `distroless-fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 10 | `cilium-envoy` | upstream | `distroless-fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 11 | `classification-labeler` | owned | `ubi9/ubi-micro` | yes | chart | chart | yes | no | Dockerfile: ubi9-micro runtime, USER 1001, CGO_ENABLED=0 static binary, no shell in ubi-micro; verify K8s securityContext enforces ro/caps/seccomp. |
| 12 | `clustermesh-apiserver` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 13 | `csi-node-driver-registrar` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 14 | `curl` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 15 | `external-secrets` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 16 | `fake-reader` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 17 | `gatekeeper` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 18 | `gatekeeper-crds` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 19 | `hubble-relay` | upstream | `distroless-fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 20 | `hubble-ui` | upstream | `distroless-fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 21 | `hubble-ui-backend` | upstream | `distroless-fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 22 | `kubectl` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 23 | `nginx-prometheus-exporter` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 24 | `nginx-unprivileged` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 25 | `oidc-discovery-provider` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 26 | `operator` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 27 | `operator-generic` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 28 | `policy-evidence-collector` | owned | `ubi9/ubi-micro` | yes | chart | chart | yes | no | Dockerfile: ubi9-micro runtime, USER 1001, CGO_ENABLED=0 static binary, no shell in ubi-micro; verify K8s securityContext enforces ro/caps/seccomp. |
| 29 | `slim-toolkit-debug` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 30 | `spiffe-csi-driver` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 31 | `spire-agent` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 32 | `spire-controller-manager` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 33 | `spire-server` | upstream | `ubi9/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 34 | `spire-trust-bundle-sync` | owned | `ubi9/ubi-micro` | yes | chart | chart | yes | no | Dockerfile: ubi9-micro runtime, USER 1001, CGO_ENABLED=0 static binary, no shell in ubi-micro; verify K8s securityContext enforces ro/caps/seccomp. |
| 35 | `startup-script` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 36 | `tornjak-backend` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 37 | `tornjak-frontend` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 38 | `wait-for-it` | upstream | `ubi9-minimal/fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |
| 39 | `ztactl` | owned | `ubi9/ubi-micro` | yes | chart | chart | yes | no | Dockerfile: ubi9-micro runtime, USER 1001, CGO_ENABLED=0 static binary, no shell in ubi-micro; verify K8s securityContext enforces ro/caps/seccomp. |
| 40 | `ztunnel` | upstream | `distroless-fips` | TBD | TBD | TBD | TBD | TBD | Verify upstream/IB image Dockerfile and chart securityContext. |

## Owned Image Evidence (verified from Dockerfiles)

| Component | Dockerfile | Runtime base | User | Shell | Build notes |
|---|---|---|---:|:---:|---|
| classification-labeler | `operators/classification-labeler/Dockerfile` | `registry.access.redhat.com/ubi9/ubi-micro@sha256:dbd325b9...` | 1001 | no (ubi-micro) | `CGO_ENABLED=0`, `GOFIPS140` build arg |
| policy-evidence-collector | `operators/policy-evidence-collector/Dockerfile` | `registry.access.redhat.com/ubi9/ubi-micro@sha256:dbd325b9...` | 1001 | no (ubi-micro) | `CGO_ENABLED=0`, `GOFIPS140` build arg |
| spire-trust-bundle-sync | `operators/spire-trust-bundle-sync/Dockerfile` | `registry.access.redhat.com/ubi9/ubi-micro@sha256:dbd325b9...` | 1001 | no (ubi-micro) | `CGO_ENABLED=0`, `GOFIPS140` build arg |
| ztactl | `cli/ztactl/Dockerfile` | `registry.access.redhat.com/ubi9/ubi-micro@sha256:dbd325b9...` | 1001 | no (ubi-micro) | `CGO_ENABLED=0`, `GOFIPS140` build arg |

## Required Follow-up

- [ ] Verify read-only root filesystem, dropped capabilities, seccompProfile, and allowPrivilegeEscalation=false in Helm/K8s manifests for every component.
- [ ] Verify upstream images have no shell or document justified exceptions.
- [ ] Verify no privileged containers/hostPath/hostNetwork/hostPID/hostIPC in Iron Bank profile (except documented exceptions).
- [ ] Add automated checks (kube-score, Checkov, conftest/OPA) for hardening regressions.
- [ ] Update status per image as IB-06..IB-12 rebases complete.
- [ ] Link evidence artifacts (scan reports, rendered manifests) per image before Iron Bank submission.
