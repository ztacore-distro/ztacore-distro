# Iron Bank Image Inventory

**Task:** IB-01 (Sprint 1)  
**Generated:** 2026-11-21 by `scripts/generate-ironbank-inventory.py`  
**Machine-readable source:** [`ironbank-image-inventory.csv`](ironbank-image-inventory.csv)  
**Target registry:** `registry1.dso.mil/ironbank/ztacore`

## Purpose

Authoritative inventory of every container image referenced by the `ztacore`
Helm chart — including default-rendered images and optional images declared in
vendored subchart values. Each row maps the upstream image to its Iron Bank
target and proposed FIPS-capable base image, per the
[base image migration decision](../architecture/ironbank-base-image-decisions.md).

## Regenerating

```bash
python3 scripts/generate-ironbank-inventory.py
# writes docs/operations/ironbank-image-inventory.csv
```

The generator parses all `charts/ztacore/charts/*.tgz` subchart `values.yaml`
files with PyYAML and merges them with `helm template` output. It deduplicates
by component name, preferring explicitly-tagged and digest-pinned references.

## Summary

| Metric | Value |
|--------|-------|
| Unique components | 40 |
| Upstream registries | `cgr.dev`, `docker.io`, `ghcr.io`, `quay.io`, `registry.k8s.io` |
| ztacore-owned images | 4 |
| Baseline third-party images | 36 |
| Proposed `ubi9/fips` | see CSV |
| Proposed `distroless-fips` | see CSV |
| Proposed `ubi9-minimal/fips` | see CSV |

> **Note:** The P0 tracker's original "47 images" figure was an estimate. The
> generator discovers 40 unique component images in the currently vendored
> chart set. The delta is expected to be optional/arch-specific variants that
> are not present in the vendored subchart values. Reconcile against the Iron
> Bank catalog during IB-02 review; the CSV is the living source of truth.

## Full inventory

The table below is rendered from the CSV. Use the CSV for spreadsheet import
and automated validation.

