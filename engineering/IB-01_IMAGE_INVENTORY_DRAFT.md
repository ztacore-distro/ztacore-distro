# IB-01 Image Inventory (Draft)

**Status:** Draft — rendered from charts (2026-11-23)  
**Sources:** `charts/ztacore/values.yaml`, `charts/ztacore/charts/*.tgz`, `charts/ztacore/values-fips.yaml` (via `helm template`)  
**Artifacts:** `engineering/IB-01_IMAGE_INVENTORY.csv` (machine-readable)  
**Tracker target:** 47 images (IB-01 acceptance criteria). Current deduped inventory finds **44 rows** (27 rendered, 16 values-declared-only, 1 dockerfile); reconcile against tracker target 47.

> **Not complete.** This inventory is extracted from `helm template` renders (default, fips, selected optionals). It may miss conditionally-disabled images, images not rendered by default, or images referenced outside Helm manifests. Verify with full values combinations and runtime inspection before Iron Bank submission.

## Summary

| Metric | Value |
|---|---:|
| Total inventory rows (deduped) | 44 |
| Rendered (helm template) | 27 |
| Values-declared only (not rendered) | 16 |
| Dockerfile/build artifact | 1 |
| Owned (`ztacore-distro`) | 7 |
| Upstream | 37 |
| Images with digest pinned | 6 |
| Base image identified | 7 |
| Images without digest | 38 |
| Tracker target (IB-01) | 47 |

## Gaps to close IB-01

- [ ] Verify count against IB-01 target (47). Identify missing images: optional subchart components, disabled features, runtime sidecars, test/job images, or non-Helm artifacts.
- [ ] Render additional value combinations (`values-ironbank.yaml` when created, all optional components enabled, platform-specific overlays).
- [ ] Replace mutable tags with immutable digests for all images (owned and upstream where possible).
- [ ] Confirm `ghcr.io/ztacore-distro/*:latest` and `:fips` are the intended release tags; record release digests.
- [ ] Identify base image / Dockerfile for each owned image and candidate UBI9/distroless-fips base (feeds IB-02).
- [ ] Map each upstream image to Iron Bank equivalent or hardening path (IB availability, P1 hardening exception, or replacement).
- [ ] Add `ztactl` distribution artifact (CLI binary/image) if it is in-scope for Iron Bank.
- [ ] Review duplicate/tag variants: `rancher/kubectl:v1.36.0` vs `v1.36.2`, chainguard `:latest@sha256...`, owned `:latest` vs `:fips`.
- [ ] Convert final inventory to program tracking spreadsheet with owner/signoff columns.

## Inventory (deduped)

See `engineering/IB-01_IMAGE_INVENTORY.csv` for full columns.

| # | Component | Image | Owner | Discovery | Digest | Base image |
|---:|---|---|---|---|:---:|---|
| 1 | `bash` | `cgr.dev/chainguard/bash:latest@sha256:96ab1600d945b4...` | upstream | rendered | yes | |
| 2 | `cert-manager-cainjector` | `quay.io/jetstack/cert-manager-cainjector:v1.21.3` | upstream | rendered | no | |
| 3 | `cert-manager-controller` | `quay.io/jetstack/cert-manager-controller:v1.21.3` | upstream | rendered | no | |
| 4 | `cert-manager-startupapicheck` | `quay.io/jetstack/cert-manager-startupapicheck:v1.21.3` | upstream | rendered | no | |
| 5 | `cert-manager-webhook` | `quay.io/jetstack/cert-manager-webhook:v1.21.3` | upstream | rendered | no | |
| 6 | `cilium` | `quay.io/cilium/cilium:v1.20.5@sha256:aa72499f075ad72...` | upstream | rendered | yes | |
| 7 | `cilium-envoy` | `quay.io/cilium/cilium-envoy:v1.39.6-1794557904-dee71...` | upstream | rendered | yes | |
| 8 | `csi-node-driver-registrar` | `registry.k8s.io/sig-storage/csi-node-driver-registra...` | upstream | rendered | no | |
| 9 | `curl` | `curlimages/curl:8.20.0` | upstream | rendered | no | |
| 10 | `external-secrets` | `ghcr.io/external-secrets/external-secrets:v2.15.0` | upstream | rendered | no | |
| 11 | `gatekeeper` | `openpolicyagent/gatekeeper:v3.23.1` | upstream | rendered | no | |
| 12 | `gatekeeper-crds` | `openpolicyagent/gatekeeper-crds:v3.23.1` | upstream | rendered | no | |
| 13 | `hubble-relay` | `quay.io/cilium/hubble-relay:v1.20.5@sha256:d0b3f5b94...` | upstream | rendered | yes | |
| 14 | `kubectl` | `docker.io/rancher/kubectl:v1.36.0` | upstream | rendered | no | |
| 15 | `kubectl` | `docker.io/rancher/kubectl:v1.36.2` | upstream | rendered | no | |
| 16 | `operator-generic` | `quay.io/cilium/operator-generic:v1.20.5@sha256:c6e7d...` | upstream | rendered | yes | |
| 17 | `spiffe-csi-driver` | `ghcr.io/spiffe/spiffe-csi-driver:0.2.3` | upstream | rendered | no | |
| 18 | `spire-agent` | `ghcr.io/spiffe/spire-agent:1.7.2` | upstream | rendered | no | |
| 19 | `spire-controller-manager` | `ghcr.io/spiffe/spire-controller-manager:0.2.3` | upstream | rendered | no | |
| 20 | `spire-server` | `ghcr.io/spiffe/spire-server:1.7.2` | upstream | rendered | no | |
| 21 | `wait-for-it` | `cgr.dev/chainguard/wait-for-it:latest@sha256:deeaccb...` | upstream | rendered | yes | |
| 22 | `bitwarden-sdk-server` | `ghcr.io/external-secrets/bitwarden-sdk-server` | upstream | values-declared-only | no | |
| 23 | `busybox` | `busybox` | upstream | values-declared-only | no | |
| 24 | `certgen` | `quay.io/cilium/certgen` | upstream | values-declared-only | no | |
| 25 | `clustermesh-apiserver` | `quay.io/cilium/clustermesh-apiserver` | upstream | values-declared-only | no | |
| 26 | `hubble-ui` | `quay.io/cilium/hubble-ui` | upstream | values-declared-only | no | |
| 27 | `hubble-ui-backend` | `quay.io/cilium/hubble-ui-backend` | upstream | values-declared-only | no | |
| 28 | `nginx` | `chainguard/nginx` | upstream | values-declared-only | no | |
| 29 | `nginx-prometheus-exporter` | `nginx/nginx-prometheus-exporter` | upstream | values-declared-only | no | |
| 30 | `nginx-unprivileged` | `nginxinc/nginx-unprivileged` | upstream | values-declared-only | no | |
| 31 | `oidc-discovery-provider` | `spiffe/oidc-discovery-provider` | upstream | values-declared-only | no | |
| 32 | `operator` | `quay.io/cilium/operator` | upstream | values-declared-only | no | |
| 33 | `slim-toolkit-debug` | `chainguard/slim-toolkit-debug` | upstream | values-declared-only | no | |
| 34 | `startup-script` | `quay.io/cilium/startup-script` | upstream | values-declared-only | no | |
| 35 | `tornjak-backend` | `spiffe/tornjak-backend` | upstream | values-declared-only | no | |
| 36 | `tornjak-frontend` | `spiffe/tornjak-frontend` | upstream | values-declared-only | no | |
| 37 | `ztunnel` | `quay.io/cilium/ztunnel` | upstream | values-declared-only | no | |
| 38 | `ztactl` | `ghcr.io/ztacore-distro/ztactl` | ztacore-owned | dockerfile | no | `registry.access.redhat.com/ubi9/ubi-micro:...` |
| 39 | `classification-labeler` | `ghcr.io/ztacore-distro/classification-labeler:fips` | ztacore-owned | rendered | no | `registry.access.redhat.com/ubi9/ubi-micro:...` |
| 40 | `classification-labeler` | `ghcr.io/ztacore-distro/classification-labeler:latest` | ztacore-owned | rendered | no | `registry.access.redhat.com/ubi9/ubi-micro:...` |
| 41 | `policy-evidence-collector` | `ghcr.io/ztacore-distro/policy-evidence-collector:fips` | ztacore-owned | rendered | no | `registry.access.redhat.com/ubi9/ubi-micro:...` |
| 42 | `policy-evidence-collector` | `ghcr.io/ztacore-distro/policy-evidence-collector:latest` | ztacore-owned | rendered | no | `registry.access.redhat.com/ubi9/ubi-micro:...` |
| 43 | `spire-trust-bundle-sync` | `ghcr.io/ztacore-distro/spire-trust-bundle-sync:fips` | ztacore-owned | rendered | no | `registry.access.redhat.com/ubi9/ubi-micro:...` |
| 44 | `spire-trust-bundle-sync` | `ghcr.io/ztacore-distro/spire-trust-bundle-sync:latest` | ztacore-owned | rendered | no | `registry.access.redhat.com/ubi9/ubi-micro:...` |

## Notes

- **Cilium:** rendered set includes envoy/operator/hubble-relay but not certgen/hubble-ui/clustermesh/other optional images seen in prior chart inspection; enable relevant values and re-render.
- **cert-manager:** image repos resolved via render (not empty overrides). Digests not pinned in chart defaults.
- **SPIRE:** includes csi-driver, agent, server, controller-manager, kubectl helper, chainguard helpers. Tornjak/other optional components may be missing depending on values.
- **Owned images:** both `:latest` and `:fips` appear; Iron Bank submission needs pinned digests and approved base images.
- **IB-01 acceptance criteria:** “Spreadsheet with: component, current registry, IB registry, base image, digest”. CSV covers columns; IB registry/base image/digest need population.