<!-- BEGIN INVENTORY TABLE -->
| # | Component | Current image | Digest | Proposed base | IB target |
|---|-----------|---------------|--------|---------------|-----------|
| 1 | bash | `cgr.dev/chainguard/bash:latest` | `96ab1600d945` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/bash` |
| 2 | bitwarden-sdk-server | `ghcr.io/external-secrets/bitwarden-sdk-server` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/bitwarden-sdk-server` |
| 3 | busybox | `docker.io/library/busybox:1.38.0` | `—` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/busybox` |
| 4 | cert-manager-cainjector | `quay.io/jetstack/cert-manager-cainjector:v1.21.3` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/cert-manager-cainjector` |
| 5 | cert-manager-controller | `quay.io/jetstack/cert-manager-controller:v1.21.3` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/cert-manager-controller` |
| 6 | cert-manager-startupapicheck | `quay.io/jetstack/cert-manager-startupapicheck:v1.21.3` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/cert-manager-startupapicheck` |
| 7 | cert-manager-webhook | `quay.io/jetstack/cert-manager-webhook:v1.21.3` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/cert-manager-webhook` |
| 8 | certgen | `quay.io/cilium/certgen:v0.4.14` | `—` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/certgen` |
| 9 | cilium | `quay.io/cilium/cilium:v1.20.5` | `aa72499f075a` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/cilium` |
| 10 | cilium-envoy | `quay.io/cilium/cilium-envoy:v1.39.6-1794557904-dee711ff0e84b106edd0abcdd71961af1b870359` | `bdef13043eba` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/cilium-envoy` |
| 11 | classification-labeler | `ghcr.io/ztacore-distro/classification-labeler:latest` | `—` | ubi9/ubi-micro | `registry1.dso.mil/ironbank/ztacore/classification-labeler` |
| 12 | clustermesh-apiserver | `quay.io/cilium/clustermesh-apiserver:v1.20.5` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/clustermesh-apiserver` |
| 13 | csi-node-driver-registrar | `registry.k8s.io/sig-storage/csi-node-driver-registrar:v2.8.0` | `—` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/csi-node-driver-registrar` |
| 14 | curl | `docker.io/curl:8.20.0` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/curl` |
| 15 | external-secrets | `ghcr.io/external-secrets/external-secrets:v2.15.0` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/external-secrets` |
| 16 | fake-reader | `ghcr.io/open-policy-agent/fake-reader:latest` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/fake-reader` |
| 17 | gatekeeper | `docker.io/gatekeeper:v3.23.1` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/gatekeeper` |
| 18 | gatekeeper-crds | `docker.io/gatekeeper-crds:v3.23.1` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/gatekeeper-crds` |
| 19 | hubble-relay | `quay.io/cilium/hubble-relay:v1.20.5` | `d0b3f5b944ad` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/hubble-relay` |
| 20 | hubble-ui | `quay.io/cilium/hubble-ui:v0.13.6` | `—` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/hubble-ui` |
| 21 | hubble-ui-backend | `quay.io/cilium/hubble-ui-backend:v0.13.6` | `—` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/hubble-ui-backend` |
| 22 | kubectl | `docker.io/rancher/kubectl:v1.36.0` | `—` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/kubectl` |
| 23 | nginx-prometheus-exporter | `docker.io/nginx-prometheus-exporter:0.11.0` | `—` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/nginx-prometheus-exporter` |
| 24 | nginx-unprivileged | `docker.io/nginx-unprivileged:1.24.0-alpine` | `—` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/nginx-unprivileged` |
| 25 | oidc-discovery-provider | `ghcr.io/oidc-discovery-provider` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/oidc-discovery-provider` |
| 26 | operator | `quay.io/cilium/operator:v1.20.5` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/operator` |
| 27 | operator-generic | `quay.io/cilium/operator-generic:v1.20.5` | `c6e7de6665aa` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/operator-generic` |
| 28 | policy-evidence-collector | `ghcr.io/ztacore-distro/policy-evidence-collector:latest` | `—` | ubi9/ubi-micro | `registry1.dso.mil/ironbank/ztacore/policy-evidence-collector` |
| 29 | slim-toolkit-debug | `cgr.dev/chainguard/slim-toolkit-debug:latest` | `d717d0a2c885` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/slim-toolkit-debug` |
| 30 | spiffe-csi-driver | `ghcr.io/spiffe/spiffe-csi-driver:0.2.3` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/spiffe-csi-driver` |
| 31 | spire-agent | `ghcr.io/spiffe/spire-agent:1.15.5` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/spire-agent` |
| 32 | spire-controller-manager | `ghcr.io/spiffe/spire-controller-manager:0.2.3` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/spire-controller-manager` |
| 33 | spire-server | `ghcr.io/spiffe/spire-server:1.15.5` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/spire-server` |
| 34 | spire-trust-bundle-sync | `ghcr.io/ztacore-distro/spire-trust-bundle-sync:latest` | `—` | ubi9/ubi-micro | `registry1.dso.mil/ironbank/ztacore/spire-trust-bundle-sync` |
| 35 | startup-script | `quay.io/cilium/startup-script:1782916218-36ae25f` | `—` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/startup-script` |
| 36 | tornjak-backend | `ghcr.io/tornjak-backend:v1.2.2` | `—` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/tornjak-backend` |
| 37 | tornjak-frontend | `ghcr.io/tornjak-frontend` | `—` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/tornjak-frontend` |
| 38 | wait-for-it | `cgr.dev/chainguard/wait-for-it:latest` | `deeaccb164a6` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/wait-for-it` |
| 39 | ztactl | `ghcr.io/ztacore-distro/ztactl:latest` | `—` | ubi9/ubi-micro | `registry1.dso.mil/ironbank/ztacore/ztactl` |
| 40 | ztunnel | `quay.io/cilium/ztunnel:v1.0.0` | `—` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/ztunnel` |
<!-- END INVENTORY TABLE -->

## Migration status tracking

Update the `Status` column in the CSV as images are rebased and submitted:

| Status | Meaning |
|--------|---------|
| `Not Started` | Upstream image; no migration work done |
| `In Progress` | Rebase Dockerfile/build pipeline under development |
| `Rebased` | FIPS base image builds and smoke test passes |
| `Scanned` | Trivy/Checkov gates pass |
| `Submitted` | Included in Iron Bank submission package |
| `Approved` | Iron Bank portal shows Approved |
